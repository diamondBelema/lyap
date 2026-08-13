package tagger

// TagExtractor extracts tags from note content using an LLM.
type TagExtractor interface {
	// ExtractTags returns 2-5 tags for the given content.
	ExtractTags(content string) ([]string, error)
}
