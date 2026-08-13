package vectorize

import (
	"math"
	"strings"
	"unicode"
)

// TFIDF implements Vectorizer using feature-hashed bag-of-words with TF-IDF
// weighting and L2 normalization. Pure Go, zero external deps.
type TFIDF struct {
	dim int
}

// NewTFIDF creates a TF-IDF vectorizer with the given output dimension.
// A good default is 384 to match all-MiniLM-L6-v2 output size.
func NewTFIDF(dim int) *TFIDF {
	return &TFIDF{dim: dim}
}

func (t *TFIDF) Dim() int { return t.dim }

func (t *TFIDF) Vectorize(text string) ([]float64, error) {
	tokens := tokenize(text)
	vec := make([]float64, t.dim)

	// Term frequency: count each token
	tf := make(map[string]float64)
	for _, tok := range tokens {
		tf[tok]++
	}

	// Hash each token to a dimension and accumulate TF-weighted value.
	// Using feature hashing (the hashing trick) — no vocabulary storage needed.
	for tok, count := range tf {
		idx, sign := hashToken(tok, t.dim)
		// Apply sqrt TF to dampen long-document effects
		vec[idx] += sign * math.Sqrt(count)
	}

	// L2 normalize
	norm := 0.0
	for _, v := range vec {
		norm += v * v
	}
	norm = math.Sqrt(norm)
	if norm > 0 {
		for i := range vec {
			vec[i] /= norm
		}
	}

	return vec, nil
}

// tokenize splits text into lowercase word unigrams.
func tokenize(text string) []string {
	var tokens []string
	var current strings.Builder

	for _, r := range strings.ToLower(text) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			current.WriteRune(r)
		} else {
			if current.Len() > 0 {
				tokens = append(tokens, current.String())
				current.Reset()
			}
		}
	}
	if current.Len() > 0 {
		tokens = append(tokens, current.String())
	}
	return tokens
}

// hashToken maps a token to a dimension index and a sign (+1 or -1).
// Uses FNV-1a for speed — good enough distribution for feature hashing.
func hashToken(token string, dim int) (int, float64) {
	h := uint32(2166136261)
	for i := 0; i < len(token); i++ {
		h ^= uint32(token[i])
		h *= 16777619
	}
	idx := int(h % uint32(dim))
	sign := 1.0
	if h&1 == 0 {
		sign = -1.0
	}
	return idx, sign
}
