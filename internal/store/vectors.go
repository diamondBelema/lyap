package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
)

// SaveVector stores a note's vector in the database.
func (s *Store) SaveVector(noteID string, vec []float64) error {
	data, err := json.Marshal(vec)
	if err != nil {
		return fmt.Errorf("store: marshal vector: %w", err)
	}
	_, err = s.db.Exec(`
		INSERT INTO vectors (note_id, vector)
		VALUES (?, ?)
		ON CONFLICT(note_id) DO UPDATE SET vector = excluded.vector
	`, noteID, data)
	return err
}

// GetVector returns a note's vector, or nil if not found.
func (s *Store) GetVector(noteID string) ([]float64, error) {
	var data []byte
	err := s.db.QueryRow(`SELECT vector FROM vectors WHERE note_id = ?`, noteID).Scan(&data)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var vec []float64
	if err := json.Unmarshal(data, &vec); err != nil {
		return nil, err
	}
	return vec, nil
}

// RemoveVector deletes a note's vector.
func (s *Store) RemoveVector(noteID string) error {
	_, err := s.db.Exec(`DELETE FROM vectors WHERE note_id = ?`, noteID)
	return err
}

// LoadAllVectors returns all note IDs and their vectors, in order.
// Used to rebuild the in-memory X matrix.
func (s *Store) LoadAllVectors() (ids []string, vectors [][]float64, err error) {
	rows, err := s.db.Query(`SELECT note_id, vector FROM vectors`)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var id string
		var data []byte
		if err := rows.Scan(&id, &data); err != nil {
			return nil, nil, err
		}
		var vec []float64
		if err := json.Unmarshal(data, &vec); err != nil {
			return nil, nil, err
		}
		ids = append(ids, id)
		vectors = append(vectors, vec)
	}

	return ids, vectors, nil
}

// VectorCount returns the total number of stored vectors.
func (s *Store) VectorCount() (int, error) {
	var count int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM vectors`).Scan(&count)
	return count, err
}
