package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestPopover_DiscardedContentIsUnmounted: a panel that is built for each open
// goes with its popover. Left mounted, the theme hooks of its groups and tabs
// held it, and through its callbacks the table or board it belongs to.
func TestPopover_DiscardedContentIsUnmounted(t *testing.T) {
	d := dispatch.NewDispatcher()
	d.AttachPopupLayer(popup.NewLayer())
	prev := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })

	tt, bar := barTree(t)
	bulk := newBulkFixture(t, "a", "b")
	bulk.moves["a"] = []ComboOption{{Value: "b", Label: "b"}}
	bulk.selectAll()
	kb := settingsBoard()
	kb.Layout(render.Rect{W: 900, H: 500})
	shared, _ := sharedTree(t)
	saved := sharedPicker(t, shared)

	for _, c := range []struct {
		name string
		open func()
		pop  func() *Popover
	}{
		{"column filter", func() { tt.OpenFilterPopup(1) }, func() *Popover { return tt.filterPop }},
		{"filter bar", func() { bar.openPanel(1, bar.addBtn) }, func() *Popover { return bar.pop }},
		{"bulk edit", bulk.tt.OpenBulkEdit, func() *Popover { return bulk.tt.bulkEditPop }},
		{"board settings", kb.OpenSettings, func() *Popover { return kb.settingsPop }},
		{"save filter", saved.OpenSaveNew, func() *Popover { return saved.savePop }},
		{"delete filter", func() { saved.openDelete("id", "Mine") }, func() *Popover { return saved.deletePop }},
	} {
		t.Run(c.name, func(t *testing.T) {
			before := theme.LiveThemeChangeHooks()
			c.open()
			pop := c.pop()
			if pop == nil {
				t.Fatal("it did not open")
			}
			unmounted := false
			pop.Content().Base().AddUnmountCancel(func() { unmounted = true })
			pop.Dismiss()
			if c.pop() != nil {
				t.Fatal("it did not close")
			}
			if !unmounted {
				t.Error("the content was not unmounted")
			}
			if got := theme.LiveThemeChangeHooks() - before; got != 0 {
				t.Errorf("%d theme hooks left", got)
			}
		})
	}
}
