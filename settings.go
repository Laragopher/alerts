package alerts

import (
	"context"
	"html/template"
	"slices"
	"sync/atomic"

	laravel "go.laravel.com"
)

// Kind defines one sort of alert: its name, the attributes every alert of it
// starts with, and how it renders. It replaces the alert classes of the PHP
// package.
type Kind struct {
	// Name identifies the kind in [Push], in the session and in the filter of
	// the alerts view function. It must not be empty.
	Name string
	// Defaults are the attributes every alert of the kind starts with. The
	// attributes given to [Push] override them.
	Defaults map[string]any
	// View is the name of the view that renders an alert, such as
	// "alerts.success". It receives the alert's attributes as its data.
	View string
	// Render renders an alert instead of View. It owns the escaping of the
	// HTML it returns.
	Render func(ctx context.Context, alert *Alert) (template.HTML, error)
}

// Config holds every setting of the package. Each application changes the
// defaults with the functions it gives to [New]. No setting reads the
// environment: all of them are the same on every machine.
type Config struct {
	// Session stores the alerts in the session, so they survive redirects and
	// persistent alerts survive requests. It is true by default. When it is
	// false the package adds no session middleware.
	Session bool
	// Key is the session key of the stored alerts, and the default key the
	// [JSON] and [Inertia] middleware write to. It is "_alerts" by default.
	Key string
	// Kinds lists the kinds of alert the application pushes. There are none by
	// default.
	Kinds []Kind
}

// settings is the services value of the package: the resolved [Config], its
// kinds by name and the installed [Fake]. Only the fake changes after
// [Package.Register] stores it.
type settings struct {
	cfg   Config
	kinds map[string]Kind
	fake  atomic.Pointer[Fake]
}

// defaults returns the package defaults, the one place they are written.
func defaults() Config {
	return Config{Session: true, Key: "_alerts"}
}

// From returns a copy of the resolved [Config] of the application that ctx
// carries. It panics when the package is not installed, like
// [laravel.ServicesOf].
func From(ctx context.Context) Config {
	cfg := laravel.ServicesOf[*settings](ctx).cfg
	cfg.Kinds = slices.Clone(cfg.Kinds)

	return cfg
}
