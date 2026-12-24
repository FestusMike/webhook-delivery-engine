package tests

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"webhook-delivery-engine/config/testutil"
)

func TestTemporaryDatabaseCleanup(t *testing.T) {
	var connection *pgxpool.Config
	var name string
	t.Run("create and use", func(t *testing.T) {
		pool := testutil.NewTestPool(t)
		connection = pool.Config().Copy()
		name = connection.ConnConfig.Database
		if !strings.HasPrefix(name, "webhook_test_") {
			t.Fatalf("unexpected temporary database name %q", name)
		}
		var count int
		if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM webhooks").Scan(&count); err != nil {
			t.Fatalf("migrations did not create the webhook table: %v", err)
		}
		if count != 0 {
			t.Errorf("expected a fresh database, got %d webhooks", count)
		}
	})
	if connection == nil {
		t.Skip("database integration test was skipped")
	}
	// The subtest's cleanup has already run. Verify that its database is gone.
	connection.ConnConfig.Database = "postgres"
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	admin, err := pgxpool.NewWithConfig(ctx, connection)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	var exists bool
	if err := admin.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)", name).Scan(&exists); err != nil {
		t.Fatal(err)
	}
	if exists {
		t.Errorf("temporary database %s remains after cleanup", name)
	}
}
