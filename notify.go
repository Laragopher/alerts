package alerts

import (
	"context"
	"errors"

	"go.laravel.com/notification"
)

// Message is a notification message that becomes an alert in the request's
// bag. Return it in notification.Messages.Channels. Any recipient value can
// receive it.
type Message struct {
	// Kind is the name of a registered kind.
	Kind string `json:"kind"`
	// Attrs are the alert's attributes.
	Attrs map[string]any `json:"attrs"`
}

// channel returns the notification channel that pushes a [Message] as an alert.
func channel() notification.Channel {
	return notification.NewChannel("alerts", func(any) bool { return true }, send)
}

// send pushes the message to the bag of the request that ctx carries. It
// returns [ErrOutsideRequest] when ctx is not a request's, such as when the
// notification was queued.
func send(ctx context.Context, _ bool, message Message) error {
	_, err := Push(ctx, message.Kind, message.Attrs)
	if errors.Is(err, ErrNoBag) {
		return ErrOutsideRequest
	}

	return err
}
