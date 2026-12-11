package datetime

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// rangePickerProbe exposes the two fields, the row and the picker itself so
// one helper can drive all three range pickers.
type rangePickerProbe struct {
	name  string
	pick  core.Widget
	row   *inputs.Container
	start core.Widget
	end   core.Widget
}

func rangePickerProbes() []rangePickerProbe {
	d := NewDateRangePickerDesktop("rp-date")
	t := NewTimeRangePicker("rp-time")
	dt := NewDateTimeRangePicker("rp-dt")
	return []rangePickerProbe{
		{"DateRangePicker", d, d.row, d.StartField, d.EndField},
		{"TimeRangePicker", t, t.row, t.StartField, t.EndField},
		{"DateTimeRangePicker", dt, dt.row, dt.StartField, dt.EndField},
	}
}

func rangeProbeMeasure(p rangePickerProbe) (nat0, nat1, min0, min1, gap int) {
	nat0 = p.start.Measure(render.Constraints{}).W
	nat1 = p.end.Measure(render.Constraints{}).W
	min0 = rangeFieldMinWidth(p.start)
	min1 = rangeFieldMinWidth(p.end)
	gap = theme.Active().Tokens.Space(2)
	return nat0, nat1, min0, min1, gap
}

func rangeAssertContained(t *testing.T, parent core.Widget, kids ...core.Widget) {
	t.Helper()
	pb := parent.Bounds()
	for _, k := range kids {
		cb := k.Bounds()
		if cb.W <= 0 || cb.H <= 0 {
			t.Errorf("%s %s has empty bounds %v", parent.ID(), k.ID(), cb)
		}
		if cb.X < pb.X || cb.Y < pb.Y || cb.Right() > pb.Right() || cb.Bottom() > pb.Bottom() {
			t.Errorf("%s %v escapes %s %v", k.ID(), cb, parent.ID(), pb)
		}
	}
}

// TestRangePickersStayInsideAtThreeWidths drives each range picker at a
// wide, a shared and a stacked width: both fields stay inside the picker
// and both are visible.
func TestRangePickersStayInsideAtThreeWidths(t *testing.T) {
	useLightTheme(t)
	for _, p := range rangePickerProbes() {
		nat0, nat1, min0, min1, gap := rangeProbeMeasure(p)
		pad := p.row.EffectivePadding()
		padW := pad.Left + pad.Right
		sideInner := nat0 + nat1 + gap
		stackInner := min0 + min1 + gap
		if stackInner >= sideInner {
			t.Fatalf("%s: stacked threshold %d should be below side-by-side %d (nat %d+%d min %d+%d gap %d)", p.name, stackInner, sideInner, nat0, nat1, min0, min1, gap)
		}
		wideW := sideInner + padW + 40
		sharedInner := stackInner + (sideInner-stackInner)/2
		sharedW := sharedInner + padW
		stackedInner := max(min0, min1)
		if stackedInner >= stackInner {
			stackedInner = stackInner - 1
		}
		stackedW := stackedInner + padW
		for _, w := range []int{wideW, sharedW, stackedW} {
			sz := p.pick.Measure(render.Constraints{MaxW: w})
			h := sz.H
			if h <= 0 {
				t.Fatalf("%s at width %d: measured H %d", p.name, w, h)
			}
			p.pick.Layout(render.Rect{X: 10, Y: 10, W: w, H: h})
			rangeAssertContained(t, p.pick, p.start, p.end)
			for _, ch := range p.pick.Children() {
				rangeAssertContained(t, p.pick, ch)
				for _, gch := range ch.Children() {
					rangeAssertContained(t, ch, gch)
				}
			}
		}
		// Stacked really stacks: End sits below Start and both span the row.
		sz := p.pick.Measure(render.Constraints{MaxW: stackedW})
		p.pick.Layout(render.Rect{X: 10, Y: 10, W: stackedW, H: sz.H})
		sb, eb := p.start.Bounds(), p.end.Bounds()
		if eb.Y <= sb.Y {
			t.Errorf("%s stacked: End Y %d should be below Start Y %d (W=%d)", p.name, eb.Y, sb.Y, stackedW)
		}
		if sb.W != stackedInner || eb.W != stackedInner {
			t.Errorf("%s stacked: widths %d/%d, want full inner %d", p.name, sb.W, eb.W, stackedInner)
		}
		if eb.Y != sb.Bottom()+gap {
			t.Errorf("%s stacked: End Y %d, want Start bottom %d + gap %d", p.name, eb.Y, sb.Bottom(), gap)
		}
		// Shared splits the row width equally with the gap kept.
		sz = p.pick.Measure(render.Constraints{MaxW: sharedW})
		p.pick.Layout(render.Rect{X: 10, Y: 10, W: sharedW, H: sz.H})
		sb, eb = p.start.Bounds(), p.end.Bounds()
		want0 := (sharedInner - gap) / 2
		want1 := sharedInner - gap - want0
		if sb.W != want0 || eb.W != want1 {
			t.Errorf("%s shared: widths %d/%d, want %d/%d (inner=%d gap=%d)", p.name, sb.W, eb.W, want0, want1, sharedInner, gap)
		}
		if eb.X != sb.X+sb.W+gap {
			t.Errorf("%s shared: End X %d, want %d (Start X %d W %d gap %d)", p.name, eb.X, sb.X+sb.W+gap, sb.X, sb.W, gap)
		}
		if sb.Y != eb.Y {
			t.Errorf("%s shared: Y %d vs %d, want same row", p.name, sb.Y, eb.Y)
		}
	}
}

// TestRangePickersWideMatchesToday pins the wide arrangement: at or above
// both natural widths plus the gap the fields sit side by side at their
// natural widths, exactly as the horizontal row laid them out.
func TestRangePickersWideMatchesToday(t *testing.T) {
	useLightTheme(t)
	for _, p := range rangePickerProbes() {
		nat0, nat1, _, _, gap := rangeProbeMeasure(p)
		pad := p.row.EffectivePadding()
		padW := pad.Left + pad.Right
		sideInner := nat0 + nat1 + gap
		sideOuter := sideInner + padW
		sz := p.pick.Measure(render.Constraints{MaxW: sideOuter + 40})
		if sz.W != sideOuter {
			t.Errorf("%s wide Measure W %d, want side-by-side %d", p.name, sz.W, sideOuter)
		}
		p.pick.Layout(render.Rect{X: 10, Y: 20, W: sideOuter, H: sz.H})
		innerH := sz.H - pad.Top - pad.Bottom
		sb, eb := p.start.Bounds(), p.end.Bounds()
		if sb.X != 10+pad.Left || sb.W != nat0 {
			t.Errorf("%s wide Start %v, want X=%d W=%d", p.name, sb, 10+pad.Left, nat0)
		}
		if eb.X != 10+pad.Left+nat0+gap || eb.W != nat1 {
			t.Errorf("%s wide End %v, want X=%d W=%d", p.name, eb, 10+pad.Left+nat0+gap, nat1)
		}
		if sb.Y != 20+pad.Top || eb.Y != 20+pad.Top {
			t.Errorf("%s wide Y %d/%d, want %d", p.name, sb.Y, eb.Y, 20+pad.Top)
		}
		if sb.H != innerH || eb.H != innerH {
			t.Errorf("%s wide H %d/%d, want row inner %d", p.name, sb.H, eb.H, innerH)
		}
		// No MaxW reports the side-by-side size, as before.
		unbounded := p.pick.Measure(render.Constraints{})
		if unbounded.W != sideOuter {
			t.Errorf("%s unbounded Measure W %d, want %d", p.name, unbounded.W, sideOuter)
		}
	}
}

// TestRangePickersMeasureFollowsArrangement pins Measure to the chosen
// arrangement: shared fills the grant, stacked is the grant wide and both
// rows high with the gap.
func TestRangePickersMeasureFollowsArrangement(t *testing.T) {
	useLightTheme(t)
	for _, p := range rangePickerProbes() {
		nat0, nat1, min0, min1, gap := rangeProbeMeasure(p)
		pad := p.row.EffectivePadding()
		padW := pad.Left + pad.Right
		padH := pad.Top + pad.Bottom
		sideInner := nat0 + nat1 + gap
		stackInner := min0 + min1 + gap
		sharedInner := stackInner + (sideInner-stackInner)/2
		sharedW := sharedInner + padW
		got := p.pick.Measure(render.Constraints{MaxW: sharedW})
		if got.W != sharedW {
			t.Errorf("%s shared Measure W %d, want grant %d", p.name, got.W, sharedW)
		}
		stackedInner := max(min0, min1)
		if stackedInner >= stackInner {
			stackedInner = stackInner - 1
		}
		stackedW := stackedInner + padW
		got = p.pick.Measure(render.Constraints{MaxW: stackedW})
		if got.W != stackedW {
			t.Errorf("%s stacked Measure W %d, want grant %d", p.name, got.W, stackedW)
		}
		h0 := p.start.Measure(render.Constraints{MaxW: stackedInner}).H
		h1 := p.end.Measure(render.Constraints{MaxW: stackedInner}).H
		if got.H != h0+h1+gap+padH {
			t.Errorf("%s stacked Measure H %d, want %d+%d+%d+%d", p.name, got.H, h0, h1, gap, padH)
		}
	}
}

// TestRangePickersMinimumIsOneField pins the picker's minimum width to one
// field's minimum.
func TestRangePickersMinimumIsOneField(t *testing.T) {
	useLightTheme(t)
	for _, p := range rangePickerProbes() {
		min0 := rangeFieldMinWidth(p.start)
		min1 := rangeFieldMinWidth(p.end)
		want := max(min0, min1)
		// Measuring publishes the floor.
		p.pick.Measure(render.Constraints{})
		if got := p.pick.Base().Hints.Min.W; got != want {
			t.Errorf("%s Hints.Min.W %d, want one field's minimum %d", p.name, got, want)
		}
		// A grant below the floor still reports the floor.
		padW := p.row.EffectivePadding().Left + p.row.EffectivePadding().Right
		_ = padW
		got := p.pick.Measure(render.Constraints{MaxW: 1})
		if got.W != want && got.W != want+padW {
			t.Errorf("%s Measure at MaxW=1 W %d, want minimum %d (+pad %d)", p.name, got.W, want, padW)
		}
	}
}
