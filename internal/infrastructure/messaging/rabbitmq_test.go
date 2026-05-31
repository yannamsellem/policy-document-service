package messaging

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/rabbitmq"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestRabbitMQEventBus_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	ctx := context.Background()

	// 1. Start RabbitMQ Container
	rabbitmqContainer, err := rabbitmq.Run(ctx,
		"rabbitmq:3.13-management",
		testcontainers.WithWaitStrategy(
			wait.ForLog("Server startup complete").
				WithStartupTimeout(60*time.Second)),
	)
	assert.NoError(t, err)
	defer rabbitmqContainer.Terminate(ctx)

	amqpURL, err := rabbitmqContainer.AmqpURL(ctx)
	assert.NoError(t, err)

	// 2. Initialize Bus
	bus, err := NewRabbitMQEventBus(amqpURL)
	assert.NoError(t, err)
	defer bus.Close()

	t.Run("should publish and consume a policy created event", func(t *testing.T) {
		policyID := "test-policy-rabbitmq"
		
		// Start consuming
		deliveries, err := bus.ConsumePolicyCreated(ctx)
		assert.NoError(t, err)

		// Publish event
		err = bus.PublishPolicyCreated(ctx, policyID)
		assert.NoError(t, err)

		// Receive event
		select {
		case msg := <-deliveries:
			assert.Equal(t, policyID, msg.PolicyID)
			err = msg.Ack()
			assert.NoError(t, err)
		case <-time.After(10 * time.Second):
			t.Fatal("timeout waiting for message")
		}
	})
}
