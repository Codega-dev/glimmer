package datetime

// Regression for the Plan 663 clipping: the Segmented groups the clocks host
// measured wider than the slots the clocks gave them (the AnalogClock AM/PM
// toggle in a narrow grant, every DigitalClock / MultiSectionDigitalClock
// column at the clock's own measure), so their members were laid out past
// their parents. The clocks now reserve the groups' measured widths and keep
// them inside any grant; the strips squeeze rather than overflow.

import (
	"fmt"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

// escapeOf walks parent's tree and describes the first visible child whose
// bounds leave its parent on an axis the parent does not scroll ("" when
// every child is contained). It mirrors garnish's runtime clipping rule.
func escapeOf(parent core.Widget) string {
	pb := parent.Bounds()
	scrollsY := false
	if sc, ok := parent.(*inputs.Container); ok {
		scrollsY = sc.ScrollsY()
	}
	for _, ch := range parent.Children() {
		cb := ch.Bounds()
		if cb.W <= 0 || cb.H <= 0 {
			continue
		}
		if pb.W > 0 && pb.H > 0 {
			escX := cb.X < pb.X || cb.X+cb.W > pb.X+pb.W
			escY := (cb.Y < pb.Y || cb.Y+cb.H > pb.Y+pb.H) && !scrollsY
			if escX || escY {
				return fmt.Sprintf("%s %v escapes %s %v", ch.ID(), cb, parent.ID(), pb)
			}
		}
		if msg := escapeOf(ch); msg != "" {
			return msg
		}
	}
	return ""
}

func fitMultiSection() *MultiSectionDigitalClock {
	m := NewMultiSectionDigitalClock("msd")
	m.AMPM = true
	m.WithSeconds = true
	m.Rebuild()
	return m
}

func fitClocks() map[string]core.Widget {
	return map[string]core.Widget{
		"AnalogClock":              NewAnalogClock("ac"),
		"DigitalClock":             NewDigitalClock("dc"),
		"MultiSectionDigitalClock": fitMultiSection(),
	}
}

func TestClockGroupsFitAtMeasure(t *testing.T) {
	useLightTheme(t)
	for name, c := range fitClocks() {
		sz := layoutAtMeasure(t, c)
		if msg := escapeOf(c); msg != "" {
			t.Errorf("%s at its measure %v: %s", name, sz, msg)
		}
	}
	// At the clock's own measure no member is squeezed: each segment is at
	// least the group's natural width.
	d := NewDigitalClock("dc")
	layoutAtMeasure(t, d)
	if got, want := d.list.EntryBounds(0).W, d.list.Measure(render.Constraints{}).W; got < want {
		t.Errorf("DigitalClock row 0 width %d < group natural %d", got, want)
	}
	m := fitMultiSection()
	layoutAtMeasure(t, m)
	for _, g := range []*inputs.ButtonGroup{m.hours, m.minutes, m.seconds, m.meridian} {
		if got, want := g.EntryBounds(0).W, g.Measure(render.Constraints{}).W; got < want {
			t.Errorf("%s row 0 width %d < group natural %d", g.ID(), got, want)
		}
	}
	a := NewAnalogClock("ac")
	layoutAtMeasure(t, a)
	if got, want := a.ampm.Bounds().W, a.ampm.Measure(render.Constraints{}).W; got != want {
		t.Errorf("AnalogClock AM/PM width %d, want its measured %d", got, want)
	}
}

// The hostile shapes garnish's clipping rule drives every widget through:
// roomy, short-and-wide, tall-and-narrow, small-square.
func TestClockGroupsFitHostileGrants(t *testing.T) {
	useLightTheme(t)
	rects := []render.Rect{
		{X: 10, Y: 10, W: 380, H: 280},
		{X: 10, Y: 10, W: 320, H: 48},
		{X: 10, Y: 10, W: 48, H: 240},
		{X: 10, Y: 10, W: 72, H: 72},
	}
	for name, c := range fitClocks() {
		for _, r := range rects {
			c.Layout(r)
			if msg := escapeOf(c); msg != "" {
				t.Errorf("%s laid out at %v: %s", name, r, msg)
			}
		}
	}
}
