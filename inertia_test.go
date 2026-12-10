package alerts_test

import (
	"testing"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func TestInertiaSharesTheAlertsIncludingTheOnesPushedByTheHandler(t *testing.T) {
	app := newApp(t)
	app.handler = func(r *web.Request) *web.Response {
		_, _ = pushOne(r, "pushed")

		return inertia.Render("Home")
	}
	app.WithHeader("X-Inertia", "true").WithHeader("X-Inertia-Version", "v1").Get("/inertia").
		AssertInertia("Home").AssertProp("_alerts", []any{map[string]any{"text": "pushed"}})
}

func TestInertiaSharesAnEmptyListWithoutAlerts(t *testing.T) {
	app := newApp(t)
	app.handler = func(*web.Request) *web.Response { return inertia.Render("Home") }
	app.WithHeader("X-Inertia", "true").WithHeader("X-Inertia-Version", "v1").Get("/inertia").
		AssertProp("_alerts", []any{})
}

func TestInertiaPageAfterARedirectShowsTheFlashedAlerts(t *testing.T) {
	app := newApp(t)
	app.handler = func(r *web.Request) *web.Response {
		_, _ = pushOne(r, "flashed")

		return redirect()
	}
	client := app.WithoutRedirects()
	client.Get("/run")

	app.handler = func(*web.Request) *web.Response { return inertia.Render("Home") }
	client.WithHeader("X-Inertia", "true").WithHeader("X-Inertia-Version", "v1").Get("/inertia").
		AssertProp("_alerts", []any{map[string]any{"text": "flashed"}})
}
