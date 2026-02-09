package saga

import (
	"time"
)

type SagaEvent struct {
	ID        uint       `json:"id"`
	SagaID    string     `json:"saga_id"`
	Type      string     `json:"type"`
	SagaName  string     `json:"saga_name"`
	Status    SagaStatus `json:"status"`
	StepName  string     `json:"step_name,omitempty"`
	Timestamp time.Time  `json:"timestamp"`
	Payload   any        `json:"payload"`
}

func (e SagaEvent) GetType() string {
	return "saga_event"
}

func (e SagaEvent) GetTimestamp() time.Time {
	return e.Timestamp
}

func (e SagaEvent) GetPayload() any {
	return e.Payload
}
