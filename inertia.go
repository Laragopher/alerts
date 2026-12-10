package alerts

import (
	"cmp"
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

// Inertia shares the request's alerts with the Inertia page as a prop, a list
// of the alerts' attributes. Put it on a route that runs inertia.Middleware:
//
//	route.Get("/home", home).Middleware(alerts.Inertia{})
//
// The prop is read when the page renders, so alerts pushed by the handler are
// included.
type Inertia struct {
	// Key is the name of the prop. It is [Config.Key] when empty.
	Key string
}

// Handle shares the prop and runs next. It panics, like inertia.Share, when
// the route has no inertia.Middleware.
func (m Inertia) Handle(r *web.Request, next web.Next) *web.Response {
	bag, err := BagFrom(r)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Share(r, cmp.Or(m.Key, bag.settings.cfg.Key), inertia.Lazy(func(context.Context) ([]map[string]any, error) {
		return bag.maps(), nil
	}))

	return next(r)
}
