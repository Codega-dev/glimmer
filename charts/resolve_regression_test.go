package charts

import (
	"math"
	"testing"

	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/stats"
)

func relErr(got, want float64) float64 {
	if want == 0 {
		if got == 0 {
			return 0
		}
		return math.Abs(got)
	}
	return math.Abs((got - want) / want)
}

func TestPolyRegressionOnTimeAxis(t *testing.T) {
	n := 60
	base := int64(1700000000000)
	day := int64(86400000)

	for _, deg := range []int{2, 3} {
		t.Run("degree", func(t *testing.T) {
			_ = deg
		})
	}

	for _, degree := range []int{2, 3} {
		t.Run("deg", func(t *testing.T) {
			xs := make([]float64, n)
			ys := make([]float64, n)
			for i := range xs {
				xs[i] = float64(base + int64(i)*day)
				d := float64(i)
				if degree == 2 {
					ys[i] = 3*d*d + 2*d + 1
				} else {
					ys[i] = 2*d*d*d - 3*d*d + 4*d - 5
				}
			}
			fr := data.NewFrame("f", data.NumberField("x", xs), data.NumberField("y", ys))

			got := resolveFrames([]data.Frame{fr}, []Layer{{
				Mark: MarkLine, X: "x", Y: "y", Stat: StatLinReg, Degree: degree,
			}}, nil)
			if len(got) != 1 {
				t.Fatal("expected one series")
			}
			s := got[0]
			for i := range s.xs {
				d := (s.xs[i] - float64(base)) / float64(day)
				var want float64
				if degree == 2 {
					want = 3*d*d + 2*d + 1
				} else {
					want = 2*d*d*d - 3*d*d + 4*d - 5
				}
				if relErr(s.ys[i], want) > 1e-6 {
					t.Fatalf("sample %d: got %v want %v relerr %v", i, s.ys[i], want, relErr(s.ys[i], want))
				}
			}

			// shifted x
			xs2 := make([]float64, n)
			for i := range xs2 {
				xs2[i] = float64(i) * float64(day)
			}
			fr2 := data.NewFrame("f", data.NumberField("x", xs2), data.NumberField("y", ys))
			got2 := resolveFrames([]data.Frame{fr2}, []Layer{{
				Mark: MarkLine, X: "x", Y: "y", Stat: StatLinReg, Degree: degree,
			}}, nil)
			s2 := got2[0]
			if len(s.ys) != len(s2.ys) {
				t.Fatal("length mismatch")
			}
			for i := range s.ys {
				if relErr(s.ys[i], s2.ys[i]) > 1e-9 {
					t.Fatalf("shifted mismatch %d: %v vs %v", i, s.ys[i], s2.ys[i])
				}
			}
		})
	}
}

func TestUncertaintyBandQuantileCached(t *testing.T) {
	fr := data.NewFrame("f",
		data.NumberField("x", []float64{1, 2, 3, 4}),
		data.NumberField("y", []float64{10, 20, 30, 40}),
		data.NumberField("sd", []float64{2, 4, 6, 8}),
		data.NumberField("n", []float64{4, 9, 4, 9}),
	)
	got := resolveFrames([]data.Frame{fr}, []Layer{{
		Mark: MarkLine, X: "x", Y: "y", Spread: "sd", Count: "n", Uncertainty: UncertaintyCI, Level: 0.95,
	}}, nil)
	s := got[0]
	level := 0.95
	counts := []float64{4, 9, 4, 9}
	sd := []float64{2, 4, 6, 8}
	for i := range s.ys {
		n := counts[i]
		wantHw := stats.TQuantile(level, int(n)-1) * sd[i] / math.Sqrt(n)
		gotHw := (s.his[i] - s.los[i]) / 2
		if math.Abs(gotHw-wantHw) > 1e-12 {
			t.Errorf("index %d: got %v want %v", i, gotHw, wantHw)
		}
	}
}
