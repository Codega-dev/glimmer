package inputs

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// ── Stack ──────────────────────────────────────────────────────────────────

func TestNotificationList_StackMaxVisibleShowsOverflowButtonFromTotal(t *testing.T) {
	cellTemplateTheme(t)
	n := NewNotificationList("stack-overflow")
	n.SetLayout(NotificationListLayoutStack)
	n.MaxVisible = 2
	items := []map[string]any{
		noticeItem("n1", "One", "", "info", time.Now(), nil),
		noticeItem("n2", "Two", "", "info", time.Now(), nil),
		noticeItem("n3", "Three", "", "info", time.Now(), nil),
	}
	n.SetSource(&SliceSource[map[string]any]{
		Items: items,
		Key:   func(m map[string]any) RowKey { return RowKey(notificationStr(m["id"])) },
		Row:   noticeRow,
	})
	n.Update()

	children := n.stackHost.Children()
	if len(children) != 3 {
		t.Fatalf("stack children = %d, want 3 (2 notices + overflow button)", len(children))
	}
	btn, ok := children[2].(*Button)
	if !ok || btn.Text != "+1 more" {
		t.Fatalf("overflow child = %+v, want a '+1 more' button", children[2])
	}

	btn.TriggerClick()
	children = n.stackHost.Children()
	if len(children) != 3 {
		t.Fatalf("expanded stack children = %d, want 3 (every notice, no overflow button)", len(children))
	}
	for _, ch := range children {
		if _, ok := ch.(*Notice); !ok {
			t.Errorf("expanded stack child = %T, want *Notice", ch)
		}
	}
}

func TestNotificationList_StackSingleItemBehavesLikeBanner(t *testing.T) {
	cellTemplateTheme(t)
	n := NewNotificationList("stack-banner")
	n.SetLayout(NotificationListLayoutStack)
	var closed int
	n.SubscribeClosed(func() { closed++ })

	n.ShowError("Something broke")
	if got := n.BodyText(); got != "Something broke" {
		t.Fatalf("BodyText = %q, want %q", got, "Something broke")
	}
	children := n.stackHost.Children()
	if len(children) != 1 {
		t.Fatalf("stack children = %d, want 1", len(children))
	}
	notice, ok := children[0].(*Notice)
	if !ok {
		t.Fatalf("child = %T, want *Notice", children[0])
	}
	if notice.Severity != NoticeError {
		t.Errorf("Severity = %v, want NoticeError", notice.Severity)
	}

	sz := n.Measure(render.Constraints{MaxW: 400, MaxH: 400})
	if sz.W == 0 || sz.H == 0 {
		t.Fatalf("open banner Measure = %+v, want nonzero", sz)
	}

	n.Hide()
	sz = n.Measure(render.Constraints{MaxW: 400, MaxH: 400})
	if sz.W != 0 || sz.H != 0 {
		t.Errorf("hidden banner Measure = %+v, want zero", sz)
	}
	n.Show()

	notice = n.stackHost.Children()[0].(*Notice)
	notice.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 80})
	if notice.closeBtn == nil {
		t.Fatal("ShowError's posted item should be Dismissible, with a close button")
	}
	notice.closeBtn.TriggerClick()
	if closed != 1 {
		t.Fatalf("Closed fired %d times, want 1", closed)
	}
	sz = n.Measure(render.Constraints{MaxW: 400, MaxH: 400})
	if sz.W != 0 || sz.H != 0 {
		t.Errorf("Measure after closing the only item = %+v, want zero", sz)
	}
}

// ── Toasts ───────────────────────────────────────────────────────────────

func TestNotificationList_ToastsMeasureZeroAndOnlyShowPostMountArrivals(t *testing.T) {
	n := NewNotificationList("toasts-mount")
	n.Post(NoticeData{Body: "before mount", Severity: NoticeInfo})
	n.SetLayout(NotificationListLayoutToasts) // mounts: "before mount" is marked seen, not shown

	if len(n.stackHost.Children()) != 0 {
		t.Fatalf("initial load showed %d toasts, want 0 (never toast the initial load)", len(n.stackHost.Children()))
	}

	n.Post(NoticeData{Body: "after mount", Severity: NoticeWarning})
	children := n.stackHost.Children()
	if len(children) != 1 {
		t.Fatalf("post-mount arrival showed %d toasts, want 1", len(children))
	}
	notice := children[0].(*Notice)
	if notice.Body != "after mount" {
		t.Errorf("toast body = %q, want %q", notice.Body, "after mount")
	}

	sz := n.Measure(render.Constraints{MaxW: 400, MaxH: 400})
	if sz.W != 0 || sz.H != 0 {
		t.Errorf("Toasts Measure = %+v, want zero even with an active toast", sz)
	}
}

func TestNotificationList_ToastsQueuePastMaxVisible(t *testing.T) {
	n := NewNotificationList("toasts-queue")
	n.SetLayout(NotificationListLayoutToasts) // mounts with nothing posted yet
	n.MaxVisible = 2

	n.Post(NoticeData{Body: "a"})
	n.Post(NoticeData{Body: "b"})
	n.Post(NoticeData{Body: "c"})

	if got := len(n.stackHost.Children()); got != 2 {
		t.Fatalf("active toasts = %d, want 2 (MaxVisible)", got)
	}
	if got := len(n.toasts.queue); got != 1 {
		t.Fatalf("queued toasts = %d, want 1", got)
	}
}

func TestNotificationList_ToastsExpireWithoutWritingToSource(t *testing.T) {
	n := NewNotificationList("toasts-expire")
	n.AutoHideDuration = 3
	src := &fakeNoticeSource{}
	n.SetSource(src)
	n.SetLayout(NotificationListLayoutToasts) // mounts over the empty source

	n.Post(NoticeData{Body: "x"})
	if len(n.stackHost.Children()) != 1 {
		t.Fatalf("toast did not appear after Post")
	}

	for i := 0; i < 3; i++ {
		n.Update()
	}
	if len(n.stackHost.Children()) != 0 {
		t.Fatalf("toast still active after AutoHideDuration frames")
	}
	if len(src.updated) != 0 {
		t.Errorf("expiry wrote to the source: updated = %v, want none", src.updated)
	}
}

func TestNotificationList_ToastsPauseOnHover(t *testing.T) {
	n := NewNotificationList("toasts-hover")
	n.AutoHideDuration = 2
	n.SetLayout(NotificationListLayoutToasts)
	n.Post(NoticeData{Body: "hover-me"})

	if len(n.toasts.active) != 1 {
		t.Fatalf("active toasts = %d, want 1", len(n.toasts.active))
	}
	notice := n.toasts.active[0].widget
	notice.OnHover(&core.HoverEvent{Entered: true})

	for i := 0; i < 5; i++ {
		n.Update()
	}
	if len(n.stackHost.Children()) != 1 {
		t.Fatalf("hovered toast expired despite the hover pause")
	}

	notice.OnHover(&core.HoverEvent{Entered: false})
	for i := 0; i < 2; i++ {
		n.Update()
	}
	if len(n.stackHost.Children()) != 0 {
		t.Fatalf("toast did not expire once hover ended and ticks caught up")
	}
}

// ── Dismiss / Closed wiring shared by Stack and Toasts ────────────────────

func TestNotificationList_ClosingSourceRowWritesThroughAndPublishesClosed(t *testing.T) {
	cellTemplateTheme(t)
	n := NewNotificationList("stack-close")
	n.SetLayout(NotificationListLayoutStack)
	src := &fakeNoticeSource{items: []map[string]any{
		noticeItem("n1", "Hello", "", "info", time.Now(), nil),
	}}
	n.SetSource(src)
	n.Update()

	var dismissed, closedCount int
	n.SubscribeDismissed(func(RowActivated) { dismissed++ })
	n.SubscribeClosed(func() { closedCount++ })

	children := n.stackHost.Children()
	if len(children) != 1 {
		t.Fatalf("stack children = %d, want 1", len(children))
	}
	notice := children[0].(*Notice)
	notice.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 80})
	if notice.closeBtn == nil {
		t.Fatal("a bound-source Notice should be Dismissible, with a close button")
	}
	notice.closeBtn.TriggerClick()

	if dismissed != 1 || closedCount != 1 {
		t.Fatalf("dismissed=%d closed=%d, want 1/1", dismissed, closedCount)
	}
	if len(src.updated) != 1 || src.updated[0] != "n1" {
		t.Errorf("source updates = %v, want [n1]", src.updated)
	}
}

// ── Source ordering ────────────────────────────────────────────────────────

func TestNotificationList_AuthoredChildrenRenderBeforePostedAndSourceRows(t *testing.T) {
	cellTemplateTheme(t)
	n := NewNotificationList("stack-order")
	n.SetLayout(NotificationListLayoutStack)

	authored := NewNotice("stack-order.authored", "Authored body")
	authored.Title = "Authored"
	n.AddNotice(authored)
	n.Post(NoticeData{Title: "Posted", Body: "Posted body"})
	n.SetSource(&SliceSource[map[string]any]{
		Items: []map[string]any{noticeItem("n1", "Source", "Source body", "info", time.Now(), nil)},
		Key:   func(m map[string]any) RowKey { return RowKey(notificationStr(m["id"])) },
		Row:   noticeRow,
	})
	n.Update()

	children := n.stackHost.Children()
	if len(children) != 3 {
		t.Fatalf("stack children = %d, want 3", len(children))
	}
	want := []string{"Authored", "Posted", "Source"}
	for i, w := range want {
		got := children[i].(*Notice).Title
		if got != w {
			t.Errorf("order[%d] = %q, want %q", i, got, w)
		}
	}
}
