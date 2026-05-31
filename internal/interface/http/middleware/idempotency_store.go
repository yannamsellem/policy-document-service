package middleware

import "context"

type IdempotencyStatus int

const (
	IdempotencyStatusInProgress IdempotencyStatus = iota + 1
	IdempotencyStatusCompleted
)

type IdempotencyRecord struct {
	Key          string
	RequestHash  string
	Status       IdempotencyStatus
	ResponseCode int
	ResponseBody string
	Created      bool // Set to true if the record was just created
}

type IdempotencyStore interface {
	// LockOrGet attempts to insert an IN_PROGRESS record. 
	// If it already exists, it returns the existing record.
	LockOrGet(ctx context.Context, key, requestHash string) (*IdempotencyRecord, error)
	
	// SaveResponse updates an existing record to COMPLETED status with the final response.
	SaveResponse(ctx context.Context, key string, code int, body string) error
}
