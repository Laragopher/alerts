// Package alerts pushes alerts from the backend of a go.laravel.com
// application and delivers them to views, JSON responses and Inertia pages.
// List [New] in laravel.Options.Packages, define the kinds of alert in
// [Config.Kinds], then call [Push] with the request.
package alerts

import (
	"errors"
	"fmt"
	"io/fs"

	laravel "go.laravel.com"
)

// Package installs the alerts settings, views, middleware and notification
// channel in an application. List it in laravel.Options.Packages.
type Package struct {
	configure []func(*Config)
}

// New returns the package. Each configure function changes the package
// defaults.
func New(configure ...func(*Config)) *Package {
	return &Package{configure: configure}
}

// Register resolves the [Config]: the defaults, then the configure functions,
// then the validation. It stores the result as the application's services,
// registers the views, the alerts view function and the notification channel,
// and adds the middleware that gives each request its bag and, unless
// [Config.Session] is false, stores the alerts in the session. It returns an
// error that stops the application from starting when a setting is invalid.
func (p *Package) Register(app *laravel.Registrar) error {
	cfg := defaults()
	for _, configure := range p.configure {
		configure(&cfg)
	}
	if err := cfg.validate(); err != nil {
		return err
	}
	state := &settings{cfg: cfg, kinds: map[string]Kind{}}
	for _, kind := range cfg.Kinds {
		state.kinds[kind.Name] = kind
	}
	app.Services(state)

	files, err := fs.Sub(viewFiles, "views")
	if err != nil {
		return err
	}
	app.Views("alerts", files)
	app.ViewFuncs(viewFuncs)
	app.NotificationChannels(channel())
	app.Middleware(func(m *laravel.Middleware) {
		m.Global.Append(installer{state})
		if cfg.Session {
			m.Web.Append(sessionStore{})
		}
	})

	return nil
}

// validate checks the resolved settings and returns the first mistake, naming
// the setting.
func (c Config) validate() error {
	if c.Key == "" {
		return errors.New("alerts: Config.Key must not be empty")
	}
	seen := map[string]bool{}
	for i, kind := range c.Kinds {
		switch {
		case kind.Name == "":
			return fmt.Errorf("alerts: Config.Kinds[%d].Name must not be empty", i)
		case seen[kind.Name]:
			return fmt.Errorf("alerts: Config.Kinds[%d].Name %q is already used by another kind", i, kind.Name)
		}
		seen[kind.Name] = true
	}

	return nil
}
