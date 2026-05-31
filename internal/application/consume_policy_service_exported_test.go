package application_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/yannamsellem/policy-document-service/internal/application"
	"github.com/yannamsellem/policy-document-service/internal/application/mocks"
	"github.com/yannamsellem/policy-document-service/internal/domain"
	"go.uber.org/mock/gomock"
)

func TestConsumePolicyService_Execute(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockConsumer := mocks.NewMockEventConsumer(ctrl)
	mockRepo := mocks.NewMockPolicyRepository(ctrl)
	service := application.NewConsumePolicyService(mockConsumer, mockRepo).WithDurations(time.Millisecond, time.Millisecond)

	policyID := "test-policy-id"
	policy := domain.ReconstitutePolicy(policyID, "Product", "test@test.com", 12, domain.PolicyStatusPending)

	t.Run("should successfully process a policy delivery", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		deliveries := make(chan application.QueueMessage, 1)
		
		ackCalled := false
		msg := application.QueueMessage{
			PolicyID: policyID,
			Ack: func() error {
				ackCalled = true
				return nil
			},
		}
		deliveries <- msg

		mockConsumer.EXPECT().ConsumePolicyCreated(gomock.Any()).Return(deliveries, nil)
		mockRepo.EXPECT().GetByID(gomock.Any(), policyID).Return(policy, nil)
		mockRepo.EXPECT().Update(gomock.Any(), gomock.Any()).Times(3).Return(nil) // PROCESSING, GENERATED, SENT

		go func() {
			_ = service.Execute(ctx)
		}()

		// Wait for processing to complete (now fast due to WithDurations)
		time.Sleep(50 * time.Millisecond)
		
		assert.True(t, ackCalled)
	})

	t.Run("should handle policy not found", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		deliveries := make(chan application.QueueMessage, 1)
		
		nackCalled := false
		requeueValue := true
		msg := application.QueueMessage{
			PolicyID: "unknown",
			Nack: func(requeue bool) error {
				nackCalled = true
				requeueValue = requeue
				return nil
			},
		}
		deliveries <- msg

		mockConsumer.EXPECT().ConsumePolicyCreated(gomock.Any()).Return(deliveries, nil)
		mockRepo.EXPECT().GetByID(gomock.Any(), "unknown").Return(nil, nil)

		go func() {
			_ = service.Execute(ctx)
		}()

		time.Sleep(50 * time.Millisecond)
		
		assert.True(t, nackCalled)
		assert.False(t, requeueValue)
	})
}
