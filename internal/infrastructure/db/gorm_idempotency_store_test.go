package db

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	"github.com/yannamsellem/policy-document-service/internal/interface/http/middleware"
	gormPostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestGormIdempotencyStore_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	ctx := context.Background()

	// 1. Start Postgres Container
	dbName := "test_idempotency_db"
	dbUser := "postgres"
	dbPassword := "postgres"

	postgresContainer, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase(dbName),
		postgres.WithUsername(dbUser),
		postgres.WithPassword(dbPassword),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(5*time.Second)),
		postgres.WithInitScripts(
			filepath.Join("..", "..", "..", "migrations", "20260531111401_bootstrap.up.sql"),
			filepath.Join("..", "..", "..", "migrations", "20260531204018_idempotency_keys.up.sql"),
		),
	)
	assert.NoError(t, err)
	defer postgresContainer.Terminate(ctx)

	connStr, err := postgresContainer.ConnectionString(ctx, "sslmode=disable")
	assert.NoError(t, err)

	// 2. Connect via GORM
	db, err := gorm.Open(gormPostgres.Open(connStr), &gorm.Config{})
	assert.NoError(t, err)

	store := NewGormIdempotencyStore(db)

	t.Run("should lock a new key", func(t *testing.T) {
		key := "new-key"
		hash := "some-hash"
		
		record, err := store.LockOrGet(ctx, key, hash)
		assert.NoError(t, err)
		assert.NotNil(t, record)
		assert.True(t, record.Created)
		assert.Equal(t, middleware.IdempotencyStatusInProgress, record.Status)
	})

	t.Run("should fetch existing key on collision", func(t *testing.T) {
		key := "collision-key"
		hash := "some-hash"
		
		// First call
		_, _ = store.LockOrGet(ctx, key, hash)

		// Second call
		record, err := store.LockOrGet(ctx, key, hash)
		assert.NoError(t, err)
		assert.NotNil(t, record)
		assert.False(t, record.Created)
		assert.Equal(t, middleware.IdempotencyStatusInProgress, record.Status)
	})

	t.Run("should save response", func(t *testing.T) {
		key := "save-key"
		hash := "some-hash"
		
		_, _ = store.LockOrGet(ctx, key, hash)
		
		err := store.SaveResponse(ctx, key, 202, `{"id":"1"}`)
		assert.NoError(t, err)

		record, _ := store.LockOrGet(ctx, key, hash)
		assert.False(t, record.Created)
		assert.Equal(t, middleware.IdempotencyStatusCompleted, record.Status)
		assert.Equal(t, 202, record.ResponseCode)
		assert.JSONEq(t, `{"id":"1"}`, record.ResponseBody)
	})
}
