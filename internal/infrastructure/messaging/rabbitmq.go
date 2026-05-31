package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/rabbitmq/amqp091-go"
	"github.com/yannamsellem/policy-document-service/internal/application"
)

const (
	PolicyExchange   = "insurance.policies"
	PolicyQueue      = "policy.generation.queue"
	PolicyRoutingKey = "policy.created"
)

type RabbitMQEventBus struct {
	conn *amqp091.Connection
	ch   *amqp091.Channel
}

var _ application.EventBus = (*RabbitMQEventBus)(nil)
var _ application.EventConsumer = (*RabbitMQEventBus)(nil)

func NewRabbitMQEventBus(url string) (*RabbitMQEventBus, error) {
	conn, err := amqp091.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to rabbitmq: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to open a channel: %w", err)
	}

	bus := &RabbitMQEventBus{
		conn: conn,
		ch:   ch,
	}

	if err := bus.setupTopology(); err != nil {
		bus.Close()
		return nil, err
	}

	slog.Info("RabbitMQ EventBus initialized")

	return bus, nil
}

func (b *RabbitMQEventBus) setupTopology() error {
	err := b.ch.ExchangeDeclare(
		PolicyExchange, // name
		"direct",       // type
		true,           // durable
		false,          // auto-deleted
		false,          // internal
		false,          // no-wait
		nil,            // arguments
	)
	if err != nil {
		return fmt.Errorf("failed to declare exchange: %w", err)
	}

	_, err = b.ch.QueueDeclare(
		PolicyQueue, // name
		true,        // durable
		false,       // delete when unused
		false,       // exclusive
		false,       // no-wait
		nil,         // arguments
	)
	if err != nil {
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	err = b.ch.QueueBind(
		PolicyQueue,
		PolicyRoutingKey,
		PolicyExchange,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to bind queue: %w", err)
	}

	return nil
}

func (b *RabbitMQEventBus) Close() {
	if b.ch != nil {
		b.ch.Close()
	}
	if b.conn != nil {
		b.conn.Close()
	}
}

type policyPayload struct {
	PolicyID string `json:"policy_id"`
}

func (b *RabbitMQEventBus) PublishPolicyCreated(ctx context.Context, policyID string) error {
	req := &policyPayload{policyID}

	body, err := json.Marshal(&req)
	if err != nil {
		return fmt.Errorf("failed to serialize queue payload: %w", err)
	}

	if err := b.ch.PublishWithContext(
		ctx,
		PolicyExchange,
		PolicyRoutingKey,
		false,
		false,
		amqp091.Publishing{
			DeliveryMode: amqp091.Persistent,
			ContentType:  "application/json",
			Body:         body,
		},
	); err != nil {
		return fmt.Errorf("failed to publish to queue: %w", err)
	}

	slog.Debug("Policy created event published", "policy_id", policyID)

	return nil
}

func (b *RabbitMQEventBus) ConsumePolicyCreated(ctx context.Context) (<-chan application.QueueMessage, error) {
	// 1 message at the time by worker
	if err := b.ch.Qos(1, 0, false); err != nil {
		return nil, fmt.Errorf("failed to set QoS: %w", err)
	}

	deliveries, err := b.ch.Consume(
		PolicyQueue,
		"",    // consumer tag
		false, // auto-ack
		false, // exclusive
		false, // no-local
		false, // no-wait
		nil,   // args
	)
	if err != nil {
		return nil, fmt.Errorf("failed to start consuming: %w", err)
	}

	out := make(chan application.QueueMessage)

	go func() {
		defer close(out)
		for d := range deliveries {
			var payload policyPayload
			if err := json.Unmarshal(d.Body, &payload); err != nil {
				slog.Error("invalid payload received from RabbitMQ", "error", err)
				_ = d.Nack(false, false)
				continue
			}

			slog.Debug("Message received from RabbitMQ", "policy_id", payload.PolicyID)

			msg := d

			out <- application.QueueMessage{
				PolicyID: payload.PolicyID,
				Ack: func() error {
					return msg.Ack(false)
				},
				Nack: func(requeue bool) error {
					return msg.Nack(false, requeue)
				},
			}
		}
	}()

	return out, nil
}
