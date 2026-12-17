package inputs

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// toastNoticeWidgets returns the Notice children of the toast host in display
// order (newest first), skipping the footer row.
func toastNoticeWidgets(n *NotificationList) []*Notice {
	var out []*Notice
	for _, ch := range n.stackHost.Children() {
		if w, ok := ch.(*Notice); ok {
			out = append(out, w)
		}
	}
	return out
}

// toastFooterOf returns the footer row when the toast host has one.
func toastFooterOf(n *NotificationList) *toastFooter {
	children := n.stackHost.Children()
	if len(children) == 0 {
		return nil
	}
	footer, _ := children[len(children)-1].(*toastFooter)
	return footer
}

func toastFooterButton(t *testing.T, n *NotificationList, text string) *Button {
	t.Helper()
	footer := toastFooterOf(n)
	if footer == nil {
		t.Fatalf("no toast footer; want button %q", text)
	}
	for _, ch := range footer.Children() {
		if b, ok := ch.(*Button); ok && b.Text == text {
			return b
		}
	}
	t.Fatalf("toast footer has no button %q", text)
	return nil
}

func TestNotificationList_ToastsShowErrorEveryTime(t *testing.T) {
	n := NewNotificationList("toasts-show-error")
	n.AutoHideDuration = 2
	n.SetLayout(NotificationListLayoutToasts)

	n.ShowError("first")
	notices := toastNoticeWidgets(n)
	if len(notices) != 1 || notices[0].Body != "first" || notices[0].Severity != NoticeError {
		t.Fatalf("first ShowError = %v, want one Error toast 'first'", notices)
	}

	// Calling again while the toast shows replaces its content and restarts
	// its timeout (one tick before the second call is discarded).
	n.Update()
	n.ShowError("second")
	notices = toastNoticeWidgets(n)
	if len(notices) != 1 || notices[0].Body != "second" {
		t.Fatalf("second ShowError = %v, want one toast 'second'", notices)
	}
	n.Update()
	if len(toastNoticeWidgets(n)) != 1 {
		t.Fatal("second ShowError did not restart the timeout")
	}
	n.Update()
	if got := len(toastNoticeWidgets(n)); got != 0 {
		t.Fatalf("toast still shown after its timeout: %d", got)
	}
	if len(n.postedItems) != 0 {
		t.Errorf("timed-out posted item still in postedItems: %d", len(n.postedItems))
	}

	// It works again after the toast timed out.
	n.ShowError("third")
	notices = toastNoticeWidgets(n)
	if len(notices) != 1 || notices[0].Body != "third" {
		t.Fatalf("third ShowError = %v, want one toast 'third'", notices)
	}
}

func TestNotificationList_ToastsPutReplacesShowingKeyOnTopAndRestartsTimeout(t *testing.T) {
	n := NewNotificationList("toasts-put")
	n.AutoHideDuration = 3
	n.SetLayout(NotificationListLayoutToasts)

	n.Put("k1", NoticeData{Body: "one"})
	n.Put("k2", NoticeData{Body: "two"})
	n.Update() // both slots at tick 1

	n.Put("k1", NoticeData{Body: "one-new"})
	notices := toastNoticeWidgets(n)
	if len(notices) != 2 {
		t.Fatalf("toasts for k1/k2 = %d, want 2", len(notices))
	}
	if notices[0].Body != "one-new" || notices[1].Body != "two" {
		t.Fatalf("order after Put(k1) = [%q, %q], want [one-new, two]", notices[0].Body, notices[1].Body)
	}
	k1Count := 0
	for _, p := range n.postedItems {
		if p.key == "k1" {
			k1Count++
		}
	}
	if k1Count != 1 {
		t.Errorf("posted items for k1 = %d, want 1", k1Count)
	}
	// k2 had one tick before; two more expire it, while restarted k1 stays.
	n.Update()
	n.Update()
	notices = toastNoticeWidgets(n)
	if len(notices) != 1 || notices[0].Body != "one-new" {
		t.Fatalf("after 2 updates = %v, want k1 still shown (restarted) and k2 expired", notices)
	}
	n.Update()
	if len(toastNoticeWidgets(n)) != 0 {
		t.Fatal("restarted k1 did not expire after its full timeout")

	}
	// A Put of the same key after timeout arrives again.
	n.Put("k1", NoticeData{Body: "one-again"})
	notices = toastNoticeWidgets(n)
	if len(notices) != 1 || notices[0].Body != "one-again" {
		t.Fatalf("Put after timeout = %v, want one toast 'one-again'", notices)
	}
}

func TestNotificationList_ToastsPersistentSurvivesTimedExpiresAndLeavesPosted(t *testing.T) {
	n := NewNotificationList("toasts-persistent")
	n.AutoHideDuration = 2
	n.SetLayout(NotificationListLayoutToasts)

	keepKey := n.Post(NoticeData{Body: "keep", Persistent: true})
	tempKey := n.Post(NoticeData{Body: "temp"})
	for i := 0; i < 10*n.AutoHideDuration; i++ {
		n.Update()
	}
	notices := toastNoticeWidgets(n)
	if len(notices) != 1 || notices[0].Body != "keep" {
		t.Fatalf("after 10 timeouts = %v, want only persistent toast", notices)
	}
	if len(n.postedItems) != 1 || n.postedItems[0].key != keepKey {
		t.Fatalf("postedItems after timeout = %+v, want only %q", n.postedItems, keepKey)
	}
	for _, p := range n.postedItems {
		if p.key == tempKey {
			t.Fatalf("timed-out %q is still a posted item", tempKey)
		}
	}
}

func TestNotificationList_ToastsSetBodyTitleSeverityUpdateShowingToastInPlace(t *testing.T) {
	n := NewNotificationList("toasts-edit")
	n.AutoHideDuration = 2
	n.SetLayout(NotificationListLayoutToasts)
	n.ShowError("original")
	n.Update() // tick 1
	n.SetBody("edited")
	n.SetTitle("headline")
	n.SetSeverity(NoticeWarning)

	notices := toastNoticeWidgets(n)
	if len(notices) != 1 {
		t.Fatalf("toasts after edits = %d, want 1", len(notices))
	}
	got := notices[0]
	if got.Body != "edited" || got.Title != "headline" || got.Severity != NoticeWarning {
		t.Fatalf("edited toast = {%q, %q, %v}, want {edited, headline, Warning}", got.Body, got.Title, got.Severity)
	}
	n.Update()
	if len(toastNoticeWidgets(n)) != 0 {
		t.Fatal("in-place edit restarted the timeout")
	}
}

func TestNotificationList_ToastsExpandedShowLessCloseAllAndPromotion(t *testing.T) {
	n := NewNotificationList("toasts-expanded")
	n.MaxVisible = 3
	n.SetLayout(NotificationListLayoutToasts)
	var closed int
	n.SubscribeClosed(func() { closed++ })
	for i := 1; i <= 5; i++ {
		n.Put(fmt.Sprintf("k%d", i), NoticeData{Body: fmt.Sprintf("t%d", i), Persistent: true})
	}

	// Closing the newest shown toast gives the place to the newest folded one.
	n.layoutToastGeometry(render.Rect{W: 480, H: 360})
	newest := toastNoticeWidgets(n)[0]
	if newest.closeBtn == nil {
		t.Fatal("newest toast has no close button after layout")
	}
	newest.closeBtn.TriggerClick()
	if closed != 1 {
		t.Fatalf("Closed after one close = %d, want 1", closed)
	}
	notices := toastNoticeWidgets(n)
	want := []string{"t4", "t3", "t2"}
	if len(notices) != len(want) {
		t.Fatalf("shown after close = %d, want %d", len(notices), len(want))
	}
	for i, w := range want {
		if notices[i].Body != w {
			t.Errorf("after close order[%d] = %q, want %q", i, notices[i].Body, w)
		}
	}
	if footer := toastFooterButton(t, n, "+1 more"); footer == nil {
		t.Fatal("footer missing +1 more after promotion")
	}

	// "+N more" expands every held toast and swaps in Show less / Close all.
	toastFooterButton(t, n, "+1 more").TriggerClick()
	if !n.Expanded {
		t.Fatal("clicking +N more did not set Expanded")
	}
	if got := len(toastNoticeWidgets(n)); got != 4 {
		t.Fatalf("expanded toasts = %d, want 4 (one was closed)", got)
	}
	toastFooterButton(t, n, "Close all")
	toastFooterButton(t, n, "Show less").TriggerClick()
	if n.Expanded {
		t.Fatal("Show less did not clear Expanded")
	}
	if got := len(toastNoticeWidgets(n)); got != 3 {
		t.Fatalf("after Show less toasts = %d, want 3", got)
	}
	if toastFooterOf(n) == nil || len(toastFooterOf(n).Children()) != 1 || toastFooterOf(n).Children()[0].(*Button).Text != "+1 more" {
		t.Error("Show less did not restore the +N more footer")
	}

	// Close all closes every held toast (shown and folded) with Closed each.
	toastFooterButton(t, n, "+1 more").TriggerClick()
	toastFooterButton(t, n, "Close all").TriggerClick()
	if closed != 5 {
		t.Fatalf("Closed after Close all = %d, want 5", closed)
	}
	if got := len(toastNoticeWidgets(n)); got != 0 {
		t.Errorf("toasts after Close all = %d, want 0", got)
	}
	if n.Expanded {
		t.Error("Expanded still true after Close all")
	}
	if len(n.postedItems) != 0 {
		t.Errorf("postedItems after Close all = %d, want 0", len(n.postedItems))
	}
}

func TestNotificationList_ToastsBoundBatchKeepsSourceOrderAndTimeoutNeverWrites(t *testing.T) {
	src := &fakeNoticeSource{}
	n := NewNotificationList("toasts-bound")
	n.AutoHideDuration = 2
	n.SetSource(src)
	n.SetLayout(NotificationListLayoutToasts)

	src.items = []map[string]any{
		noticeItem("b1", "First", "body one", "info", time.Now(), nil),
		noticeItem("b2", "Second", "body two", "info", time.Now(), nil),
	}
	src.changes.Publish(Change{Kind: ChangeReload, Parent: ""})
	notices := toastNoticeWidgets(n)
	if len(notices) != 2 || notices[0].Title != "First" || notices[1].Title != "Second" {
		t.Fatalf("bound batch order = %v, want [First, Second] (first row on top)", notices)
	}
	for i := 0; i < 2; i++ {
		n.Update()
	}
	if got := len(toastNoticeWidgets(n)); got != 0 {
		t.Fatalf("bound toasts still shown after timeout: %d", got)
	}
	if len(src.updated) != 0 {
		t.Errorf("a bound toast timeout wrote to the source: %v", src.updated)
	}
}

func TestNotificationList_ToastsLongBodyWidthCapAndExpandedWheelScroll(t *testing.T) {
	tok := theme.Active().Tokens
	capW := tok.Space(140)
	pad := tok.Space(theme.ScreenMarginUnits)

	n := NewNotificationList("toasts-wide")
	n.SetLayout(NotificationListLayoutToasts)
	n.Post(NoticeData{Body: strings.Repeat("a long notification body ", 40), Dismissible: true})
	wide := render.Rect{W: 2000, H: 400}
	n.layoutToastGeometry(wide)
	toast := toastNoticeWidgets(n)[0]
	if toast.Bounds().W > capW {
		t.Errorf("wide toast width = %d, want <= Space(140) %d", toast.Bounds().W, capW)
	}
	narrow := render.Rect{W: 240, H: 400}
	n.layoutToastGeometry(narrow)
	if toast.Bounds().W > narrow.W-2*pad {
		t.Errorf("narrow toast width = %d, want <= screen less margins %d", toast.Bounds().W, narrow.W-2*pad)
	}

	// Expanded list taller than the window: toasts scroll by wheel, footer
	// stays inside the window.
	sc := NewNotificationList("toasts-scroll")
	sc.MaxVisible = 3
	sc.SetLayout(NotificationListLayoutToasts)
	for i := 1; i <= 8; i++ {
		sc.Put(fmt.Sprintf("s%d", i), NoticeData{
			Body:       fmt.Sprintf("row %d %s", i, strings.Repeat("filler ", 12)),
			Persistent: true,
		})
	}
	toastFooterButton(t, sc, "+5 more").TriggerClick()
	if !sc.Expanded || len(toastNoticeWidgets(sc)) != 8 {
		t.Fatalf("expanded scroll list: expanded=%v toasts=%d, want true/8", sc.Expanded, len(toastNoticeWidgets(sc)))
	}
	screen := render.Rect{W: 480, H: 260}
	sc.Layout(screen)
	geo := sc.layoutToastGeometry(screen)
	if !geo.overflow || geo.maxScroll <= 0 {
		t.Fatalf("tall expanded list: overflow=%v maxScroll=%d, want overflow", geo.overflow, geo.maxScroll)
	}
	if geo.footer.Y < pad || geo.footer.Y+geo.footer.H > screen.H-pad {
		t.Errorf("footer rect %+v not inside screen margins of %d", geo.footer, screen.H)
	}
	beforeY := toastNoticeWidgets(sc)[0].Bounds().Y
	sc.OnWheel(&core.WheelEvent{DY: -1})
	if sc.toasts.scrollY <= 0 {
		t.Fatalf("wheel did not scroll toasts: scrollY=%d", sc.toasts.scrollY)
	}
	geoAfter := sc.layoutToastGeometry(screen)
	if toastNoticeWidgets(sc)[0].Bounds().Y >= beforeY {
		t.Errorf("first toast did not scroll up: y=%d, want < %d", toastNoticeWidgets(sc)[0].Bounds().Y, beforeY)
	}
	if geoAfter.footer.Y < pad || geoAfter.footer.Y+geoAfter.footer.H > screen.H-pad {
		t.Errorf("footer moved out of view after scroll: %+v", geoAfter.footer)
	}
}
