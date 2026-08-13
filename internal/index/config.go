package index

import (
	"os"
	"path/filepath"
)

// Config holds all configuration for the index layer.
type Config struct {
	// VaultPath is the root directory containing markdown notes.
	VaultPath string

	// BetaDefault is the default recall sharpness (β). UI-exposed slider.
	BetaDefault float64

	// HalflifeDays is the exponential decay half-life in days.
	// Default: 7.0
	HalflifeDays float64

	// ClusterN is the minimum number of changed notes before triggering clustering.
	// Default: 20
	ClusterN int

	// ClusterHours is the minimum hours since last clustering before triggering.
	// Default: 24.0
	ClusterHours float64

	// DuplicateThreshold is the cosine similarity threshold for near-duplicate detection.
	// Default: 0.95
	DuplicateThreshold float64

	// AtomicityThreshold is the std-dev multiplier for topic boundary detection.
	// Default: 1.0
	AtomicityThreshold float64

	// TopK is the number of candidates for the Hopfield pre-filter stage.
	// Default: 100
	TopK int
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig(vaultPath string) Config {
	return Config{
		VaultPath:          vaultPath,
		BetaDefault:        1.0,
		HalflifeDays:       7.0,
		ClusterN:           20,
		ClusterHours:       24.0,
		DuplicateThreshold: 0.95,
		AtomicityThreshold: 1.0,
		TopK:              100,
	}
}

// DataDir returns the base data directory (~/.lyap by default).
func DataDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".lyap")
}

// DBPath returns the path to the SQLite database.
func (c Config) DBPath() string {
	return filepath.Join(DataDir(), "lyap.db")
}
