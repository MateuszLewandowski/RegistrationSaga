package user

import (
	"time"
)

type UserEvent struct {
	ID        string    `json:"id"`
	SagaID    string    `json:"saga_id"`
	Type      string    `json:"type"`
	Timestamp time.Time `json:"timestamp"`
	Payload   any       `json:"payload"`
}

func (e UserEvent) GetType() string {
	return "saga_event"
}

func (e UserEvent) GetTimestamp() time.Time {
	return e.Timestamp
}

func (e UserEvent) GetPayload() any {
	return e.Payload
}
