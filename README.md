# Alerts

[![Tests](https://github.com/Laragopher/alerts/actions/workflows/tests.yml/badge.svg?branch=0.x)](https://github.com/Laragopher/alerts/actions/workflows/tests.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/laragopher/alerts.svg)](https://pkg.go.dev/github.com/laragopher/alerts)
[![Go Version](https://img.shields.io/github/go-mod/go-version/Laragopher/alerts)](go.mod)
[![License](https://img.shields.io/github/license/Laragopher/alerts)](LICENSE.md)

Alerts for Laravel Go: push alerts from the backend, render them in views, JSON or Inertia.

```go
import "github.com/laragopher/alerts"

func store(r *web.Request) *web.Response {
	alerts.Push(r, "success", map[string]any{"text": "Your profile was saved."})

	return web.Redirect("/profile")
}
```

## Keep this package free

[![](https://raw.githubusercontent.com/Laragear/Alerts/HEAD/.github/assets/support.png)](https://github.com/sponsors/DarkGhostHunter)

Your support allows me to keep this package free, up-to-date and maintainable. Alternatively, you can **spread the word on social media**.

## Requirements

* Go 1.27 or later
* Laravel Go (`go.laravel.com`) v0.7.0

## Installation

```shell
go get github.com/laragopher/alerts
```

Then list the package in your application options, with the kinds of alert you push:

```go
import (
	laravel "go.laravel.com"

	"github.com/laragopher/alerts"
)

app, err := laravel.New(laravel.Options{
	Packages: []laravel.Package{alerts.New(func(cfg *alerts.Config) {
		cfg.Kinds = []alerts.Kind{
			{Name: "success", Defaults: map[string]any{"icon": "check"}, View: "alerts.success"},
			{Name: "error", View: "alerts.error"},
		}
	})},
})
```

The package adds two middleware by itself: one in the global stack that gives each request its own alert bag, so you can push from web, API and bare routes, and one in the web stack, after the session starts, that keeps alerts in the session. Nothing else is needed.

## Kinds

PHP alerts are classes. Go alerts are data, and a `Kind` says how an alert of that name looks:

| Field      | Meaning                                                                                               |
|------------|-------------------------------------------------------------------------------------------------------|
| `Name`     | The name you push with, and filter by in views.                                                       |
| `Defaults` | Attributes every alert of the kind starts with. The attributes you push override them.                |
| `View`     | A view that renders the alert. It receives the attributes as its data.                                |
| `Render`   | A function that renders the alert instead of `View`. It returns `template.HTML`, so it owns escaping. |

A kind with neither `View` nor `Render` can be pushed and sent as JSON, but rendering it returns an error matching `alerts.ErrNoRenderer`. A kind view is a normal Laravel Go view:

```html
{{/* resources/views/alerts/success.html */}}
<div class="alert alert-success">{{.icon}} {{.text}}</div>
```

## Pushing alerts

`Push()` takes the request (or any context derived from it), the kind name and the attributes. It returns the alert, or an error for an unknown kind or a context with no bag (`alerts.ErrUnknownKind`, `alerts.ErrNoBag`):

```go
alert, err := alerts.Push(r, "success", map[string]any{"text": "Saved."})
```

Use `Make()` to build an alert without adding it, and `alert.Push(ctx)` to add it later. Pushing the same alert twice does nothing.

Attributes are read and written with dot paths:

```go
alert.Set("link.url", "/profile")
url, ok := alert.Get("link.url")
subset := alert.Only("text", "link.url") // map[string]any{"text": ..., "link": {"url": ...}}
all := alert.Map()                       // a copy
```

An alert encodes to JSON as its attributes only.

### Persistence

Persistent alerts stay in the session across requests until another alert uses the same key, or you abandon them:

```go
alert, _ := alerts.Push(r, "error", map[string]any{"text": "The disk is full."})
alert.PersistAs("disk.full")

alerts.Abandon(r, "disk.full") // true when there was one
```

Pushing a second alert with the same key replaces the first one, in the same request or in a later one. An empty key makes the alert not persistent. `PersistAs()` works before and after the alert is pushed.

### Notifications

Return an `alerts.Message` from a notification, and any recipient value receives it as an alert in the current request. The notification must be sent with the request as its context:

```go
func (n Saved) Messages(context.Context, any) (notification.Messages, error) {
	return notification.Messages{Channels: []any{alerts.Message{Kind: "success", Attrs: map[string]any{"text": "Saved."}}}}, nil
}

err := notification.Send(r, Saved{}, "anyone")
```

Outside a request, such as a queued notification, the channel returns `alerts.ErrOutsideRequest`.

## Rendering

Views call the `alerts` function. It renders the `alerts::container` view with every alert, or nothing when there are none:

```html
<main>
	{{alerts}}
	{{alerts "success" "error"}} {{/* only these kinds */}}
</main>
```

To change the wrapper, put your own `resources/views/vendor/alerts/container.html` in the application. It receives `.Alerts`, a list of the rendered alerts. In Go, `alerts.Container(ctx, kinds...)` does the same.

Alerts render in this order: persistent first, then the ones flashed by a redirect, then the ones pushed in this request.

## Session

Alerts pushed in a request that ends in a redirect are flashed to the next request. If the response is not a redirect, they were already rendered and are dropped. Persistent alerts are always kept. A request without a session, such as an API route, pushes and renders alerts for that request only.

The session stores each alert as JSON: its kind, key and attributes. Numbers come back as `float64`, as with any JSON session value. A stored alert whose kind is no longer registered is dropped with a warning in the log.

## JSON

The `alerts.JSON` middleware adds the alerts to a successful (2xx) JSON response that is an object, as a list of the alerts' attributes:

```go
route.Get("/status", status).Middleware(alerts.JSON{})
route.Get("/status", status).Middleware(alerts.JSON{Key: "meta.alerts"})
```

```json
{"ok": true, "_alerts": [{"text": "Saved."}]}
```

The key is a dot path, an existing value at that key is replaced, and an empty list is sent as `[]`. Responses that are not JSON, not 2xx, or not an object are left as they are. The encoder sorts the keys of the object and keeps big integers exact.

## Inertia

The `alerts.Inertia` middleware shares the alerts as an Inertia prop. Use it on routes that run `inertia.Middleware`, which must be in the stack:

```go
route.Get("/home", home).Middleware(alerts.Inertia{Key: "flash"})
```

The prop is read when the page renders, so alerts pushed by the handler are included, and it is `[]` when there are none. A route without `inertia.Middleware` panics, as `inertia.Share` does.

## Configuration

Nothing reads the environment: the settings are the same on every machine. Change them with the functions you give to `alerts.New()`.

| Setting   | Source | Default   | Meaning                                                                                        |
|-----------|--------|-----------|------------------------------------------------------------------------------------------------|
| `Session` | code   | `true`    | Store alerts in the session. When `false`, the package adds no session middleware.             |
| `Key`     | code   | `_alerts` | The session key, and the default key of the JSON and Inertia middleware. It must not be empty. |
| `Kinds`   | code   | none      | The kinds of alert. Names must be unique and not empty.                                        |

An invalid setting stops the application from starting. `alerts.From(ctx)` returns a copy of the resolved settings.

## Testing

`alerts.NewFake(t, ctx)` installs a fake in the application, such as `client.Context()` of `laraveltest`. It records every alert the application pushes, and keeps them after the request, which flushes its bag. Alerts restored from the session are not recorded. A second fake in one application fails the test.

```go
fake := alerts.NewFake(t, client.Context())

client.Post("/profile", form)

fake.AssertNotEmpty()
fake.AssertHas(2)
fake.AssertPersisted("disk.full")
fake.Assert().With("text", "Saved.").Unique()
fake.Assert().Persisted().With("icon", "check").Exists()
fake.Assert().Where(func(a *alerts.Alert) bool { return a.Kind() == "error" }).Missing()
```

The fake takes a small interface, `alerts.TB` (`Helper()` and `Fatalf()`), so the package never imports `testing`. Failure messages keep the PHP wording.

| Fake                                                                       | Builder                                                                 |
|----------------------------------------------------------------------------|-------------------------------------------------------------------------|
| `AssertEmpty()`, `AssertNotEmpty()`, `AssertHasOne()`, `AssertHas(n)`      | `With(path, want)`, `Where(func)`, `Persisted()`, `NotPersisted()`      |
| `AssertPersisted(key)`, `AssertHasPersistent()`, `AssertHasNoPersistent()` | `PersistedAs(keys...)`, `Exists()`, `Missing()`, `Unique()`, `Count(n)` |

## Differences from the PHP package

This port follows Laravel Go idioms where they diverge from PHP Laravel. The biggest change: an alert is data plus a registered kind, not a class, and the bag lives in the request context, not in a container singleton. That is why the Octane notes do not apply.

Dropped:

* The `alert:create` generator (kinds are data, and Laravel Go has no public generator helpers).
* `pushWhen()` and `pushUnless()` (use an `if`), and the `Optional` null object they return.
* The Blade component `<x-alerts-container>` (replaced by `{{alerts}}`), and its `class` attribute merging (override the container view).
* The `Alert` facade, `Macroable`, `Conditionable`, `Tappable`, `Dumpable`, `InteractsWithData`, the `Arrayable`, `Jsonable` and `Htmlable` interfaces, and the magic property access (use `Get()`, `Set()`, `Only()`, `Map()`).
* `fill()` and the instance `abandon()` (the attributes are given to `Push()`; use `alerts.Abandon()`), and the `getDefaults()` override point (use `Kind.Defaults`).
* Config publishing (there is none in Laravel Go; override the views instead), the `alerts.json` and `alerts.inertia` route aliases (use the middleware types), and Laravel Boost guidelines.
* The `AlertChannel` type and "already set in the bag" errors (a message is a value, not an instance), and the custom message argument of the test builder's `exists()`, `missing()`, `unique()` and `count()`.
* PHP-serialized sessions: the session holds JSON, so alerts stored by the PHP package are not read.

Fixed bugs (upstream PRs: [bag persistence #47](https://github.com/Laragear/Alerts/pull/47), [tags #48](https://github.com/Laragear/Alerts/pull/48), [alert:create #49](https://github.com/Laragear/Alerts/pull/49), [channel message #50](https://github.com/Laragear/Alerts/pull/50), [container filter #51](https://github.com/Laragear/Alerts/pull/51), [README #52](https://github.com/Laragear/Alerts/pull/52)):

* The bag's `persisted` map became stale after `flush()`, so a later `abandon()` could remove an unrelated alert. The persistence key is now a field of the alert.
* Calling `persistAs()` twice with the same key deleted the alert, and re-keying left the old key mapped. Both keep the alert.
* A falsy key such as `"0"` was lost when the session was reloaded. Only an empty key means "not persistent".
* `persistAs()` on an alert that was not pushed yet threw a PHP `Error`. It sets the key, and the alert replaces the one with that key when pushed.
* The unused `tags` setting passed to the bag by the service provider is gone.
* The generated alert class and view of `alert:create` never rendered, and its exit code was inverted (not applicable: the command is dropped).
* The README of the PHP package documents APIs that do not exist (a static `abandon()`, `fromJson()`, `assertPersistentCount()`). The static form exists here as `alerts.Abandon()`.
* The container filter never matched a class with a leading backslash, and `filter=""` hid every alert. Kinds are matched by exact name, and no filter shows all.

Other changes:

* The JSON middleware only changes JSON objects. PHP replaced a list or a scalar body.
* The test fake is a value you install with `NewFake()`, not a facade swap.
* A stored alert of an unknown kind is dropped with a warning instead of failing the request.
* Error messages follow Go style: lowercase, prefixed with `alerts:`, no trailing period.

## Security

If you discover any security-related issues, please report them privately through the repository's security advisories instead of using the public issue tracker.

# License

This specific package version is licensed under the terms of the [MIT License](LICENSE.md), at the time of publishing.

[Laravel](https://laravel.com) is a Trademark of [Taylor Otwell](https://github.com/TaylorOtwell/). Copyright © 2011–2026 Laravel LLC.
