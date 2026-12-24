package dispatch_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

func TestAccessHidden_BehavesAsNotVisible(t *testing.T) {
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })

	root := core.NewBaseWidget("root")
	hidden := testutil.NewFakeLeaf("hidden", 40, 20)
	hidden.Base().Focusable = true
	sibling := testutil.NewFakeLeaf("sibling", 40, 20)
	sibling.Base().Focusable = true
	root.AddChild(hidden)
	root.AddChild(sibling)
	root.Layout(render.Rect{W: 200, H: 100})

	hidden.Base().SetAccess(core.AccessHidden)
	root.Layout(render.Rect{W: 200, H: 100})
	if hidden.Bounds().W != 0 || hidden.Bounds().H != 0 {
		t.Errorf("hidden bounds = %v, want collapsed zero rect", hidden.Bounds())
	}
	if hit := dispatch.HitTest(root, render.Point{X: 5, Y: 5}); hit == hidden {
		t.Error("HitTest returned the hidden widget")
	}
	// Tab order: only the sibling is focusable.
	d.SimulateKeyDown(root, core.KeyTab, 0)
	if d.Focused() != sibling {
		t.Fatalf("Tab focused %v, want sibling", idOf(d.Focused()))
	}
	// SetVisible(true) does not reveal it.
	hidden.Base().SetVisible(true)
	if hidden.Base().IsVisible() {
		t.Error("SetVisible(true) revealed an AccessHidden widget")
	}
	// Restoring with AccessWrite restores it.
	hidden.Base().SetAccess(core.AccessWrite)
	if !hidden.Base().IsVisible() {
		t.Error("AccessWrite did not restore visibility")
	}
	root.Layout(render.Rect{W: 200, H: 100})
	if hidden.Bounds().W == 0 || hidden.Bounds().H == 0 {
		t.Errorf("restored bounds = %v, want a real rect", hidden.Bounds())
	}
}

func TestOwnVisible_CommonFieldReadsOwnFlag(t *testing.T) {
	w := core.NewBaseWidget("w")
	w.SetAccess(core.AccessHidden)
	if !w.OwnVisible() {
		t.Fatal("OwnVisible false after SetAccess(AccessHidden), want true")
	}
	for _, fs := range catalog.CommonFields() {
		if fs.Name == "Visible" {
			if got := fs.Get(w); got != true {
				t.Errorf("Visible field Get = %v, want true (OwnVisible)", got)
			}
			return
		}
	}
	t.Fatal("no Visible field in CommonFields")
}

func TestFocusedWidget_LosesFocusWhenAncestorHidden(t *testing.T) {
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })

	root := core.NewBaseWidget("root")
	mid := core.NewBaseWidget("mid")
	leaf := testutil.NewFakeLeaf("leaf", 40, 20)
	leaf.Base().Focusable = true
	root.AddChild(mid)
	mid.AddChild(leaf)
	d.SetFocus(leaf)
	if d.Focused() != leaf {
		t.Fatal("focus did not land on leaf")
	}
	mid.SetAccess(core.AccessHidden)
	if d.Focused() != nil {
		t.Errorf("focused = %v after ancestor hidden, want nil", idOf(d.Focused()))
	}
}
