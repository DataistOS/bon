package bus

import "context"

// Publisher اینترفیس ارسال‌کننده رویداد
type Publisher interface {
    Publish(ctx context.Context, subject string, event Event) error
}

type MessageHandler func(ctx context.Context, event Event) error

type Subscriber interface {
    Subscribe(ctx context.Context, subject string, handler MessageHandler) error
    Close() error
}

type EventBus interface {
    Publisher
    Subscriber
}
