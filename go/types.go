package pdfinspector

import "strings"

// ---------------------------------------------------------------------------
// ItemType
// ---------------------------------------------------------------------------

// ItemType classifies the kind of extracted PDF item.
type ItemType int

const (
	// ItemText is regular text content.
	ItemText ItemType = iota
	// ItemImage is an image placeholder.
	ItemImage
	// ItemLink is a hyperlink.
	ItemLink
	// ItemFormField is a form field (name: value).
	ItemFormField
)

// ---------------------------------------------------------------------------
// TextItem
// ---------------------------------------------------------------------------

// TextItem represents a single extracted text fragment with position information.
type TextItem struct {
	// Text is the text content.
	Text string
	// X is the horizontal position on the page.
	X float32
	// Y is the vertical position on the page (PDF coordinates, origin at bottom-left).
	Y float32
	// Width of the text fragment.
	Width float32
	// Height of the text fragment (approximated from font size).
	Height float32
	// Font is the font name.
	Font string
	// FontSize is the font size.
	FontSize float32
	// Page is the 1-indexed page number.
	Page uint32
	// IsBold indicates whether the font is bold.
	IsBold bool
	// IsItalic indicates whether the font is italic.
	IsItalic bool
	// Type classifies the item (text, image, link, form field).
	Type ItemType
	// LinkURL holds the URL for link items.
	LinkURL string
	// MCID is the Marked Content ID from the content stream's BDC/BMC operator.
	// Used to link this item to the PDF structure tree for tagged PDFs.
	// A value of -1 means none.
	MCID int64
}

// NewTextItem creates a TextItem with default values (MCID = -1, Type = ItemText).
func NewTextItem() TextItem {
	return TextItem{
		Type: ItemText,
		MCID: -1,
	}
}

// ---------------------------------------------------------------------------
// TextLine
// ---------------------------------------------------------------------------

// TextLine represents a line of text (grouped text items at the same Y position).
type TextLine struct {
	// Items are the text items composing this line.
	Items []TextItem
	// Y is the vertical position of the line.
	Y float32
	// Page is the 1-indexed page number.
	Page uint32
	// AdaptiveThreshold is the adaptive join threshold from page-level
	// letter-spacing detection. Default 0.10 for normal PDFs; higher for
	// Canva-style PDFs.
	AdaptiveThreshold float32
}

// Text returns the plain text content of the line by concatenating all item texts.
func (tl *TextLine) Text() string {
	if len(tl.Items) == 0 {
		return ""
	}
	var sb strings.Builder
	for _, item := range tl.Items {
		sb.WriteString(item.Text)
	}
	return sb.String()
}

// ---------------------------------------------------------------------------
// PdfRect
// ---------------------------------------------------------------------------

// PdfRect represents a rectangle from a PDF re operator (cell boundary, border, etc.).
type PdfRect struct {
	// X is the left edge.
	X float32
	// Y is the bottom edge.
	Y float32
	// Width of the rectangle.
	Width float32
	// Height of the rectangle.
	Height float32
	// Page is the 1-indexed page number.
	Page uint32
}

// ---------------------------------------------------------------------------
// PdfLine
// ---------------------------------------------------------------------------

// PdfLine represents a line segment from PDF path operators (m/l/S).
type PdfLine struct {
	// X1, Y1 is the start point.
	X1 float32
	Y1 float32
	// X2, Y2 is the end point.
	X2 float32
	Y2 float32
	// Page is the 1-indexed page number.
	Page uint32
}

// ---------------------------------------------------------------------------
// PageExtraction
// ---------------------------------------------------------------------------

// PageExtraction holds the results of page-level text extraction.
type PageExtraction struct {
	// Items are the extracted text items.
	Items []TextItem
	// Rects are the rectangles found on the page.
	Rects []PdfRect
	// Lines are the line segments found on the page.
	Lines []PdfLine
}

// ---------------------------------------------------------------------------
// LayoutComplexity
// ---------------------------------------------------------------------------

// LayoutComplexity holds the layout analysis result for a document.
type LayoutComplexity struct {
	// IsComplex is true if any page has tables or multi-column text.
	IsComplex bool
	// PagesWithTables lists 1-indexed pages where table borders were detected.
	PagesWithTables []uint32
	// PagesWithColumns lists 1-indexed pages where 2+ text columns were detected.
	PagesWithColumns []uint32
}

// ---------------------------------------------------------------------------
// FontWidthInfo
// ---------------------------------------------------------------------------

// FontWidthInfo holds font width information extracted from PDF font dictionaries.
type FontWidthInfo struct {
	// Widths maps character code to width in font units.
	Widths map[uint16]uint16
	// DefaultWidth is the default width for glyphs not in the widths table.
	DefaultWidth uint16
	// SpaceWidth is the width of the space character (code 32) if known.
	SpaceWidth uint16
	// IsCID indicates whether this is a CID font (2-byte character codes).
	IsCID bool
	// UnitsScale is the scale factor to convert font units to text space units.
	// For Type1/TrueType: 0.001 (widths in 1000ths of em).
	// For Type3: FontMatrix[0] (e.g., 0.00048828125 for 2048-unit grid).
	UnitsScale float32
	// WMode is the writing mode: 0 = horizontal (default), 1 = vertical.
	WMode uint8
}

// ---------------------------------------------------------------------------
// PdfType
// ---------------------------------------------------------------------------

// PdfType classifies a PDF document.
type PdfType int

const (
	// PdfTypeTextBased indicates the PDF has extractable text.
	PdfTypeTextBased PdfType = iota
	// PdfTypeScanned indicates the PDF appears to be scanned (images only).
	PdfTypeScanned
	// PdfTypeImageBased indicates the PDF contains mostly images with minimal/no text.
	PdfTypeImageBased
	// PdfTypeMixed indicates the PDF has a mix of text and image-heavy pages.
	PdfTypeMixed
)

// String returns a human-readable name for the PdfType.
func (t PdfType) String() string {
	switch t {
	case PdfTypeTextBased:
		return "TextBased"
	case PdfTypeScanned:
		return "Scanned"
	case PdfTypeImageBased:
		return "ImageBased"
	case PdfTypeMixed:
		return "Mixed"
	default:
		return "Unknown"
	}
}

// ---------------------------------------------------------------------------
// PdfProcessResult
// ---------------------------------------------------------------------------

// PdfProcessResult is the high-level result of PDF processing.
type PdfProcessResult struct {
	// PdfType is the detected PDF type.
	PdfType PdfType
	// Markdown is the output (populated in ModeFull, empty otherwise).
	Markdown string
	// PageCount is the number of pages.
	PageCount uint32
	// ProcessingTimeMs is the processing time in milliseconds.
	ProcessingTimeMs uint64
	// PagesNeedingOCR lists 1-indexed page numbers that need OCR.
	PagesNeedingOCR []uint32
	// Title is the title from PDF metadata (if available).
	Title string
	// Confidence is the detection confidence score (0.0-1.0).
	Confidence float32
	// Layout holds the layout complexity analysis.
	Layout LayoutComplexity
	// HasEncodingIssues is true when broken font encodings are detected.
	HasEncodingIssues bool
}

// ---------------------------------------------------------------------------
// PdfTypeResult
// ---------------------------------------------------------------------------

// PdfTypeResult is the result of PDF type detection.
type PdfTypeResult struct {
	// PdfType is the detected PDF type.
	PdfType PdfType
	// PageCount is the total number of pages.
	PageCount uint32
	// PagesSampled is the number of pages sampled for detection.
	PagesSampled uint32
	// PagesWithText is the number of pages with text operators found.
	PagesWithText uint32
	// Confidence is the detection confidence score (0.0-1.0).
	Confidence float32
	// Title is the title from PDF metadata (if available).
	Title string
	// OcrRecommended is true when OCR is recommended for better extraction.
	OcrRecommended bool
	// PagesNeedingOCR lists 1-indexed page numbers that need OCR.
	PagesNeedingOCR []uint32
}

// ---------------------------------------------------------------------------
// PdfClassification
// ---------------------------------------------------------------------------

// PdfClassification is a lightweight classification result for a PDF.
type PdfClassification struct {
	// PdfType is the detected PDF type as a string.
	PdfType string
	// PageCount is the total page count.
	PageCount uint32
	// PagesNeedingOCR lists 0-indexed page numbers that need OCR.
	PagesNeedingOCR []uint32
	// Confidence is the detection confidence score (0.0-1.0).
	Confidence float32
}

// ---------------------------------------------------------------------------
// ToUnicodeCMap
// ---------------------------------------------------------------------------

// ToUnicodeCMap holds a parsed ToUnicode CMap for font character mapping.
type ToUnicodeCMap struct {
	// CharMap holds direct character mappings (CID -> Unicode codepoints).
	CharMap map[uint16]string
	// Ranges holds range mappings.
	Ranges []CMapRange
	// CodeByteLength is the byte width of source codes (1 or 2).
	CodeByteLength uint8
	// CIDPassthrough, when true, means unmapped CIDs are interpreted as
	// Unicode codepoints directly. Used as a last resort for Identity-H
	// fonts without ToUnicode/cmap/glyph names.
	CIDPassthrough bool
}

// CMapRange represents a range mapping in a ToUnicode CMap.
type CMapRange struct {
	// Start is the first CID in the range.
	Start uint16
	// End is the last CID in the range.
	End uint16
	// StartUnicode is the Unicode codepoint for the first CID.
	StartUnicode uint32
}
