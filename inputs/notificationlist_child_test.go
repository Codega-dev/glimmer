package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// TestNotificationListAddChildNoticeShowsRow pins the routing: a *Notice
// handed to AddChild is an authored notice — it shows as a row through
// AddNotice, never lands in the BaseWidget child list the list never lays
// out, and RemoveChild undoes it.
func TestNotificationListAddChildNoticeShowsRow(t *testing.T) {
	cellTemplateTheme(t)
	n := NewNotificationList("nl")
	w := NewNotice("nl.saved", "Saved. 3 rows updated.")
	n.AddChild(w)
	n.Update()
	if got := len(n.tree.VisibleNodes()); got != 1 {
		t.Fatalf("visible rows after AddChild(notice) = %d, want 1", got)
	}
	for _, ch := range n.BaseWidget.Children() {
		if ch == core.Widget(w) {
			t.Fatal("AddChild(notice) put the notice in the BaseWidget child list; it must route to AddNotice")
		}
	}
	n.RemoveChild(w)
	n.Update()
	if got := len(n.tree.VisibleNodes()); got != 0 {
		t.Fatalf("visible rows after RemoveChild(notice) = %d, want 0", got)
	}
}

// TestNotificationListAddChildNoticeInStack pins the same routing in the
// Stack layout: the authored notice reaches stackHost through the source
// rebuild, and RemoveChild detaches it again.
func TestNotificationListAddChildNoticeInStack(t *testing.T) {
	cellTemplateTheme(t)
	n := NewNotificationList("nl")
	n.SetLayout(NotificationListLayoutStack)
	w := NewNotice("nl.saved", "Saved. 3 rows updated.")
	n.AddChild(w)
	n.Update()
	children := n.stackHost.Children()
	if len(children) != 1 || children[0] != core.Widget(w) {
		t.Fatalf("stackHost children after AddChild(notice) = %d, want [%v]", len(children), w)
	}
	n.RemoveChild(w)
	n.Update()
	if got := len(n.stackHost.Children()); got != 0 {
		t.Fatalf("stackHost children after RemoveChild(notice) = %d, want 0", got)
	}
}

// TestNotificationListBuildChromeStaysBaseChildren pins the other side of
// the routing: Build's own chrome keeps reaching the BaseWidget child
// list, and a non-Notice child still appends there — the Notice routing
// changes nothing else.
func TestNotificationListBuildChromeStaysBaseChildren(t *testing.T) {
	cellTemplateTheme(t)
	n := NewNotificationList("nl")
	base := n.BaseWidget.Children()
	for _, want := range []core.Widget{n.tree, n.empty, n.stackHost} {
		found := false
		for _, ch := range base {
			if ch == want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("Build chrome %v is missing from BaseWidget.Children()", want)
		}
	}
	l := NewLabel("x", "x")
	n.AddChild(l)
	base = n.BaseWidget.Children()
	if len(base) == 0 || base[len(base)-1] != core.Widget(l) {
		t.Fatal("AddChild of a non-Notice must append to BaseWidget.Children()")
	}
}
