package dialogs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// fakeContent is a minimal Widget with a configurable natural size — keeps
// these tests free of cross-package layout noise (Containers / Labels) so
// they exercise dialog math directly.
type fakeContent struct {
	*core.BaseWidget
	natural render.Size
}

func newFakeContent(id string, w, h int) *fakeContent {
	return &fakeContent{BaseWidget: core.NewBaseWidget(id), natural: render.Size{W: w, H: h}}
}

func (f *fakeContent) Measure(_ render.Constraints) render.Size { return f.natural }

func TestDialog_DefaultsToScrollableNoMaxWidth(t *testing.T) {
	d := NewDialog("d")
	if !d.Scrollable {
		t.Errorf("Dialog.Scrollable should default to true")
	}
	if d.effectiveMaxWidth() != 600 {
		t.Errorf("default Dialog should cap at SM=600px, got %d", d.effectiveMaxWidth())
	}
}

func TestDialog_MaxWidthVariantResolvesToPx(t *testing.T) {
	d := NewDialog("d")
	d.MaxWidthVariant = DialogMaxWidthSM
	if got := d.effectiveMaxWidth(); got != 600 {
		t.Errorf("SM variant should resolve to 600px, got %d", got)
	}
	d.MaxWidthVariant = DialogMaxWidthMD
	if got := d.effectiveMaxWidth(); got != 960 {
		t.Errorf("MD variant should resolve to 960px, got %d", got)
	}
}

func TestDialog_MaxWidthPxOverridesVariant(t *testing.T) {
	d := NewDialog("d")
	d.MaxWidthVariant = DialogMaxWidthLG // would be 1280
	d.MaxWidthPx = 500
	if got := d.effectiveMaxWidth(); got != 500 {
		t.Errorf("MaxWidthPx should override the variant, got %d", got)
	}
}

// TestDialog_OpenIn_SizesFromHostScreen pins that OpenIn sizes a detached
// dialog from the top of host's tree (the screen-rooted ancestor), not host's
// own bounds — the case a freshly-built dialog page opened from a signal hits.
func TestDialog_OpenIn_SizesFromHostScreen(t *testing.T) {
	top := newFakeContent("top", 0, 0)
	top.SetBounds(render.Rect{X: 0, Y: 0, W: 2000, H: 1000})
	host := newFakeContent("host", 0, 0)
	host.SetBounds(render.Rect{X: 0, Y: 0, W: 50, H: 50})
	host.SetParent(top)

	d := NewDialog("d")
	d.SetContent(newFakeContent("c", 400, 200))
	d.OpenIn(host)

	if !d.IsOpen() {
		t.Fatalf("OpenIn should open the dialog")
	}
	// Centered within the 2000-wide screen → sizeable X offset. Sizing from
	// host's 50px bounds instead would clamp the dialog to the left margin.
	if d.Bounds().X < 100 {
		t.Errorf("OpenIn should size from the screen-rooted top (2000w); got X=%d (host's 50w appears to have been used)", d.Bounds().X)
	}
}

// TestDialog_OpenIn_NilHostFallsBackToOpen covers the nil-host guard.
func TestDialog_OpenIn_NilHostFallsBackToOpen(t *testing.T) {
	d := NewDialog("d")
	d.SetContent(newFakeContent("c", 200, 100))
	d.OpenIn(nil)
	if !d.IsOpen() {
		t.Errorf("OpenIn(nil) should fall back to Open and open the dialog")
	}
}

func TestDialog_ShowCapsWidthAtMaxWidth(t *testing.T) {
	d := NewDialog("d")
	d.MaxWidthVariant = DialogMaxWidthSM // 600
	c := newFakeContent("c", 5000, 100)  // huge content
	d.SetContent(c)
	d.Show(2000, 1000)
	if d.Bounds().W > 600 {
		t.Errorf("dialog should cap width at MaxWidthSM=600, got %d", d.Bounds().W)
	}
}

func TestDialog_ShowCapsHeightWhenScrollable(t *testing.T) {
	d := NewDialog("d")
	c := newFakeContent("c", 200, 5000) // very tall content
	d.SetContent(c)
	d.Show(1000, 600)
	if d.Bounds().H >= 5000 {
		t.Errorf("Scrollable dialog should cap height to fit screen, got %d", d.Bounds().H)
	}
	if d.contentH != 5000 {
		t.Errorf("contentH should track natural content height, got %d", d.contentH)
	}
}

func TestDialog_ScrollableFalseLetsHeightOverflow(t *testing.T) {
	d := NewDialog("d")
	d.Scrollable = false
	c := newFakeContent("c", 200, 5000)
	d.SetContent(c)
	d.Show(1000, 600)
	// With Scrollable=false the dialog grows past the screen (legacy
	// behaviour) — its height should approach contentH.
	if d.Bounds().H < 4000 {
		t.Errorf("Scrollable=false should let dialog grow past screen, got H=%d", d.Bounds().H)
	}
}

func TestDialog_WheelScrollsContentInRange(t *testing.T) {
	d := NewDialog("d")
	c := newFakeContent("c", 200, 5000)
	d.SetContent(c)
	d.Show(800, 400)
	if d.contentH <= d.bodyRect.H {
		t.Fatalf("test setup expected overflow: contentH=%d bodyH=%d", d.contentH, d.bodyRect.H)
	}
	prev := d.scrollY
	d.OnWheel(&core.WheelEvent{DY: -1}) // wheel backward = scroll down
	if d.scrollY <= prev {
		t.Errorf("wheel-backward should advance scrollY past %d, got %d", prev, d.scrollY)
	}
	// Max scroll covers the inset at both ends of the scrolled extent.
	maxScroll := d.scrollExtent() - d.bodyRect.H
	for i := 0; i < 1000; i++ {
		d.OnWheel(&core.WheelEvent{DY: -1})
	}
	if d.scrollY > maxScroll {
		t.Errorf("scrollY should clamp at %d, got %d", maxScroll, d.scrollY)
	}
	for i := 0; i < 1000; i++ {
		d.OnWheel(&core.WheelEvent{DY: 1})
	}
	if d.scrollY < 0 {
		t.Errorf("scrollY should clamp at 0, got %d", d.scrollY)
	}
}

func TestDialog_WheelDoesNothingWhenContentFits(t *testing.T) {
	d := NewDialog("d")
	c := newFakeContent("c", 200, 50) // small content
	d.SetContent(c)
	d.Show(1000, 600)
	d.OnWheel(&core.WheelEvent{DY: 5})
	if d.scrollY != 0 {
		t.Errorf("wheel should be a no-op when content fits, got scrollY=%d", d.scrollY)
	}
}
