package cluster

import (
	"math"
	"sort"

	"github.com/diamondBelema/lyap/internal/store"
)

// ClusterJob runs hierarchical agglomerative clustering over the note corpus
// and persists the resulting groups. Clusters are a disposable cache — a full
// rebuild wipes and recomputes them from the current vectors.
type ClusterJob struct {
	store  *store.Store
	config Config
}

// Config holds clustering parameters.
type Config struct {
	// MinSim is the minimum cosine similarity for two clusters to merge.
	// Lower = fewer, larger clusters; higher = tighter, more clusters.
	MinSim float64

	// MinNotes is the minimum number of notes in the corpus before clustering.
	MinNotes int
}

// NewClusterJob creates a clustering job.
func NewClusterJob(st *store.Store, config Config) *ClusterJob {
	if config.MinSim <= 0 {
		config.MinSim = 0.45
	}
	if config.MinNotes <= 0 {
		config.MinNotes = 5
	}
	return &ClusterJob{
		store:  st,
		config: config,
	}
}

// ClusterResult holds a cluster with its assigned notes (output of clustering).
type ClusterResult struct {
	ID    string
	Label string
	Notes []string
}

// Run rebuilds all clusters from the current vectors. It is a no-op if there
// aren't enough notes yet. Stale assignments are wiped before saving.
func (cj *ClusterJob) Run() error {
	notes, err := cj.store.LoadAllNoteVectors()
	if err != nil {
		return err
	}

	if len(notes) < cj.config.MinNotes {
		return nil
	}

	clusters := cj.Agglomerative(notes)

	if err := cj.store.ClearClusters(); err != nil {
		return err
	}

	for _, cluster := range clusters {
		if err := cj.store.SaveCluster(cluster.ID, cluster.Label); err != nil {
			return err
		}
		for _, noteID := range cluster.Notes {
			if err := cj.store.SetNoteCluster(noteID, cluster.ID); err != nil {
				return err
			}
		}
	}

	return nil
}

// Agglomerative performs single-linkage hierarchical agglomerative clustering,
// stopping when the closest pair drops below MinSim. Returns only clusters
// with two or more members.
func (cj *ClusterJob) Agglomerative(notes []store.NoteVector) []ClusterResult {
	if len(notes) == 0 {
		return nil
	}

	n := len(notes)

	// Distance matrix (cosine distance = 1 - cosine similarity)
	dist := make([][]float64, n)
	for i := range dist {
		dist[i] = make([]float64, n)
	}
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			sim := cosineSimilarity(notes[i].Vector, notes[j].Vector)
			d := 1.0 - sim
			dist[i][j] = d
			dist[j][i] = d
		}
	}

	// Each note starts as its own cluster
	active := make([]bool, n)
	clusters := make([][]int, n)
	for i := 0; i < n; i++ {
		active[i] = true
		clusters[i] = []int{i}
	}

	// Merge until the closest pair drops below the similarity threshold
	for {
		bestDist := 1e9
		bestI, bestJ := -1, -1
		for i := 0; i < n; i++ {
			if !active[i] {
				continue
			}
			for j := i + 1; j < n; j++ {
				if !active[j] {
					continue
				}
				if dist[i][j] < bestDist {
					bestDist = dist[i][j]
					bestI, bestJ = i, j
				}
			}
		}
		if bestI == -1 || bestDist > 1-cj.config.MinSim {
			break
		}

		// Merge: keep bestI, absorb bestJ (single linkage)
		clusters[bestI] = append(clusters[bestI], clusters[bestJ]...)
		active[bestJ] = false
		for k := 0; k < n; k++ {
			if !active[k] || k == bestI {
				continue
			}
			if dist[bestJ][k] < dist[bestI][k] {
				dist[bestI][k] = dist[bestJ][k]
				dist[k][bestI] = dist[bestI][k]
			}
		}
	}

	// Collect non-singleton clusters
	var result []ClusterResult
	for i := 0; i < n; i++ {
		if !active[i] {
			continue
		}
		members := clusters[i]
		if len(members) < 2 {
			continue
		}

		cluster := ClusterResult{
			ID:    generateClusterID(notes, members),
			Label: generateClusterLabel(notes, members),
			Notes: make([]string, len(members)),
		}
		for j, idx := range members {
			cluster.Notes[j] = notes[idx].ID
		}
		result = append(result, cluster)
	}

	return result
}

// cosineSimilarity computes cosine similarity between two vectors.
func cosineSimilarity(a, b []float64) float64 {
	if len(a) != len(b) {
		return 0
	}

	var dot, normA, normB float64
	for i := range a {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

// generateClusterID creates a stable cluster ID from member note IDs.
func generateClusterID(notes []store.NoteVector, members []int) string {
	ids := make([]string, len(members))
	for i, idx := range members {
		ids[i] = notes[idx].ID
	}
	sort.Strings(ids)
	return "cluster-" + ids[0]
}

// generateClusterLabel creates a human-readable label from the most common tags.
func generateClusterLabel(notes []store.NoteVector, members []int) string {
	tagCount := make(map[string]int)
	for _, idx := range members {
		for _, tag := range notes[idx].Tags {
			tagCount[tag]++
		}
	}

	type tagFreq struct {
		tag   string
		count int
	}
	var sorted []tagFreq
	for tag, count := range tagCount {
		sorted = append(sorted, tagFreq{tag, count})
	}
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].count > sorted[j].count
	})

	if len(sorted) == 0 {
		// Fall back to the title of the first (alphabetical) member
		ids := make([]string, len(members))
		for i, idx := range members {
			ids[i] = notes[idx].Title
		}
		sort.Strings(ids)
		return ids[0]
	}

	label := sorted[0].tag
	if len(sorted) > 1 {
		label += ", " + sorted[1].tag
	}
	return label
}
