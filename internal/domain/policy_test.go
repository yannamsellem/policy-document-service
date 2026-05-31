package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewPolicy(t *testing.T) {
	t.Run("should create a valid policy", func(t *testing.T) {
		p, err := NewPolicy("1", "Test Product", "test@example.com", 12)
		assert.NoError(t, err)
		assert.NotNil(t, p)
		assert.Equal(t, "1", p.Id())
		assert.Equal(t, "Test Product", p.ProductName())
		assert.Equal(t, "test@example.com", p.CustomerEmail())
		assert.Equal(t, int64(12), p.CoverageDurationMonths())
		assert.Equal(t, PolicyStatusPending, p.Status())
	})

	t.Run("should return error for invalid email", func(t *testing.T) {
		p, err := NewPolicy("1", "Test Product", "invalid-email", 12)
		assert.ErrorIs(t, err, ErrInvalidCustomerEmail)
		assert.Nil(t, p)
	})

	t.Run("should return error for invalid duration", func(t *testing.T) {
		p, err := NewPolicy("1", "Test Product", "test@example.com", 0)
		assert.ErrorIs(t, err, ErrInvalidCoverageDuration)
		assert.Nil(t, p)
	})
}

func TestPolicyStateTransitions(t *testing.T) {
	t.Run("should transition through all states correctly", func(t *testing.T) {
		p, _ := NewPolicy("1", "Test Product", "test@example.com", 12)
		assert.Equal(t, PolicyStatusPending, p.Status())

		err := p.MarkAsProcessing()
		assert.NoError(t, err)
		assert.Equal(t, PolicyStatusProcessing, p.Status())

		err = p.MarkAsGenerated()
		assert.NoError(t, err)
		assert.Equal(t, PolicyStatusGenerated, p.Status())

		err = p.MarkAsSent()
		assert.NoError(t, err)
		assert.Equal(t, PolicyStatusSent, p.Status())
	})

	t.Run("should fail on invalid transitions", func(t *testing.T) {
		p, _ := NewPolicy("1", "Test Product", "test@example.com", 12)

		// Cannot jump to generated
		err := p.MarkAsGenerated()
		assert.ErrorIs(t, err, ErrInvalidStateTransition)

		// Cannot jump to sent
		err = p.MarkAsSent()
		assert.ErrorIs(t, err, ErrInvalidStateTransition)

		// Once at processing, cannot go back or skip
		p.MarkAsProcessing()
		err = p.MarkAsProcessing()
		assert.ErrorIs(t, err, ErrInvalidStateTransition)
	})
}
