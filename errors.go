package alerts

import (
	"errors"
	"fmt"
)

var (
	// ErrNoBag matches the error returned when a context carries no alert bag:
	// the package is not installed, or the context is not a request's.
	ErrNoBag = errors.New("alerts: no alert bag on this context: list alerts.New in Options.Packages, and pass the request or a context derived from it")

	// ErrUnknownKind matches the error returned when an alert names a kind that
	// is not in [Config.Kinds]. The error itself is a [*KindError].
	ErrUnknownKind = errors.New("alerts: unknown kind")

	// ErrNoRenderer matches the error returned when a kind has neither a View
	// nor a Render function. The error itself is a [*KindError].
	ErrNoRenderer = errors.New("alerts: the kind has no view or render function")

	// ErrOutsideRequest is returned by the notification channel when it sends
	// outside a request, such as from a queued notification.
	ErrOutsideRequest = errors.New("alerts: cannot set an alert notification outside a request")
)

// KindError reports a kind that has no definition or no way to render.
type KindError struct {
	// Name is the kind's name.
	Name string
	// Reason is [ErrUnknownKind] or [ErrNoRenderer].
	Reason error
}

// Error returns the message, naming the kind and what to change.
func (e *KindError) Error() string {
	if e.Reason == ErrNoRenderer {
		return fmt.Sprintf("alerts: kind %q has no view or render function", e.Name)
	}

	return fmt.Sprintf("alerts: unknown kind %q: register it in Config.Kinds", e.Name)
}

// Is reports whether target is the error's Reason.
func (e *KindError) Is(target error) bool { return target == e.Reason }
