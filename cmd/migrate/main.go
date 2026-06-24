package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/joho/godotenv"
)

// resolveMigrationsPath returns the source URL for golang-migrate.
// In Docker the Dockerfile copies migrations to /migrations; locally
// we fall back to the path relative to the repository root.
func resolveMigrationsPath() string {
	const dockerPath = "/migrations"
	const localPath = "cmd/migrate/migrations"

	if info, err := os.Stat(dockerPath); err == nil && info.IsDir() {
		return "file://" + dockerPath
	}
	return "file://" + localPath
}

func main() {
	direction := flag.String("direction", "up", "Direction to migrate: up | down")
	steps := flag.Int("steps", 0, "Number of steps to migrate down (0 = all)")
	force := flag.Int("force", -1, "Force version (clears dirty state, use with caution)")
	flag.Parse()

	// Load .env if present (safe to ignore error in production)
	_ = godotenv.Load()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL environment variable is not set")
	}

	if err := run(*direction, *steps, *force, dsn); err != nil {
		log.Fatalf("migration failed: %v", err)
	}
}

func run(direction string, steps, force int, dsn string) error {
	migrationsPath := resolveMigrationsPath()
	m, err := migrate.New(migrationsPath, dsn)
	if err != nil {
		return fmt.Errorf("failed to initialize migrate: %w", err)
	}
	defer func() {
		srcErr, dbErr := m.Close()
		if srcErr != nil {
			log.Printf("error closing migration source: %v", srcErr)
		}
		if dbErr != nil {
			log.Printf("error closing migration database: %v", dbErr)
		}
	}()

	if force >= 0 {
		if err = m.Force(force); err != nil {
			return fmt.Errorf("force version %d failed: %w", force, err)
		}
		log.Printf("✓ forced version to %d", force)
	}

	switch direction {
	case "up":
		if err = m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			return fmt.Errorf("migrate up failed: %w", err)
		}
		log.Println("✓ migrations applied successfully")

	case "down":
		if steps == 0 {
			if err = m.Down(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
				return fmt.Errorf("migrate down failed: %w", err)
			}
			log.Println("✓ all migrations rolled back")
		} else {
			if err = m.Steps(-steps); err != nil && !errors.Is(err, migrate.ErrNoChange) {
				return fmt.Errorf("migrate down %d steps failed: %w", steps, err)
			}
			log.Printf("✓ rolled back %d step(s)", steps)
		}

	default:
		return fmt.Errorf("unknown direction %q — use 'up' or 'down'", direction)
	}

	return nil
}
