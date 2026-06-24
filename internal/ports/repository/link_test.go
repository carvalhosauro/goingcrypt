package repository_test

import (
	"testing"
	"time"

	"github.com/carvalhosauro/goingcrypt/internal/domain"
	"github.com/carvalhosauro/goingcrypt/internal/ports/repository"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewLinkFilter_Default(t *testing.T) {
	f := repository.NewLinkFilter()

	assert.Equal(t, 50, f.Limit)
	assert.Equal(t, 0, f.Offset)
	assert.Nil(t, f.Status)
	assert.Nil(t, f.CreatedBy)
	assert.Nil(t, f.ExpiresAt)
}

func TestNewLinkFilter_AllOptions(t *testing.T) {
	userID := uuid.New()
	expiry := time.Now().Add(24 * time.Hour)

	f := repository.NewLinkFilter(
		repository.WithStatus(domain.StatusOpened),
		repository.WithCreatedBy(userID),
		repository.WithExpiringBefore(expiry),
		repository.WithPagination(10, 20),
	)

	require.NotNil(t, f.Status)
	assert.Equal(t, domain.StatusOpened, *f.Status)
	require.NotNil(t, f.CreatedBy)
	assert.Equal(t, userID, *f.CreatedBy)
	require.NotNil(t, f.ExpiresAt)
	assert.Equal(t, expiry, *f.ExpiresAt)
	assert.Equal(t, 10, f.Limit)
	assert.Equal(t, 20, f.Offset)
}

func TestWithStatus(t *testing.T) {
	f := repository.NewLinkFilter(repository.WithStatus(domain.StatusWaiting))

	require.NotNil(t, f.Status)
	assert.Equal(t, domain.StatusWaiting, *f.Status)
}

func TestWithCreatedBy(t *testing.T) {
	userID := uuid.New()
	f := repository.NewLinkFilter(repository.WithCreatedBy(userID))

	require.NotNil(t, f.CreatedBy)
	assert.Equal(t, userID, *f.CreatedBy)
}

func TestWithExpiringBefore(t *testing.T) {
	expiry := time.Now()
	f := repository.NewLinkFilter(repository.WithExpiringBefore(expiry))

	require.NotNil(t, f.ExpiresAt)
	assert.Equal(t, expiry, *f.ExpiresAt)
}

func TestWithPagination(t *testing.T) {
	f := repository.NewLinkFilter(repository.WithPagination(25, 100))

	assert.Equal(t, 25, f.Limit)
	assert.Equal(t, 100, f.Offset)
}
