package domain

import (
	"encoding/json"
	"errors"

	"github.com/yannamsellem/policy-document-service/pkg/utils"
)

var (
	ErrInvalidCustomerEmail    = errors.New("customer email is invalid")
	ErrInvalidCoverageDuration = errors.New("coverage duration must be greater than zero")
	ErrInvalidStateTransition  = errors.New("invalid status transition")
	ErrPolicyNotFound          = errors.New("policy not found")
)

type Policy struct {
	id                     string
	productName            string
	customerEmail          string
	coverageDurationMonths int64
	status                 PolicyStatus
}

func NewPolicy(id, productName, email string, coverageDurationMonth int64) (*Policy, error) {
	if !utils.IsValidEmail(email) {
		return nil, ErrInvalidCustomerEmail
	}

	if coverageDurationMonth <= 0 {
		return nil, ErrInvalidCoverageDuration
	}

	return &Policy{
		id:                     id,
		productName:            productName,
		customerEmail:          email,
		coverageDurationMonths: coverageDurationMonth,
		status:                 PolicyStatusPending,
	}, nil
}

func (p *Policy) Id() string {
	return p.id
}

func (p *Policy) ProductName() string {
	return p.productName
}

func (p *Policy) CustomerEmail() string {
	return p.customerEmail
}

func (p *Policy) CoverageDurationMonths() int64 {
	return p.coverageDurationMonths
}

func (p *Policy) Status() PolicyStatus {
	return p.status
}

func (p *Policy) MarkAsProcessing() error {
	if p.status != PolicyStatusPending {
		return ErrInvalidStateTransition
	}
	p.status = PolicyStatusProcessing
	return nil
}

func (p *Policy) MarkAsGenerated() error {
	if p.status != PolicyStatusProcessing {
		return ErrInvalidStateTransition
	}
	p.status = PolicyStatusGenerated
	return nil
}

func (p *Policy) MarkAsSent() error {
	if p.status != PolicyStatusGenerated {
		return ErrInvalidStateTransition
	}
	p.status = PolicyStatusSent
	return nil
}

// Misc

type policyJSON struct {
	Id                     string       `json:"id"`
	ProductName            string       `json:"product_name"`
	CustomerEmail          string       `json:"customer_email"`
	CoverageDurationMonths int64        `json:"coverage_duration_months"`
	Status                 PolicyStatus `json:"status"`
}

func (p Policy) MarshalJSON() ([]byte, error) {
	body := &policyJSON{p.Id(), p.ProductName(), p.CustomerEmail(), p.CoverageDurationMonths(), p.Status()}
	return json.Marshal(body)
}

// Only for DB purpose only
func ReconstitutePolicy(id, productName, email string, coverageDurationMonth int64, status PolicyStatus) *Policy {
	return &Policy{
		id:                     id,
		productName:            productName,
		customerEmail:          email,
		coverageDurationMonths: coverageDurationMonth,
		status:                 status,
	}
}
