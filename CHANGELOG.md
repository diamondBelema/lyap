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
- `README.md` — project overview, architecture, build instructions
- `CHANGELOG.md` — this file
