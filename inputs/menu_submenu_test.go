package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// submenuTestItems is the nesting board: Rename (leading icon, so the menu
// aligns leading slots), Duplicate, Move to carrying Project A / Project B,
// Archive, Delete.
func submenuTestItems(clicked map[string]int) []menus.MenuItem {
	count := func(name string) func() {
		return func() { clicked[name]++ }
	}
	return []menus.MenuItem{
		{Label: "Rename", IconName: "edit", OnClick: count("Rename")},
		{Label: "Duplicate", OnClick: count("Duplicate")},
		{Label: "Move to", OnClick: count("Move to"), Items: []menus.MenuItem{
			{Label: "Project A", OnClick: count("Project A")},
			{Label: "Project B", OnClick: count("Project B")},
		}},
		{Label: "Archive", OnClick: count("Archive")},
		{Label: "Delete", OnClick: count("Delete")},
	}
}

// openSubmenuMenu opens a menu over a top-left anchor under the matrix theme
// (real icon provider, deterministic grid) with the M3 medium duration
// pinned, and returns it. The caller keeps the anchor through m if needed;
// ShowAnchored already laid the paper out.
func openSubmenuMenu(t *testing.T, items []menus.MenuItem) *Menu {
	t.Helper()
	matrixTheme(t)
	th := theme.Active()
	th.Tokens.MotionDurationMedium = 15 // the M3 250ms value, in frames at 60fps
	installPopupLayer(t)
	m := NewMenu("m", items)
	anchor := newAnchor(render.Rect{X: 0, Y: 0, W: 100, H: 30})
	m.ShowAnchored(anchor)
	if !m.IsOpen() {
		t.Fatal("menu should be open after ShowAnchored")
	}
	return m
}

// submenuHoverDelay mirrors Menu.Update's delay under the test theme.
func submenuHoverDelay() int {
	if d := theme.Active().Tokens.MotionDurationMedium; d > 0 {
		return d
	}
	return 15
}

// clickMenuRow clicks the centre of the visible row through the List, the way
// menu_test drives row activation.
func clickMenuRow(m *Menu, row int) {
	rb := m.RowBounds(row)
	l := m.content.list
	l.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft,
		Pos: render.Point{X: rb.X + rb.W/2, Y: rb.Y + rb.H/2}})
}

// TestSubmenuRowHasTrailingChevron: a submenu row's cell holds a chevron
// Label of theme.IconChevronRight at Space(IconUnitSm); its right edge is
// the row's right edge minus the same cell padding a plain row's text
// respects; it is vertically centred in the row (±1px); the submenu row is
// exactly as tall as a plain row.
func TestSubmenuRowHasTrailingChevron(t *testing.T) {
	m := openSubmenuMenu(t, submenuTestItems(map[string]int{}))
	l := m.content.list
	vis := l.VisibleNodes()
	if len(vis) != 5 {
		t.Fatalf("want 5 rows, got %d", len(vis))
	}
	cell := l.cellFor(vis[2], 0)
	kids := cell.Children()
	if len(kids) != 2 {
		t.Fatalf("submenu cell has %d children, want 2 (text + chevron)", len(kids))
	}
	chev, ok := kids[1].(*Label)
	if !ok {
		t.Fatalf("submenu cell trailing child is %T, want *Label", kids[1])
	}
	if chev.IconName != theme.IconChevronRight {
		t.Errorf("chevron IconName=%q, want %q", chev.IconName, theme.IconChevronRight)
	}
	tk := theme.Active().Tokens
	if want := tk.Space(theme.IconUnitSm); chev.IconSize != want {
		t.Errorf("chevron IconSize=%d, want Space(IconUnitSm)=%d", chev.IconSize, want)
	}
	pad := l.cellPad()
	bodyRight := m.content.Bounds().Right()
	if got, want := chev.Bounds().Right(), bodyRight-pad; got != want {
		t.Errorf("chevron right edge=%d, want row right edge minus cell padding=%d", got, want)
	}
	if got, want := chev.Bounds().Right(), cell.Bounds().Right(); got != want {
		t.Errorf("chevron right edge=%d, want flush with cell right edge=%d", got, want)
	}
	rowTop := l.bodyTop() + l.rowYOf(2)
	rowH := l.rowHOf(2)
	chevCY := chev.Bounds().Y + chev.Bounds().H/2
	if d := chevCY - (rowTop + rowH/2); d < -1 || d > 1 {
		t.Errorf("chevron centre y=%d, want row centre y=%d (±1)", chevCY, rowTop+rowH/2)
	}
	if h := l.rowHOf(2); h != l.rowHOf(1) {
		t.Errorf("submenu row height=%d, want plain row height=%d", h, l.rowHOf(1))
	}
}

// TestSubmenuOpensAlignedToItem: opening "Move to" places the submenu paper
// at X = parent paper right + Space(1) and the submenu's first row top =
// the "Move to" row top; the submenu rows have the parent's row height.
// Opening runs through a row click, proving click opens at once.
func TestSubmenuOpensAlignedToItem(t *testing.T) {
	clicked := map[string]int{}
	m := openSubmenuMenu(t, submenuTestItems(clicked))
	clickMenuRow(m, 2)
	sub := m.Submenu()
	if sub == nil {
		t.Fatal("clicking Move to should open its submenu")
	}
	if clicked["Move to"] != 0 {
		t.Errorf("submenu row OnClick ran %d times, want 0 (ignored)", clicked["Move to"])
	}
	tk := theme.Active().Tokens
	if got, want := sub.PaperBounds().X, m.PaperBounds().Right()+tk.Space(1); got != want {
		t.Errorf("submenu paper X=%d, want parent right + Space(1)=%d", got, want)
	}
	if got, want := sub.RowBounds(0).Y, m.RowBounds(2).Y; got != want {
		t.Errorf("submenu first row top=%d, want Move to row top=%d", got, want)
	}
	if got, want := sub.content.list.RowHeightPx(), m.content.list.RowHeightPx(); got != want {
		t.Errorf("submenu row height=%d, want parent row height=%d", got, want)
	}
}

// TestSubmenuFlipsAndShifts: with the parent near the right screen edge the
// submenu opens on the leading side with the same gap; near the bottom it
// shifts up to fit, never above 0.
func TestSubmenuFlipsAndShifts(t *testing.T) {
	tk := theme.Active().Tokens
	gap := tk.Space(1)

	t.Run("flips to the start side", func(t *testing.T) {
		m := openSubmenuMenu(t, submenuTestItems(map[string]int{}))
		// Re-anchor near the right edge of a 600px screen.
		m.Hide()
		m.ShowAnchored(newAnchor(render.Rect{X: 540, Y: 10, W: 60, H: 20}))
		m.pop.screenW = 600
		m.pop.screenH = 800
		m.pop.Layout(render.Rect{})
		m.OpenSubmenu(2)
		sub := m.Submenu()
		if sub == nil {
			t.Fatal("submenu should open")
		}
		sub.pop.screenW = 600
		sub.pop.screenH = 800
		sub.pop.Layout(render.Rect{})
		parent := m.PaperBounds()
		if parent.Right() != 600 {
			t.Fatalf("parent paper right=%d, want clamped to 600", parent.Right())
		}
		subPaper := sub.PaperBounds()
		if want := parent.X - gap - subPaper.W; subPaper.X != want {
			t.Errorf("flipped submenu X=%d, want parent.X - gap - w=%d", subPaper.X, want)
		}
	})

	t.Run("shifts up at the bottom", func(t *testing.T) {
		m := openSubmenuMenu(t, submenuTestItems(map[string]int{}))
		// A 140px screen: the parent caps to the room below the anchor
		// and the submenu's natural bottom (150) crosses the screen.
		m.pop.screenW = 800
		m.pop.screenH = 140
		m.pop.Layout(render.Rect{})
		m.OpenSubmenu(2)
		sub := m.Submenu()
		if sub == nil {
			t.Fatal("submenu should open")
		}
		sub.pop.screenW = 800
		sub.pop.screenH = 140
		sub.pop.Layout(render.Rect{})
		subPaper := sub.PaperBounds()
		if want := 140 - subPaper.H; subPaper.Y != want {
			t.Errorf("shifted submenu Y=%d, want screenH - h=%d", subPaper.Y, want)
		}
		if subPaper.Y < 0 {
			t.Errorf("submenu Y=%d, want never above 0", subPaper.Y)
		}
		// The gap is kept on the end side when there is room horizontally.
		if got, want := subPaper.X, m.PaperBounds().Right()+gap; got != want {
			t.Errorf("submenu X=%d, want parent right + gap=%d", got, want)
		}
	})
}

// TestSubmenuHoverIntent: hot on "Move to" opens the submenu only after
// MotionDurationMedium Update calls; moving hot to "Archive" closes it
// after the same delay unless the pointer is inside the submenu paper.
func TestSubmenuHoverIntent(t *testing.T) {
	m := openSubmenuMenu(t, submenuTestItems(map[string]int{}))
	l := m.content.list
	delay := submenuHoverDelay()
	l.hot = l.VisibleNodes()[2]
	for i := 0; i < delay-1; i++ {
		m.Update()
		if m.Submenu() != nil {
			t.Fatalf("submenu opened after %d Updates, want only after %d", i+1, delay)
		}
	}
	m.Update()
	sub := m.Submenu()
	if sub == nil {
		t.Fatalf("submenu did not open after %d Updates", delay)
	}

	// Moving hot to Archive closes it after the same delay.
	l.hot = l.VisibleNodes()[3]
	for i := 0; i < delay-1; i++ {
		m.Update()
		if m.Submenu() == nil {
			t.Fatalf("submenu closed after %d Updates, want only after %d", i+1, delay)
		}
	}
	m.Update()
	if m.Submenu() != nil {
		t.Fatalf("submenu did not close after %d Updates on another row", delay)
	}

	// Unless the pointer is inside the submenu paper.
	m.OpenSubmenu(2)
	sub = m.Submenu()
	if sub == nil {
		t.Fatal("submenu should reopen")
	}
	sub.content.list.hot = sub.content.list.VisibleNodes()[0] // pointer over Project A
	l.hot = l.VisibleNodes()[3]
	for i := 0; i < 2*delay; i++ {
		m.Update()
	}
	if m.Submenu() == nil {
		t.Error("submenu closed while the pointer is over it; want it kept open")
	}
}

// TestSubmenuKeyboard: Down to "Move to", Right opens and focuses the
// submenu with the cursor on "Project A"; Enter picks it (its OnClick runs
// once, every menu closes, the original focus is restored); reopening,
// Right then Left closes the submenu and leaves the cursor on "Move to";
// Escape at the root closes the menu.
func TestSubmenuKeyboard(t *testing.T) {
	clicked := map[string]int{}
	m := openSubmenuMenu(t, submenuTestItems(clicked))
	l := m.content.list

	focus := core.NewBaseWidget("focus")
	focus.Focusable = true
	dispatch.SetFocus(focus)

	key := func(w *Menu, k core.Key) {
		w.content.list.OnKeyDown(&core.KeyEvent{Key: k})
	}
	for i := 0; i < 3; i++ {
		key(m, core.KeyArrowDown)
	}
	if got := l.firstSelected(); got != 2 {
		t.Fatalf("after 3 Downs selected=%d, want 2 (Move to)", got)
	}
	key(m, core.KeyArrowRight)
	sub := m.Submenu()
	if sub == nil {
		t.Fatal("Right on Move to should open its submenu")
	}
	if got := dispatch.Focused(); got != core.Widget(sub.content.list) {
		t.Errorf("focus is on %v, want the submenu list", got)
	}
	if vis := sub.content.list.VisibleNodes(); sub.content.list.firstSelected() != 0 || vis[0].Label != "Project A" {
		t.Errorf("submenu cursor not on Project A")
	}
	key(sub, core.KeyEnter)
	if clicked["Project A"] != 1 {
		t.Errorf("Project A OnClick ran %d times, want once", clicked["Project A"])
	}
	if m.IsOpen() {
		t.Error("menu should close after picking a leaf")
	}
	if got := dispatch.Focused(); got != core.Widget(focus) {
		t.Errorf("focus not restored to the original widget after pick")
	}

	// Reopen: Right then Left closes the submenu back to the parent row.
	anchor := newAnchor(render.Rect{X: 0, Y: 0, W: 100, H: 30})
	m.ShowAnchored(anchor)
	for i := 0; i < 3; i++ {
		key(m, core.KeyArrowDown)
	}
	key(m, core.KeyArrowRight)
	sub = m.Submenu()
	if sub == nil {
		t.Fatal("Right should reopen the submenu")
	}
	key(sub, core.KeyArrowLeft)
	if m.Submenu() != nil {
		t.Error("Left in the submenu should close it")
	}
	if !m.IsOpen() {
		t.Error("parent menu should stay open after Left")
	}
	if got := m.content.list.firstSelected(); got != 2 {
		t.Errorf("cursor after Left=%d, want 2 (Move to)", got)
	}
	if got := dispatch.Focused(); got != core.Widget(m.content.list) {
		t.Errorf("focus after Left is on %v, want the parent list", got)
	}

	key(m, core.KeyEscape)
	if m.IsOpen() {
		t.Error("Escape at the root should close the menu")
	}
}

// TestSubmenuRowIgnoresOnClick: a submenu row's OnClick never runs —
// picking it opens the submenu instead.
func TestSubmenuRowIgnoresOnClick(t *testing.T) {
	clicked := map[string]int{}
	m := openSubmenuMenu(t, submenuTestItems(clicked))
	clickMenuRow(m, 2)
	if clicked["Move to"] != 0 {
		t.Errorf("submenu row OnClick ran %d times, want 0", clicked["Move to"])
	}
	if m.Submenu() == nil {
		t.Error("clicking a submenu row should open its submenu")
	}
}

// TestDisabledSubmenuDoesNotOpen: a Disabled submenu row never opens —
// neither by click nor by keyboard.
func TestDisabledSubmenuDoesNotOpen(t *testing.T) {
	m := openSubmenuMenu(t, []menus.MenuItem{
		{Label: "Move to", Disabled: true, Items: []menus.MenuItem{
			{Label: "Project A", OnClick: func() {}},
		}},
		{Label: "Archive", OnClick: func() {}},
	})
	clickMenuRow(m, 0)
	if m.Submenu() != nil {
		t.Error("clicking a Disabled submenu row should not open it")
	}
	m.content.list.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowDown})
	m.HandleKey(&core.KeyEvent{Key: core.KeyArrowRight})
	if m.Submenu() != nil {
		t.Error("Right on a Disabled submenu row should not open it")
	}
}
