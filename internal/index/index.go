package index

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/diamondBelema/lyap/internal/hopfield"
	"github.com/diamondBelema/lyap/internal/store"
	"github.com/diamondBelema/lyap/internal/tagger"
	"github.com/diamondBelema/lyap/internal/vectorize"
)

// Index is the central coordinator for notes, vectors, and recall.
// It owns the in-memory X matrix and coordinates all operations.
type Index struct {
	cfg Config

	mu    sync.RWMutex
	X     *hopfield.X
	store *store.Store
	vect  vectorize.Vectorizer
	tags  tagger.TagExtractor

	// Superseded note IDs (hard override — forced to zero in recall)
	superseded map[string]bool
}

// New creates a new Index, loading existing data from the store.
func New(cfg Config, st *store.Store, vect vectorize.Vectorizer, tags tagger.TagExtractor) (*Index, error) {
	idx := &Index{
		cfg:        cfg,
		X:          &hopfield.X{},
		store:      st,
		vect:       vect,
		tags:       tags,
		superseded: make(map[string]bool),
	}

	// Load existing vectors into X
	if err := idx.loadX(); err != nil {
		return nil, fmt.Errorf("index: load X: %w", err)
	}

	return idx, nil
}

// loadX rebuilds the in-memory X matrix from the store.
func (idx *Index) loadX() error {
	ids, vectors, err := idx.store.LoadAllVectors()
	if err != nil {
		return err
	}

	idx.mu.Lock()
	defer idx.mu.Unlock()

	idx.X = &hopfield.X{
		Vectors: make([][]float64, len(vectors)),
		IDs:     make([]string, len(ids)),
	}
	copy(idx.X.IDs, ids)
	copy(idx.X.Vectors, vectors)

	return nil
}

// Recall performs a two-stage Hopfield retrieval with decay.
func (idx *Index) Recall(query []float64, beta float64, topK int) []hopfield.Scored {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	now := time.Now()

	// Get decay weights from store
	decayMap, err := idx.store.GetDecayWeights(now, idx.cfg.HalflifeDays)
	if err != nil {
		// Fallback: no decay
		decayMap = nil
	}

	// Force superseded notes to zero
	if decayMap != nil {
		for id := range idx.superseded {
			decayMap[id] = 0.0
		}
	}

	// Convert map to slice parallel to X.IDs
	var decayWeights []float64
	if decayMap != nil {
		decayWeights = make([]float64, len(idx.X.IDs))
		for i, id := range idx.X.IDs {
			if w, ok := decayMap[id]; ok {
				decayWeights[i] = w
			} else {
				decayWeights[i] = 1.0 // no access record = full weight
			}
		}
	}

	return hopfield.Recall(idx.X, query, beta, decayWeights, topK)
}

// RecallWithAccess performs recall and records that the returned notes
// were accessed (keeps them warm).
func (idx *Index) RecallWithAccess(query []float64, beta float64, topK int) []hopfield.Scored {
	results := idx.Recall(query, beta, topK)

	// Record access for returned notes
	for _, r := range results {
		_ = idx.store.RecordAccess(r.ID)
	}

	return results
}

// Len returns the number of stored patterns.
func (idx *Index) Len() int {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	return idx.X.Len()
}

// RecallByName takes a text query, vectorizes it, and performs recall.
// Returns the scored results.
func (idx *Index) RecallByName(query string, beta float64) ([]hopfield.Scored, error) {
	vec, err := idx.vect.Vectorize(query)
	if err != nil {
		return nil, fmt.Errorf("index: vectorize query: %w", err)
	}
	return idx.RecallWithAccess(vec, beta, idx.cfg.TopK), nil
}

// Store returns the underlying store (for external operations like tag updates).
func (idx *Index) Store() *store.Store {
	return idx.store
}

// Vectorizer returns the underlying vectorizer.
func (idx *Index) Vectorizer() vectorize.Vectorizer {
	return idx.vect
}

// ListNotes returns all notes with their titles and tags.
func (idx *Index) ListNotes() ([]NoteInfo, error) {
	notes, err := idx.store.ListNotes()
	if err != nil {
		return nil, err
	}

	result := make([]NoteInfo, len(notes))
	for i, n := range notes {
		// Extract title from path (filename without extension)
		title := n.Path
		if idx := strings.LastIndex(title, "/"); idx >= 0 {
			title = title[idx+1:]
		}
		if idx := strings.LastIndex(title, "."); idx >= 0 {
			title = title[:idx]
		}

		result[i] = NoteInfo{
			ID:    n.ID,
			Title: title,
			Tags:  n.Tags,
		}
	}
	return result, nil
}

// NoteInfo holds minimal note information for listing.
type NoteInfo struct {
	ID    string
	Title string
	Tags  []string
}
