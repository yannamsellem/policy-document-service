package db

import (
	"context"
	"errors"
	"fmt"

	"github.com/yannamsellem/policy-document-service/internal/interface/http/middleware"
	"gorm.io/gorm"
)

type gormIdempotencyStore struct {
	db *gorm.DB
}

func NewGormIdempotencyStore(db *gorm.DB) middleware.IdempotencyStore {
	return &gormIdempotencyStore{db}
}

func (s *gormIdempotencyStore) LockOrGet(ctx context.Context, key, requestHash string) (*middleware.IdempotencyRecord, error) {
	model := &IdempotencyKeyModel{
		Key:         key,
		RequestHash: requestHash,
		Status:      int(middleware.IdempotencyStatusInProgress),
	}

	result := s.db.WithContext(ctx).Create(model)
	if result.Error != nil {
		// Key likely already exists. Fetch the existing one.
		var existing IdempotencyKeyModel
		if err := s.db.WithContext(ctx).First(&existing, "key = ?", key).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, fmt.Errorf("failed to create or fetch idempotency key: %w", result.Error)
			}
			return nil, fmt.Errorf("failed to fetch existing idempotency key: %w", err)
		}
		record := toMiddlewareRecord(&existing)
		record.Created = false
		return record, nil
	}

	record := toMiddlewareRecord(model)
	record.Created = true
	return record, nil
}

func (s *gormIdempotencyStore) SaveResponse(ctx context.Context, key string, code int, body string) error {
	if err := s.db.WithContext(ctx).
		Model(&IdempotencyKeyModel{}).
		Where("key = ?", key).
		Updates(map[string]interface{}{
			"status":        int(middleware.IdempotencyStatusCompleted),
			"response_code": code,
			"response_body": body,
		}).Error; err != nil {
		return fmt.Errorf("failed to save idempotency response: %w", err)
	}
	return nil
}

func toMiddlewareRecord(m *IdempotencyKeyModel) *middleware.IdempotencyRecord {
	body := ""
	if m.ResponseBody != nil {
		body = *m.ResponseBody
	}

	return &middleware.IdempotencyRecord{
		Key:          m.Key,
		RequestHash:  m.RequestHash,
		Status:       middleware.IdempotencyStatus(m.Status),
		ResponseCode: m.ResponseCode,
		ResponseBody: body,
	}
}
