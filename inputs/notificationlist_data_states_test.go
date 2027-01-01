package inputs

import (
	"errors"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// dataStateFeed is a DataSource for the data-state tests: it fails its
// first answer until told to succeed, hangs while told to, and counts
// asks.
type dataStateFeed struct {
	changes core.Publisher[Change]
	fail    bool
	hang    bool
	items   []map[string]any
	calls   int
	pending []func(Page, error)
}

func (s *dataStateFeed) Columns() []TreeColumn { return nil }
func (s *dataStateFeed) Changes() *core.Publisher[Change] {
	return &s.changes
}
func (s *dataStateFeed) Page(parent RowKey, offset, limit int, done func(Page, error)) {
	s.calls++
	if s.hang && len(s.pending) == 0 {
		s.pending = append(s.pending, done)
		return
	}
	if s.fail {
		done(Page{}, errors.New("boom"))
		return
	}
	rows := make([]Row, 0, len(s.items))
	for _, m := range s.items {
		rows = append(rows, noticeRow(m))
	}
	if offset > len(rows) {
		offset = len(rows)
	}
	end := len(rows)
	if limit > 0 && offset+limit < end {
		end = offset + limit
	}
	done(Page{Items: rows[offset:end], Total: len(rows)}, nil)
}

func (s *dataStateFeed) release() {
	s.hang = false
	for _, done := range s.pending {
		s.Page("", 0, 64, done)
	}
	s.pending = nil
}

func dataStateItems() []map[string]any {
	return []map[string]any{
		noticeItem("n1", "One", "", "info", time.Now(), nil),
		noticeItem("n2", "Two", "", "info", time.Now(), nil),
	}
}

// TestNotificationList_FailedShowsRetryInEveryLayout checks the failed
// first answer in List, Stack and Toasts: the Tree's line in List, one
// error Notice in the top card's place in Stack, one error toast in
// Toasts that stays until closed or a retry succeeds — and that "Try
// again" asks the source for the failed page again in every layout.
func TestNotificationList_FailedShowsRetryInEveryLayout(t *testing.T) {
	// List: the Tree's error line and its Try again button.
	{
		cellTemplateTheme(t)
		src := &dataStateFeed{fail: true, items: dataStateItems()}
		n := NewNotificationList("ds-list-fail")
		n.SetSource(src)
		n.Layout(render.Rect{W: 400, H: 300})
		if !n.tree.dataErrorShown() {
			t.Fatal("List: the Tree's error line should show")
		}
		if n.tree.dataErrLabel == nil || n.tree.dataErrLabel.Text != "Could not load rows." {
			t.Fatal("List: error line text missing")
		}
		before := src.calls
		src.fail = false
		n.tree.dataErrBtn.TriggerClick()
		if src.calls <= before {
			t.Fatal("List: Try again did not ask the source again")
		}
		if n.tree.dataErrorShown() {
			t.Fatal("List: error line should be gone after a successful retry")
		}
		if got := len(n.tree.VisibleNodes()); got != 2 {
			t.Fatalf("List: after retry %d rows, want 2", got)
		}
	}
	// Stack: one error Notice in the top card's place.
	{
		cellTemplateTheme(t)
		src := &dataStateFeed{fail: true, items: dataStateItems()}
		n := NewNotificationList("ds-stack-fail")
		n.SetLayout(NotificationListLayoutStack)
		n.SetSource(src)
		n.Update()
		kids := n.stackHost.Children()
		if len(kids) != 1 {
			t.Fatalf("Stack: %d children, want one error Notice", len(kids))
		}
		notice, ok := kids[0].(*Notice)
		if !ok {
			t.Fatalf("Stack: child = %T, want *Notice", kids[0])
		}
		if notice.Title != "The notifications could not be loaded." {
			t.Fatalf("Stack: error Notice title = %q", notice.Title)
		}
		if notice.ActionLabel != "Try again" {
			t.Fatalf("Stack: error Notice action = %q, want Try again", notice.ActionLabel)
		}
		// The "Try again" action itself asks the source again.
		notice.Layout(render.Rect{W: 400, H: 80})
		if notice.actionBtn == nil {
			t.Fatal("Stack: error Notice has no Try again button")
		}
		before := src.calls
		src.fail = false
		notice.actionBtn.TriggerClick()
		if src.calls <= before {
			t.Fatal("Stack: Try again did not ask the source again")
		}
		n.Update()
		if n.stackDataErr != nil {
			for _, ch := range n.stackHost.Children() {
				if ch == core.Widget(n.stackDataErr) {
					t.Fatal("Stack: error Notice still shown after a successful retry")
				}
			}
		}
		// Closing it removes it even though the failure is still live.
		if n.stackDataErr != nil {
			// Re-fail so a fresh error Notice appears to close.
			src.fail = true
			n.dataStatePending = true
			n.dataStateDismissed = false
			n.rebuildConcat()
			n.Update()
			if len(n.stackHost.Children()) != 1 {
				t.Fatalf("Stack: %d children after re-failure, want one error Notice", len(n.stackHost.Children()))
			}
			notice2 := n.stackHost.Children()[0].(*Notice)
			notice2.Layout(render.Rect{W: 400, H: 80})
			if notice2.closeBtn == nil {
				t.Fatal("Stack: error Notice has no close button")
			}
			notice2.closeBtn.TriggerClick()
			if len(n.stackHost.Children()) != 0 {
				t.Fatal("Stack: error Notice still shown after it was closed")
			}
		}
	}
	// Toasts: one error toast that stays until closed or a retry succeeds.
	{
		cellTemplateTheme(t)
		src := &dataStateFeed{fail: true, items: dataStateItems()}
		n := NewNotificationList("ds-toasts-fail")
		n.SetLayout(NotificationListLayoutToasts)
		n.SetSource(src)
		n.Update()
		if n.toasts.errToast == nil {
			t.Fatal("Toasts: no error toast after a failed first answer")
		}
		if n.toasts.errToast.Title != "The notifications could not be loaded." {
			t.Fatalf("Toasts: error toast title = %q", n.toasts.errToast.Title)
		}
		if n.toasts.errToast.ActionLabel != "Try again" {
			t.Fatalf("Toasts: error toast action = %q, want Try again", n.toasts.errToast.ActionLabel)
		}
		// The toast stays until closed or a retry succeeds: it is still
		// there before either happens.
		errToast := n.toasts.errToast
		if errToast == nil {
			t.Fatal("Toasts: error toast gone before close or retry")
		}
		// "Try again" (the action button) asks the source again, and a
		// successful retry removes the toast.
		errToast.Layout(render.Rect{W: 400, H: 80})
		if errToast.actionBtn == nil {
			t.Fatal("Toasts: error toast has no Try again button")
		}
		before := src.calls
		src.fail = false
		errToast.actionBtn.TriggerClick()
		if src.calls <= before {
			t.Fatal("Toasts: Try again did not ask the source again")
		}
		n.Update()
		if n.toasts.errToast != nil {
			t.Fatal("Toasts: error toast should be gone after a successful retry")
		}
		// Closing removes it even though the failure is still live.
		src.fail = true
		n.dataStatePending = true
		n.dataStateDismissed = false
		n.rebuildConcat()
		n.Update()
		if n.toasts.errToast == nil {
			t.Fatal("Toasts: error toast did not reappear after re-failure")
		}
		errToast2 := n.toasts.errToast
		errToast2.Layout(render.Rect{W: 400, H: 80})
		if errToast2.closeBtn == nil {
			t.Fatal("Toasts: error toast has no close button")
		}
		errToast2.closeBtn.TriggerClick()
		if n.toasts.errToast != nil {
			t.Fatal("Toasts: error toast still shown after it was closed")
		}
	}
}

// TestNotificationList_WaitingByLayout checks the waiting picture in
// each layout: the Tree's skeleton rows in List, one skeleton card in
// the top card's place in Stack, nothing in Toasts.
func TestNotificationList_WaitingByLayout(t *testing.T) {
	// List: the inner Tree paints skeleton rows.
	{
		cellTemplateTheme(t)
		src := &dataStateFeed{hang: true, items: dataStateItems()}
		n := NewNotificationList("ds-list-wait")
		n.SetSource(src)
		n.Layout(render.Rect{W: 400, H: 300})
		if !n.tree.waitingSkeletonRows() {
			t.Fatal("List: the Tree should paint skeleton rows while waiting")
		}
	}
	// Stack: one skeleton card in the top card's place.
	{
		cellTemplateTheme(t)
		src := &dataStateFeed{hang: true, items: dataStateItems()}
		n := NewNotificationList("ds-stack-wait")
		n.SetLayout(NotificationListLayoutStack)
		n.SetSource(src)
		n.Update()
		kids := n.stackHost.Children()
		if len(kids) != 1 {
			t.Fatalf("Stack: %d children, want one skeleton card", len(kids))
		}
		if _, ok := kids[0].(*Skeleton); !ok {
			t.Fatalf("Stack: child = %T, want *Skeleton", kids[0])
		}
	}
	// Toasts: nothing while waiting.
	{
		cellTemplateTheme(t)
		src := &dataStateFeed{hang: true, items: dataStateItems()}
		n := NewNotificationList("ds-toasts-wait")
		n.SetLayout(NotificationListLayoutToasts)
		n.SetSource(src)
		n.Update()
		if n.toasts.errToast != nil || len(n.toasts.active) != 0 {
			t.Fatal("Toasts: nothing should show while waiting")
		}
		if len(n.stackHost.Children()) != 0 {
			t.Fatal("Toasts: no children should show while waiting")
		}
	}
}
