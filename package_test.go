package alerts_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/laragopher/alerts"
	"github.com/laragopher/metatesting"
)

func TestConfigDefaults(t *testing.T) {
	app := newApp(t, func(cfg *alerts.Config) { cfg.Kinds = nil })
	want := alerts.Config{Session: true, Key: "_alerts"}
	if got := alerts.From(app.Context()); !reflect.DeepEqual(got, want) {
		t.Fatalf("Config = %+v, want %+v", got, want)
	}
}

func TestFromReturnsACopyOfTheKinds(t *testing.T) {
	app := newApp(t)
	cfg := alerts.From(app.Context())
	cfg.Kinds[0].Name = "changed"
	if got := alerts.From(app.Context()).Kinds[0].Name; got != "plain" {
		t.Fatalf("the settings changed: %q", got)
	}
}

func TestConfigureFunctionsChangeTheDefaults(t *testing.T) {
	app := newApp(t, func(cfg *alerts.Config) { cfg.Key = "notices"; cfg.Session = false })
	cfg := alerts.From(app.Context())
	if cfg.Key != "notices" || cfg.Session {
		t.Fatalf("Config = %+v", cfg)
	}
}

func TestInvalidSettingsStopTheApplicationFromStarting(t *testing.T) {
	cases := map[string]struct {
		configure func(*alerts.Config)
		want      string
	}{
		"empty key":      {func(cfg *alerts.Config) { cfg.Key = "" }, "alerts: Config.Key must not be empty"},
		"nameless kind":  {func(cfg *alerts.Config) { cfg.Kinds = []alerts.Kind{{}} }, "alerts: Config.Kinds[0].Name must not be empty"},
		"duplicate kind": {func(cfg *alerts.Config) { cfg.Kinds = []alerts.Kind{{Name: "a"}, {Name: "a"}} }, `alerts: Config.Kinds[1].Name "a" is already used by another kind`},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := metatesting.Start(t, nil, alerts.New(tc.configure))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestThePackageStartsWithItsDefaults(t *testing.T) {
	if err := metatesting.Start(t, nil, alerts.New()); err != nil {
		t.Fatal(err)
	}
}
