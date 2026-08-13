package store

import (
	"encoding/json"
	"time"
)

// Cluster represents a group of related notes.
type Cluster struct {
	ID    string
	Label string
}

// SaveCluster stores a cluster definition.
func (s *Store) SaveCluster(id, label string) error {
	_, err := s.db.Exec(`
		INSERT INTO clusters (cluster_id, label)
		VALUES (?, ?)
		ON CONFLICT(cluster_id) DO UPDATE SET label = excluded.label
	`, id, label)
	return err
}

// GetCluster returns a cluster by ID.
func (s *Store) GetCluster(id string) (*Cluster, error) {
	c := &Cluster{}
	err := s.db.QueryRow(`SELECT cluster_id, label FROM clusters WHERE cluster_id = ?`, id).
		Scan(&c.ID, &c.Label)
	if err != nil {
		return nil, err
	}
	return c, nil
}

// ListClusters returns all clusters.
func (s *Store) ListClusters() ([]*Cluster, error) {
	rows, err := s.db.Query(`SELECT cluster_id, label FROM clusters ORDER BY label`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var clusters []*Cluster
	for rows.Next() {
		c := &Cluster{}
		if err := rows.Scan(&c.ID, &c.Label); err != nil {
			return nil, err
		}
		clusters = append(clusters, c)
	}
	return clusters, nil
}

// GetAllClusters returns all clusters with their member notes.
func (s *Store) GetAllClusters() ([]Cluster, error) {
	rows, err := s.db.Query(`SELECT cluster_id, label FROM clusters ORDER BY label`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var clusters []Cluster
	for rows.Next() {
		c := Cluster{}
		if err := rows.Scan(&c.ID, &c.Label); err != nil {
			return nil, err
		}
		clusters = append(clusters, c)
	}
	return clusters, nil
}

// ClusterNotes returns the note IDs assigned to a cluster.
func (s *Store) ClusterNotes(clusterID string) ([]string, error) {
	rows, err := s.db.Query(`
		SELECT note_id FROM note_clusters WHERE cluster_id = ?`, clusterID)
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

// DeleteCluster removes a cluster definition and its assignments.
func (s *Store) DeleteCluster(id string) error {
	_, err := s.db.Exec(`DELETE FROM clusters WHERE cluster_id = ?`, id)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`DELETE FROM note_clusters WHERE cluster_id = ?`, id)
	return err
}

// SetNoteCluster assigns a note to a cluster.
func (s *Store) SetNoteCluster(noteID, clusterID string) error {
	_, err := s.db.Exec(`
		INSERT INTO note_clusters (note_id, cluster_id)
		VALUES (?, ?)
		ON CONFLICT(note_id) DO UPDATE SET cluster_id = excluded.cluster_id
	`, noteID, clusterID)
	return err
}

// GetChangedNotesSince returns notes that were modified since the given time,
// along with their vectors and tags, up to the given limit.
func (s *Store) GetChangedNotesSince(since time.Time, limit int) ([]NoteVector, error) {
	rows, err := s.db.Query(`
		SELECT n.id, v.vector, n.tags, n.title
		FROM notes n
		LEFT JOIN vectors v ON v.note_id = n.id
		WHERE n.updated_at >= ?
		AND v.vector IS NOT NULL
		ORDER BY n.updated_at DESC
		LIMIT ?
	`, since, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notes []NoteVector
	for rows.Next() {
		nv := NoteVector{}
		var vectorBytes []byte
		var tagsJSON string
		if err := rows.Scan(&nv.ID, &vectorBytes, &tagsJSON, &nv.Title); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(vectorBytes, &nv.Vector); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(tagsJSON), &nv.Tags); err != nil {
			// Tags might be empty
			nv.Tags = nil
		}
		notes = append(notes, nv)
	}
	return notes, nil
}

// NoteVector holds a note ID and its embedding for clustering.
type NoteVector struct {
	ID     string
	Vector []float64
	Tags   []string
	Title  string
}
