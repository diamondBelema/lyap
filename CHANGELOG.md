# Changelog

All notable changes to Lyap will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Added
- `internal/hopfield/` — core retrieval engine
  - `Recall()` — two-stage Hopfield retrieval with decay bias
  - `X` matrix — Add, Remove, Replace operations
  - `SimilarityMatrix()` — full pairwise cosine similarity
  - `AveragePairwiseSimilarity()` — for atomicity check
  - `ConsecutiveSimilarity()` — TextTiling-style boundary detection
  - `FindSplitPoints()` — topic boundary identification
  - Unit tests against hand-computed small matrix
  - Benchmark with 10k patterns, 384-dim
- `internal/vectorize/` — swappable embedding backend
  - `Vectorizer` interface — `Vectorize(text) → []float64`
  - `TFIDF` — pure Go feature-hashed bag-of-words, L2-normalized
  - `Sidecar` — HTTP client to Rust sidecar (`!nosidecar` build tag)
  - `APIClient` — OpenAI-compatible `/v1/embeddings` endpoint
  - `Config` — provider selection (sidecar/api/tfidf)
  - `EnsureSidecar()` — first-run binary + model download stub
  - Tests for vectorization, tokenization, hashing
- `internal/store/` — SQLite index layer
  - Schema: notes, vectors, tags, clusters, access_log
  - Note CRUD: CreateNote, GetNote, ListNotes, DeleteNote
  - Vector storage: SaveVector, GetVector, LoadAllVectors
  - Tag operations: ReplaceTags, NotesByTag, AllTags
  - Access log: RecordAccess, GetLastAccess, DecayWeight
  - Cluster operations: SaveCluster, GetCluster, ListClusters
  - Decay weights: GetDecayWeights, GetDecayWeight
- `internal/index/` — file watcher, reindex pipeline, WriteNote
  - Config: vault path, β default, halflife, clustering thresholds
  - Index struct: X matrix coordination, recall with decay, access tracking
  - WriteNote(): single write path for all callers
  - Near-duplicate check via high-β recall
  - Atomicity check: TextTiling split point detection
  - Auto-chunk for MCP agents (inherits parent tags)
  - Frontmatter parsing, tag normalization
  - File watcher (fsnotify): debounced reindex, auto-remove on delete
  - ReindexAll: full vault rescan
- `cmd/lyap/` — CLI entry point
  - Flags: --vault, --web, --port, --vectorizer
  - Store, vectorizer, index initialization
  - File watcher startup
- `tui/` — bubbletea frontend
  - List view: scrollable note list, cursor navigation
  - Recall view: text input, β display, results with scores
  - Editor view: text input for new notes
  - Keyboard shortcuts: / recall, n new, esc back, j/k navigate
- `web/` — HTTP server + datastar web UI
  - Server: routes, API endpoints (/api/recall, /api/notes)
  - Templates: index page, recall page
- `docs/index.html` — landing page for GitHub Pages
  - Interactive Hopfield basin canvas visualization
  - Real-time β slider controlling particle drift
  - Sections: how it works, comparison vs hosted stores, architecture grid
- `README.md` — project overview, architecture, build instructions
- `CHANGELOG.md` — this file
