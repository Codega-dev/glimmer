package inputs

import (
	"image"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// emptyFeedSource builds an empty SliceSource feed for the empty-state tests.
func emptyFeedSource() *SliceSource[map[string]any] {
	return &SliceSource[map[string]any]{
		Items: []map[string]any{},
		Key:   func(m map[string]any) RowKey { return RowKey(notificationStr(m["id"])) },
		Row:   noticeRow,
	}
}

// notificationEmptyState returns the list's owned EmptyState and whether
// Children lists it now.
func notificationEmptyState(n *NotificationList) (*EmptyState, bool) {
	e, _ := core.FindByID(n, n.ID()+"-empty").(*EmptyState)
	if e == nil {
		return nil, false
	}
	for _, ch := range n.Children() {
		if ch == core.Widget(e) {
			return e, true
		}
	}
	return e, false
}

func TestNotificationList_EmptyStateHiddenWithoutTitleKeepsLabel(t *testing.T) {
	cellTemplateTheme(t)
	n := NewNotificationList("feed")
	n.SetSource(emptyFeedSource())
	n.Update()
	n.Layout(render.Rect{X: 0, Y: 0, W: 560, H: 300})

	if !n.empty.IsVisible() {
		t.Fatal("empty feed without EmptyTitle shows no empty label, want today's muted label")
	}
	if got := n.empty.Text; got != "No notifications" {
		t.Fatalf("empty text = %q, want No notifications", got)
	}
	if e, listed := notificationEmptyState(n); e != nil && listed {
		t.Fatalf("empty state listed in Children without EmptyTitle")
	}
	if n.emptyStateShown() {
		t.Fatalf("emptyStateShown with EmptyTitle empty")
	}
}

func TestNotificationList_EmptyStateShownWhenEmpty(t *testing.T) {
	cellTemplateTheme(t)
	n := NewNotificationList("feed")
	n.EmptyTitle = "All caught up"
	n.EmptyHint = "Nothing to see here"
	n.EmptyAction = "Refresh"
	n.SetSource(emptyFeedSource())
	n.Update()
	n.Layout(render.Rect{X: 0, Y: 0, W: 560, H: 300})

	if !n.emptyStateShown() {
		t.Fatal("empty feed with EmptyTitle shows no empty state")
	}
	if n.empty.IsVisible() {
		t.Fatal("muted empty label still visible while the empty state shows")
	}
	e, listed := notificationEmptyState(n)
	if e == nil || !listed {
		t.Fatalf("empty state %v, in Children %v, want built and listed", e != nil, listed)
	}
	if e.Title != "All caught up" {
		t.Errorf("empty title = %q, want All caught up", e.Title)
	}
	owned := false
	for _, w := range n.AllChildren() {
		if w == core.Widget(e) {
			owned = true
			break
		}
	}
	if !owned {
		t.Error("AllChildren does not list the owned empty state")
	}
}

func TestNotificationList_EmptyStateNotWhileLoading(t *testing.T) {
	cellTemplateTheme(t)
	n := NewNotificationList("feed")
	n.EmptyTitle = "All caught up"
	n.SetSource(emptyFeedSource())
	// Before the first Update the page has not landed: neither the label
	// nor the state shows.
	if n.emptyStateShown() {
		t.Fatal("empty state shown before the first page landed")
	}
	if n.empty.IsVisible() {
		t.Fatal("empty label shown before the first page landed")
	}
	if _, listed := notificationEmptyState(n); listed {
		t.Fatal("empty state listed before the first page landed")
	}
	n.Update()
	n.Layout(render.Rect{X: 0, Y: 0, W: 560, H: 300})
	if !n.emptyStateShown() {
		t.Fatal("empty state not shown once the first page landed empty")
	}
}

func TestNotificationList_EmptyStateHiddenWithContent(t *testing.T) {
	n, _ := feedFixture(t, time.Now(),
		noticeItem("n1", "Hello", "World.", "info", time.Now(), nil))
	n.EmptyTitle = "All caught up"
	n.Update()
	n.Layout(render.Rect{X: 0, Y: 0, W: 560, H: 300})

	if n.emptyStateShown() {
		t.Fatal("empty state shown while the feed holds rows")
	}
	if n.empty.IsVisible() {
		t.Fatal("empty label shown while the feed holds rows")
	}
	if _, listed := notificationEmptyState(n); listed {
		t.Fatal("empty state listed while the feed holds rows")
	}
}

func TestNotificationList_EmptyStateHidesWhenContentArrives(t *testing.T) {
	cellTemplateTheme(t)
	n := NewNotificationList("feed")
	n.EmptyTitle = "All caught up"
	n.SetSource(emptyFeedSource())
	n.Update()
	n.Layout(render.Rect{X: 0, Y: 0, W: 560, H: 300})
	e, listed := notificationEmptyState(n)
	if e == nil || !listed {
		t.Fatalf("empty state %v, listed %v before content arrives, want shown", e != nil, listed)
	}
	n.SetSource(&SliceSource[map[string]any]{
		Items: []map[string]any{noticeItem("n1", "Hello", "World.", "info", time.Now(), nil)},
		Key:   func(m map[string]any) RowKey { return RowKey(notificationStr(m["id"])) },
		Row:   noticeRow,
	})
	n.Update()
	n.Layout(render.Rect{X: 0, Y: 0, W: 560, H: 300})
	if n.emptyStateShown() {
		t.Fatal("empty state still shown after content arrived")
	}
	if _, listed := notificationEmptyState(n); listed {
		t.Fatal("empty state still listed after content arrived")
	}
	// The Tree still owns the widget for the next empty spell.
	owned := false
	for _, w := range n.AllChildren() {
		if w == core.Widget(e) {
			owned = true
			break
		}
	}
	if !owned {
		t.Error("AllChildren no longer lists the owned empty state after content arrived")
	}
}

func TestNotificationList_EmptyStateActionPublishes(t *testing.T) {
	cellTemplateTheme(t)
	n := NewNotificationList("feed")
	n.EmptyTitle = "All caught up"
	n.EmptyAction = "Refresh"
	n.SetSource(emptyFeedSource())
	n.Update()
	n.Layout(render.Rect{X: 0, Y: 0, W: 560, H: 300})

	got := 0
	unsub := n.SubscribeEmptyAction(func() { got++ })
	defer unsub()
	btn, ok := core.FindByID(n, "feed-empty-action").(*Button)
	if !ok {
		t.Fatal("no feed-empty-action button")
	}
	if !btn.IsVisible() {
		t.Fatal("action button hidden with EmptyAction set")
	}
	btn.TriggerClick()
	if got != 1 {
		t.Fatalf("EmptyAction published %d times after one click, want 1", got)
	}
}

func TestNotificationList_EmptyStateBoundsInside(t *testing.T) {
	cellTemplateTheme(t)
	n := NewNotificationList("feed")
	n.EmptyTitle = "All caught up"
	n.EmptyHint = "Nothing to see here"
	n.EmptyAction = "Refresh"
	n.SetSource(emptyFeedSource())
	n.Update()
	rect := render.Rect{X: 0, Y: 0, W: 560, H: 300}
	n.Layout(rect)

	e, listed := notificationEmptyState(n)
	if e == nil || !listed {
		t.Fatal("empty state not listed for the bounds check")
	}
	eb, outer := e.Bounds(), n.Bounds()
	if eb.W <= 0 || eb.H <= 0 {
		t.Fatalf("empty state bounds empty: %+v", eb)
	}
	if eb.X < outer.X || eb.Y < outer.Y || eb.Right() > outer.Right() || eb.Bottom() > outer.Bottom() {
		t.Fatalf("empty state %+v escapes the widget %+v", eb, outer)
	}
}

func TestNotificationList_EmptyStateNeverInToasts(t *testing.T) {
	cellTemplateTheme(t)
	n := NewNotificationList("feed")
	n.EmptyTitle = "All caught up"
	n.SetSource(emptyFeedSource())
	n.Update()
	n.SetLayout(NotificationListLayoutToasts)
	n.Update()
	n.Layout(render.Rect{X: 0, Y: 0, W: 560, H: 300})

	if n.emptyStateShown() {
		t.Fatal("empty state shown in the Toasts layout")
	}
	if _, listed := notificationEmptyState(n); listed {
		t.Fatal("empty state listed in the Toasts layout")
	}
}

// TestNotificationList_EmptyStateDrawPaints draws the list and checks the
// empty state actually paints: with EmptyTitle set the body must carry ink
// beyond the background inside the state's bounds. This guards the Draw
// path directly — Children membership and bounds alone cannot catch a state
// that is laid out but never drawn (the promoted BaseWidget.Draw reads
// BaseWidget.Children, not the override).
func TestNotificationList_EmptyStateDrawPaints(t *testing.T) {
	cellTemplateTheme(t)
	n := NewNotificationList("feed")
	n.EmptyTitle = "All caught up"
	n.EmptyHint = "Nothing to see here"
	n.EmptyAction = "Refresh"
	n.SetSource(emptyFeedSource())
	n.Update()
	rect := render.Rect{X: 0, Y: 0, W: 560, H: 300}
	n.Layout(rect)

	e, listed := notificationEmptyState(n)
	if e == nil || !listed {
		t.Fatal("empty state not listed for the draw check")
	}
	tok := theme.Active().Tokens
	surf := canvas.NewCPUSurface(rect.W, rect.H)
	surf.FillRect(image.Rect(0, 0, rect.W, rect.H), tok.Surface)
	n.Draw(surf)
	img := surf.Image()
	eb := e.Bounds()
	dist := func(a, b uint8) int {
		if a > b {
			return int(a - b)
		}
		return int(b - a)
	}
	bg := tok.Surface
	painted := false
	for y := eb.Y; y < eb.Bottom() && !painted; y++ {
		for x := eb.X; x < eb.Right(); x++ {
			c := img.RGBAAt(x, y)
			d := dist(c.R, bg.R)
			if v := dist(c.G, bg.G); v > d {
				d = v
			}
			if v := dist(c.B, bg.B); v > d {
				d = v
			}
			if d > 8 {
				painted = true
				break
			}
		}
	}
	if !painted {
		t.Fatalf("empty state bounds %+v show no ink over the background: Draw left the state unpainted", eb)
	}
}
