package cluster

import (
	"sort"
	"sync"
	"time"

	"github.com/diamondBelema/lyap/internal/store"
)

// ClusterJob runs hierarchical agglomerative clustering on changed notes.
type ClusterJob struct {
	store  *store.Store
	dim    int
	config Config
}

// Config holds clustering parameters.
type Config struct {
	// N is the minimum number of changed notes before triggering.
	N int

	// Hours is the minimum hours since last clustering.
	Hours float64
}

// NewClusterJob creates a clustering job.
func NewClusterJob(st *store.Store, dim int, config Config) *ClusterJob {
	return &ClusterJob{
		store:  st,
		dim:    dim,
		config: config,
	}
}

// Run performs the clustering job:
// 1. Check if N notes changed in the last X hours
// 2. Run hierarchical agglomerative clustering
// 3. Save cluster assignments
func (cj *ClusterJob) Run() error {
	since := time.Now().Add(-time.Duration(cj.config.Hours * float64(time.Hour)))

	notes, err := cj.store.GetChangedNotesSince(since, cj.config.N)
	if err != nil {
		return err
	}

	if len(notes) < cj.config.N {
		return nil // not enough notes changed
	}

	clusters := cj.Agglomerative(notes)

	// Save clusters and assignments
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

// ClusterResult holds a cluster with its assigned notes (output of clustering).
type ClusterResult struct {
	ID    string
	Label string
	Notes []string
}

// Agglomerative performs hierarchical agglomerative clustering.
// Returns a list of clusters with their assigned notes.
func (cj *ClusterJob) Agglomerative(notes []store.NoteVector) []ClusterResult {
	if len(notes) == 0 {
		return nil
	}

	n := len(notes)

	// Initialize: each note is its own cluster
	clusters := make([][]int, n)
	for i := range clusters {
		clusters[i] = []int{i}
	}

	// Compute initial distance matrix (cosine distance = 1 - cosine similarity)
	dist := make([][]float64, n)
	for i := range dist {
		dist[i] = make([]float64, n)
	}

	var mu sync.Mutex
	var wg sync.WaitGroup

	// Parallel computation of pairwise distances
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			wg.Add(1)
			go func(i, j int) {
				defer wg.Done()
				sim := cosineSimilarity(notes[i].Vector, notes[j].Vector)
				d := 1.0 - sim
				mu.Lock()
				dist[i][j] = d
				dist[j][i] = d
				mu.Unlock()
			}(i, j)
		}
	}
	wg.Wait()

	// Agglomerative merging
	active := make([]bool, n)
	for i := range active {
		active[i] = true
	}

	// Track cluster assignments
	clusterOf := make([]int, n)
	for i := range clusterOf {
		clusterOf[i] = i
	}

	for len(clusters) > 1 {
		// Find closest pair of clusters (single linkage)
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
					bestI = i
					bestJ = j
				}
			}
		}

		if bestI == -1 {
			break
		}

		// Merge: keep bestI, absorb bestJ
		clusters[bestI] = append(clusters[bestI], clusters[bestJ]...)
		for _, idx := range clusters[bestJ] {
			clusterOf[idx] = bestI
		}
		active[bestJ] = false

		// Update distances (single linkage: take minimum)
		for k := 0; k < n; k++ {
			if !active[k] || k == bestI {
				continue
			}
			newDist := dist[bestI][k]
			if dist[bestJ][k] < newDist {
				newDist = dist[bestJ][k]
			}
			dist[bestI][k] = newDist
			dist[k][bestI] = newDist
		}
	}

	// Collect results
	var result []ClusterResult
	for i := 0; i < n; i++ {
		if !active[i] {
			continue
		}
		members := clusters[i]
		if len(members) < 2 {
			continue // skip singleton clusters
		}

		// Generate label from most common tags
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

	return dot / (sqrt(normA) * sqrt(normB))
}

func sqrt(x float64) float64 {
	if x <= 0 {
		return 0
	}
	z := x
	for i := 0; i < 10; i++ {
		z = (z + x/z) / 2
	}
	return z
}

// generateClusterID creates a stable cluster ID from member note IDs.
func generateClusterID(notes []store.NoteVector, members []int) string {
	ids := make([]string, len(members))
	for i, idx := range members {
		ids[i] = notes[idx].ID
	}
	sort.Strings(ids)
	// Simple hash-like ID from sorted member IDs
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
		return "untitled"
	}

	// Use top 2 tags as label
	label := sorted[0].tag
	if len(sorted) > 1 {
		label += ", " + sorted[1].tag
	}
	return label
}