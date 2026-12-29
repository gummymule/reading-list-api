package database

import (
	"database/sql"
	"testing"

	"reading-list-api/internal/database/dbtest"
)

func TestMigrateExistingBooksTable(t *testing.T) {
	db := dbtest.Open(t, dbtest.URL(t))

	// The books table as it was before finished_at was added.
	dbtest.Exec(t, db, `CREATE TABLE books (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL,
		title TEXT NOT NULL,
		author TEXT NOT NULL,
		genre TEXT NOT NULL,
		cover_url TEXT,
		status TEXT NOT NULL,
		progress INTEGER NOT NULL DEFAULT 0,
		is_favorite BOOLEAN NOT NULL DEFAULT FALSE,
		added_at TEXT NOT NULL
	)`)
	dbtest.Exec(t, db, `INSERT INTO books (id, user_id, title, author, genre, status, added_at) VALUES
		('old-read', 'u1', 'T', 'A', 'G', 'read', '2024-05-01T10:00:00Z'),
		('dated-read', 'u1', 'T', 'A', 'G', 'read', '2024-05-01T10:00:00Z'),
		('reading', 'u1', 'T', 'A', 'G', 'currently-reading', '2024-05-01T10:00:00Z')`)

	check := func(id, want string) {
		t.Helper()
		var got sql.NullString
		if err := db.QueryRow(`SELECT finished_at FROM books WHERE id = $1`, id).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got.String != want || got.Valid != (want != "") {
			t.Errorf("%s: finished_at = %+v, want %q", id, got, want)
		}
	}

	if err := migrate(db); err != nil {
		t.Fatalf("first migrate: %v", err)
	}
	check("old-read", "2024-05-01T10:00:00Z")
	check("reading", "")

	// A later startup must not overwrite a real finish date.
	dbtest.Exec(t, db, `UPDATE books SET finished_at = '2025-02-03T10:00:00Z' WHERE id = 'dated-read'`)
	if err := migrate(db); err != nil {
		t.Fatalf("second migrate: %v", err)
	}
	check("old-read", "2024-05-01T10:00:00Z")
	check("dated-read", "2025-02-03T10:00:00Z")
	check("reading", "")
}
