package store

import (
	"math"
	"time"
)

// GetDecayWeights returns decay weights for all notes, based on their last
// access time and the configured half-life in days.
func (s *Store) GetDecayWeights(now time.Time, halflifeDays float64) (map[string]float64, error) {
	rows, err := s.db.Query(`
		SELECT n.id, COALESCE(a.last_accessed_at, n.created_at) as last_seen
		FROM notes n
		LEFT JOIN access_log a ON n.id = a.note_id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	weights := make(map[string]float64)
	halflifeHours := halflifeDays * 24.0

	for rows.Next() {
		var id string
		var lastSeen string
		if err := rows.Scan(&id, &lastSeen); err != nil {
			return nil, err
		}

		t, err := time.Parse(time.RFC3339, lastSeen)
		if err != nil {
			// If parse fails, treat as never accessed
			weights[id] = 1.0
			continue
		}

		ageHours := now.Sub(t).Hours()
		// decay = exp(-ln(2) * age / halflife)
		weights[id] = math.Exp(-0.6931471805599453 * ageHours / halflifeHours)
	}

	return weights, nil
}

// GetDecayWeight returns the decay weight for a single note.
func (s *Store) GetDecayWeight(noteID string, now time.Time, halflifeDays float64) float64 {
	note, err := s.GetNote(noteID)
	if err != nil || note == nil {
		return 1.0
	}

	lastAccess := s.GetLastAccess(noteID, note.CreatedAt)
	ageHours := now.Sub(lastAccess).Hours()
	halflifeHours := halflifeDays * 24.0

	return math.Exp(-0.6931471805599453 * ageHours / halflifeHours)
}

// SupersededNotes returns all note IDs that are superseded by another note.
// These should have their decay weight forced to near-zero.
func (s *Store) SupersededNotes() (map[string]bool, error) {
	// This reads from frontmatter via the index layer, not directly from SQLite.
	// For now, return empty — the index layer handles supersede logic.
	return make(map[string]bool), nil
}
