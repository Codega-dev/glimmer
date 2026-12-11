package inputs

import "github.com/ricochet2200/glimmer/core"

// RevealChild shows the page containing child — the ancestor of child
// parented directly to the stack. It goes through Select, so the page's
// SubscribePageChanged signal fires exactly as for a driven page swap. It
// reports false when child belongs to no page.
func (sw *StackedWidget) RevealChild(child core.Widget) bool {
	if child == nil {
		return false
	}
	self := core.Widget(sw)
	for cur := child; cur != nil; cur = cur.Parent() {
		if parent := cur.Parent(); parent != nil && sameWidget(parent, self) {
			for i, p := range sw.pages {
				if p == cur {
					sw.Select(i)
					return true
				}
			}
			return false
		}
	}
	return false
}

var _ core.Revealer = (*StackedWidget)(nil)
