package alerts_test

import (
	"context"
	"fmt"
	"html/template"
	"testing"
	"testing/fstest"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/laragopher/alerts"
)

// testApp is an application whose routes all run the handler a test sets.
type testApp struct {
	*laraveltest.Client
	handler web.Handler
}

// kinds are the kinds every test application registers.
func kinds() []alerts.Kind {
	return []alerts.Kind{
		{Name: "plain", Render: func(_ context.Context, alert *alerts.Alert) (template.HTML, error) {
			text, _ := alert.Get("text")

			return template.HTML(fmt.Sprintf("<p>%v</p>", text)), nil
		}},
		{Name: "styled", Defaults: map[string]any{"icon": "check", "color": "gray"}, View: "note"},
		{Name: "bare"},
	}
}

// newApp boots an application with the package, the test kinds and routes that
// run the test's handler:
//   - GET and POST /run on the web stack,
//   - GET /json and GET /json/nested with the JSON middleware,
//   - GET /inertia with the Inertia middleware,
//   - GET /api/run on the API stack and GET /bare without a session.
func newApp(t testing.TB, configure ...func(*alerts.Config)) *testApp {
	t.Helper()
	app := &testApp{}
	run := func(r *web.Request) *web.Response { return app.handler(r) }

	configure = append([]func(*alerts.Config){func(cfg *alerts.Config) { cfg.Kinds = kinds() }}, configure...)
	app.Client = laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{alerts.New(configure...)},
		Views: fstest.MapFS{
			"app.html":  {Data: []byte(`<head>{{.Head}}</head><body>{{.Body}}</body>`)},
			"note.html": {Data: []byte(`<i class="{{.color}}">{{.text}}</i>`)},
			"page.html": {Data: []byte(`<main>{{alerts}}</main>`)},
			"only.html": {Data: []byte(`<main>{{alerts "plain"}}</main>`)},
		},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(inertia.Middleware{Version: func(*web.Request) string { return "v1" }})
		},
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Get("/run", run)
				route.Post("/run", run)
				route.Get("/json", run).Middleware(alerts.JSON{})
				route.Get("/json/nested", run).Middleware(alerts.JSON{Key: "foo.bar.quz"})
				route.Get("/inertia", run).Middleware(alerts.Inertia{})
			},
			API:  func(route *routing.Router, _ *config.Config) { route.Get("/run", run) },
			Bare: func(route *routing.Router, _ *config.Config) { route.Get("/bare", run) },
		},
	})

	return app
}

// pushOne pushes an alert of the bare kind with a text attribute.
func pushOne(r *web.Request, text string) (*alerts.Alert, error) {
	return alerts.Push(r, "bare", map[string]any{"text": text})
}
