package uml

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
)

// linkedClass wraps a class card so a click on it follows the class's Href:
// the pointer cursor shows over it, its Tooltip appears, and a click calls
// follow with the address as written. A class with a Tooltip and no Href shows
// the tooltip alone: no pointer, and a click does nothing.
//
// **invariant:** follow is called once per click, with ClassNode.Href, and
// only when Href is non-empty; the pointer cursor shows only then too.
type linkedClass struct {
	*core.BaseWidget
	href    string
	follow  func(string)
	hovered bool
}

// newLinkedClass wraps card for the class c. follow may be nil.
func newLinkedClass(c ClassNode, card core.Widget, follow func(string)) *linkedClass {
	w := &linkedClass{BaseWidget: core.NewBaseWidget("uml_link_" + c.NodeID), href: c.Href, follow: follow}
	w.SetSelf(w)
	w.SetLayout(layout.NewVerticalLayout(0))
	w.AddChild(card)
	if c.Tooltip != "" {
		w.AddChild(inputs.AttachToolTip(w, c.Tooltip))
	}
	w.OnClick = func(ev *core.MouseEvent) {
		if w.follow == nil || w.href == "" {
			return
		}
		w.follow(w.href)
		ev.Handled = true
	}
	w.OnHover = func(ev *core.HoverEvent) { w.setHover(ev.Entered) }
	return w
}

// setHover shows the pointer cursor while the mouse is over the class.
func (w *linkedClass) setHover(over bool) {
	over = over && w.href != ""
	if over == w.hovered {
		return
	}
	w.hovered = over
	if over {
		core.SetCursorShape(core.CursorShapePointer)
	} else {
		core.SetCursorShape(core.CursorShapeDefault)
	}
}
