package pdfinspector

import (
	"bytes"
	"testing"
)

// ---------------------------------------------------------------------------
// test_struct_role_from_name
// ---------------------------------------------------------------------------

func TestParseStructRole(t *testing.T) {
	tests := []struct {
		input string
		want  StructRole
	}{
		{"H1", RoleH1},
		{"P", RoleP},
		{"Table", RoleTable},
		{"TD", RoleTD},
		{"CustomTag", StructRole("CustomTag")},
	}
	for _, tt := range tests {
		got := parseStructRole(tt.input)
		if got != tt.want {
			t.Errorf("parseStructRole(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

// ---------------------------------------------------------------------------
// test_struct_role_with_role_map
// ---------------------------------------------------------------------------

func TestParseStructRoleWithRoleMap(t *testing.T) {
	roleMap := map[string]string{
		"Heading1": "H1",
		"Body":     "P",
		// Chain: MyTag -> Heading1 -> H1
		"MyTag": "Heading1",
	}

	tests := []struct {
		input string
		want  StructRole
	}{
		{"Heading1", RoleH1},
		{"Body", RoleP},
		{"MyTag", RoleH1},
		// Standard names bypass the map.
		{"H2", RoleH2},
	}
	for _, tt := range tests {
		got := parseStructRoleWithRoleMap(tt.input, roleMap)
		if got != tt.want {
			t.Errorf("parseStructRoleWithRoleMap(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

// ---------------------------------------------------------------------------
// test_struct_role_role_map_cycle
// ---------------------------------------------------------------------------

func TestParseStructRoleWithRoleMapCycle(t *testing.T) {
	// A->B->A cycle should not infinite-loop.
	roleMap := map[string]string{
		"A": "B",
		"B": "A",
	}

	role := parseStructRoleWithRoleMap("A", roleMap)
	// Should terminate (as Other) rather than loop forever.
	if isKnownRole(role) {
		t.Errorf("expected Other role for cyclic map, got %q", role)
	}
}

// ---------------------------------------------------------------------------
// test_flat_struct_element
// ---------------------------------------------------------------------------

func TestFlatten(t *testing.T) {
	pageID := ObjectID{Num: 1, Gen: 0}
	tree := StructTree{
		Children: []StructElement{
			{
				Role: RoleDocument,
				Children: []StructElement{
					{
						Role: RoleH1,
						ContentRefs: []MarkedContentRef{
							{MCID: 0, PageID: &pageID},
						},
					},
					{
						Role: RoleP,
						ContentRefs: []MarkedContentRef{
							{MCID: 1, PageID: &pageID},
						},
					},
				},
			},
		},
	}

	flat := tree.Flatten()
	if len(flat) != 3 {
		t.Fatalf("expected 3 flat elements, got %d", len(flat))
	}
	if flat[0].Role != RoleDocument {
		t.Errorf("flat[0].Role = %q, want %q", flat[0].Role, RoleDocument)
	}
	if flat[0].Depth != 0 {
		t.Errorf("flat[0].Depth = %d, want 0", flat[0].Depth)
	}
	if flat[1].Role != RoleH1 {
		t.Errorf("flat[1].Role = %q, want %q", flat[1].Role, RoleH1)
	}
	if flat[1].Depth != 1 {
		t.Errorf("flat[1].Depth = %d, want 1", flat[1].Depth)
	}
	if flat[2].Role != RoleP {
		t.Errorf("flat[2].Role = %q, want %q", flat[2].Role, RoleP)
	}
	if flat[2].Depth != 1 {
		t.Errorf("flat[2].Depth = %d, want 1", flat[2].Depth)
	}
}

// ---------------------------------------------------------------------------
// test_mcid_count
// ---------------------------------------------------------------------------

func TestMCIDCount(t *testing.T) {
	pageID := ObjectID{Num: 1, Gen: 0}
	tree := StructTree{
		Children: []StructElement{
			{
				Role: RoleDocument,
				Children: []StructElement{
					{
						Role: RoleH1,
						ContentRefs: []MarkedContentRef{
							{MCID: 0, PageID: &pageID},
							{MCID: 1, PageID: &pageID},
						},
					},
					{
						Role: RoleP,
						ContentRefs: []MarkedContentRef{
							{MCID: 2, PageID: &pageID},
						},
					},
				},
			},
		},
	}

	if got := tree.MCIDCount(); got != 3 {
		t.Errorf("MCIDCount() = %d, want 3", got)
	}
}

// ---------------------------------------------------------------------------
// test_mcid_to_roles
// ---------------------------------------------------------------------------

func TestMCIDToRoles(t *testing.T) {
	pageID := ObjectID{Num: 5, Gen: 0}
	pageIDs := map[uint32]ObjectID{
		1: pageID,
	}

	tree := StructTree{
		Children: []StructElement{
			{
				Role: RoleDocument,
				Children: []StructElement{
					{
						Role: RoleH1,
						ContentRefs: []MarkedContentRef{
							{MCID: 0, PageID: &pageID},
						},
					},
					{
						Role: RoleP,
						ContentRefs: []MarkedContentRef{
							{MCID: 1, PageID: &pageID},
						},
					},
				},
			},
		},
	}

	roles := tree.MCIDToRoles(pageIDs)
	page1, ok := roles[1]
	if !ok {
		t.Fatal("expected page 1 in roles map")
	}
	if got, ok := page1[0]; !ok || got != RoleH1 {
		t.Errorf("page1[0] = %q, want %q", got, RoleH1)
	}
	if got, ok := page1[1]; !ok || got != RoleP {
		t.Errorf("page1[1] = %q, want %q", got, RoleP)
	}
}

// ---------------------------------------------------------------------------
// test_fix_bare_struct_names
// ---------------------------------------------------------------------------

func TestFixBareStructNames(t *testing.T) {
	t.Run("fix bare Code", func(t *testing.T) {
		input := []byte("/StructTreeRoot /S Code\n/Type /StructElem")
		fixed := FixBareStructNames(input)
		if !bytes.Contains(fixed, []byte("/S /Code")) {
			t.Errorf("Should fix bare Code: %s", fixed)
		}
	})

	t.Run("already correct returns same slice", func(t *testing.T) {
		input := []byte("/StructTreeRoot /S /Code\n/Type /StructElem")
		fixed := FixBareStructNames(input)
		// Should not modify -- pointer equality check.
		if &fixed[0] != &input[0] {
			t.Error("expected same underlying array for already-correct input")
		}
	})

	t.Run("multiple bare names", func(t *testing.T) {
		input := []byte("/StructTreeRoot /S H1\n/foo\n/S P\n/bar")
		fixed := FixBareStructNames(input)
		s := string(fixed)
		if !bytes.Contains(fixed, []byte("/S /H1")) {
			t.Errorf("Should fix H1: %s", s)
		}
		if !bytes.Contains(fixed, []byte("/S /P")) {
			t.Errorf("Should fix P: %s", s)
		}
	})

	t.Run("unknown name not touched", func(t *testing.T) {
		input := []byte("/StructTreeRoot /S FooBar\n")
		fixed := FixBareStructNames(input)
		s := string(fixed)
		if !bytes.Contains(fixed, []byte("/S FooBar")) {
			t.Errorf("Should not fix unknown: %s", s)
		}
	})

	t.Run("no StructTreeRoot skips entirely", func(t *testing.T) {
		input := []byte("/S Code\nno struct tree")
		fixed := FixBareStructNames(input)
		if &fixed[0] != &input[0] {
			t.Error("expected same underlying array when no StructTreeRoot")
		}
	})
}

// ---------------------------------------------------------------------------
// test_extract_tables
// ---------------------------------------------------------------------------

func TestExtractTables(t *testing.T) {
	pageID := ObjectID{Num: 10, Gen: 0}
	pageIDs := map[uint32]ObjectID{
		1: pageID,
	}

	tree := StructTree{
		Children: []StructElement{
			{
				Role: RoleTable,
				Children: []StructElement{
					{
						Role: RoleTR,
						Children: []StructElement{
							{
								Role: RoleTH,
								ContentRefs: []MarkedContentRef{
									{MCID: 0, PageID: &pageID},
								},
							},
							{
								Role: RoleTH,
								ContentRefs: []MarkedContentRef{
									{MCID: 1, PageID: &pageID},
								},
							},
						},
					},
					{
						Role: RoleTR,
						Children: []StructElement{
							{
								Role: RoleTD,
								ContentRefs: []MarkedContentRef{
									{MCID: 2, PageID: &pageID},
								},
							},
							{
								Role: RoleTD,
								ContentRefs: []MarkedContentRef{
									{MCID: 3, PageID: &pageID},
								},
							},
						},
					},
				},
			},
		},
	}

	tables := tree.ExtractTables(pageIDs)
	if len(tables) != 1 {
		t.Fatalf("expected 1 table, got %d", len(tables))
	}
	if len(tables[0].Rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(tables[0].Rows))
	}
	// First row: 2 header cells.
	if len(tables[0].Rows[0].Cells) != 2 {
		t.Fatalf("expected 2 cells in row 0, got %d", len(tables[0].Rows[0].Cells))
	}
	if !tables[0].Rows[0].Cells[0].IsHeader {
		t.Error("row 0 cell 0 should be header")
	}
	if !tables[0].Rows[0].Cells[1].IsHeader {
		t.Error("row 0 cell 1 should be header")
	}
	// Second row: 2 data cells.
	if tables[0].Rows[1].Cells[0].IsHeader {
		t.Error("row 1 cell 0 should not be header")
	}
}

// ---------------------------------------------------------------------------
// test_extract_tables_with_thead_tbody
// ---------------------------------------------------------------------------

func TestExtractTablesWithGrouping(t *testing.T) {
	pageID := ObjectID{Num: 10, Gen: 0}
	pageIDs := map[uint32]ObjectID{
		1: pageID,
	}

	tree := StructTree{
		Children: []StructElement{
			{
				Role: RoleTable,
				Children: []StructElement{
					{
						Role: RoleTHead,
						Children: []StructElement{
							{
								Role: RoleTR,
								Children: []StructElement{
									{
										Role: RoleTH,
										ContentRefs: []MarkedContentRef{
											{MCID: 0, PageID: &pageID},
										},
									},
								},
							},
						},
					},
					{
						Role: RoleTBody,
						Children: []StructElement{
							{
								Role: RoleTR,
								Children: []StructElement{
									{
										Role: RoleTD,
										ContentRefs: []MarkedContentRef{
											{MCID: 1, PageID: &pageID},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}

	tables := tree.ExtractTables(pageIDs)
	if len(tables) != 1 {
		t.Fatalf("expected 1 table, got %d", len(tables))
	}
	if len(tables[0].Rows) != 2 {
		t.Fatalf("expected 2 rows (through THead/TBody), got %d", len(tables[0].Rows))
	}
}

// ---------------------------------------------------------------------------
// test_extract_tables_too_few_rows
// ---------------------------------------------------------------------------

func TestExtractTablesTooFewRows(t *testing.T) {
	pageID := ObjectID{Num: 10, Gen: 0}
	pageIDs := map[uint32]ObjectID{
		1: pageID,
	}

	// Table with only 1 row should be rejected.
	tree := StructTree{
		Children: []StructElement{
			{
				Role: RoleTable,
				Children: []StructElement{
					{
						Role: RoleTR,
						Children: []StructElement{
							{
								Role: RoleTD,
								ContentRefs: []MarkedContentRef{
									{MCID: 0, PageID: &pageID},
								},
							},
						},
					},
				},
			},
		},
	}

	tables := tree.ExtractTables(pageIDs)
	if len(tables) != 0 {
		t.Errorf("expected 0 tables for single-row table, got %d", len(tables))
	}
}

// ---------------------------------------------------------------------------
// test_collect_mcids_recursive_nested
// ---------------------------------------------------------------------------

func TestCollectMCIDsRecursiveNested(t *testing.T) {
	pageID := ObjectID{Num: 10, Gen: 0}
	pageIDs := map[uint32]ObjectID{
		1: pageID,
	}

	// TD with nested Span children.
	tree := StructTree{
		Children: []StructElement{
			{
				Role: RoleTable,
				Children: []StructElement{
					{
						Role: RoleTR,
						Children: []StructElement{
							{
								Role: RoleTD,
								ContentRefs: []MarkedContentRef{
									{MCID: 10, PageID: &pageID},
								},
								Children: []StructElement{
									{
										Role: RoleSpan,
										ContentRefs: []MarkedContentRef{
											{MCID: 11, PageID: &pageID},
										},
									},
								},
							},
						},
					},
					{
						Role: RoleTR,
						Children: []StructElement{
							{
								Role: RoleTD,
								ContentRefs: []MarkedContentRef{
									{MCID: 20, PageID: &pageID},
								},
							},
						},
					},
				},
			},
		},
	}

	tables := tree.ExtractTables(pageIDs)
	if len(tables) != 1 {
		t.Fatalf("expected 1 table, got %d", len(tables))
	}
	// First row, first cell should have 2 MCIDs (direct + nested span).
	cell := tables[0].Rows[0].Cells[0]
	if len(cell.MCIDs) != 2 {
		t.Errorf("expected 2 MCIDs in nested cell, got %d", len(cell.MCIDs))
	}
}

// ---------------------------------------------------------------------------
// test_parse_role_map
// ---------------------------------------------------------------------------

func TestParseRoleMap(t *testing.T) {
	dict := map[string]interface{}{
		"Heading1": "H1",
		"Body":     "P",
		"Number":   42, // non-string values should be ignored
	}
	rm := parseRoleMap(dict)
	if rm["Heading1"] != "H1" {
		t.Errorf("Heading1 -> %q, want H1", rm["Heading1"])
	}
	if rm["Body"] != "P" {
		t.Errorf("Body -> %q, want P", rm["Body"])
	}
	if _, ok := rm["Number"]; ok {
		t.Error("non-string value should not appear in role map")
	}
}

// ---------------------------------------------------------------------------
// test_build_struct_tree_from_elements_empty
// ---------------------------------------------------------------------------

func TestBuildStructTreeFromElementsEmpty(t *testing.T) {
	tree := buildStructTreeFromElements(nil)
	if tree != nil {
		t.Error("expected nil for empty children")
	}
}

// ---------------------------------------------------------------------------
// test_build_struct_tree_from_elements_non_empty
// ---------------------------------------------------------------------------

func TestBuildStructTreeFromElementsNonEmpty(t *testing.T) {
	children := []StructElement{
		{Role: RoleDocument},
	}
	tree := buildStructTreeFromElements(children)
	if tree == nil {
		t.Fatal("expected non-nil tree")
	}
	if len(tree.Children) != 1 {
		t.Errorf("expected 1 child, got %d", len(tree.Children))
	}
}

// ---------------------------------------------------------------------------
// test_is_known_role
// ---------------------------------------------------------------------------

func TestIsKnownRole(t *testing.T) {
	if !isKnownRole(RoleH1) {
		t.Error("H1 should be known")
	}
	if !isKnownRole(RoleDocument) {
		t.Error("Document should be known")
	}
	if isKnownRole(StructRole("CustomTag")) {
		t.Error("CustomTag should not be known")
	}
}

// ---------------------------------------------------------------------------
// test_is_other_role
// ---------------------------------------------------------------------------

func TestIsOtherRole(t *testing.T) {
	if isOtherRole(RoleH1) {
		t.Error("H1 should not be Other")
	}
	if !isOtherRole(StructRole("Foo")) {
		t.Error("Foo should be Other")
	}
}

// ---------------------------------------------------------------------------
// test_trim_pdf_name
// ---------------------------------------------------------------------------

func TestTrimPDFName(t *testing.T) {
	if got := trimPDFName("/Code"); got != "Code" {
		t.Errorf("trimPDFName(/Code) = %q, want Code", got)
	}
	if got := trimPDFName("Code"); got != "Code" {
		t.Errorf("trimPDFName(Code) = %q, want Code", got)
	}
}

// ---------------------------------------------------------------------------
// test_all_known_roles_roundtrip
// ---------------------------------------------------------------------------

func TestAllKnownRolesRoundtrip(t *testing.T) {
	// Every constant in knownRoles should roundtrip through parseStructRole.
	for name, role := range knownRoles {
		got := parseStructRole(name)
		if got != role {
			t.Errorf("parseStructRole(%q) = %q, want %q", name, got, role)
		}
	}
}

// ---------------------------------------------------------------------------
// test_mcid_to_roles_missing_page
// ---------------------------------------------------------------------------

func TestMCIDToRolesMissingPage(t *testing.T) {
	unknownPageID := ObjectID{Num: 99, Gen: 0}
	pageIDs := map[uint32]ObjectID{
		// Page ID 99 is NOT in the map.
	}

	tree := StructTree{
		Children: []StructElement{
			{
				Role: RoleH1,
				ContentRefs: []MarkedContentRef{
					{MCID: 0, PageID: &unknownPageID},
				},
			},
		},
	}

	roles := tree.MCIDToRoles(pageIDs)
	if len(roles) != 0 {
		t.Errorf("expected empty roles for unknown page, got %d entries", len(roles))
	}
}

// ---------------------------------------------------------------------------
// test_mcid_to_roles_nil_page_id
// ---------------------------------------------------------------------------

func TestMCIDToRolesNilPageID(t *testing.T) {
	pageIDs := map[uint32]ObjectID{
		1: {Num: 5, Gen: 0},
	}

	tree := StructTree{
		Children: []StructElement{
			{
				Role: RoleP,
				ContentRefs: []MarkedContentRef{
					{MCID: 0, PageID: nil},
				},
			},
		},
	}

	roles := tree.MCIDToRoles(pageIDs)
	if len(roles) != 0 {
		t.Errorf("expected empty roles for nil page ID, got %d entries", len(roles))
	}
}

// ---------------------------------------------------------------------------
// test_flat_struct_element_child_count
// ---------------------------------------------------------------------------

func TestFlatStructElementChildCount(t *testing.T) {
	tree := StructTree{
		Children: []StructElement{
			{
				Role: RoleDocument,
				Children: []StructElement{
					{Role: RoleH1},
					{Role: RoleP},
					{Role: RoleP},
				},
			},
		},
	}

	flat := tree.Flatten()
	if flat[0].ChildCount != 3 {
		t.Errorf("Document child_count = %d, want 3", flat[0].ChildCount)
	}
	if flat[1].ChildCount != 0 {
		t.Errorf("H1 child_count = %d, want 0", flat[1].ChildCount)
	}
}
