package db

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/yannamsellem/policy-document-service/internal/domain"
	"gorm.io/gorm"
)

type gormPolicyRepository struct {
	db *gorm.DB
}

func NewGormPolicyRepository(db *gorm.DB) domain.PolicyRepository {
	return &gormPolicyRepository{db}
}

func (r *gormPolicyRepository) GetByID(ctx context.Context, id string) (*domain.Policy, error) {
	var policy PolicyModel

	if err := r.db.WithContext(ctx).First(&policy, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to read policy from db: %w", err)
	}

	return policy.ToDomain(), nil
}

func (r *gormPolicyRepository) Create(ctx context.Context, policy *domain.Policy) error {
	if err := r.db.WithContext(ctx).Create(FromDomain(policy)).Error; err != nil {
		return fmt.Errorf("failed to create policy in db: %w", err)
	}

	slog.Debug("Policy persisted in database", "policy_id", policy.Id())

	return nil
}

func (r *gormPolicyRepository) Update(ctx context.Context, policy *domain.Policy) error {
	if err := r.db.
		WithContext(ctx).
		Model(&PolicyModel{}).
		Where("id = ?", policy.Id()).
		Update("status", int(policy.Status())).
		Error; err != nil {
		return fmt.Errorf("unable to update policy in db: %w", err)
	}

	slog.Debug("Policy status updated in database", "policy_id", policy.Id(), "status", policy.Status().String())

	return nil
}
