package alerts_test

import (
	"net/http"
	"strconv"
	"testing"

	"go.laravel.com/web"

	"github.com/laragopher/alerts"
)

func jsonHandler(t *testing.T, body web.Handler, texts ...string) web.Handler {
	return func(r *web.Request) *web.Response {
		for _, text := range texts {
			if _, err := alerts.Push(r, "bare", map[string]any{"text": text}); err != nil {
				t.Errorf("Push: %v", err)
			}
		}

		return body(r)
	}
}

func object(*web.Request) *web.Response { return web.JSON(map[string]any{"ok": true}) }

func TestJSONAddsTheAlertsUnderTheConfigKey(t *testing.T) {
	app := newApp(t)
	app.handler = jsonHandler(t, object, "one", "two")
	app.Get("/json").AssertOK().AssertExactJSON(map[string]any{
		"ok":      true,
		"_alerts": []any{map[string]any{"text": "one"}, map[string]any{"text": "two"}},
	})
}

func TestJSONAddsAnEmptyListWithoutAlerts(t *testing.T) {
	app := newApp(t)
	app.handler = jsonHandler(t, object)
	app.Get("/json").AssertExactJSON(map[string]any{"ok": true, "_alerts": []any{}})
}

func TestJSONUsesTheConfiguredKey(t *testing.T) {
	app := newApp(t, func(cfg *alerts.Config) { cfg.Key = "notices" })
	app.handler = jsonHandler(t, object, "one")
	app.Get("/json").AssertExactJSON(map[string]any{"ok": true, "notices": []any{map[string]any{"text": "one"}}})
}

func TestJSONNestsADotKeyAndReplacesAnExistingValue(t *testing.T) {
	app := newApp(t)
	app.handler = jsonHandler(t, func(*web.Request) *web.Response {
		return web.JSON(map[string]any{"foo": map[string]any{"bar": "old"}})
	}, "one")
	app.Get("/json/nested").AssertExactJSON(map[string]any{
		"foo": map[string]any{"bar": map[string]any{"quz": []any{map[string]any{"text": "one"}}}},
	})

	app.handler = jsonHandler(t, func(*web.Request) *web.Response {
		return web.JSON(map[string]any{"_alerts": "old"})
	}, "one")
	app.Get("/json").AssertExactJSON(map[string]any{"_alerts": []any{map[string]any{"text": "one"}}})
}

func TestJSONKeepsBigIntegersAndFixesTheContentLength(t *testing.T) {
	app := newApp(t)
	app.handler = jsonHandler(t, func(*web.Request) *web.Response {
		return web.Text(`{"big":12345678901234567890}`).WithHeader("Content-Type", "application/json")
	}, "one")
	res := app.Get("/json").AssertOK().AssertSee(`"big":12345678901234567890`)
	if got := res.Header.Get("Content-Length"); got != strconv.Itoa(len(res.Body)) {
		t.Fatalf("Content-Length = %q for body %q", got, res.Body)
	}
}

func TestJSONLeavesUnsuitableResponsesAlone(t *testing.T) {
	cases := map[string]web.Handler{
		"not json": func(*web.Request) *web.Response { return web.Text(`{"ok":true}`) },
		"client error": func(*web.Request) *web.Response {
			return web.JSON(map[string]any{"ok": false}).WithStatus(http.StatusBadRequest)
		},
		"server error": func(*web.Request) *web.Response {
			return web.JSON(map[string]any{"ok": false}).WithStatus(http.StatusInternalServerError)
		},
		"list":   func(*web.Request) *web.Response { return web.JSON([]int{1, 2}) },
		"scalar": func(*web.Request) *web.Response { return web.JSON("text") },
		"null":   func(*web.Request) *web.Response { return web.JSON(nil) },
		"broken json": func(*web.Request) *web.Response {
			return web.Text(`{"ok":`).WithHeader("Content-Type", "application/json")
		},
		"no body": func(*web.Request) *web.Response { return web.NoContent() },
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			app := newApp(t)
			app.handler = jsonHandler(t, body, "one")
			app.Get("/json").AssertDontSee("_alerts")
		})
	}
}
