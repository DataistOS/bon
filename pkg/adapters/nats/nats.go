package natsadapter

import (
    "context"
    "encoding/json"
    "fmt"
    "sync"
    "time"

    "github.com/dataist_ir/bon/pkg/bus"
    "github.com/nats-io/nats.go"
)

type queuedMessage struct {
    subject string
    event   bus.Event
}

type NatsBus struct {
    conn         *nats.Conn
    mu           sync.Mutex
    offlineQueue []queuedMessage
    isOnline     bool
}

func NewNatsBus(natsURL string) (*NatsBus, error) {
    nb := &NatsBus{
       isOnline: false,
    }

    opts := []nats.Option{
       nats.Name("Dataist Bon Client"),
       nats.ReconnectWait(2 * time.Second),
       nats.MaxReconnects(-1),
       nats.DisconnectErrHandler(func(nc *nats.Conn, err error) {
          nb.mu.Lock()
          nb.isOnline = false
          nb.mu.Unlock()
          fmt.Printf("Disconnected from NATS: %v. Messages will be buffered locally.\n", err)
       }),
       nats.ReconnectHandler(func(nc *nats.Conn) {
          nb.mu.Lock()
          nb.isOnline = true
          nb.mu.Unlock()
          fmt.Printf("Reconnected to NATS at %s. Flushing offline queue...\n", nc.ConnectedUrl())
          go nb.flushQueue()
       }),
    }

    nc, err := nats.Connect(natsURL, opts...)
    if err != nil {
       return nil, fmt.Errorf("failed to connect to nats: %w", err)
    }

    nb.conn = nc
    nb.isOnline = true
    return nb, nil
}

func (n *NatsBus) Publish(ctx context.Context, subject string, event bus.Event) error {
    if err := event.Validate(); err != nil {
       return fmt.Errorf("validation failed before publish: %w", err)
    }

    n.mu.Lock()
    if !n.isOnline || n.conn == nil || !n.conn.IsConnected() {
       n.offlineQueue = append(n.offlineQueue, queuedMessage{subject: subject, event: event})
       n.mu.Unlock()
       fmt.Println("NATS is offline. Message saved to local buffer.")
       return nil
    }
    n.mu.Unlock()

    return n.sendNow(subject, event)
}

func (n *NatsBus) sendNow(subject string, event bus.Event) error {
    data, err := json.Marshal(event)
    if err != nil {
       return fmt.Errorf("failed to marshal event: %w", err)
    }

    maxRetries := 3
    backoff := 500 * time.Millisecond

    var lastErr error
    for i := 0; i < maxRetries; i++ {
       if n.conn == nil || !n.conn.IsConnected() {
          return fmt.Errorf("nats connection is lost")
       }

       err := n.conn.Publish(subject, data)
       if err == nil {
          return n.conn.Flush()
       }

       lastErr = err
       time.Sleep(backoff)
       backoff *= 2
    }

    return fmt.Errorf("failed to publish after %d retries: %w", maxRetries, lastErr)
}

func (n *NatsBus) flushQueue() {
    n.mu.Lock()
    defer n.mu.Unlock()

    if len(n.offlineQueue) == 0 {
       return
    }

    fmt.Printf("Flushing %d queued messages...\n", len(n.offlineQueue))
    remaining := []queuedMessage{}

    for _, qm := range n.offlineQueue {
       if err := n.sendNow(qm.subject, qm.event); err != nil {
          fmt.Printf("Failed to flush message, keeping in queue: %v\n", err)
          remaining = append(remaining, qm)
       }
    }
    n.offlineQueue = remaining
}

func (n *NatsBus) Subscribe(ctx context.Context, subject string, handler bus.MessageHandler) error {
    _, err := n.conn.Subscribe(subject, func(msg *nats.Msg) {
       var event bus.Event
       if err := json.Unmarshal(msg.Data, &event); err != nil {
          return
       }
       _ = handler(ctx, event)
    })

    if err != nil {
       return fmt.Errorf("failed to subscribe to nats: %w", err)
    }

    return nil
}

func (n *NatsBus) Close() error {
    if n.conn != nil {
       n.conn.Close()
    }
    return nil
}
