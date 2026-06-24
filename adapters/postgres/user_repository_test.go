//go:build integration

package postgres_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/carvalhosauro/goingcrypt/adapters/postgres"
	"github.com/carvalhosauro/goingcrypt/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserRepository_CreateAndGet(t *testing.T) {
	db := setupTestDB(t)
	repo := postgres.NewUserRepository(db)
	ctx := context.Background()

	u := &domain.User{ID: uuid.New(), Username: "alice", Password: "hashed"}
	require.NoError(t, repo.Create(ctx, u))

	got, err := repo.GetByUsername(ctx, "alice")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, u.ID, got.ID)
	assert.Equal(t, "hashed", got.Password)
	assert.False(t, got.MfaEnabled)

	byID, err := repo.GetByID(ctx, u.ID)
	require.NoError(t, err)
	require.NotNil(t, byID)
	assert.Equal(t, "alice", byID.Username)

	missingByName, err := repo.GetByUsername(ctx, "nobody")
	require.NoError(t, err)
	assert.Nil(t, missingByName)

	missingByID, err := repo.GetByID(ctx, uuid.New())
	require.NoError(t, err)
	assert.Nil(t, missingByID)
}

func TestUserRepository_Update(t *testing.T) {
	db := setupTestDB(t)
	repo := postgres.NewUserRepository(db)
	ctx := context.Background()

	u := &domain.User{ID: uuid.New(), Username: "bob", Password: "old"}
	require.NoError(t, repo.Create(ctx, u))

	u.Password = "new"
	u.MfaEnabled = true
	u.MfaSecret = sql.NullString{String: "SECRET123", Valid: true}
	u.Delete()
	require.NoError(t, repo.Update(ctx, u))

	got, err := repo.GetByID(ctx, u.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "new", got.Password)
	assert.True(t, got.MfaEnabled)
	assert.Equal(t, sql.NullString{String: "SECRET123", Valid: true}, got.MfaSecret)
	assert.True(t, got.IsDeleted())
}
