package alerts_test

import (
	"context"
	"encoding/json"
	"errors"
	"html/template"
	"reflect"
	"testing"

	"go.laravel.com/web"

	"github.com/laragopher/alerts"
)

func TestMakeStartsWithKindDefaultsAndLetsAttributesOverrideThem(t *testing.T) {
	app := newApp(t)
	app.handler = func(r *web.Request) *web.Response {
		alert, err := alerts.Make(r, "styled", map[string]any{"color": "red", "text": "Saved"})
		if err != nil {
			t.Errorf("Make: %v", err)
			return nil
		}
		want := map[string]any{"icon": "check", "color": "red", "text": "Saved"}
		if got := alert.Map(); !reflect.DeepEqual(got, want) || alert.Kind() != "styled" {
			t.Errorf("Map = %v, kind %q", got, alert.Kind())
		}

		return nil
	}
	app.Get("/run")
}

func TestMakeDoesNotAddToTheBagButPushDoes(t *testing.T) {
	app := newApp(t)
	app.handler = func(r *web.Request) *web.Response {
		bag, _ := alerts.BagFrom(r)
		alert, _ := alerts.Make(r, "bare", nil)
		if len(bag.Alerts()) != 0 {
			t.Errorf("Make added %d alerts", len(bag.Alerts()))
		}
		if err := alert.Push(r); err != nil {
			t.Errorf("Push: %v", err)
		}
		_ = alert.Push(r) // idempotent
		if got := bag.Alerts(); len(got) != 1 || got[0] != alert {
			t.Errorf("alerts after Push = %v", got)
		}

		return nil
	}
	app.Get("/run")
}

func TestDefaultsAreNotSharedBetweenAlerts(t *testing.T) {
	app := newApp(t, func(cfg *alerts.Config) {
		cfg.Kinds = append(cfg.Kinds, alerts.Kind{Name: "nested", Defaults: map[string]any{"icon": map[string]any{"name": "star"}}})
	})
	app.handler = func(r *web.Request) *web.Response {
		first, _ := alerts.Make(r, "nested", nil)
		first.Set("icon.name", "moon")
		second, _ := alerts.Make(r, "nested", nil)
		if got, _ := second.Get("icon.name"); got != "star" {
			t.Errorf("second icon.name = %v", got)
		}

		return nil
	}
	app.Get("/run")
}

func TestMakeAndPushFailForAnUnknownKindOrWithoutABag(t *testing.T) {
	app := newApp(t)
	app.handler = func(r *web.Request) *web.Response {
		_, err := alerts.Push(r, "missing", nil)
		var kindErr *alerts.KindError
		if !errors.Is(err, alerts.ErrUnknownKind) || !errors.As(err, &kindErr) || kindErr.Name != "missing" {
			t.Errorf("err = %v", err)
		}
		if want := `alerts: unknown kind "missing": register it in Config.Kinds`; err.Error() != want {
			t.Errorf("message = %q", err.Error())
		}

		return nil
	}
	app.Get("/run")

	if _, err := alerts.Push(context.Background(), "bare", nil); !errors.Is(err, alerts.ErrNoBag) {
		t.Fatalf("Push without a bag: %v", err)
	}
	if err := (&alerts.Alert{}).Push(context.Background()); !errors.Is(err, alerts.ErrNoBag) {
		t.Fatalf("Alert.Push without a bag: %v", err)
	}
	if _, err := alerts.Abandon(context.Background(), "k"); !errors.Is(err, alerts.ErrNoBag) {
		t.Fatalf("Abandon without a bag: %v", err)
	}
}

func TestAttributesUseDotPaths(t *testing.T) {
	app := newApp(t)
	app.handler = func(r *web.Request) *web.Response {
		alert, _ := alerts.Make(r, "bare", map[string]any{"foo": "bar", "baz": map[string]any{"qux": 1}, "quux": "x"})

		if got, ok := alert.Get("baz.qux"); !ok || got != 1 {
			t.Errorf("Get(baz.qux) = %v, %v", got, ok)
		}
		if _, ok := alert.Get("missing"); ok {
			t.Error("Get(missing) found a value")
		}
		if _, ok := alert.Get("foo.deeper"); ok {
			t.Error("Get through a string found a value")
		}

		alert.Set("baz.new", true).Set("foo", "replaced").Set("foo.child", 2)
		if got, _ := alert.Get("baz.new"); got != true {
			t.Errorf("baz.new = %v", got)
		}
		if got, _ := alert.Get("foo.child"); got != 2 {
			t.Errorf("foo.child = %v (a value on the path that is not a map is replaced)", got)
		}

		want := map[string]any{"baz": map[string]any{"qux": 1}, "quux": "x", "nope": nil}
		if got := alert.Only("baz.qux", "quux", "nope"); !reflect.DeepEqual(got, want) {
			t.Errorf("Only = %v, want %v", got, want)
		}

		copied := alert.Map()
		copied["foo"] = "changed"
		if got, _ := alert.Get("foo"); got == "changed" {
			t.Error("Map returned the alert's own map")
		}

		return nil
	}
	app.Get("/run")
}

func TestAlertEncodesToItsAttributesOnly(t *testing.T) {
	app := newApp(t)
	app.handler = func(r *web.Request) *web.Response {
		alert, _ := alerts.Make(r, "styled", map[string]any{"text": "Hi"})
		alert.PersistAs("key")
		encoded, err := json.Marshal(alert)
		if err != nil || string(encoded) != `{"color":"gray","icon":"check","text":"Hi"}` {
			t.Errorf("json = %s, %v", encoded, err)
		}

		return nil
	}
	app.Get("/run")
}

func TestHTMLRendersWithTheKindFunctionOrView(t *testing.T) {
	app := newApp(t)
	app.handler = func(r *web.Request) *web.Response {
		plain, _ := alerts.Make(r, "plain", map[string]any{"text": "a<b"})
		if html, err := plain.HTML(r); err != nil || html != template.HTML("<p>a<b</p>") {
			t.Errorf("function render = %q, %v (the function owns its escaping)", html, err)
		}
		styled, _ := alerts.Make(r, "styled", map[string]any{"text": "a<b"})
		if html, err := styled.HTML(r); err != nil || html != template.HTML(`<i class="gray">a&lt;b</i>`) {
			t.Errorf("view render = %q, %v", html, err)
		}

		return nil
	}
	app.Get("/run")
}

func TestHTMLFailsForAKindWithoutViewOrFunction(t *testing.T) {
	app := newApp(t)
	app.handler = func(r *web.Request) *web.Response {
		alert, _ := alerts.Make(r, "bare", nil)
		_, err := alert.HTML(r)
		if !errors.Is(err, alerts.ErrNoRenderer) {
			t.Errorf("err = %v", err)
		}
		if want := `alerts: kind "bare" has no view or render function`; err == nil || err.Error() != want {
			t.Errorf("message = %v", err)
		}

		return nil
	}
	app.Get("/run")
}
