package inputs

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// layoutGrid gives the grid its test bounds and runs a layout pass.
func layoutGrid(g *PropertyGrid) {
	r := render.Rect{W: 400, H: 300}
	g.SetBounds(r)
	g.Layout(r)
}

// gridWidget returns the live widget with this id, or nil.
func gridWidget(root core.Widget, id string) core.Widget {
	if root.ID() == id {
		return root
	}
	for _, c := range root.Children() {
		if w := gridWidget(c, id); w != nil {
			return w
		}
	}
	return nil
}

func mustGridWidget[T core.Widget](t *testing.T, g *PropertyGrid, id string) T {
	t.Helper()
	w, ok := gridWidget(g, id).(T)
	if !ok {
		t.Fatalf("no %T with id %q (got %T)", w, id, gridWidget(g, id))
	}
	return w
}

// clickGridWidget clicks the centre of w through the dispatcher.
func clickGridWidget(t *testing.T, g *PropertyGrid, w core.Widget) {
	t.Helper()
	b := w.Bounds()
	if b.W <= 0 || b.H <= 0 {
		t.Fatalf("%q bounds empty after layout: %+v", w.ID(), b)
	}
	pt := render.ScreenPoint{X: b.X + b.W/2, Y: b.Y + b.H/2}
	dispatch.ActiveDispatcher().SimulateClick(g, core.MouseButtonLeft, pt, core.Modifiers(0), time.Now())
}

func freshDispatcher(t *testing.T) {
	prev := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
}

func TestPropertyGridShowsRowsAndChildIDs(t *testing.T) {
	text := PropertyRow{Key: "f:Text", Field: catalog.FieldSpec{Name: "Text", Type: catalog.FieldString}, Value: "Save"}
	src := NewPropertySliceSource(
		text,
		PropertyRow{Key: "f:Disabled", Field: catalog.FieldSpec{Name: "Disabled", Type: catalog.FieldBool}, Value: false},
		PropertyRow{Key: "hdr", Kind: PropertySection, Label: "Layout"},
	)
	g := NewPropertyGrid("pg")
	g.SetSource(src)
	layoutGrid(g)

	for _, id := range []string{"pg-tree", "pg-f:Text-name", "pg-f:Text-val", "pg-hdr-name"} {
		if gridWidget(g, id) == nil {
			t.Errorf("missing child %q", id)
		}
	}
	if got := mustGridWidget[*TextInput](t, g, "pg-f:Text-val").Text(); got != "Save" {
		t.Errorf("value text = %q, want Save", got)
	}

	src.SetRows([]PropertyRow{text})
	layoutGrid(g)
	if gridWidget(g, "pg-f:Text-name") == nil || gridWidget(g, "pg-hdr-name") != nil {
		t.Error("after SetRows with one row, want only f:Text cells")
	}

	src.SetRows(nil)
	layoutGrid(g)
	for _, id := range []string{"pg-f:Text-name", "pg-f:Text-val", "pg-hdr-name"} {
		if gridWidget(g, id) != nil {
			t.Errorf("after SetRows(nil), %q still present", id)
		}
	}
}

func TestPropertyGridNestsKids(t *testing.T) {
	src := NewPropertySliceSource(PropertyRow{Key: "f:Fill", Label: "Fill", HasKids: true})
	src.SetKids("f:Fill", []PropertyRow{
		{Key: "f:Fill/c0", Kind: PropertyCommand, Label: "when", Muted: true, Note: "when … pick a field"},
		{Key: "f:Fill/otherwise", Label: "otherwise"},
	})
	g := NewPropertyGrid("pg")
	g.SetSource(src)
	layoutGrid(g)
	if !g.ExpandKey("f:Fill") {
		t.Fatal("ExpandKey(f:Fill) = false")
	}
	layoutGrid(g)

	for _, id := range []string{"pg-f:Fill/c0-name", "pg-f:Fill/otherwise-name"} {
		if gridWidget(g, id) == nil {
			t.Errorf("missing kid cell %q", id)
		}
	}
	if got := mustGridWidget[*Button](t, g, "pg-f:Fill/c0-val").Text; got != "when … pick a field" {
		t.Errorf("command button text = %q", got)
	}
}

func TestPropertyGridToggleAndActions(t *testing.T) {
	freshDispatcher(t)
	g := NewPropertyGrid("pg")
	g.SetToggleTitle("Show")
	g.SetActions([]PropertyAction{
		{Name: "add", Icon: theme.IconAdd, Tooltip: "Add condition"},
		{Name: "delete", Icon: theme.IconDelete, Tooltip: "Delete"},
	})
	g.SetSource(NewPropertySliceSource(
		PropertyRow{Key: "a", Label: "A", Toggle: ToggleOn, Actions: []string{"delete"}},
		PropertyRow{Key: "b", Label: "B", Toggle: ToggleOff, ToggleLocked: true},
	))
	layoutGrid(g)

	var actions []PropertyActionEvent
	var toggles []PropertyToggled
	g.SubscribeAction(func(ev PropertyActionEvent) { actions = append(actions, ev) })
	g.SubscribeToggled(func(ev PropertyToggled) { toggles = append(toggles, ev) })

	box := mustGridWidget[*Checkbox](t, g, "pg-a-toggle")
	if !box.Checked() || !box.Enabled {
		t.Errorf("toggle checked=%v enabled=%v, want both true", box.Checked(), box.Enabled)
	}
	if gridWidget(g, "pg-a-act-add") != nil {
		t.Error("row a shows an action it does not list")
	}
	del := mustGridWidget[*Button](t, g, "pg-a-act-delete")
	clickGridWidget(t, g, del)
	want := PropertyActionEvent{Key: "a", Action: "delete", Anchor: del}
	if len(actions) != 1 || actions[0] != want {
		t.Errorf("actions = %+v, want [%+v]", actions, want)
	}

	clickGridWidget(t, g, box)
	if len(toggles) != 1 || toggles[0] != (PropertyToggled{Key: "a", On: false}) {
		t.Errorf("toggles = %+v, want one {a false}", toggles)
	}

	if mustGridWidget[*Checkbox](t, g, "pg-b-toggle").Enabled {
		t.Error("locked toggle is enabled")
	}
}

func TestPropertyGridActivatedCarriesAnchor(t *testing.T) {
	freshDispatcher(t)
	g := NewPropertyGrid("pg")
	g.SetSource(NewPropertySliceSource(PropertyRow{Key: "c", Label: "Rule", Kind: PropertyCommand, Note: "2 conditions"}))
	layoutGrid(g)

	var got []PropertyActivated
	g.SubscribeActivated(func(ev PropertyActivated) { got = append(got, ev) })
	button := mustGridWidget[*Button](t, g, "pg-c-val")
	clickGridWidget(t, g, button)

	want := PropertyActivated{Key: "c", Anchor: button}
	if len(got) != 1 || got[0] != want {
		t.Errorf("activated = %+v, want [%+v]", got, want)
	}
}

func TestPropertyGridEditDoesNotReload(t *testing.T) {
	freshDispatcher(t)
	src := NewPropertySliceSource(PropertyRow{Key: "a", Label: "A", Toggle: ToggleOn})
	g := NewPropertyGrid("pg")
	g.SetToggleTitle("Set")
	g.SetSource(src)
	layoutGrid(g)

	changes, toggles := 0, 0
	src.Changes().Subscribe(func(data.Change[PropertyRow]) { changes++ })
	g.SubscribeToggled(func(PropertyToggled) { toggles++ })
	box := mustGridWidget[*Checkbox](t, g, "pg-a-toggle")
	clickGridWidget(t, g, box)
	layoutGrid(g)

	if toggles != 1 {
		t.Fatalf("toggled %d times, want 1", toggles)
	}
	if changes != 0 {
		t.Errorf("source published %d changes on an edit, want 0", changes)
	}
	if gridWidget(g, "pg-a-toggle") != core.Widget(box) {
		t.Error("the edited cell was rebuilt")
	}
}
