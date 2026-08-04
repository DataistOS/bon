package bus

import (
    "context"
    "sync"
)

type InMemoryBus struct {
    mu          sync.RWMutex
    subscribers map[string][]MessageHandler
}

func NewInMemoryBus() *InMemoryBus {
    return &InMemoryBus{
       subscribers: make(map[string][]MessageHandler),
    }
}

func (b *InMemoryBus) Publish(ctx context.Context, subject string, event Event) error {
    b.mu.RLock()
    handlers, exists := b.subscribers[subject]
    b.mu.RUnlock()

    if !exists {
       return nil
    }

    for _, handler := range handlers {
       if err := handler(ctx, event); err != nil {
          return err
       }
    }
    return nil
}

func (b *InMemoryBus) Subscribe(ctx context.Context, subject string, handler MessageHandler) error {
    b.mu.Lock()
    defer b.mu.Unlock()

    b.subscribers[subject] = append(b.subscribers[subject], handler)
    return nil
}

func (b *InMemoryBus) Close() error {
    b.mu.Lock()
    defer b.mu.Unlock()
    b.subscribers = make(map[string][]MessageHandler)
    return nil
}
