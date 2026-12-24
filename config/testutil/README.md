# PostgreSQL integration tests

Shared database setup lives in `config/testutil`. Tests in any package can use it:

```go
import "webhook-delivery-engine/config/testutil"

// Inside a test function:
pool := testutil.NewTestPool(t)
```

The helper finds the project root using `go.mod`, so it can locate `.env` and
`migrations` from test packages at different directory depths.

Run all tests with `go test -count=1 ./...`. The database tests read `DB_HOST`,
`DB_PORT`, `DB_NAME`, `DB_USER`, and `DB_PASSWORD` from the project root `.env`.
Exported environment variables override the file. The configured role needs
access to the `postgres` maintenance database and permission to create databases:

```sql
ALTER USER your_username CREATEDB;
```

Each integration test group creates a uniquely named `webhook_test_*` database,
applies the migrations, runs its tests, closes its pool, and drops that database.
The application database named by `DB_NAME` is not used for test queries or cleanup.
Cleanup runs on ordinary test failures too. Forcibly terminating the test process
can leave a temporary database behind.

Use `go test -short ./...` to skip database tests. If no database configuration is
available, they are skipped automatically; incomplete configuration or connection
and permission errors cause a test failure.

`WEBHOOK_TEST_DATABASE_URL` remains an optional server-connection override. Its
database name is replaced with `postgres` for setup and a generated name for tests;
you do not need to create a test database manually.
