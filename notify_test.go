package alerts_test

import (
	"context"
	"errors"
	"testing"

	"go.laravel.com/notification"
	"go.laravel.com/web"

	"github.com/laragopher/alerts"
)

// notice is a notification that sends one alert message.
type notice struct {
	kind string
}

func (n notice) Messages(context.Context, any) (notification.Messages, error) {
	return notification.Messages{Channels: []any{alerts.Message{Kind: n.kind, Attrs: map[string]any{"text": "notified"}}}}, nil
}

func TestTheNotificationChannelPushesTheAlertIntoTheRequestsBag(t *testing.T) {
	app := newApp(t)
	app.handler = func(r *web.Request) *web.Response {
		if err := notification.Send(r, notice{"plain"}, "anyone"); err != nil {
			t.Errorf("Send: %v", err)
		}

		return web.View("page", nil)
	}
	app.Get("/run").AssertSee("<p>notified</p>")
}

func TestTheNotificationChannelFailsOutsideARequest(t *testing.T) {
	app := newApp(t)
	err := notification.Send(app.Context(), notice{"plain"}, "anyone")
	if !errors.Is(err, alerts.ErrOutsideRequest) {
		t.Fatalf("err = %v", err)
	}
}

func TestTheNotificationChannelFailsForAnUnknownKind(t *testing.T) {
	app := newApp(t)
	app.handler = func(r *web.Request) *web.Response {
		if err := notification.Send(r, notice{"missing"}, "anyone"); !errors.Is(err, alerts.ErrUnknownKind) {
			t.Errorf("err = %v", err)
		}

		return nil
	}
	app.Get("/run")
}
