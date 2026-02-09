package event

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mlewandowski/Registration/internal/infra/messaging/queue"
	"go.uber.org/zap"
)

type Publisher struct {
	messageQueue queue.MessageQueue
	logger       *zap.Logger
}

func NewPublisher(messageQueue queue.MessageQueue, logger *zap.Logger) *Publisher {
	return &Publisher{
		messageQueue: messageQueue,
		logger:       logger,
	}
}

func (p *Publisher) Publish(ctx context.Context, event Event) error {
	eventData, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	routingKey := fmt.Sprintf("events.%s", event.GetType())

	if err := p.messageQueue.Publish(ctx, routingKey, eventData); err != nil {
		p.logger.Error("failed to publish event",
			zap.String("event_type", event.GetType()),
			zap.Error(err))
		return fmt.Errorf("failed to publish event: %w", err)
	}

	p.logger.Debug("event published successfully",
		zap.String("event_type", event.GetType()),
		zap.String("routing_key", routingKey))

	return nil
}
