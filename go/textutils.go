package pdfinspector

import (
	"math"
	"sort"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// isCJKChar checks if a character is CJK (Chinese, Japanese, Korean).
// CJK languages don't use spaces between words, so word-boundary
// heuristics should not apply when CJK characters are involved.
func isCJKChar(c rune) bool {
	return (c >= '\u1100' && c <= '\u11FF') || // Hangul Jamo
		(c >= '\u3000' && c <= '\u303F') || // CJK Symbols and Punctuation
		(c >= '\u3040' && c <= '\u309F') || // Hiragana
		(c >= '\u30A0' && c <= '\u30FF') || // Katakana
		(c >= '\u3130' && c <= '\u318F') || // Hangul Compatibility Jamo
		(c >= '\u4E00' && c <= '\u9FFF') || // CJK Unified Ideographs
		(c >= '\uAC00' && c <= '\uD7AF') || // Hangul Syllables
		(c >= '\uF900' && c <= '\uFAFF') || // CJK Compatibility Ideographs
		(c >= '\uFF00' && c <= '\uFFEF') // Halfwidth and Fullwidth Forms
}

// isRTLChar checks if a character belongs to a right-to-left script.
func isRTLChar(c rune) bool {
	return (c >= '\u0590' && c <= '\u05FF') || // Hebrew
		(c >= '\u0600' && c <= '\u06FF') || // Arabic
		(c >= '\u0700' && c <= '\u074F') || // Syriac
		(c >= '\u0750' && c <= '\u077F') || // Arabic Supplement
		(c >= '\u0780' && c <= '\u07BF') || // Thaana
		(c >= '\u07C0' && c <= '\u07FF') || // NKo
		(c >= '\u0800' && c <= '\u083F') || // Samaritan
		(c >= '\u0840' && c <= '\u085F') || // Mandaic
		(c >= '\u08A0' && c <= '\u08FF') || // Arabic Extended-A
		(c >= '\uFB1D' && c <= '\uFB4F') || // Hebrew Presentation Forms
		(c >= '\uFB50' && c <= '\uFDFF') || // Arabic Presentation Forms-A
		(c >= '\uFE70' && c <= '\uFEFF') // Arabic Presentation Forms-B
}

// isArabicPresentationForm checks if a character is an Arabic presentation form.
// U+FEFF is BOM/ZWNJ, not an Arabic presentation form despite falling
// in the Presentation Forms-B codepoint range.
func isArabicPresentationForm(c rune) bool {
	return (c >= '\uFB50' && c <= '\uFDFF') || (c >= '\uFE70' && c <= '\uFEFE')
}

// isRTLText determines if the given texts are predominantly right-to-left
// using a majority vote over RTL vs LTR characters.
func isRTLText(texts []string) bool {
	var rtl, ltr uint32
	for _, t := range texts {
		for _, c := range t {
			if isRTLChar(c) {
				rtl++
			} else if unicode.IsLetter(c) && !isCJKChar(c) {
				ltr++
			}
		}
	}
	return rtl > 0 && rtl > ltr
}

// sortLineItems sorts items by X ascending for LTR text, or descending for RTL.
func sortLineItems(items []TextItem) {
	texts := make([]string, len(items))
	for i, item := range items {
		texts[i] = item.Text
	}
	rtl := isRTLText(texts)
	if rtl {
		sort.SliceStable(items, func(i, j int) bool {
			return items[i].X > items[j].X
		})
	} else {
		sort.SliceStable(items, func(i, j int) bool {
			return items[i].X < items[j].X
		})
	}
}

// isBoldFont detects if a font name indicates bold style.
// Common patterns: "Bold", "Bd", "Black", "Heavy", "Demi", "Semi" (semi-bold).
func isBoldFont(fontName string) bool {
	lower := strings.ToLower(fontName)
	return strings.Contains(lower, "bold") ||
		strings.Contains(lower, "-bd") ||
		strings.Contains(lower, "_bd") ||
		strings.Contains(lower, "black") ||
		strings.Contains(lower, "heavy") ||
		strings.Contains(lower, "demibold") ||
		strings.Contains(lower, "semibold") ||
		strings.Contains(lower, "demi-bold") ||
		strings.Contains(lower, "semi-bold") ||
		strings.Contains(lower, "extrabold") ||
		strings.Contains(lower, "ultrabold") ||
		(strings.Contains(lower, "medium") && !strings.Contains(lower, "mediumitalic"))
}

// isItalicFont detects if a font name indicates italic/oblique style.
// Common patterns: "Italic", "It", "Oblique", "Obl", "Slant", "Inclined".
func isItalicFont(fontName string) bool {
	lower := strings.ToLower(fontName)
	return strings.Contains(lower, "italic") ||
		strings.Contains(lower, "oblique") ||
		strings.Contains(lower, "-it") ||
		strings.Contains(lower, "_it") ||
		strings.Contains(lower, "slant") ||
		strings.Contains(lower, "inclined") ||
		strings.Contains(lower, "kursiv") // German for italic
}

// isMonospaceFont detects if a font name indicates a monospace font.
func isMonospaceFont(fontName string) bool {
	lower := strings.ToLower(fontName)
	return strings.Contains(lower, "courier") ||
		strings.Contains(lower, "consolas") ||
		strings.Contains(lower, "menlo") ||
		strings.Contains(lower, "monaco") ||
		strings.Contains(lower, "monospace") ||
		strings.Contains(lower, "mono") ||
		strings.Contains(lower, "lucidaconsole") ||
		strings.Contains(lower, "sourcecodepro") ||
		strings.Contains(lower, "dejavusansmono") ||
		strings.Contains(lower, "robotomono") ||
		strings.Contains(lower, "ubuntumono") ||
		strings.Contains(lower, "firacode") ||
		strings.Contains(lower, "firamono") ||
		strings.Contains(lower, "jetbrainsmono") ||
		strings.Contains(lower, "inconsolata") ||
		strings.Contains(lower, "andalemono") ||
		strings.Contains(lower, "liberationmono") ||
		strings.Contains(lower, "notosansmono") ||
		strings.Contains(lower, "droidsansmono") ||
		strings.Contains(lower, "hackfont") ||
		strings.Contains(lower, "ibmplexmono")
}

// expandLigatures expands Unicode ligature characters to their component characters.
// Also strips invisible Unicode characters, normalizes typographic spaces to ASCII space,
// and applies NFKC normalization + visual-order reversal for Arabic presentation forms.
func expandLigatures(text string) string {
	// Strip null bytes and other control characters (except newline/tab)
	hasControl := false
	for _, b := range []byte(text) {
		if b < 0x20 && b != '\n' && b != '\r' && b != '\t' {
			hasControl = true
			break
		}
	}
	if hasControl {
		var sb strings.Builder
		for _, c := range text {
			if c >= ' ' || c == '\n' || c == '\r' || c == '\t' {
				sb.WriteRune(c)
			}
		}
		text = sb.String()
	}

	// Detect Arabic presentation forms before normalization
	hadPresentationForms := false
	for _, c := range text {
		if isArabicPresentationForm(c) {
			hadPresentationForms = true
			break
		}
	}

	// Apply NFKC normalization only when Arabic presentation forms are present
	if hadPresentationForms {
		text = norm.NFKC.String(text)
	}

	var result strings.Builder
	result.Grow(len(text))
	for _, ch := range text {
		switch ch {
		// Explicit ligature expansion
		case '\uFB00':
			result.WriteString("ff")
		case '\uFB01':
			result.WriteString("fi")
		case '\uFB02':
			result.WriteString("fl")
		case '\uFB03':
			result.WriteString("ffi")
		case '\uFB04':
			result.WriteString("ffl")
		case '\uFB05', '\uFB06':
			result.WriteString("st")
		// Strip invisible Unicode characters
		case '\u00AD': // soft hyphen
		case '\u200B': // zero-width space
		case '\uFEFF': // BOM / zero-width no-break space
		case '\u200C', '\u200D': // ZWNJ / ZWJ
		case '\u2060': // word joiner
		// Normalize typographic spaces to ASCII space (excludes NBSP U+00A0)
		default:
			if ch >= '\u2000' && ch <= '\u200A' {
				result.WriteRune(' ')
			} else {
				result.WriteRune(ch)
			}
		}
	}

	// If original text had Arabic presentation forms, reverse visual to logical order
	if hadPresentationForms {
		return reverseVisualArabic(result.String())
	}

	return result.String()
}

// reverseVisualArabic reverses visual-order Arabic text to logical order.
// Pure RTL text gets a simple character reversal.
// Mixed content splits into LTR and non-LTR runs: run order is reversed,
// and only non-LTR runs are reversed internally.
func reverseVisualArabic(text string) string {
	runes := []rune(text)

	// Check if there are any LTR runs (ASCII letters or digits)
	hasLTR := false
	for _, c := range runes {
		if isASCIIAlphanumeric(c) {
			hasLTR = true
			break
		}
	}

	if !hasLTR {
		// Pure RTL: simple reversal
		reversed := make([]rune, len(runes))
		for i, c := range runes {
			reversed[len(runes)-1-i] = c
		}
		return string(reversed)
	}

	// Mixed content: split into runs
	type run struct {
		isLTR   bool
		content string
	}
	var runs []run

	i := 0
	for i < len(runes) {
		isLTR := isASCIIAlphanumeric(runes[i]) ||
			(isASCIIPunctuation(runes[i]) && isAdjacentToASCIIAlnum(runes, i))

		var runRunes []rune
		for i < len(runes) {
			c := runes[i]
			cIsLTR := isASCIIAlphanumeric(c) ||
				(isASCIIPunctuation(c) && isAdjacentToASCIIAlnum(runes, i))
			if cIsLTR != isLTR {
				break
			}
			runRunes = append(runRunes, c)
			i++
		}
		runs = append(runs, run{isLTR: isLTR, content: string(runRunes)})
	}

	// Reverse run order and reverse non-LTR runs internally
	var result strings.Builder
	result.Grow(len(text))
	for j := len(runs) - 1; j >= 0; j-- {
		r := runs[j]
		if r.isLTR {
			result.WriteString(r.content)
		} else {
			rr := []rune(r.content)
			for k := len(rr) - 1; k >= 0; k-- {
				result.WriteRune(rr[k])
			}
		}
	}
	return result.String()
}

func isASCIIAlphanumeric(c rune) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}

func isASCIIPunctuation(c rune) bool {
	return (c >= '!' && c <= '/') || (c >= ':' && c <= '@') || (c >= '[' && c <= '`') || (c >= '{' && c <= '~')
}

func isAdjacentToASCIIAlnum(chars []rune, idx int) bool {
	return (idx > 0 && isASCIIAlphanumeric(chars[idx-1])) ||
		(idx+1 < len(chars) && isASCIIAlphanumeric(chars[idx+1]))
}

// decodeTextString decodes a PDF text string that may be UTF-16BE (BOM \xFE\xFF)
// or PDFDocEncoding (Latin-1 superset).
func decodeTextString(data []byte) string {
	if len(data) >= 2 && data[0] == 0xFE && data[1] == 0xFF {
		// UTF-16BE with BOM
		runes := make([]rune, 0, (len(data)-2)/2)
		for i := 2; i+1 < len(data); i += 2 {
			cp := uint16(data[i])<<8 | uint16(data[i+1])
			runes = append(runes, rune(cp))
		}
		return string(runes)
	}
	// PDFDocEncoding — identical to Latin-1 for the byte range we care about
	runes := make([]rune, len(data))
	for i, b := range data {
		runes[i] = rune(b)
	}
	return string(runes)
}

// effectiveFontSize computes effective font size from base size and text matrix.
// Text matrix is [a, b, c, d, tx, ty] where a,d are scale factors.
func effectiveFontSize(baseSize float32, textMatrix [6]float32) float32 {
	scaleX := float32(math.Sqrt(float64(textMatrix[0]*textMatrix[0] + textMatrix[1]*textMatrix[1])))
	scaleY := float32(math.Sqrt(float64(textMatrix[2]*textMatrix[2] + textMatrix[3]*textMatrix[3])))
	scale := scaleX
	if scaleY > scaleX {
		scale = scaleY
	}
	return baseSize * scale
}

// effectiveWidth estimates the width of a text item, falling back to a
// character-count heuristic when width is 0.
func effectiveWidth(item *TextItem) float32 {
	if item.Width > 0.0 {
		return item.Width
	}
	return float32(len([]rune(item.Text))) * item.FontSize * 0.5
}

// isCIDFont checks if a font name indicates a CID font.
func isCIDFont(font string) bool {
	return strings.HasPrefix(font, "C2_") || strings.HasPrefix(font, "C0_")
}

// normalizeText applies NFKC normalization to a string.
func normalizeText(s string) string {
	return norm.NFKC.String(s)
}

// otsuThreshold computes a threshold using Otsu's method on a sorted slice of float32 values.
// It finds the natural split between two classes that maximizes inter-class variance.
func otsuThreshold(values []float32) float32 {
	if len(values) == 0 {
		return 0
	}

	sorted := make([]float32, len(values))
	copy(sorted, values)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })

	n := float32(len(sorted))
	var totalSum float32
	for _, v := range sorted {
		totalSum += v
	}

	var bestThreshold float32
	bestVariance := float32(math.Inf(-1))

	var w0, sum0 float32
	for i := 0; i < len(sorted)-1; i++ {
		w0 += 1.0
		sum0 += sorted[i]

		w1 := n - w0
		if w1 == 0 {
			break
		}

		mean0 := sum0 / w0
		mean1 := (totalSum - sum0) / w1
		diff := mean0 - mean1
		variance := w0 * w1 * diff * diff

		// Only consider thresholds at value boundaries (skip duplicates)
		if i+1 < len(sorted) && abs32(sorted[i+1]-sorted[i]) < 1e-6 {
			continue
		}

		if variance > bestVariance {
			bestVariance = variance
			bestThreshold = (sorted[i] + sorted[i+1]) / 2.0
		}
	}

	return bestThreshold
}

// groupIntoLines groups text items by Y position into lines.
// Items with Y positions within threshold of each other are grouped together.
func groupIntoLines(items []TextItem, threshold float32) []TextLine {
	if len(items) == 0 {
		return nil
	}

	// Sort by Y (descending, PDF coords: top of page = higher Y)
	sorted := make([]TextItem, len(items))
	copy(sorted, items)
	sort.SliceStable(sorted, func(i, j int) bool {
		return sorted[i].Y > sorted[j].Y
	})

	var lines []TextLine
	currentLine := TextLine{
		Items:             []TextItem{sorted[0]},
		Y:                 sorted[0].Y,
		Page:              sorted[0].Page,
		AdaptiveThreshold: 0.10,
	}

	for i := 1; i < len(sorted); i++ {
		item := sorted[i]
		if abs32(item.Y-currentLine.Y) <= threshold {
			currentLine.Items = append(currentLine.Items, item)
		} else {
			// Sort items within line by X before appending
			sortLineItems(currentLine.Items)
			lines = append(lines, currentLine)
			currentLine = TextLine{
				Items:             []TextItem{item},
				Y:                 item.Y,
				Page:              item.Page,
				AdaptiveThreshold: 0.10,
			}
		}
	}
	// Don't forget the last line
	sortLineItems(currentLine.Items)
	lines = append(lines, currentLine)

	return lines
}

// joinLineText joins items in a line with appropriate spacing, using
// shouldJoinItems for position-based gap detection.
func joinLineText(line *TextLine) string {
	if len(line.Items) == 0 {
		return ""
	}

	singleCharThreshold := line.AdaptiveThreshold
	if singleCharThreshold == 0 {
		singleCharThreshold = 0.10
	}

	var result strings.Builder
	var lastRune rune
	for i, item := range line.Items {
		if i == 0 {
			result.WriteString(item.Text)
		} else {
			prevItem := &line.Items[i-1]
			if needsSpaceBetween(prevItem, &item, lastRune, singleCharThreshold) {
				result.WriteRune(' ')
				lastRune = ' '
			}
			result.WriteString(item.Text)
		}
		if runes := []rune(item.Text); len(runes) > 0 {
			lastRune = runes[len(runes)-1]
		}
	}
	return result.String()
}

// needsSpaceBetween determines if a space is needed between two adjacent items.
// lastResultRune is the last rune written to the result buffer (avoids O(n) string copy).
func needsSpaceBetween(prevItem, item *TextItem, lastResultRune rune, singleCharThreshold float32) bool {
	text := item.Text

	prevEndsWithHyphen := lastResultRune == '-'
	currIsHyphen := strings.TrimSpace(text) == "-"
	currStartsWithHyphen := len(text) > 0 && text[0] == '-'

	// Detect subscript/superscript: smaller font size and/or Y offset
	fontRatio := item.FontSize / prevItem.FontSize
	reverseFontRatio := prevItem.FontSize / item.FontSize
	yDiff := abs32(item.Y - prevItem.Y)

	isSubSuper := fontRatio < 0.85 && yDiff > 1.0
	wasSubSuper := reverseFontRatio < 0.85 && yDiff > 1.0

	shouldJoin := shouldJoinItems(prevItem, item, singleCharThreshold)

	prevEndsWithSpace := lastResultRune == ' '
	currStartsWithSpace := len(text) > 0 && text[0] == ' '
	spaceAlreadyExists := prevEndsWithSpace || currStartsWithSpace

	return !(prevEndsWithHyphen ||
		currIsHyphen ||
		currStartsWithHyphen ||
		isSubSuper ||
		wasSubSuper ||
		shouldJoin ||
		spaceAlreadyExists)
}

// shouldJoinItems determines if two adjacent text items should be joined without
// a space based on their physical positions on the page and character case.
func shouldJoinItems(prevItem, currItem *TextItem, singleCharThreshold float32) bool {
	// If either text explicitly has leading/trailing spaces, respect them
	if strings.HasSuffix(prevItem.Text, " ") || strings.HasPrefix(currItem.Text, " ") {
		return false
	}

	// Get the last character of previous and first character of current
	prevRunes := []rune(strings.TrimRight(prevItem.Text, " "))
	currRunes := []rune(strings.TrimLeft(currItem.Text, " "))

	var prevLast rune
	var hasPrevLast bool
	if len(prevRunes) > 0 {
		prevLast = prevRunes[len(prevRunes)-1]
		hasPrevLast = true
	}
	var currFirst rune
	var hasCurrFirst bool
	if len(currRunes) > 0 {
		currFirst = currRunes[0]
		hasCurrFirst = true
	}

	// Always join if current starts with punctuation that typically follows without space
	if hasCurrFirst {
		switch currFirst {
		case '.', ',', ';', '!', '?', ')', ']', '}', '\'':
			return true
		}
	}

	// After colons, add space if followed by alphanumeric
	if hasPrevLast && hasCurrFirst {
		if prevLast == ':' && isAlphanumeric(currFirst) {
			return false
		}
	}

	// When we have accurate width from font metrics, use a tight threshold
	if prevItem.Width > 0.0 {
		var gap float32
		if prevItem.X <= currItem.X {
			gap = currItem.X - (prevItem.X + prevItem.Width)
		} else {
			gap = prevItem.X - (currItem.X + currItem.Width)
		}
		fontSize := prevItem.FontSize

		// Never join across column-scale gaps or large overlaps
		if gap > fontSize*3.0 || gap < -fontSize {
			return false
		}

		prevTrimmedRunes := []rune(strings.TrimSpace(prevItem.Text))
		currTrimmedRunes := []rune(strings.TrimSpace(currItem.Text))
		prevChars := len(prevTrimmedRunes)
		currChars := len(currTrimmedRunes)

		var prevLastChar rune
		var hasPrevLastChar bool
		if prevChars > 0 {
			prevLastChar = prevTrimmedRunes[prevChars-1]
			hasPrevLastChar = true
		}
		var currFirstChar rune
		var hasCurrFirstChar bool
		if currChars > 0 {
			currFirstChar = currTrimmedRunes[0]
			hasCurrFirstChar = true
		}

		isCJK := (hasPrevLastChar && isCJKChar(prevLastChar)) || (hasCurrFirstChar && isCJKChar(currFirstChar))

		// CID font: each text operator is a separate word
		if !isCJK && gap >= 0.0 && gap < fontSize*0.01 && isCIDFont(prevItem.Font) {
			prevWordCount := len(strings.Fields(prevItem.Text))
			if prevWordCount >= 3 {
				return gap < fontSize*0.15
			}
			return false
		}

		// Numeric continuity
		if hasPrevLastChar && hasCurrFirstChar {
			prevIsNumeric := isASCIIDigit(prevLastChar) || prevLastChar == ',' || prevLastChar == '.'
			currIsNumeric := isASCIIDigit(currFirstChar) || currFirstChar == '%' || currFirstChar == '.'
			if prevIsNumeric && currIsNumeric {
				return gap > -fontSize && gap < fontSize*0.3
			}
			if (prevLastChar == '+' || prevLastChar == '-') && isASCIIDigit(currFirstChar) {
				return gap > -fontSize && gap < fontSize*0.3
			}
		}

		// Canva-style letter-spacing with adaptive threshold
		if singleCharThreshold > 0.20 {
			if prevChars == 1 {
				return gap < prevItem.Width*1.25
			}
			if currChars == 1 {
				avgCharWidth := prevItem.Width / float32(prevChars)
				return gap < avgCharWidth*1.25
			}
			return gap < fontSize*singleCharThreshold
		}

		// Single-character fragment joined to multi-character item
		if (prevChars == 1) != (currChars == 1) {
			return gap < fontSize*0.20
		}

		// Both single-char
		if prevChars == 1 && currChars == 1 {
			if hasPrevLastChar && hasCurrFirstChar {
				pNumeric := isASCIIDigit(prevLastChar) || prevLastChar == ',' || prevLastChar == '.' || prevLastChar == '%' || prevLastChar == '+' || prevLastChar == '-'
				cNumeric := isASCIIDigit(currFirstChar) || currFirstChar == ',' || currFirstChar == '.' || currFirstChar == '%'
				if pNumeric && cNumeric {
					return gap < fontSize*0.25
				}
			}
			return gap < fontSize*singleCharThreshold
		}

		// Multi-char items: lowercase-to-lowercase junction gets wider threshold
		if prevChars >= 2 && currChars >= 2 {
			prevEndsLower := hasPrevLastChar && unicode.IsLower(prevLastChar)
			currStartsLower := hasCurrFirstChar && unicode.IsLower(currFirstChar)
			if prevEndsLower && currStartsLower {
				return gap < fontSize*0.18
			}
		}
		return gap < fontSize*0.15
	}

	// Fallback: estimate width from font size heuristics
	charWidth := prevItem.FontSize * 0.45

	prevTextLen := float32(len([]rune(prevItem.Text)))
	estimatedPrevWidth := prevTextLen * charWidth

	prevEndX := prevItem.X + estimatedPrevWidth
	gap := currItem.X - prevEndX

	// Never join across column-scale gaps (fallback path)
	if gap > charWidth*6.0 {
		return false
	}

	// CJK text: always join adjacent items
	isCJK := (hasPrevLast && isCJKChar(prevLast)) || (hasCurrFirst && isCJKChar(currFirst))
	if isCJK {
		return gap < charWidth*0.8
	}

	// Use different thresholds based on character case
	if hasPrevLast && hasCurrFirst && unicode.IsLetter(prevLast) && unicode.IsLetter(currFirst) {
		sameCase := (unicode.IsUpper(prevLast) && unicode.IsUpper(currFirst)) ||
			(unicode.IsLower(prevLast) && unicode.IsLower(currFirst))
		if sameCase {
			return gap < charWidth*0.8
		} else if unicode.IsLower(prevLast) && unicode.IsUpper(currFirst) {
			return false
		} else {
			return gap < charWidth*0.3
		}
	}

	return gap < charWidth*0.5
}

// fixLetterspacedItems detects and fixes Canva-style letter-spacing within text items.
// Returns the adaptive join threshold for the page.
func fixLetterspacedItems(items []TextItem) ([]TextItem, float32) {
	const defaultThreshold float32 = 0.10

	if len(items) == 0 {
		return items, defaultThreshold
	}

	// Check if the item text matches "x y z" pattern
	isLetterspaced := func(text string) bool {
		trimmed := strings.TrimSpace(text)
		runes := []rune(trimmed)
		if len(runes) < 3 {
			return false
		}
		for i, c := range runes {
			if i%2 == 0 {
				if c == ' ' {
					return false
				}
			} else {
				if c != ' ' {
					return false
				}
			}
		}
		return true
	}

	var letterspacedCount, totalTextItems uint32
	for _, item := range items {
		trimmed := strings.TrimSpace(item.Text)
		if len(trimmed) < 3 {
			continue
		}
		totalTextItems++
		if isLetterspaced(item.Text) {
			letterspacedCount++
		}
	}

	if totalTextItems < 4 || letterspacedCount*2 < totalTextItems {
		// Second detection path: per-character rendering
		singleCharCount := 0
		for _, item := range items {
			if len([]rune(strings.TrimSpace(item.Text))) == 1 {
				singleCharCount++
			}
		}
		if len(items) >= 10 && singleCharCount*2 >= len(items) {
			threshold := computeCanvaJoinThreshold(items)
			if threshold > 0.40 {
				return items, threshold
			}
		}
		return items, defaultThreshold
	}

	threshold := computeCanvaJoinThreshold(items)

	// Remove spaces from letter-spaced items
	for i := range items {
		if isLetterspaced(items[i].Text) {
			items[i].Text = strings.ReplaceAll(items[i].Text, " ", "")
		}
	}

	return items, threshold
}

// computeCanvaJoinThreshold computes join threshold for a confirmed Canva-style page.
func computeCanvaJoinThreshold(items []TextItem) float32 {
	const defaultThreshold float32 = 0.10
	const minSamples = 8

	ratios := collectGapRatios(items)
	if len(ratios) < minSamples {
		return defaultThreshold
	}

	sorted := make([]float32, len(ratios))
	copy(sorted, ratios)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })

	if sorted[len(sorted)-1] < 0.40 || sorted[0] < 0.40 {
		return defaultThreshold
	}

	median := sorted[len(sorted)/2]
	result := median * 1.55
	if result < 0.50 {
		result = 0.50
	}
	if result > 2.0 {
		result = 2.0
	}
	return result
}

// collectGapRatios collects positive gap/font_size ratios from adjacent item pairs.
func collectGapRatios(items []TextItem) []float32 {
	var ratios []float32
	for i := 0; i+1 < len(items); i++ {
		prev := &items[i]
		curr := &items[i+1]

		prevTrimmed := []rune(strings.TrimSpace(prev.Text))
		currTrimmed := []rune(strings.TrimSpace(curr.Text))

		if len(prevTrimmed) > 0 && isCJKChar(prevTrimmed[len(prevTrimmed)-1]) {
			continue
		}
		if len(currTrimmed) > 0 && isCJKChar(currTrimmed[0]) {
			continue
		}

		if prev.Width <= 0.0 || prev.FontSize <= 0.0 {
			continue
		}

		var gap float32
		if prev.X <= curr.X {
			gap = curr.X - (prev.X + prev.Width)
		} else {
			gap = prev.X - (curr.X + curr.Width)
		}

		ratio := gap / prev.FontSize
		if ratio >= 0.0 && ratio <= 3.0 {
			ratios = append(ratios, ratio)
		}
	}
	return ratios
}

// computeSingleCharJoinThreshold computes adaptive join threshold with per-pair
// char-count guard (test-only, mirrors Rust's cfg(test) function).
func computeSingleCharJoinThreshold(items []TextItem) float32 {
	const defaultThreshold float32 = 0.10
	const minSamples = 8

	var ratios []float32
	for i := 0; i+1 < len(items); i++ {
		prev := &items[i]
		curr := &items[i+1]

		prevChars := len([]rune(strings.TrimSpace(prev.Text)))
		currChars := len([]rune(strings.TrimSpace(curr.Text)))

		if prevChars >= 5 && currChars >= 5 {
			continue
		}

		prevTrimmed := []rune(strings.TrimSpace(prev.Text))
		currTrimmed := []rune(strings.TrimSpace(curr.Text))

		if len(prevTrimmed) > 0 && isCJKChar(prevTrimmed[len(prevTrimmed)-1]) {
			continue
		}
		if len(currTrimmed) > 0 && isCJKChar(currTrimmed[0]) {
			continue
		}

		if prev.Width <= 0.0 || prev.FontSize <= 0.0 {
			continue
		}

		var gap float32
		if prev.X <= curr.X {
			gap = curr.X - (prev.X + prev.Width)
		} else {
			gap = prev.X - (curr.X + curr.Width)
		}

		ratio := gap / prev.FontSize
		if ratio < 0.0 || ratio > 3.0 {
			continue
		}

		ratios = append(ratios, ratio)
	}

	if len(ratios) < minSamples {
		return defaultThreshold
	}

	sort.Slice(ratios, func(i, j int) bool { return ratios[i] < ratios[j] })

	maxRatio := ratios[len(ratios)-1]
	if maxRatio < 0.40 {
		return defaultThreshold
	}

	if ratios[0] < 0.40 {
		return defaultThreshold
	}

	n := float32(len(ratios))
	var totalSum float32
	for _, r := range ratios {
		totalSum += r
	}

	bestThreshold := defaultThreshold
	bestVariance := float32(math.Inf(-1))

	var w0, sum0 float32
	for i := 0; i < len(ratios)-1; i++ {
		w0 += 1.0
		sum0 += ratios[i]

		w1 := n - w0
		if w1 == 0 {
			break
		}

		mean0 := sum0 / w0
		mean1 := (totalSum - sum0) / w1
		diff := mean0 - mean1
		variance := w0 * w1 * diff * diff

		if i+1 < len(ratios) && abs32(ratios[i+1]-ratios[i]) < 1e-6 {
			continue
		}

		if variance > bestVariance {
			bestVariance = variance
			bestThreshold = (ratios[i] + ratios[i+1]) / 2.0
		}
	}

	if bestThreshold < 0.05 {
		bestThreshold = 0.05
	}
	if bestThreshold > 2.0 {
		bestThreshold = 2.0
	}
	return bestThreshold
}

// Helper functions

func abs32(x float32) float32 {
	if x < 0 {
		return -x
	}
	return x
}

func isAlphanumeric(c rune) bool {
	return unicode.IsLetter(c) || unicode.IsDigit(c)
}

func isASCIIDigit(c rune) bool {
	return c >= '0' && c <= '9'
}
