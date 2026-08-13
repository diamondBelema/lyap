package store

import (
	"database/sql"
	"fmt"
	"time"
)

// CreateNote inserts a new note into the store.
func (s *Store) CreateNote(id, path string, tagsLocked bool, tags []string) error {
	now := time.Now()
	_, err := s.db.Exec(`
		INSERT INTO notes (id, path, created_at, updated_at, tags_locked)
		VALUES (?, ?, ?, ?, ?)
	`, id, path, now, now, tagsLocked)
	if err != nil {
		return fmt.Errorf("store: create note: %w", err)
	}

	for _, tag := range tags {
		if _, err := s.db.Exec(`INSERT INTO tags (note_id, tag) VALUES (?, ?)`, id, tag); err != nil {
			return fmt.Errorf("store: create tag: %w", err)
		}
	}

	return nil
}

// UpdateNote updates a note's path and timestamp.
func (s *Store) UpdateNote(id, path string) error {
	now := time.Now()
	_, err := s.db.Exec(`UPDATE notes SET path = ?, updated_at = ? WHERE id = ?`, path, now, id)
	return err
}

// DeleteNote removes a note by ID (cascades to vectors, tags, access_log).
func (s *Store) DeleteNote(id string) error {
	_, err := s.db.Exec(`DELETE FROM notes WHERE id = ?`, id)
	return err
}

// GetNote returns a note by ID.
func (s *Store) GetNote(id string) (*Note, error) {
	n := &Note{}
	var createdAt, updatedAt string
	err := s.db.QueryRow(`
		SELECT id, path, created_at, updated_at, tags_locked
		FROM notes WHERE id = ?
	`, id).Scan(&n.ID, &n.Path, &createdAt, &updatedAt, &n.TagsLocked)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	n.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	n.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)

	// Load tags
	rows, err := s.db.Query(`SELECT tag FROM tags WHERE note_id = ?`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var tag string
		if err := rows.Scan(&tag); err != nil {
			return nil, err
		}
		n.Tags = append(n.Tags, tag)
	}

	return n, nil
}

// ListNotes returns all notes.
func (s *Store) ListNotes() ([]*Note, error) {
	rows, err := s.db.Query(`
		SELECT id, path, created_at, updated_at, tags_locked
		FROM notes ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notes []*Note
	for rows.Next() {
		n := &Note{}
		var createdAt, updatedAt string
		if err := rows.Scan(&n.ID, &n.Path, &createdAt, &updatedAt, &n.TagsLocked); err != nil {
			return nil, err
		}
		n.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		n.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)

		// Load tags
		tagRows, err := s.db.Query(`SELECT tag FROM tags WHERE note_id = ?`, n.ID)
		if err != nil {
			return nil, err
		}
		for tagRows.Next() {
			var tag string
			if err := tagRows.Scan(&tag); err != nil {
				tagRows.Close()
				return nil, err
			}
			n.Tags = append(n.Tags, tag)
		}
		tagRows.Close()

		notes = append(notes, n)
	}

	return notes, nil
}

// CountNotes returns the total number of notes.
func (s *Store) CountNotes() (int, error) {
	var count int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM notes`).Scan(&count)
	return count, err
}

// SetTagsLocked sets the tags_locked flag on a note.
func (s *Store) SetTagsLocked(id string, locked bool) error {
	_, err := s.db.Exec(`UPDATE notes SET tags_locked = ? WHERE id = ?`, locked, id)
	return err
}

// ReplaceTags replaces all tags for a note.
func (s *Store) ReplaceTags(id string, tags []string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM tags WHERE note_id = ?`, id); err != nil {
		return err
	}

	for _, tag := range tags {
		if _, err := tx.Exec(`INSERT INTO tags (note_id, tag) VALUES (?, ?)`, id, tag); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// NotesByTag returns all note IDs that have the given tag.
func (s *Store) NotesByTag(tag string) ([]string, error) {
	rows, err := s.db.Query(`SELECT note_id FROM tags WHERE tag = ?`, tag)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// AllTags returns all unique tags with their counts.
func (s *Store) AllTags() (map[string]int, error) {
	rows, err := s.db.Query(`SELECT tag, COUNT(*) as cnt FROM tags GROUP BY tag ORDER BY cnt DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tags := make(map[string]int)
	for rows.Next() {
		var tag string
		var cnt int
		if err := rows.Scan(&tag, &cnt); err != nil {
			return nil, err
		}
		tags[tag] = cnt
	}
	return tags, nil
}
