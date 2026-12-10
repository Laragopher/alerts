package alerts

import (
	"bytes"
	"cmp"
	"encoding/json"
	"strings"

	"go.laravel.com/web"
)

// JSON adds the request's alerts to a successful JSON response, as a list of
// the alerts' attributes. Put it on a route:
//
//	route.Get("/status", status).Middleware(alerts.JSON{Key: "meta.alerts"})
//
// Only a JSON object gets alerts; a list or a scalar is left as it is. A value
// already at the key is replaced.
type JSON struct {
	// Key is the dot path the alerts are written to. It is [Config.Key] when
	// empty.
	Key string
}

// Handle runs next, and then adds the alerts to its response when the status
// is 2xx and the body is a JSON object. The response is otherwise untouched.
func (m JSON) Handle(r *web.Request, next web.Next) *web.Response {
	bag, err := BagFrom(r)
	if err != nil {
		return web.Fail(err)
	}
	res := next(r)
	if res.Status != 0 && (res.Status < 200 || res.Status > 299) || res.Body == nil ||
		!strings.HasPrefix(res.Header.Get("Content-Type"), "application/json") {
		return res
	}

	var body any
	decoder := json.NewDecoder(bytes.NewReader(res.Body))
	decoder.UseNumber() // keeps big integers exact
	if decoder.Decode(&body) != nil {
		return res
	}
	object, ok := body.(map[string]any)
	if !ok {
		return res
	}
	dotSet(object, cmp.Or(m.Key, bag.settings.cfg.Key), bag.maps())
	if encoded, err := json.Marshal(object); err == nil {
		res.Body = encoded
	}

	return res
}

// maps returns the attributes of each alert, never nil, so it encodes as a list.
func (b *Bag) maps() []map[string]any {
	list := []map[string]any{}
	for _, alert := range b.Alerts() {
		list = append(list, alert.Map())
	}

	return list
}
