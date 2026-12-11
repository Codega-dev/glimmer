package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// openSlotMenu opens m's menu over items at a point and returns it. The
// matrix theme supplies a real icon provider so leading glyphs resolve.
func openSlotMenu(t *testing.T, items []menus.MenuItem) *Menu {
	t.Helper()
	matrixTheme(t)
	installPopupLayer(t)
	m := NewMenu("m", items)
	m.Show(render.Point{X: 50, Y: 50})
	return m
}

// slotRowLabel returns the column-0 Label of the visible row, failing the
// test when the row renders anything else.
func slotRowLabel(t *testing.T, m *Menu, row int) *Label {
	t.Helper()
	l := m.content.list
	node := l.VisibleNodes()[row]
	lbl, ok := l.cellFor(node, 0).(*Label)
	if !ok {
		t.Fatalf("row %d cell is %T, want *Label", row, l.cellFor(node, 0))
	}
	return lbl
}

// TestMenu_LabelsShareOneLeftEdge: in a menu mixing icon and icon-less items,
// every row's column-0 label text starts at the same left edge.
func TestMenu_LabelsShareOneLeftEdge(t *testing.T) {
	m := openSlotMenu(t, []menus.MenuItem{
		{Label: "Sort", IconName: "arrow_upward", OnClick: func() {}},
		{Label: "Align left", IconName: "check", OnClick: func() {}},
		{Label: "Align center", OnClick: func() {}},
		{Label: "Align right", OnClick: func() {}},
	})
	l := m.content.list
	if !l.alignLeadingIcons {
		t.Fatal("menu with icons should set alignLeadingIcons")
	}
	want := -1
	for i := range l.VisibleNodes() {
		x := slotRowLabel(t, m, i).TextRect().X
		if want < 0 {
			want = x
			continue
		}
		if x != want {
			t.Errorf("row %d text starts at x=%d, want shared edge x=%d", i, x, want)
		}
	}
}

// TestMenu_NoIconsKeepsCompactLayout: a menu with no icons anywhere reserves
// no slot — each label starts at the row's text edge — and the measured width
// matches a Tree with the flag off.
func TestMenu_NoIconsKeepsCompactLayout(t *testing.T) {
	m := openSlotMenu(t, []menus.MenuItem{
		{Label: "Cut", OnClick: func() {}},
		{Label: "Copy", OnClick: func() {}},
		{Label: "Paste", OnClick: func() {}},
		{Label: "Delete", OnClick: func() {}},
	})
	l := m.content.list
	if l.alignLeadingIcons {
		t.Error("menu with no icons should leave alignLeadingIcons unset")
	}
	pad := l.cellPad()
	for i := range l.VisibleNodes() {
		lbl := slotRowLabel(t, m, i)
		if lbl.TextRect().X != lbl.Bounds().X {
			t.Errorf("row %d text starts %dpx inside its cell, want the cell's left edge (no slot)", i, lbl.TextRect().X-lbl.Bounds().X)
		}
		if want := l.Bounds().X + pad; lbl.TextRect().X != want {
			t.Errorf("row %d text at x=%d, want cellPad edge x=%d", i, lbl.TextRect().X, want)
		}
	}
	// The paper fits the widest row with no slot reservation: shrinking every
	// row to a slot-less measure must not change the natural width. The
	// reference carries the menu's chrome flag: the menu list's cellPad floors
	// at InsetMd in menu mode, and the slot-less comparison is like-for-like
	// only when both sides pad the same.
	ref := NewList("ref")
	ref.MinimalChrome = true
	ref.CellTruncate = TruncateEllipsis
	ref.SetDense(true)
	rows := make([]Row, len(m.Items))
	for i, it := range m.Items {
		rows[i] = Row{Key: RowKey(it.Label), Label: it.Label}
	}
	ref.SetSource(&SliceSource[Row]{Items: rows, Key: func(r Row) RowKey { return r.Key }, Row: func(r Row) Row { return r }})
	if got, want := m.content.naturalWidth(), refNaturalWidth(ref); got != want {
		t.Errorf("naturalWidth = %d, want slot-less width %d", got, want)
	}
}

// refNaturalWidth measures a Tree the way dropdownList.naturalWidth does.
func refNaturalWidth(l *Tree) int {
	pad := l.cellPad()
	return pad + l.measureColumnCellWidth(0) + pad
}

// TestMenu_TwoLineDetailAlignsWithLabel: each caption's left edge equals its
// headline text's left edge, icon row or not.
func TestMenu_TwoLineDetailAlignsWithLabel(t *testing.T) {
	m := openSlotMenu(t, []menus.MenuItem{
		{Label: "Active filter", Detail: "default", IconName: "check", OnClick: func() {}},
		{Label: "Sales", Detail: "shared view", OnClick: func() {}},
	})
	l := m.content.list
	for i := range l.VisibleNodes() {
		cell := l.cellFor(l.VisibleNodes()[i], 0)
		kids := cell.Children()
		if len(kids) < 2 {
			t.Fatalf("row %d detail cell has %d children, want headline + caption", i, len(kids))
		}
		head, ok1 := kids[0].(*Label)
		sub, ok2 := kids[1].(*Label)
		if !ok1 || !ok2 {
			t.Fatalf("row %d detail children are %T, %T; want *Label, *Label", i, kids[0], kids[1])
		}
		if head.TextRect().X != sub.TextRect().X {
			t.Errorf("row %d caption starts at x=%d, want headline text x=%d", i, sub.TextRect().X, head.TextRect().X)
		}
	}
}

// TestMenu_SetItemsRecomputesSlot: opening a no-icon menu then setting items
// with an icon while open recomputes the flag, so the rows share one edge.
func TestMenu_SetItemsRecomputesSlot(t *testing.T) {
	m := openSlotMenu(t, []menus.MenuItem{
		{Label: "Cut", OnClick: func() {}},
		{Label: "Copy", OnClick: func() {}},
	})
	l := m.content.list
	if l.alignLeadingIcons {
		t.Fatal("no-icon menu should start with alignLeadingIcons unset")
	}
	// Relative to the list's own left edge: the paper reflows on rebuild, so
	// only list-relative edges are comparable across the SetItems.
	before := slotRowLabel(t, m, 0).TextRect().X - l.Bounds().X
	m.SetItems([]menus.MenuItem{
		{Label: "Cut", IconName: "content_copy", OnClick: func() {}},
		{Label: "Copy", OnClick: func() {}},
	})
	l = m.content.list
	if !l.alignLeadingIcons {
		t.Fatal("menu should set alignLeadingIcons after SetItems adds an icon")
	}
	// The popover still hosts the pre-rebuild body (a swap lives outside this
	// plan's surface), so lay the rebuilt body out the way Layout would and
	// read the new rows' edges from it.
	m.content.Layout(m.pop.bodyRect(m.pop.Bounds()))
	slot := theme.Active().Tokens.Space(theme.IconUnitSm)
	want := -1
	for i := range l.VisibleNodes() {
		cell := l.cellFor(l.VisibleNodes()[i], 0)
		lbl, ok := cell.(*Label)
		if !ok {
			t.Fatalf("row %d cell is %T, want *Label", i, cell)
		}
		if x := lbl.TextRect().X; want < 0 {
			want = x
		} else if x != want {
			t.Errorf("row %d text starts at x=%d, want shared edge x=%d", i, x, want)
		}
	}
	// The rows moved right by exactly the newly reserved slot plus its gap:
	// the old edge had no reservation, the new shared edge does.
	after := want - l.Bounds().X
	slotLbl := slotRowLabel(t, m, 1)
	if after-before != slot+slotLbl.iconGap() {
		t.Errorf("rows moved by %dpx, want new slot+gap = %dpx", after-before, slot+slotLbl.iconGap())
	}
}

// TestMenu_MixedIconsStillCapsWidth: a menu mixing one icon item with a long
// label still grows to fit and never exceeds the cap.
func TestMenu_MixedIconsStillCapsWidth(t *testing.T) {
	long := "Configure data source"
	matrixTheme(t)
	installPopupLayer(t)
	m := NewMenu("m", []menus.MenuItem{
		{Label: "Sort", IconName: "arrow_upward", OnClick: func() {}},
		{Label: long, OnClick: func() {}},
	})
	anchor := core.NewBaseWidget("a")
	anchor.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 30})
	m.ShowAnchored(anchor)

	if w := m.measuredWidth(); w <= popupMenuMinWidth() || w > popupMenuMaxWidth() {
		t.Fatalf("mixed menu width %d should grow past the %d minimum yet fit under the %d cap", w, popupMenuMinWidth(), popupMenuMaxWidth())
	}
	l := m.content.list
	for i := range l.VisibleNodes() {
		node := l.VisibleNodes()[i]
		cell := l.cellFor(node, 0)
		lead := l.col0LeadOffset(node, false, false)
		avail := m.measuredWidth() - lead - 2*l.cellPad()
		if cell.Measure(render.Constraints{MaxW: 4096, MaxH: 4096}).W > avail {
			t.Errorf("row %d truncates at the measured width; the menu did not grow to fit", i)
		}
	}
}
