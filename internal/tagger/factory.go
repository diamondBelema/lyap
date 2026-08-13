package tagger

// NewFromConfig creates a TagExtractor from the given config.
// Returns a NoopTagger if provider is empty.
func NewFromConfig(cfg Config) TagExtractor {
	if cfg.Provider == "" || cfg.Provider == "none" {
		return &NoopTagger{}
	}
	return New(cfg)
}
