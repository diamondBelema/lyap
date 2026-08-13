# Lyap

AI-legible, self-organizing memory. Markdown-native, with a Hopfield network retrieval core that converges to stable attractors rather than drifting.

Named for the Lyapunov function — the energy-style quantity that proves a Hopfield network's update rule converges.

## What it does

Lyap is a note vault where everything is a markdown file. Notes are retrieved by attention-based similarity recall, not folder hierarchy. The more you access a note, the warmer it stays. Unused notes fade gracefully.

- **Recall via continuous Hopfield network** — `retrieved = Xᵗ · softmax(β · X · ξ + bias)`
- **Two-stage pipeline** — candidate pre-filter (compute) then full Hopfield update (ranking)
- **Access-recency decay** — exponential, 7-day half-life (configurable), notes warm on recall
- **Atomicity check** — detects multi-idea notes and suggests splits
- **Auto-tagging** — LLM extraction on save (BYOK: Groq, Ollama, OpenAI-compatible)
- **Periodic clustering** — hierarchical agglomerative, human-readable labels

## Architecture

```
/internal/hopfield/    -- update rule + decay bias, pure math, no I/O
/internal/vectorize/   -- Vectorizer interface + sidecar + TF-IDF fallback
/internal/store/       -- SQLite index, access_log
/internal/index/       -- file watcher, reindex pipeline, WriteNote()
/web/                  -- templ + datastar, thin frontend only
/tui/                  -- bubbletea, thin frontend only
/cmd/lyap/             -- entry point
```

## Building

```bash
# Standard build (with sidecar support)
go build ./cmd/lyap

# Without sidecar (distro packagers, security-conscious)
go build -tags nosidecar ./cmd/lyap
```

## Status

Early development. Core retrieval (`internal/hopfield/`) is implemented and tested.

### Done
- [x] `hopfield.Recall()` — pure function, unit-tested against hand-computed matrix
- [x] `hopfield.X` — Add, Remove, Replace, SimilarityMatrix, AveragePairwiseSimilarity
- [x] TextTiling-style split point detection (ConsecutiveSimilarity, FindSplitPoints)
- [x] `vectorize.Vectorizer` interface
- [x] `vectorize.TFIDF` — pure Go feature-hashed bag-of-words, L2-normalized
- [x] `vectorize.Sidecar` — HTTP client to Rust sidecar (build-tagged `!nosidecar`)
- [x] `vectorize.APIClient` — OpenAI-compatible `/v1/embeddings` endpoint
- [x] `store.Store` — SQLite schema, Note CRUD, Vector storage, Tag operations, Access log

### In Progress
- [ ] `internal/index/` — file watcher, WriteNote, atomicity, reindex pipeline
- [ ] `cmd/lyap/` — CLI flags, config, wiring
- [ ] `tui/` — bubbletea frontend
- [ ] `web/` — templ + datastar frontend
- [ ] Rust sidecar binary (separate project)
- [ ] MCP server (later phase)

## License

TBD
