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
	"github.com/yannamsellem/policy-document-service/internal/domain"
	gormPostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestGormPolicyRepository_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	ctx := context.Background()

	// 1. Start Postgres Container
	dbName := "test_db"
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
		postgres.WithInitScripts(filepath.Join("..", "..", "..", "migrations", "20260531111401_bootstrap.up.sql")),
	)
	assert.NoError(t, err)
	defer postgresContainer.Terminate(ctx)

	connStr, err := postgresContainer.ConnectionString(ctx, "sslmode=disable")
	assert.NoError(t, err)

	// 2. Connect via GORM
	db, err := gorm.Open(gormPostgres.Open(connStr), &gorm.Config{})
	assert.NoError(t, err)

	repo := NewGormPolicyRepository(db)

	t.Run("should create and get a policy", func(t *testing.T) {
		p, _ := domain.NewPolicy("policy-1", "Product A", "client@test.com", 6)
		
		err := repo.Create(ctx, p)
		assert.NoError(t, err)

		fetched, err := repo.GetByID(ctx, "policy-1")
		assert.NoError(t, err)
		assert.NotNil(t, fetched)
		assert.Equal(t, p.Id(), fetched.Id())
		assert.Equal(t, p.Status(), fetched.Status())
	})

	t.Run("should update policy status", func(t *testing.T) {
		p, _ := repo.GetByID(ctx, "policy-1")
		
		err := p.MarkAsProcessing()
		assert.NoError(t, err)

		err = repo.Update(ctx, p)
		assert.NoError(t, err)

		updated, _ := repo.GetByID(ctx, "policy-1")
		assert.Equal(t, domain.PolicyStatusProcessing, updated.Status())
	})
}
