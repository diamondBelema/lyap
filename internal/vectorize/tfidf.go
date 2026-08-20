package vectorize

import (
	"math"
	"strings"
	"unicode"
)

// Version bumps whenever the vectorization algorithm changes. When it differs
// from what's recorded in the store, all vectors are recomputed on next start.
const Version = 3

// TFIDF implements Vectorizer using feature-hashed bag-of-words with TF-IDF
// weighting and L2 normalization. Pure Go, zero external deps.
//
// Unlike plain hashed TF, it removes stopwords and weights terms by inverse
// document frequency (computed over the corpus via Learn/Observe), so common
// function words no longer dominate every vector and recall is query-sensitive.
type TFIDF struct {
	dim   int
	df    map[string]int // document frequency per term
	total int            // total documents seen
}

// NewTFIDF creates a TF-IDF vectorizer with the given output dimension.
// A good default is 384 to match all-MiniLM-L6-v2 output size.
func NewTFIDF(dim int) *TFIDF {
	return &TFIDF{dim: dim, df: map[string]int{}}
}

// Learner is implemented by vectorizers that can be trained on a corpus.
// The TF-IDF vectorizer uses it to compute inverse document frequencies.
type Learner interface {
	// Learn builds the IDF table from the given document corpus.
	Learn(docs []string)
	// Observe updates the IDF table with a single new document.
	Observe(text string)
}

func (t *TFIDF) Dim() int { return t.dim }

// Learn computes term document frequencies across the whole corpus.
// Call it before vectorizing so IDF weights are accurate.
func (t *TFIDF) Learn(docs []string) {
	t.df = make(map[string]int, len(t.df))
	t.total = len(docs)
	for _, doc := range docs {
		t.observe(tokenize(doc))
	}
}

// Observe updates the corpus stats with a single document.
func (t *TFIDF) Observe(text string) {
	t.total++
	t.observe(tokenize(text))
}

func (t *TFIDF) observe(toks []string) {
	seen := make(map[string]bool, len(toks))
	for _, tok := range toks {
		if !seen[tok] {
			t.df[tok]++
			seen[tok] = true
		}
	}
}

func (t *TFIDF) Vectorize(text string) ([]float64, error) {
	toks := tokenize(text)
	tf := make(map[string]int, len(toks))
	for _, tok := range toks {
		tf[tok]++
	}

	vec := make([]float64, t.dim)
	n := float64(t.total)
	if n < 1 {
		n = 1
	}

	for tok, count := range tf {
		// IDF with additive smoothing; terms unseen in the corpus get the
		// maximum weight (they are rare and therefore informative).
		df := float64(t.df[tok])
		idf := math.Log((n+1)/(df+1)) + 1.0

		idx, sign := hashToken(tok, t.dim)
		// Sublinear TF dampens long-document effects.
		vec[idx] += sign * (1.0 + math.Log(float64(count))) * idf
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

// tokenize splits text into lowercase word tokens, dropping stopwords.
func tokenize(text string) []string {
	var tokens []string
	var current strings.Builder

	for _, r := range strings.ToLower(text) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			current.WriteRune(r)
		} else {
			if current.Len() > 0 {
				tok := current.String()
				if !isStopword(tok) {
					tokens = append(tokens, tok)
				}
				current.Reset()
			}
		}
	}
	if current.Len() > 0 {
		tok := current.String()
		if !isStopword(tok) {
			tokens = append(tokens, tok)
		}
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

var stopwordSet = map[string]bool{}

func isStopword(tok string) bool { return stopwordSet[tok] }

var stopwords = `a an and are as at be been but by can could did do does for from had has have he her hers him his i if in into is it its like me more most my no not of on or our ours she should so some than that the their theirs them then there these they this those to too up us was we were what when where which while who whom why will with would you your yours`

func init() {
	for _, w := range strings.Fields(stopwords) {
		stopwordSet[w] = true
	}
}
