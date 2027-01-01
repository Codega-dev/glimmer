package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
)

// dataStateWaiting reports whether the list's first answer is still
// outstanding: a source is bound, no data has ever arrived, and the
// inner Tree still reports waiting. The List layout shows the Tree's
// skeleton rows; the Stack layout shows one skeleton card; the Toasts
// layout shows nothing.
// dataStateWaiting reports whether the list's first answer is still
// outstanding. The inner Tree is only bound through the List layout's
// rebuild, so Stack/Toasts decide from their own first concat fetch:
// dataStatePending is set on SetSource and cleared by the first
// successful or failed FetchAll answer.
func (n *NotificationList) dataStateWaiting() bool {
	if n.src == nil || n.tree == nil {
		return false
	}
	if n.ListLayout == NotificationListLayoutList {
		st, _ := n.tree.DataState()
		return st == data.StateWaiting
	}
	return n.dataStatePending
}

// dataStatePending marks the Stack/Toasts first concat fetch as
// outstanding: set on SetSource, cleared by the first answer (rows or
// error) from FetchAll.

// dataStateFailed reports whether the list's first answer failed. In
// the List layout the inner Tree reports failed; in Stack/Toasts the
// first concat fetch's error is recorded on the list. The List layout
// shows the Tree's error line; the Stack layout shows one error Notice
// in the top card's place; the Toasts layout shows one error toast.
func (n *NotificationList) dataStateFailed() bool {
	if n.src == nil || n.tree == nil {
		return false
	}
	if n.ListLayout == NotificationListLayoutList {
		st, _ := n.tree.DataState()
		return st == data.StateFailed
	}
	return n.dataStateFailedErr != ""
}

// dataStateError is the error text the Stack/Toasts error Notice shows,
// or "" when there is no error.
func (n *NotificationList) dataStateError() string {
	if n.ListLayout == NotificationListLayoutList {
		if _, err := n.tree.DataState(); err != nil {
			return err.Error()
		}
		return ""
	}
	return n.dataStateFailedErr
}

// noteDataStateAnswer records the first concat answer for Stack/Toasts:
// a successful answer clears pending and any recorded failure; an
// error answer clears pending and records the failure.
func (n *NotificationList) noteDataStateAnswer(err error) {
	if n.ListLayout == NotificationListLayoutList {
		return
	}
	n.dataStatePending = false
	if err != nil {
		n.dataStateFailedErr = err.Error()
	} else {
		n.dataStateFailedErr = ""
	}
}

// RetryFailedPages asks the source for the failed first page again, in
// every layout. In the List layout the inner Tree's RetryFailedPages
// retries the failed page; in Stack and Toasts the concat rebuild
// re-asks the bound source through FetchAll.
func (n *NotificationList) RetryFailedPages() {
	if n.tree != nil {
		n.tree.RetryFailedPages()
	}
	n.rebuildConcat()
	n.Repaint()
}

// stackSkeletonCard returns the Stack layout's waiting Skeleton card.
func (n *NotificationList) stackSkeletonCard() *Skeleton {
	if n.stackDataSk == nil {
		n.stackDataSk = NewSkeleton(n.ID() + ".data-loading")
		n.stackDataSk.Variant = SkeletonRounded
		n.stackDataSk.HeightUnits = 20
		n.stackDataSk.SetParent(n.stackHost)
	}
	return n.stackDataSk
}

// stackErrorNotice returns the Stack layout's failed-first-answer Notice:
// "The notifications could not be loaded." with a "Try again" action.
func (n *NotificationList) stackErrorNotice() *Notice {
	if n.stackDataErr == nil {
		n.stackDataErr = NewNotice(n.ID()+".data-error", "The notifications could not be loaded.")
		n.stackDataErr.SetTitle("The notifications could not be loaded.")
		n.stackDataErr.Severity = NoticeError
		n.stackDataErr.ActionLabel = "Try again"
		n.stackDataErr.Dismissible = true
		n.stackDataErr.StyleRole = "Notice"
		n.styleNotice(n.stackDataErr)
		n.stackDataErr.SubscribeActionTapped(func() { n.RetryFailedPages() })
		n.stackDataErr.SubscribeClosed(func() {
			n.dataStateDismissed = true
			n.syncStackDataState()
			n.Repaint()
		})
		n.stackDataErr.SetParent(n.stackHost)
	}
	if errText := n.dataStateError(); errText != "" {
		n.stackDataErr.SetBody(errText)
	}
	return n.stackDataErr
}

// toastsErrorNotice returns the Toasts layout's error toast: the same
// text and "Try again" action, persistent until closed or a retry
// succeeds.
func (n *NotificationList) toastsErrorNotice() *Notice {
	if n.toastsDataErr == nil {
		n.toastsDataErr = NewNotice(n.ID()+".toasts-error", "The notifications could not be loaded.")
		n.toastsDataErr.SetTitle("The notifications could not be loaded.")
		n.toastsDataErr.Severity = NoticeError
		n.toastsDataErr.ActionLabel = "Try again"
		n.toastsDataErr.Dismissible = true
		n.toastsDataErr.StyleRole = "Notice"
		n.styleNotice(n.toastsDataErr)
		n.toastsDataErr.SubscribeActionTapped(func() { n.RetryFailedPages() })
		n.toastsDataErr.SubscribeClosed(func() {
			n.dataStateDismissed = true
			n.syncToastsDataState()
			n.Repaint()
		})
		n.toastsDataErr.SetParent(n.stackHost)
	}
	if errText := n.dataStateError(); errText != "" {
		n.toastsDataErr.SetBody(errText)
	}
	return n.toastsDataErr
}

// syncStackDataState mounts the Stack layout's waiting skeleton card or
// failed Notice in the top card's place, and drops them once the first
// answer lands. It runs after every stack rebuild.
func (n *NotificationList) syncStackDataState() {
	if n.ListLayout != NotificationListLayoutStack {
		return
	}
	// Drop the state widgets first; the rebuild mounts them again only
	// while their state still holds.
	for _, w := range []core.Widget{n.stackDataSk, n.stackDataErr} {
		if w != nil {
			n.stackHost.RemoveChild(w)
		}
	}
	switch {
	case n.dataStateWaiting():
		n.stackHost.AddChild(n.stackSkeletonCard())
	case n.dataStateFailed() && !n.dataStateDismissed:
		n.stackHost.AddChild(n.stackErrorNotice())
	}
}

// syncToastsDataState mounts the Toasts layout's error toast while the
// first answer has failed, and drops it once a retry succeeds. While
// waiting, Toasts shows nothing.
func (n *NotificationList) syncToastsDataState() {
	if n.ListLayout != NotificationListLayoutToasts {
		return
	}
	if n.dataStateFailed() && !n.dataStateDismissed {
		if n.toastsDataErr == nil {
			n.toastsDataErr = n.toastsErrorNotice()
		}
		// Mount it as a stackHost child only while it is not already one:
		// AddChild on a mounted child would duplicate it.
		mounted := false
		for _, ch := range n.stackHost.Children() {
			if ch == core.Widget(n.toastsDataErr) {
				mounted = true
				break
			}
		}
		if !mounted {
			n.stackHost.AddChild(n.toastsDataErr)
		}
		n.toasts.errToast = n.toastsDataErr
		return
	}
	n.toasts.errToast = nil
	if n.toastsDataErr != nil {
		n.stackHost.RemoveChild(n.toastsDataErr)
	}
}
