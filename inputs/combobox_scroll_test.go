package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// manyOptions returns n synthetic option strings.
func manyOptions(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = "opt" + string(rune('A'+i%26)) + string(rune('0'+i/26%10))
	}
	return out
}

// shortBody lays the open combo's dropdown content into a viewport h px
// tall at the given top, simulating the body region a Popover capped to
// limited screen room would hand it. The content scrolls relative to this
// Bounds; capping the *paper* to the screen is the Popover's job (covered
// in display/popover_test.go).
func shortBody(cb *ComboBox, top, h int) {
	cb.content.Layout(render.Rect{X: cb.Bounds().X, Y: top, W: cb.Bounds().W, H: h})
}

// clickComboRow simulates a left-click on the open dropdown's row for option
// optIdx, routed into the List the way the dispatcher's popup-layer hit-test
// would. Accounts for group subheaders and the current scroll offset.
func clickComboRow(cb *ComboBox, optIdx int) {
	l := cb.content.list
	row := cb.optionRow(optIdx)
	if row < 0 {
		return
	}
	y := l.bodyTop() + row*l.RowHeightPx() + l.RowHeightPx()/2
	l.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: l.Bounds().X + 10, Y: y}})
}

// TestComboBox_ScrollWhenBodyShorterThanContent verifies the dropdown body
// becomes scrollable when laid into a viewport shorter than the option
// list, and shows everything (no scroll) when the viewport is roomy.
func TestComboBox_ScrollWhenBodyShorterThanContent(t *testing.T) {
	cb := NewComboBox("cb", manyOptions(100)) // ~3600px of rows at 36 each
	cb.SetBounds(render.Rect{X: 0, Y: 500, W: 200, H: 30})
	cb.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 5, Y: 5}})

	shortBody(cb, 532, 168) // only ~168px of body
	if cb.content.maxScroll() <= 0 {
		t.Errorf("with 100 options in a short body, maxScroll should be > 0, got %d", cb.content.maxScroll())
	}
	// Roomy body: everything fits, no scroll.
	shortBody(cb, 532, 5000)
	if cb.content.maxScroll() != 0 {
		t.Errorf("in a 5000px body everything fits; maxScroll should be 0, got %d", cb.content.maxScroll())
	}
}

// TestComboBox_ScrollByClamps verifies wheel scrolling clamps to
// [0, maxScroll] and that a wheel event over an open dropdown adjusts
// the offset (Ebiten wheel-up = positive DY = list scrolls toward the
// top).
func TestComboBox_ScrollByClamps(t *testing.T) {
	cb := NewComboBox("cb", manyOptions(100))
	cb.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 30})
	cb.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 5, Y: 5}})
	if !cb.Expanded() {
		t.Fatalf("combo should be open")
	}
	shortBody(cb, 30, 360)
	max := cb.content.maxScroll()
	if max <= 0 {
		t.Fatalf("expected a scrollable dropdown")
	}
	cb.content.list.OnWheel(&core.WheelEvent{DY: -1000})
	if cb.content.scrollY != max {
		t.Errorf("over-scroll down: scrollY=%d, want clamped to %d", cb.content.scrollY, max)
	}
	cb.content.list.OnWheel(&core.WheelEvent{DY: 1000})
	if cb.content.scrollY != 0 {
		t.Errorf("over-scroll up: scrollY=%d, want 0", cb.content.scrollY)
	}
}

// TestComboBox_ClickMapsToScrolledRow verifies a click at a fixed screen
// position maps to the option visible there after scrolling, not the option
// that would be there at scrollY==0 — i.e. the List's hit-test honours the
// scroll offset dropdownList applied.
func TestComboBox_ClickMapsToScrolledRow(t *testing.T) {
	cb := NewComboBox("cb", manyOptions(100))
	cb.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 30})
	cb.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 5, Y: 5}})
	shortBody(cb, 30, 260) // ~13 visible rows
	rh := cb.content.rowHeight()
	cb.content.scrollBy(5 * rh)

	got := -1
	cb.SubscribeChanged(func(ev ComboChangeEvent) { got = ev.Index })
	l := cb.content.list
	// Click near the top of the visible body — the sixth DISPLAYED option sits
	// there after a 5-row scroll (which option that is depends on SortOptions,
	// and this test is about the scroll offset, not the order).
	want := cb.visibleOptionIndices()[5]
	l.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: l.Bounds().X + 5, Y: l.Bounds().Y + 5}})
	if got != want {
		t.Errorf("after scrolling 5 rows, clicking the top visible row should commit option %d, got %d", want, got)
	}
}

// TestComboBox_Chip verifies the trigger wires/unwires its StartAdornment
// in response to the Chip field, and the adornment's Measure reports a
// non-zero width so TextInput's Layout reserves space for it.
func TestComboBox_Chip(t *testing.T) {
	cb := NewComboBox("cb", []string{"a", "b"})
	cb.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 32})
	cb.Measure(render.Constraints{})
	if cb.input.StartAdornment != nil {
		t.Errorf("no chip set — input.StartAdornment should be nil")
	}
	cb.Chips = []ComboChip{{IconName: "settings", Text: "Icon"}}
	cb.Measure(render.Constraints{})
	if cb.input.StartAdornment == nil {
		t.Fatalf("chip set — input.StartAdornment should be wired")
	}
	if w := cb.input.StartAdornment.Measure(render.Constraints{}).W; w <= 0 {
		t.Errorf("chip adornment Measure W should be > 0, got %d", w)
	}
}
