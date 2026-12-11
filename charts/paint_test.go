package charts

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/data"
)

// A band is drawn with the series colour at the theme's band alpha and nothing
// else: the canvas seam owns straight-alpha compositing (canvas.Premultiply),
// so charts no longer pre-blend against an assumed ground. This asserts on the
// pixels the painter actually leaves behind — the failure this replaces put a
// near-black ribbon where a tint belonged.
func TestBandCompositesAsATintOfItsGround(t *testing.T) {
	const w, h = 60, 60
	ground := color.RGBA{222, 216, 224, 255}
	col := color.RGBA{60, 90, 200, 255}
	const alpha = 0x40

	s := canvas.NewCPUSurface(w, h)
	s.FillRect(image.Rect(0, 0, w, h), ground)

	pr := projected{bandHi: [][][2]float64{{{10, 15}, {50, 15}}}, bandLo: [][][2]float64{{{10, 45}, {50, 45}}}}
	painter{s: s}.paintBand(pr, col, alpha)

	a := float64(alpha) / 255
	mix := func(src, dst uint8) uint8 { return uint8(math.Round(float64(src)*a + float64(dst)*(1-a))) }
	want := color.RGBA{mix(col.R, ground.R), mix(col.G, ground.G), mix(col.B, ground.B), 0xFF}

	got := s.Image().RGBAAt(30, 30)
	for _, ch := range []struct {
		name     string
		got, wnt uint8
	}{{"R", got.R, want.R}, {"G", got.G, want.G}, {"B", got.B, want.B}} {
		if int(ch.got)-int(ch.wnt) > 1 || int(ch.wnt)-int(ch.got) > 1 {
			t.Fatalf("band pixel %v, want %v (channel %s)", got, want, ch.name)
		}
	}

	// Outside the ribbon the panel is untouched, so a band that silently
	// flooded the plot would fail here rather than merely look wrong.
	if outside := s.Image().RGBAAt(30, 55); outside != ground {
		t.Errorf("pixel below the band is %v, want the untouched ground %v", outside, ground)
	}
}

// Overlapping bands must accumulate. Pre-blending each one against the panel
// made two overlapping ribbons render as if each were alone, which is the
// reason that workaround could not stay once the seam was fixed.
func TestOverlappingBandsAccumulate(t *testing.T) {
	const w, h = 60, 60
	ground := color.RGBA{222, 216, 224, 255}
	col := color.RGBA{60, 90, 200, 255}
	const alpha = 0x40

	s := canvas.NewCPUSurface(w, h)
	s.FillRect(image.Rect(0, 0, w, h), ground)
	band := func(top, bottom float64) {
		pr := projected{
			bandHi: [][][2]float64{{{5, top}, {55, top}}},
			bandLo: [][][2]float64{{{5, bottom}, {55, bottom}}},
		}
		painter{s: s}.paintBand(pr, col, alpha)
	}
	band(10, 40) // covers y=30
	band(25, 50) // overlaps the first over y=25..40

	// "More of the band colour" is a shorter distance to it, whichever side of
	// the ground each channel started on.
	toBand := func(c color.RGBA) float64 {
		dr, dg, db := float64(c.R)-float64(col.R), float64(c.G)-float64(col.G), float64(c.B)-float64(col.B)
		return math.Sqrt(dr*dr + dg*dg + db*db)
	}
	once := s.Image().RGBAAt(30, 15)
	twice := s.Image().RGBAAt(30, 30)
	if toBand(twice) >= toBand(once) {
		t.Fatalf("overlap %v is no closer to the band colour %v than a single pass %v", twice, col, once)
	}
}

// A stacked area closes against the series beneath it. The baseline is
// projected alongside the top edge so the two stay point-for-point aligned;
// looking it up at fill time by position compared pixel coordinates against
// data-space values, which collapsed every baseline to the first sample.
func TestStackedAreaProjectsItsBaseline(t *testing.T) {
	fr := data.NewFrame("",
		data.NumberField("x", []float64{0, 1, 2, 3}),
		data.NumberField("a", []float64{10, 20, 30, 40}),
		data.NumberField("b", []float64{5, 5, 5, 5}),
	)
	got := resolveFrames([]data.Frame{fr}, []Layer{
		{Mark: MarkArea, X: "x", Y: "a", Stack: StackNormal},
		{Mark: MarkArea, X: "x", Y: "b", Stack: StackNormal},
	}, nil)
	if len(got) != 2 {
		t.Fatalf("resolved %d series, want 2", len(got))
	}

	xs := scale{kind: ScaleLinear, lo: 0, hi: 3, px0: 0, px1: 300}
	ys := scale{kind: ScaleLinear, lo: 0, hi: 50, px0: 200, px1: 0}

	// The first series stacks on nothing, so its baseline is the axis.
	first := projectSeries(got[0], xs, ys)
	if len(first.baseRuns) != len(first.runs) {
		t.Fatalf("first series has %d base runs for %d runs", len(first.baseRuns), len(first.runs))
	}
	for _, run := range first.baseRuns {
		for _, p := range run {
			if math.Abs(p[1]-ys.project(0)) > 1e-9 {
				t.Errorf("first series baseline at %v, want the axis at %v", p[1], ys.project(0))
			}
		}
	}

	// The second stacks on the first, so its baseline must track the first's
	// values rather than sitting flat.
	second := projectSeries(got[1], xs, ys)
	if len(second.baseRuns) != 1 {
		t.Fatalf("second series has %d base runs, want 1", len(second.baseRuns))
	}
	base := second.baseRuns[0]
	if len(base) != len(second.runs[0]) {
		t.Fatalf("base run has %d points for a %d-point run", len(base), len(second.runs[0]))
	}
	for i, want := range []float64{10, 20, 30, 40} {
		if math.Abs(base[i][1]-ys.project(want)) > 1e-9 {
			t.Errorf("baseline[%d] projects to %v, want %v (the series below)", i, base[i][1], ys.project(want))
		}
	}
	// A flat baseline is the symptom the old lookup produced.
	if base[0][1] == base[len(base)-1][1] {
		t.Error("baseline is flat — it collapsed instead of tracking the series below")
	}
}

// A rule pinned to a constant describes the plot, not the data, so binding two
// frames must not put the same threshold in the legend twice.
func TestConstantRuleResolvesOncePerChart(t *testing.T) {
	frames := PreviewFrames()
	if len(frames) < 2 {
		t.Fatalf("need at least 2 preview frames, got %d", len(frames))
	}
	got := resolveFrames(frames, []Layer{
		{Mark: MarkLine},
		{Mark: MarkRule, Value: 80, Label: "SLO 80"},
	}, nil)

	rules := 0
	for _, s := range got {
		if s.layer.Mark == MarkRule {
			rules++
		}
	}
	if rules != 1 {
		t.Errorf("resolved %d rule series across %d frames, want 1", rules, len(frames))
	}

	// A rule is chrome and takes no palette slot, so adding one must not
	// recolour the series around it.
	withoutRule := resolveFrames(frames, []Layer{{Mark: MarkLine}}, nil)
	for i, s := range withoutRule {
		if got[i].colorIdx != s.colorIdx {
			t.Errorf("series %q changed palette slot from %d to %d when a rule was added",
				s.label, s.colorIdx, got[i].colorIdx)
		}
	}
	for _, s := range got {
		if s.layer.Mark == MarkRule && s.colorIdx >= 0 {
			t.Errorf("rule took palette slot %d; it should take none", s.colorIdx)
		}
	}
}
