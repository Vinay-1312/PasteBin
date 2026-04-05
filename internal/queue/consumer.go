package queue

import (
	"fmt"
	"log/slog"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Consumer struct {
	amqpURL  string
	mu       sync.Mutex
	conn     *amqp.Connection
	channel  *amqp.Channel
	prefetch int
}

func NewConsumer(amqpURL string, prefetch int) (*Consumer, error) {
	c := &Consumer{amqpURL: amqpURL, prefetch: prefetch}
	if err := c.connect(); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *Consumer) connect() error {
	conn, err := amqp.Dial(c.amqpURL)
	if err != nil {
		return fmt.Errorf("dial rabbitmq: %w", err)
	}
	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return fmt.Errorf("open channel: %w", err)
	}
	if err := ch.Qos(c.prefetch, 0, false); err != nil {
		ch.Close()
		conn.Close()
		return fmt.Errorf("set qos: %w", err)
	}
	if err := declareTopology(ch); err != nil {
		ch.Close()
		conn.Close()
		return err
	}
	c.mu.Lock()
	c.conn = conn
	c.channel = ch
	c.mu.Unlock()
	return nil
}

// Consume starts consuming from the given queue. Reconnects on connection loss.
func (c *Consumer) Consume(queueName string, handler func(msg []byte) error) error {
	for {
		c.mu.Lock()
		ch := c.channel
		c.mu.Unlock()

		msgs, err := ch.Consume(queueName, "", false, false, false, false, nil)
		if err != nil {
			slog.Error("failed to start consuming", "queue", queueName, "error", err)
			time.Sleep(5 * time.Second)
			if reconnErr := c.connect(); reconnErr != nil {
				slog.Error("reconnect failed", "error", reconnErr)
			}
			continue
		}

		for msg := range msgs {
			if err := handler(msg.Body); err != nil {
				slog.Error("message handler error", "queue", queueName, "error", err)
				msg.Nack(false, true) //nolint:errcheck
			} else {
				msg.Ack(false) //nolint:errcheck
			}
		}

		// Channel closed — reconnect
		slog.Warn("channel closed, reconnecting", "queue", queueName)
		time.Sleep(5 * time.Second)
		if reconnErr := c.connect(); reconnErr != nil {
			slog.Error("reconnect failed", "error", reconnErr)
		}
	}
}

func (c *Consumer) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.channel != nil {
		c.channel.Close()
	}
	if c.conn != nil {
		c.conn.Close()
	}
}
