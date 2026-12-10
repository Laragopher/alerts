package alerts_test

import (
	"sync"
	"testing"

	"go.laravel.com/web"

	"github.com/laragopher/alerts"
)

// inRequest runs check inside a request, with the request's bag.
func inRequest(t *testing.T, check func(r *web.Request, bag *alerts.Bag)) {
	t.Helper()
	app := newApp(t)
	ran := false
	app.handler = func(r *web.Request) *web.Response {
		bag, err := alerts.BagFrom(r)
		if err != nil {
			t.Errorf("BagFrom: %v", err)
			return nil
		}
		ran = true
		check(r, bag)

		return nil
	}
	app.Get("/run")
	if !ran {
		t.Fatal("the handler did not run")
	}
}

func TestBagKeepsAlertsInPushOrderAndFlushEmptiesIt(t *testing.T) {
	inRequest(t, func(r *web.Request, bag *alerts.Bag) {
		first, _ := alerts.Push(r, "bare", nil)
		second, _ := alerts.Push(r, "bare", nil)
		if got := bag.Alerts(); len(got) != 2 || got[0] != first || got[1] != second {
			t.Errorf("alerts = %v", got)
		}
		bag.Flush()
		if len(bag.Alerts()) != 0 {
			t.Error("Flush left alerts")
		}
		// A flushed alert is free to be pushed again.
		_ = first.Push(r)
		if len(bag.Alerts()) != 1 {
			t.Error("a flushed alert could not be pushed again")
		}
	})
}

func TestAbandonRemovesThePersistentAlertOnce(t *testing.T) {
	inRequest(t, func(r *web.Request, bag *alerts.Bag) {
		keep, _ := alerts.Push(r, "bare", nil)
		gone, _ := alerts.Push(r, "bare", nil)
		gone.PersistAs("foo")

		if bag.Abandon("unknown") || bag.Abandon("") {
			t.Error("Abandon of an unknown or empty key returned true")
		}
		if !bag.HasPersistent("foo") {
			t.Error("HasPersistent(foo) = false")
		}
		if abandoned, err := alerts.Abandon(r, "foo"); err != nil || !abandoned {
			t.Errorf("Abandon(foo) = %v, %v", abandoned, err)
		}
		if bag.Abandon("foo") || bag.HasPersistent("foo") || bag.HasPersistent("") {
			t.Error("the abandoned key is still there")
		}
		if got := bag.Alerts(); len(got) != 1 || got[0] != keep {
			t.Errorf("alerts = %v", got)
		}
	})
}

// PHP bug B2: flush left the key map stale, so a later Abandon removed an
// unrelated alert.
func TestFlushForgetsPersistenceKeys(t *testing.T) {
	inRequest(t, func(r *web.Request, bag *alerts.Bag) {
		old, _ := alerts.Push(r, "bare", nil)
		old.PersistAs("a")
		bag.Flush()
		other, _ := alerts.Push(r, "bare", nil)

		if bag.HasPersistent("a") || bag.Abandon("a") {
			t.Error("a flushed key is still persistent")
		}
		if got := bag.Alerts(); len(got) != 1 || got[0] != other {
			t.Errorf("the unrelated alert was removed: %v", got)
		}
	})
}

// PHP bug B3: persisting twice with the same key deleted the alert.
func TestPersistingTwiceWithTheSameKeyKeepsTheAlert(t *testing.T) {
	inRequest(t, func(r *web.Request, bag *alerts.Bag) {
		alert, _ := alerts.Push(r, "bare", nil)
		alert.PersistAs("k").PersistAs("k")
		if got := bag.Alerts(); len(got) != 1 || got[0] != alert {
			t.Errorf("alerts = %v", got)
		}
	})
}

// PHP bug B4: re-keying left the old key mapped to the alert.
func TestPersistingUnderAnotherKeyForgetsTheFirstKey(t *testing.T) {
	inRequest(t, func(r *web.Request, bag *alerts.Bag) {
		alert, _ := alerts.Push(r, "bare", nil)
		alert.PersistAs("a").PersistAs("b")
		if bag.HasPersistent("a") || bag.Abandon("a") || !bag.HasPersistent("b") || alert.Key() != "b" {
			t.Errorf("keys: a=%v b=%v key=%q", bag.HasPersistent("a"), bag.HasPersistent("b"), alert.Key())
		}
		alert.PersistAs("")
		if alert.Key() != "" || bag.HasPersistent("b") {
			t.Error("an empty key did not make the alert not persistent")
		}
	})
}

// PHP bug B6: persisting an alert that was not pushed yet threw an Error.
func TestPersistingBeforePushingWorks(t *testing.T) {
	inRequest(t, func(r *web.Request, bag *alerts.Bag) {
		earlier, _ := alerts.Push(r, "bare", nil)
		earlier.PersistAs("k")
		alert, _ := alerts.Make(r, "bare", nil)
		if alert.PersistAs("k").Key() != "k" {
			t.Error("the key was not set")
		}
		_ = alert.Push(r)
		if got := bag.Alerts(); len(got) != 1 || got[0] != alert {
			t.Errorf("the same key did not replace the earlier alert: %v", got)
		}
	})
}

func TestSameKeyReplacesThePreviousAlert(t *testing.T) {
	inRequest(t, func(r *web.Request, bag *alerts.Bag) {
		first, _ := alerts.Push(r, "bare", nil)
		first.PersistAs("k")
		last, _ := alerts.Push(r, "bare", nil)
		last.PersistAs("k")
		if got := bag.Alerts(); len(got) != 1 || got[0] != last {
			t.Errorf("alerts = %v", got)
		}
	})
}

func TestBagIsSafeForParallelPushes(t *testing.T) {
	inRequest(t, func(r *web.Request, bag *alerts.Bag) {
		var wg sync.WaitGroup
		for i := 0; i < 8; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				alert, _ := alerts.Push(r, "bare", nil)
				alert.PersistAs("same")
				_ = bag.Alerts()
			}()
		}
		wg.Wait()
		if got := len(bag.Alerts()); got != 1 {
			t.Errorf("%d alerts, want 1: the key is shared", got)
		}
	})
}
