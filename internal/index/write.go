package index

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/diamondBelema/lyap/internal/hopfield"
	"github.com/google/uuid"
	"gopkg.in/yaml.v3"
)

// Source indicates who is writing the note.
type Source int

const (
	SourceWeb      Source = iota // human via web UI
	SourceTUI                   // human via TUI
	SourceMCP                   // MCP agent
	SourceFileWatch             // direct file edit (reindex, not a new write)
)

// WriteOption modifies WriteNote behavior.
type WriteOption interface{}

// WithTags provides caller-supplied tags (skips AI tag extraction).
type WithTags []string

// WriteResult is returned by WriteNote.
type WriteResult struct {
	NoteID           string
	Path             string
	IsDuplicate      bool
	DuplicateOf      string
	SplitSuggestions []int // paragraph indices where splits are suggested
	ChunkIDs         []string // if auto-chunked, the IDs of the chunks
}

// Frontmatter represents the YAML frontmatter of a note.
type Frontmatter struct {
	ID         string   `yaml:"id"`
	CreatedAt  string   `yaml:"created_at"`
	UpdatedAt  string   `yaml:"updated_at"`
	Tags       []string `yaml:"tags"`
	TagsLocked bool     `yaml:"tags_locked"`
	Supersedes []string `yaml:"supersedes,omitempty"`
	ClusterID  string   `yaml:"cluster_id,omitempty"`
}

// WriteNote is the single write path for all callers.
func (idx *Index) WriteNote(content string, source Source, opts ...WriteOption) (*WriteResult, error) {
	// Parse options
	var callerTags []string
	for _, opt := range opts {
		switch v := opt.(type) {
		case WithTags:
			callerTags = []string(v)
		}
	}

	// Parse frontmatter and body
	fm, body := parseMarkdown(content)

	// Generate ID if new
	if fm.ID == "" {
		fm.ID = uuid.New().String()
	}
	if fm.CreatedAt == "" {
		fm.CreatedAt = time.Now().Format(time.RFC3339)
	}
	fm.UpdatedAt = time.Now().Format(time.RFC3339)

	// Handle tags
	if len(callerTags) > 0 {
		// Caller supplied tags — normalize and lock
		fm.Tags = normalizeTags(callerTags)
		fm.TagsLocked = true
	} else if !fm.TagsLocked && source != SourceFileWatch {
		// No caller tags and not locked — run AI extraction
		existingTags, _ := idx.store.AllTags()
		var existingList []string
		for tag := range existingTags {
			existingList = append(existingList, tag)
		}
		aiTags, err := idx.tags.ExtractTags(body, existingList)
		if err == nil && len(aiTags) > 0 {
			// Merge: prefer existing tags, add new ones
			fm.Tags = mergeTags(fm.Tags, aiTags, existingList)
		}
	}

	// Near-duplicate check
	result := &WriteResult{NoteID: fm.ID}
	if source != SourceFileWatch {
		dup := idx.checkDuplicate(body)
		if dup != "" {
			result.IsDuplicate = true
			result.DuplicateOf = dup
		}
	}

	// Atomicity check
	if source == SourceWeb || source == SourceTUI {
		// Interactive: suggest split points, don't block
		result.SplitSuggestions = idx.checkAtomicity(body)
	} else if source == SourceMCP {
		// Non-interactive: auto-chunk
		chunks := idx.autoChunk(body, fm)
		if len(chunks) > 1 {
			result.ChunkIDs = make([]string, 0, len(chunks))
			for _, chunk := range chunks {
				result.ChunkIDs = append(result.ChunkIDs, chunk.ID)
			}
		}
	}

	// Write markdown file(s) to disk
	notePath := filepath.Join(idx.cfg.VaultPath, fm.ID+".md")
	if err := writeMarkdownFile(notePath, fm, body); err != nil {
		return nil, fmt.Errorf("index: write file: %w", err)
	}
	result.Path = notePath

	// Ensure note is in the store immediately (don't wait for watcher)
	_ = idx.store.CreateNote(fm.ID, notePath, fm.TagsLocked, fm.Tags)

	// Store supersede relationships
	if len(fm.Supersedes) > 0 {
		idx.mu.Lock()
		for _, supID := range fm.Supersedes {
			idx.superseded[supID] = true
		}
		idx.mu.Unlock()
	}

	return result, nil
}

// WriteNoteFile writes a markdown file with the given frontmatter and body.
func writeMarkdownFile(path string, fm *Frontmatter, body string) error {
	// Ensure directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	// Marshal frontmatter
	fmBytes, err := yaml.Marshal(fm)
	if err != nil {
		return err
	}

	// Write file
	var sb strings.Builder
	sb.WriteString("---\n")
	sb.Write(fmBytes)
	sb.WriteString("---\n\n")
	sb.WriteString(body)

	return os.WriteFile(path, []byte(sb.String()), 0644)
}

// parseMarkdown splits a note into frontmatter and body.
func parseMarkdown(content string) (*Frontmatter, string) {
	fm := &Frontmatter{}

	if !strings.HasPrefix(content, "---") {
		return fm, content
	}

	parts := strings.SplitN(content, "---", 3)
	if len(parts) < 3 {
		return fm, content
	}

	yaml.Unmarshal([]byte(parts[1]), fm)
	return fm, parts[2]
}

// mergeTags combines existing note tags with AI-suggested tags.
// It prefers tags that already exist in the system, then adds new ones.
func mergeTags(existing []string, aiTags []string, systemTags []string) []string {
	systemSet := make(map[string]bool)
	for _, t := range systemTags {
		systemSet[t] = true
	}

	existingSet := make(map[string]bool)
	for _, t := range existing {
		existingSet[t] = true
	}

	var result []string
	// Keep existing tags first
	for _, t := range existing {
		result = append(result, t)
	}

	// Add AI tags that are either new to this note or match system tags
	for _, t := range aiTags {
		if existingSet[t] {
			continue
		}
		// Prefer tags that already exist in the system
		if systemSet[t] {
			result = append(result, t)
		}
	}

	// If still under 5, add remaining AI tags
	for _, t := range aiTags {
		if existingSet[t] {
			continue
		}
		alreadyAdded := false
		for _, r := range result {
			if r == t {
				alreadyAdded = true
				break
			}
		}
		if !alreadyAdded && len(result) < 5 {
			result = append(result, t)
		}
	}

	return normalizeTags(result)
}

// normalizeTags lowercases, deduplicates, and caps tags.
func normalizeTags(tags []string) []string {
	seen := make(map[string]bool)
	var result []string
	for _, tag := range tags {
		tag = strings.ToLower(strings.TrimSpace(tag))
		if tag == "" || seen[tag] {
			continue
		}
		seen[tag] = true
		result = append(result, tag)
		if len(result) >= 5 {
			break
		}
	}
	return result
}

// checkDuplicate queries X at high β to find near-duplicates.
func (idx *Index) checkDuplicate(body string) string {
	vec, err := idx.vect.Vectorize(body)
	if err != nil {
		return ""
	}

	idx.mu.RLock()
	defer idx.mu.RUnlock()

	if idx.X.Len() == 0 {
		return ""
	}

	results := hopfield.Recall(idx.X, vec, 10.0, nil, 1)
	if len(results) == 0 {
		return ""
	}

	if results[0].Score > idx.cfg.DuplicateThreshold {
		return results[0].ID
	}
	return ""
}

// checkAtomicity analyzes paragraph similarity and returns split points.
func (idx *Index) checkAtomicity(body string) []int {
	paragraphs := splitParagraphs(body)
	if len(paragraphs) < 3 {
		return nil
	}

	// Vectorize each paragraph
	vectors := make([][]float64, 0, len(paragraphs))
	for _, p := range paragraphs {
		vec, err := idx.vect.Vectorize(p)
		if err != nil {
			continue
		}
		vectors = append(vectors, vec)
	}

	if len(vectors) < 3 {
		return nil
	}

	// Compute consecutive similarities
	sims := hopfield.ConsecutiveSimilarity(vectors)

	// Find split points
	return hopfield.FindSplitPoints(sims, idx.cfg.AtomicityThreshold)
}

// autoChunk splits a note at detected boundaries and returns chunk info.
func (idx *Index) autoChunk(body string, parentFM *Frontmatter) []Frontmatter {
	paragraphs := splitParagraphs(body)
	if len(paragraphs) < 3 {
		return nil
	}

	// Vectorize each paragraph
	vectors := make([][]float64, 0, len(paragraphs))
	for _, p := range paragraphs {
		vec, err := idx.vect.Vectorize(p)
		if err != nil {
			continue
		}
		vectors = append(vectors, vec)
	}

	if len(vectors) < 3 {
		return nil
	}

	sims := hopfield.ConsecutiveSimilarity(vectors)
	splits := hopfield.FindSplitPoints(sims, idx.cfg.AtomicityThreshold)

	if len(splits) == 0 {
		return nil
	}

	// Create chunks
	chunks := make([]Frontmatter, 0)
	start := 0
	for _, split := range splits {
		chunkBody := strings.Join(paragraphs[start:split], "\n\n")
		chunk := Frontmatter{
			ID:         uuid.New().String(),
			CreatedAt:  parentFM.CreatedAt,
			UpdatedAt:  time.Now().Format(time.RFC3339),
			Tags:       parentFM.Tags, // inherit parent tags
			TagsLocked: false,
		}
		chunks = append(chunks, chunk)
		_ = chunkBody // would write to disk
		start = split
	}

	// Last chunk
	if start < len(paragraphs) {
		chunkBody := strings.Join(paragraphs[start:], "\n\n")
		chunk := Frontmatter{
			ID:         uuid.New().String(),
			CreatedAt:  parentFM.CreatedAt,
			UpdatedAt:  time.Now().Format(time.RFC3339),
			Tags:       parentFM.Tags,
			TagsLocked: false,
		}
		chunks = append(chunks, chunk)
		_ = chunkBody
	}

	return chunks
}

// splitParagraphs splits text into paragraphs (non-empty lines separated by blank lines).
func splitParagraphs(text string) []string {
	var paragraphs []string
	var current strings.Builder

	lines := strings.Split(text, "\n")
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			if current.Len() > 0 {
				paragraphs = append(paragraphs, current.String())
				current.Reset()
			}
		} else {
			if current.Len() > 0 {
				current.WriteString("\n")
			}
			current.WriteString(line)
		}
	}
	if current.Len() > 0 {
		paragraphs = append(paragraphs, current.String())
	}

	return paragraphs
}
