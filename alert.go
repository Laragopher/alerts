package alerts

import (
	"context"
	"encoding/json"
	"html/template"
	"maps"

	"go.laravel.com/view"
)

// Alert is one message pushed during a request. It carries the attributes the
// application gave it and the [Kind] that renders them. An alert is not safe
// for use by several goroutines.
type Alert struct {
	kind  Kind
	key   string
	attrs map[string]any
	bag   *Bag
}

// Make builds an alert of the named kind without adding it to the request's
// bag. Its attributes are the kind's defaults, then attrs on top, each key
// assigned as is. Add it with [Alert.Push]. It returns [ErrNoBag] when ctx has
// no bag, and a [*KindError] for an unknown kind.
func Make(ctx context.Context, kind string, attrs map[string]any) (*Alert, error) {
	bag, err := BagFrom(ctx)
	if err != nil {
		return nil, err
	}
	definition, ok := bag.settings.kinds[kind]
	if !ok {
		return nil, &KindError{Name: kind, Reason: ErrUnknownKind}
	}
	merged := map[string]any{}
	maps.Copy(merged, definition.Defaults)
	maps.Copy(merged, attrs)

	return &Alert{kind: definition, attrs: cloneValue(merged).(map[string]any)}, nil
}

// Push builds an alert like [Make] and adds it to the request's bag, so the
// views, JSON responses and the session see it.
func Push(ctx context.Context, kind string, attrs map[string]any) (*Alert, error) {
	alert, err := Make(ctx, kind, attrs)
	if err != nil {
		return nil, err
	}
	err = alert.Push(ctx)

	return alert, err
}

// Push adds the alert to the request's bag. It does nothing when the alert is
// already in that bag.
func (a *Alert) Push(ctx context.Context) error {
	bag, err := BagFrom(ctx)
	if err != nil {
		return err
	}
	bag.add(a, true)

	return nil
}

// Kind returns the name of the alert's kind.
func (a *Alert) Kind() string { return a.kind.Name }

// Key returns the persistence key, or an empty string when the alert is not
// persistent.
func (a *Alert) Key() string {
	if a.bag == nil {
		return a.key
	}
	a.bag.mu.Lock()
	defer a.bag.mu.Unlock()

	return a.key
}

// PersistAs keeps the alert across requests under key: it is stored in the
// session until a later alert uses the same key, or [Abandon] removes it.
// Any other alert in the bag with the same key is replaced, and calling it
// again with the same or another key keeps the alert. An empty key makes the
// alert not persistent. It works before and after the alert is pushed.
func (a *Alert) PersistAs(key string) *Alert {
	if a.bag == nil {
		a.key = key

		return a
	}
	a.bag.mu.Lock()
	defer a.bag.mu.Unlock()
	a.key = key
	a.bag.replaceKey(a)

	return a
}

// Get reads an attribute by dot path, such as "icon.name", and reports whether
// it exists.
func (a *Alert) Get(path string) (any, bool) {
	return dotGet(a.attrs, path)
}

// Set writes an attribute by dot path, creating the maps along the path, and
// returns the alert.
func (a *Alert) Set(path string, value any) *Alert {
	dotSet(a.attrs, path, value)

	return a
}

// Only returns the attributes at the given dot paths, keeping the nested
// shape of each path. A path that does not exist is nil.
func (a *Alert) Only(paths ...string) map[string]any {
	only := map[string]any{}
	for _, path := range paths {
		value, _ := a.Get(path)
		dotSet(only, path, cloneValue(value))
	}

	return only
}

// Map returns a copy of all the attributes.
func (a *Alert) Map() map[string]any {
	return cloneValue(a.attrs).(map[string]any)
}

// MarshalJSON encodes the attributes only, so the kind and the persistence key
// do not reach the client.
func (a *Alert) MarshalJSON() ([]byte, error) {
	return json.Marshal(a.attrs)
}

// HTML renders the alert with the kind's Render function, or else its View
// with the attributes as data. The HTML is already escaped by the view or the
// function. It returns a [*KindError] matching [ErrNoRenderer] when the kind
// has neither.
func (a *Alert) HTML(ctx context.Context) (template.HTML, error) {
	switch {
	case a.kind.Render != nil:
		return a.kind.Render(ctx, a)
	case a.kind.View != "":
		html, err := view.Render(ctx, a.kind.View, a.Map())

		return template.HTML(html), err
	}

	return "", &KindError{Name: a.kind.Name, Reason: ErrNoRenderer}
}
