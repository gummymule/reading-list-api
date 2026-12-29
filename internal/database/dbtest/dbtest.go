// Package dbtest gives each test its own temporary PostgreSQL schema.
package dbtest

import (
	"database/sql"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"
)

// URL creates an empty schema, dropped when the test ends, and returns a
// connection URL that uses it. The test is skipped if TEST_DATABASE_URL is unset.
func URL(t *testing.T) string {
	t.Helper()

	base := os.Getenv("TEST_DATABASE_URL")
	if base == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	u, err := url.Parse(base)
	if err != nil {
		t.Fatal("TEST_DATABASE_URL is not a valid URL")
	}

	admin := Open(t, base)
	schema := "test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	Exec(t, admin, "CREATE SCHEMA "+schema)
	t.Cleanup(func() {
		if _, err := admin.Exec("DROP SCHEMA " + schema + " CASCADE"); err != nil {
			t.Errorf("drop schema: %v", err)
		}
	})

	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	return u.String()
}

// Open connects to databaseURL and closes the connection when the test ends.
func Open(t *testing.T, databaseURL string) *sql.DB {
	t.Helper()

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// Exec runs a statement and fails the test on error.
func Exec(t *testing.T, db *sql.DB, query string, args ...any) {
	t.Helper()

	if _, err := db.Exec(query, args...); err != nil {
		t.Fatalf("exec %q: %v", query, err)
	}
}

// AddUser inserts a user with the given ID.
func AddUser(t *testing.T, db *sql.DB, id string) {
	t.Helper()

	Exec(t, db, `INSERT INTO users (id, email, password_hash, name, created_at)
		VALUES ($1, $1 || '@example.com', 'x', $1, '2024-01-01T00:00:00Z')`, id)
}
