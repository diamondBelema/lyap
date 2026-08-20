package index

import (
	"fmt"
	"os"
	"path/filepath"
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

	// Train corpus-aware vectorizers (TF-IDF IDF table) on current notes
	if l, ok := vect.(vectorize.Learner); ok {
		if bodies, err := readCorpus(cfg.VaultPath); err == nil {
			l.Learn(bodies)
		}
	}

	return idx, nil
}

// readCorpus walks the vault and returns the body (frontmatter stripped) of
// every markdown note. Used to train corpus-aware vectorizers.
func readCorpus(vaultPath string) ([]string, error) {
	entries, err := os.ReadDir(vaultPath)
	if err != nil {
		return nil, err
	}

	var bodies []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(vaultPath, entry.Name()))
		if err != nil {
			continue
		}
		body := string(data)
		if strings.HasPrefix(body, "---") {
			parts := strings.SplitN(body, "---", 3)
			if len(parts) >= 3 {
				body = parts[2]
			}
		}
		bodies = append(bodies, body)
	}
	return bodies, nil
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
			ID:        n.ID,
			Title:     title,
			Tags:      n.Tags,
			CreatedAt: n.CreatedAt,
			UpdatedAt: n.UpdatedAt,
		}
	}
	return result, nil
}

// NoteInfo holds minimal note information for listing.
type NoteInfo struct {
	ID        string
	Title     string
	Tags      []string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NoteDetail holds full note information including content.
type NoteDetail struct {
	ID            string
	Title         string
	Path          string
	Tags          []string
	TagsLocked    bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
	Content       string // markdown body (without frontmatter)
	BodyStartLine int    // 1-indexed file line where the body starts
}

// GetNoteDetail returns full note information including content from disk.
func (idx *Index) GetNoteDetail(id string) (*NoteDetail, error) {
	n, err := idx.store.GetNote(id)
	if err != nil || n == nil {
		return nil, fmt.Errorf("note not found: %s", id)
	}

	// Read content from disk
	data, err := os.ReadFile(n.Path)
	if err != nil {
		return nil, fmt.Errorf("read note file: %w", err)
	}

	_, body := parseMarkdown(string(data))

	// Extract title from path
	title := n.Path
	if i := strings.LastIndex(title, "/"); i >= 0 {
		title = title[i+1:]
	}
	if i := strings.LastIndex(title, "."); i >= 0 {
		title = title[:i]
	}

	return &NoteDetail{
		ID:         n.ID,
		Title:      title,
		Path:       n.Path,
		Tags:       n.Tags,
		TagsLocked: n.TagsLocked,
		CreatedAt:  n.CreatedAt,
		UpdatedAt:  n.UpdatedAt,
		Content:    body,
	}, nil
}

// UpdateNoteContent updates a note's markdown file content.
func (idx *Index) UpdateNoteContent(id string, content string) error {
	n, err := idx.store.GetNote(id)
	if err != nil || n == nil {
		return fmt.Errorf("note not found: %s", id)
	}

	fm, body := parseMarkdown(content)
	if fm.ID == "" {
		fm.ID = id
	}
	fm.UpdatedAt = time.Now().Format(time.RFC3339)
	if fm.CreatedAt == "" {
		fm.CreatedAt = n.CreatedAt.Format(time.RFC3339)
	}
	fm.Tags = n.Tags
	fm.TagsLocked = n.TagsLocked

	return writeMarkdownFile(n.Path, fm, body)
}

// DeleteNoteFile deletes a note's markdown file from disk.
func (idx *Index) DeleteNoteFile(id string) error {
	n, err := idx.store.GetNote(id)
	if err != nil || n == nil {
		return fmt.Errorf("note not found: %s", id)
	}
	return os.Remove(n.Path)
}

// ToggleTask flips a checkbox item in a note's markdown (line is 1-indexed
// against the file). The note markdown is the source of truth: this edits the
// file through UpdateNoteContent, and the watcher re-derives tasks on reindex.
func (idx *Index) ToggleTask(noteID string, lineNo int) error {
	n, err := idx.store.GetNote(noteID)
	if err != nil || n == nil {
		return fmt.Errorf("note not found: %s", noteID)
	}

	data, err := os.ReadFile(n.Path)
	if err != nil {
		return fmt.Errorf("read note file: %w", err)
	}
	lines := strings.Split(string(data), "\n")
	if lineNo < 1 || lineNo > len(lines) {
		return fmt.Errorf("index: line %d out of range", lineNo)
	}

	line := lines[lineNo-1]
	// Flip the checkbox: [ ] <-> [x]
	if strings.Contains(line, "[ ]") {
		lines[lineNo-1] = strings.Replace(line, "[ ]", "[x]", 1)
	} else if strings.Contains(line, "[x]") || strings.Contains(line, "[X]") {
		lines[lineNo-1] = strings.Replace(strings.Replace(line, "[x]", "[ ]", 1), "[X]", "[ ]", 1)
	} else {
		return fmt.Errorf("index: line %d is not a task item", lineNo)
	}

	return idx.UpdateNoteContent(noteID, strings.Join(lines, "\n"))
}
