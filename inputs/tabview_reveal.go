package inputs

import "github.com/ricochet2200/glimmer/core"

// sameWidget reports whether w is owner itself — either the outer pointer
// or the embedded *BaseWidget. Containers that never called SetSelf parent
// their children to the embedded BaseWidget, so a parent walk meets that
// pointer instead of the outer type; both name the same widget.
func sameWidget(w, owner core.Widget) bool {
	if w == nil || owner == nil {
		return false
	}
	if w == owner {
		return true
	}
	wb, ob := w.Base(), owner.Base()
	return wb != nil && wb == ob
}

// RevealChild selects the tab whose page contains child — the page is the
// ancestor of child parented directly to the content stack. Selecting
// drives the stack through the existing strip/stack wiring, so the tab's
// own signals fire exactly as if the person had clicked the tab. It
// reports false when child belongs to no page (a rail button, a spacer,
// or another subtree).
func (tv *TabView) RevealChild(child core.Widget) bool {
	if child == nil || tv.stack == nil {
		return false
	}
	stack := core.Widget(tv.stack)
	for cur := child; cur != nil; cur = cur.Parent() {
		if parent := cur.Parent(); parent != nil && sameWidget(parent, stack) {
			pages := tv.stack.Pages()
			for i, p := range pages {
				if p == cur {
					if rail := tv.group.RailIndex(i); rail >= 0 {
						if tv.tabHiddenAt(rail) {
							return false
						}
						tv.Select(rail)
						return true
					}
					return false
				}
			}
			return false
		}
	}
	return false
}

var _ core.Revealer = (*TabView)(nil)
