package book

import (
	"database/sql"
	"testing"
	"time"

	"reading-list-api/internal/database"
	"reading-list-api/internal/database/dbtest"
)

const oldDate = "2020-03-04T05:06:07Z"

func newTestRepo(t *testing.T) *Repository {
	t.Helper()

	db, err := database.New(dbtest.URL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	dbtest.AddUser(t, db, "u1")
	dbtest.AddUser(t, db, "u2")
	return NewRepository(db)
}

func createBook(t *testing.T, repo *Repository, userID string, status ReadingStatus) Book {
	t.Helper()

	b, err := repo.Create(userID, CreateBookInput{Title: "T", Author: "A", Status: status})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func finishedAt(t *testing.T, repo *Repository, id string) sql.NullString {
	t.Helper()

	var got sql.NullString
	if err := repo.db.QueryRow(`SELECT finished_at FROM books WHERE id = $1`, id).Scan(&got); err != nil {
		t.Fatal(err)
	}
	return got
}

func setFinishedAt(t *testing.T, repo *Repository, id, value string) {
	t.Helper()
	dbtest.Exec(t, repo.db, `UPDATE books SET finished_at = $1 WHERE id = $2`, value, id)
}

func assertRecent(t *testing.T, got sql.NullString) {
	t.Helper()

	parsed, err := time.Parse(time.RFC3339, got.String)
	if err != nil {
		t.Fatalf("finished_at = %+v, want an RFC3339 time", got)
	}
	if age := time.Since(parsed); age < 0 || age > time.Minute {
		t.Errorf("finished_at = %s, want about now", got.String)
	}
}

func TestCreateSetsFinishedAtOnlyWhenRead(t *testing.T) {
	repo := newTestRepo(t)

	assertRecent(t, finishedAt(t, repo, createBook(t, repo, "u1", StatusRead).ID))

	for _, status := range []ReadingStatus{StatusWantToRead, StatusCurrentlyReading} {
		if got := finishedAt(t, repo, createBook(t, repo, "u1", status).ID); got.Valid {
			t.Errorf("%s: finished_at = %s, want NULL", status, got.String)
		}
	}
}

func TestUpdateStatusTransitions(t *testing.T) {
	repo := newTestRepo(t)
	b := createBook(t, repo, "u1", StatusCurrentlyReading)

	setStatus := func(status ReadingStatus) {
		t.Helper()
		if _, err := repo.Update("u1", b.ID, UpdateBookInput{Status: &status}); err != nil {
			t.Fatal(err)
		}
	}

	setStatus(StatusRead)
	assertRecent(t, finishedAt(t, repo, b.ID))

	for _, status := range []ReadingStatus{StatusWantToRead, StatusCurrentlyReading} {
		setFinishedAt(t, repo, b.ID, oldDate)

		setStatus(status)
		if got := finishedAt(t, repo, b.ID); got.Valid {
			t.Errorf("read to %s: finished_at = %s, want NULL", status, got.String)
		}

		// Reading it again records a new date, not the old one.
		setStatus(StatusRead)
		assertRecent(t, finishedAt(t, repo, b.ID))
	}
}

func TestEditingReadBookKeepsFinishedAt(t *testing.T) {
	repo := newTestRepo(t)
	title, read := "New title", StatusRead

	for name, input := range map[string]UpdateBookInput{
		"without status":   {Title: &title},
		"with read status": {Title: &title, Status: &read},
	} {
		t.Run(name, func(t *testing.T) {
			b := createBook(t, repo, "u1", StatusRead)
			setFinishedAt(t, repo, b.ID, oldDate)

			updated, err := repo.Update("u1", b.ID, input)
			if err != nil {
				t.Fatal(err)
			}
			if updated.Title != title {
				t.Errorf("title = %q, want %q", updated.Title, title)
			}
			if got := finishedAt(t, repo, b.ID); got.String != oldDate {
				t.Errorf("finished_at = %+v, want %s", got, oldDate)
			}
		})
	}
}

func TestCountFinishedInYear(t *testing.T) {
	repo := newTestRepo(t)

	for _, b := range []struct{ userID, finishedAt string }{
		{"u1", "2024-12-31T23:59:59Z"},
		{"u1", "2025-01-01T00:00:00Z"},
		{"u1", "2025-12-31T23:59:59Z"},
		{"u2", "2025-06-01T00:00:00Z"},
	} {
		setFinishedAt(t, repo, createBook(t, repo, b.userID, StatusRead).ID, b.finishedAt)
	}
	createBook(t, repo, "u1", StatusCurrentlyReading)

	for _, tc := range []struct {
		userID string
		year   int
		want   int
	}{
		{"u1", 2023, 0},
		{"u1", 2024, 1},
		{"u1", 2025, 2},
		{"u2", 2024, 0},
		{"u2", 2025, 1},
	} {
		if got := repo.CountFinishedInYear(tc.userID, tc.year); got != tc.want {
			t.Errorf("CountFinishedInYear(%s, %d) = %d, want %d", tc.userID, tc.year, got, tc.want)
		}
	}
}
