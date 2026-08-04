package bus

import (
	"context"
	"testing"
)

func TestInMemoryBus_PublishSubscribe(t *testing.T) {
	bus := NewInMemoryBus()
	ctx := context.Background()

	subject := "test.event"
	received := false

	err := bus.Subscribe(ctx, subject, func(ctx context.Context, event Event) error {
		received = true
		if event.Type != "ping" {
			t.Errorf("expected event type 'ping', got '%s'", event.Type)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("failed to subscribe: %v", err)
	}

	event := Event{
		Type:    "ping",
		Version: "1.0.0",
		Sender:  "test-runner",
	}

	err = bus.Publish(ctx, subject, event)
	if err != nil {
		t.Fatalf("failed to publish: %v", err)
	}

	if !received {
		t.Error("expected message to be received, but it wasn't")
	}
}
