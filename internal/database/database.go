package database

import (
	"database/sql"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func New(databaseURL string) (*sql.DB, error) {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(5)

	if err := migrate(db); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	return db, nil
}

func migrate(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id TEXT PRIMARY KEY,
		email TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL,
		name TEXT NOT NULL,
		created_at TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS password_resets (
		email TEXT PRIMARY KEY,
		otp_code TEXT NOT NULL,
		expires_at TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS books (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL,
		title TEXT NOT NULL,
		author TEXT NOT NULL,
		genre TEXT NOT NULL,
		cover_url TEXT,
		status TEXT NOT NULL,
		progress INTEGER NOT NULL DEFAULT 0,
		is_favorite BOOLEAN NOT NULL DEFAULT FALSE,
		added_at TEXT NOT NULL,
		finished_at TEXT,
		FOREIGN KEY (user_id) REFERENCES users(id)
	);
	
	CREATE TABLE IF NOT EXISTS reading_goals (
		user_id TEXT NOT NULL,
		year INTEGER NOT NULL,
		target INTEGER NOT NULL,
		PRIMARY KEY (user_id, year),
		FOREIGN KEY (user_id) REFERENCES users(id)
	);

	-- Databases created before finished_at existed need the column added.
	ALTER TABLE books ADD COLUMN IF NOT EXISTS finished_at TEXT;

	-- The real finish date of older books is unknown, so use added_at.
	UPDATE books SET finished_at = added_at
	WHERE status = 'read' AND finished_at IS NULL;
	`

	_, err := db.Exec(schema)
	return err
}
