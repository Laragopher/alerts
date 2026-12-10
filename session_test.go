package alerts_test

import (
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/web"

	"github.com/laragopher/alerts"
)

// pushHandler pushes one plain alert per text, persistent when keys has an
// entry for it, and answers with view, or a redirect to path when set.
func pushPlain(t *testing.T, texts ...string) func(keys map[string]string, then func() *web.Response) web.Handler {
	return func(keys map[string]string, then func() *web.Response) web.Handler {
		return func(r *web.Request) *web.Response {
			for _, text := range texts {
				alert, err := alerts.Push(r, "plain", map[string]any{"text": text})
				if err != nil {
					t.Errorf("Push: %v", err)
					return nil
				}
				if key, ok := keys[text]; ok {
					alert.PersistAs(key)
				}
			}
			if then == nil {
				return web.View("page", nil)
			}

			return then()
		}
	}
}

func redirect() *web.Response { return web.Redirect("/run") }

func TestAlertsRenderOnceWhenTheResponseIsNotARedirect(t *testing.T) {
	app := newApp(t)
	app.handler = pushPlain(t, "one")(nil, nil)
	app.Get("/run").AssertOK().AssertSeeHTML(`<main><div class="alerts"><p>one</p></div></main>`)

	app.handler = func(*web.Request) *web.Response { return web.View("page", nil) }
	app.Get("/run").AssertOK().AssertSeeHTML(`<main></main>`).AssertDontSee("alerts")
}

func TestAnAlertWithoutAttributesStillRenders(t *testing.T) {
	app := newApp(t)
	app.handler = func(r *web.Request) *web.Response {
		_, _ = alerts.Push(r, "styled", nil)

		return web.View("page", nil)
	}
	app.Get("/run").AssertSee(`<i class="gray">`)
}

func TestFlashedAlertsSurviveARedirectAndAreConsumed(t *testing.T) {
	app := newApp(t)
	app.handler = pushPlain(t, "flashed")(nil, redirect)
	client := app.WithoutRedirects()

	client.Get("/run").AssertStatus(http.StatusFound).AssertSessionPresent("_alerts.alerts")

	app.handler = func(*web.Request) *web.Response { return web.View("page", nil) }
	client.Get("/run").AssertSee("<p>flashed</p>").AssertSessionMissing("_alerts.alerts")
	client.Get("/run").AssertDontSee("flashed")
}

func TestFlashedAlertsSurviveAChainOfRedirects(t *testing.T) {
	app := newApp(t)
	app.handler = pushPlain(t, "flashed")(nil, redirect)
	client := app.WithoutRedirects()
	client.Get("/run").AssertStatus(http.StatusFound)

	app.handler = func(*web.Request) *web.Response { return redirect() }
	client.Get("/run").AssertStatus(http.StatusFound)

	app.handler = func(*web.Request) *web.Response { return web.View("page", nil) }
	client.Get("/run").AssertSee("<p>flashed</p>")
}

func TestPersistentAlertsRenderFirstAndSurviveRequests(t *testing.T) {
	app := newApp(t)
	app.handler = pushPlain(t, "persistent", "flashed")(map[string]string{"persistent": "keep"}, redirect)
	client := app.WithoutRedirects()
	client.Get("/run").AssertStatus(http.StatusFound)

	app.handler = pushPlain(t, "now")(nil, nil)
	body := client.Get("/run").AssertSessionPresent("_alerts.persistent").Body
	order := []int{strings.Index(body, "persistent"), strings.Index(body, "flashed"), strings.Index(body, "now")}
	if order[0] < 0 || order[0] > order[1] || order[1] > order[2] {
		t.Fatalf("render order (persistent, flashed, pushed) broken in %s", body)
	}

	// The next request keeps only the persistent alert.
	app.handler = func(*web.Request) *web.Response { return web.View("page", nil) }
	client.Get("/run").AssertSee("<p>persistent</p>").AssertDontSee("flashed").AssertDontSee("now")
}

func TestAPersistentAlertIsReplacedByTheSameKeyInTheNextRequest(t *testing.T) {
	app := newApp(t)
	app.handler = pushPlain(t, "first")(map[string]string{"first": "k"}, nil)
	app.Get("/run").AssertSee("first")

	app.handler = pushPlain(t, "second")(map[string]string{"second": "k"}, nil)
	app.Get("/run").AssertSee("second").AssertDontSee("first")

	app.handler = func(*web.Request) *web.Response { return web.View("page", nil) }
	app.Get("/run").AssertSee("second").AssertDontSee("first")
}

func TestAPersistentAlertIsReplacedThroughARedirect(t *testing.T) {
	app := newApp(t)
	app.handler = pushPlain(t, "first")(map[string]string{"first": "k"}, nil)
	app.Get("/run")

	app.handler = pushPlain(t, "second")(map[string]string{"second": "k"}, redirect)
	client := app.WithoutRedirects()
	client.Get("/run").AssertStatus(http.StatusFound)

	app.handler = func(*web.Request) *web.Response { return web.View("page", nil) }
	client.Get("/run").AssertSee("second").AssertDontSee("first")
}

func TestTwoPushesWithTheSameKeyInOneRequestRenderTheLastOnly(t *testing.T) {
	app := newApp(t)
	app.handler = pushPlain(t, "first", "last")(map[string]string{"first": "k", "last": "k"}, nil)
	app.Get("/run").AssertSee("last").AssertDontSee("first")
}

// PHP bug B5: a falsy key such as "0" was lost when the session was reloaded.
func TestAFalsyPersistenceKeyIsKeptAcrossRequests(t *testing.T) {
	app := newApp(t)
	app.handler = pushPlain(t, "zero")(map[string]string{"zero": "0"}, nil)
	app.Get("/run")

	var persistent bool
	app.handler = func(r *web.Request) *web.Response {
		bag, _ := alerts.BagFrom(r)
		persistent = bag.HasPersistent("0")

		return nil
	}
	app.Get("/run")
	app.Get("/run")
	if !persistent {
		t.Fatal("the key 0 was lost in the session")
	}
}

func TestAbandonedAlertsAreNotStoredAgain(t *testing.T) {
	app := newApp(t)
	app.handler = pushPlain(t, "keep")(map[string]string{"keep": "k"}, nil)
	app.Get("/run")

	app.handler = func(r *web.Request) *web.Response {
		if abandoned, _ := alerts.Abandon(r, "k"); !abandoned {
			t.Error("the stored alert was not in the bag")
		}

		return web.View("page", nil)
	}
	app.Get("/run").AssertDontSee("keep").AssertSessionMissing("_alerts.persistent")
}

func TestAlertsAreNotStoredWhenTheSessionSettingIsOff(t *testing.T) {
	app := newApp(t, func(cfg *alerts.Config) { cfg.Session = false })
	app.handler = pushPlain(t, "gone")(map[string]string{"gone": "k"}, redirect)
	client := app.WithoutRedirects()
	client.Get("/run").AssertStatus(http.StatusFound).AssertSessionMissing("_alerts")

	app.handler = func(*web.Request) *web.Response { return web.View("page", nil) }
	client.Get("/run").AssertDontSee("gone")
}

func TestAlertsPushedWithoutASessionRenderOnlyInThatRequest(t *testing.T) {
	app := newApp(t)
	var texts []string
	app.handler = func(r *web.Request) *web.Response {
		if r.HasSession() {
			t.Error("a route without the web stack has a session")
		}
		bag, _ := alerts.BagFrom(r)
		for _, alert := range bag.Alerts() {
			text, _ := alert.Get("text")
			texts = append(texts, text.(string))
		}
		alert, _ := alerts.Push(r, "plain", map[string]any{"text": "api"})
		alert.PersistAs("k")

		return web.NoContent()
	}
	app.Get("/api/run").AssertNoContent()
	app.Get("/bare").AssertNoContent()
	if len(texts) != 0 {
		t.Fatalf("a request saw alerts of another: %v", texts)
	}
}

func TestAStoredAlertOfAnUnknownKindIsDropped(t *testing.T) {
	app := newApp(t)
	app.WithSession(map[string]any{"_alerts": map[string]any{"persistent": []any{
		map[string]any{"kind": "retired", "key": "old", "attrs": map[string]any{"text": "stale"}},
		map[string]any{"kind": "plain", "attrs": map[string]any{"text": "alive"}},
		map[string]any{"kind": "plain"},
	}}})
	app.handler = func(*web.Request) *web.Response { return web.View("page", nil) }
	app.Get("/run").AssertSee("alive").AssertDontSee("stale")
}

func TestAlertsKeepTheirAttributesThroughTheSession(t *testing.T) {
	app := newApp(t)
	app.handler = func(r *web.Request) *web.Response {
		_, _ = alerts.Push(r, "styled", map[string]any{"text": "kept", "color": "red"})

		return redirect()
	}
	client := app.WithoutRedirects()
	client.Get("/run")

	app.handler = func(*web.Request) *web.Response { return web.View("page", nil) }
	client.Get("/run").AssertSee(`<i class="red">kept</i>`)
}
