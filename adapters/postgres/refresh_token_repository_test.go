//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/carvalhosauro/goingcrypt/adapters/postgres"
	"github.com/carvalhosauro/goingcrypt/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newRefreshToken(userID uuid.UUID, hashSeed string) *domain.RefreshToken {
	return &domain.RefreshToken{
		ID:         uuid.New(),
		UserID:     userID,
		TokenHash:  hash64(hashSeed),
		DeviceName: "test-device",
		IPAddress:  "10.0.0.1",
		UserAgent:  "test-agent/1.0",
		IssuedAt:   time.Now(),
		ExpiresAt:  time.Now().Add(24 * time.Hour),
	}
}

func TestRefreshTokenRepository_CreateAndGet(t *testing.T) {
	db := setupTestDB(t)
	users := postgres.NewUserRepository(db)
	repo := postgres.NewRefreshTokenRepository(db)
	ctx := context.Background()

	user := &domain.User{ID: uuid.New(), Username: "rt-owner", Password: "h"}
	require.NoError(t, users.Create(ctx, user))

	token := newRefreshToken(user.ID, "rt-hash-create")
	require.NoError(t, repo.Create(ctx, token))

	got, err := repo.GetByHash(ctx, token.TokenHash)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, token.ID, got.ID)
	assert.Equal(t, user.ID, got.UserID)
	assert.True(t, got.IsValid())

	missing, err := repo.GetByHash(ctx, hash64("no-such-hash"))
	require.NoError(t, err)
	assert.Nil(t, missing)
}

func TestRefreshTokenRepository_Update_Revoke(t *testing.T) {
	db := setupTestDB(t)
	users := postgres.NewUserRepository(db)
	repo := postgres.NewRefreshTokenRepository(db)
	ctx := context.Background()

	user := &domain.User{ID: uuid.New(), Username: "rt-revoke", Password: "h"}
	require.NoError(t, users.Create(ctx, user))

	token := newRefreshToken(user.ID, "rt-hash-revoke")
	require.NoError(t, repo.Create(ctx, token))

	// replaced_by is a self-referential FK, so the replacement must exist.
	replacement := newRefreshToken(user.ID, "rt-hash-replacement")
	require.NoError(t, repo.Create(ctx, replacement))

	token.Revoke()
	token.ReplacedBy = &replacement.ID
	require.NoError(t, repo.Update(ctx, token))

	got, err := repo.GetByHash(ctx, token.TokenHash)
	require.NoError(t, err)
	require.NotNil(t, got)
	require.NotNil(t, got.RevokedAt)
	require.NotNil(t, got.ReplacedBy)
	assert.Equal(t, replacement.ID, *got.ReplacedBy)
	assert.False(t, got.IsValid())
}

func TestRefreshTokenRepository_RevokeAllForUser(t *testing.T) {
	db := setupTestDB(t)
	users := postgres.NewUserRepository(db)
	repo := postgres.NewRefreshTokenRepository(db)
	ctx := context.Background()

	user := &domain.User{ID: uuid.New(), Username: "rt-revoke-all", Password: "h"}
	require.NoError(t, users.Create(ctx, user))

	first := newRefreshToken(user.ID, "rt-hash-all-1")
	require.NoError(t, repo.Create(ctx, first))
	second := newRefreshToken(user.ID, "rt-hash-all-2")
	require.NoError(t, repo.Create(ctx, second))

	require.NoError(t, repo.RevokeAllForUser(ctx, user.ID))

	for _, tok := range []*domain.RefreshToken{first, second} {
		got, err := repo.GetByHash(ctx, tok.TokenHash)
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.NotNil(t, got.RevokedAt)
		assert.False(t, got.IsValid())
	}
}
