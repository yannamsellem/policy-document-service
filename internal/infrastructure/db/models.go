package db

import (
	"time"

	"github.com/yannamsellem/policy-document-service/internal/domain"
	"gorm.io/gorm"
)

type PolicyModel struct {
	Id                     string `gorm:"column:id;primaryKey"`
	ProductName            string `gorm:"column:product_name;not null"`
	CustomerEmail          string `gorm:"column:customer_email;not null"`
	CoverageDurationMonths int64  `gorm:"column:coverage_duration_months;not null"`
	Status                 int    `gorm:"type:smallint;column:status;not null"`

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (p PolicyModel) TableName() string {
	return "policies"
}

func (p PolicyModel) ToDomain() *domain.Policy {
	return domain.ReconstitutePolicy(
		p.Id, p.ProductName,
		p.CustomerEmail,
		p.CoverageDurationMonths,
		domain.PolicyStatus(p.Status),
	)
}

func FromDomain(policy *domain.Policy) *PolicyModel {
	return &PolicyModel{
		Id:                     policy.Id(),
		ProductName:            policy.ProductName(),
		CustomerEmail:          policy.CustomerEmail(),
		CoverageDurationMonths: policy.CoverageDurationMonths(),
		Status:                 int(policy.Status()),
	}
}

type IdempotencyKeyModel struct {
	Key          string  `gorm:"column:key;primaryKey"`
	RequestHash  string  `gorm:"column:request_hash;not null"`
	Status       int     `gorm:"type:smallint;column:status;not null"`
	ResponseCode int     `gorm:"column:response_code"`
	ResponseBody *string `gorm:"column:response_body;type:jsonb"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (i IdempotencyKeyModel) TableName() string {
	return "idempotency_keys"
}
