package tagger

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Config configures the tag extractor.
type Config struct {
	// Provider selects the LLM backend.
	// "groq" | "openrouter" | "openai" | "ollama"
	Provider string

	// BaseURL is the API endpoint.
	// Groq: https://api.groq.com/openai/v1
	// OpenRouter: https://openrouter.ai/api/v1
	// OpenAI: https://api.openai.com/v1
	// Ollama: http://localhost:11434/v1
	BaseURL string

	// APIKey is the provider API key. Empty for Ollama.
	APIKey string

	// Model is the model to use.
	// Groq: llama-3.3-70b-versatile
	// OpenRouter: meta-llama/llama-3.3-70b-instruct
	// OpenAI: gpt-4o-mini
	// Ollama: llama3.3
	Model string
}

// DefaultConfig returns a config for the given provider with sensible defaults.
func DefaultConfig(provider string) Config {
	switch provider {
	case "groq":
		return Config{
			Provider: "groq",
			BaseURL:  "https://api.groq.com/openai/v1",
			Model:    "llama-3.3-70b-versatile",
		}
	case "openrouter":
		return Config{
			Provider: "openrouter",
			BaseURL:  "https://openrouter.ai/api/v1",
			Model:    "meta-llama/llama-3.3-70b-instruct",
		}
	case "openai":
		return Config{
			Provider: "openai",
			BaseURL:  "https://api.openai.com/v1",
			Model:    "gpt-4o-mini",
		}
	case "ollama":
		return Config{
			Provider: "ollama",
			BaseURL:  "http://localhost:11434/v1",
			Model:    "llama3.3",
		}
	default:
		return Config{
			Provider: "groq",
			BaseURL:  "https://api.groq.com/openai/v1",
			Model:    "llama-3.3-70b-versatile",
		}
	}
}

// OpenAIClient implements TagExtractor using any OpenAI-compatible API.
type OpenAIClient struct {
	cfg    Config
	client *http.Client
}

// New creates a new OpenAI-compatible tag extractor.
func New(cfg Config) *OpenAIClient {
	return &OpenAIClient{
		cfg:    cfg,
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *OpenAIClient) ExtractTags(content string, existingTags []string) ([]string, error) {
	// Truncate content to avoid token limits
	if len(content) > 4000 {
		content = content[:4000]
	}

	// Build prompt with existing tags so AI reuses them
	tagContext := ""
	if len(existingTags) > 0 {
		tagContext = fmt.Sprintf("\n\nExisting tags in the system (reuse these when they fit):\n%s\n",
			strings.Join(existingTags, ", "))
	}

	prompt := fmt.Sprintf(`Extract 2-5 tags from this note. Return ONLY a JSON array of lowercase strings, nothing else.%s

Note:
%s

Tags:`, tagContext, content)

	reqBody := map[string]any{
		"model": c.cfg.Model,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
		"temperature": 0.1,
		"max_tokens":  100,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", c.cfg.BaseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	if c.cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("tagger: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		data, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("tagger: status %d: %s", resp.StatusCode, data)
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("tagger: decode: %w", err)
	}

	if len(result.Choices) == 0 {
		return nil, fmt.Errorf("tagger: no choices returned")
	}

	// Parse the response — expect a JSON array
	raw := strings.TrimSpace(result.Choices[0].Message.Content)
	raw = strings.TrimPrefix(raw, "```json")
	raw = strings.TrimPrefix(raw, "```")
	raw = strings.TrimSuffix(raw, "```")
	raw = strings.TrimSpace(raw)

	var tags []string
	if err := json.Unmarshal([]byte(raw), &tags); err != nil {
		// Fallback: try to extract tags manually
		tags = c.parseTagsFallback(raw)
	}

	// Normalize: lowercase, dedupe, cap at 5
	return c.normalizeTags(tags), nil
}

func (c *OpenAIClient) parseTagsFallback(raw string) []string {
	// Try to extract comma-separated or newline-separated tags
	raw = strings.ReplaceAll(raw, "[", "")
	raw = strings.ReplaceAll(raw, "]", "")
	raw = strings.ReplaceAll(raw, `"`, "")

	var tags []string
	for _, part := range strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == '\n' || r == ';'
	}) {
		tag := strings.TrimSpace(part)
		if tag != "" {
			tags = append(tags, tag)
		}
	}
	return tags
}

func (c *OpenAIClient) normalizeTags(tags []string) []string {
	seen := make(map[string]bool)
	var result []string
	for _, tag := range tags {
		tag = strings.ToLower(strings.TrimSpace(tag))
		if tag == "" || seen[tag] {
			continue
		}
		seen[tag] = true
		result = append(result, tag)
		if len(result) >= 5 {
			break
		}
	}
	return result
}
