package queue

import (
	"context"
	"fmt"
	"strconv"

	"github.com/mlewandowski/Registration/internal/config"
	amqp "github.com/rabbitmq/amqp091-go"
)

type MessageQueue interface {
	Publish(ctx context.Context, routingKey string, message []byte) error
	Subscribe(ctx context.Context, routingKey string, handler func(ctx context.Context, routingKey string, data []byte) error) error
	Close() error
}

type MessageHandler func(ctx context.Context, routingKey string, data []byte) error

type RabbitMQ struct {
	conn *amqp.Connection
}

func NewRabbitMQ(c *config.Config) RabbitMQ {
	connAddr := fmt.Sprintf(
		"amqp://%s:%s@%s:%s/",
		c.RabbitUser,
		c.RabbitPass,
		c.RabbitHost,
		strconv.Itoa(c.RabbitPort),
	)

	conn, err := amqp.Dial(connAddr)

	if err != nil {
		panic(err)
	}

	return RabbitMQ{
		conn: conn,
	}
}
