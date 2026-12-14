package inputs

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/clock"
)

// TestNotificationStampReadsTheClock: an item dated 2 hours before the
// pinned clock stamps the relative text formatRelativeTime gives for
// 2 hours.
func TestNotificationStampReadsTheClock(t *testing.T) {
	pinned := time.Date(2026, time.May, 28, 12, 0, 0, 0, time.UTC)
	t.Cleanup(clock.Set(clock.Fixed(pinned)))
	cellTemplateTheme(t)

	created := pinned.Add(-2 * time.Hour)
	items := []map[string]any{
		noticeItem("n1", "Server rebooted", "The server came back clean.", "warning", created, nil),
	}
	n := NewNotificationList("feed")
	n.SetSource(&SliceSource[map[string]any]{
		Items: items,
		Key:   func(m map[string]any) RowKey { return RowKey(notificationStr(m["id"])) },
		Row:   noticeRow,
	})
	n.Update()

	node := noticeNode(t, n, "n1")
	body := n.tree.cellFor(node, notificationBodyCol)
	if body == nil {
		t.Fatal("body cell is nil")
	}
	want := formatRelativeTime(pinned, created)
	if want != "2h" {
		t.Fatalf("formatRelativeTime(pinned, pinned-2h) = %q, want %q", want, "2h")
	}
	if findLabelText(body, want) == nil {
		t.Errorf("body cell has no time label %q", want)
	}
}
