package application

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/yannamsellem/policy-document-service/internal/domain"
)

type QueueMessage struct {
	PolicyID string
	Ack      func() error
	Nack     func(requeue bool) error
}

type EventConsumer interface {
	ConsumePolicyCreated(ctx context.Context) (<-chan QueueMessage, error)
}

type ConsumePolicyService struct {
	consumer EventConsumer
	repo     domain.PolicyRepository
}

func NewConsumePolicyService(consumer EventConsumer, repo domain.PolicyRepository) *ConsumePolicyService {
	return &ConsumePolicyService{consumer, repo}
}

func (s *ConsumePolicyService) Execute(ctx context.Context) error {
	deliveries, err := s.consumer.ConsumePolicyCreated(ctx)
	if err != nil {
		return err
	}

	for {
		select {
		case <-ctx.Done():
			slog.Info("Worker stopping: context cancelled")
			return ctx.Err()

		case msg, ok := <-deliveries:
			if !ok {
				slog.Info("Worker stopping: deliveries channel closed")
				return nil
			}

			if err := s.consume(ctx, msg.PolicyID); err != nil {
				slog.Error("failed to consume policy", "policy_id", msg.PolicyID, "error", err)

				switch err {
				case domain.ErrPolicyNotFound:
					_ = msg.Nack(false)
				default:
					_ = msg.Nack(true)
				}

				continue
			}

			if err := msg.Ack(); err != nil {
				slog.Error("failed to ack message for policy", "policy_id", msg.PolicyID, "error", err)
			}

			slog.Info("Policy successfully generated and sent", "policy_id", msg.PolicyID)
		}
	}
}

func (s *ConsumePolicyService) consume(ctx context.Context, policyID string) error {
	policy, err := s.repo.GetByID(ctx, policyID)
	if err != nil {
		return fmt.Errorf("unable to fetch policy: %w", err)
	}

	if policy == nil {
		return domain.ErrPolicyNotFound
	}

	if err := policy.MarkAsProcessing(); err != nil {
		return err
	}

	if err := s.repo.Update(ctx, policy); err != nil {
		return fmt.Errorf("unable to update policy: %w", err)
	}

	// generate PDF
	time.Sleep(time.Second * 5)

	if err := policy.MarkAsGenerated(); err != nil {
		return err
	}

	if err := s.repo.Update(ctx, policy); err != nil {
		return fmt.Errorf("unable to update policy: %w", err)
	}

	// send PDF to email
	time.Sleep(time.Second * 2)

	if err := policy.MarkAsSent(); err != nil {
		return err
	}

	if err := s.repo.Update(ctx, policy); err != nil {
		return fmt.Errorf("unable to update policy: %w", err)
	}

	return nil
}
