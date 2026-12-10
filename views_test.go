package alerts_test

import (
	"context"
	"errors"
	"testing"

	"go.laravel.com/web"

	"github.com/laragopher/alerts"
)

func TestContainerWrapsEveryAlertAndRendersNothingWhenEmpty(t *testing.T) {
	app := newApp(t)
	app.handler = func(r *web.Request) *web.Response {
		_, _ = alerts.Push(r, "plain", map[string]any{"text": "one"})
		_, _ = alerts.Push(r, "styled", map[string]any{"text": "two"})

		return web.View("page", nil)
	}
	app.Get("/run").AssertSeeHTML(`<main><div class="alerts"><p>one</p><i class="gray">two</i></div></main>`)

	app.handler = func(*web.Request) *web.Response { return web.View("page", nil) }
	app.Get("/run").AssertSeeHTML(`<main></main>`)
}

func TestContainerFiltersByKind(t *testing.T) {
	app := newApp(t)
	app.handler = func(r *web.Request) *web.Response {
		_, _ = alerts.Push(r, "plain", map[string]any{"text": "one"})
		_, _ = alerts.Push(r, "styled", map[string]any{"text": "two"})

		return web.View("only", nil)
	}
	app.Get("/run").AssertSeeHTML(`<main><div class="alerts"><p>one</p></div></main>`)

	app.handler = func(r *web.Request) *web.Response {
		_, _ = alerts.Push(r, "styled", map[string]any{"text": "two"})
		html, err := alerts.Container(r, "plain", "other")
		if err != nil || html != "" {
			t.Errorf("Container with no matching alert = %q, %v", html, err)
		}

		return nil
	}
	app.Get("/run")
}

func TestContainerFailsWithoutABagOrWithAnAlertThatCannotRender(t *testing.T) {
	app := newApp(t)
	if _, err := alerts.Container(context.Background()); !errors.Is(err, alerts.ErrNoBag) {
		t.Fatalf("err = %v", err)
	}

	app.handler = func(r *web.Request) *web.Response {
		_, _ = alerts.Push(r, "bare", nil)
		_, err := alerts.Container(r)
		if !errors.Is(err, alerts.ErrNoRenderer) {
			t.Errorf("err = %v", err)
		}

		return nil
	}
	app.Get("/run")
}

func TestContainerRendersTheEmbeddedContainerView(t *testing.T) {
	app := newApp(t)
	app.handler = func(r *web.Request) *web.Response {
		_, _ = alerts.Push(r, "plain", map[string]any{"text": "one"})
		html, err := alerts.Container(r)
		if err != nil || html != `<div class="alerts"><p>one</p></div>` {
			t.Errorf("Container = %q, %v", html, err)
		}

		return nil
	}
	app.Get("/run")
}
