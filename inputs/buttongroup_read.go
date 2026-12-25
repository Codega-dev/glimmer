package inputs

import (
	"github.com/ricochet2200/glimmer/core"
)

// gateMemberRead wraps a member Button's interaction handlers so that, while
// the group is at read access, hover, press, click and key handlers do
// nothing: no hover or press layer paints and no click reaches
// selectButton. This lives in the group, not the Button, because a
// standalone Button is not access-gated — only group membership is.
// Mouse-up always runs the original handler so a press started before the
// group became read clears instead of sticking.
func (bg *ButtonGroup) gateMemberRead(btn *Button) {
	if btn == nil {
		return
	}
	hover := btn.OnHover
	btn.OnHover = func(ev *core.HoverEvent) {
		if bg.isRead() {
			// Default cursor at read: the segment is shown, not clickable.
			core.SetCursorShape(core.CursorShapeDefault)
			if btn.IsHovered() {
				btn.SetHovered(false)
			}
			return
		}
		if hover != nil {
			hover(ev)
		}
	}
	down := btn.OnMouseDown
	btn.OnMouseDown = func(ev *core.MouseEvent) {
		if bg.isRead() {
			return
		}
		if down != nil {
			down(ev)
		}
	}
	up := btn.OnMouseUp
	btn.OnMouseUp = func(ev *core.MouseEvent) {
		if up != nil {
			up(ev)
		}
	}
	click := btn.OnClick
	btn.OnClick = func(ev *core.MouseEvent) {
		if bg.isRead() {
			return
		}
		if click != nil {
			click(ev)
		}
	}
	key := btn.OnKeyDown
	btn.OnKeyDown = func(ev *core.KeyEvent) {
		if bg.isRead() {
			return
		}
		if key != nil {
			key(ev)
		}
	}
	// A hover installed before the group became read must not linger.
	if bg.isRead() && btn.IsHovered() {
		btn.SetHovered(false)
	}
}
