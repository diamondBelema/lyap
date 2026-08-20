package tagger

// TagExtractor extracts tags from note content using an LLM.
type TagExtractor interface {
	// ExtractTags returns 2-5 tags for the given content.
	// existingTags are tags already in the vault — reuse them when possible.
	ExtractTags(content string, existingTags []string) ([]string, error)
}
