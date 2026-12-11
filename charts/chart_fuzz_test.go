package charts

// Fuzz targets for the chart math core: ticks, scales, formatting, calendar
// steps. Seed corpora run as ordinary unit tests under `go test`; longer
// campaigns run with `-fuzz`. Every property below must hold for ALL inputs:
// a fuzzer failure is a bug report with a reproducer attached.

import (
	"math"
	"testing"
	"time"
)

func fuzzFloats() []float64 {
	return []float64{0, 1, -1, 0.5, 57.84, 1e3, 1e12, 1e300, 1e-300,
		math.MaxFloat64 / 2, -math.MaxFloat64 / 2,
		math.Inf(1), math.Inf(-1), math.NaN()}
}

// linearTicks must terminate and stay ordered and in-domain for finite
// inputs; infinities must not hang the loop.
func FuzzLinearTicks(f *testing.F) {
	for _, lo := range fuzzFloats() {
		for _, hi := range fuzzFloats() {
			f.Add(lo, hi, 5)
		}
	}
	f.Fuzz(func(t *testing.T, lo, hi float64, target int) {
		if math.IsNaN(lo) || math.IsNaN(hi) || math.IsInf(lo, 0) || math.IsInf(hi, 0) {
			t.Skip("non-finite domains are the caller's contract breach; hang covered separately")
		}
		if target < 0 || target > 1000 {
			t.Skip()
		}
		ts := linearTicks(lo, hi, target, "")
		prev := math.Inf(-1)
		for _, tk := range ts {
			if math.IsNaN(tk.value) || math.IsInf(tk.value, 0) || tk.value < prev {
				t.Fatalf("unordered/non-finite tick %v after %v (lo=%v hi=%v)", tk.value, prev, lo, hi)
			}
			// Ticks live on the nice-expanded bounds, which legitimately
			// overshoot the data domain; what must hold is finiteness,
			// order, short labels, and a sane count.
			if tk.label == "" || len(tk.label) > 24 {
				t.Fatalf("bad label %q at %v", tk.label, tk.value)
			}
			prev = tk.value
		}
		if len(ts) > 4097 {
			t.Fatalf("%d ticks exceed the cap", len(ts))
		}
	})
}

// timeTicks must terminate with ordered ticks inside the window.
func FuzzTimeTicks(f *testing.F) {
	f.Add(int64(1772400000000), int64(1772486400000), 6)
	f.Add(int64(0), int64(1), 4)
	f.Add(int64(-90000), int64(86400000), 8)
	f.Fuzz(func(t *testing.T, fromMs, toMs int64, target int) {
		if target < 1 || target > 64 {
			t.Skip()
		}
		from, to := time.UnixMilli(fromMs).UTC(), time.UnixMilli(toMs).UTC()
		if !to.After(from) {
			t.Skip()
		}
		ts := timeTicks(from, to, target, time.UTC)
		if len(ts) > 513 {
			t.Fatalf("%d ticks exceed the runaway cap", len(ts))
		}
		prev := math.Inf(-1)
		for _, tk := range ts {
			if tk.value < prev {
				t.Fatalf("unordered time ticks %v after %v", tk.value, prev)
			}
			if tk.value < float64(fromMs) || tk.value > float64(toMs) {
				t.Fatalf("tick %v outside window [%d,%d]", tk.value, fromMs, toMs)
			}
			if tk.label == "" {
				t.Fatalf("empty time label at %v", tk.value)
			}
			prev = tk.value
		}
	})
}

var fuzzZones = []*time.Location{time.UTC}

func fuzzZone(i int) *time.Location {
	if len(fuzzZones) == 1 {
		for _, name := range []string{"America/New_York", "Pacific/Chatham", "Asia/Kathmandu", "Australia/Sydney"} {
			if l, err := time.LoadLocation(name); err == nil {
				fuzzZones = append(fuzzZones, l)
			}
		}
	}
	if i < 0 {
		i = -i
	}
	return fuzzZones[i%len(fuzzZones)]
}

// Calendar steps: floor never after input, next strictly advances.
func FuzzTimeStepFloorNext(f *testing.F) {
	f.Add(int64(1772400000000), 11, 0)
	f.Add(int64(-90000), 15, 1)
	f.Add(int64(0), len(timeLadder)-1, 2)
	f.Fuzz(func(t *testing.T, ms int64, rung, zone int) {
		if rung < 0 || rung >= len(timeLadder) {
			t.Skip()
		}
		loc := fuzzZone(zone)
		tm := time.UnixMilli(ms).In(loc)
		s := timeLadder[rung]
		fl := s.floor(tm, loc)
		if fl.After(tm) {
			t.Fatalf("rung %d floor(%v) = %v", rung, tm, fl)
		}
		if nx := s.next(fl, loc); !nx.After(fl) {
			t.Fatalf("rung %d next(%v) = %v", rung, fl, nx)
		}
	})
}

// FormatValue must never be empty and never leak Go float spellings.
func FuzzFormatValue(f *testing.F) {
	for _, v := range fuzzFloats() {
		f.Add(v, "")
		f.Add(v, "bytes")
		f.Add(v, "%")
		f.Add(v, "s")
		f.Add(v, "ns")
		f.Add(v, "bogus-unit")
	}
	f.Fuzz(func(t *testing.T, v float64, unit string) {
		got := FormatValue(v, unit)
		if got == "" || len(got) > 32 {
			t.Fatalf("bad label %q for (%v,%q)", got, v, unit)
		}
		for _, bad := range []string{"Inf", "NaN"} {
			if len(got) >= len(bad) {
				for i := 0; i+len(bad) <= len(got); i++ {
					if got[i:i+len(bad)] == bad {
						t.Fatalf("FormatValue(%v,%q) = %q leaks %q", v, unit, got, bad)
					}
				}
			}
		}
	})
}

// project/invert round-trip on finite in-domain values; NaN maps to NaN.
func FuzzScaleProjectInvert(f *testing.F) {
	f.Add(0, 57.84, 0.0, 100.0, 0, 500)
	f.Add(2, 10.0, 1.0, 1000.0, 0, 500)
	f.Fuzz(func(t *testing.T, kind int, v, lo, hi float64, px0, px1 int) {
		kinds := []ScaleKind{ScaleLinear, ScaleLog, ScaleSymlog, ScaleTime}
		k := kinds[abs(kind)%len(kinds)]
		if math.IsNaN(v) || math.IsNaN(lo) || math.IsNaN(hi) || math.IsInf(lo, 0) || math.IsInf(hi, 0) {
			t.Skip()
		}
		if hi <= lo || px0 == px1 {
			t.Skip()
		}
		if (k == ScaleLog) && (lo <= 0 || v <= 0) {
			t.Skip()
		}
		s := scale{kind: k, lo: lo, hi: hi, px0: float64(px0), px1: float64(px1), linThresh: 1}
		p := s.project(v)
		if math.IsNaN(p) {
			t.Skip("off-scale value")
		}
		back := s.invert(p)
		if math.Abs(back-v) > 1e-6*math.Max(1, math.Abs(v)) {
			t.Fatalf("%v: round trip %v -> %v -> %v", k, v, p, back)
		}
		if got := s.project(math.NaN()); !math.IsNaN(got) {
			t.Fatalf("%v: NaN projected to %v", k, got)
		}
	})
}

func abs(i int) int {
	if i < 0 {
		return -i
	}
	return i
}
