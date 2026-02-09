package event

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/mlewandowski/Registration/internal/infra/messaging/queue"
	"github.com/mlewandowski/Registration/internal/model/saga"
	"github.com/mlewandowski/Registration/internal/model/user"
	"go.uber.org/zap"
)

type Subscriber struct {
	messageQueue queue.MessageQueue
	handlers     map[string][]EventHandler
	logger       *zap.Logger
	mu           sync.RWMutex
	ctx          context.Context
	cancel       context.CancelFunc
}

func NewSubscriber(messageQueue queue.MessageQueue, logger *zap.Logger) *Subscriber {
	ctx, cancel := context.WithCancel(context.Background())
	return &Subscriber{
		messageQueue: messageQueue,
		handlers:     make(map[string][]EventHandler),
		logger:       logger,
		ctx:          ctx,
		cancel:       cancel,
	}
}

func (s *Subscriber) Subscribe(ctx context.Context, eventType string, handler EventHandler) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.handlers[eventType] = append(s.handlers[eventType], handler)
	routingKey := fmt.Sprintf("events.%s", eventType)
	return s.messageQueue.Subscribe(ctx, routingKey, s.handleMessage)
}

func (s *Subscriber) handleMessage(ctx context.Context, routingKey string, data []byte) error {
	eventType := s.extractEventType(routingKey)
	s.mu.RLock()
	handlers, exists := s.handlers[eventType]
	s.mu.RUnlock()

	if !exists {
		s.logger.Warn("no handlers for event type", zap.String("event_type", eventType))
		return nil
	}

	event, err := s.decodeEvent(eventType, data)
	if err != nil {
		s.logger.Error("failed to decode event", zap.String("event_type", eventType), zap.Error(err))
		return err
	}

	for _, handler := range handlers {
		if err := handler(ctx, event); err != nil {
			s.logger.Error("event handler error", zap.String("event_type", eventType), zap.Error(err))
		}
	}

	return nil
}

func (s *Subscriber) extractEventType(routingKey string) string {
	var eventType string
	fmt.Sscanf(routingKey, "events.%s", &eventType)
	return eventType
}

func (s *Subscriber) decodeEvent(eventType string, data []byte) (Event, error) {
	switch {
	case eventType == "saga.completed" || eventType == "saga.failed" || eventType == "saga.compensated":
		var sagaEvent saga.SagaEvent
		if err := json.Unmarshal(data, &sagaEvent); err != nil {
			return nil, err
		}
		return sagaEvent, nil
	case eventType == "user.created" || eventType == "user.updated":
		var userEvent user.UserEvent
		if err := json.Unmarshal(data, &userEvent); err != nil {
			return nil, err
		}
		return userEvent, nil
	default:
		return nil, fmt.Errorf("unknown event type: %s", eventType)
	}
}

func (s *Subscriber) Close() error {
	s.cancel()
	return s.messageQueue.Close()
}
