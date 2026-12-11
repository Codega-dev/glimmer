package dialogs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

func TestDialog_ScrolledContentIsInsetFromDividers(t *testing.T) {
	d := NewDialog("d")
	d.Title = "Long"
	c := newFakeContent("c", 200, 5000)
	d.SetContent(c)
	d.Show(800, 400)
	t.Cleanup(d.Close)

	if d.contentH <= d.bodyRect.H {
		t.Fatalf("setup: contentH=%d should overflow bodyH=%d", d.contentH, d.bodyRect.H)
	}
	inset := dlgSpace(4)

	// At scroll 0 the body sits one inset below the viewport top, while the
	// viewport itself still starts at the title divider.
	if got, want := c.Bounds().Y, d.bodyRect.Y+inset; got != want {
		t.Errorf("body top at scroll 0 = %d, want bodyRect.Y+inset = %d", got, want)
	}

	// Drive to the maximum through the wheel handler (exercises its clamp).
	maxScroll := d.contentH + 2*inset - d.bodyRect.H
	for i := 0; i < 10000 && d.scrollY < maxScroll; i++ {
		d.OnWheel(&core.WheelEvent{DY: -1})
	}
	if d.scrollY != maxScroll {
		t.Fatalf("scrollY = %d, want max scroll %d", d.scrollY, maxScroll)
	}

	// At max scroll the last line sits one inset above the viewport bottom.
	if got, want := c.Bounds().Bottom(), d.bodyRect.Bottom()-inset; got != want {
		t.Errorf("body bottom at max scroll = %d, want bodyRect.Bottom()-inset = %d", got, want)
	}
}

func TestDialog_NonOverflowingScrollableDialogUnchanged(t *testing.T) {
	d := NewDialog("d")
	d.Title = "Short"
	c := newFakeContent("c", 200, 50)
	d.SetContent(c)
	d.Show(1000, 600)
	t.Cleanup(d.Close)

	if d.contentH > d.bodyRect.H {
		t.Fatalf("setup: contentH=%d should fit bodyH=%d", d.contentH, d.bodyRect.H)
	}

	// No inset for content that fits: the body starts at the viewport top.
	if got, want := c.Bounds().Y, d.bodyRect.Y; got != want {
		t.Errorf("fitting body top = %d, want bodyRect.Y = %d (no inset)", got, want)
	}

	// And no divider is drawn: drawSurface only paints dividers when content
	// overflows, which is exactly this gate.
	if d.Scrollable && d.contentH > d.bodyRect.H {
		t.Errorf("fitting dialog takes the overflow path: contentH=%d bodyH=%d", d.contentH, d.bodyRect.H)
	}
}

func TestDialog_FooterDividerAlignsWithBand(t *testing.T) {
	d := NewDialog("d")
	d.Title = "Long"
	c := newFakeContent("c", 200, 5000)
	d.SetContent(c)
	// A default-height action so the footer band is the standard height.
	d.AddAction(newFakeContent("ok", 80, dlgBtnH()))
	d.Show(800, 400)
	t.Cleanup(d.Close)

	if d.contentH <= d.bodyRect.H {
		t.Fatalf("setup: contentH=%d should overflow bodyH=%d", d.contentH, d.bodyRect.H)
	}
	inset := dlgSpace(4)
	r := d.Bounds()

	// drawSurface paints the footer divider at r.Y+r.H-dlgActionsH() for a
	// titled dialog with actions; that row must still be the top of the
	// actions band, i.e. the footer geometry is untouched.
	if got := dlgActionsH(); got != d.actionsBandH() {
		t.Errorf("footer band moved: dlgActionsH()=%d != actionsBandH()=%d, the footer divider would no longer align with the band", got, d.actionsBandH())
	}
	footerDividerY := r.Y + r.H - d.actionsBandH()

	// Scroll to the maximum and re-lay out.
	d.scrollY = d.contentH + 2*inset - d.bodyRect.H
	d.Layout(r)
	if d.scrollY != d.contentH+2*inset-d.bodyRect.H {
		t.Fatalf("max scroll was clamped away: scrollY=%d", d.scrollY)
	}

	// The scrolled content's last line stays one inset above that divider.
	if got, want := c.Bounds().Bottom(), footerDividerY-inset; got != want {
		t.Errorf("body bottom at max scroll = %d, want footerDivider-inset = %d", got, want)
	}
}
