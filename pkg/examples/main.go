package main

import (
	"context"
	"fmt"
	"log"
	"time"

	natsadapter "github.com/dataist_ir/bon/pkg/adapters/nats"
	"github.com/dataist_ir/bon/pkg/bus"
)

func main() {
	ctx := context.Background()
	natsURL := "nats://localhost:4222"

	pub, err := natsadapter.NewNatsBus(natsURL)
	if err != nil {
		log.Fatalf("Failed to connect publisher: %v", err)
	}
	defer pub.Close()

	sub, err := natsadapter.NewNatsBus(natsURL)
	if err != nil {
		log.Fatalf("Failed to connect subscriber: %v", err)
	}
	defer sub.Close()

	subject := "invoice.created"

	err = sub.Subscribe(ctx, subject, func(ctx context.Context, event bus.Event) error {
		fmt.Printf(" [x] Received Event -> Type: %s, Sender: %s\n", event.Type, event.Sender)
		return nil
	})
	if err != nil {
		log.Fatalf("Failed to subscribe: %v", err)
	}

	event := bus.Event{
		Type:      "invoice.created",
		Version:   "1.0.0",
		Sender:    "billing-service",
		Timestamp: time.Now().Format(time.RFC3339),
		Payload: map[string]interface{}{
			"invoice_id": "inv_12345",
			"amount":     1500.00,
		},
	}

	fmt.Println(" > Publishing event...")
	err = pub.Publish(ctx, subject, event)
	if err != nil {
		log.Fatalf("Failed to publish: %v", err)
	}

	time.Sleep(1 * time.Second)
	fmt.Println("Example finished successfully.")
}
