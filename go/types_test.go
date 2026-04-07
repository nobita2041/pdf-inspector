package pdfinspector

import (
	"errors"
	"testing"
)

func TestNewTextItem(t *testing.T) {
	item := NewTextItem()
	if item.Type != ItemText {
		t.Errorf("expected ItemText, got %d", item.Type)
	}
	if item.MCID != -1 {
		t.Errorf("expected MCID -1, got %d", item.MCID)
	}
	if item.Text != "" {
		t.Errorf("expected empty text, got %q", item.Text)
	}
}

func TestTextLineText(t *testing.T) {
	line := TextLine{
		Items: []TextItem{
			{Text: "Hello"},
			{Text: " world"},
		},
		Y:                 100,
		Page:              1,
		AdaptiveThreshold: 0.10,
	}
	got := line.Text()
	want := "Hello world"
	if got != want {
		t.Errorf("TextLine.Text() = %q, want %q", got, want)
	}
}

func TestTextLineTextEmpty(t *testing.T) {
	line := TextLine{}
	got := line.Text()
	if got != "" {
		t.Errorf("TextLine.Text() on empty line = %q, want empty", got)
	}
}

func TestPdfTypeString(t *testing.T) {
	tests := []struct {
		typ  PdfType
		want string
	}{
		{PdfTypeTextBased, "TextBased"},
		{PdfTypeScanned, "Scanned"},
		{PdfTypeImageBased, "ImageBased"},
		{PdfTypeMixed, "Mixed"},
		{PdfType(99), "Unknown"},
	}
	for _, tt := range tests {
		got := tt.typ.String()
		if got != tt.want {
			t.Errorf("PdfType(%d).String() = %q, want %q", tt.typ, got, tt.want)
		}
	}
}

func TestPdfErrorInterface(t *testing.T) {
	err := NewParseError("bad header")
	if err.Kind != ErrParse {
		t.Errorf("expected ErrParse, got %d", err.Kind)
	}
	if err.Error() != "bad header" {
		t.Errorf("Error() = %q, want %q", err.Error(), "bad header")
	}
}

func TestPdfErrorUnwrap(t *testing.T) {
	inner := errors.New("disk full")
	err := NewIOError("read failed", inner)
	if !errors.Is(err, inner) {
		t.Error("expected errors.Is to find inner error")
	}
	if err.Unwrap() != inner {
		t.Error("Unwrap() did not return inner error")
	}
}

func TestPdfErrorEncrypted(t *testing.T) {
	err := NewEncryptedError()
	if err.Kind != ErrEncrypted {
		t.Errorf("expected ErrEncrypted, got %d", err.Kind)
	}
	if err.Error() != "PDF is encrypted" {
		t.Errorf("Error() = %q", err.Error())
	}
}

func TestPdfErrorNotAPdf(t *testing.T) {
	err := NewNotAPdfError("not a PDF file")
	if err.Kind != ErrNotAPdf {
		t.Errorf("expected ErrNotAPdf, got %d", err.Kind)
	}
}

func TestPdfErrorInvalidStructure(t *testing.T) {
	err := NewInvalidStructureError("missing xref")
	if err.Kind != ErrInvalidStructure {
		t.Errorf("expected ErrInvalidStructure, got %d", err.Kind)
	}
}

func TestProcessMode(t *testing.T) {
	if ModeDetectOnly != 0 {
		t.Errorf("ModeDetectOnly should be 0, got %d", ModeDetectOnly)
	}
	if ModeAnalyze != 1 {
		t.Errorf("ModeAnalyze should be 1, got %d", ModeAnalyze)
	}
	if ModeFull != 2 {
		t.Errorf("ModeFull should be 2, got %d", ModeFull)
	}
}

func TestDefaultDetectionConfig(t *testing.T) {
	cfg := NewDefaultDetectionConfig()
	if cfg.Strategy.Kind != ScanSample {
		t.Errorf("expected ScanSample, got %d", cfg.Strategy.Kind)
	}
	if cfg.Strategy.SampleSize != 8 {
		t.Errorf("expected SampleSize 8, got %d", cfg.Strategy.SampleSize)
	}
	if cfg.MinTextOpsPerPage != 3 {
		t.Errorf("expected MinTextOpsPerPage 3, got %d", cfg.MinTextOpsPerPage)
	}
	if cfg.TextPageRatioThreshold != 0.6 {
		t.Errorf("expected TextPageRatioThreshold 0.6, got %f", cfg.TextPageRatioThreshold)
	}
}

func TestDefaultMarkdownOptions(t *testing.T) {
	opts := NewDefaultMarkdownOptions()
	if !opts.DetectHeaders {
		t.Error("DetectHeaders should default to true")
	}
	if !opts.DetectLists {
		t.Error("DetectLists should default to true")
	}
	if !opts.DetectCode {
		t.Error("DetectCode should default to true")
	}
	if opts.BaseFontSize != nil {
		t.Error("BaseFontSize should default to nil")
	}
	if !opts.RemovePageNumbers {
		t.Error("RemovePageNumbers should default to true")
	}
	if !opts.FormatURLs {
		t.Error("FormatURLs should default to true")
	}
	if !opts.FixHyphenation {
		t.Error("FixHyphenation should default to true")
	}
	if !opts.DetectBold {
		t.Error("DetectBold should default to true")
	}
	if !opts.DetectItalic {
		t.Error("DetectItalic should default to true")
	}
	if !opts.IncludeImages {
		t.Error("IncludeImages should default to true")
	}
	if !opts.IncludeLinks {
		t.Error("IncludeLinks should default to true")
	}
	if opts.IncludePageNumbers {
		t.Error("IncludePageNumbers should default to false")
	}
	if !opts.StripHeadersFooters {
		t.Error("StripHeadersFooters should default to true")
	}
}

func TestDefaultPdfOptions(t *testing.T) {
	opts := NewDefaultPdfOptions()
	if opts.Mode != ModeFull {
		t.Errorf("expected ModeFull, got %d", opts.Mode)
	}
	if opts.PageFilter != nil {
		t.Error("PageFilter should default to nil")
	}
	if opts.Detection.Strategy.Kind != ScanSample {
		t.Error("Detection strategy should default to ScanSample")
	}
	if !opts.Markdown.DetectHeaders {
		t.Error("Markdown.DetectHeaders should default to true")
	}
}

func TestScanStrategyConstructors(t *testing.T) {
	ee := NewScanStrategyEarlyExit()
	if ee.Kind != ScanEarlyExit {
		t.Errorf("expected ScanEarlyExit, got %d", ee.Kind)
	}

	full := NewScanStrategyFull()
	if full.Kind != ScanFull {
		t.Errorf("expected ScanFull, got %d", full.Kind)
	}

	sample := NewScanStrategySample(10)
	if sample.Kind != ScanSample {
		t.Errorf("expected ScanSample, got %d", sample.Kind)
	}
	if sample.SampleSize != 10 {
		t.Errorf("expected SampleSize 10, got %d", sample.SampleSize)
	}

	pages := NewScanStrategyPages([]uint32{1, 3, 5})
	if pages.Kind != ScanPages {
		t.Errorf("expected ScanPages, got %d", pages.Kind)
	}
	if len(pages.Pages) != 3 {
		t.Errorf("expected 3 pages, got %d", len(pages.Pages))
	}
}

func TestFontWidthInfo(t *testing.T) {
	fwi := FontWidthInfo{
		Widths:       map[uint16]uint16{32: 250, 65: 600},
		DefaultWidth: 500,
		SpaceWidth:   250,
		IsCID:        true,
		UnitsScale:   0.001,
		WMode:        0,
	}
	if len(fwi.Widths) != 2 {
		t.Errorf("expected 2 widths, got %d", len(fwi.Widths))
	}
	if fwi.Widths[32] != 250 {
		t.Errorf("expected space width 250, got %d", fwi.Widths[32])
	}
}

func TestToUnicodeCMap(t *testing.T) {
	cmap := ToUnicodeCMap{
		CharMap: map[uint16]string{
			1: "A",
			2: "B",
		},
		Ranges: []CMapRange{
			{Start: 10, End: 20, StartUnicode: 0x0041},
		},
		CodeByteLength: 2,
		CIDPassthrough: false,
	}
	if len(cmap.CharMap) != 2 {
		t.Errorf("expected 2 entries, got %d", len(cmap.CharMap))
	}
	if len(cmap.Ranges) != 1 {
		t.Errorf("expected 1 range, got %d", len(cmap.Ranges))
	}
	if cmap.Ranges[0].Start != 10 {
		t.Errorf("expected range start 10, got %d", cmap.Ranges[0].Start)
	}
}

func TestLayoutComplexity(t *testing.T) {
	lc := LayoutComplexity{
		IsComplex:        true,
		PagesWithTables:  []uint32{1, 3},
		PagesWithColumns: []uint32{2},
	}
	if !lc.IsComplex {
		t.Error("expected IsComplex true")
	}
	if len(lc.PagesWithTables) != 2 {
		t.Errorf("expected 2 table pages, got %d", len(lc.PagesWithTables))
	}
}

func TestPageExtraction(t *testing.T) {
	pe := PageExtraction{
		Items: []TextItem{NewTextItem()},
		Rects: []PdfRect{{X: 0, Y: 0, Width: 100, Height: 50, Page: 1}},
		Lines: []PdfLine{{X1: 0, Y1: 0, X2: 100, Y2: 0, Page: 1}},
	}
	if len(pe.Items) != 1 {
		t.Errorf("expected 1 item, got %d", len(pe.Items))
	}
	if len(pe.Rects) != 1 {
		t.Errorf("expected 1 rect, got %d", len(pe.Rects))
	}
	if len(pe.Lines) != 1 {
		t.Errorf("expected 1 line, got %d", len(pe.Lines))
	}
}
