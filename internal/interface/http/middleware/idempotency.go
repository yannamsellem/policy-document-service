package middleware

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"log/slog"
	"net/http"
)

type responseRecorder struct {
	http.ResponseWriter
	code int
	body *bytes.Buffer
}

func (r *responseRecorder) WriteHeader(code int) {
	r.code = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *responseRecorder) Write(b []byte) (int, error) {
	if r.code == 0 {
		r.code = http.StatusOK
	}
	r.body.Write(b)
	return r.ResponseWriter.Write(b)
}

func IdempotencyMiddleware(store IdempotencyStore) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := r.Header.Get("Idempotency-Key")
			if key == "" || r.Method == http.MethodGet || r.Method == http.MethodDelete {
				next.ServeHTTP(w, r)
				return
			}

			// 1. Compute Request Hash
			body, err := io.ReadAll(r.Body)
			if err != nil {
				slog.Error("idempotency: failed to read request body", "error", err)
				http.Error(w, "internal server error", http.StatusInternalServerError)
				return
			}
			r.Body = io.NopCloser(bytes.NewBuffer(body))

			hash := sha256.Sum256(body)
			requestHash := hex.EncodeToString(hash[:])

			// 2. Check/Lock Store
			record, err := store.LockOrGet(r.Context(), key, requestHash)
			if err != nil {
				slog.Error("idempotency: store error", "error", err)
				http.Error(w, "internal server error", http.StatusInternalServerError)
				return
			}

			if record.RequestHash != requestHash {
				slog.Warn("idempotency: hash mismatch", "key", key)
				http.Error(w, "Idempotency-Key is used with a different request body", http.StatusUnprocessableEntity)
				return
			}

			if !record.Created {
				if record.Status == IdempotencyStatusCompleted {
					slog.Info("idempotency: returning cached response", "key", key)
					w.Header().Set("Content-Type", "application/json")
					w.Header().Set("Idempotency-Cache", "HIT")
					w.WriteHeader(record.ResponseCode)
					_, _ = w.Write([]byte(record.ResponseBody))
					return
				}

				if record.Status == IdempotencyStatusInProgress {
					slog.Warn("idempotency: request already in progress", "key", key)
					http.Error(w, "Request with this Idempotency-Key is already being processed", http.StatusConflict)
					return
				}
			}

			// 3. Proceed and Capture
			recorder := &responseRecorder{
				ResponseWriter: w,
				body:           new(bytes.Buffer),
			}

			next.ServeHTTP(recorder, r)

			// 4. Save Response
			if recorder.code >= 200 && recorder.code < 300 {
				if err := store.SaveResponse(r.Context(), key, recorder.code, recorder.body.String()); err != nil {
					slog.Error("idempotency: failed to save response", "key", key, "error", err)
				}
			}
		})
	}
}
