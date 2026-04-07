package pdfinspector

// ProcessMode controls how far the PDF processing pipeline runs.
type ProcessMode int

const (
	// ModeDetectOnly only detects the PDF type. Very fast -- no text extraction.
	ModeDetectOnly ProcessMode = iota
	// ModeAnalyze detects type, extracts text, and computes layout complexity. Skips markdown.
	ModeAnalyze
	// ModeFull runs the full pipeline: detect, extract, convert to markdown.
	ModeFull
)
