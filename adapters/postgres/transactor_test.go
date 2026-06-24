//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"

	"github.com/carvalhosauro/goingcrypt/adapters/postgres"
	"github.com/carvalhosauro/goingcrypt/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTransactor_RunInTx_Commit(t *testing.T) {
	db := setupTestDB(t)
	tx := postgres.NewTransactor(db)
	users := postgres.NewUserRepository(db)
	ctx := context.Background()

	u := &domain.User{ID: uuid.New(), Username: "tx-commit", Password: "h"}
	err := tx.RunInTx(ctx, func(ctx context.Context) error {
		return users.Create(ctx, u)
	})
	require.NoError(t, err)

	got, err := users.GetByID(ctx, u.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "tx-commit", got.Username)
}

func TestTransactor_RunInTx_Rollback(t *testing.T) {
	db := setupTestDB(t)
	tx := postgres.NewTransactor(db)
	users := postgres.NewUserRepository(db)
	ctx := context.Background()

	u := &domain.User{ID: uuid.New(), Username: "tx-rollback", Password: "h"}
	sentinel := errors.New("boom")
	err := tx.RunInTx(ctx, func(ctx context.Context) error {
		if cerr := users.Create(ctx, u); cerr != nil {
			return cerr
		}
		return sentinel
	})
	require.ErrorIs(t, err, sentinel)

	got, err := users.GetByID(ctx, u.ID)
	require.NoError(t, err)
	assert.Nil(t, got)
}
