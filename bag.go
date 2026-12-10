package alerts

import (
	"context"
	"slices"
	"sync"
)

// bagKey is the context key of a request's [Bag].
type bagKey struct{}

// Bag holds the alerts of one request, in the order they were pushed. Each
// request gets its own, so alerts never leak between requests. It is safe for
// use by several goroutines.
type Bag struct {
	mu       sync.Mutex
	alerts   []*Alert
	settings *settings
}

// BagFrom returns the bag of the request that ctx carries, or [ErrNoBag].
func BagFrom(ctx context.Context) (*Bag, error) {
	bag, ok := ctx.Value(bagKey{}).(*Bag)
	if !ok {
		return nil, ErrNoBag
	}

	return bag, nil
}

// Add puts the alert in the bag, replacing any other alert with the same
// persistence key. It does nothing when the alert is already in the bag.
func (b *Bag) Add(alert *Alert) {
	b.add(alert, true)
}

// add puts the alert in the bag. The alerts the application pushes are
// recorded by the installed [Fake]; the ones restored from the session are not.
func (b *Bag) add(alert *Alert, record bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if alert.bag == b {
		return
	}
	alert.bag = b
	b.replaceKey(alert)
	b.alerts = append(b.alerts, alert)
	if fake := b.settings.fake.Load(); record && fake != nil {
		fake.record(alert)
	}
}

// replaceKey removes every other alert that has the persistence key of alert.
// The caller holds the lock.
func (b *Bag) replaceKey(alert *Alert) {
	if alert.key == "" {
		return
	}
	b.alerts = slices.DeleteFunc(b.alerts, func(other *Alert) bool {
		return other != alert && other.key == alert.key
	})
}

// Alerts returns the alerts in the bag, in order.
func (b *Bag) Alerts() []*Alert {
	b.mu.Lock()
	defer b.mu.Unlock()

	return slices.Clone(b.alerts)
}

// Abandon removes the persistent alert with the key, and reports whether there
// was one.
func (b *Bag) Abandon(key string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if key == "" {
		return false
	}
	before := len(b.alerts)
	b.alerts = slices.DeleteFunc(b.alerts, func(alert *Alert) bool {
		if alert.key != key {
			return false
		}
		alert.bag = nil

		return true
	})

	return len(b.alerts) < before
}

// HasPersistent reports whether the bag has a persistent alert with the key.
func (b *Bag) HasPersistent(key string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	return key != "" && slices.ContainsFunc(b.alerts, func(alert *Alert) bool { return alert.key == key })
}

// Flush removes every alert from the bag.
func (b *Bag) Flush() {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, alert := range b.alerts {
		alert.bag = nil
	}
	b.alerts = nil
}

// Abandon removes the persistent alert with the key from the request's bag,
// and reports whether there was one. It returns [ErrNoBag] when ctx has no bag.
func Abandon(ctx context.Context, key string) (bool, error) {
	bag, err := BagFrom(ctx)
	if err != nil {
		return false, err
	}

	return bag.Abandon(key), nil
}
