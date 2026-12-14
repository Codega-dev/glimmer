package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

var followRect = render.Rect{X: 0, Y: 0, W: 100, H: 50}

func newFollowScroll(naturalH int) (*Container, *scrollBody) {
	c, body := newVScroll("c", naturalH, followRect)
	c.SetFollowEnd(true)
	return c, body
}

func offsetY(c *Container) int { _, y := c.ScrollOffset(); return y }

// TestContainerFollowEnd_OffByDefault: a plain container does not follow its
// content as it grows.
func TestContainerFollowEnd_OffByDefault(t *testing.T) {
	scrollTheme(t)
	c, body := newVScroll("c", 200, followRect)
	if c.FollowEnd() {
		t.Fatal("follow-end must be off by default")
	}
	body.naturalH = 400
	c.Layout(c.Bounds())
	if got := offsetY(c); got != 0 {
		t.Fatalf("OffsetY = %d, want 0 (not following)", got)
	}
}

// TestContainerFollowEnd_GrowthKeepsEnd: with the view at the end, growth
// keeps it there in the same layout pass.
func TestContainerFollowEnd_GrowthKeepsEnd(t *testing.T) {
	scrollTheme(t)
	c, body := newFollowScroll(200)
	if !c.FollowEnd() {
		t.Fatal("FollowEnd should report true after SetFollowEnd(true)")
	}
	if got := offsetY(c); got != 150 {
		t.Fatalf("OffsetY = %d, want 150 (engaged at the end)", got)
	}
	body.naturalH = 400
	c.Layout(c.Bounds())
	if got := offsetY(c); got != 350 {
		t.Fatalf("OffsetY after growth = %d, want 350 (the new end)", got)
	}
	if b := body.Bounds(); b.Y+b.H != followRect.H {
		t.Fatalf("content bottom = %d, want the viewport bottom %d", b.Y+b.H, followRect.H)
	}
}

// TestContainerFollowEnd_WheelReleasesAndReengages: wheeling up releases the
// view, wheeling back down to the end re-engages it.
func TestContainerFollowEnd_WheelReleasesAndReengages(t *testing.T) {
	scrollTheme(t)
	c, body := newFollowScroll(200)
	c.OnWheel(&core.WheelEvent{DY: 1}) // up one 32px step
	if got := offsetY(c); got != 118 {
		t.Fatalf("OffsetY after wheel up = %d, want 118", got)
	}
	body.naturalH = 400
	c.Layout(c.Bounds())
	if got := offsetY(c); got != 118 {
		t.Fatalf("growth while released moved the view: OffsetY = %d, want 118", got)
	}
	for i := 0; i < 20; i++ {
		c.OnWheel(&core.WheelEvent{DY: -1})
	}
	if got := offsetY(c); got != 350 {
		t.Fatalf("OffsetY at the end = %d, want 350", got)
	}
	body.naturalH = 500
	c.Layout(c.Bounds())
	if got := offsetY(c); got != 450 {
		t.Fatalf("OffsetY after re-engaged growth = %d, want 450", got)
	}
}

// TestContainerFollowEnd_ThumbDragReleasesAndReengages: dragging the thumb
// off the end releases, dragging it back to the end re-engages.
func TestContainerFollowEnd_ThumbDragReleasesAndReengages(t *testing.T) {
	scrollTheme(t)
	c, body := newFollowScroll(200)
	gx := c.scroll.viewport.Right() + theme.Active().Tokens.Space(theme.GapUnitTight) + 4 // middle of the bar
	thumb := c.scroll.vThumbRect()
	press := render.Point{X: gx, Y: thumb.Y + 1}
	held := 1 << core.MouseButtonLeft

	c.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: press})
	c.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: gx, Y: press.Y - 10}, Buttons: core.MouseButtonMask(held)})
	if got := offsetY(c); got >= 150 {
		t.Fatalf("dragging up left OffsetY at %d, want < 150", got)
	}
	released := offsetY(c)
	body.naturalH = 400
	c.Layout(c.Bounds())
	if got := offsetY(c); got != released {
		t.Fatalf("growth while released moved the view: OffsetY = %d, want %d", got, released)
	}

	// Drag all the way down: the view reaches the end and re-engages.
	c.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: gx, Y: followRect.H + 100}, Buttons: core.MouseButtonMask(held)})
	c.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: gx, Y: followRect.H}})
	if got := offsetY(c); got != 350 {
		t.Fatalf("OffsetY at the end = %d, want 350", got)
	}
	body.naturalH = 600
	c.Layout(c.Bounds())
	if got := offsetY(c); got != 550 {
		t.Fatalf("OffsetY after re-engaged growth = %d, want 550", got)
	}
}

// TestContainerFollowEnd_SetFollowEndEngages: turning the mode on again returns
// a released view to the end.
func TestContainerFollowEnd_SetFollowEndEngages(t *testing.T) {
	scrollTheme(t)
	c, _ := newFollowScroll(200)
	c.OnWheel(&core.WheelEvent{DY: 1})
	c.SetFollowEnd(true)
	if got := offsetY(c); got != 150 {
		t.Fatalf("OffsetY = %d, want 150 after re-engaging", got)
	}
	c.SetFollowEnd(false)
	body := c.Children()[0].(*scrollBody)
	body.naturalH = 400
	c.Layout(c.Bounds())
	if got := offsetY(c); got != 150 {
		t.Fatalf("OffsetY = %d, want 150 (mode off, view stays)", got)
	}
}
