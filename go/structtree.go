// Package pdfinspector provides PDF text extraction and Markdown conversion.
//
// This file implements the Tagged PDF structure tree parser, porting the
// Rust implementation from src/structure_tree.rs.
package pdfinspector

import (
	"bytes"
	"strings"
)

// ---------------------------------------------------------------------------
// StructRole -- Standard PDF structure element types (ISO 32000-1)
// ---------------------------------------------------------------------------

// StructRole represents a standard PDF structure element type.
type StructRole string

const (
	RoleDocument   StructRole = "Document"
	RolePart       StructRole = "Part"
	RoleArt        StructRole = "Art"
	RoleSect       StructRole = "Sect"
	RoleDiv        StructRole = "Div"
	RoleBlockQuote StructRole = "BlockQuote"
	RoleCaption    StructRole = "Caption"
	RoleTOC        StructRole = "TOC"
	RoleTOCI       StructRole = "TOCI"
	RoleIndex      StructRole = "Index"
	RoleNonStruct  StructRole = "NonStruct"
	RolePrivate    StructRole = "Private"
	// Heading & paragraph
	RoleH  StructRole = "H"
	RoleH1 StructRole = "H1"
	RoleH2 StructRole = "H2"
	RoleH3 StructRole = "H3"
	RoleH4 StructRole = "H4"
	RoleH5 StructRole = "H5"
	RoleH6 StructRole = "H6"
	RoleP  StructRole = "P"
	// List
	RoleL     StructRole = "L"
	RoleLI    StructRole = "LI"
	RoleLbl   StructRole = "Lbl"
	RoleLBody StructRole = "LBody"
	// Table
	RoleTable StructRole = "Table"
	RoleTR    StructRole = "TR"
	RoleTH    StructRole = "TH"
	RoleTD    StructRole = "TD"
	RoleTHead StructRole = "THead"
	RoleTBody StructRole = "TBody"
	RoleTFoot StructRole = "TFoot"
	// Inline
	RoleSpan      StructRole = "Span"
	RoleQuote     StructRole = "Quote"
	RoleNote      StructRole = "Note"
	RoleReference StructRole = "Reference"
	RoleBibEntry  StructRole = "BibEntry"
	RoleCode      StructRole = "Code"
	RoleLink      StructRole = "Link"
	RoleAnnot     StructRole = "Annot"
	// Illustration
	RoleFigure  StructRole = "Figure"
	RoleFormula StructRole = "Formula"
	RoleForm    StructRole = "Form"
	// Ruby / Warichu (CJK)
	RoleRuby    StructRole = "Ruby"
	RoleRB      StructRole = "RB"
	RoleRT      StructRole = "RT"
	RoleRP      StructRole = "RP"
	RoleWarichu StructRole = "Warichu"
	RoleWT      StructRole = "WT"
	RoleWP      StructRole = "WP"
)

// knownRoles is the set of all standard PDF structure roles.
var knownRoles = map[string]StructRole{
	"Document":   RoleDocument,
	"Part":       RolePart,
	"Art":        RoleArt,
	"Sect":       RoleSect,
	"Div":        RoleDiv,
	"BlockQuote": RoleBlockQuote,
	"Caption":    RoleCaption,
	"TOC":        RoleTOC,
	"TOCI":       RoleTOCI,
	"Index":      RoleIndex,
	"NonStruct":  RoleNonStruct,
	"Private":    RolePrivate,
	"H":          RoleH,
	"H1":         RoleH1,
	"H2":         RoleH2,
	"H3":         RoleH3,
	"H4":         RoleH4,
	"H5":         RoleH5,
	"H6":         RoleH6,
	"P":          RoleP,
	"L":          RoleL,
	"LI":         RoleLI,
	"Lbl":        RoleLbl,
	"LBody":      RoleLBody,
	"Table":      RoleTable,
	"TR":         RoleTR,
	"TH":         RoleTH,
	"TD":         RoleTD,
	"THead":      RoleTHead,
	"TBody":      RoleTBody,
	"TFoot":      RoleTFoot,
	"Span":       RoleSpan,
	"Quote":      RoleQuote,
	"Note":       RoleNote,
	"Reference":  RoleReference,
	"BibEntry":   RoleBibEntry,
	"Code":       RoleCode,
	"Link":       RoleLink,
	"Annot":      RoleAnnot,
	"Figure":     RoleFigure,
	"Formula":    RoleFormula,
	"Form":       RoleForm,
	"Ruby":       RoleRuby,
	"RB":         RoleRB,
	"RT":         RoleRT,
	"RP":         RoleRP,
	"Warichu":    RoleWarichu,
	"WT":         RoleWT,
	"WP":         RoleWP,
}

// parseStructRole maps a role name string to a StructRole constant.
// Unknown names are returned as-is (they become "Other" roles -- the string
// value itself is the discriminant since StructRole is a string type).
func parseStructRole(name string) StructRole {
	if r, ok := knownRoles[name]; ok {
		return r
	}
	return StructRole(name)
}

// isKnownRole reports whether r is one of the standard PDF structure roles.
func isKnownRole(r StructRole) bool {
	_, ok := knownRoles[string(r)]
	return ok
}

// parseStructRoleWithRoleMap resolves a possibly-custom tag name through a
// role map, following chains up to 8 hops to avoid cycles.
func parseStructRoleWithRoleMap(name string, roleMap map[string]string) StructRole {
	current := name
	for i := 0; i < 8; i++ {
		role := parseStructRole(current)
		if isKnownRole(role) {
			return role
		}
		mapped, ok := roleMap[current]
		if !ok {
			return role
		}
		current = mapped
	}
	return StructRole(name)
}

// ---------------------------------------------------------------------------
// MarkedContentRef -- leaf reference linking structure to content stream
// ---------------------------------------------------------------------------

// ObjectID represents a PDF object identifier (object number, generation).
type ObjectID struct {
	Num int
	Gen int
}

// MarkedContentRef links a structure element to content-stream content.
type MarkedContentRef struct {
	// MCID is the Marked Content ID used in the content stream's BDC/BMC.
	MCID int64
	// PageID is the page ObjectID this content belongs to (from /Pg key).
	// nil means unknown.
	PageID *ObjectID
}

// ---------------------------------------------------------------------------
// StructElement -- a node in the PDF structure tree
// ---------------------------------------------------------------------------

// StructElement is a node in the PDF structure tree.
type StructElement struct {
	// Role is the semantic role (H1, P, Table, TD, ...).
	Role StructRole
	// AltText is the alternative text for figures / illustrations.
	AltText string
	// ActualText is the actual text override (e.g. for ligatures).
	ActualText string
	// Lang is the language override (e.g. "en-US").
	Lang string
	// ContentRefs are direct marked-content references (leaf content).
	ContentRefs []MarkedContentRef
	// Children are child structure elements.
	Children []StructElement
}

// ---------------------------------------------------------------------------
// StructTree -- top-level parsed structure tree
// ---------------------------------------------------------------------------

// StructTree is the parsed PDF structure tree, built from /StructTreeRoot
// in the document catalog.
type StructTree struct {
	// Children are the top-level structure elements.
	Children []StructElement
}

// MCIDToRoles builds per-page MCID -> StructRole lookup.
// Returns a map: page_number (1-indexed) -> (MCID -> StructRole).
// The pageIDs map should come from document page enumeration
// (map of 1-indexed page number -> ObjectID).
func (t *StructTree) MCIDToRoles(pageIDs map[uint32]ObjectID) map[uint32]map[int64]StructRole {
	// Invert: ObjectID -> page number
	objToPage := make(map[ObjectID]uint32, len(pageIDs))
	for num, id := range pageIDs {
		objToPage[id] = num
	}

	result := make(map[uint32]map[int64]StructRole)
	collectMCIDRoles(t.Children, objToPage, result)
	return result
}

func collectMCIDRoles(
	elements []StructElement,
	objToPage map[ObjectID]uint32,
	result map[uint32]map[int64]StructRole,
) {
	for i := range elements {
		elem := &elements[i]
		for _, mcref := range elem.ContentRefs {
			if mcref.PageID != nil {
				if pageNum, ok := objToPage[*mcref.PageID]; ok {
					m, ok := result[pageNum]
					if !ok {
						m = make(map[int64]StructRole)
						result[pageNum] = m
					}
					m[mcref.MCID] = elem.Role
				}
			}
		}
		collectMCIDRoles(elem.Children, objToPage, result)
	}
}

// MCIDCount counts total marked-content references across the tree.
func (t *StructTree) MCIDCount() int {
	return countMCIDs(t.Children)
}

func countMCIDs(elements []StructElement) int {
	n := 0
	for i := range elements {
		n += len(elements[i].ContentRefs)
		n += countMCIDs(elements[i].Children)
	}
	return n
}

// ---------------------------------------------------------------------------
// FlatStructElement -- flattened view for linear traversal
// ---------------------------------------------------------------------------

// FlatStructElement is a flattened view of a structure element.
type FlatStructElement struct {
	// Role is the semantic role.
	Role StructRole
	// Depth is the nesting depth (0 = top-level).
	Depth int
	// AltText is the alternative text (figures).
	AltText string
	// ContentRefs are direct MCIDs with page ObjectIDs.
	ContentRefs []MarkedContentRef
	// ChildCount is the number of child elements in the original tree.
	ChildCount int
}

// Flatten builds a flat list of structure elements with their roles and MCIDs,
// preserving document order.
func (t *StructTree) Flatten() []FlatStructElement {
	var out []FlatStructElement
	flattenRecursive(t.Children, &out, 0)
	return out
}

func flattenRecursive(elements []StructElement, out *[]FlatStructElement, depth int) {
	for i := range elements {
		elem := &elements[i]
		*out = append(*out, FlatStructElement{
			Role:        elem.Role,
			Depth:       depth,
			AltText:     elem.AltText,
			ContentRefs: elem.ContentRefs,
			ChildCount:  len(elem.Children),
		})
		flattenRecursive(elem.Children, out, depth+1)
	}
}

// ---------------------------------------------------------------------------
// Tagged table structures
// ---------------------------------------------------------------------------

// MCIDPageRef pairs an MCID with its resolved page number.
type MCIDPageRef struct {
	MCID    int64
	PageNum uint32
}

// StructTableCell is a table cell extracted from the structure tree.
type StructTableCell struct {
	// IsHeader indicates whether this cell is a header cell (/TH).
	IsHeader bool
	// MCIDs are the MCIDs with their resolved page numbers.
	MCIDs []MCIDPageRef
}

// StructTableRow is a table row extracted from the structure tree.
type StructTableRow struct {
	Cells []StructTableCell
}

// StructTable is a complete table extracted from the structure tree.
type StructTable struct {
	Rows []StructTableRow
}

// ExtractTables walks the structure tree to find /Table elements with
// /TR > /TD|TH children, collecting MCIDs at each cell.
func (t *StructTree) ExtractTables(pageIDs map[uint32]ObjectID) []StructTable {
	objToPage := make(map[ObjectID]uint32, len(pageIDs))
	for num, id := range pageIDs {
		objToPage[id] = num
	}
	var tables []StructTable
	collectTables(t.Children, objToPage, &tables)
	return tables
}

func collectTables(
	elements []StructElement,
	objToPage map[ObjectID]uint32,
	tables *[]StructTable,
) {
	for i := range elements {
		elem := &elements[i]
		if elem.Role == RoleTable {
			var rows []StructTableRow
			collectRows(elem.Children, objToPage, &rows)
			if len(rows) >= 2 {
				hasNonEmpty := false
				for _, r := range rows {
					if len(r.Cells) > 0 {
						hasNonEmpty = true
						break
					}
				}
				if hasNonEmpty {
					*tables = append(*tables, StructTable{Rows: rows})
				}
			}
		} else {
			collectTables(elem.Children, objToPage, tables)
		}
	}
}

// collectRows collects rows from Table children, transparently descending
// through THead/TBody/TFoot grouping elements.
func collectRows(
	elements []StructElement,
	objToPage map[ObjectID]uint32,
	rows *[]StructTableRow,
) {
	for i := range elements {
		elem := &elements[i]
		switch elem.Role {
		case RoleTR:
			var cells []StructTableCell
			for j := range elem.Children {
				child := &elem.Children[j]
				if child.Role == RoleTD || child.Role == RoleTH {
					isHeader := child.Role == RoleTH
					var mcids []MCIDPageRef
					collectMCIDsRecursive(child, objToPage, &mcids)
					cells = append(cells, StructTableCell{
						IsHeader: isHeader,
						MCIDs:    mcids,
					})
				}
			}
			*rows = append(*rows, StructTableRow{Cells: cells})
		case RoleTHead, RoleTBody, RoleTFoot:
			collectRows(elem.Children, objToPage, rows)
		}
	}
}

// collectMCIDsRecursive recursively collects all MCIDs from an element and
// its descendants.
func collectMCIDsRecursive(
	elem *StructElement,
	objToPage map[ObjectID]uint32,
	mcids *[]MCIDPageRef,
) {
	for _, mcref := range elem.ContentRefs {
		if mcref.PageID != nil {
			if pageNum, ok := objToPage[*mcref.PageID]; ok {
				*mcids = append(*mcids, MCIDPageRef{mcref.MCID, pageNum})
			}
		}
	}
	for i := range elem.Children {
		collectMCIDsRecursive(&elem.Children[i], objToPage, mcids)
	}
}

// ---------------------------------------------------------------------------
// PDF byte pre-processing: fix_bare_struct_names
// ---------------------------------------------------------------------------

// knownStructNameBytes is pre-computed from knownRoles for FixBareStructNames.
// Derived at init time to avoid per-call allocations.
var knownStructNameBytes [][]byte

func init() {
	knownStructNameBytes = make([][]byte, 0, len(knownRoles))
	for name := range knownRoles {
		knownStructNameBytes = append(knownStructNameBytes, []byte(name))
	}
}

// FixBareStructNames fixes malformed structure element /S entries in raw PDF
// bytes. Some PDF generators (notably fpdf2) write bare names like "/S Code"
// instead of the correct "/S /Code". This function scans for the pattern
// "/S <bare_word>" and prepends "/" to make them valid PDF names.
//
// Returns the original slice unchanged if no fixes were needed.
func FixBareStructNames(buf []byte) []byte {
	// Quick check: if no StructTreeRoot, nothing to fix.
	if !bytes.Contains(buf, []byte("/StructTreeRoot")) {
		return buf
	}

	pattern := []byte("/S ")
	var result []byte // lazily allocated
	pos := 0

	for pos+len(pattern) < len(buf) {
		idx := bytes.Index(buf[pos:], pattern)
		if idx < 0 {
			break
		}
		idx += pos // absolute position

		after := idx + len(pattern)
		// Check if the next char is already '/' (correct name) or not.
		if after < len(buf) && buf[after] == '/' {
			pos = after
			continue
		}

		// Try to match a known bare struct name at this position.
		matched := false
		for _, nameBytes := range knownStructNameBytes {
			end := after + len(nameBytes)
			if end <= len(buf) &&
				bytes.Equal(buf[after:end], nameBytes) &&
				(end >= len(buf) || isDelimiter(buf[end])) {
				// Found a bare name -- lazily allocate output buffer.
				if result == nil {
					result = make([]byte, 0, len(buf)+64)
					result = append(result, buf[:after]...)
				} else if len(result) < after {
					result = append(result, buf[len(result):after]...)
				}
				result = append(result, '/')
				result = append(result, nameBytes...)
				pos = end
				matched = true
				break
			}
		}

		if !matched {
			pos = after
		}
	}

	if result == nil {
		return buf
	}

	// Append remaining bytes.
	if len(result) < len(buf) {
		result = append(result, buf[len(result):]...)
	}
	return result
}

// isDelimiter returns true if b is a PDF delimiter following a bare name.
func isDelimiter(b byte) bool {
	return b == '\n' || b == '\r' || b == ' ' || b == '/' || b == '>'
}

// ---------------------------------------------------------------------------
// Helpers (used by extractStructTree and related functions)
// ---------------------------------------------------------------------------

// maxStructDepth is the maximum recursion depth for structure tree parsing
// (prevents stack overflow on malformed PDFs).
const maxStructDepth = 64

// isOtherRole reports whether a StructRole is an "Other" (non-standard) role.
func isOtherRole(r StructRole) bool {
	return !isKnownRole(r)
}

// ---------------------------------------------------------------------------
// extractStructTree -- extract structure tree from PDF
//
// NOTE: The full PDF-parsing integration (extractStructTree, parseKids,
// parseStructElementDict, etc.) depends on a PDF library (pdfcpu). Below
// are the logical skeletons that mirror the Rust implementation. They
// compile against pdfcpu types but the calling convention may need
// adjustment when integrated with the rest of the Go port.
// ---------------------------------------------------------------------------

// The following functions use string-keyed dicts and generic interface{}
// values to represent PDF objects, matching the pdfcpu model. When the
// full pdfcpu integration is wired up, these will be replaced with
// concrete pdfcpu types.

// parseRoleMap parses the /RoleMap dictionary (custom tag -> standard tag).
func parseRoleMap(roleMapDict map[string]interface{}) map[string]string {
	m := make(map[string]string, len(roleMapDict))
	for key, val := range roleMapDict {
		if s, ok := val.(string); ok {
			m[key] = s
		}
	}
	return m
}

// buildStructTreeFromElements constructs a StructTree from a slice of
// top-level StructElements. Returns nil if the slice is empty.
func buildStructTreeFromElements(children []StructElement) *StructTree {
	if len(children) == 0 {
		return nil
	}
	return &StructTree{Children: children}
}

// ---------------------------------------------------------------------------
// String helpers (used for role map key normalization)
// ---------------------------------------------------------------------------

// trimPDFName removes a leading "/" from a PDF name string.
func trimPDFName(s string) string {
	return strings.TrimPrefix(s, "/")
}
