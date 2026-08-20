package index

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/diamondBelema/lyap/internal/cluster"
	"github.com/diamondBelema/lyap/internal/hopfield"
	"github.com/diamondBelema/lyap/internal/tasks"
	"github.com/diamondBelema/lyap/internal/vectorize"
	"github.com/fsnotify/fsnotify"
	"gopkg.in/yaml.v3"
)

// Watcher watches the vault directory for changes and triggers reindexing.
type Watcher struct {
	idx  *Index
	w    *fsnotify.Watcher
	done chan struct{}

	lastCluster time.Time
}

// NewWatcher creates a file watcher for the vault directory.
func NewWatcher(idx *Index) (*Watcher, error) {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("index: watcher: %w", err)
	}

	vw := &Watcher{
		idx:  idx,
		w:    w,
		done: make(chan struct{}),
	}

	// Add vault directory and all subdirectories
	if err := vw.addRecursive(idx.cfg.VaultPath); err != nil {
		w.Close()
		return nil, err
	}

	go vw.loop()
	return vw, nil
}

// addRecursive adds a directory and all subdirectories to the watcher.
func (vw *Watcher) addRecursive(dir string) error {
	return filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return vw.w.Add(path)
		}
		return nil
	})
}

// loop is the main event loop for the file watcher.
func (vw *Watcher) loop() {
	debounce := time.NewTimer(0)
	if !debounce.Stop() {
		<-debounce.C
	}
	debounced := false

	for {
		select {
		case event, ok := <-vw.w.Events:
			if !ok {
				return
			}

			// Only care about .md files
			if !strings.HasSuffix(event.Name, ".md") {
				continue
			}

			// On write/create, debounce and reindex
			if event.Op&(fsnotify.Write|fsnotify.Create) != 0 {
				if !debounced {
					debounced = true
					debounce.Reset(200 * time.Millisecond)
				}
			}

			// On remove, remove from X
			if event.Op&fsnotify.Remove != 0 {
				vw.handleRemove(event.Name)
			}

		case <-debounce.C:
			debounced = false
			vw.reindex()
			vw.recluster()

		case <-vw.done:
			return
		}
	}
}

// handleRemove removes a note from X when its file is deleted.
func (vw *Watcher) handleRemove(path string) {
	// Extract note ID from filename
	name := filepath.Base(path)
	noteID := strings.TrimSuffix(name, ".md")
	if noteID == name {
		return // not a note file
	}

	vw.idx.mu.Lock()
	defer vw.idx.mu.Unlock()

	vw.idx.X.Remove(noteID)
	delete(vw.idx.superseded, noteID)

	log.Printf("index: removed note %s", noteID)
}

// reindex scans the vault and updates X + SQLite.
func (vw *Watcher) reindex() {
	// Rebuild corpus statistics first so per-file vectorization uses correct
	// IDF weights (files are the source of truth; learned stats may be stale).
	if l, ok := vw.idx.vect.(vectorize.Learner); ok {
		if bodies, err := readCorpus(vw.idx.cfg.VaultPath); err == nil {
			l.Learn(bodies)
		}
	}

	entries, err := os.ReadDir(vw.idx.cfg.VaultPath)
	if err != nil {
		log.Printf("index: reindex read dir: %v", err)
		return
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}

		path := filepath.Join(vw.idx.cfg.VaultPath, entry.Name())
		vw.reindexFile(path)
	}
}

// reindexFile re-indexes a single markdown file.
func (vw *Watcher) reindexFile(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Printf("index: read file %s: %v", path, err)
		return
	}

	content := string(data)

	// Parse frontmatter
	fm := &Frontmatter{}
	body := content
	if strings.HasPrefix(content, "---") {
		parts := strings.SplitN(content, "---", 3)
		if len(parts) >= 3 {
			yaml.Unmarshal([]byte(parts[1]), fm)
			body = parts[2]
		}
	}

	if fm.ID == "" {
		// No frontmatter — this might be a stray file, skip
		return
	}

	// Ensure note exists in store
	if err := ensureNoteInStore(vw.idx, fm, path); err != nil {
		log.Printf("index: ensure note in store %s: %v", fm.ID, err)
		return
	}

	// Vectorize
	vec, err := vw.idx.vect.Vectorize(body)
	if err != nil {
		log.Printf("index: vectorize %s: %v", fm.ID, err)
		return
	}

	// Update store
	_ = vw.idx.store.SaveVector(fm.ID, vec)

	// Extract checkbox tasks (derived/disposable cache)
	if err := vw.idx.store.ClearTasksForNote(fm.ID); err != nil {
		log.Printf("index: clear tasks for %s: %v", fm.ID, err)
	}
	for _, tk := range tasks.ParseNote(fm.ID, content) {
		if err := vw.idx.store.SaveTask(tk); err != nil {
			log.Printf("index: save task for %s: %v", fm.ID, err)
		}
	}

	// Update in-memory X
	vw.idx.mu.Lock()
	defer vw.idx.mu.Unlock()

	if !vw.idx.X.Replace(fm.ID, vec) {
		// Not in X yet — add it
		vw.idx.X.Add(fm.ID, vec)
	}

	// Track supersede relationships
	if len(fm.Supersedes) > 0 {
		for _, supID := range fm.Supersedes {
			vw.idx.superseded[supID] = true
		}
	}
}

// Close stops the watcher.
func (vw *Watcher) Close() {
	close(vw.done)
	vw.w.Close()
}

// ReindexAll forces a full reindex of the vault.
func (vw *Watcher) ReindexAll() error {
	// Clear existing X
	vw.idx.mu.Lock()
	vw.idx.X = &hopfield.X{}
	vw.idx.superseded = make(map[string]bool)
	vw.idx.mu.Unlock()

	// Scan all files
	vw.reindex()

	// Rebuild clusters unconditionally on a full reindex
	return vw.recluster()
}

// EnsureClusters rebuilds the derived cluster table if needed (startup path).
func (vw *Watcher) EnsureClusters() error {
	return vw.recluster()
}

// recluster rebuilds the derived cluster table when the vault has enough notes
// and enough time has passed since the last clustering run.
func (vw *Watcher) recluster() error {
	if vw.idx.Len() < vw.idx.cfg.ClusterN {
		return nil
	}
	cooldown := time.Duration(vw.idx.cfg.ClusterHours * float64(time.Hour))
	if cooldown > 0 && !vw.lastCluster.IsZero() && time.Since(vw.lastCluster) < cooldown {
		return nil
	}

	cj := cluster.NewClusterJob(vw.idx.store, cluster.Config{
		MinSim:   0.45,
		MinNotes: vw.idx.cfg.ClusterN,
	})
	if err := cj.Run(); err != nil {
		log.Printf("index: recluster: %v", err)
		return err
	}
	vw.lastCluster = time.Now()
	log.Printf("index: clusters rebuilt")
	return nil
}

// ensureNoteInStore creates a note record in the store if it doesn't exist.
func ensureNoteInStore(idx *Index, fm *Frontmatter, path string) error {
	existing, err := idx.store.GetNote(fm.ID)
	if err != nil {
		return err
	}
	if existing == nil {
		return idx.store.CreateNote(fm.ID, path, fm.TagsLocked, fm.Tags)
	}
	return nil
}
