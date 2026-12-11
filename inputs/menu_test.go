package inputs

import (
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/gpu"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
)

// row0Fits reports whether the menu's first row renders its full column-0
// content within the space the (measured) paper gives it — i.e. it is not
// truncated. Mirrors the geometry drawHotRowTooltip uses to detect truncation.
func row0Fits(m *Menu) bool {
	l := m.content.list
	node := l.VisibleNodes()[0]
	cell := l.cellFor(node, 0)
	lead := l.col0LeadOffset(node, false, false)
	avail := m.measuredWidth() - lead - 2*l.cellPad()
	return cell.Measure(render.Constraints{MaxW: 4096, MaxH: 4096}).W <= avail
}

// TestMenu_GrowsToFitLabel: the paper widens to show the widest label in full.
// Regression for the clipped "Configure dat[a]" — measuredWidth used a
// hand-rolled formula that under-counted the real row geometry.
func TestMenu_GrowsToFitLabel(t *testing.T) {
	installPopupLayer(t)
	m := NewMenu("m", []menus.MenuItem{
		{Label: "Configure data", IconName: "settings", OnClick: func() {}},
		{Label: "Duplicate", OnClick: func() {}},
		{Label: "Delete", OnClick: func() {}},
	})
	anchor := core.NewBaseWidget("a")
	anchor.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 30})
	m.ShowAnchored(anchor)

	if w := m.measuredWidth(); w >= popupMenuMaxWidth() {
		t.Fatalf("this label should fit under the cap; got width %d >= cap %d", w, popupMenuMaxWidth())
	}
	if !row0Fits(m) {
		t.Error(`"Configure data" row is truncated at the measured width; the menu did not grow to fit`)
	}
}

// TestMenu_CapsWidthAndTruncates: a pathologically long label is capped (so the
// paper can't stretch across the screen) and therefore truncates — the case the
// hover tooltip covers. drawHotRowTooltip must run without panicking.
func TestMenu_CapsWidthAndTruncates(t *testing.T) {
	installPopupLayer(t)
	long := strings.Repeat("supercalifragilistic ", 8)
	m := NewMenu("m", []menus.MenuItem{
		{Label: long, OnClick: func() {}},
		{Label: "Delete", OnClick: func() {}},
	})
	anchor := core.NewBaseWidget("a")
	anchor.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 30})
	m.ShowAnchored(anchor)

	if w := m.measuredWidth(); w != popupMenuMaxWidth() {
		t.Fatalf("an over-long label should cap the paper at %d, got %d", popupMenuMaxWidth(), w)
	}
	if row0Fits(m) {
		t.Error("capped over-long label should be truncated (driving the tooltip), but it fits")
	}

	// Hover the long row and paint: the truncation tooltip path must be exercised
	// without panicking (headless — no dispatcher).
	l := m.content.list
	l.hot = l.VisibleNodes()[0]
	scratch := ebiten.NewImage(400, 200)
	m.content.SetBounds(render.Rect{X: 0, Y: 0, W: m.measuredWidth(), H: 100})
	m.content.Draw(gpu.NewEbitenSurface(scratch))
}

// TestMenu_ClickRunsItemAndCloses proves the List-based Menu: items become List
// rows (with a blank-label separator), a single click runs the item's OnClick
// and closes the menu, and a disabled item does not fire.
func TestMenu_ClickRunsItemAndCloses(t *testing.T) {
	installPopupLayer(t)
	clicked := ""
	items := []menus.MenuItem{
		{Label: "Cut", OnClick: func() { clicked = "Cut" }},
		{Label: ""}, // separator
		{Label: "Copy", IconName: "content_copy", OnClick: func() { clicked = "Copy" }},
		{Label: "Gone", Disabled: true, OnClick: func() { clicked = "Gone" }},
	}
	anchor := core.NewBaseWidget("a")
	anchor.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 30})

	m := NewMenu("m", items)
	m.ShowAnchored(anchor)
	if !m.IsOpen() {
		t.Fatal("menu should be open after ShowAnchored")
	}

	vis := m.content.list.VisibleNodes()
	if len(vis) != 4 {
		t.Fatalf("want 4 rows (Cut, separator, Copy, Gone), got %d", len(vis))
	}
	if !vis[1].IsSeparator {
		t.Errorf("blank-label item should be a separator row")
	}
	if vis[2].Icon != "content_copy" {
		t.Errorf("Copy row should carry its leading icon, got %q", vis[2].Icon)
	}

	// Click the "Copy" row (visible index 2).
	l := m.content.list
	y := l.bodyTop() + 2*l.RowHeightPx() + l.RowHeightPx()/2
	l.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: l.Bounds().X + 10, Y: y}})

	if clicked != "Copy" {
		t.Errorf("clicking Copy should run its OnClick, got %q", clicked)
	}
	if m.IsOpen() {
		t.Error("menu should close after activating an item")
	}
}

// TestMenu_DisabledItemDoesNotFire: clicking a disabled row neither runs its
// OnClick nor closes the menu.
func TestMenu_DisabledItemDoesNotFire(t *testing.T) {
	installPopupLayer(t)
	fired := false
	m := NewMenu("m", []menus.MenuItem{
		{Label: "Nope", Disabled: true, OnClick: func() { fired = true }},
		{Label: "Yep", OnClick: func() {}},
	})
	anchor := core.NewBaseWidget("a")
	anchor.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 30})
	m.ShowAnchored(anchor)

	l := m.content.list
	y := l.bodyTop() + l.RowHeightPx()/2 // row 0 = disabled "Nope"
	l.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: l.Bounds().X + 10, Y: y}})

	if fired {
		t.Error("disabled item OnClick should not fire on click")
	}
	if !m.IsOpen() {
		t.Error("clicking a disabled item should keep the menu open")
	}
}
