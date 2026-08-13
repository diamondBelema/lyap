package vectorize

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// Config selects which Vectorizer implementation to use.
type Config struct {
	// Provider selects the embedding backend.
	// "sidecar" (default) — Rust sidecar with fastembed-rs
	// "api" — any OpenAI-compatible /v1/embeddings endpoint
	// "tfidf" — pure Go feature-hashed bag-of-words
	Provider string

	// APIKey is for the "api" provider. Empty for local endpoints (Ollama).
	APIKey string

	// BaseURL is for the "api" provider. e.g. "http://localhost:11434/v1"
	BaseURL string

	// Model is for the "api" provider. e.g. "nomic-embed-text"
	Model string

	// SidecarBinPath is the path to the sidecar binary (for "sidecar" provider).
	SidecarBinPath string

	// SidecarModelDir is the path to the sidecar model weights.
	SidecarModelDir string

	// TFIDFDim is the output dimension for the TF-IDF fallback.
	TFIDFDim int
}

// New creates a Vectorizer from the given config.
// Falls back to TF-IDF if the requested provider is unavailable.
func New(ctx context.Context, cfg Config) (Vectorizer, error) {
	switch cfg.Provider {
	case "sidecar":
		v, err := NewSidecar(cfg.SidecarBinPath, cfg.SidecarModelDir)
		if err != nil {
			fmt.Printf("sidecar unavailable (%v), falling back to TF-IDF\n", err)
			return newTFIDF(cfg), nil
		}
		return v, nil

	case "api":
		v, err := NewAPIClient(cfg.APIKey, cfg.BaseURL, cfg.Model)
		if err != nil {
			return nil, err
		}
		return v, nil

	case "tfidf":
		return newTFIDF(cfg), nil

	default:
		return nil, fmt.Errorf("vectorize: unknown provider %q", cfg.Provider)
	}
}

func newTFIDF(cfg Config) *TFIDF {
	dim := cfg.TFIDFDim
	if dim <= 0 {
		dim = 384
	}
	return NewTFIDF(dim)
}

// APIClient implements Vectorizer by calling an OpenAI-compatible /v1/embeddings endpoint.
type APIClient struct {
	apiKey  string
	baseURL string
	model   string
	client  *http.Client
}

// NewAPIClient creates an API-based vectorizer.
func NewAPIClient(apiKey, baseURL, model string) (*APIClient, error) {
	if baseURL == "" {
		return nil, fmt.Errorf("vectorize: api provider requires base_url")
	}
	if model == "" {
		model = "text-embedding-3-small"
	}
	return &APIClient{
		apiKey:  apiKey,
		baseURL: baseURL,
		model:   model,
		client:  &http.Client{Timeout: 30 * time.Second},
	}, nil
}

func (a *APIClient) Dim() int { return 0 } // unknown until first call

func (a *APIClient) Vectorize(text string) ([]float64, error) {
	body := map[string]any{
		"input": text,
		"model": a.model,
	}
	// Marshal and POST to /v1/embeddings
	// This is a simplified implementation — the full version would handle
	// the OpenAI embedding response format.
	_ = body
	return nil, fmt.Errorf("api client: not yet implemented")
}
