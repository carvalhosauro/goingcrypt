//go:build integration

package postgres_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/carvalhosauro/goingcrypt/adapters/postgres"
	"github.com/carvalhosauro/goingcrypt/internal/domain"
	"github.com/carvalhosauro/goingcrypt/internal/ports/repository"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// hash64 returns a deterministic, unique 64-char string for CHAR(64) columns.
func hash64(seed string) string {
	if len(seed) >= 64 {
		return seed[:64]
	}
	return seed + strings.Repeat("0", 64-len(seed))
}

func newLink(slug, key string) *domain.Link {
	return &domain.Link{
		ID:           uuid.New(),
		Slug:         slug,
		HashedKey:    hash64(key),
		CipheredText: "ciphered-payload",
		Status:       domain.StatusWaiting,
	}
}

func TestLinkRepository_CreateGetUpdateDelete(t *testing.T) {
	db := setupTestDB(t)
	repo := postgres.NewLinkRepository(db)
	ctx := context.Background()

	l := newLink("slug123456789012345678", "key-cgud")
	require.NoError(t, repo.Create(ctx, l))

	got, err := repo.GetBySlug(ctx, l.Slug)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, domain.StatusWaiting, got.Status)
	assert.Equal(t, "ciphered-payload", got.CipheredText)

	got.Status = domain.StatusOpened
	got.CipheredText = ""
	require.NoError(t, repo.Update(ctx, got))

	reread, err := repo.GetBySlug(ctx, l.Slug)
	require.NoError(t, err)
	require.NotNil(t, reread)
	assert.Equal(t, domain.StatusOpened, reread.Status)
	assert.Equal(t, "", reread.CipheredText)

	require.NoError(t, repo.Delete(ctx, l.Slug))
	gone, err := repo.GetBySlug(ctx, l.Slug)
	require.NoError(t, err)
	assert.Nil(t, gone)
}

func TestLinkRepository_GetBySlug_NotFound(t *testing.T) {
	db := setupTestDB(t)
	repo := postgres.NewLinkRepository(db)
	ctx := context.Background()

	got, err := repo.GetBySlug(ctx, "doesnotexist0123456789")
	require.NoError(t, err)
	assert.Nil(t, got)
}

func TestLinkRepository_CreateAccessLog(t *testing.T) {
	db := setupTestDB(t)
	repo := postgres.NewLinkRepository(db)
	ctx := context.Background()

	l := newLink("slugaccesslog123456789", "key-alog")
	require.NoError(t, repo.Create(ctx, l))

	log := &domain.LinkAccessLog{
		ID:        uuid.New(),
		LinkID:    l.ID,
		IPAddress: "192.168.1.42",
		UserAgent: "test-agent/1.0",
		OpenedAt:  time.Now(),
	}
	require.NoError(t, repo.CreateAccessLog(ctx, log))
}

func TestLinkRepository_InvalidateExpiredLinks(t *testing.T) {
	db := setupTestDB(t)
	repo := postgres.NewLinkRepository(db)
	ctx := context.Background()

	past := time.Now().Add(-time.Hour)
	expired := newLink("slugexpired1234567890a", "key-expired")
	expired.ExpiresAt = &past
	require.NoError(t, repo.Create(ctx, expired))

	future := time.Now().Add(time.Hour)
	active := newLink("slugactive12345678901a", "key-active")
	active.ExpiresAt = &future
	require.NoError(t, repo.Create(ctx, active))

	require.NoError(t, repo.InvalidateExpiredLinks(ctx))

	gotExpired, err := repo.GetBySlug(ctx, expired.Slug)
	require.NoError(t, err)
	require.NotNil(t, gotExpired)
	assert.Equal(t, domain.StatusExpired, gotExpired.Status)

	gotActive, err := repo.GetBySlug(ctx, active.Slug)
	require.NoError(t, err)
	require.NotNil(t, gotActive)
	assert.Equal(t, domain.StatusWaiting, gotActive.Status)
}

func TestLinkRepository_List(t *testing.T) {
	db := setupTestDB(t)
	repo := postgres.NewLinkRepository(db)
	ctx := context.Background()

	for i, slug := range []string{"sluglist0001234567890a", "sluglist0002234567890a", "sluglist0003234567890a"} {
		l := newLink(slug, "key-list-"+string(rune('a'+i)))
		require.NoError(t, repo.Create(ctx, l))
	}

	all, err := repo.List(ctx)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(all), 3)

	waiting, err := repo.List(ctx, repository.WithStatus(domain.StatusWaiting))
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(waiting), 3)

	limited, err := repo.List(ctx, repository.WithPagination(2, 0))
	require.NoError(t, err)
	assert.Len(t, limited, 2)
}
