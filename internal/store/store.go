package store

import (
	"database/sql"
	"fmt"
	"math"
	"time"

	_ "modernc.org/sqlite"
)

// Store manages the SQLite index for notes, vectors, tags, clusters, and access_log.
type Store struct {
	db *sql.DB
}

// Open opens or creates a SQLite database at the given path.
func Open(dbPath string) (*Store, error) {
	db, err := sql.Open("sqlite", dbPath+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, fmt.Errorf("store: open: %w", err)
	}

	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, fmt.Errorf("store: migrate: %w", err)
	}

	return s, nil
}

// Close closes the database.
func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate() error {
	migrations := []string{
		// Rebuildable from markdown
		`CREATE TABLE IF NOT EXISTS notes (
			id TEXT PRIMARY KEY,
			path TEXT NOT NULL UNIQUE,
			created_at DATETIME,
			updated_at DATETIME,
			tags_locked BOOLEAN DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS vectors (
			note_id TEXT PRIMARY KEY REFERENCES notes(id) ON DELETE CASCADE,
			vector BLOB
		)`,
		`CREATE TABLE IF NOT EXISTS tags (
			note_id TEXT REFERENCES notes(id) ON DELETE CASCADE,
			tag TEXT NOT NULL,
			PRIMARY KEY (note_id, tag)
		)`,
		`CREATE TABLE IF NOT EXISTS clusters (
			cluster_id TEXT PRIMARY KEY,
			label TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS note_clusters (
			note_id TEXT PRIMARY KEY REFERENCES notes(id) ON DELETE CASCADE,
			cluster_id TEXT REFERENCES clusters(cluster_id) ON DELETE SET NULL
		)`,

		// Resettable cache
		`CREATE TABLE IF NOT EXISTS access_log (
			note_id TEXT PRIMARY KEY REFERENCES notes(id) ON DELETE CASCADE,
			last_accessed_at DATETIME,
			access_count INTEGER DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS meta (
			key TEXT PRIMARY KEY,
			value TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS tasks (
			note_id TEXT REFERENCES notes(id) ON DELETE CASCADE,
			line_no INTEGER NOT NULL,
			text TEXT NOT NULL,
			done BOOLEAN NOT NULL DEFAULT 0,
			project TEXT,
			assignee TEXT,
			due_date TEXT,
			PRIMARY KEY (note_id, line_no)
		)`,
	}

	for _, m := range migrations {
		if _, err := s.db.Exec(m); err != nil {
			return fmt.Errorf("migration failed: %s: %w", m[:50], err)
		}
	}

	return nil
}

// Note represents a stored note.
type Note struct {
	ID          string
	Path        string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	TagsLocked  bool
	Tags        []string
	ClusterID   *string
	Supersedes  []string
}

// RecordAccess logs that a note was accessed (for decay calculation).
func (s *Store) RecordAccess(noteID string) error {
	now := time.Now()
	_, err := s.db.Exec(`
		INSERT INTO access_log (note_id, last_accessed_at, access_count)
		VALUES (?, ?, 1)
		ON CONFLICT(note_id) DO UPDATE SET
			last_accessed_at = excluded.last_accessed_at,
			access_count = access_count + 1
	`, noteID, now)
	return err
}

// GetLastAccess returns the last access time for a note, or the note's
// created_at if never accessed.
func (s *Store) GetLastAccess(noteID string, fallbackCreatedAt time.Time) time.Time {
	var t sql.NullTime
	err := s.db.QueryRow(
		`SELECT last_accessed_at FROM access_log WHERE note_id = ?`, noteID,
	).Scan(&t)
	if err != nil || !t.Valid {
		return fallbackCreatedAt
	}
	return t.Time
}

// DecayWeight computes the exponential decay weight for a note given its
// last access time and the configured half-life in days.
func DecayWeight(lastAccess time.Time, now time.Time, halflifeDays float64) float64 {
	if halflifeDays <= 0 {
		return 1.0
	}
	age := now.Sub(lastAccess).Hours()
	halflifeHours := halflifeDays * 24.0
	// decay = exp(-ln(2) * age / halflife)
	return math.Exp(-0.6931471805599453 * age / halflifeHours)
}

// GetMeta returns a metadata value for the given key (empty string if unset).
func (s *Store) GetMeta(key string) (string, error) {
	var v sql.NullString
	err := s.db.QueryRow(`SELECT value FROM meta WHERE key = ?`, key).Scan(&v)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if !v.Valid {
		return "", nil
	}
	return v.String, nil
}

// SetMeta stores a metadata value for the given key.
func (s *Store) SetMeta(key, value string) error {
	_, err := s.db.Exec(`
		INSERT INTO meta (key, value) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value
	`, key, value)
	return err
}

// ClearVectors removes all stored vectors, forcing them to be recomputed.
func (s *Store) ClearVectors() error {
	_, err := s.db.Exec(`DELETE FROM vectors`)
	return err
}
