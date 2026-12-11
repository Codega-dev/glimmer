package dialogs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// growableContent is a fakeContent whose natural height the test changes
// mid-flight, standing in for the real cases: a wizard swapping to a taller
// step, a tree expanding a group, an async fetch filling a list.
type growableContent struct {
	*core.BaseWidget
	h int
}

func newGrowableContent(id string, h int) *growableContent {
	c := &growableContent{BaseWidget: core.NewBaseWidget(id), h: h}
	c.SetSelf(c)
	return c
}

func (g *growableContent) Measure(_ render.Constraints) render.Size {
	return render.Size{W: 400, H: g.h}
}

// TestDialog_ContentGrowthStartsScrolling is the regression for "the dialog
// isn't scrollable until some unrelated action re-Shows it". A shown dialog is
// detached from the widget tree, so nothing lays it out again after Show — but
// its content keeps changing height. contentH is what gates the wheel, so a
// stale one left the dialog unscrollable with its content running off the
// bottom of the screen.
func TestDialog_ContentGrowthStartsScrolling(t *testing.T) {
	const screenW, screenH = 800, 600

	body := newGrowableContent("body", 200)
	d := NewDialog("d")
	d.Title = "Wizard"
	d.SetContent(body)
	d.Show(screenW, screenH)
	t.Cleanup(d.Close)

	// Fits: no scrolling, and the frame hugs the content.
	if d.contentH > d.bodyRect.H {
		t.Fatalf("200px of content should fit a %dpx screen: contentH=%d bodyH=%d", screenH, d.contentH, d.bodyRect.H)
	}

	body.h = 2000
	d.Update()

	if d.contentH != 2000 {
		t.Errorf("contentH = %d after the content grew, want 2000 — the dialog never re-measured", d.contentH)
	}
	if d.contentH <= d.bodyRect.H {
		t.Errorf("content (%d) should now overflow the body (%d) so the wheel scrolls", d.contentH, d.bodyRect.H)
	}
	if h := d.Bounds().H; h > screenH {
		t.Errorf("dialog grew to %dpx on a %dpx screen — it should cap and scroll instead", h, screenH)
	}

	before := body.Bounds().Y
	d.OnWheel(&core.WheelEvent{ID: core.NextEventID(), DY: -3})
	if body.Bounds().Y == before {
		t.Errorf("wheel did nothing after the content grew (content Y stayed %d)", before)
	}
}

// Content that grows but still fits should make the dialog taller and re-centre
// it, not start scrolling inside a frame sized for the old content.
func TestDialog_ContentGrowthResizesFrameWhenItStillFits(t *testing.T) {
	const screenW, screenH = 800, 600

	body := newGrowableContent("body", 100)
	d := NewDialog("d")
	d.SetContent(body)
	d.Show(screenW, screenH)
	t.Cleanup(d.Close)
	firstH := d.Bounds().H

	body.h = 300
	d.Update()

	if d.Bounds().H <= firstH {
		t.Errorf("dialog height stayed %d after the content grew by 200px (now %d)", firstH, d.Bounds().H)
	}
	if d.contentH > d.bodyRect.H {
		t.Errorf("content that still fits the screen should not start scrolling: contentH=%d bodyH=%d", d.contentH, d.bodyRect.H)
	}
	if got, want := d.Bounds().Y, (screenH-d.Bounds().H)/2; got != want {
		t.Errorf("dialog Y = %d after resize, want %d (re-centred)", got, want)
	}
}

// A closed dialog measures nothing: Update runs on every frame for as long as
// the widget exists, and a hidden dialog has no body rect to measure against.
func TestDialog_ClosedDialogDoesNotRemeasure(t *testing.T) {
	body := newGrowableContent("body", 100)
	d := NewDialog("d")
	d.SetContent(body)

	d.Update() // never shown

	if d.contentH != 0 {
		t.Errorf("a dialog that was never shown measured its content: contentH=%d", d.contentH)
	}
}
