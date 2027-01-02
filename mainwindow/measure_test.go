package mainwindow

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
)

// MeasureAndLayout is unconditional: a field written without telling the widget
// shows in the next pass, though the container above remembers its measurements.
func TestMeasureAndLayout_MeasuresAfresh(t *testing.T) {
	prev := dispatch.ActiveDispatcher()
	defer dispatch.SetActiveDispatcher(prev)

	column := func(id string, kids ...core.Widget) *inputs.Container {
		c := inputs.NewContainer(id)
		c.SetLayout(layout.NewVerticalLayout(0))
		for _, k := range kids {
			c.AddChild(k)
		}
		return c
	}
	label, next := inputs.NewLabel("label", "short"), inputs.NewLabel("next", "next")
	label.Wrap = true
	m := NewMainWindow(column("root", column("card", label), next))
	defer m.Close()

	for range 3 {
		m.MeasureAndLayout(200, 400)
	}
	before := next.Bounds().Y
	label.Text = "a text that is long enough to need several rows in a window this narrow"
	m.MeasureAndLayout(200, 400)
	if got := next.Bounds().Y; got <= before {
		t.Errorf("what follows stayed at y=%d after the text above it grew", got)
	}
}

// An application that writes plain fields and lays a part out by itself, marking
// nothing, sees the change in the frame that follows its input.
func TestLayoutIfChanged_ForgetsWhatAHandlerMeasured(t *testing.T) {
	prev := dispatch.ActiveDispatcher()
	defer dispatch.SetActiveDispatcher(prev)

	column := func(id string, kids ...core.Widget) *inputs.Container {
		c := inputs.NewContainer(id)
		c.SetLayout(layout.NewVerticalLayout(0))
		for _, k := range kids {
			c.AddChild(k)
		}
		return c
	}
	label, next := inputs.NewLabel("label", "short"), inputs.NewLabel("next", "next")
	// In a row the text keeps the row's height, so nothing it does marks the change.
	card := column("card", label)
	card.SetLayout(layout.NewHorizontalLayout(0))
	page := column("page", card, next)
	m := NewMainWindow(page)
	defer m.Close()
	for range 3 {
		m.LayoutIfChanged(200, 400)
	}
	before := next.Bounds().Y

	core.MarkFrameDirty() // the input that brought the handler here
	page.Layout(page.Bounds())
	label.Hints.Min.H = 100
	page.Layout(page.Bounds())
	m.LayoutIfChanged(200, 400)
	if got := next.Bounds().Y; got < before+50 {
		t.Errorf("what follows is at y=%d (was %d) after the text above it became 100 tall", got, before)
	}
}

// A long page costs in step with its length: one more letter, or one more step of
// the wheel, measures every field in it a few times and not once more for every
// container above it.
func TestLongList_FrameMeasuresFieldsAFewTimes(t *testing.T) {
	l := newLongList(t, 20)
	probe := &measureProbe{BaseWidget: core.NewBaseWidget("probe")}
	probe.SetSelf(probe)
	stops := core.FindByID(l.scroll, "card3-s0-about")
	stops.AddChild(probe)
	l.frame()
	l.frame()

	dispatch.SetFocus(l.fields[0])
	for _, step := range []struct {
		name string
		in   listInput
	}{{"a letter", listInput{typed: []rune{'a'}}}, {"a turn of the wheel", listInput{wheel: -1}}} {
		y := l.scroll.Children()[0].Bounds().Y
		text := l.fields[0].Text()
		probe.measures = 0
		*l.in = step.in
		l.frame()
		if l.fields[0].Text() == text && l.scroll.Children()[0].Bounds().Y == y {
			t.Fatalf("%s did nothing", step.name)
		}
		if probe.measures > 16 {
			t.Errorf("%s measured a widget four containers down %d times, want at most 16", step.name, probe.measures)
		}
		t.Logf("%s: %d measures", step.name, probe.measures)
	}
}

type measureProbe struct {
	*core.BaseWidget
	measures int
}

func (p *measureProbe) Measure(c render.Constraints) render.Size {
	p.measures++
	return p.ClampToHints(render.Size{W: 10, H: 4}, c)
}
