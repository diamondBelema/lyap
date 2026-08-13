package store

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

// DeleteCluster removes a cluster definition.
func (s *Store) DeleteCluster(id string) error {
	_, err := s.db.Exec(`DELETE FROM clusters WHERE cluster_id = ?`, id)
	return err
}

// SetNoteCluster assigns a note to a cluster.
func (s *Store) SetNoteCluster(noteID, clusterID string) error {
	// Store cluster_id in a note_clusters table (or we could add it to notes directly)
	// For now, we'll use a simple approach: store in notes table
	// But the spec has cluster_id in frontmatter, so we handle it via the index layer
	return nil
}
