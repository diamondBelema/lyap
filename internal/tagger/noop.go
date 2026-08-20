package tagger

// NoopTagger is a tagger that returns empty tags. Used when no provider is configured.
type NoopTagger struct{}

func (n *NoopTagger) ExtractTags(content string, existingTags []string) ([]string, error) {
	return nil, nil
}
