package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// SetFooterAction shows an optional action row pinned at the bottom of the
// open list, labelled label. An empty label removes the row; the default is
// none. The row sits below the scrolling options (and below a create-new row
// when both show), stays in view while the options scroll, and shows
// regardless of the filter — including when no option matches.
//
// Activating the row by a click, or by Enter with the keyboard cursor on it,
// closes the list and publishes once through SubscribeFooterAction. It changes
// neither the value nor the typed text and never fires Changed or Select. It
// is not an option: it is absent from Options, Selection and Value and from
// commit-on-blur.
func (c *ComboBox) SetFooterAction(label string) {
	if c.footerLabel == label {
		return
	}
	c.footerLabel = label
	if c.content != nil {
		c.content.setFooter(label)
		if c.pop != nil {
			c.pop.Layout(render.Rect{})
		}
	}
	c.Repaint()
}

// FooterAction returns the current footer action label, or "" when no footer
// action row is set.
func (c *ComboBox) FooterAction() string { return c.footerLabel }

// SubscribeFooterAction registers fn to run each time the footer action row is
// activated (click, or Enter on the keyboard cursor). Returns a cancel
// function that unsubscribes fn.
func (c *ComboBox) SubscribeFooterAction(fn func()) func() {
	if fn == nil {
		return func() {}
	}
	return c.footerAction.Subscribe(func(struct{}) { fn() })
}

// SetFooterContent pins w at the bottom of the open list, below the
// scrolling options and above the footer action row when both are set. It
// shows regardless of the filter, is not an option, never changes the value
// or the typed text, and a click inside it does not close the list. nil
// removes it. The default is none.
func (c *ComboBox) SetFooterContent(w core.Widget) {
	c.footerContent = w
	if c.content != nil {
		c.content.setFooterContent(w)
		if c.pop != nil {
			// The list opened at its rows' width; content that needs more
			// widens it, and it never narrows while open, so moving the
			// cursor does not make it jump.
			c.pop.MinWidth = max(c.pop.MinWidth, c.popupMinWidth())
			c.pop.Layout(render.Rect{})
		}
	}
	c.Repaint()
}

// FooterContent returns the pinned footer widget, or nil.
func (c *ComboBox) FooterContent() core.Widget { return c.footerContent }

// hasFooterAction reports whether the open list has a footer action row.
func (c *ComboBox) hasFooterAction() bool { return c.footerLabel != "" }

// hasFooterContent reports whether the open list has a footer content widget.
func (c *ComboBox) hasFooterContent() bool { return c.footerContent != nil }

// fireFooterAction publishes the footer action and closes the dropdown,
// leaving the value and the trigger text untouched.
func (c *ComboBox) fireFooterAction() {
	if c.footerLabel == "" {
		return
	}
	c.footerAction.Publish(struct{}{})
	c.collapse()
}

// popupMinWidth is the narrowest the open list may be: what its rows need,
// within Menu's floor and cap, and always what the pinned footer content
// needs. A row past the cap ellipsises and has a tooltip; a control that is
// cut has neither.
func (c *ComboBox) popupMinWidth() int {
	rows := min(max(c.content.naturalWidth(), popupMenuMinWidth()), popupMenuMaxWidth())
	return max(rows, c.content.footerContentWidth())
}
