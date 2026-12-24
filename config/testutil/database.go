package testutil

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"webhook-delivery-engine/config"
)

// NewTestPool creates a migrated temporary database and registers its cleanup.
func NewTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	if testing.Short() {
		t.Skip("PostgreSQL integration tests are skipped in short mode")
	}
	// Test packages can be at different depths; resolve files from the module root.
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(root, "go.mod")); err == nil {
			break
		} else if !os.IsNotExist(err) {
			t.Fatal(err)
		}
		parent := filepath.Dir(root)
		if parent == root {
			t.Fatal("could not find the project go.mod")
		}
		root = parent
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var admin *pgxpool.Pool
	if dsn := os.Getenv("WEBHOOK_TEST_DATABASE_URL"); dsn != "" {
		// An optional override supplies server credentials, not a database to erase.
		adminConfig, parseErr := pgxpool.ParseConfig(dsn)
		if parseErr != nil {
			t.Fatal("WEBHOOK_TEST_DATABASE_URL is invalid")
		}
		adminConfig.ConnConfig.Database = "postgres"
		delete(adminConfig.ConnConfig.RuntimeParams, "search_path")
		admin, err = pgxpool.NewWithConfig(ctx, adminConfig)
	} else {
		values, readErr := godotenv.Read(filepath.Join(root, ".env"))
		if readErr != nil {
			if !os.IsNotExist(readErr) {
				t.Fatalf("read project .env: %v", readErr)
			}
			values = map[string]string{}
		}
		// Exported variables take priority over .env without changing process state.
		for _, entry := range os.Environ() {
			key, value, _ := strings.Cut(entry, "=")
			values[key] = value
		}
		configured := false
		for _, key := range []string{"DB_HOST", "DB_PORT", "DB_NAME", "DB_USER", "DB_PASSWORD"} {
			if _, exists := values[key]; exists {
				configured = true
			}
		}
		if !configured {
			t.Skip("set DB_* in the project .env or environment to run PostgreSQL integration tests")
		}
		var db config.DBConfig
		if err := env.ParseWithOptions(&db, env.Options{Environment: values}); err != nil {
			t.Fatalf("parse database configuration: %v", err)
		}
		if db.Port < 1 || db.Port > 65535 {
			t.Fatal("DB_PORT must be between 1 and 65535")
		}
		db.Name = "postgres"
		admin, err = config.Connect(ctx, db)
	}
	if err != nil {
		t.Fatalf("connect to PostgreSQL maintenance database: %v", err)
	}
	t.Cleanup(admin.Close)

	name := fmt.Sprintf("webhook_test_%d_%d", os.Getpid(), time.Now().UnixNano())
	identifier := pgx.Identifier{name}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+identifier+" TEMPLATE template0"); err != nil {
		t.Fatalf("create temporary test database (the PostgreSQL role needs CREATEDB): %v", err)
	}
	t.Logf("Created temporary database %s", name)
	// Register cleanup only after CREATE succeeds, so an existing database is never dropped.
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()
		if _, err := admin.Exec(cleanupCtx, "DROP DATABASE "+identifier); err != nil {
			t.Errorf("drop temporary test database %s: %v", name, err)
		} else {
			t.Logf("Dropped temporary database %s", name)
		}
	})

	testConfig := admin.Config().Copy()
	testConfig.ConnConfig.Database = name
	pool, err := pgxpool.NewWithConfig(ctx, testConfig)
	if err != nil {
		t.Fatal(err)
	}
	// Cleanup runs in reverse registration order: close the test pool, drop its
	// database, and finally close the maintenance pool.
	t.Cleanup(pool.Close)
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("connect to temporary test database: %v", err)
	}

	migrationsDir := filepath.Join(root, "migrations")
	files, err := os.ReadDir(migrationsDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		if !strings.HasSuffix(file.Name(), ".sql") {
			continue
		}
		contents, err := os.ReadFile(filepath.Join(migrationsDir, file.Name()))
		if err != nil {
			t.Fatal(err)
		}
		up, _, ok := strings.Cut(string(contents), "-- +goose Down")
		if !ok {
			t.Fatalf("migration %s is missing its Down marker", file.Name())
		}
		if _, err := pool.Exec(ctx, up); err != nil {
			t.Fatalf("apply migration %s: %v", file.Name(), err)
		}
	}
	return pool
}
