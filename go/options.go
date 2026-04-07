package pdfinspector

// ---------------------------------------------------------------------------
// ScanStrategy
// ---------------------------------------------------------------------------

// ScanStrategyKind identifies the scan strategy variant.
type ScanStrategyKind int

const (
	// ScanEarlyExit scans all pages and stops on the first non-text page.
	ScanEarlyExit ScanStrategyKind = iota
	// ScanFull scans all pages with no early exit.
	ScanFull
	// ScanSample samples up to N evenly distributed pages.
	ScanSample
	// ScanPages scans only the specified 1-indexed page numbers.
	ScanPages
)

// ScanStrategy specifies which pages to scan during detection.
type ScanStrategy struct {
	// Kind identifies the strategy variant.
	Kind ScanStrategyKind
	// SampleSize is the number of pages to sample (used with ScanSample).
	SampleSize uint32
	// Pages lists specific 1-indexed page numbers to scan (used with ScanPages).
	Pages []uint32
}

// NewScanStrategyEarlyExit creates an EarlyExit strategy.
func NewScanStrategyEarlyExit() ScanStrategy {
	return ScanStrategy{Kind: ScanEarlyExit}
}

// NewScanStrategyFull creates a Full strategy.
func NewScanStrategyFull() ScanStrategy {
	return ScanStrategy{Kind: ScanFull}
}

// NewScanStrategySample creates a Sample strategy with n pages.
func NewScanStrategySample(n uint32) ScanStrategy {
	return ScanStrategy{Kind: ScanSample, SampleSize: n}
}

// NewScanStrategyPages creates a Pages strategy with specific page numbers.
func NewScanStrategyPages(pages []uint32) ScanStrategy {
	return ScanStrategy{Kind: ScanPages, Pages: pages}
}

// ---------------------------------------------------------------------------
// DetectionConfig
// ---------------------------------------------------------------------------

// DetectionConfig configures PDF type detection.
type DetectionConfig struct {
	// Strategy specifies which pages to scan.
	Strategy ScanStrategy
	// MinTextOpsPerPage is the minimum text operator count per page to
	// consider as text-based.
	MinTextOpsPerPage uint32
	// TextPageRatioThreshold is the ratio of text pages to total pages
	// for classification.
	TextPageRatioThreshold float32
}

// NewDefaultDetectionConfig returns a DetectionConfig with default values.
func NewDefaultDetectionConfig() DetectionConfig {
	return DetectionConfig{
		Strategy:               NewScanStrategySample(8),
		MinTextOpsPerPage:      3,
		TextPageRatioThreshold: 0.6,
	}
}

// ---------------------------------------------------------------------------
// MarkdownOptions
// ---------------------------------------------------------------------------

// MarkdownOptions configures markdown output formatting.
type MarkdownOptions struct {
	// DetectHeaders enables header detection by font size.
	DetectHeaders bool
	// DetectLists enables list item detection.
	DetectLists bool
	// DetectCode enables code block detection.
	DetectCode bool
	// BaseFontSize is the base font size for comparison. Nil means auto-detect.
	BaseFontSize *float32
	// RemovePageNumbers removes standalone page numbers from output.
	RemovePageNumbers bool
	// FormatURLs converts URLs to markdown links.
	FormatURLs bool
	// FixHyphenation fixes broken words across lines.
	FixHyphenation bool
	// DetectBold detects and formats bold text from font names.
	DetectBold bool
	// DetectItalic detects and formats italic text from font names.
	DetectItalic bool
	// IncludeImages includes image placeholders in output.
	IncludeImages bool
	// IncludeLinks includes extracted hyperlinks.
	IncludeLinks bool
	// IncludePageNumbers inserts page break markers between pages.
	IncludePageNumbers bool
	// StripHeadersFooters strips repeated headers/footers.
	StripHeadersFooters bool
}

// NewDefaultMarkdownOptions returns a MarkdownOptions with default values.
func NewDefaultMarkdownOptions() MarkdownOptions {
	return MarkdownOptions{
		DetectHeaders:        true,
		DetectLists:          true,
		DetectCode:           true,
		BaseFontSize:         nil,
		RemovePageNumbers:    true,
		FormatURLs:           true,
		FixHyphenation:       true,
		DetectBold:           true,
		DetectItalic:         true,
		IncludeImages:        true,
		IncludeLinks:         true,
		IncludePageNumbers:   false,
		StripHeadersFooters:  true,
	}
}

// ---------------------------------------------------------------------------
// PdfOptions
// ---------------------------------------------------------------------------

// PdfOptions configures the PDF processing pipeline.
type PdfOptions struct {
	// Mode controls how far the pipeline runs.
	Mode ProcessMode
	// Detection configures PDF type detection.
	Detection DetectionConfig
	// Markdown configures markdown output formatting.
	Markdown MarkdownOptions
	// PageFilter limits processing to specific 1-indexed pages.
	// Nil means all pages are processed.
	PageFilter map[uint32]bool
}

// NewDefaultPdfOptions returns a PdfOptions with default values (ModeFull).
func NewDefaultPdfOptions() PdfOptions {
	return PdfOptions{
		Mode:      ModeFull,
		Detection: NewDefaultDetectionConfig(),
		Markdown:  NewDefaultMarkdownOptions(),
	}
}
