package vectorize

// Vectorizer converts text to a dense vector embedding.
type Vectorizer interface {
	// Vectorize returns an L2-normalized embedding for the input text.
	Vectorize(text string) ([]float64, error)
	// Dim returns the dimension of vectors produced by this vectorizer.
	Dim() int
}
