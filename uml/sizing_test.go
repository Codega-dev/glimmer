package uml_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func ensureTheme() {
	if theme.Active() == nil || theme.Active().Tokens.Space(1) == 0 {
		theme.SetTheme(themes.Light())
	}
}

func measureW(w core.Widget) int {
	return w.Measure(render.Constraints{MaxW: 4096, MaxH: 4096}).W
}

func TestSizeL1_TextInputBare_Empty(t *testing.T) {
	ensureTheme()
	in := inputs.NewTextInput("l1-empty")
	in.SetVariant(theme.TextInputBare)
	in.SetText("")
	w := measureW(in)
	t.Logf("L1 Bare empty TextInput.Measure().W = %d", w)
	if w > 40 {
		t.Errorf("Bare empty TextInput should measure <=40 (just padding); got %d "+
			"— textInputDefaultWidth=220 fallback is firing for Bare", w)
	}
}

func TestSizeL1_TextInputBare_ShortText(t *testing.T) {
	ensureTheme()
	in := inputs.NewTextInput("l1-short")
	in.SetVariant(theme.TextInputBare)
	in.SetText("email")
	textW := render.MeasureUITextWidth("email")
	w := measureW(in)
	t.Logf("L1 Bare \"email\" TextInput.Measure().W = %d (text-only=%d)", w, textW)
	if w > textW+40 {
		t.Errorf("Bare \"email\" should measure ~textW+pad; got %d, textW=%d", w, textW)
	}
}

func TestSizeL1_TextInputOutlined_KeepsDefault(t *testing.T) {
	ensureTheme()
	in := inputs.NewTextInput("l1-outlined")
	in.SetVariant(theme.TextInputOutlined)
	in.SetText("")
	w := measureW(in)
	t.Logf("L1 Outlined empty TextInput.Measure().W = %d", w)
	if w < 200 {
		t.Errorf("Outlined empty should keep ~220 default; got %d", w)
	}
}

func buildBareCellTree(text string) *inputs.Tree {
	tree := inputs.NewTree("l2")
	tree.SetColumns([]inputs.TreeColumn{
		{Title: "Name", Sizing: inputs.ColumnContent, MinWidth: 0},
	})
	tree.SuppressHierarchy = true
	tree.HideRoot = true
	tree.CellPad = theme.Active().Tokens.Space(1)
	tree.CellFor = func(n *inputs.TreeNode, col int) core.Widget {
		in := inputs.NewTextInput("cell")
		in.SetVariant(theme.TextInputBare)
		in.SetText(text)
		return in
	}
	treeSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{inputs.Row{Key: "row", Label: "row"}}, Key: func(r inputs.Row) inputs.RowKey {
		return r.Key
	}, Row: func(r inputs.Row) inputs.Row {
		return r
	}}
	tree.SetSource(treeSrc)
	tree.Refresh()
	return tree
}

func TestSizeL2_Tree_Content_Empty(t *testing.T) {
	ensureTheme()
	tree := buildBareCellTree("")
	w := measureW(tree)
	t.Logf("L2 Tree Content empty .Measure().W = %d", w)
	if w > 120 {
		t.Errorf("Tree with one Content column of empty cells should measure ~header; got %d", w)
	}
}

func TestSizeL2_Tree_Content_Short(t *testing.T) {
	ensureTheme()
	tree := buildBareCellTree("email")
	w := measureW(tree)
	t.Logf("L2 Tree Content \"email\" .Measure().W = %d", w)
	if w > 160 {
		t.Errorf("Tree with one Content column of \"email\" should be ~80–120; got %d", w)
	}
}

func TestSizeL2_Tree_Content_Long(t *testing.T) {
	ensureTheme()
	tree := buildBareCellTree("authentication_token_value_string")
	w := measureW(tree)
	t.Logf("L2 Tree Content long-text .Measure().W = %d", w)

	if w <= 100 {
		t.Errorf("Tree with long-text Content cell should grow past header; got %d", w)
	}
}

func TestSizeL3_Tree_ColumnWidths_Content_PinsNatural(t *testing.T) {
	ensureTheme()
	tree := buildBareCellTree("")

	tree.Layout(render.Rect{X: 0, Y: 0, W: 1000, H: 200})

	widths := tree.ColumnWidths()
	t.Logf("L3 Tree columnWidths at W=1000: %v", widths)
	if len(widths) != 1 {
		t.Fatalf("expected 1 column, got %d", len(widths))
	}
	if widths[0] > 120 {
		t.Errorf("Content column with empty cells should stay small after Layout; got %d", widths[0])
	}
}

func TestSizeL3_Tree_ColumnWidths_MultiContent_PerColumn(t *testing.T) {
	ensureTheme()
	tree := inputs.NewTree("l3-multi")
	tree.SetColumns([]inputs.TreeColumn{
		{Title: "Name", Sizing: inputs.ColumnContent, MinWidth: 64},
		{Title: "Type", Sizing: inputs.ColumnContent, MinWidth: 64},
		{Title: "Default", Sizing: inputs.ColumnContent, MinWidth: 64},
	})
	tree.SuppressHierarchy = true
	tree.HideRoot = true
	tree.CellPad = theme.Active().Tokens.Space(1)
	cellTexts := map[int]string{0: "authentication_token", 1: "string", 2: ""}
	tree.CellFor = func(n *inputs.TreeNode, col int) core.Widget {
		in := inputs.NewTextInput("c")
		in.SetVariant(theme.TextInputBare)
		in.SetText(cellTexts[col])
		return in
	}
	treeSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{inputs.Row{Key: "row", Label: "row"}}, Key: func(r inputs.Row) inputs.RowKey {
		return r.Key
	}, Row: func(r inputs.Row) inputs.Row {
		return r
	}}
	tree.SetSource(treeSrc)
	tree.Refresh()
	tree.Layout(render.Rect{X: 0, Y: 0, W: 1200, H: 200})
	widths := tree.ColumnWidths()
	t.Logf("L3 multi-Content columnWidths at W=1200: %v", widths)
	if len(widths) != 3 {
		t.Fatalf("expected 3 columns, got %d", len(widths))
	}

	if widths[2] > 100 {
		t.Errorf("empty Default Content column should stay near MinWidth; got %d", widths[2])
	}

	if widths[0] <= widths[2] {
		t.Errorf("Name (long content) should be wider than empty Default; got Name=%d Default=%d",
			widths[0], widths[2])
	}
}
