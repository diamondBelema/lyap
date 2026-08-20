package hopfield

import (
	"math"
	"sort"
)

// Scored pairs a note ID with its recall score.
type Scored struct {
	ID    string
	Score float64
}

// X holds the stored pattern matrix (n_notes × dim) and associated metadata.
type X struct {
	Vectors [][]float64 // row-major, each row is one note's embedding
	IDs     []string    // parallel to Vectors — note IDs
}

// Len returns the number of stored patterns.
func (m *X) Len() int { return len(m.IDs) }

// Dim returns the vector dimension.
func (m *X) Dim() int {
	if len(m.Vectors) == 0 {
		return 0
	}
	return len(m.Vectors[0])
}

// Recall performs a two-stage Hopfield retrieval.
//
// Stage 1: narrow to top-K candidates by cosine similarity (compute shortcut).
// Stage 2: full continuous Hopfield update over those K candidates,
//
//	β·(X_K · ξ) + log(decay_weight)  →  softmax  →  weighted sum of patterns.
//
// decayWeights must be parallel to m.IDs (one entry per stored pattern).
// A nil decayWeights treats all notes as equally fresh (no decay bias).
//
// Returns at most K results, sorted descending by score.
func Recall(m *X, query []float64, beta float64, decayWeights []float64, topK int) []Scored {
	n := m.Len()
	if n == 0 {
		return nil
	}

	dim := m.Dim()
	if len(query) != dim {
		panic("hopfield: query dimension mismatch")
	}

	// --- Stage 1: candidate pre-filter by cosine similarity -------------------
	type candidate struct {
		idx int
		sim float64
	}
	cands := make([]candidate, 0, min(topK, n))
	queryNorm := l2norm(query)

	for i, row := range m.Vectors {
		sim := dot(query, row) / (queryNorm * l2norm(row))
		cands = append(cands, candidate{idx: i, sim: sim})
	}

	// partial sort to get top-K
	if len(cands) > topK {
		sort.Slice(cands, func(i, j int) bool {
			return cands[i].sim > cands[j].sim
		})
		cands = cands[:topK]
	}

	// --- Stage 2: full Hopfield update over candidates -------------------------
	// logits = β * (X_K · ξ) + log(decay_weight)
	logits := make([]float64, len(cands))
	for i, c := range cands {
		logits[i] = beta * c.sim
		if decayWeights != nil {
			dw := decayWeights[c.idx]
			if dw > 0 {
				logits[i] += math.Log(dw)
			} else {
				logits[i] = -1e9 // force near-zero for decayed notes
			}
		}
	}

	// softmax
	maxLogit := logits[0]
	for _, v := range logits[1:] {
		if v > maxLogit {
			maxLogit = v
		}
	}
	sumExp := 0.0
	probs := make([]float64, len(logits))
	for i, v := range logits {
		probs[i] = math.Exp(v - maxLogit)
		sumExp += probs[i]
	}
	for i := range probs {
		probs[i] /= sumExp
	}

	// retrieved = Σ_i prob_i · X[cands[i].idx]
	retrieved := make([]float64, dim)
	for i, c := range cands {
		w := probs[i]
		row := m.Vectors[c.idx]
		for d := 0; d < dim; d++ {
			retrieved[d] += w * row[d]
		}
	}

	// Final score is relevance-first: how similar the candidate is to the query
	// (c.sim), nudged by agreement with the retrieved attractor pattern. Ranking
	// purely by the blend would let generic notes that resemble the centroid
	// beat genuinely relevant ones.
	type scored struct {
		idx   int
		score float64
	}
	retrievedNorm := l2norm(retrieved)
	scoredCands := make([]scored, len(cands))
	for i, c := range cands {
		att := dot(m.Vectors[c.idx], retrieved) / (l2norm(m.Vectors[c.idx]) * retrievedNorm)
		scoredCands[i] = scored{idx: c.idx, score: 0.7*c.sim + 0.3*att}
	}

	// sort descending by score
	sort.Slice(scoredCands, func(i, j int) bool {
		return scoredCands[i].score > scoredCands[j].score
	})

	results := make([]Scored, len(scoredCands))
	for i, sc := range scoredCands {
		results[i] = Scored{
			ID:    m.IDs[sc.idx],
			Score: sc.score,
		}
	}
	return results
}

// Add inserts a new pattern into X. Returns the index of the new row.
func (m *X) Add(id string, vec []float64) int {
	if len(m.Vectors) > 0 && len(vec) != m.Dim() {
		panic("hopfield: vector dimension mismatch")
	}
	idx := len(m.Vectors)
	m.Vectors = append(m.Vectors, vec)
	m.IDs = append(m.IDs, id)
	return idx
}

// Remove removes a pattern by note ID. Returns true if found and removed.
func (m *X) Remove(id string) bool {
	for i, eid := range m.IDs {
		if eid == id {
			m.Vectors = append(m.Vectors[:i], m.Vectors[i+1:]...)
			m.IDs = append(m.IDs[:i], m.IDs[i+1:]...)
			return true
		}
	}
	return false
}

// Replace updates an existing pattern's vector by note ID.
// Returns true if found and replaced.
func (m *X) Replace(id string, vec []float64) bool {
	if len(m.Vectors) > 0 && len(vec) != m.Dim() {
		panic("hopfield: vector dimension mismatch")
	}
	for i, eid := range m.IDs {
		if eid == id {
			m.Vectors[i] = vec
			return true
		}
	}
	return false
}

// SimilarityMatrix returns the full pairwise cosine similarity matrix (n × n).
func SimilarityMatrix(m *X) [][]float64 {
	n := m.Len()
	mat := make([][]float64, n)
	norms := make([]float64, n)
	for i := range norms {
		norms[i] = l2norm(m.Vectors[i])
	}
	for i := 0; i < n; i++ {
		mat[i] = make([]float64, n)
		for j := 0; j < n; j++ {
			mat[i][j] = dot(m.Vectors[i], m.Vectors[j]) / (norms[i] * norms[j])
		}
	}
	return mat
}

// AveragePairwiseSimilarity returns the mean cosine similarity across all
// unique pairs of vectors. Used for the atomicity check.
func AveragePairwiseSimilarity(m *X) float64 {
	n := m.Len()
	if n < 2 {
		return 1.0
	}
	sum := 0.0
	count := 0
	norms := make([]float64, n)
	for i := range norms {
		norms[i] = l2norm(m.Vectors[i])
	}
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			sum += dot(m.Vectors[i], m.Vectors[j]) / (norms[i] * norms[j])
			count++
		}
	}
	return sum / float64(count)
}

// ConsecutiveSimilarity returns cosine similarity between consecutive vectors.
// Used for TextTiling-style topic boundary detection.
func ConsecutiveSimilarity(vectors [][]float64) []float64 {
	if len(vectors) < 2 {
		return nil
	}
	sims := make([]float64, len(vectors)-1)
	for i := 0; i < len(vectors)-1; i++ {
		n1 := l2norm(vectors[i])
		n2 := l2norm(vectors[i+1])
		sims[i] = dot(vectors[i], vectors[i+1]) / (n1 * n2)
	}
	return sims
}

// FindSplitPoints identifies topic boundaries where consecutive similarity
// drops sharply. Returns indices where a split should occur.
func FindSplitPoints(sims []float64, threshold float64) []int {
	if len(sims) < 2 {
		return nil
	}

	// compute mean and stddev of similarities
	mean, stddev := stats(sims)
	cutoff := mean - threshold*stddev

	var splits []int
	for i, s := range sims {
		if s < cutoff {
			splits = append(splits, i+1) // split after paragraph i
		}
	}
	return splits
}

func stats(v []float64) (mean, stddev float64) {
	n := float64(len(v))
	for _, x := range v {
		mean += x
	}
	mean /= n
	for _, x := range v {
		d := x - mean
		stddev += d * d
	}
	stddev = math.Sqrt(stddev / n)
	return
}

func dot(a, b []float64) float64 {
	s := 0.0
	for i := range a {
		s += a[i] * b[i]
	}
	return s
}

func l2norm(v []float64) float64 {
	s := 0.0
	for _, x := range v {
		s += x * x
	}
	return math.Sqrt(s)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
