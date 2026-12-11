package inputs

import "github.com/ricochet2200/glimmer/core"

// RevealChild expands the section when child sits inside the body. It goes
// through SetExpanded, so SubscribeToggled fires exactly as for a header
// click. It reports false for the header, the header actions, and any
// widget outside the section.
func (c *Accordion) RevealChild(child core.Widget) bool {
	if child == nil || c.body == nil {
		return false
	}
	for cur := child; cur != nil; cur = cur.Parent() {
		if sameWidget(cur, c.body) {
			c.SetExpanded(true)
			return true
		}
	}
	return false
}

var _ core.Revealer = (*Accordion)(nil)
