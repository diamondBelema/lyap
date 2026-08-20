package settings

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// Settings holds all user-configurable settings.
type Settings struct {
	mu sync.RWMutex `json:"-"`

	// Tagger BYOK config
	Provider  string `json:"provider"`
	BaseURL   string `json:"base_url"`
	APIKey    string `json:"api_key"`
	Model     string `json:"model"`

	// Recall defaults
	BetaDefault float64 `json:"beta_default"`

	// Decay
	HalflifeDays float64 `json:"halflife_days"`
}

// Default returns sensible defaults.
func Default() *Settings {
	return &Settings{
		Provider:     "none",
		BetaDefault:  2.5,
		HalflifeDays: 7.0,
	}
}

// path returns the settings file path inside the vault.
func path(vaultPath string) string {
	return filepath.Join(vaultPath, ".lyap-settings.json")
}

// Load reads settings from disk, or returns defaults.
func Load(vaultPath string) *Settings {
	s := Default()
	data, err := os.ReadFile(path(vaultPath))
	if err != nil {
		return s
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	json.Unmarshal(data, s)
	return s
}

// Save writes settings to disk.
func (s *Settings) Save(vaultPath string) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path(vaultPath), data, 0644)
}

// UpdateFromForm updates settings from form values.
func (s *Settings) UpdateFromForm(provider, baseURL, apiKey, model string, beta, halflife float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Provider = provider
	s.BaseURL = baseURL
	s.APIKey = apiKey
	s.Model = model
	if beta > 0 {
		s.BetaDefault = beta
	}
	if halflife > 0 {
		s.HalflifeDays = halflife
	}
}

// GetBeta returns the beta default (thread-safe).
func (s *Settings) GetBeta() float64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.BetaDefault
}

// GetHalflife returns the halflife (thread-safe).
func (s *Settings) GetHalflife() float64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.HalflifeDays
}

// GetProvider returns the provider name (thread-safe).
func (s *Settings) GetProvider() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.Provider
}

// GetAPIKey returns the API key (thread-safe).
func (s *Settings) GetAPIKey() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.APIKey
}

// GetBaseURL returns the base URL (thread-safe).
func (s *Settings) GetBaseURL() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.BaseURL
}

// GetModel returns the model name (thread-safe).
func (s *Settings) GetModel() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.Model
}
