package inputs

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func chromeTheme(t *testing.T, tk theme.Tokens) {
	t.Helper()
	if tk.SpacingBase == 0 {
		tk.SpacingBase = 4
	}
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: tk})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

func chromeTree() *Tree {
	tt := NewTree("cc")
	tt.SetColumns([]TreeColumn{{Title: "A"}, {Title: "B"}})
	tt.SuppressHierarchy = true
	tt.HideRoot = true
	tt.RowSeparator = RowNone
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "r0", Label: "r0", Texts: []string{"r0", "1"}}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)

	tt.Layout(render.Rect{X: 10, Y: 10, W: 300, H: 120})
	return tt
}

func TestTree_CellChromeRectMatchesColumnRectWhenFlush(t *testing.T) {
	gridTheme(t)
	tt := chromeTree()
	node := tt.visible[0]
	got := tt.cellChromeRect(node, 1, 0)
	want := tt.columnRectInRow(1, 0)
	if got != want {
		t.Errorf("flush chrome = %v, want column rect %v", got, want)
	}
}

func TestTree_CellChromeRectInsetsGap(t *testing.T) {
	chromeTheme(t, theme.Tokens{})
	tt := chromeTree()
	tt.CellGap = 2
	node := tt.visible[0]
	base := tt.columnRectInRow(1, 0)
	got := tt.cellChromeRect(node, 1, 0)
	want := render.Rect{X: base.X + 4, Y: base.Y + 4, W: base.W - 8, H: base.H - 8}
	if got != want {
		t.Errorf("gapped chrome = %v, want %v", got, want)
	}
}

func TestTree_CellGlyphForPrefixesDefaultCell(t *testing.T) {
	gridTheme(t)
	tt := chromeTree()
	tt.CellGlyphFor = func(n *TreeNode, col int) string {
		if col == 0 {
			return ""
		}
		if tt.cellDisplayText(n, col) == "" {
			return "∅"
		}
		return "▼"
	}
	node := tt.visible[0]
	if lbl, ok := tt.defaultCellFor(node, 1).(*Label); !ok || lbl.Text != "▼ 1" {
		t.Errorf("populated cell = %v, want label %q", lbl, "▼ 1")
	}
	empty := &TreeNode{Label: "e", Texts: []string{"e", ""}}
	if lbl, ok := tt.defaultCellFor(empty, 1).(*Label); !ok || lbl.Text != "∅" {
		t.Errorf("empty cell = %v, want label %q", lbl, "∅")
	}
	if lbl, ok := tt.defaultCellFor(node, 0).(*Label); !ok || lbl.Text != "r0" {
		t.Errorf("unhooked column = %v, want label %q", lbl, "r0")
	}

	tt2 := NewTree("cc2")
	tt2.SetColumns([]TreeColumn{{Title: "A"}, {Title: "B"}})
	tt2.SuppressHierarchy = true
	tt2.HideRoot = true
	tt2.CellGlyphFor = tt.CellGlyphFor
	tt2.CellFor = func(n *TreeNode, col int) core.Widget {
		return NewLabel("custom", "custom")
	}
	tt2Src := &SliceSource[Row]{Items: []Row{Row{Key: "r0", Label: "r0", Texts: []string{"r0", "1"}}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt2.SetSource(tt2Src)

	tt2.Layout(render.Rect{X: 10, Y: 10, W: 300, H: 120})
	node2 := tt2.visible[0]
	if lbl, ok := tt2.cellFor(node2, 1).(*Label); !ok || lbl.Text != "custom" {
		t.Errorf("authored cell = %v, want label %q", lbl, "custom")
	}
}

func TestTree_CellStyleForFillPaintsBehindCell(t *testing.T) {
	white := color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	ink := color.RGBA{R: 0xd0, G: 0x20, B: 0x20, A: 0xff}
	chromeTheme(t, theme.Tokens{Surface: white, Outline: white})
	tt := chromeTree()
	tt.CellBorder = CellBorderSolid
	tt.CellStyleFor = func(n *TreeNode, col int) TreeCellStyle {
		if col == 1 {
			return TreeCellStyle{Fill: ink}
		}
		return TreeCellStyle{}
	}
	node := tt.visible[0]
	cr := tt.cellChromeRect(node, 1, 0)

	s := canvas.NewCPUSurface(320, 140)
	s.FillRect(image.Rect(0, 0, 320, 140), white)
	tt.Draw(s)

	got := s.Image().RGBAAt(cr.X+cr.W/2, cr.Y+cr.H/2)
	if got != ink {
		t.Errorf("chip interior = %#v, want opaque hook fill %#v", got, ink)
	}

	plain := tt.cellChromeRect(node, 0, 0)
	gotPlain := s.Image().RGBAAt(plain.X+plain.W/2, plain.Y+plain.H/2)
	if gotPlain != white {
		t.Errorf("unformatted chip interior = %#v, want surface %v", gotPlain, white)
	}
}

func TestTree_CellStyleNoBorderSkipsRing(t *testing.T) {
	white := color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	ring := color.RGBA{R: 0x60, G: 0x60, B: 0x60, A: 0xff}
	fill := color.RGBA{R: 0xd0, G: 0x20, B: 0x20, A: 0xff}
	chromeTheme(t, theme.Tokens{Surface: white, Outline: ring})
	tt := chromeTree()
	tt.CellBorder = CellBorderSolid
	tt.CellStyleFor = func(n *TreeNode, col int) TreeCellStyle {
		if col == 1 {
			return TreeCellStyle{Fill: fill, NoBorder: true}
		}
		return TreeCellStyle{}
	}
	node := tt.visible[0]
	cr := tt.cellChromeRect(node, 1, 0)

	s := canvas.NewCPUSurface(320, 140)
	s.FillRect(image.Rect(0, 0, 320, 140), white)
	tt.Draw(s)

	if got := s.Image().RGBAAt(cr.X+cr.W/2, cr.Y+cr.H/2); got != fill {
		t.Errorf("chip interior = %#v, want hook fill %#v (NoBorder keeps the fill)", got, fill)
	}
	if got := s.Image().RGBAAt(cr.X+cr.W/2, cr.Y); got != fill {
		t.Errorf("chip top edge = %#v, want fill %#v (NoBorder skips the %v ring)", got, fill, ring)
	}
}

func TestTree_FramelessSkipsOuterFrame(t *testing.T) {
	white := color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	frame := color.RGBA{R: 0x60, G: 0x60, B: 0x60, A: 0xff}
	chromeTheme(t, theme.Tokens{Surface: white, Outline: frame})

	framed := chromeTree()
	s1 := canvas.NewCPUSurface(320, 140)
	s1.FillRect(image.Rect(0, 0, 320, 140), white)
	framed.Draw(s1)
	atFrame := s1.Image().RGBAAt(10, 10)
	if atFrame != frame {
		t.Errorf("framed corner = %#v, want border %v", atFrame, frame)
	}

	flat := chromeTree()
	flat.Frameless = true
	s2 := canvas.NewCPUSurface(320, 140)
	s2.FillRect(image.Rect(0, 0, 320, 140), white)
	flat.Draw(s2)
	if got := s2.Image().RGBAAt(10, 10); got != white {
		t.Errorf("frameless corner = %#v, want background %v", got, white)
	}
}

func TestTree_SuppressHeaderRuleSkipsRule(t *testing.T) {
	white := color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	rule := color.RGBA{R: 0x80, G: 0x80, B: 0x80, A: 0xff}
	chromeTheme(t, theme.Tokens{Surface: white, Outline: white, OutlineVariant: rule})

	ruled := chromeTree()
	ruled.FlatHeader = true
	s1 := canvas.NewCPUSurface(320, 140)
	s1.FillRect(image.Rect(0, 0, 320, 140), white)
	ruled.Draw(s1)
	y := ruled.bodyTop() - 1
	if got := s1.Image().RGBAAt(160, y); got != rule {
		t.Errorf("header rule pixel = %#v, want rule %v", got, rule)
	}

	clean := chromeTree()
	clean.FlatHeader = true
	clean.SuppressHeaderRule = true
	s2 := canvas.NewCPUSurface(320, 140)
	s2.FillRect(image.Rect(0, 0, 320, 140), white)
	clean.Draw(s2)
	if got := s2.Image().RGBAAt(160, y); got != white {
		t.Errorf("suppressed rule pixel = %#v, want surface %v", got, white)
	}
}

// TestTreeDescendantCellRulesApplyToSelf pins the virtual-kind path:
// rules naming the TreeCell kind resolve through the Tree's own kind
// specs and land on the Tree itself (cells are paint, not widgets, so
// no instance walk could reach them).
func TestTreeDescendantCellRulesApplyToSelf(t *testing.T) {
	chromeTheme(t, theme.Tokens{SpacingBase: 4})
	tt := NewTree("dc")
	tt.SetDescendantRules([]catalog.DescendantRule{
		{Role: "cell", Base: "TreeCell", Overrides: []catalog.FieldOverride{
			{Field: "CellBorder", Value: CellBorderDashed},
			{Field: "CellGap", Value: 2},
		}},
	})
	if tt.CellBorder != CellBorderDashed {
		t.Errorf("CellBorder = %v, want Dashed", tt.CellBorder)
	}
	if tt.CellGap != 2 {
		t.Errorf("CellGap = %d, want 2", tt.CellGap)
	}
}

// TestTreeCellKindResolves pins the kind declaration the hook reads:
// TreeCell belongs to Tree with the three cell-chrome specs.
func TestTreeCellKindResolves(t *testing.T) {
	specs, ok := catalog.ChildKindSpecs("Tree", "TreeCell")
	if !ok {
		t.Fatal("TreeCell kind missing on Tree")
	}
	names := map[string]bool{}
	for _, f := range specs {
		names[f.Name] = true
	}
	for _, want := range []string{"CellBorder", "CellBorderColor", "CellGap"} {
		if !names[want] {
			t.Errorf("TreeCell specs omit %q", want)
		}
	}
}
