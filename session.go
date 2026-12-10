package alerts

import (
	"context"
	"log/slog"

	"go.laravel.com/web"
)

// installer gives each request its own [Bag]. It runs in the global stack, so
// alerts can be pushed on web, API and bare routes.
type installer struct {
	settings *settings
}

// Handle attaches a new bag to the request and runs next.
func (i installer) Handle(r *web.Request, next web.Next) *web.Response {
	bag := &Bag{settings: i.settings}

	return next(r.WithContext(context.WithValue(r.Context(), bagKey{}, bag)))
}

// sessionStore keeps alerts across requests. It runs in the web stack, after
// the session starts.
type sessionStore struct{}

// stored is an alert as the session keeps it.
type stored struct {
	Kind  string         `json:"kind"`
	Key   string         `json:"key,omitempty"`
	Attrs map[string]any `json:"attrs"`
}

// Handle restores the persistent alerts and then the flashed ones into the
// request's bag, runs next, and then stores the bag: persistent alerts stay in
// the session, and the other alerts are flashed when the response is a
// redirect, or else dropped because the response already showed them. A
// request without a session passes through.
func (sessionStore) Handle(r *web.Request, next web.Next) *web.Response {
	bag, err := BagFrom(r)
	if err != nil {
		return web.Fail(err)
	}
	if !r.HasSession() {
		return next(r)
	}
	key := bag.settings.cfg.Key
	for _, name := range []string{key + ".persistent", key + ".alerts"} {
		items, _ := r.Session().Pull[[]stored](name)
		for _, item := range items {
			bag.restore(r, item)
		}
	}

	res := next(r)

	var persistent, flashed []stored
	for _, alert := range bag.Alerts() {
		if alert.Key() != "" {
			persistent = append(persistent, alert.stored())
		} else {
			flashed = append(flashed, alert.stored())
		}
	}
	if len(persistent) > 0 {
		r.Session().Put(key+".persistent", persistent)
	}
	if res.Status >= 300 && res.Status < 400 && len(flashed) > 0 {
		r.Session().Flash(key+".alerts", flashed)
	}
	bag.Flush()

	return res
}

// restore adds an alert read from the session to the bag. An alert of a kind
// that is no longer registered, such as after a deploy, is dropped with a
// warning.
func (b *Bag) restore(ctx context.Context, item stored) {
	kind, ok := b.settings.kinds[item.Kind]
	if !ok {
		slog.WarnContext(ctx, "Dropped a stored alert of an unknown kind.", "kind", item.Kind)

		return
	}
	if item.Attrs == nil {
		item.Attrs = map[string]any{}
	}
	b.add(&Alert{kind: kind, key: item.Key, attrs: item.Attrs}, false)
}

// stored returns the alert as the session keeps it.
func (a *Alert) stored() stored {
	return stored{Kind: a.kind.Name, Key: a.key, Attrs: a.attrs}
}
