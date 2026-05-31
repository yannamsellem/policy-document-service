package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/yannamsellem/policy-document-service/internal/application"
	"github.com/yannamsellem/policy-document-service/internal/application/mocks"
	"go.uber.org/mock/gomock"
)

func TestCreatePolicyService_Execute(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockBus := mocks.NewMockEventBus(ctrl)
	mockRepo := mocks.NewMockPolicyRepository(ctrl)
	service := application.NewCreatePolicyService(mockBus, mockRepo)

	ctx := context.Background()
	input := &application.CreatePolicyInput{
		ProductName:            "Gadget Insurance",
		CustomerEmail:          "client@example.com",
		CoverageDurationMonths: 12,
	}

	t.Run("should successfully create a policy", func(t *testing.T) {
		mockRepo.EXPECT().Create(ctx, gomock.Any()).Return(nil)
		mockBus.EXPECT().PublishPolicyCreated(ctx, gomock.Any()).Return(nil)

		policy, err := service.Execute(ctx, input)

		assert.NoError(t, err)
		assert.NotNil(t, policy)
		assert.Equal(t, input.ProductName, policy.ProductName())
	})

	t.Run("should return error if repository fails", func(t *testing.T) {
		mockRepo.EXPECT().Create(ctx, gomock.Any()).Return(errors.New("db error"))

		policy, err := service.Execute(ctx, input)

		assert.Error(t, err)
		assert.Nil(t, policy)
	})

	t.Run("should return error if event bus fails", func(t *testing.T) {
		mockRepo.EXPECT().Create(ctx, gomock.Any()).Return(nil)
		mockBus.EXPECT().PublishPolicyCreated(ctx, gomock.Any()).Return(errors.New("amqp error"))

		policy, err := service.Execute(ctx, input)

		assert.Error(t, err)
		assert.Nil(t, policy)
	})
}
