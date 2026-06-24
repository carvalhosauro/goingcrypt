//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/carvalhosauro/goingcrypt/adapters/postgres"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

// setupTestDB starts an ephemeral Postgres, applies all migrations, and
// returns a connected *sqlx.DB. The container is terminated on test cleanup.
func setupTestDB(t *testing.T) *sqlx.DB {
	t.Helper()
	ctx := context.Background()

	container, err := tcpostgres.Run(ctx, "postgres:16-alpine",
		tcpostgres.WithDatabase("goingcrypt_test"),
		tcpostgres.WithUsername("test"),
		tcpostgres.WithPassword("test"),
		tcpostgres.BasicWaitStrategies(),
		tcpostgres.WithSQLDriver("postgres"),
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = container.Terminate(ctx) })

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	// Apply migrations from the repo's migration directory.
	m, err := migrate.New("file://../../cmd/migrate/migrations", dsn)
	require.NoError(t, err)
	require.NoError(t, m.Up())

	db, err := postgres.NewDB(dsn, 5, 2, "1m")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	ctxPing, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	require.NoError(t, db.PingContext(ctxPing))
	return db
}
