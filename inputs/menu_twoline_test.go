package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
)

func openTwoLineMenu(t *testing.T, items []menus.MenuItem) *Menu {
	t.Helper()
	installPopupLayer(t)
	m := NewMenu("m", items)
	anchor := core.NewBaseWidget("a")
	anchor.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 30})
	m.ShowAnchored(anchor)
	return m
}

// findAvatar returns the first Avatar in w's subtree, or nil.
func findAvatar(w core.Widget) *Avatar {
	if a, ok := w.(*Avatar); ok {
		return a
	}
	for _, c := range w.Children() {
		if a := findAvatar(c); a != nil {
			return a
		}
	}
	return nil
}

// A row with Initials paints a leading Avatar and a two-line label, so it is
// taller than a one-line row; one-line items are unchanged.
func TestMenu_InitialsDetailRowIsTwoLineWithAvatar(t *testing.T) {
	m := openTwoLineMenu(t, []menus.MenuItem{
		{Label: "Plain", OnClick: func() {}},
		{Label: "Ada Lovelace", Detail: "ada@example.com", Initials: "AL", OnClick: func() {}},
		{Label: "Detail only", Detail: "quiet line", OnClick: func() {}},
	})
	l := m.content.list
	if len(l.VisibleNodes()) != 3 {
		t.Fatalf("rows = %d, want 3", len(l.VisibleNodes()))
	}
	plainH, avatarH, detailH := l.rowHOf(0), l.rowHOf(1), l.rowHOf(2)
	if avatarH <= plainH || detailH <= plainH {
		t.Fatalf("row heights plain=%d avatar=%d detail=%d, want two-line rows taller", plainH, avatarH, detailH)
	}
	ref := openTwoLineMenu(t, []menus.MenuItem{{Label: "Plain", OnClick: func() {}}})
	if want := ref.content.list.rowHOf(0); plainH != want {
		t.Fatalf("one-line row height = %d, want unchanged %d", plainH, want)
	}
	if a := findAvatar(l.cellFor(l.VisibleNodes()[1], 0)); a == nil || a.Label != "AL" {
		t.Fatalf("avatar row has no leading Avatar with initials, got %v", a)
	}
	if findAvatar(l.cellFor(l.VisibleNodes()[0], 0)) != nil {
		t.Fatal("one-line item grew an Avatar")
	}
}

// A one-line Initials row keeps the single-line row height and centres its
// label on the Avatar.
func TestMenu_InitialsNoDetailRowCentredAndFloored(t *testing.T) {
	m := openTwoLineMenu(t, []menus.MenuItem{
		{Label: "Rick Smith", Initials: "RS", OnClick: func() {}},
		{Label: "Settings", OnClick: func() {}},
		{Label: "Sign out", OnClick: func() {}},
	})
	l := m.content.list
	if len(l.VisibleNodes()) != 3 {
		t.Fatalf("rows = %d, want 3", len(l.VisibleNodes()))
	}
	h0, h1, h2 := l.rowHOf(0), l.rowHOf(1), l.rowHOf(2)
	if h0 != h1 || h1 != h2 {
		t.Fatalf("row heights = %d, %d, %d, want all equal", h0, h1, h2)
	}
	if h0 < l.RowHeightPx() {
		t.Fatalf("row height %d below single-line row height %d", h0, l.RowHeightPx())
	}
	// Lay out the list so the row-0 cell's subtree gets bounds.
	l.Layout(render.Rect{X: 0, Y: 0, W: 300, H: h0 * 3})
	cell := l.cellFor(l.VisibleNodes()[0], 0)
	lbl := findLabelText(cell, "Rick Smith")
	if lbl == nil {
		t.Fatal("row-0 cell has no \"Rick Smith\" label")
	}
	av := findAvatar(cell)
	if av == nil {
		t.Fatal("row-0 cell has no Avatar")
	}
	lc, ac := lbl.Bounds(), av.Bounds()
	diff := (lc.Y + lc.H/2) - (ac.Y + ac.H/2)
	if diff < 0 {
		diff = -diff
	}
	if diff > 1 {
		t.Fatalf("label centre %d vs avatar centre %d: off by %dpx, want within 1px", lc.Y+lc.H/2, ac.Y+ac.H/2, diff)
	}
}

// IconName keeps precedence over Initials.
func TestMenu_IconBeatsInitials(t *testing.T) {
	m := openTwoLineMenu(t, []menus.MenuItem{{Label: "X", IconName: "settings", Initials: "XY", OnClick: func() {}}})
	l := m.content.list
	if findAvatar(l.cellFor(l.VisibleNodes()[0], 0)) != nil {
		t.Fatal("Avatar painted although IconName is set")
	}
}
