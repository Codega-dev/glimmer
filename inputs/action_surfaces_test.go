package inputs

import (
	"context"
	"testing"

	"github.com/ricochet2200/glimmer/action"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
)

// actionTestRegistry declares save/open/rename, binds save and open at scope,
// and binds Ctrl+S to save. Rename is left without a handler.
func actionTestRegistry(t *testing.T, scope core.Widget) (*action.Registry, *int, *int) {
	t.Helper()
	reg := action.New()
	for _, a := range []action.Action{
		{ID: "save", Label: "Save File", Icon: "save"},
		{ID: "open", Label: "Open", Icon: "folder_open"},
		{ID: "rename", Label: "Rename"},
	} {
		if err := reg.Declare(a); err != nil {
			t.Fatal(err)
		}
	}
	saved, opened := 0, 0
	if _, err := reg.Handle(scope, "save", action.Handler{Run: func(context.Context, action.Args) (action.Result, error) {
		saved++
		return action.Result{}, nil
	}}); err != nil {
		t.Fatal(err)
	}
	if _, err := reg.Handle(scope, "open", action.Handler{Run: func(context.Context, action.Args) (action.Result, error) {
		opened++
		return action.Result{}, nil
	}}); err != nil {
		t.Fatal(err)
	}
	if err := reg.Bind(action.Chord{Key: core.KeyS, Mods: core.ModCtrl}, "save"); err != nil {
		t.Fatal(err)
	}
	return reg, &saved, &opened
}

// TestMenu_ActionItemsResolveAtOpen: three action items where one has no
// handler open as two rows (no stray separator); the chord text shows in
// the detail position; picking runs the handler through the registry; an
// explicit Label, IconName and Detail override the action's.
func TestMenu_ActionItemsResolveAtOpen(t *testing.T) {
	installPopupLayer(t)
	root := core.NewBaseWidget("root")
	root.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	anchor := core.NewBaseWidget("anchor")
	anchor.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 30})
	root.AddChild(anchor)
	reg, saved, _ := actionTestRegistry(t, root)

	m := NewMenu("m", []menus.MenuItem{
		{ActionID: "save"},
		{ActionID: "rename"}, // no handler: omitted
		{ActionID: "open", Label: "Open Custom", IconName: "custom_icon", Detail: "Custom detail"},
	})
	m.SetActions(reg)
	m.ShowAnchored(anchor)
	if !m.IsOpen() {
		t.Fatal("menu should be open after ShowAnchored")
	}

	vis := m.content.list.VisibleNodes()
	if len(vis) != 2 {
		t.Fatalf("want 2 rows (save + open), got %d", len(vis))
	}
	for _, n := range vis {
		if n.IsSeparator {
			t.Error("resolved menu should have no separator rows")
		}
	}
	if vis[0].Label != "Save File" {
		t.Errorf("save row label = %q, want action label %q", vis[0].Label, "Save File")
	}
	if vis[0].Icon != "save" {
		t.Errorf("save row icon = %q, want action icon %q", vis[0].Icon, "save")
	}
	if vis[0].Detail != "Ctrl+S" {
		t.Errorf("save row detail = %q, want chord text %q", vis[0].Detail, "Ctrl+S")
	}
	if vis[1].Label != "Open Custom" || vis[1].Icon != "custom_icon" || vis[1].Detail != "Custom detail" {
		t.Errorf("explicit fields should override the action: got %q/%q/%q", vis[1].Label, vis[1].Icon, vis[1].Detail)
	}

	// Click the save row: the handler runs through the registry and closes.
	l := m.content.list
	y := l.bodyTop() + l.RowHeightPx()/2
	l.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: l.Bounds().X + 10, Y: y}})
	if *saved != 1 {
		t.Errorf("picking the save row should run the registry handler once, ran %d", *saved)
	}
	if m.IsOpen() {
		t.Error("menu should close after picking an action row")
	}
}

// TestMenu_ActionItemsCollapseSeparators: omissions must not strand a rule
// first, last or doubled.
func TestMenu_ActionItemsCollapseSeparators(t *testing.T) {
	installPopupLayer(t)
	root := core.NewBaseWidget("root")
	root.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	anchor := core.NewBaseWidget("anchor")
	anchor.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 30})
	root.AddChild(anchor)
	reg, _, _ := actionTestRegistry(t, root)

	m := NewMenu("m", []menus.MenuItem{
		{Label: ""}, // leading: dropped
		{ActionID: "save"},
		{Label: ""},
		{Label: ""},          // doubled: collapsed
		{ActionID: "rename"}, // omitted
		{Label: ""},
		{ActionID: "open"},
		{Label: ""}, // trailing: dropped
	})
	m.SetActions(reg)
	m.ShowAnchored(anchor)

	vis := m.content.list.VisibleNodes()
	if len(vis) != 3 {
		t.Fatalf("want [save, separator, open], got %d rows", len(vis))
	}
	if vis[0].Label != "Save File" || vis[2].Label != "Open" {
		t.Errorf("got rows %q/%q/%q, want save/sep/open", vis[0].Label, vis[1].Label, vis[2].Label)
	}
	if !vis[1].IsSeparator {
		t.Error("middle row should be the single surviving separator")
	}
}

// TestMenu_SealedScopeOmitsAppAction: a menu opened inside a sealed scope
// omits an application-wide action; the same menu outside the seal shows it.
func TestMenu_SealedScopeOmitsAppAction(t *testing.T) {
	installPopupLayer(t)
	root := core.NewBaseWidget("root")
	root.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	scope := core.NewBaseWidget("scope")
	scope.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 200})
	root.AddChild(scope)
	anchor := core.NewBaseWidget("anchor")
	anchor.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 30})
	scope.AddChild(anchor)

	reg := action.New()
	if err := reg.Declare(action.Action{ID: "wipe", Label: "Wipe"}); err != nil {
		t.Fatal(err)
	}
	wiped := 0
	if _, err := reg.Handle(nil, "wipe", action.Handler{Run: func(context.Context, action.Args) (action.Result, error) {
		wiped++
		return action.Result{}, nil
	}}); err != nil {
		t.Fatal(err)
	}
	unseal := reg.Seal(scope)
	defer unseal()

	items := []menus.MenuItem{{ActionID: "wipe"}, {Label: "Local"}}
	sealed := NewMenu("sealed", items)
	sealed.SetActions(reg)
	sealed.ShowAnchored(anchor)
	vis := sealed.content.list.VisibleNodes()
	if len(vis) != 1 || vis[0].Label != "Local" {
		t.Fatalf("sealed menu should omit the app-wide action, got %d rows", len(vis))
	}
	sealed.Hide()

	outside := NewMenu("outside", items)
	outside.SetActions(reg)
	outside.ShowAnchored(root)
	vis = outside.content.list.VisibleNodes()
	if len(vis) != 2 {
		t.Fatalf("unsealed menu should show the app-wide action, got %d rows", len(vis))
	}
}

// TestActionPaletteItems: one row per available action with no required
// parameter, label from the action and hint from the chord, in declaration
// order. Required-parameter and disabled actions are skipped.
func TestActionPaletteItems(t *testing.T) {
	root := core.NewBaseWidget("root")
	reg := action.New()
	mustDeclare := func(a action.Action) {
		t.Helper()
		if err := reg.Declare(a); err != nil {
			t.Fatal(err)
		}
	}
	mustDeclare(action.Action{ID: "save", Label: "Save File"})
	mustDeclare(action.Action{ID: "export", Label: "Export", Params: []action.Param{{Name: "format", Type: catalog.FieldString, Required: true}}})
	mustDeclare(action.Action{ID: "stale", Label: "Stale"})
	mustDeclare(action.Action{ID: "quit", Label: "Quit"})
	run := func(context.Context, action.Args) (action.Result, error) { return action.Result{}, nil }
	if _, err := reg.Handle(root, "save", action.Handler{Run: run}); err != nil {
		t.Fatal(err)
	}
	if _, err := reg.Handle(root, "export", action.Handler{Run: run}); err != nil {
		t.Fatal(err)
	}
	if _, err := reg.Handle(root, "stale", action.Handler{Run: run, Enabled: func() bool { return false }}); err != nil {
		t.Fatal(err)
	}
	if _, err := reg.Handle(root, "quit", action.Handler{Run: run}); err != nil {
		t.Fatal(err)
	}
	if err := reg.Bind(action.Chord{Key: core.KeyS, Mods: core.ModCtrl}, "save"); err != nil {
		t.Fatal(err)
	}

	rows := ActionPaletteItems(reg, root)
	if len(rows) != 2 {
		t.Fatalf("want rows for save+quit only, got %v", rows)
	}
	if rows[0].ID != "save" || rows[0].Label != "Save File" || rows[0].Hint != "Ctrl+S" {
		t.Errorf("save row = %+v, want label/hint from action and chord", rows[0])
	}
	if rows[1].ID != "quit" || rows[1].Label != "Quit" || rows[1].Hint != "" {
		t.Errorf("quit row = %+v, want no hint without a binding", rows[1])
	}
	if got := ActionPaletteItems(nil, root); len(got) != 0 {
		t.Errorf("nil registry should yield no rows, got %v", got)
	}
}

// TestActionRegistryPassThrough: MenuBar, Button menus and Toolbar forward
// one registry to the menus they own, including menus added afterwards.
func TestActionRegistryPassThrough(t *testing.T) {
	installPopupLayer(t)
	root := core.NewBaseWidget("root")
	root.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	reg, _, _ := actionTestRegistry(t, root)

	mb := NewMenuBar("mb")
	early := NewMenu("early", []menus.MenuItem{{ActionID: "save"}})
	mb.Add("File", early)
	mb.SetActions(reg)
	if early.reg != reg {
		t.Error("MenuBar.SetActions should reach already-added menus")
	}
	late := NewMenu("late", []menus.MenuItem{{ActionID: "save"}})
	mb.Add("Edit", late)
	if late.reg != reg {
		t.Error("MenuBar.Add after SetActions should inherit the registry")
	}

	b := NewButton("btn", "Menu")
	b.Menu = []menus.MenuItem{{ActionID: "save"}}
	b.SetActions(reg)
	b.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 40})
	root.AddChild(b.Base())
	b.TriggerClick() // builds the lazy menu and opens it
	if b.menu == nil || b.menu.reg != reg {
		t.Error("Button.SetActions should reach the lazily built menu")
	}
	if b.menu != nil {
		b.menu.Hide()
	}

	tb := NewToolbar("tb")
	tb.SetActions(reg)
	tb.overflowMenu = NewMenu("ov", nil)
	tb.SetActions(reg)
	if tb.overflowMenu.reg != reg {
		t.Error("Toolbar.SetActions should reach the overflow menu")
	}
}
