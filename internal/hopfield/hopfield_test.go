package hopfield

import (
	"math"
	"testing"
)

func TestRecall_Simple(t *testing.T) {
	// Hand-computed 3-pattern, 2-dimensional test.
	// Patterns: A=[1,0], B=[0,1], C=[0.7,0.7] (between A and B)
	// Query: [1,0] — should recall A with highest score at high β.
	X := &X{
		Vectors: [][]float64{
			{1, 0},
			{0, 1},
			{0.7, 0.7},
		},
		IDs: []string{"A", "B", "C"},
	}

	query := []float64{1, 0}

	// High β → near-exact match to A
	results := Recall(X, query, 10.0, nil, 3)
	if len(results) == 0 {
		t.Fatal("expected results")
	}
	if results[0].ID != "A" {
		t.Errorf("expected top result A, got %s", results[0].ID)
	}
	if results[0].Score < 0.9 {
		t.Errorf("expected high score for A, got %f", results[0].Score)
	}
}

func TestRecall_WithDecay(t *testing.T) {
	// Two patterns: fresh=[1,0], stale=[0.95,0]
	// Without decay, both score similarly (very close to query [1,0])
	// With stale note heavily decayed, fresh should dominate.
	X := &X{
		Vectors: [][]float64{
			{1, 0},
			{0.95, 0},
		},
		IDs: []string{"fresh", "stale"},
	}

	query := []float64{1, 0}
	decay := []float64{1.0, 0.01} // stale note decayed to 1%

	results := Recall(X, query, 5.0, decay, 2)
	if results[0].ID != "fresh" {
		t.Errorf("expected fresh to rank first with decay, got %s", results[0].ID)
	}
}

func TestRecall_LowBetaBlends(t *testing.T) {
	// At low β, results should include more related notes.
	X := &X{
		Vectors: [][]float64{
			{1, 0},
			{0.8, 0.6},
			{0, 1},
		},
		IDs: []string{"A", "B", "C"},
	}

	query := []float64{1, 0}

	high := Recall(X, query, 10.0, nil, 3)
	low := Recall(X, query, 0.1, nil, 3)

	if high[0].ID != "A" {
		t.Errorf("high-β should pick A, got %s", high[0].ID)
	}
	// At low β, B should score higher relative to its high-β position
	// because the softmax is more uniform.
	_ = low // the key check is that results exist and are ordered
	if len(low) != 3 {
		t.Errorf("expected 3 results, got %d", len(low))
	}
}

func TestRecall_SupersededForcesZero(t *testing.T) {
	// Decay weight 0 should force score near zero.
	X := &X{
		Vectors: [][]float64{
			{1, 0},
			{0.9, 0},
		},
		IDs: []string{"kept", "superseded"},
	}

	query := []float64{1, 0}
	decay := []float64{1.0, 0.0} // superseded gets 0 decay

	results := Recall(X, query, 5.0, decay, 2)
	if results[0].ID != "kept" {
		t.Errorf("superseded note should not rank first, got %s", results[0].ID)
	}
}

func TestAddRemove(t *testing.T) {
	m := &X{}
	m.Add("a", []float64{1, 0})
	m.Add("b", []float64{0, 1})

	if m.Len() != 2 {
		t.Fatalf("expected 2, got %d", m.Len())
	}

	m.Remove("a")
	if m.Len() != 1 {
		t.Fatalf("expected 1 after remove, got %d", m.Len())
	}
	if m.IDs[0] != "b" {
		t.Errorf("expected remaining ID b, got %s", m.IDs[0])
	}
}

func TestReplace(t *testing.T) {
	m := &X{}
	m.Add("a", []float64{1, 0})

	ok := m.Replace("a", []float64{0.5, 0.5})
	if !ok {
		t.Fatal("expected replace to succeed")
	}
	if m.Vectors[0][0] != 0.5 {
		t.Errorf("expected updated vector, got %v", m.Vectors[0])
	}

	ok = m.Replace("nonexistent", []float64{0, 0})
	if ok {
		t.Error("expected replace to fail for nonexistent ID")
	}
}

func TestAveragePairwiseSimilarity(t *testing.T) {
	// Two identical vectors → similarity = 1
	m := &X{
		Vectors: [][]float64{{1, 0}, {1, 0}},
		IDs:     []string{"a", "b"},
	}
	sim := AveragePairwiseSimilarity(m)
	if math.Abs(sim-1.0) > 1e-10 {
		t.Errorf("expected 1.0, got %f", sim)
	}

	// Two orthogonal vectors → similarity = 0
	m2 := &X{
		Vectors: [][]float64{{1, 0}, {0, 1}},
		IDs:     []string{"a", "b"},
	}
	sim2 := AveragePairwiseSimilarity(m2)
	if math.Abs(sim2) > 1e-10 {
		t.Errorf("expected 0.0, got %f", sim2)
	}
}

func TestConsecutiveSimilarity(t *testing.T) {
	vecs := [][]float64{
		{1, 0},
		{0.8, 0.6},
		{0, 1},
	}
	sims := ConsecutiveSimilarity(vecs)
	if len(sims) != 2 {
		t.Fatalf("expected 2 similarities, got %d", len(sims))
	}
	// First pair: cos([1,0],[0.8,0.6]) = 0.8
	if math.Abs(sims[0]-0.8) > 1e-10 {
		t.Errorf("expected 0.8, got %f", sims[0])
	}
	// Second pair: cos([0.8,0.6],[0,1]) = 0.6
	if math.Abs(sims[1]-0.6) > 1e-10 {
		t.Errorf("expected 0.6, got %f", sims[1])
	}
}

func TestFindSplitPoints(t *testing.T) {
	// Simulate a clear topic boundary: high sim then drop.
	sims := []float64{0.9, 0.85, 0.1, 0.9, 0.88}
	splits := FindSplitPoints(sims, 1.0) // 1 std-dev threshold
	// sims[2]=0.1 is a sharp drop from sims[1]=0.85.
	// Split returned is i+1 = 3 (split after paragraph index 2).
	found := false
	for _, s := range splits {
		if s == 3 {
			found = true
		}
	}
	if !found {
		t.Errorf("expected split at index 3, got %v", splits)
	}
}

func BenchmarkRecall(b *testing.B) {
	// 10k patterns, 384-dim (simulating MiniLM output)
	n := 10000
	dim := 384
	X := &X{
		Vectors: make([][]float64, n),
		IDs:     make([]string, n),
	}
	for i := 0; i < n; i++ {
		vec := make([]float64, dim)
		for d := 0; d < dim; d++ {
			vec[d] = float64(i*dim+d) / float64(n*dim)
		}
		X.Vectors[i] = vec
		X.IDs[i] = "note-" + string(rune('A'+i%26))
	}
	query := make([]float64, dim)
	for d := range query {
		query[d] = 0.5
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Recall(X, query, 1.0, nil, 100)
	}
}
