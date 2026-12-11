package inputs

import "github.com/ricochet2200/glimmer/core"

// RevealChild opens the drawer when child sits inside it and the drawer is
// temporary — the overlaying variant, whose closed state hides its content.
// Persistent and permanent drawers are recognised (true) but left alone:
// persistent open/close is manual, permanent is always visible. A drawer
// owns no open/close signal; the Open flag is the state. It reports false
// for widgets outside the drawer.
func (d *Drawer) RevealChild(child core.Widget) bool {
	if child == nil {
		return false
	}
	self := core.Widget(d)
	for cur := child; cur != nil; cur = cur.Parent() {
		if sameWidget(cur, self) {
			if d.variant == DrawerTemporary && !d.Open {
				d.Open = true
				d.Repaint()
			}
			return true
		}
	}
	return false
}

var _ core.Revealer = (*Drawer)(nil)
