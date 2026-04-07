package pdfinspector

// ItemType represents the type of extracted item.
type ItemType int

const (
	// ItemText is regular text content.
	ItemText ItemType = iota
	// ItemImage is an image placeholder.
	ItemImage
	// ItemLink is a hyperlink (with URL).
	ItemLink
	// ItemFormField is a form field (name: value).
	ItemFormField
)

// TextItem is a text item with position information.
type TextItem struct {
	// Text is the text content.
	Text string
	// X position on page.
	X float32
	// Y position on page (PDF coordinates, origin at bottom-left).
	Y float32
	// Width of text.
	Width float32
	// Height (approximated from font size).
	Height float32
	// Font name.
	Font string
	// FontSize is the font size.
	FontSize float32
	// Page number (1-indexed).
	Page uint32
	// IsBold indicates whether the font is bold.
	IsBold bool
	// IsItalic indicates whether the font is italic.
	IsItalic bool
	// Type is the type of item (text, image, link).
	Type ItemType
	// LinkURL is the URL for link items.
	LinkURL string
	// MCID is the Marked Content ID from the content stream's BDC/BMC operator.
	MCID *int64
}

// TextLine is a line of text (grouped text items).
type TextLine struct {
	Items             []TextItem
	Y                 float32
	Page              uint32
	AdaptiveThreshold float32
}

// PdfRect is a rectangle from a PDF re operator.
type PdfRect struct {
	X      float32
	Y      float32
	Width  float32
	Height float32
	Page   uint32
}

// PdfLine is a line segment from PDF path operators.
type PdfLine struct {
	X1   float32
	Y1   float32
	X2   float32
	Y2   float32
	Page uint32
}

// LayoutComplexity is the layout complexity analysis result.
type LayoutComplexity struct {
	IsComplex        bool
	PagesWithTables  []uint32
	PagesWithColumns []uint32
}
