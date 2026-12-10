package alerts_test

import (
	"fmt"
	"testing"

	"go.laravel.com/web"

	"github.com/laragopher/alerts"
)

// recorder is a TB that records the failure messages instead of stopping.
type recorder struct{ failures []string }

func (*recorder) Helper() {}

func (r *recorder) Fatalf(format string, args ...any) {
	r.failures = append(r.failures, fmt.Sprintf(format, args...))
}

// fakeApp installs a fake that reports to a recorder, pushes the alerts in a
// request, and returns both.
func fakeApp(t *testing.T, push func(r *web.Request)) (*alerts.Fake, *recorder) {
	t.Helper()
	app := newApp(t)
	rec := &recorder{}
	fake := alerts.NewFake(rec, app.Context())
	app.handler = func(r *web.Request) *web.Response {
		push(r)

		return nil
	}
	app.Get("/run")

	return fake, rec
}

// assertFails runs the assertion and checks that it reported exactly message.
func assertFails(t *testing.T, rec *recorder, message string, assertion func()) {
	t.Helper()
	rec.failures = nil
	assertion()
	if len(rec.failures) != 1 || rec.failures[0] != message {
		t.Errorf("failures = %q, want [%q]", rec.failures, message)
	}
}

// assertPasses runs the assertion and checks that it reported nothing.
func assertPasses(t *testing.T, rec *recorder, assertion func()) {
	t.Helper()
	rec.failures = nil
	assertion()
	if len(rec.failures) != 0 {
		t.Errorf("failures = %q", rec.failures)
	}
}

func TestTheFakeKeepsEveryPushedAlertAfterTheRequestFlushedItsBag(t *testing.T) {
	fake, _ := fakeApp(t, func(r *web.Request) { _, _ = pushOne(r, "one") })
	if got := fake.Alerts(); len(got) != 1 {
		t.Fatalf("alerts = %v", got)
	}
}

func TestTheFakeDoesNotRecordAlertsRestoredFromTheSession(t *testing.T) {
	app := newApp(t)
	fake := alerts.NewFake(t, app.Context())
	app.handler = func(r *web.Request) *web.Response {
		alert, _ := pushOne(r, "kept")
		alert.PersistAs("k")

		return nil
	}
	app.Get("/run")
	app.Get("/run")
	fake.AssertHas(2) // one pushed per request; the restored copy is not counted
}

func TestSecondFakeInOneApplicationFailsTheTest(t *testing.T) {
	app := newApp(t)
	alerts.NewFake(t, app.Context())
	rec := &recorder{}
	alerts.NewFake(rec, app.Context())
	if len(rec.failures) != 1 {
		t.Fatalf("failures = %q", rec.failures)
	}
}

func TestEmptyAndNotEmptyAssertions(t *testing.T) {
	fake, rec := fakeApp(t, func(*web.Request) {})
	assertPasses(t, rec, fake.AssertEmpty)
	assertFails(t, rec, "Failed to assert that there is any alert.", fake.AssertNotEmpty)

	fake, rec = fakeApp(t, func(r *web.Request) { _, _ = pushOne(r, "one") })
	assertPasses(t, rec, fake.AssertNotEmpty)
	assertFails(t, rec, "Failed to assert that there is no alerts.", fake.AssertEmpty)
}

func TestCountAssertions(t *testing.T) {
	fake, rec := fakeApp(t, func(r *web.Request) { _, _ = pushOne(r, "one"); _, _ = pushOne(r, "two") })
	assertPasses(t, rec, func() { fake.AssertHas(2) })
	assertFails(t, rec, "Failed to assert that [2] alerts match the expected [3] count.", func() { fake.AssertHas(3) })
	assertFails(t, rec, "Failed to assert that there is only one alert.", fake.AssertHasOne)

	fake, rec = fakeApp(t, func(r *web.Request) { _, _ = pushOne(r, "one") })
	assertPasses(t, rec, fake.AssertHasOne)
}

func TestPersistentAssertions(t *testing.T) {
	fake, rec := fakeApp(t, func(r *web.Request) {
		alert, _ := pushOne(r, "one")
		alert.PersistAs("foo")
		_, _ = pushOne(r, "two")
	})
	assertPasses(t, rec, func() { fake.AssertPersisted("foo") })
	assertPasses(t, rec, fake.AssertHasPersistent)
	assertFails(t, rec, "Failed to assert that [1] persistent alerts exist.", func() { fake.AssertPersisted("bar") })
	assertFails(t, rec, "Failed to assert that there is no persistent alerts.", fake.AssertHasNoPersistent)

	fake, rec = fakeApp(t, func(r *web.Request) { _, _ = pushOne(r, "one") })
	assertPasses(t, rec, fake.AssertHasNoPersistent)
	assertFails(t, rec, "Failed to assert that there is any persistent alert.", fake.AssertHasPersistent)
}

func TestBuilderFiltersByAttributesAndPredicates(t *testing.T) {
	fake, rec := fakeApp(t, func(r *web.Request) {
		_, _ = alerts.Push(r, "bare", map[string]any{"foo": "bar", "n": map[string]any{"deep": 1}})
		_, _ = alerts.Push(r, "bare", map[string]any{"foo": "bar"})
		_, _ = alerts.Push(r, "bare", map[string]any{"foo": "baz"})
	})
	assertPasses(t, rec, func() { fake.Assert().With("foo", "bar").Count(2) })
	assertPasses(t, rec, func() { fake.Assert().With("foo", "baz").Unique() })
	assertPasses(t, rec, func() { fake.Assert().With("n.deep", 1).Unique() })
	assertPasses(t, rec, func() { fake.Assert().With("foo", "bar").With("n.deep", 1).Exists() })
	assertPasses(t, rec, func() { fake.Assert().With("foo", "qux").Missing() })
	assertPasses(t, rec, func() {
		fake.Assert().Where(func(a *alerts.Alert) bool { return a.Kind() == "bare" }).Count(3)
	})
	assertFails(t, rec, "Failed to assert that at least one alert matches the expectations.", func() {
		fake.Assert().With("foo", "qux").Exists()
	})
	assertFails(t, rec, "Failed to assert that no alert matches the expectations.", func() {
		fake.Assert().With("foo", "bar").Missing()
	})
	assertFails(t, rec, "Failed to assert that there is only one alert.", func() { fake.Assert().With("foo", "bar").Unique() })
	assertFails(t, rec, "Failed to assert that [1] alerts match the expected [2] count.", func() {
		fake.Assert().With("foo", "baz").Count(2)
	})
}

func TestBuilderFiltersByPersistence(t *testing.T) {
	fake, rec := fakeApp(t, func(r *web.Request) {
		one, _ := pushOne(r, "one")
		one.PersistAs("foo")
		two, _ := pushOne(r, "two")
		two.PersistAs("bar")
		_, _ = pushOne(r, "three")
	})
	assertPasses(t, rec, func() { fake.Assert().Persisted().Count(2) })
	assertPasses(t, rec, func() { fake.Assert().NotPersisted().Unique() })
	assertPasses(t, rec, func() { fake.Assert().PersistedAs("foo", "bar") })
	assertPasses(t, rec, func() { fake.Assert().PersistedAs("foo") })
	assertFails(t, rec, "Failed to assert that [3] persistent alerts exist.", func() { fake.Assert().PersistedAs("foo", "bar", "baz") })
	assertFails(t, rec, "Failed to assert that [1] persistent alerts exist.", func() { fake.Assert().PersistedAs("baz") })
	assertFails(t, rec, "Failed to assert that [2] alerts match the expected [1] count.", func() { fake.Assert().Persisted().Count(1) })
}
