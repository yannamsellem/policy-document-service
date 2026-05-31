package application

import (
	"context"
	"log/slog"

	"github.com/google/uuid"

	"github.com/yannamsellem/policy-document-service/internal/domain"
)

type EventBus interface {
	PublishPolicyCreated(ctx context.Context, policyID string) error
}

type CreatePolicyService struct {
	bus  EventBus
	repo domain.PolicyRepository
}

func NewCreatePolicyService(bus EventBus, repo domain.PolicyRepository) *CreatePolicyService {
	return &CreatePolicyService{bus, repo}
}

type CreatePolicyInput struct {
	ProductName            string `json:"product_name"`
	CustomerEmail          string `json:"customer_email"`
	CoverageDurationMonths int64  `json:"coverage_duration_months"`
}

func (ps *CreatePolicyService) Execute(ctx context.Context, input *CreatePolicyInput) (*domain.Policy, error) {
	policy, err := domain.NewPolicy(uuid.NewString(), input.ProductName, input.CustomerEmail, input.CoverageDurationMonths)
	if err != nil {
		return nil, err
	}

	slog.Info("Creating new policy", "product_name", input.ProductName, "customer_email", input.CustomerEmail)

	if err := ps.repo.Create(ctx, policy); err != nil {
		slog.Error("Failed to create policy in repository", "error", err)
		return nil, err
	}

	if err := ps.bus.PublishPolicyCreated(ctx, policy.Id()); err != nil {
		slog.Error("Failed to publish policy created event", "policy_id", policy.Id(), "error", err)
		return nil, err
	}

	slog.Info("Policy created and event published", "policy_id", policy.Id())

	return policy, nil
}
