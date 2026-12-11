package inputs

import (
	"image/color"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// polishPaintTokens installs a deterministic theme whose roles are all
// distinct, so paint assertions can tell washes, grips and text apart:
// Surface is the row background, OnSurface the text ink, Primary the drop
// slot, and OnSurfaceVariant a unique green reserved for the drag-handle
// glyphs (carets are suppressed, so nothing else paints it).
func polishPaintTokens(t *testing.T) theme.Tokens {
	t.Helper()
	tk := theme.Tokens{
		Surface:          color.RGBA{R: 0xe8, G: 0xe8, B: 0xe8, A: 0xff},
		OnSurface:        color.RGBA{R: 0x1d, G: 0x1b, B: 0x20, A: 0xff},
		Primary:          color.RGBA{R: 0x40, G: 0x40, B: 0xf0, A: 0xff},
		OnSurfaceVariant: color.RGBA{R: 0x00, G: 0xc8, B: 0x00, A: 0xff},
		Outline:          color.RGBA{R: 0x80, G: 0x80, B: 0x80, A: 0xff},
		OutlineVariant:   color.RGBA{R: 0xcc, G: 0xcc, B: 0xcc, A: 0xff},
		SurfaceHigh:      color.RGBA{R: 0xe8, G: 0xe8, B: 0xe8, A: 0xff},
	}
	chromeTheme(t, tk)
	return theme.Active().Tokens
}

// polishGapTree builds a source-backed tree that is NOT reorderable (a
// SliceSource is not a MoveSource) with a foreign-drop subscription, so a
// foreign drag still arms the inline gap.
func polishGapTree(t *testing.T, mode RowReorderMode) *Tree {
	t.Helper()
	tt := NewTree("pg")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.SuppressHeader = true
	tt.RowReorder = mode
	// Request the grips: they must stay hidden anyway, since a handle for a
	// drag that cannot be honoured is a dead control.
	tt.RowDragAlways = true
	tt.SetSource(&SliceSource[Row]{Items: []Row{
		{Key: "a", Label: "A"},
		{Key: "b", Label: "B"},
		{Key: "c", Label: "C"},
	}, Key: func(r Row) RowKey { return r.Key }, Row: func(r Row) Row { return r }})
	tt.AcceptedRowTypes = []string{"application/x-foo"}
	tt.SubscribeRowDrop(func(ev *RowDropEvent) { ev.Accepted = true })
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 600})
	return tt
}

// armForeignGap hovers a foreign payload over the top half of visible row 1,
// opening an inline gap before it.
func armForeignGap(t *testing.T, tt *Tree) render.Rect {
	t.Helper()
	p := render.Point{X: tt.Bounds().X + 40, Y: tt.bodyTop() + tt.rowYOf(1) + 2}
	ev := dragOverAt(tt, p, "application/x-foo", "payload")
	if !ev.Accept {
		t.Fatal("foreign drop not accepted")
	}
	if tt.dropGapRow != 1 {
		t.Fatalf("dropGapRow = %d, want 1 (insert before row 1)", tt.dropGapRow)
	}
	rect, ok := tt.dropGapSlotRect()
	if !ok {
		t.Fatal("no visible drop-gap slot rect for the armed gap")
	}
	return rect
}

func absDiffU8(a, b uint8) int {
	d := int(a) - int(b)
	if d < 0 {
		return -d
	}
	return d
}

// TestRowDropGap_PaintsSlotWhenTreeIsNotReorderable pins the split in
// drawRowReorderChrome: a foreign drop arms the inline gap even though the
// tree is not reorderable (RowReorderFlat over a non-MoveSource, and plain
// RowReorderOff), and the opened band paints the Primary slot — while the
// grip glyphs stay hidden behind the reorderable gate.
func TestRowDropGap_PaintsSlotWhenTreeIsNotReorderable(t *testing.T) {
	for _, mode := range []RowReorderMode{RowReorderFlat, RowReorderOff} {
		tok := polishPaintTokens(t)
		tt := polishGapTree(t, mode)
		rect := armForeignGap(t, tt)

		s := canvas.NewCPUSurface(tt.Bounds().W, tt.Bounds().H)
		tt.Draw(s)
		img := s.Image()

		cx, cy := rect.X+rect.W/2, rect.Y+rect.H/2
		got := img.RGBAAt(cx, cy)
		if got == tok.Surface {
			t.Errorf("mode %v: gap-band centre pixel == Surface — the armed gap paints no slot", mode)
		}
		movedR := absDiffU8(got.R, tok.Primary.R) < absDiffU8(tok.Surface.R, tok.Primary.R)
		movedB := absDiffU8(got.B, tok.Primary.B) < absDiffU8(tok.Surface.B, tok.Primary.B)
		if !movedR && !movedB {
			t.Errorf("mode %v: gap pixel %+v carries no Primary cast (Surface %+v, Primary %+v)", mode, got, tok.Surface, tok.Primary)
		}
		grips := 0
		for y := 0; y < img.Bounds().Dy(); y++ {
			for x := 0; x < img.Bounds().Dx(); x++ {
				if img.RGBAAt(x, y) == tok.OnSurfaceVariant {
					grips++
				}
			}
		}
		if grips != 0 {
			t.Errorf("mode %v: painted %d grip-glyph pixels on a non-reorderable tree, want none", mode, grips)
		}
	}
}

// TestRowDropGap_NoSlotAfterLeave pins that leaving closes the preview: the
// gap-band pixel returns to the unarmed surface colour.
func TestRowDropGap_NoSlotAfterLeave(t *testing.T) {
	polishPaintTokens(t)
	tt := polishGapTree(t, RowReorderFlat)
	rect := armForeignGap(t, tt)
	cx, cy := rect.X+rect.W/2, rect.Y+rect.H/2

	armed := canvas.NewCPUSurface(tt.Bounds().W, tt.Bounds().H)
	tt.Draw(armed)
	slotPx := armed.Image().RGBAAt(cx, cy)

	tt.OnDragLeave(&core.DragEvent{PayloadType: "application/x-foo", Pos: render.Point{X: 40, Y: 0}})
	if tt.dropGapRow != -1 {
		t.Fatalf("leave did not close the gap: dropGapRow = %d", tt.dropGapRow)
	}
	// A tree that never saw the drag is the unarmed reference: same
	// geometry, deterministic paint.
	polishPaintTokens(t)
	plain := polishGapTree(t, RowReorderFlat)
	ps := canvas.NewCPUSurface(plain.Bounds().W, plain.Bounds().H)
	plain.Draw(ps)
	want := ps.Image().RGBAAt(cx, cy)
	if slotPx == want {
		t.Fatal("armed slot pixel already equals the unarmed surface — the slot paints nothing")
	}

	left := canvas.NewCPUSurface(tt.Bounds().W, tt.Bounds().H)
	tt.Draw(left)
	if got := left.Image().RGBAAt(cx, cy); got != want {
		t.Errorf("after leave gap pixel = %+v, want the unarmed surface %+v", got, want)
	}
}

// disabledPolishTree builds a flat three-row tree whose middle row is
// Disabled and carries an authored Button cell; the other columns render the
// Tree's own default Labels.
func disabledPolishTree(t *testing.T) (*Tree, *Button) {
	t.Helper()
	tt := NewTree("dis")
	tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "Info"}})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.SuppressHeader = true
	tt.RowSeparator = RowNone
	btn := NewButton("buy", "Buy")
	tt.SetRoot(&TreeNode{Expanded: true, Children: []*TreeNode{
		{Label: "Apple", Texts: []string{"", "red"}},
		{Label: "Banana", Disabled: true, Texts: []string{"", "yellow"}, Cells: []core.Widget{btn}},
		{Label: "Cherry", Texts: []string{"", "dark red"}},
	}})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 400})
	return tt, btn
}

func rowMidY(tt *Tree, row int) int {
	return tt.bodyTop() + tt.rowYOf(row) + tt.rowHOf(row)/2
}

func darkestLuma(t *testing.T, s *canvas.CPUSurface, r render.Rect) float64 {
	t.Helper()
	img := s.Image()
	min := 2.0
	for y := r.Y; y < r.Y+r.H; y++ {
		for x := r.X; x < r.X+r.W; x++ {
			c := img.RGBAAt(x, y)
			if l := render.Luma(c); l < min {
				min = l
			}
		}
	}
	if min > 1 {
		t.Fatalf("no pixels sampled in %+v", r)
	}
	return min
}

// TestDisabledRow_DimmedNotWashed pins the disabled treatment: no container
// wash over the row (its empty half matches an enabled row), the Tree's own
// default Label takes the disabled-content text colour, an authored Button
// cell is disabled, and the disabled text reads lighter than enabled text.
func TestDisabledRow_DimmedNotWashed(t *testing.T) {
	tok := polishPaintTokens(t)
	tt, btn := disabledPolishTree(t)
	dis, en := tt.visible[1], tt.visible[0]

	disBefore := tt.cellFor(dis, 1).(*Label).TextColor
	enBefore := tt.cellFor(en, 1).(*Label).TextColor

	s := canvas.NewCPUSurface(tt.Bounds().W, tt.Bounds().H)
	tt.Draw(s)
	img := s.Image()

	// No wash: a pixel in the row's empty right half matches the same
	// position on an enabled row.
	x := tt.Bounds().X + tt.Bounds().W - 10
	if got, want := img.RGBAAt(x, rowMidY(tt, 1)), img.RGBAAt(x, rowMidY(tt, 0)); got != want {
		t.Errorf("disabled row pixel %+v != enabled row pixel %+v — a wash is still painted", got, want)
	}

	// The Tree's own default Label dims to the disabled content emphasis;
	// an enabled row's label is untouched.
	disLbl := tt.cellFor(dis, 1).(*Label)
	if want := theme.ColorValueForColor(render.DisabledContent(tok.OnSurface)); disLbl.TextColor != want {
		t.Errorf("disabled label TextColor = %v, want %v", disLbl.TextColor, want)
	}
	if got := tt.cellFor(en, 1).(*Label).TextColor; got != enBefore {
		t.Errorf("enabled label TextColor changed by the paint: %v -> %v", enBefore, got)
	}
	if disBefore != enBefore {
		t.Errorf("precondition: label tones differ before paint (%v vs %v)", disBefore, enBefore)
	}

	// The authored Button cell dims itself through its own disabled state.
	if btn.Enabled {
		t.Error("authored Button cell in a disabled row is still enabled")
	}

	// The disabled text reads lighter than enabled text.
	disBox, enBox := disLbl.Bounds(), tt.cellFor(en, 1).(*Label).Bounds()
	if dl, el := darkestLuma(t, s, disBox), darkestLuma(t, s, enBox); dl <= el {
		t.Errorf("disabled darkest luma %v <= enabled %v — the text is not dimmed", dl, el)
	}
}

// TestSubheader_ColumnNeverNarrowerThanPaintedLabel pins both halves of the
// subheader fix: the column budgets the bold painted width (not the
// regular-weight cell), and a column still too narrow truncates the painted
// heading with an ellipsis instead of clipping mid-glyph.
func TestSubheader_ColumnNeverNarrowerThanPaintedLabel(t *testing.T) {
	polishPaintTokens(t)
	const label = "STONE FRUIT"

	tt := NewTree("sub")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.SuppressHeader = true
	tt.SetRoot(&TreeNode{Expanded: true, Children: []*TreeNode{
		{Label: label, IsSubheader: true},
	}})
	nat := tt.Measure(render.Constraints{MaxW: 2000, MaxH: 2000})
	tt.Layout(render.Rect{X: 0, Y: 0, W: nat.W, H: nat.H})
	if got, want := tt.columnWidths()[0], measureSubheaderText(label)+2*tt.cellPad(); got < want {
		t.Errorf("columnWidths()[0] = %d, want >= %d (bold %q + padding)", got, want, label)
	}

	// A fixed 60px column cannot fit the heading: the paint truncates it
	// with an ellipsis.
	tt2 := NewTree("sub60")
	tt2.SetColumns([]TreeColumn{{Title: "Name", Sizing: ColumnFixed, Width: 60}})
	tt2.HideRoot = true
	tt2.SuppressHierarchy = true
	tt2.SuppressHeader = true
	tt2.SetRoot(&TreeNode{Expanded: true, Children: []*TreeNode{
		{Label: label, IsSubheader: true},
	}})
	tt2.Layout(render.Rect{X: 0, Y: 0, W: 60, H: 200})
	s := canvas.NewCPUSurface(60, 200)
	tt2.Draw(s)
	avail := tt2.Bounds().W - 2*tt2.cellPad()
	fitted := fitSubheaderText(label, avail)
	if fitted == label {
		t.Errorf("fitSubheaderText(%q, %d) did not truncate for a 60px column", label, avail)
	}
	if !strings.HasSuffix(fitted, "…") {
		t.Errorf("fitSubheaderText(%q, %d) = %q, want a trailing ellipsis", label, avail, fitted)
	}
}
