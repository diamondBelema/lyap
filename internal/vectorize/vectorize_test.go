package vectorize

import (
	"math"
	"testing"
)

func TestTFIDF_Vectorize(t *testing.T) {
	v := NewTFIDF(384)

	vec, err := v.Vectorize("hello world")
	if err != nil {
		t.Fatal(err)
	}

	if len(vec) != 384 {
		t.Fatalf("expected dim 384, got %d", len(vec))
	}

	// L2 norm should be ~1
	norm := 0.0
	for _, x := range vec {
		norm += x * x
	}
	norm = math.Sqrt(norm)
	if math.Abs(norm-1.0) > 1e-6 {
		t.Errorf("expected L2 norm ~1.0, got %f", norm)
	}
}

func TestTFIDF_Dim(t *testing.T) {
	v := NewTFIDF(100)
	if v.Dim() != 100 {
		t.Errorf("expected dim 100, got %d", v.Dim())
	}
}

func TestTFIDF_DifferentTextsProduceDifferentVectors(t *testing.T) {
	v := NewTFIDF(384)

	a, _ := v.Vectorize("machine learning neural networks")
	b, _ := v.Vectorize("cooking recipe pasta sauce")

	// Cosine similarity should be low for unrelated texts
	sim := 0.0
	for i := range a {
		sim += a[i] * b[i]
	}
	if sim > 0.5 {
		t.Errorf("expected low similarity between unrelated texts, got %f", sim)
	}
}

func TestTFIDF_SimilarTextsProduceSimilarVectors(t *testing.T) {
	v := NewTFIDF(384)

	a, _ := v.Vectorize("machine learning is a subset of artificial intelligence")
	b, _ := v.Vectorize("machine learning is part of artificial intelligence")

	// Cosine similarity should be high for paraphrases
	sim := 0.0
	for i := range a {
		sim += a[i] * b[i]
	}
	if sim < 0.5 {
		t.Errorf("expected high similarity between paraphrases, got %f", sim)
	}
}

func TestTFIDF_EmptyText(t *testing.T) {
	v := NewTFIDF(384)

	vec, err := v.Vectorize("")
	if err != nil {
		t.Fatal(err)
	}

	// Should return zero vector
	norm := 0.0
	for _, x := range vec {
		norm += x * x
	}
	if norm > 1e-10 {
		t.Errorf("expected zero vector for empty text, got norm %f", norm)
	}
}

func TestTFIDF_LearnedCorpusChangesRanking(t *testing.T) {
	v := NewTFIDF(384)
	v.Learn([]string{
		"distributed systems replicate data across many nodes",
		"kubernetes orchestrates containers across a cluster",
		"distributed consensus keeps replicas consistent",
	})

	// A query about distributed/replication should rank the distributed notes
	// above the kubernetes note now that IDF knows "across" is common.
	q, _ := v.Vectorize("distributed replication consensus")
	a, _ := v.Vectorize("distributed systems replicate data across many nodes")
	b, _ := v.Vectorize("kubernetes orchestrates containers across a cluster")

	simQa := cosine(q, a)
	simQb := cosine(q, b)
	if simQa <= simQb {
		t.Errorf("expected distributed note (%f) to beat kubernetes note (%f)", simQa, simQb)
	}
}

func cosine(a, b []float64) float64 {
	s := 0.0
	for i := range a {
		s += a[i] * b[i]
	}
	return s
}

func TestTokenize(t *testing.T) {
	tokens := tokenize("Hello, World! This is a test.")
	expected := []string{"hello", "world", "test"}

	if len(tokens) != len(expected) {
		t.Fatalf("expected %d tokens, got %d", len(expected), len(tokens))
	}
	for i, tok := range tokens {
		if tok != expected[i] {
			t.Errorf("token %d: expected %q, got %q", i, expected[i], tok)
		}
	}
}

func TestHashToken(t *testing.T) {
	// Just verify hashToken returns valid values — exact distribution
	// doesn't matter for feature hashing, only that it's deterministic.
	idx1, sign1 := hashToken("hello", 384)
	idx2, sign2 := hashToken("world", 384)

	if idx1 < 0 || idx1 >= 384 {
		t.Errorf("index out of range: %d", idx1)
	}
	if idx2 < 0 || idx2 >= 384 {
		t.Errorf("index out of range: %d", idx2)
	}
	if sign1 != 1.0 && sign1 != -1.0 {
		t.Errorf("sign should be +1 or -1, got %f", sign1)
	}
	if sign2 != 1.0 && sign2 != -1.0 {
		t.Errorf("sign should be +1 or -1, got %f", sign2)
	}

	// Same token should always hash to same value
	idx3, sign3 := hashToken("hello", 384)
	if idx1 != idx3 || sign1 != sign3 {
		t.Error("same token should be deterministic")
	}
}

func BenchmarkTFIDF_Vectorize(b *testing.B) {
	v := NewTFIDF(384)
	text := "machine learning is a subset of artificial intelligence that focuses on building systems that learn from data"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v.Vectorize(text)
	}
}
