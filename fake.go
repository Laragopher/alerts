package alerts

import (
	"context"
	"reflect"
	"slices"
	"sync"

	laravel "go.laravel.com"
)

// TB is the part of testing.TB the fake needs, so the package never imports
// testing.
type TB interface {
	Helper()
	Fatalf(format string, args ...any)
}

// Fake records every alert the application pushes, and keeps them after the
// request ends and its bag is flushed, so a test can assert on them.
type Fake struct {
	t     TB
	mu    sync.Mutex
	added []*Alert
}

// NewFake installs a fake in the application that ctx carries, such as
// laraveltest's client.Context(). It fails the test when a fake is already
// installed. Alerts restored from the session are not recorded, only the ones
// pushed.
func NewFake(t TB, ctx context.Context) *Fake {
	t.Helper()
	fake := &Fake{t: t}
	if !laravel.ServicesOf[*settings](ctx).fake.CompareAndSwap(nil, fake) {
		t.Fatalf("alerts: a fake is already installed in this application")
	}

	return fake
}

// record keeps an alert the application pushed.
func (f *Fake) record(alert *Alert) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.added = append(f.added, alert)
}

// Alerts returns every alert pushed since the fake was installed, in order.
func (f *Fake) Alerts() []*Alert {
	f.mu.Lock()
	defer f.mu.Unlock()

	return slices.Clone(f.added)
}

// Assert starts a [Builder] over the pushed alerts.
func (f *Fake) Assert() *Builder {
	return &Builder{fake: f}
}

// AssertEmpty fails the test when an alert was pushed.
func (f *Fake) AssertEmpty() {
	f.t.Helper()
	if len(f.Alerts()) != 0 {
		f.t.Fatalf("Failed to assert that there is no alerts.")
	}
}

// AssertNotEmpty fails the test when no alert was pushed.
func (f *Fake) AssertNotEmpty() {
	f.t.Helper()
	if len(f.Alerts()) == 0 {
		f.t.Fatalf("Failed to assert that there is any alert.")
	}
}

// AssertHasOne fails the test unless exactly one alert was pushed.
func (f *Fake) AssertHasOne() {
	f.t.Helper()
	f.Assert().Unique()
}

// AssertHas fails the test unless exactly count alerts were pushed.
func (f *Fake) AssertHas(count int) {
	f.t.Helper()
	f.Assert().Count(count)
}

// AssertPersisted fails the test unless exactly one pushed alert has the
// persistence key.
func (f *Fake) AssertPersisted(key string) {
	f.t.Helper()
	f.Assert().PersistedAs(key)
}

// AssertHasPersistent fails the test when no pushed alert is persistent.
func (f *Fake) AssertHasPersistent() {
	f.t.Helper()
	if !f.Assert().Persisted().matches() {
		f.t.Fatalf("Failed to assert that there is any persistent alert.")
	}
}

// AssertHasNoPersistent fails the test when a pushed alert is persistent.
func (f *Fake) AssertHasNoPersistent() {
	f.t.Helper()
	if f.Assert().Persisted().matches() {
		f.t.Fatalf("Failed to assert that there is no persistent alerts.")
	}
}

// Builder filters the pushed alerts and asserts on what is left. Each filter
// narrows the previous ones.
type Builder struct {
	fake    *Fake
	filters []func(*Alert) bool
}

// With keeps the alerts whose attribute at the dot path equals want, compared
// with reflect.DeepEqual.
func (b *Builder) With(path string, want any) *Builder {
	b.filters = append(b.filters, func(alert *Alert) bool {
		got, ok := alert.Get(path)

		return ok && reflect.DeepEqual(got, want)
	})

	return b
}

// Where keeps the alerts the function accepts.
func (b *Builder) Where(accept func(*Alert) bool) *Builder {
	b.filters = append(b.filters, accept)

	return b
}

// Persisted keeps the persistent alerts.
func (b *Builder) Persisted() *Builder {
	return b.Where(func(alert *Alert) bool { return alert.Key() != "" })
}

// NotPersisted keeps the alerts that are not persistent.
func (b *Builder) NotPersisted() *Builder {
	return b.Where(func(alert *Alert) bool { return alert.Key() == "" })
}

// PersistedAs keeps the alerts whose persistence key is one of keys, and fails
// the test unless that leaves exactly one alert per key.
func (b *Builder) PersistedAs(keys ...string) {
	b.fake.t.Helper()
	b.Where(func(alert *Alert) bool { return slices.Contains(keys, alert.Key()) })
	if len(b.matching()) != len(keys) {
		b.fake.t.Fatalf("Failed to assert that [%d] persistent alerts exist.", len(keys))
	}
}

// Exists fails the test when no alert matches.
func (b *Builder) Exists() {
	b.fake.t.Helper()
	if !b.matches() {
		b.fake.t.Fatalf("Failed to assert that at least one alert matches the expectations.")
	}
}

// Missing fails the test when an alert matches.
func (b *Builder) Missing() {
	b.fake.t.Helper()
	if b.matches() {
		b.fake.t.Fatalf("Failed to assert that no alert matches the expectations.")
	}
}

// Unique fails the test unless exactly one alert matches.
func (b *Builder) Unique() {
	b.fake.t.Helper()
	if len(b.matching()) != 1 {
		b.fake.t.Fatalf("Failed to assert that there is only one alert.")
	}
}

// Count fails the test unless exactly count alerts match.
func (b *Builder) Count(count int) {
	b.fake.t.Helper()
	if got := len(b.matching()); got != count {
		b.fake.t.Fatalf("Failed to assert that [%d] alerts match the expected [%d] count.", got, count)
	}
}

// matches reports whether any alert passes every filter.
func (b *Builder) matches() bool {
	return len(b.matching()) > 0
}

// matching returns the pushed alerts that pass every filter.
func (b *Builder) matching() []*Alert {
	return slices.DeleteFunc(b.fake.Alerts(), func(alert *Alert) bool {
		return slices.ContainsFunc(b.filters, func(filter func(*Alert) bool) bool { return !filter(alert) })
	})
}
