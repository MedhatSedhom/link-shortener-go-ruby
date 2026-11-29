// Package store persists short links and their click counts in SQLite.
package store

import (
	"database/sql"
	"errors"
	"time"

	_ "modernc.org/sqlite"
)

// ErrNotFound is returned when a short code does not exist.
var ErrNotFound = errors.New("link not found")

// ErrCodeTaken is returned when a custom code is already in use.
var ErrCodeTaken = errors.New("code already taken")

// Link is a shortened URL.
type Link struct {
	Code      string    `json:"code"`
	TargetURL string    `json:"target_url"`
	Clicks    int64     `json:"clicks"`
	CreatedAt time.Time `json:"created_at"`
}

// Store wraps a SQLite database.
type Store struct{ db *sql.DB }

// Open opens (or creates) the database at dsn. Use ":memory:" for tests.
func Open(dsn string) (*Store, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // SQLite allows one writer; keeps :memory: shared.
	schema := `CREATE TABLE IF NOT EXISTS links (
		code       TEXT PRIMARY KEY,
		target_url TEXT NOT NULL,
		clicks     INTEGER NOT NULL DEFAULT 0,
		created_at TIMESTAMP NOT NULL
	);`
	if _, err := db.Exec(schema); err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

// Create inserts a new link.
func (s *Store) Create(code, target string) (Link, error) {
	l := Link{Code: code, TargetURL: target, CreatedAt: time.Now().UTC().Truncate(time.Second)}
	_, err := s.db.Exec(`INSERT INTO links(code, target_url, clicks, created_at) VALUES(?,?,0,?)`, l.Code, l.TargetURL, l.CreatedAt)
	if err != nil {
		if exists, _ := s.exists(code); exists {
			return Link{}, ErrCodeTaken
		}
		return Link{}, err
	}
	return l, nil
}

func (s *Store) exists(code string) (bool, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(1) FROM links WHERE code=?`, code).Scan(&n)
	return n > 0, err
}

// Get returns a link by code.
func (s *Store) Get(code string) (Link, error) {
	var l Link
	err := s.db.QueryRow(`SELECT code, target_url, clicks, created_at FROM links WHERE code=?`, code).
		Scan(&l.Code, &l.TargetURL, &l.Clicks, &l.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Link{}, ErrNotFound
	}
	return l, err
}

// Hit atomically increments the click counter and returns the target URL.
func (s *Store) Hit(code string) (string, error) {
	var target string
	err := s.db.QueryRow(`UPDATE links SET clicks = clicks + 1 WHERE code=? RETURNING target_url`, code).Scan(&target)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return target, err
}

// List returns all links, most clicked first.
func (s *Store) List() ([]Link, error) {
	rows, err := s.db.Query(`SELECT code, target_url, clicks, created_at FROM links ORDER BY clicks DESC, created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	links := []Link{}
	for rows.Next() {
		var l Link
		if err := rows.Scan(&l.Code, &l.TargetURL, &l.Clicks, &l.CreatedAt); err != nil {
			return nil, err
		}
		links = append(links, l)
	}
	return links, rows.Err()
}

// Delete removes a link.
func (s *Store) Delete(code string) error {
	res, err := s.db.Exec(`DELETE FROM links WHERE code=?`, code)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
