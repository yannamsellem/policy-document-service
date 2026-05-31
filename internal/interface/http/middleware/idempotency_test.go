package middleware_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/yannamsellem/policy-document-service/internal/interface/http/middleware"
	"github.com/yannamsellem/policy-document-service/internal/interface/http/middleware/mocks"
	"go.uber.org/mock/gomock"
)

func TestIdempotencyMiddleware(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockStore := mocks.NewMockIdempotencyStore(ctrl)
	mw := middleware.IdempotencyMiddleware(mockStore)

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	t.Run("should bypass if header is missing", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/policies", nil)
		rec := httptest.NewRecorder()

		mw(nextHandler).ServeHTTP(rec, req)

		assert.Equal(t, http.StatusAccepted, rec.Code)
	})

	t.Run("should cache successful response", func(t *testing.T) {
		key := "test-key"
		body := `{"product":"gadget"}`
		req := httptest.NewRequest(http.MethodPost, "/policies", bytes.NewBufferString(body))
		req.Header.Set("Idempotency-Key", key)
		rec := httptest.NewRecorder()

		hash := sha256.Sum256([]byte(body))
		requestHash := hex.EncodeToString(hash[:])

		// Mock LockOrGet to return a newly created record
		mockStore.EXPECT().LockOrGet(gomock.Any(), key, requestHash).Return(&middleware.IdempotencyRecord{
			Key:         key,
			RequestHash: requestHash,
			Created:     true,
			Status:      middleware.IdempotencyStatusInProgress,
		}, nil)

		// Mock SaveResponse to be called after nextHandler
		mockStore.EXPECT().SaveResponse(gomock.Any(), key, http.StatusAccepted, `{"status":"ok"}`).Return(nil)

		mw(nextHandler).ServeHTTP(rec, req)

		assert.Equal(t, http.StatusAccepted, rec.Code)
		assert.Equal(t, `{"status":"ok"}`, rec.Body.String())
	})

	t.Run("should return cached response on HIT", func(t *testing.T) {
		key := "cached-key"
		body := `{"product":"gadget"}`
		req := httptest.NewRequest(http.MethodPost, "/policies", bytes.NewBufferString(body))
		req.Header.Set("Idempotency-Key", key)
		rec := httptest.NewRecorder()

		hash := sha256.Sum256([]byte(body))
		requestHash := hex.EncodeToString(hash[:])

		mockStore.EXPECT().LockOrGet(gomock.Any(), key, requestHash).Return(&middleware.IdempotencyRecord{
			Key:          key,
			Created:      false,
			Status:       middleware.IdempotencyStatusCompleted,
			ResponseCode: http.StatusAccepted,
			ResponseBody: `{"cached":true}`,
			RequestHash:  requestHash,
		}, nil)

		mw(nextHandler).ServeHTTP(rec, req)

		assert.Equal(t, http.StatusAccepted, rec.Code)
		assert.Equal(t, `{"cached":true}`, rec.Body.String())
		assert.Equal(t, "HIT", rec.Header().Get("Idempotency-Cache"))
	})

	t.Run("should return 409 Conflict if request is in progress", func(t *testing.T) {
		key := "processing-key"
		body := `{"product":"gadget"}`
		req := httptest.NewRequest(http.MethodPost, "/policies", bytes.NewBufferString(body))
		req.Header.Set("Idempotency-Key", key)
		rec := httptest.NewRecorder()

		hash := sha256.Sum256([]byte(body))
		requestHash := hex.EncodeToString(hash[:])

		mockStore.EXPECT().LockOrGet(gomock.Any(), key, requestHash).Return(&middleware.IdempotencyRecord{
			Key:         key,
			Created:     false,
			Status:      middleware.IdempotencyStatusInProgress,
			RequestHash: requestHash,
		}, nil)

		mw(nextHandler).ServeHTTP(rec, req)

		assert.Equal(t, http.StatusConflict, rec.Code)
	})

	t.Run("should return 422 if hash mismatch", func(t *testing.T) {
		key := "reuse-key"
		body := `{"product":"gadget"}`
		req := httptest.NewRequest(http.MethodPost, "/policies", bytes.NewBufferString(body))
		req.Header.Set("Idempotency-Key", key)
		rec := httptest.NewRecorder()

		hash := sha256.Sum256([]byte(body))
		requestHash := hex.EncodeToString(hash[:])

		mockStore.EXPECT().LockOrGet(gomock.Any(), key, requestHash).Return(&middleware.IdempotencyRecord{
			Key:         key,
			RequestHash: "different-hash",
		}, nil)

		mw(nextHandler).ServeHTTP(rec, req)

		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)
	})
}
