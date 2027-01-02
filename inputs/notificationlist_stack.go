package inputs

import (
	"fmt"
	"github.com/ricochet2200/glimmer/clock"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// NotificationListLayout selects the list's presentation.
type NotificationListLayout int

const (
	// NotificationListLayoutList (the default) is the Tree-backed feed built by the
	// previous plan: paged rows, a per-row action button and dismiss.
	NotificationListLayoutList NotificationListLayout = iota
	// NotificationListLayoutStack is a vertical stack of Notices in the page's layout —
	// AlertGroup's shape, generalised: MaxVisible/Expanded/GapMult collapse
	// overflow behind a "+N more" button.
	NotificationListLayoutStack
	// NotificationListLayoutToasts floats Notices at Anchor, above the page, through an
	// overlay. See notificationlist_toasts.go.
	NotificationListLayoutToasts
)

// rebuildStackChildren rebuilds n.stackHost's children from the current
// three-part source: for NotificationListLayoutStack, every item (subject to
// MaxVisible/Expanded overflow folding); for NotificationListLayoutToasts, the active
// toast slots (see notificationlist_toasts.go). A no-op for NotificationListLayoutList,
// which feeds its Tree directly in rebuildConcat instead.
func (n *NotificationList) rebuildStackChildren() {
	switch n.ListLayout {
	case NotificationListLayoutStack:
		n.rebuildStack()
	case NotificationListLayoutToasts:
		n.rebuildToasts()
	}
}

// rebuildStack lays out every item from the concatenated source as a
// Notice child of stackHost, folding overflow behind a "+N more" button
// when !Expanded and MaxVisible caps the count below the total.
func (n *NotificationList) rebuildStack() {
	n.clearStackHost(n.isAuthoredNotice)
	data.FetchAll[Row](n.concat, "", func(rows []Row, err error) {
		n.noteDataStateAnswer(err)
		if err != nil {
			n.syncStackDataState()
			return
		}
		n.syncStackDataState()
		visible := rows
		showOverflow := !n.Expanded && n.MaxVisible > 0 && len(rows) > n.MaxVisible
		if showOverflow {
			visible = rows[:n.MaxVisible]
		}
		for _, row := range visible {
			n.stackHost.AddChild(n.noticeWidgetForRow(row))
		}
		if showOverflow {
			extra := -1 // unknown: the overflow button reads "More"
			if total := n.concatTotal(); total >= 0 {
				extra = total - n.MaxVisible
			}
			n.stackHost.AddChild(n.overflowButton(extra))
		}
	})
	n.applyGap()
	n.Repaint()
}

// clearStackHost removes every current stackHost child. keep reports a child
// that is about to be re-attached (an authored notice, an active toast): it
// is detached so it stays mounted, while every other transient child is
// removed terminally.
func (n *NotificationList) clearStackHost(keep func(core.Widget) bool) {
	for _, ch := range append([]core.Widget(nil), n.stackHost.Children()...) {
		if keep != nil && keep(ch) {
			n.stackHost.DetachChild(ch)
		} else {
			n.stackHost.RemoveChild(ch)
		}
	}
}

// isAuthoredNotice reports whether w is one of the list's authored notices,
// which survive presentation rebuilds.
func (n *NotificationList) isAuthoredNotice(w core.Widget) bool {
	for _, a := range n.authoredItems {
		if a.widget != nil && w == core.Widget(a.widget) {
			return true
		}
	}
	return false
}

// concatTotal reports the three-part source's Total via a cheap probe
// (limit 1); -1 when any part is unsized.
func (n *NotificationList) concatTotal() int {
	total := -1
	n.concat.Page("", 0, 1, func(p Page, err error) {
		if err == nil {
			total = p.Total
		}
	})
	return total
}

// overflowButton builds the "+N more" (or "More" when n is unknown)
// affordance that expands the stack.
func (n *NotificationList) overflowButton(extra int) *Button {
	label := "More"
	if extra > 0 {
		label = fmt.Sprintf("+%d more", extra)
	}
	b := NewButton(n.ID()+".overflow", label)
	b.SetVariant(theme.ButtonText)
	b.SubscribeClicked(func() {
		n.Expanded = true
		n.rebuildStack()
	})
	return b
}

// applyGap re-applies the stack host's vertical layout at the current
// GapMult (0 = GapUnitTight, the dense notification stack).
func (n *NotificationList) applyGap() {
	gap := n.GapMult
	if gap <= 0 {
		gap = theme.GapUnitTight
	}
	tok := theme.Active().Tokens
	n.stackHost.SetLayout(layout.NewVerticalLayout(tok.Space(float64(gap))))
}

// noticeWidgetForRow returns the Notice to show for row: the original
// authored widget when row came from the authored part (preserving its
// identity and any extra consumer state), else a fresh Notice built from
// the row's mapped fields for a posted or bound row. Either way it is
// styled (Surface, the "Notice" Descendants rule) and wired to route a
// close through closeNoticeRow.
func (n *NotificationList) noticeWidgetForRow(row Row) core.Widget {
	kind, widget := noticeRowOrigin(row)
	if kind == noticeKindAuthored && widget != nil {
		n.styleNotice(widget)
		n.wireNoticeRow(widget, row)
		return widget
	}
	nd := n.noticeDataFromRow(row)
	w := NewNotice(n.ID()+".notice."+string(row.Key), nd.Body)
	// SetTitle, not a raw w.Title write: Notice caches Title into its
	// titleLabel's text (like Alert's title), which only SetTitle syncs.
	w.SetTitle(nd.Title)
	w.Icon = nd.Icon
	w.Severity = nd.Severity
	w.ActionLabel = nd.ActionLabel
	w.ActionURL = nd.ActionURL
	w.Meta = nd.Meta
	w.Unread = nd.Unread
	w.Dismissible = nd.Dismissible
	w.StyleRole = "Notice"
	n.styleNotice(w)
	n.wireNoticeRow(w, row)
	return w
}

// wireNoticeRow routes w's action/close signals to the list's own
// ActionTapped/Dismissed/Closed signals, keyed by row.
func (n *NotificationList) wireNoticeRow(w *Notice, row Row) {
	w.SubscribeActionTapped(func() {
		n.actionTap.Publish(RowActivated{Key: row.Key, Label: row.Label})
	})
	w.SubscribeClosed(func() { n.closeNoticeRow(row) })
}

// closeNoticeRow dismisses row regardless of origin: an authored Notice is
// detached, a posted item is removed, and a bound row writes through (or
// hides locally) exactly like Dismiss does for the List layout. Publishes
// Dismissed and the nullary Closed, then rebuilds the active presentation.
func (n *NotificationList) closeNoticeRow(row Row) {
	kind, widget := noticeRowOrigin(row)
	switch kind {
	case noticeKindAuthored:
		if widget != nil {
			for i, a := range n.authoredItems {
				if a.widget == widget {
					n.authoredItems = append(n.authoredItems[:i], n.authoredItems[i+1:]...)
					break
				}
			}
		}
	case noticeKindPosted:
		for i, p := range n.postedItems {
			if p.key == string(row.Key) {
				n.postedItems = append(n.postedItems[:i], n.postedItems[i+1:]...)
				break
			}
		}
	default: // bound source row
		if w := n.writer(); w != nil {
			_ = w.UpdateNotification(row.Key, map[string]any{n.DismissedField: clock.Now()})
		}
		if n.feed != nil {
			n.feed.hide(row.Key)
		}
	}
	n.dismissed.Publish(RowActivated{Key: row.Key, Label: row.Label})
	n.closedSig.Publish(struct{}{})
	n.rebuildConcat()
	n.Repaint()
}
