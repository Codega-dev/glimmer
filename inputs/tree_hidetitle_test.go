package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// hideTitleTree builds a two-column table whose Kind column hides its
// header word but keeps its title and value icons.
func hideTitleTree() *Tree {
	tt := NewTable("hidetitle")
	tt.SetColumns([]TreeColumn{
		{Title: "Name", Sizing: ColumnFixed, Width: 120},
		{Title: "Kind", Sizing: ColumnFixed, Width: 120, HideTitle: true, ValueIcons: []ValueIcon{
			{Value: "page", Icon: theme.IconFile},
			{Value: "widget", Icon: "widgets"},
		}},
	})
	tt.HideRoot = true
	tt.SetSource(&SliceSource[Row]{
		Items: []Row{
			{Key: "a", Label: "a", Texts: []string{"a", "page"}},
			{Key: "b", Label: "b", Texts: []string{"b", "widget"}},
		},
		Key: func(r Row) RowKey { return r.Key },
		Row: func(r Row) Row { return r },
	})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 200})
	return tt
}

// TestTree_HideTitleStaysFilterable pins why HideTitle exists instead of an
// empty Title: the column keeps its name in FilterableColumns (an untitled
// column is skipped there) and in the filter bar's Add filter picker, which
// is built from the same list.
func TestTree_HideTitleStaysFilterable(t *testing.T) {
	tt := hideTitleTree()
	found := false
	for _, fc := range tt.FilterableColumns() {
		if fc.Index == 1 && fc.Title == "Kind" {
			found = true
		}
	}
	if !found {
		t.Errorf("FilterableColumns = %+v, want the hidden-title Kind column under its title", tt.FilterableColumns())
	}

	p := newFilterPanel("p", tt, -1, func() {})
	if p.ruleEditor == nil {
		t.Fatal("add mode should build the editor immediately")
	}
	cbs := ruleEditorCombos(p.ruleEditor)
	if len(cbs) == 0 {
		t.Fatal("add-mode leaf should offer a field picker")
	}
	listed := false
	for _, o := range cbs[0].Options() {
		if o == "Kind" {
			listed = true
		}
	}
	if !listed {
		t.Errorf("Add filter picker options = %v, want it to list Kind", cbs[0].Options())
	}
}

// TestTree_HideTitleHasNoSortTarget pins that a hidden title offers no sort
// affordance: an empty hit rect, so a header click never toggles sort.
func TestTree_HideTitleHasNoSortTarget(t *testing.T) {
	tt := hideTitleTree()
	if got := tt.sortHitRect(1); !got.IsEmpty() {
		t.Errorf("sortHitRect on a hidden-title column = %+v, want empty", got)
	}
	if got := tt.sortHitRect(0); got.IsEmpty() {
		t.Error("sortHitRect on the titled column must stay non-empty")
	}
}

// TestTree_HideTitleBlocksRename pins that neither a header double-click
// nor a direct BeginColumnRename starts a rename on a hidden title.
func TestTree_HideTitleBlocksRename(t *testing.T) {
	tt := hideTitleTree()
	tt.SubscribeDesignerColumnRename(func(DesignerColumnRenameEvent) {})

	tt.BeginColumnRename(1)
	if tt.IsEditingColumn(1) {
		t.Error("BeginColumnRename on a hidden-title column must do nothing")
	}

	widths := tt.columnWidths()
	x := tt.columnLeftW(widths, 1) + widths[1]/2
	tt.OnDoubleClick(&core.MouseEvent{
		Button: core.MouseButtonLeft,
		Pos:    render.Point{X: x, Y: tt.Bounds().Y + tt.headerH()/2},
	})
	if tt.IsEditingColumn(1) {
		t.Error("header double-click on a hidden-title column must not start a rename")
	}
}

// TestTree_HideTitlePaintsNoTitle pins that the header draws a blank cell
// for the column — even when the Tree is sorted by it from code — by
// drawing with fixed column widths and requiring pixel-identity with the
// same tree carrying an empty Title (whose header paints nothing either).
func TestTree_HideTitlePaintsNoTitle(t *testing.T) {
	draw := func(hide bool) *canvas.CPUSurface {
		tt := NewTable("hidepaint")
		kind := TreeColumn{Title: "Kind", Sizing: ColumnFixed, Width: 200, HideTitle: hide, ValueIcons: []ValueIcon{
			{Value: "page", Icon: theme.IconFile},
		}}
		if !hide {
			kind.Title = ""
		}
		tt.SetColumns([]TreeColumn{
			{Title: "Name", Sizing: ColumnFixed, Width: 200},
			kind,
		})
		tt.HideRoot = true
		tt.SetSource(&SliceSource[Row]{
			Items: []Row{{Key: "a", Label: "a", Texts: []string{"a", "page"}}},
			Key:   func(r Row) RowKey { return r.Key },
			Row:   func(r Row) Row { return r },
		})
		// Sort by the icon column from code: the header must still paint
		// no title and no caret for it.
		tt.SortColumn = 1
		tt.SortDir = SortAsc
		tt.Refresh()
		tt.Layout(render.Rect{X: 0, Y: 0, W: 460, H: 200})
		s := canvas.NewCPUSurface(460, 200)
		tt.Draw(s)
		return s
	}
	hidden, untitled := draw(true), draw(false)
	a, b := hidden.Image(), untitled.Image()
	if ab, bb := a.Bounds(), b.Bounds(); ab != bb {
		t.Fatalf("surface bounds differ: %v vs %v", ab, bb)
	}
	for y := 0; y < 200; y++ {
		for x := 0; x < 460; x++ {
			if ca, cb := a.RGBAAt(x, y), b.RGBAAt(x, y); ca != cb {
				t.Fatalf("pixel (%d,%d) differs: hidden-title %v vs empty-title %v — the header paints a title", x, y, ca, cb)
			}
		}
	}
}

// TestTree_HideTitleNarrowsTheFloor pins that a hidden title counts no
// title text and no sort-caret slot toward the column's floor, so an icon
// column can shrink to its icons (padding and the affordance reserve stay).
func TestTree_HideTitleNarrowsTheFloor(t *testing.T) {
	tt := hideTitleTree()
	hidden := tt.headerMinWidth(1)
	tt.columns[1].HideTitle = false
	shown := tt.headerMinWidth(1)
	if hidden >= shown {
		t.Errorf("hidden-title floor = %d, want narrower than the titled floor %d", hidden, shown)
	}
	want := render.MeasureUITextWidth("Kind") + chevronIconSize()
	if shown-hidden != want {
		t.Errorf("floor shrank by %d, want title %d + caret slot %d", shown-hidden, render.MeasureUITextWidth("Kind"), chevronIconSize())
	}
}

// TestTree_ShownTitleBehavesAsBefore pins that HideTitle false changes
// nothing: the floor and the sort target match a column built without the
// field, and the sort caret still paints when the column drives the sort.
func TestTree_ShownTitleBehavesAsBefore(t *testing.T) {
	tt := hideTitleTree()
	tt.columns[1].HideTitle = false
	plain := hideTitleTree()
	plain.columns[1].HideTitle = false
	if a, b := tt.headerMinWidth(1), plain.headerMinWidth(1); a != b {
		t.Errorf("headerMinWidth with HideTitle false = %d, want %d (field absent)", a, b)
	}
	if a, b := tt.sortHitRect(1), plain.sortHitRect(1); a != b {
		t.Errorf("sortHitRect with HideTitle false = %+v, want %+v (field absent)", a, b)
	}
	if tt.sortHitRect(1).IsEmpty() {
		t.Error("sortHitRect with HideTitle false must stay non-empty")
	}
}

// valueIconColorTheme installs a theme with unmistakable primary, success
// and error inks over a white surface, so a drawn icon's tint reads back
// as the token it came from.
func valueIconColorTheme(t *testing.T) (primary, success, errCol, ink color.RGBA) {
	t.Helper()
	primary = color.RGBA{R: 0x00, G: 0xc0, B: 0x00, A: 0xff}
	success = color.RGBA{R: 0x00, G: 0x00, B: 0xf0, A: 0xff}
	errCol = color.RGBA{R: 0xf0, G: 0x00, B: 0x00, A: 0xff}
	ink = color.RGBA{A: 0xff}
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{
		Tokens: theme.Tokens{
			Primary:     primary,
			Success:     success,
			Error:       errCol,
			OnSurface:   ink,
			Surface:     color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
			SpacingBase: 4,
		},
		Icons: material.Set,
	})
	t.Cleanup(func() { theme.SetTheme(prev) })
	return primary, success, errCol, ink
}

// valueIconColorTree builds a single icon column whose entries carry token
// colours, plus one uncoloured entry for the zero-colour path.
func valueIconColorTree() *Tree {
	tt := NewTree("vicolor")
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.SetColumns([]TreeColumn{
		{Title: "Name", Field: "name", Sizing: ColumnFixed, Width: 100},
		{Title: "Kind", Field: "kind", Sizing: ColumnFixed, Width: 120, ValueIcons: []ValueIcon{
			{Value: "page", Icon: theme.IconFile, Color: theme.TokenColor(theme.ColorPrimary)},
			{Value: "widget", Icon: "widgets", Color: theme.TokenColor(theme.ColorSuccess)},
			{Value: "card", Icon: "label"},
		}},
	})
	tt.SetSource(&SliceSource[Row]{
		Items: []Row{
			{Key: "a", Label: "a", Record: map[string]any{"name": "a", "kind": "page"}},
			{Key: "b", Label: "b", Record: map[string]any{"name": "b", "kind": "widget"}},
			{Key: "c", Label: "c", Record: map[string]any{"name": "c", "kind": "card"}},
		},
		Key: func(r Row) RowKey { return r.Key },
		Row: func(r Row) Row { return r },
	})
	tt.Refresh()
	tt.SetBounds(render.Rect{X: 0, Y: 0, W: 260, H: 200})
	tt.Layout(tt.Bounds())
	return tt
}

// iconCellOf returns the icon Label for the row whose kind is kind.
func iconCellOf(t *testing.T, tt *Tree, kind string) *Label {
	t.Helper()
	for _, n := range tt.VisibleNodes() {
		if tt.cellDisplayText(n, 1) != kind {
			continue
		}
		lbl, ok := tt.cellFor(n, 1).(*Label)
		if !ok {
			t.Fatalf("kind %q cell = %T, want icon *Label", kind, tt.cellFor(n, 1))
		}
		return lbl
	}
	t.Fatalf("no row with kind %q", kind)
	return nil
}

// domCount counts opaque pixels on s whose dominant channel is dom ("r",
// "g" or "b") with the other two channels low — the tinted-icon ink.
func domCount(s *canvas.CPUSurface, dom string) int {
	n := 0
	img := s.Image()
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if c.A < 0x80 {
				continue
			}
			switch dom {
			case "g":
				if c.G > 0x80 && c.R < 0x60 && c.B < 0x60 {
					n++
				}
			case "b":
				if c.B > 0x80 && c.R < 0x60 && c.G < 0x60 {
					n++
				}
			case "r":
				if c.R > 0x80 && c.G < 0x60 && c.B < 0x60 {
					n++
				}
			}
		}
	}
	return n
}

// drawLabel draws l alone and returns the surface.
func drawLabel(l *Label) *canvas.CPUSurface {
	l.Layout(render.Rect{X: 0, Y: 0, W: 64, H: 40})
	s := canvas.NewCPUSurface(64, 40)
	l.Draw(s)
	return s
}

// TestTree_ValueIconColorFollowsToken pins that a token colour tints the
// icon cell: the Label carries the entry's Color and resolves to the token.
func TestTree_ValueIconColorFollowsToken(t *testing.T) {
	primary, _, _, _ := valueIconColorTheme(t)
	tt := valueIconColorTree()
	lbl := iconCellOf(t, tt, "page")
	if lbl.TextColor.IsZero() {
		t.Fatal("coloured entry left the icon Label's TextColor zero")
	}
	if lbl.TextColor != theme.TokenColor(theme.ColorPrimary) {
		t.Errorf("icon TextColor = %+v, want the Primary token", lbl.TextColor)
	}
	if got := lbl.ResolvedTextColor(); got != primary {
		t.Errorf("icon resolved colour = %v, want Primary %v", got, primary)
	}
	if got := domCount(drawLabel(lbl), "g"); got == 0 {
		t.Error("drawn icon has no Primary-green ink — the token colour did not reach the pixels")
	}
}

// TestTree_ValueIconColorFollowsThemeSwitch pins that the token resolves at
// draw time: switching the theme and drawing again (no rebuild) recolours
// the same icon cell.
func TestTree_ValueIconColorFollowsThemeSwitch(t *testing.T) {
	valueIconColorTheme(t)
	tt := valueIconColorTree()
	lbl := iconCellOf(t, tt, "page")
	before := drawLabel(lbl)
	if got := domCount(before, "g"); got == 0 {
		t.Fatal("no Primary-green ink before the switch; cannot prove it follows")
	}

	reblue := color.RGBA{R: 0x00, G: 0x00, B: 0xf0, A: 0xff}
	prev := theme.Active()
	next := *prev
	next.Tokens.Primary = reblue
	theme.SetTheme(&next)
	t.Cleanup(func() { theme.SetTheme(prev) })

	if got := lbl.ResolvedTextColor(); got != reblue {
		t.Errorf("after the switch the icon resolves to %v, want the new Primary %v", got, reblue)
	}
	// The draw cache is keyed on repaint, which the framework drives on a
	// theme change — repaint once, as a live tree would be, then read ink.
	lbl.Repaint()
	after := drawLabel(lbl)
	if got := domCount(after, "b"); got == 0 {
		t.Error("after the switch the drawn icon has no blue ink — the colour was frozen, not drawn from the token")
	}
	if got := domCount(after, "g"); got != 0 {
		t.Errorf("after the switch the drawn icon still has %d green pixels — stale theme", got)
	}
}

// TestTree_ValueIconZeroColorKeepsTextTone pins that a zero Color keeps
// exactly today's path: the Tree's text tone copied into the explicit Style,
// TextColor untouched, drawing in the column's text tone.
func TestTree_ValueIconZeroColorKeepsTextTone(t *testing.T) {
	_, _, _, ink := valueIconColorTheme(t)
	tt := valueIconColorTree()
	lbl := iconCellOf(t, tt, "card")
	if !lbl.TextColor.IsZero() {
		t.Errorf("zero-colour entry set TextColor = %+v, want zero", lbl.TextColor)
	}
	st := tt.themedStyle()
	if st == nil || st.TextColor == nil {
		t.Fatal("tree has no text tone to copy")
	}
	if lbl.Style() == nil || lbl.Style().TextColor == nil {
		t.Fatal("zero-colour icon cell lost the copied text tone")
	}
	if *lbl.Style().TextColor != *st.TextColor {
		t.Errorf("icon Style text = %v, want the tree's text tone %v", *lbl.Style().TextColor, *st.TextColor)
	}
	if got := lbl.ResolvedTextColor(); got != ink {
		t.Errorf("zero-colour icon resolves to %v, want the text tone %v", got, ink)
	}
	if got := domCount(drawLabel(lbl), "g"); got != 0 {
		t.Errorf("zero-colour icon picked up %d tinted pixels, want the untinted text tone", got)
	}
}

// TestTree_ValueIconColorSurvivesSelection pins that selecting (and
// hovering) the row keeps the token colour on the icon.
func TestTree_ValueIconColorSurvivesSelection(t *testing.T) {
	primary, success, _, _ := valueIconColorTheme(t)
	tt := valueIconColorTree()
	var pageNode *TreeNode
	for _, n := range tt.VisibleNodes() {
		if tt.cellDisplayText(n, 1) == "page" {
			pageNode = n
		}
	}
	if pageNode == nil {
		t.Fatal("no page row")
	}
	tt.Selection = SelectionSingle
	tt.Select(pageNode)
	tt.hot = pageNode
	tt.Refresh()
	tt.Layout(tt.Bounds())
	s := canvas.NewCPUSurface(260, 200)
	tt.Draw(s)

	lbl := iconCellOf(t, tt, "page")
	if lbl.TextColor != theme.TokenColor(theme.ColorPrimary) {
		t.Errorf("after select the icon TextColor = %+v, want the Primary token", lbl.TextColor)
	}
	if got := lbl.ResolvedTextColor(); got != primary {
		t.Errorf("after select the icon resolves to %v, want Primary %v", got, primary)
	}
	widget := iconCellOf(t, tt, "widget")
	if got := widget.ResolvedTextColor(); got != success {
		t.Errorf("after select the widget icon resolves to %v, want Success %v", got, success)
	}
}
