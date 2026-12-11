package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func TestTabView_FullWidthDistributesEvenly(t *testing.T) {
	tv := NewTabView("tv")
	tv.AddTab("A", core.NewBaseWidget("a"))
	tv.AddTab("B", core.NewBaseWidget("b"))
	tv.AddTab("C", core.NewBaseWidget("c"))
	tv.variant = TabVariantFullWidth

	tv.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 200})

	w0 := tv.HeaderButton(0).Bounds().W
	w1 := tv.HeaderButton(1).Bounds().W
	// Each tab gets stripW / N; the last absorbs rounding.
	if w0 != 100 || w1 != 100 {
		t.Errorf("full-width tabs should split evenly: got widths %d, %d (want 100, 100)", w0, w1)
	}
}

func TestTabView_CenteredShiftsWhenNaturalSmallerThanStrip(t *testing.T) {
	tv := NewTabView("tv")
	tv.AddTab("A", core.NewBaseWidget("a"))
	tv.AddTab("B", core.NewBaseWidget("b"))
	tv.variant = TabVariantStandard
	tv.Centered = true

	// Wide strip — natural < strip, so the run should be horizontally centered.
	tv.Layout(render.Rect{X: 0, Y: 0, W: 1000, H: 200})

	first := tv.HeaderButton(0).Bounds()
	last := tv.HeaderButton(1).Bounds()
	leftGap := first.X
	rightGap := 1000 - (last.X + last.W)
	// Allow ±2px slop (integer rounding); both gaps should be near-equal.
	diff := leftGap - rightGap
	if diff < -2 || diff > 2 {
		t.Errorf("centered tabs should leave equal margins: leftGap=%d rightGap=%d", leftGap, rightGap)
	}
	if leftGap == 0 {
		t.Errorf("centered with natural < strip should produce a positive left margin, got %d", leftGap)
	}
}

func TestTabView_StandardLeftAlignedWithoutCentered(t *testing.T) {
	tv := NewTabView("tv")
	tv.AddTab("A", core.NewBaseWidget("a"))
	tv.AddTab("B", core.NewBaseWidget("b"))
	tv.variant = TabVariantStandard
	tv.Centered = false

	tv.Layout(render.Rect{X: 50, Y: 0, W: 1000, H: 200})

	if got := tv.HeaderButton(0).Bounds().X; got != 50 {
		t.Errorf("non-centered tabs should start at strip X=50, got %d", got)
	}
}

func TestTabView_ScrollableOffsetShiftsButtons(t *testing.T) {
	tv := NewTabView("tv")
	for _, label := range []string{"AAAA", "BBBB", "CCCC", "DDDD", "EEEE", "FFFF"} {
		tv.AddTab(label, core.NewBaseWidget(label))
	}

	// Narrow strip — natural total well exceeds 60px so the strip overflows
	// and scrollX has room (overflow pans automatically, no opt-in).
	tv.Layout(render.Rect{X: 0, Y: 0, W: 60, H: 200})
	baseX := tv.HeaderButton(0).Bounds().X

	tv.scrollX = 25
	tv.Layout(render.Rect{X: 0, Y: 0, W: 60, H: 200})
	shiftedX := tv.HeaderButton(0).Bounds().X

	if baseX-shiftedX != 25 {
		t.Errorf("scrollX=25 should shift first tab left by 25; baseX=%d shiftedX=%d", baseX, shiftedX)
	}
}

func TestTabView_ScrollableClampsWhenContentFits(t *testing.T) {
	tv := NewTabView("tv")
	tv.AddTab("A", core.NewBaseWidget("a"))
	tv.AddTab("B", core.NewBaseWidget("b"))

	tv.scrollX = 999
	tv.Layout(render.Rect{X: 0, Y: 0, W: 1000, H: 200})

	if tv.scrollX != 0 {
		t.Errorf("scrollX should clamp to 0 when content fits; got %d", tv.scrollX)
	}
}

func TestTabView_SetTabIconAttachesToButton(t *testing.T) {
	tv := NewTabView("tv")
	tv.AddTab("A", core.NewBaseWidget("a"))
	tv.SetTabIcon(0, "save")
	if got := tv.HeaderButton(0).Label.IconName; got != "save" {
		t.Errorf("SetTabIcon should set the underlying Button.Label.IconName, got %q", got)
	}
}

func TestTabView_VariantDefaultsStandard(t *testing.T) {
	tv := NewTabView("tv")
	if tv.variant != TabVariantStandard {
		t.Errorf("default Variant must be TabVariantStandard, got %v", tv.variant)
	}
	if tv.Centered {
		t.Errorf("default Centered must be false")
	}
}

// TestTabView_FullWidthDegradesToPanWhenOverflowing pins the FullWidth
// overflow rule: even shares only while the labels fit; once natural widths
// exceed the strip, the strip keeps natural widths and pans with chevrons
// instead of crushing labels.
func TestTabView_FullWidthDegradesToPanWhenOverflowing(t *testing.T) {
	tv := NewTabView("tv")
	for _, label := range []string{"AAAA", "BBBB", "CCCC", "DDDD", "EEEE", "FFFF"} {
		tv.AddTab(label, core.NewBaseWidget(label))
	}
	tv.variant = TabVariantFullWidth
	tv.Layout(render.Rect{X: 0, Y: 0, W: 60, H: 200})

	if tv.stripMaxScroll <= 0 {
		t.Fatalf("overflowing FullWidth strip should report maxScroll, got %d", tv.stripMaxScroll)
	}
	if _, _, ok := tv.scrollArrowSlots(); !ok {
		t.Fatal("overflowing FullWidth strip must offer chevron slots")
	}
	// Natural widths, not even shares: tabs extend past the strip edge.
	last := tv.HeaderButton(5).Bounds()
	if last.X+last.W <= 60 {
		t.Errorf("overflowing FullWidth strip should keep natural widths past the edge, last tab ends at %d", last.X+last.W)
	}
}

// overflowStrip builds a TabView whose natural tab width exceeds the strip,
// laid out once so stripMaxScroll is stashed (overflow pans automatically).
func overflowStrip() *TabView {
	tv := NewTabView("tv")
	for _, label := range []string{"AAAA", "BBBB", "CCCC", "DDDD", "EEEE", "FFFF"} {
		tv.AddTab(label, core.NewBaseWidget(label))
	}
	tv.Layout(render.Rect{X: 0, Y: 0, W: 60, H: 200})
	return tv
}

func clickAt(tv *TabView, x, y int) {
	if tv.OnMouseDown == nil {
		return
	}
	tv.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: x, Y: y}})
}

// TestTabView_AddButtonHiddenUnlessOptedIn pins the ShowAddButton gate: a
// host subscribing for adds alone gets no "+" rect and no width reservation —
// the variant (or instance) must opt in before the button exists.
func TestTabView_AddButtonHiddenUnlessOptedIn(t *testing.T) {
	tv := NewTabView("tv")
	for _, label := range []string{"AAAA", "BBBB", "CCCC", "DDDD"} {
		tv.AddTab(label, core.NewBaseWidget(label))
	}
	tv.SubscribeAddTab(func() {})

	tv.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 200})
	if r := tv.addButtonRect(); !r.IsEmpty() {
		t.Fatalf("addButtonRect subscribed but ShowAddButton=false must be empty, got %+v", r)
	}
	bare := tv.Measure(render.Constraints{})

	tv.ShowAddButton = true
	tv.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 200})
	r := tv.addButtonRect()
	if r.IsEmpty() {
		t.Fatal("addButtonRect subscribed + ShowAddButton must be non-empty")
	}
	if r.X+r.W != 300 || r.W != addButtonWidth || r.H != tv.StripHeight {
		t.Errorf("addButtonRect = %+v, want the 40px strip-end slot", r)
	}
	if got := tv.Measure(render.Constraints{}); got.W != bare.W+addButtonWidth {
		t.Errorf("measured W with the button = %d, want bare %d + %d", got.W, bare.W, addButtonWidth)
	}
}

// TestTabView_ScrollArrowSlotsAvoidAddButton is the reported bug: on an
// overflowing strip with the designer "+" shown, the right chevron painted
// under the button. The right slot must sit left of the "+" reservation;
// with the button off it stays at the strip edge.
func TestTabView_ScrollArrowSlotsAvoidAddButton(t *testing.T) {
	tv := overflowStrip()
	tv.SubscribeAddTab(func() {})
	tv.ShowAddButton = true
	tv.Layout(render.Rect{X: 0, Y: 0, W: 60, H: 200})

	left, right, ok := tv.scrollArrowSlots()
	if !ok {
		t.Fatal("scrollArrowSlots must be ok on an overflowing strip")
	}
	if left.X != 0 {
		t.Errorf("left slot X = %d, want 0", left.X)
	}
	if right.X+right.W != 60-addButtonWidth {
		t.Errorf("right slot ends at %d, want 60-40 (left of the + button)", right.X+right.W)
	}

	tv.ShowAddButton = false
	tv.Layout(render.Rect{X: 0, Y: 0, W: 60, H: 200})
	if _, right, ok := tv.scrollArrowSlots(); !ok || right.X+right.W != 60 {
		t.Errorf("right slot without the + button must end at the strip edge, got %+v ok=%v", right, ok)
	}
}

// TestTabView_ArrowClickScrollsStrip pins that the chevrons are controls,
// not decoration: clicking the right slot advances scrollX, clicking the
// left slot returns it.
func TestTabView_ArrowClickScrollsStrip(t *testing.T) {
	tv := overflowStrip()
	_, right, ok := tv.scrollArrowSlots()
	if !ok {
		t.Fatal("scrollArrowSlots must be ok on an overflowing strip")
	}
	clickAt(tv, right.X+right.W/2, tv.StripHeight/2)
	if tv.scrollX <= 0 {
		t.Fatalf("clicking the right chevron must advance scrollX, got %d", tv.scrollX)
	}
	left, _, _ := tv.scrollArrowSlots()
	clickAt(tv, left.X+left.W/2, tv.StripHeight/2)
	if tv.scrollX != 0 {
		t.Fatalf("clicking the left chevron must return scrollX to 0, got %d", tv.scrollX)
	}
}

// TestTabView_InactiveEdgeClickFallsThrough pins the auto-chevron rule: at
// rest the left edge paints no arrow (nothing to scroll toward), so a click
// there must not be consumed — it falls through to the tab beneath instead
// of vanishing into a dimmed chevron.
func TestTabView_InactiveEdgeClickFallsThrough(t *testing.T) {
	tv := overflowStrip()
	left, _, ok := tv.scrollArrowSlots()
	if !ok {
		t.Fatal("scrollArrowSlots must be ok on an overflowing strip")
	}
	clickAt(tv, left.X+left.W/2, tv.StripHeight/2)
	if tv.scrollX != 0 {
		t.Fatalf("clicking the inactive left edge must not scroll, got scrollX=%d", tv.scrollX)
	}

	// At the far end the mirror holds: the right edge is inactive.
	tv.scrollX = tv.stripMaxScroll
	tv.Layout(render.Rect{X: 0, Y: 0, W: 60, H: 200})
	_, right, _ := tv.scrollArrowSlots()
	clickAt(tv, right.X+right.W/2, tv.StripHeight/2)
	if tv.scrollX != tv.stripMaxScroll {
		t.Fatalf("clicking the inactive right edge must not scroll, got scrollX=%d", tv.scrollX)
	}
}

// TestTabView_ArrowClickIgnoredWithoutOverflow: a fitting strip has no
// slots, so a click where a chevron would sit must not scroll or handle.
func TestTabView_ArrowClickIgnoredWithoutOverflow(t *testing.T) {
	tv := NewTabView("tv")
	tv.AddTab("A", core.NewBaseWidget("a"))
	tv.Layout(render.Rect{X: 0, Y: 0, W: 1000, H: 200})

	handled := false
	if tv.OnMouseDown != nil {
		ev := &core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 12, Y: 10}}
		tv.OnMouseDown(ev)
		handled = ev.Handled
	}
	if handled || tv.scrollX != 0 {
		t.Errorf("chevron-area click with no overflow must be ignored (handled=%v scrollX=%d)", handled, tv.scrollX)
	}
}

// TestTabView_AddButtonClickStillFires guards that the "+" keeps publishing
// once the strip owns the click: the add Button (in Children while live)
// publishes SubscribeAddTab through its own click path.
func TestTabView_AddButtonClickStillFires(t *testing.T) {
	tv := NewTabView("tv")
	tv.AddTab("A", core.NewBaseWidget("a"))
	tv.ShowAddButton = true
	fired := 0
	tv.SubscribeAddTab(func() { fired++ })
	tv.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 200})

	if tv.addButton == nil {
		t.Fatal("addButton must exist for every TabView")
	}
	tv.addButton.TriggerClick()
	if fired != 1 {
		t.Errorf("add published %d times, want 1", fired)
	}
}
