package domain

import "context"

type PolicyRepository interface {
	GetByID(context.Context, string) (*Policy, error)
	Create(context.Context, *Policy) error
	Update(context.Context, *Policy) error
}
