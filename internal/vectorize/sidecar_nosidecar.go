//go:build nosidecar

package vectorize

import "fmt"

// Sidecar is not available when built with the nosidecar tag.
type Sidecar struct{}

func NewSidecar(binPath, modelDir string) (*Sidecar, error) {
	return nil, fmt.Errorf("sidecar not available: built with nosidecar tag")
}

func (s *Sidecar) Dim() int { return 0 }

func (s *Sidecar) Vectorize(text string) ([]float64, error) {
	return nil, fmt.Errorf("sidecar not available: built with nosidecar tag")
}

func (s *Sidecar) Kill() {}
