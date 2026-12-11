package data

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
)

// fakeSeriesSource is a tiny in-memory SeriesSource[float64] used by
// chart-widget tests. Query plays back canned data; Changes is unused
// here but satisfies the interface contract.
type fakeSeriesSource struct {
	data    map[string][]SeriesPoint[float64]
	changes core.Publisher[Change[float64]]
}

func (f *fakeSeriesSource) Changes() *core.Publisher[Change[float64]] {
	return &f.changes
}

func (f *fakeSeriesSource) Query(q SeriesQuery, done func(map[string][]SeriesPoint[float64], error)) {
	_ = q
	done(f.data, nil)
}

// Compile-time assertion: fakeSeriesSource satisfies SeriesSource[float64].
var _ SeriesSource[float64] = (*fakeSeriesSource)(nil)

func TestAggregateKindWire(t *testing.T) {
	cases := []struct {
		k    AggregateKind
		want string
	}{
		{AggAvg, "avg"}, {AggSum, "sum"}, {AggMin, "min"}, {AggMax, "max"},
		{AggFirst, "first"}, {AggLast, "last"}, {AggCount, "count"},
	}
	for _, c := range cases {
		if got := c.k.Wire(); got != c.want {
			t.Errorf("%d.Wire() = %q, want %q", c.k, got, c.want)
		}
	}
}

func TestFillKindWire(t *testing.T) {
	cases := []struct {
		f    FillKind
		want string
	}{
		{FillNone, "NONE"}, {FillLOCF, "LOCF"}, {FillInterpolate, "INTERPOLATE"},
	}
	for _, c := range cases {
		if got := c.f.Wire(); got != c.want {
			t.Errorf("%d.Wire() = %q, want %q", c.f, got, c.want)
		}
	}
}

func TestFakeSeriesSource_RoundTrip(t *testing.T) {
	t0 := time.Date(2026, 5, 29, 0, 0, 0, 0, time.UTC)
	src := &fakeSeriesSource{
		data: map[string][]SeriesPoint[float64]{
			"cpu_pct": {{T: t0, V: 12}, {T: t0.Add(time.Minute), V: 18}},
			"mem_pct": {{T: t0, V: 50}},
		},
	}
	var got map[string][]SeriesPoint[float64]
	src.Query(SeriesQuery{Bucket: time.Minute}, func(m map[string][]SeriesPoint[float64], err error) {
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		got = m
	})
	if len(got["cpu_pct"]) != 2 || got["cpu_pct"][1].V != 18 {
		t.Errorf("cpu_pct = %+v", got["cpu_pct"])
	}
	if len(got["mem_pct"]) != 1 || got["mem_pct"][0].V != 50 {
		t.Errorf("mem_pct = %+v", got["mem_pct"])
	}
}
