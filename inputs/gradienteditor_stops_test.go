package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// geStops builds a two-stop shorthand editor (start→end, vertical) and
// returns it together with a recorder of every Changed publication.
func geStops() (*GradientEditor, *[]render.Gradient) {
	ge := NewGradientEditor("ge")
	got := &[]render.Gradient{}
	ge.SubscribeChanged(func(g render.Gradient) { *got = append(*got, g) })
	start := color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff}
	end := color.RGBA{R: 0xaa, G: 0xbb, B: 0xcc, A: 0xff}
	ge.SetGradient(render.Gradient{Start: start, End: end, Direction: "vertical"})
	return ge, got
}

// TestGradientEditorTwoStopShorthand pins the shorthand contract: a two-stop
// state at offsets 0/1 reads and writes as Start/End + Direction with no stop
// list, while anything else (a stop list, or a non-preset angle) comes back as
// a list. Loaded stops are sorted.
func TestGradientEditorTwoStopShorthand(t *testing.T) {
	ge, _ := geStops()
	start := color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff}
	end := color.RGBA{R: 0xaa, G: 0xbb, B: 0xcc, A: 0xff}

	if g := ge.Gradient(); g.Direction != "vertical" || len(g.Stops) != 0 {
		t.Errorf("fresh Gradient() = %+v, want vertical shorthand with no stops", g)
	}

	ge.SetGradient(render.Gradient{Start: start, End: end, Direction: "vertical"})
	if g := ge.Gradient(); g.Start != start || g.End != end || g.Direction != "vertical" || len(g.Stops) != 0 {
		t.Errorf("vertical shorthand = %+v, want start/end/vertical and no stops", g)
	}

	ge.SetGradient(render.Gradient{Start: start, End: end, Direction: "horizontal"})
	if g := ge.Gradient(); g.Start != start || g.End != end || g.Direction != "horizontal" || len(g.Stops) != 0 {
		t.Errorf("horizontal shorthand = %+v, want start/end/horizontal and no stops", g)
	}

	// The angle field drives the direction preset while the state is shorthand.
	angle := core.FindByID(ge, "ge_angle").(*NumberInput)
	angle.SetValue(90)
	if g := ge.Gradient(); g.Direction != "horizontal" {
		t.Errorf("direction after angle 90 = %q, want horizontal", g.Direction)
	}
	angle.SetValue(180)
	if g := ge.Gradient(); g.Direction != "vertical" {
		t.Errorf("direction after angle 180 = %q, want vertical", g.Direction)
	}

	// A stop list loads and comes back as a list, not the shorthand.
	ge.SetGradient(render.Gradient{Stops: []render.GradientStop{
		{Offset: 0, Color: start},
		{Offset: 0.5, Color: end},
		{Offset: 1, Color: start},
	}, Angle: 45})
	g := ge.Gradient()
	if len(g.Stops) != 3 {
		t.Fatalf("stop list = %d stops, want 3", len(g.Stops))
	}
	if g.Angle != 45 {
		t.Errorf("Angle = %v, want 45", g.Angle)
	}
	if g.Start != start || g.End != start {
		t.Errorf("Start/End = %v/%v, want the first/last stop (%v)", g.Start, g.End, start)
	}

	// Loaded stops are sorted by offset even when they arrive unsorted.
	ge.SetGradient(render.Gradient{Stops: []render.GradientStop{
		{Offset: 1, Color: end},
		{Offset: 0, Color: start},
		{Offset: 0.5, Color: end},
	}})
	g = ge.Gradient()
	if len(g.Stops) != 3 || g.Stops[0].Offset != 0 || g.Stops[1].Offset != 0.5 || g.Stops[2].Offset != 1 {
		t.Errorf("loaded stops not sorted by offset: %+v", g.Stops)
	}

	// Two stops at 0/1 with a non-preset angle stay a list, not the shorthand.
	ge.SetGradient(render.Gradient{Stops: []render.GradientStop{
		{Offset: 0, Color: start},
		{Offset: 1, Color: end},
	}, Angle: 45})
	g = ge.Gradient()
	if len(g.Stops) != 2 || g.Angle != 45 || g.Direction != "" {
		t.Errorf("two stops at a non-preset angle should stay a list, got %+v", g)
	}
}

// TestGradientEditorThreeStops walks the full stop-list lifecycle: adding a
// stop inserts a sorted midpoint stop with the mixed colour, editing an offset
// re-sorts the rows (stable), and removing a stop drops back to two and hides
// the remove buttons. Each step publishes exactly once.
func TestGradientEditorThreeStops(t *testing.T) {
	ge, got := geStops()
	start := color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff}
	end := color.RGBA{R: 0xaa, G: 0xbb, B: 0xcc, A: 0xff}

	if len(*got) != 0 {
		t.Fatalf("SetGradient should not publish, got %d events", len(*got))
	}
	if len(ge.rows) != 2 {
		t.Fatalf("fresh rows = %d, want 2", len(ge.rows))
	}

	// Add stop inserts a midpoint stop between the last two, with their mix.
	core.FindByID(ge, "ge_add").(*Button).TriggerClick()
	if len(ge.rows) != 3 {
		t.Fatalf("rows after add = %d, want 3", len(ge.rows))
	}
	if ge.rows[0].stop.Offset != 0 || ge.rows[1].stop.Offset != 0.5 || ge.rows[2].stop.Offset != 1 {
		t.Errorf("offsets after add = [%v %v %v], want [0 0.5 1]",
			ge.rows[0].stop.Offset, ge.rows[1].stop.Offset, ge.rows[2].stop.Offset)
	}
	if want := mixGradientColors(start, end); ge.rows[1].stop.Color != want {
		t.Errorf("mid colour = %v, want the mix %v", ge.rows[1].stop.Color, want)
	}
	if len(*got) != 1 {
		t.Fatalf("add stop should publish once, got %d events", len(*got))
	}
	if len((*got)[0].Stops) != 3 {
		t.Errorf("published stop list = %d stops, want 3", len((*got)[0].Stops))
	}

	// Editing an offset re-sorts the rows (stable): moving the 0% stop to 75%
	// lands it between the 50% and 100% stops.
	first := ge.rows[0]
	first.offset.SetValue(75)
	if first.stop.Offset != 0.75 {
		t.Errorf("edited offset = %v, want 0.75", first.stop.Offset)
	}
	if ge.rows[0].stop.Offset != 0.5 || ge.rows[1].stop.Offset != 0.75 || ge.rows[2].stop.Offset != 1 {
		t.Errorf("offsets after re-sort = [%v %v %v], want [0.5 0.75 1]",
			ge.rows[0].stop.Offset, ge.rows[1].stop.Offset, ge.rows[2].stop.Offset)
	}
	if len(*got) != 2 {
		t.Fatalf("offset edit should publish once more, got %d events", len(*got))
	}

	// Removing a stop drops back to two and hides the remove buttons.
	ge.rows[0].remove.TriggerClick()
	if len(ge.rows) != 2 {
		t.Fatalf("rows after remove = %d, want 2", len(ge.rows))
	}
	for i, r := range ge.rows {
		if r.remove.IsVisible() {
			t.Errorf("row %d remove button is visible at two stops", i)
		}
	}
	if len(*got) != 3 {
		t.Fatalf("remove should publish once more, got %d events", len(*got))
	}
}

// TestGradientEditorStopEdgeCases covers the bounds: the offset field clamps
// to 0–100%, removal is hidden and inert at two stops, the angle wraps into
// [0, 360), and an edit that leaves the gradient unchanged publishes nothing.
func TestGradientEditorStopEdgeCases(t *testing.T) {
	t.Run("offset field clamps to range", func(t *testing.T) {
		ge, _ := geStops()
		core.FindByID(ge, "ge_add").(*Button).TriggerClick() // 0, 0.5, 1
		mid := ge.rows[1]
		mid.offset.SetValue(200) // clamps to 100 → offset 1
		if mid.stop.Offset != 1 {
			t.Errorf("offset after 200%% = %v, want 1", mid.stop.Offset)
		}
		mid.offset.SetValue(-50) // clamps to 0 → offset 0
		if mid.stop.Offset != 0 {
			t.Errorf("offset after -50%% = %v, want 0", mid.stop.Offset)
		}
	})

	t.Run("remove is hidden and inert at two stops", func(t *testing.T) {
		ge, got := geStops()
		for i, r := range ge.rows {
			if r.remove.IsVisible() {
				t.Errorf("row %d remove button is visible at two stops", i)
			}
		}
		before := len(*got)
		ge.rows[0].remove.TriggerClick() // no-op: never below the shorthand
		if len(ge.rows) != 2 {
			t.Errorf("rows after remove-at-two = %d, want 2", len(ge.rows))
		}
		if len(*got) != before {
			t.Errorf("remove at two stops should publish nothing, got %d more events", len(*got)-before)
		}
	})

	t.Run("angle wraps into 0-360", func(t *testing.T) {
		if w := wrapGradientAngle(400); w != 40 {
			t.Errorf("wrapGradientAngle(400) = %v, want 40", w)
		}
		if w := wrapGradientAngle(-10); w != 350 {
			t.Errorf("wrapGradientAngle(-10) = %v, want 350", w)
		}
		if w := wrapGradientAngle(180); w != 180 {
			t.Errorf("wrapGradientAngle(180) = %v, want 180", w)
		}
		ge, _ := geStops()
		ge.setAngle(400)
		if ge.angle != 40 {
			t.Errorf("angle after setAngle(400) = %v, want 40", ge.angle)
		}
		ge.setAngle(-10)
		if ge.angle != 350 {
			t.Errorf("angle after setAngle(-10) = %v, want 350", ge.angle)
		}
	})

	t.Run("unchanged edit publishes nothing", func(t *testing.T) {
		ge, got := geStops()
		before := len(*got)
		ge.setStop(false, ge.rows[0].stop.Color) // commit the current colour
		if len(*got) != before {
			t.Errorf("unchanged colour commit should publish nothing, got %d more events", len(*got)-before)
		}
		ge.setAngle(ge.angle) // same angle
		if len(*got) != before {
			t.Errorf("unchanged angle edit should publish nothing, got %d more events", len(*got)-before)
		}
	})
}
