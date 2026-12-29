package book

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

var ErrBookNotFound = errors.New("Book not found")

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) insert(b Book) error {
	addedAt := b.AddedAt.Format(time.RFC3339)

	var finishedAt *string
	if b.Status == StatusRead {
		finishedAt = &addedAt
	}

	_, err := r.db.Exec(
		`INSERT INTO books (id, user_id, title, author, genre, cover_url, status, progress, is_favorite, added_at, finished_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		b.ID, b.UserID, b.Title, b.Author, b.Genre, b.CoverURL, b.Status, b.Progress, b.IsFavorite, addedAt, finishedAt,
	)
	return err
}

var sortOptions = map[string]string{
	"newest":     "added_at DESC",
	"oldest":     "added_at ASC",
	"title-asc":  "LOWER(title) ASC",
	"title-desc": "LOWER(title) DESC",
}

func resolveSortClause(sort string) string {
	if clause, ok := sortOptions[sort]; ok {
		return clause
	}
	return sortOptions["newest"]
}

func (r *Repository) GetAll(userID, sort string) ([]Book, error) {
	query := `SELECT id, user_id, title, author, genre, cover_url, status, progress, is_favorite, added_at
	FROM books WHERE user_id = $1 ORDER BY ` + resolveSortClause(sort)
	return r.query(query, userID)
}

func (r *Repository) GetByStatus(userID string, status ReadingStatus, sort string) ([]Book, error) {
	query := `SELECT id, user_id, title, author, genre, cover_url, status, progress, is_favorite, added_at
	FROM books WHERE user_id = $1 AND status = $2 ORDER BY ` + resolveSortClause(sort)
	return r.query(query, userID, status)
}

func (r *Repository) GetFavorites(userID, sort string) ([]Book, error) {
	query := `SELECT id, user_id, title, author, genre, cover_url, status, progress, is_favorite, added_at
	FROM books WHERE user_id = $1 AND is_favorite = TRUE ORDER BY ` + resolveSortClause(sort)
	return r.query(query, userID)
}

func (r *Repository) query(query string, args ...any) ([]Book, error) {
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	books := make([]Book, 0)
	for rows.Next() {
		var b Book
		var addedAt string
		if err := rows.Scan(&b.ID, &b.UserID, &b.Title, &b.Author, &b.Genre, &b.CoverURL, &b.Status, &b.Progress, &b.IsFavorite, &addedAt); err != nil {
			return nil, err
		}
		b.AddedAt, _ = time.Parse(time.RFC3339, addedAt)
		books = append(books, b)
	}
	return books, rows.Err()
}

func (r *Repository) Create(userID string, input CreateBookInput) (Book, error) {

	newBook := Book{
		ID:         uuid.NewString(),
		UserID:     userID,
		Title:      input.Title,
		Author:     input.Author,
		Genre:      input.Genre,
		CoverURL:   input.CoverURL,
		Status:     input.Status,
		Progress:   input.Progress,
		IsFavorite: false,
		AddedAt:    time.Now(),
	}
	err := r.insert(newBook)
	if err != nil {
		return Book{}, err
	}
	return newBook, nil
}

func (r *Repository) getByID(userID, id string) (Book, error) {
	row := r.db.QueryRow(
		`SELECT id, user_id, title, author, genre, cover_url, status, progress, is_favorite, added_at
		FROM books WHERE id = $1 AND user_id = $2`, id, userID,
	)

	var b Book
	var addedAt string
	err := row.Scan(&b.ID, &b.UserID, &b.Title, &b.Author, &b.Genre, &b.CoverURL, &b.Status, &b.Progress, &b.IsFavorite, &addedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return Book{}, ErrBookNotFound
	}
	if err != nil {
		return Book{}, err
	}
	b.AddedAt, _ = time.Parse(time.RFC3339, addedAt)
	return b, nil
}

func (r *Repository) Update(userID, id string, input UpdateBookInput) (Book, error) {
	existing, err := r.getByID(userID, id)
	if err != nil {
		return Book{}, err
	}

	if input.Title != nil {
		existing.Title = *input.Title
	}

	if input.Author != nil {
		existing.Author = *input.Author
	}

	if input.Genre != nil {
		existing.Genre = *input.Genre
	}

	if input.CoverURL != nil {
		existing.CoverURL = input.CoverURL
	}

	if input.Status != nil {
		existing.Status = *input.Status
	}

	if input.Progress != nil {
		existing.Progress = *input.Progress
	}

	// Inside SET, status and finished_at still hold the row's old values.
	_, err = r.db.Exec(
		`UPDATE books SET title = $1, author = $2, genre = $3, cover_url = $4, status = $5, progress = $6,
			finished_at = CASE
				WHEN $5 <> 'read' THEN NULL
				WHEN status = 'read' THEN finished_at
				ELSE $7
			END
		WHERE id = $8 AND user_id = $9`,
		existing.Title, existing.Author, existing.Genre, existing.CoverURL, existing.Status, existing.Progress,
		time.Now().Format(time.RFC3339), id, userID,
	)
	if err != nil {
		return Book{}, err
	}

	return existing, nil
}

func (r *Repository) ToggleFavorite(userID, id string) (Book, error) {
	existing, err := r.getByID(userID, id)
	if err != nil {
		return Book{}, err
	}

	newValue := !existing.IsFavorite
	_, err = r.db.Exec(`UPDATE books SET is_favorite = $1 WHERE id = $2 AND user_id = $3`, newValue, id, userID)
	if err != nil {
		return Book{}, err
	}

	existing.IsFavorite = newValue
	return existing, nil
}

func (r *Repository) Delete(userID, id string) error {
	result, err := r.db.Exec(`DELETE FROM books WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrBookNotFound
	}

	return nil
}

// CountFinishedInYear counts the user's read books whose finished_at is in year.
func (r *Repository) CountFinishedInYear(userID string, year int) int {
	var count int
	r.db.QueryRow(
		`SELECT COUNT(*) FROM books WHERE user_id = $1 AND status = $2 AND LEFT(finished_at, 4) = $3`,
		userID, StatusRead, fmt.Sprintf("%04d", year),
	).Scan(&count)
	return count
}
