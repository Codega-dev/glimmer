package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// installCardTheme installs a theme with the spacing / radius / surface tokens
// the Card indicator reads, so geometry is realistic (the shared selection
// theme helper leaves them zero).
func installCardTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	on := color.RGBA{R: 0xe6, G: 0xe0, B: 0xe9, A: 0xff}
	primary := color.RGBA{R: 0xd0, G: 0xbc, B: 0xff, A: 0xff}
	surface := color.RGBA{R: 0x14, G: 0x12, B: 0x18, A: 0xff}
	theme.SetTheme(&theme.Theme{
		Tokens: theme.Tokens{
			Primary:          primary,
			OnPrimary:        on,
			OnSurface:        on,
			OnSurfaceVariant: on,
			OutlineVariant:   on,
			SurfaceLow:       surface,
		},
	})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

func newRadioCard(t *testing.T, opts []string) *RadioButton {
	t.Helper()
	r := NewRadioButton("rc", opts)
	r.SetVariant(RadioCard)
	return r
}

func TestRadioCard_VariantTogglesIndicator(t *testing.T) {
	installCardTheme(t)
	r := NewRadioButton("r", []string{"a"})
	if r.Variant() != RadioRing || r.Indicator != SelectableIndicatorRing {
		t.Fatalf("default variant should be Ring, got %v / indicator %v", r.Variant(), r.Indicator)
	}
	r.SetVariant(RadioCard)
	if r.Variant() != RadioCard || r.Indicator != SelectableIndicatorCard {
		t.Fatalf("SetVariant(RadioCard) should set Card, got %v / indicator %v", r.Variant(), r.Indicator)
	}
	r.SetVariant(RadioRing)
	if r.Variant() != RadioRing || r.Indicator != SelectableIndicatorRing {
		t.Fatalf("SetVariant(RadioRing) should restore Ring, got %v / indicator %v", r.Variant(), r.Indicator)
	}
}

// TestRadioCard_EmbeddedWidget covers the OptionWidgets slot: a live child in
// a card tile makes that tile taller, is exposed via Children for event
// routing, is laid out within the list, and swallows its own clicks (a press
// inside it must not toggle the card).
func TestRadioCard_EmbeddedWidget(t *testing.T) {
	installCardTheme(t)
	r := newRadioCard(t, []string{"Server table", "Named query", "Standalone"})
	embed := core.NewBaseWidget("picker")
	embed.SetFixedSize(120, 40)
	r.SetOptionWidget(0, embed)

	if r.cardTileHeight(0) <= r.cardBaseTileHeight() {
		t.Errorf("tile with a widget should be taller: %d vs base %d", r.cardTileHeight(0), r.cardBaseTileHeight())
	}
	if r.cardTileHeight(1) != r.cardBaseTileHeight() {
		t.Errorf("tile without a widget should equal base height: %d vs %d", r.cardTileHeight(1), r.cardBaseTileHeight())
	}
	if kids := r.Children(); len(kids) != 1 || kids[0] != core.Widget(embed) {
		t.Fatalf("Children should expose the embedded widget, got %v", kids)
	}

	r.Layout(render.Rect{X: 0, Y: 0, W: 240, H: 400})
	wb := embed.Bounds()
	if wb.W == 0 || !r.Bounds().Contains(wb.X, wb.Y) {
		t.Fatalf("embedded widget should be laid out within the list bounds, got %+v", wb)
	}

	// A press inside the embedded widget must not select its card.
	r.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: wb.X + 5, Y: wb.Y + 5}})
	if r.SelectedIndex == 0 {
		t.Errorf("clicking the embedded widget should not select its card")
	}
	// A press on the title region does select.
	r.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 12, Y: 8}})
	if r.SelectedIndex != 0 {
		t.Errorf("clicking the card title should select it, got %d", r.SelectedIndex)
	}
}

// TestRadioCard_AddChildRoutesToOption covers the designer path: a generic
// AddChild (what the canvas / round-tripped source emits) fills the lowest
// empty option slot and is exposed via Children for rendering + events.
func TestRadioCard_AddChildRoutesToOption(t *testing.T) {
	installCardTheme(t)
	r := newRadioCard(t, []string{"Server table", "Named query", "Standalone"})
	combo := core.NewBaseWidget("combo")
	combo.SetFixedSize(120, 40)
	r.AddChild(combo)
	if len(r.OptionWidgets) == 0 || r.OptionWidgets[0] != core.Widget(combo) {
		t.Fatalf("AddChild should fill option 0's widget, got %v", r.OptionWidgets)
	}
	if kids := r.Children(); len(kids) != 1 || kids[0] != core.Widget(combo) {
		t.Fatalf("Children should expose the routed widget, got %v", kids)
	}
	// Tile 0 grows for its widget; a second AddChild fills option 1.
	if r.cardTileHeight(0) <= r.cardBaseTileHeight() {
		t.Errorf("option-0 tile should grow for its widget")
	}
	combo2 := core.NewBaseWidget("combo2")
	combo2.SetFixedSize(120, 40)
	r.AddChild(combo2)
	if r.OptionWidgets[1] != core.Widget(combo2) {
		t.Errorf("second AddChild should fill option 1, got %v", r.OptionWidgets)
	}
}

// TestRadioCard_OptionContainer covers the "open container" region: requesting
// an option's container lazily installs one real container in the OptionWidgets
// slot, is idempotent, hosts more than one dropped child, grows the tile, and
// is exposed via Children for event routing — i.e. it acts like any container.
func TestRadioCard_OptionContainer(t *testing.T) {
	installCardTheme(t)
	r := newRadioCard(t, []string{"Server table", "Named query"})

	c := r.OptionContainer(0)
	if c == nil {
		t.Fatal("OptionContainer(0) returned nil")
	}
	if again := r.OptionContainer(0); again != c {
		t.Fatal("OptionContainer should be idempotent (same container per option)")
	}
	if got := r.optionWidget(0); got != core.Widget(c) {
		t.Fatalf("OptionContainer should install itself as OptionWidgets[0], got %v", got)
	}

	// The container hosts more than one child — the thing a bare OptionWidget
	// slot can't do.
	combo := core.NewBaseWidget("combo")
	combo.SetFixedSize(120, 40)
	extra := core.NewBaseWidget("extra")
	extra.SetFixedSize(120, 24)
	c.AddChild(combo)
	c.AddChild(extra)
	if len(c.Children()) != 2 {
		t.Fatalf("container should hold both dropped children, got %d", len(c.Children()))
	}

	// The populated container grows its tile and is exposed via Children.
	if r.cardTileHeight(0) <= r.cardBaseTileHeight() {
		t.Errorf("option-0 tile should grow to fit its container")
	}
	if kids := r.Children(); len(kids) != 1 || kids[0] != core.Widget(c) {
		t.Fatalf("Children should expose the option container, got %v", kids)
	}

	// Laid out, the container's own children land inside the list bounds.
	r.Layout(render.Rect{X: 0, Y: 0, W: 260, H: 400})
	cb := combo.Bounds()
	if cb.W == 0 || !r.Bounds().Contains(cb.X, cb.Y) {
		t.Fatalf("container child should be laid out within the list, got %+v", cb)
	}
}

// TestRadioCard_AddCardChild covers the managed index-carrying add primitive
// the designer round-trips: AddCardChild(i, w) routes w into option i's
// container regardless of order, and sparse indices are honoured (content on
// option 2 does not slide down to option 0).
func TestRadioCard_AddCardChild(t *testing.T) {
	installCardTheme(t)
	r := newRadioCard(t, []string{"a", "b", "c"})

	first := core.NewBaseWidget("first")
	first.SetFixedSize(80, 20)
	second := core.NewBaseWidget("second")
	second.SetFixedSize(80, 20)
	r.AddCardChild(2, first)  // sparse: option 2, not 0
	r.AddCardChild(2, second) // same option hosts more than one child

	if oc := r.OptionContainer(2); len(oc.Children()) != 2 {
		t.Fatalf("option 2 should host both children, got %d", len(oc.Children()))
	}
	if r.optionWidget(0) != nil || r.optionWidget(1) != nil {
		t.Errorf("options 0 and 1 must stay empty (sparse), got %v / %v", r.optionWidget(0), r.optionWidget(1))
	}
}

// TestRadioCard_CardOptionAt: the exported point→option mapper the designer
// uses for drop routing works in Card mode and refuses non-Card indicators.
func TestRadioCard_CardOptionAt(t *testing.T) {
	installCardTheme(t)
	r := newRadioCard(t, []string{"a", "b", "c"})
	r.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 400})
	stride := r.cardBaseTileHeight() + r.cardGap()
	if got := r.CardOptionAt(10, stride+r.cardBaseTileHeight()/2); got != 1 {
		t.Errorf("CardOptionAt over tile 1 = %d, want 1", got)
	}

	ring := NewRadioButton("ring", []string{"a", "b"}) // Ring variant
	ring.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 400})
	if got := ring.CardOptionAt(10, 10); got != -1 {
		t.Errorf("CardOptionAt on a non-Card radio should be -1, got %d", got)
	}
}

// TestRadioCard_InlineLabelEdit: a Card option's label is editable in place
// (BeginEditOption → type → CommitEdit writes Options), so the designer's
// double-click rename works in card tiles, not just ring rows.
func TestRadioCard_InlineLabelEdit(t *testing.T) {
	installCardTheme(t)
	r := newRadioCard(t, []string{"Table", "View", "Query"})
	r.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 400})

	r.BeginEditOption(1)
	if !r.IsEditing() || r.EditingIndex() != 1 {
		t.Fatalf("BeginEditOption(1) should edit option 1, editing=%v idx=%d", r.IsEditing(), r.EditingIndex())
	}
	for _, ch := range "Named query" { // select-all armed → first key replaces
		r.OnTextInput(ch)
	}
	r.CommitEdit()
	if r.IsEditing() {
		t.Error("CommitEdit should leave edit mode")
	}
	if r.Options[1] != "Named query" {
		t.Errorf("option 1 = %q after edit, want %q", r.Options[1], "Named query")
	}
}

func TestRadioCard_MeasureStacksTiles(t *testing.T) {
	installCardTheme(t)
	opts := []string{"Small", "Medium", "Large"}
	r := newRadioCard(t, opts)

	tileH := r.cardBaseTileHeight()
	got := r.Measure(render.Constraints{}).H
	want := len(opts)*tileH + (len(opts)-1)*r.cardGap()
	if got != want {
		t.Errorf("card stack height = %d, want %d (tileH=%d gap=%d)", got, want, tileH, r.cardGap())
	}
}

func TestRadioCard_DescriptionTallerTiles(t *testing.T) {
	installCardTheme(t)
	plain := newRadioCard(t, []string{"a", "b"})
	withDesc := newRadioCard(t, []string{"a", "b"})
	withDesc.Descriptions = []string{"two CPUs", "four CPUs"}
	if withDesc.cardBaseTileHeight() <= plain.cardBaseTileHeight() {
		t.Errorf("a description line should make tiles taller: plain=%d desc=%d",
			plain.cardBaseTileHeight(), withDesc.cardBaseTileHeight())
	}
}

func TestRadioCard_OptionAtMapsTiles(t *testing.T) {
	installCardTheme(t)
	r := newRadioCard(t, []string{"a", "b", "c"})
	r.Layout(render.Rect{X: 10, Y: 20, W: 200, H: 400})

	tileH := r.cardBaseTileHeight()
	stride := tileH + r.cardGap()

	// A point inside the middle of tile 1.
	if got := r.optionAt(50, 20+stride+tileH/2); got != 1 {
		t.Errorf("point in tile 1 mapped to %d, want 1", got)
	}
	// A point in the gap between tile 0 and tile 1.
	if got := r.optionAt(50, 20+tileH+r.cardGap()/2); got != -1 {
		t.Errorf("point in inter-tile gap mapped to %d, want -1", got)
	}
	// A point below the last tile.
	if got := r.optionAt(50, 20+3*stride+5); got != -1 {
		t.Errorf("point below last tile mapped to %d, want -1", got)
	}
}

func TestRadioCard_ClickSelectsSingle(t *testing.T) {
	installCardTheme(t)
	r := newRadioCard(t, []string{"a", "b", "c"})
	r.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 400})
	stride := r.cardBaseTileHeight() + r.cardGap()

	click := func(idx int) {
		y := idx*stride + r.cardBaseTileHeight()/2
		r.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 10, Y: y}})
	}

	click(1)
	if r.SelectedIndex != 1 || !r.Selected[1] {
		t.Fatalf("click tile 1 should select it, SelectedIndex=%d", r.SelectedIndex)
	}
	click(2)
	if r.SelectedIndex != 2 || r.Selected[1] {
		t.Fatalf("single-select should move selection to tile 2, got %d and Selected[1]=%v", r.SelectedIndex, r.Selected[1])
	}
	// Radio semantics: re-clicking the selected tile KEEPS it selected — a
	// radio group always has a choice once one is made (M3/MUI Radio).
	// Deselect-on-reclick made a re-click fire Changed with Index -1, and a
	// subscriber treating that as "no kind chosen" wiped real state (the
	// configure-data wizard lost its function-source binding to exactly this).
	click(2)
	if r.SelectedIndex != 2 || !r.Selected[2] {
		t.Fatalf("re-clicking the selected radio tile must keep it selected, got %d", r.SelectedIndex)
	}
}

func TestRadioCard_NilContentMeasuresCleanly(t *testing.T) {
	installCardTheme(t)
	r := newRadioCard(t, []string{"only"})
	// Descriptions and Trailing left nil — must not panic and must produce a
	// positive size.
	if sz := r.Measure(render.Constraints{}); sz.W <= 0 || sz.H <= 0 {
		t.Fatalf("nil card content should still measure positive, got %+v", sz)
	}
	if got := r.optionAt(5, 5); got != 0 {
		// Bounds not laid out yet → optionAt uses zero bounds; lay out first.
		r.Layout(render.Rect{X: 0, Y: 0, W: 100, H: 100})
		if got := r.optionAt(5, 5); got != 0 {
			t.Errorf("first tile should be hit at (5,5), got %d", got)
		}
	}
}
