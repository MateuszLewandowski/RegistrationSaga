package event

import (
	"context"
	"time"
)

type Event interface {
	GetType() string
	GetTimestamp() time.Time
	GetPayload() any
}

type EventBus interface {
	Publish(ctx context.Context, event Event) error
	Subscribe(ctx context.Context, eventType string, handler EventHandler) error
	Close() error
}

type EventHandler func(ctx context.Context, event Event) error
