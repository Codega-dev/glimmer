package datetime

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// lightPickerProbes are the two lightweight range pickers whose row is plain.
func lightPickerProbes() []rangePickerProbe {
	t := NewTimeRangePicker("lp-time")
	dt := NewDateTimeRangePicker("lp-dt")
	return []rangePickerProbe{
		{"TimeRangePicker", t, t.row, t.StartField, t.EndField},
		{"DateTimeRangePicker", dt, dt.row, dt.StartField, dt.EndField},
	}
}

// assertViewInsideFrame checks a field's segments view sits inside its frame.
func assertViewInsideFrame(t *testing.T, name string, f *segmentedField) {
	t.Helper()
	vb, fb := f.view.Bounds(), f.frame.Bounds()
	if vb.W <= 0 || vb.H <= 0 {
		t.Errorf("%s view has empty bounds %v", name, vb)
	}
	if vb.X < fb.X || vb.Y < fb.Y || vb.Right() > fb.Right() || vb.Bottom() > fb.Bottom() {
		t.Errorf("%s view %v escapes frame %v", name, vb, fb)
	}
}

func TestLightRangePickersSegmentsInsideFrameAt320x48(t *testing.T) {
	useLightTheme(t)
	for _, p := range lightPickerProbes() {
		t.Run(p.name, func(t *testing.T) {
			p.pick.Measure(render.Constraints{MaxW: 320})
			// 48 high is the target; a picker that stacks at 320 publishes
			// a taller minimum, which the parent must grant.
			h := max(48, p.pick.Base().Hints.Min.H)
			p.pick.Layout(render.Rect{X: 10, Y: 10, W: 320, H: h})
			rangeAssertContained(t, p.pick, p.start, p.end)
			for _, k := range []core.Widget{p.start, p.end} {
				f := rangeFieldOf(k)
				assertViewInsideFrame(t, k.ID(), f)
				// Re-running the frame layout gives the view its unclamped
				// size; the clamp must have only moved it.
				moved := f.view.Bounds()
				f.frame.Layout(f.Bounds())
				raw := f.view.Bounds()
				if moved.W != raw.W || moved.H != raw.H {
					t.Errorf("%s clamp resized the view: %v -> %v", k.ID(), raw, moved)
				}
			}
		})
	}
}

func TestLightRangePickersDoNotCollapseBelowMinimum(t *testing.T) {
	useLightTheme(t)
	for _, p := range lightPickerProbes() {
		t.Run(p.name, func(t *testing.T) {
			sz := p.pick.Measure(render.Constraints{MaxW: 1, MaxH: 1})
			min := p.pick.Base().Hints.Min
			if min.W <= 0 || min.H <= 0 {
				t.Fatalf("published min %v must be positive on both axes", min)
			}
			if sz.W != min.W || sz.H != min.H {
				t.Errorf("Measure at 1x1 = %v, want the published min %v", sz, min)
			}
			// A narrow grant stacks: both fields, the gap and the padding.
			narrow := rangeFieldMinWidth(p.start)
			sz = p.pick.Measure(render.Constraints{MaxW: narrow})
			h0 := p.start.Base().Hints.Min.H
			h1 := p.end.Base().Hints.Min.H
			pad := p.row.EffectivePadding()
			gap := theme.Active().Tokens.Space(theme.GapUnitDefault)
			want := h0 + h1 + gap + pad.Top + pad.Bottom
			if sz.H != want {
				t.Errorf("stacked Measure H = %d, want %d (%d + %d + gap %d + padding %d)",
					sz.H, want, h0, h1, gap, pad.Top+pad.Bottom)
			}
			if got := p.pick.Base().Hints.Min.H; got != want {
				t.Errorf("stacked published min H = %d, want %d", got, want)
			}
		})
	}
}

func TestDateFieldViewInsideFrameAtTallRect(t *testing.T) {
	useLightTheme(t)
	f := NewDateField("tall")
	nat := f.Measure(render.Constraints{})
	f.Layout(render.Rect{X: 5, Y: 5, W: nat.W, H: nat.H * 2})
	assertViewInsideFrame(t, "DateField", f.segmentedField)
}
