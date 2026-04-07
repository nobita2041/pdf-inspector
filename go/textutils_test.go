package pdfinspector

import (
	"math"
	"testing"
)

func TestIsCJKChar(t *testing.T) {
	tests := []struct {
		name string
		r    rune
		want bool
	}{
		{"Hangul Jamo", '\u1100', true},
		{"CJK Symbol", '\u3000', true},
		{"Hiragana", '\u3040', true},
		{"Katakana", '\u30A0', true},
		{"Hangul Compat Jamo", '\u3130', true},
		{"CJK Unified", '\u4E00', true},
		{"Hangul Syllable", '\uAC00', true},
		{"CJK Compat Ideograph", '\uF900', true},
		{"Fullwidth Form", '\uFF00', true},
		{"Latin A", 'A', false},
		{"Arabic", '\u0600', false},
		{"Space", ' ', false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isCJKChar(tt.r); got != tt.want {
				t.Errorf("isCJKChar(%U) = %v, want %v", tt.r, got, tt.want)
			}
		})
	}
}

func TestIsRTLChar(t *testing.T) {
	tests := []struct {
		name string
		r    rune
		want bool
	}{
		{"Hebrew", '\u0590', true},
		{"Arabic", '\u0600', true},
		{"Syriac", '\u0700', true},
		{"Arabic Supplement", '\u0750', true},
		{"Thaana", '\u0780', true},
		{"NKo", '\u07C0', true},
		{"Samaritan", '\u0800', true},
		{"Mandaic", '\u0840', true},
		{"Arabic Extended-A", '\u08A0', true},
		{"Hebrew Presentation", '\uFB1D', true},
		{"Arabic Presentation A", '\uFB50', true},
		{"Arabic Presentation B", '\uFE70', true},
		{"Latin A", 'A', false},
		{"CJK", '\u4E00', false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isRTLChar(tt.r); got != tt.want {
				t.Errorf("isRTLChar(%U) = %v, want %v", tt.r, got, tt.want)
			}
		})
	}
}

func TestIsRTLText(t *testing.T) {
	tests := []struct {
		name  string
		texts []string
		want  bool
	}{
		{"Arabic text", []string{"\u0645\u0631\u062D\u0628\u0627"}, true},
		{"English text", []string{"Hello World"}, false},
		{"Mixed with more Arabic", []string{"\u0645\u0631\u062D\u0628\u0627 hi"}, true},
		{"Mixed with more English", []string{"Hello \u0645"}, false},
		{"Empty", []string{""}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isRTLText(tt.texts); got != tt.want {
				t.Errorf("isRTLText(%v) = %v, want %v", tt.texts, got, tt.want)
			}
		})
	}
}

func TestSortLineItems(t *testing.T) {
	// LTR items should sort by X ascending
	items := []TextItem{
		{Text: "world", X: 200},
		{Text: "Hello", X: 100},
	}
	sortLineItems(items)
	if items[0].Text != "Hello" || items[1].Text != "world" {
		t.Errorf("LTR sort: got %v, %v; want Hello, world", items[0].Text, items[1].Text)
	}

	// RTL items should sort by X descending
	rtlItems := []TextItem{
		{Text: "\u0645\u0631\u062D", X: 100},
		{Text: "\u0628\u0627", X: 200},
	}
	sortLineItems(rtlItems)
	if rtlItems[0].X != 200 || rtlItems[1].X != 100 {
		t.Errorf("RTL sort: got X=%v, X=%v; want 200, 100", rtlItems[0].X, rtlItems[1].X)
	}
}

func TestIsBoldFont(t *testing.T) {
	tests := []struct {
		name string
		font string
		want bool
	}{
		{"Bold", "Arial-Bold", true},
		{"Bd", "TimesNewRoman-Bd", true},
		{"Black", "Helvetica-Black", true},
		{"Heavy", "Roboto-Heavy", true},
		{"DemiBold", "Font-DemiBold", true},
		{"SemiBold", "Font-SemiBold", true},
		{"ExtraBold", "Font-ExtraBold", true},
		{"UltraBold", "Font-UltraBold", true},
		{"Medium", "Font-Medium", true},
		{"MediumItalic", "Font-MediumItalic", false},
		{"Regular", "Arial-Regular", false},
		{"Italic", "Arial-Italic", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isBoldFont(tt.font); got != tt.want {
				t.Errorf("isBoldFont(%q) = %v, want %v", tt.font, got, tt.want)
			}
		})
	}
}

func TestIsItalicFont(t *testing.T) {
	tests := []struct {
		name string
		font string
		want bool
	}{
		{"Italic", "Arial-Italic", true},
		{"Oblique", "Helvetica-Oblique", true},
		{"It", "TimesNewRoman-It", true},
		{"Slant", "Font-Slant", true},
		{"Inclined", "Font-Inclined", true},
		{"Kursiv", "Font-Kursiv", true},
		{"Regular", "Arial-Regular", false},
		{"Bold", "Arial-Bold", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isItalicFont(tt.font); got != tt.want {
				t.Errorf("isItalicFont(%q) = %v, want %v", tt.font, got, tt.want)
			}
		})
	}
}

func TestIsMonospaceFont(t *testing.T) {
	tests := []struct {
		name string
		font string
		want bool
	}{
		{"Courier", "Courier", true},
		{"Consolas", "Consolas", true},
		{"Menlo", "Menlo-Regular", true},
		{"Monaco", "Monaco", true},
		{"FiraCode", "FiraCode-Retina", true},
		{"IntelOneMono", "IntelOneMono", true},
		{"Arial", "Arial", false},
		{"TimesNewRoman", "TimesNewRoman", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isMonospaceFont(tt.font); got != tt.want {
				t.Errorf("isMonospaceFont(%q) = %v, want %v", tt.font, got, tt.want)
			}
		})
	}
}

func TestExpandLigatures(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"ff ligature", "\uFB00", "ff"},
		{"fi ligature", "\uFB01", "fi"},
		{"fl ligature", "\uFB02", "fl"},
		{"ffi ligature", "\uFB03", "ffi"},
		{"ffl ligature", "\uFB04", "ffl"},
		{"st ligature 1", "\uFB05", "st"},
		{"st ligature 2", "\uFB06", "st"},
		{"all ligatures", "\uFB00\uFB01\uFB02", "fffifl"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := expandLigatures(tt.input); got != tt.want {
				t.Errorf("expandLigatures(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestStripSoftHyphen(t *testing.T) {
	if got := expandLigatures("con\u00ADtent"); got != "content" {
		t.Errorf("strip soft hyphen: got %q, want %q", got, "content")
	}
}

func TestStripZeroWidthSpace(t *testing.T) {
	if got := expandLigatures("hello\u200Bworld"); got != "helloworld" {
		t.Errorf("strip zero-width space: got %q, want %q", got, "helloworld")
	}
}

func TestStripBOM(t *testing.T) {
	if got := expandLigatures("\uFEFFtext"); got != "text" {
		t.Errorf("strip BOM: got %q, want %q", got, "text")
	}
}

func TestStripZWNJZWJWordJoiner(t *testing.T) {
	if got := expandLigatures("a\u200Cb\u200Dc\u2060d"); got != "abcd" {
		t.Errorf("strip ZWNJ/ZWJ/word joiner: got %q, want %q", got, "abcd")
	}
}

func TestLigaturePlusInvisibleChars(t *testing.T) {
	if got := expandLigatures("\uFB01rst\u00ADly"); got != "firstly" {
		t.Errorf("ligature plus invisible chars: got %q, want %q", got, "firstly")
	}
}

func TestNormalizeTypographicSpaces(t *testing.T) {
	// EM SPACE, EN SPACE, THIN SPACE -> ASCII space
	if got := expandLigatures("•\u2003text"); got != "• text" {
		t.Errorf("em space: got %q, want %q", got, "• text")
	}
	if got := expandLigatures("a\u2002b"); got != "a b" {
		t.Errorf("en space: got %q, want %q", got, "a b")
	}
	if got := expandLigatures("x\u2009y"); got != "x y" {
		t.Errorf("thin space: got %q, want %q", got, "x y")
	}
}

func TestNBSPPreserved(t *testing.T) {
	if got := expandLigatures("a\u00A0b"); got != "a\u00A0b" {
		t.Errorf("NBSP should be preserved: got %q, want %q", got, "a\u00A0b")
	}
}

func TestNFKCArabicPresentationForms(t *testing.T) {
	// Arabic Presentation Form-B: FEE1 = MEEM medial, FEF3 = YEH initial
	input := "\uFEE1\uFEF3"
	result := expandLigatures(input)

	// Verify no presentation forms remain
	for _, c := range result {
		if isArabicPresentationForm(c) {
			t.Errorf("presentation forms should be normalized: %q", result)
			break
		}
	}
	// Verify base Arabic characters present
	hasBaseArabic := false
	for _, c := range result {
		if c >= '\u0600' && c <= '\u06FF' {
			hasBaseArabic = true
			break
		}
	}
	if !hasBaseArabic {
		t.Errorf("should contain base Arabic characters: %q", result)
	}
}

func TestNoReversalForBaseArabic(t *testing.T) {
	input := "\u0645\u0631\u062D\u0628\u0627" // مرحبا
	result := expandLigatures(input)
	if result != input {
		t.Errorf("base Arabic should pass through unchanged: got %q, want %q", result, input)
	}
}

func TestLatinTextUnaffected(t *testing.T) {
	if got := expandLigatures("Hello World"); got != "Hello World" {
		t.Errorf("latin text: got %q, want %q", got, "Hello World")
	}
}

func TestReverseVisualArabicPureRTL(t *testing.T) {
	input := "\u0628\u0627" // ba (visual order)
	result := reverseVisualArabic(input)
	if result != "\u0627\u0628" { // ab (logical order)
		t.Errorf("pure RTL reversal: got %q, want %q", result, "\u0627\u0628")
	}
}

func TestReverseVisualArabicWithLTRRun(t *testing.T) {
	input := "\u0623123\u0628"
	result := reverseVisualArabic(input)
	if result != "\u0628123\u0623" {
		t.Errorf("mixed Arabic+LTR reversal: got %q, want %q", result, "\u0628123\u0623")
	}
}

func TestArabicPresentationFormDetection(t *testing.T) {
	// Presentation Forms-A range
	if !isArabicPresentationForm('\uFB50') {
		t.Error("FB50 should be Arabic presentation form")
	}
	if !isArabicPresentationForm('\uFDFF') {
		t.Error("FDFF should be Arabic presentation form")
	}
	// Presentation Forms-B range (excludes U+FEFF which is BOM)
	if !isArabicPresentationForm('\uFE70') {
		t.Error("FE70 should be Arabic presentation form")
	}
	if !isArabicPresentationForm('\uFEFE') {
		t.Error("FEFE should be Arabic presentation form")
	}
	if isArabicPresentationForm('\uFEFF') {
		t.Error("FEFF (BOM) should NOT be Arabic presentation form")
	}
	// Base Arabic — NOT presentation form
	if isArabicPresentationForm('\u0645') {
		t.Error("base Arabic should NOT be presentation form")
	}
	// Latin
	if isArabicPresentationForm('A') {
		t.Error("Latin should NOT be presentation form")
	}
}

func TestEffectiveFontSize(t *testing.T) {
	// Identity matrix: scale = 1
	m := [6]float32{1, 0, 0, 1, 0, 0}
	if got := effectiveFontSize(12.0, m); got != 12.0 {
		t.Errorf("identity matrix: got %v, want 12.0", got)
	}

	// 2x scale matrix
	m2 := [6]float32{2, 0, 0, 2, 0, 0}
	if got := effectiveFontSize(12.0, m2); got != 24.0 {
		t.Errorf("2x scale: got %v, want 24.0", got)
	}
}

func TestEffectiveWidth(t *testing.T) {
	// Known width
	item := TextItem{Text: "Hello", Width: 50.0, FontSize: 12.0}
	if got := effectiveWidth(&item); got != 50.0 {
		t.Errorf("known width: got %v, want 50.0", got)
	}

	// Zero width: fallback to char count * fontSize * 0.5
	item2 := TextItem{Text: "Hello", Width: 0.0, FontSize: 12.0}
	// 5 chars * 12 * 0.5 = 30
	if got := effectiveWidth(&item2); got != 30.0 {
		t.Errorf("fallback width: got %v, want 30.0", got)
	}
}

func TestIsCIDFont(t *testing.T) {
	if !isCIDFont("C2_0") {
		t.Error("C2_0 should be CID font")
	}
	if !isCIDFont("C0_0") {
		t.Error("C0_0 should be CID font")
	}
	if isCIDFont("Arial") {
		t.Error("Arial should not be CID font")
	}
}

func TestNormalizeText(t *testing.T) {
	// NFKC normalizes compatibility characters
	// e.g., fullwidth 'A' (U+FF21) -> 'A'
	if got := normalizeText("\uFF21"); got != "A" {
		t.Errorf("NFKC fullwidth A: got %q, want %q", got, "A")
	}
}

func TestDecodeTextStringUTF16BE(t *testing.T) {
	// UTF-16BE with BOM
	data := []byte{0xFE, 0xFF, 0x00, 0x48, 0x00, 0x65, 0x00, 0x6C, 0x00, 0x6C, 0x00, 0x6F}
	if got := decodeTextString(data); got != "Hello" {
		t.Errorf("UTF-16BE: got %q, want %q", got, "Hello")
	}
}

func TestDecodeTextStringLatin1(t *testing.T) {
	data := []byte{0x48, 0x65, 0x6C, 0x6C, 0x6F}
	if got := decodeTextString(data); got != "Hello" {
		t.Errorf("Latin-1: got %q, want %q", got, "Hello")
	}
}

func TestOtsuThreshold(t *testing.T) {
	// Two clear clusters: [1, 1, 1, 2, 2, 2] -> threshold around 1.5
	values := []float32{1, 1, 1, 2, 2, 2}
	threshold := otsuThreshold(values)
	if threshold < 1.0 || threshold > 2.0 {
		t.Errorf("otsu threshold for [1,1,1,2,2,2]: got %v, want ~1.5", threshold)
	}

	// Empty
	if got := otsuThreshold(nil); got != 0 {
		t.Errorf("otsu threshold for empty: got %v, want 0", got)
	}

	// Single value
	if got := otsuThreshold([]float32{5}); got != 0 {
		t.Errorf("otsu threshold for single: got %v, want 0", got)
	}
}

func TestGroupIntoLines(t *testing.T) {
	items := []TextItem{
		{Text: "Hello", X: 10, Y: 100, Page: 1, FontSize: 12},
		{Text: "World", X: 60, Y: 100, Page: 1, FontSize: 12},
		{Text: "Second", X: 10, Y: 80, Page: 1, FontSize: 12},
	}
	lines := groupIntoLines(items, 2.0)
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(lines))
	}
	// First line (higher Y) should have Hello and World
	if len(lines[0].Items) != 2 {
		t.Errorf("first line: expected 2 items, got %d", len(lines[0].Items))
	}
	if len(lines[1].Items) != 1 {
		t.Errorf("second line: expected 1 item, got %d", len(lines[1].Items))
	}
}

func TestGroupIntoLinesEmpty(t *testing.T) {
	lines := groupIntoLines(nil, 2.0)
	if lines != nil {
		t.Errorf("expected nil for empty input, got %v", lines)
	}
}

func TestJoinLineText(t *testing.T) {
	line := &TextLine{
		Items: []TextItem{
			{Text: "Hello", X: 10, Y: 100, Width: 30, FontSize: 12},
			{Text: " World", X: 41, Y: 100, Width: 30, FontSize: 12},
		},
		Y:                 100,
		AdaptiveThreshold: 0.10,
	}
	// " World" starts with space, so no extra space should be added
	got := joinLineText(line)
	if got != "Hello World" {
		t.Errorf("joinLineText: got %q, want %q", got, "Hello World")
	}
}

func TestJoinLineTextEmpty(t *testing.T) {
	line := &TextLine{AdaptiveThreshold: 0.10}
	if got := joinLineText(line); got != "" {
		t.Errorf("empty line: got %q, want empty", got)
	}
}

// Helper to create a single-char TextItem at a given x position with width.
func makeCharItem(ch rune, x, width, fontSize float32) TextItem {
	return TextItem{
		Text:     string(ch),
		X:        x,
		Y:        100.0,
		Width:    width,
		Height:   fontSize,
		Font:     "TestFont",
		FontSize: fontSize,
		Page:     1,
		IsBold:   false,
		IsItalic: false,
		Type:     ItemText,
	}
}

// Helper to create a multi-char TextItem at a given position.
func makeTextItem(text string, x, width, fontSize float32) TextItem {
	return TextItem{
		Text:     text,
		X:        x,
		Y:        100.0,
		Width:    width,
		Height:   fontSize,
		Font:     "TestFont",
		FontSize: fontSize,
		Page:     1,
		IsBold:   false,
		IsItalic: false,
		Type:     ItemText,
	}
}

func TestOtsuThresholdSECStyleTightGaps(t *testing.T) {
	// SEC-style: intra-word gaps ~ 0, word gap ~ 0.15x font_size
	// All gaps tight -> should return default 0.10
	fs := float32(12.0)
	charW := fs * 0.5
	var items []TextItem
	// 15 chars with gap ~ 0 (intra-word)
	for i := 0; i < 15; i++ {
		x := 100.0 + float32(i)*(charW+fs*0.01)
		items = append(items, makeCharItem('a', x, charW, fs))
	}
	// Word gap
	wordX := items[len(items)-1].X + charW + fs*0.15
	items = append(items, makeCharItem('b', wordX, charW, fs))
	// 5 more tight chars
	for i := 1; i < 5; i++ {
		x := wordX + float32(i)*(charW+fs*0.01)
		items = append(items, makeCharItem('c', x, charW, fs))
	}

	threshold := computeSingleCharJoinThreshold(items)
	if math.Abs(float64(threshold-0.10)) > 0.01 {
		t.Errorf("SEC-style should return default ~0.10, got %v", threshold)
	}
}

func TestOtsuThresholdCanvaStyleWideGaps(t *testing.T) {
	// Canva-style: intra-word gaps ~ 0.6x font_size, word gaps ~ 1.2x font_size
	fs := float32(12.0)
	charW := fs * 0.5
	intraGap := fs * 0.6
	wordGap := fs * 1.2
	var items []TextItem

	// Word 1: 8 chars with intra-word spacing
	for i := 0; i < 8; i++ {
		x := 100.0 + float32(i)*(charW+intraGap)
		items = append(items, makeCharItem('K', x, charW, fs))
	}
	// Word gap
	wX := items[len(items)-1].X + charW + wordGap
	items = append(items, makeCharItem('T', wX, charW, fs))
	// Word 2: 7 more chars
	for i := 1; i < 7; i++ {
		x := wX + float32(i)*(charW+intraGap)
		items = append(items, makeCharItem('o', x, charW, fs))
	}

	threshold := computeSingleCharJoinThreshold(items)
	if threshold <= 0.5 || threshold >= 1.1 {
		t.Errorf("Canva-style should find threshold ~0.9, got %v", threshold)
	}
}

func TestOtsuThresholdFewSamplesReturnsDefault(t *testing.T) {
	// < 8 single-char pairs -> default
	fs := float32(12.0)
	charW := fs * 0.5
	var items []TextItem
	for i := 0; i < 5; i++ {
		items = append(items, makeCharItem('x', 100.0+float32(i)*(charW+1.0), charW, fs))
	}

	threshold := computeSingleCharJoinThreshold(items)
	if math.Abs(float64(threshold-0.10)) > 0.01 {
		t.Errorf("few samples should return default 0.10, got %v", threshold)
	}
}

func TestFixLetterspacedItemsReturnsAdaptiveThreshold(t *testing.T) {
	fs := float32(12.0)
	charW := fs * 0.5
	letterGap := fs * 0.6
	wordGap := fs * 1.2

	words := []string{
		"H e l l o",
		"W o r l d",
		"F o o",
		"B a r",
		"B a z",
		"Q u x",
		"T e s t",
		"D a t a",
		"M o r e",
		"T e x t",
	}

	var items []TextItem
	x := float32(100.0)
	for wi, word := range words {
		charCount := 0
		for _, c := range word {
			if c != ' ' {
				charCount++
			}
		}
		w := float32(charCount)*charW + float32(charCount-1)*letterGap
		items = append(items, TextItem{
			Text:     word,
			X:        x,
			Y:        100.0,
			Width:    w,
			Height:   fs,
			Font:     "TestFont",
			FontSize: fs,
			Page:     1,
			Type:     ItemText,
		})
		if wi%3 == 2 {
			x += w + wordGap
		} else {
			x += w + letterGap
		}
	}

	items, threshold := fixLetterspacedItems(items)

	if threshold <= 0.50 {
		t.Errorf("Canva page should get threshold > 0.50, got %v", threshold)
	}

	// Spaces should be removed from letter-spaced items
	if items[0].Text != "Hello" {
		t.Errorf("item 0: got %q, want %q", items[0].Text, "Hello")
	}
	if items[1].Text != "World" {
		t.Errorf("item 1: got %q, want %q", items[1].Text, "World")
	}
	if items[2].Text != "Foo" {
		t.Errorf("item 2: got %q, want %q", items[2].Text, "Foo")
	}
	if items[9].Text != "Text" {
		t.Errorf("item 9: got %q, want %q", items[9].Text, "Text")
	}
}

func TestCanvaStyleItemsJoinCorrectly(t *testing.T) {
	fs := float32(12.0)
	charW := fs * 0.5
	intraGap := fs * 0.6
	wordGap := fs * 1.2

	var items []TextItem
	chars := []rune{'H', 'e', 'l', 'l', 'o'}
	for i, ch := range chars {
		x := 100.0 + float32(i)*(charW+intraGap)
		items = append(items, makeCharItem(ch, x, charW, fs))
	}
	// Space then "W"
	wX := items[len(items)-1].X + charW + wordGap
	items = append(items, makeCharItem('W', wX, charW, fs))
	chars2 := []rune{'o', 'r', 'l', 'd'}
	for i, ch := range chars2 {
		x := wX + float32(i+1)*(charW+intraGap)
		items = append(items, makeCharItem(ch, x, charW, fs))
	}

	threshold := computeSingleCharJoinThreshold(items)

	// Intra-word pairs should join
	if !shouldJoinItems(&items[0], &items[1], threshold) {
		t.Errorf("H+e should join with threshold %v", threshold)
	}
	if !shouldJoinItems(&items[3], &items[4], threshold) {
		t.Errorf("l+o should join with threshold %v", threshold)
	}
	// Word boundary should NOT join
	if shouldJoinItems(&items[4], &items[5], threshold) {
		t.Errorf("o+W (word boundary) should NOT join with threshold %v", threshold)
	}
}

func TestCanvaWidthBasedSingleCharPrevJoin(t *testing.T) {
	fs := float32(12.0)
	threshold := float32(0.90)

	// "K" (w=7.9) -> "a" (gap=8.12): letter gap, ratio=1.028 -> JOIN
	k := makeTextItem("K", 100.0, 7.9, fs)
	a := makeTextItem("a", 115.9, 6.0, fs)
	if !shouldJoinItems(&k, &a, threshold) {
		gap := (a.X - (k.X + k.Width)) / k.Width
		t.Errorf("K->a: gap/width=%.3f, should join", gap)
	}

	// "f" (w=4.0) -> "K" (gap=10.47): word boundary, ratio=2.618 -> SPLIT
	f := makeTextItem("f", 193.0, 4.0, fs)
	k2 := makeTextItem("K", 207.47, 7.9, fs)
	if shouldJoinItems(&f, &k2, threshold) {
		gap := (k2.X - (f.X + f.Width)) / f.Width
		t.Errorf("f->K: gap/width=%.3f, should split", gap)
	}
}

func TestCanvaWidthBasedMultiToSingleJoin(t *testing.T) {
	fs := float32(12.0)
	threshold := float32(0.90)

	// "ilw" (w=23.6, 3 chars) -> "a" (gap=9.42): intra-word -> JOIN
	ilw := makeTextItem("ilw", 320.0, 23.6, fs)
	a := makeTextItem("a", 353.0, 6.0, fs)
	if !shouldJoinItems(&ilw, &a, threshold) {
		avgRatio := (a.X - (ilw.X + ilw.Width)) / (ilw.Width / 3.0)
		t.Errorf("ilw->a: avg_ratio=%.3f, should join (intra-word 'railway')", avgRatio)
	}

	// "rich" (w=34.8, 4 chars) -> "m" (gap=14.01): word boundary -> SPLIT
	rich := makeTextItem("rich", 229.0, 34.8, fs)
	m := makeTextItem("m", 277.8, 10.7, fs)
	if shouldJoinItems(&rich, &m, threshold) {
		avgRatio := (m.X - (rich.X + rich.Width)) / (rich.Width / 4.0)
		t.Errorf("rich->m: avg_ratio=%.3f, should split (word boundary)", avgRatio)
	}
}

func TestCanvaWidthBasedMultiToMultiPageThreshold(t *testing.T) {
	fs := float32(12.0)
	threshold := float32(0.90)

	// "rib" (w=25.0) -> "ib" (gap=7.01): intra-word -> JOIN
	rib := makeTextItem("rib", 236.0, 25.0, fs)
	ib := makeTextItem("ib", 268.0, 14.0, fs)
	if !shouldJoinItems(&rib, &ib, threshold) {
		ratio := (ib.X - (rib.X + rib.Width)) / fs
		t.Errorf("rib->ib: ratio=%.3f, should join (intra-word)", ratio)
	}

	// "ized" (w=35.9) -> "fo" (gap=13.92): word boundary -> SPLIT
	ized := makeTextItem("ized", 142.0, 35.9, fs)
	fo := makeTextItem("fo", 191.8, 13.8, fs)
	if shouldJoinItems(&ized, &fo, threshold) {
		ratio := (fo.X - (ized.X + ized.Width)) / fs
		t.Errorf("ized->fo: ratio=%.3f, should split (word boundary)", ratio)
	}
}

func TestStripControlChars(t *testing.T) {
	// Null bytes and other control chars should be stripped
	if got := expandLigatures("hel\x00lo"); got != "hello" {
		t.Errorf("strip null: got %q, want %q", got, "hello")
	}
	// Tab and newline should be preserved
	if got := expandLigatures("a\tb\nc"); got != "a\tb\nc" {
		t.Errorf("preserve tab/newline: got %q, want %q", got, "a\tb\nc")
	}
}

func TestShouldJoinItemsPunctuationJoin(t *testing.T) {
	// Current starts with punctuation -> should join
	prev := makeTextItem("www", 10, 20, 12)
	curr := makeTextItem(".com", 30, 20, 12)
	if !shouldJoinItems(&prev, &curr, 0.10) {
		t.Error("should join www + .com")
	}
}

func TestShouldJoinItemsColonSpace(t *testing.T) {
	// After colon + alphanumeric -> should NOT join (add space)
	prev := makeTextItem("Clave:", 10, 40, 12)
	curr := makeTextItem("T9N2I6", 50, 40, 12)
	if shouldJoinItems(&prev, &curr, 0.10) {
		t.Error("should NOT join Clave: + T9N2I6")
	}
}

func TestShouldJoinItemsLeadingTrailingSpace(t *testing.T) {
	// Leading/trailing spaces should prevent join
	prev := makeTextItem("hello ", 10, 30, 12)
	curr := makeTextItem("world", 45, 30, 12)
	if shouldJoinItems(&prev, &curr, 0.10) {
		t.Error("trailing space should prevent join")
	}
	prev2 := makeTextItem("hello", 10, 30, 12)
	curr2 := makeTextItem(" world", 45, 30, 12)
	if shouldJoinItems(&prev2, &curr2, 0.10) {
		t.Error("leading space should prevent join")
	}
}
