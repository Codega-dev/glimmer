package data

import (
	"math"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/numfmt"
)

// Compile-time proof that every adapter really is a FrameSource — the whole
// point of the adapters is that a chart binds to any of them identically.
var (
	_ FrameSource = (*seriesFrames)(nil)
	_ FrameSource = (*rowFrames)(nil)
	_ FrameSource = (*staticFrames)(nil)
)

func TestFrameValidCatchesMisalignment(t *testing.T) {
	ok := NewFrame("f",
		NumberField("a", []float64{1, 2, 3}),
		StringField("b", []string{"x", "y", "z"}),
	)
	if !ok.Valid() {
		t.Fatal("aligned frame reported invalid")
	}
	if got := ok.Len(); got != 3 {
		t.Fatalf("Len = %d, want 3", got)
	}

	bad := NewFrame("f",
		NumberField("a", []float64{1, 2, 3}),
		StringField("b", []string{"x"}),
	)
	if bad.Valid() {
		t.Fatal("misaligned frame reported valid — the alignment invariant is what lets a renderer walk indices without bounds checks")
	}
}

func TestFieldCoercions(t *testing.T) {
	when := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
	tf := TimeField("t", []time.Time{when})
	if got, want := tf.Num(0), float64(when.UnixMilli()); got != want {
		t.Errorf("time read as Num = %v, want %v (unix millis is the scalar a time scale projects)", got, want)
	}
	if !tf.Time(0).Equal(when) {
		t.Errorf("Time(0) = %v, want %v", tf.Time(0), when)
	}

	nf := NumberField("n", []float64{1.5})
	if !nf.Time(0).Equal(time.UnixMilli(1)) {
		t.Errorf("number read as Time = %v, want epoch+1ms", nf.Time(0))
	}

	sf := StringField("s", []string{"hello"})
	if !math.IsNaN(sf.Num(0)) {
		t.Error("string read as Num should be NaN — a category has no position on a continuous axis")
	}

	// Out-of-range reads must not panic; they report the missing markers.
	for _, f := range []Field{tf, nf, sf} {
		if !math.IsNaN(f.Num(99)) {
			t.Errorf("%s: out-of-range Num should be NaN", f.Name)
		}
		if !f.Time(-1).IsZero() {
			t.Errorf("%s: out-of-range Time should be zero", f.Name)
		}
		if f.Str(99) != "" {
			t.Errorf("%s: out-of-range Str should be empty", f.Name)
		}
	}
}

func TestFieldDisplayNameFallsBackToName(t *testing.T) {
	f := NumberField("cpu", nil)
	if f.DisplayName() != "cpu" {
		t.Errorf("DisplayName = %q, want %q", f.DisplayName(), "cpu")
	}
	if f.WithLabel("CPU %").DisplayName() != "CPU %" {
		t.Error("Label should win over Name for display")
	}
}

func TestFramesFromSeries(t *testing.T) {
	base := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
	res := map[string][]SeriesPoint[float64]{
		"b-west": {{T: base, V: 2}, {T: base.Add(time.Minute), V: 3}},
		"a-east": {{T: base, V: 1}},
	}
	frames := FramesFromSeries(res, "value")
	if len(frames) != 2 {
		t.Fatalf("got %d frames, want 2", len(frames))
	}
	// Sorted key order keeps the result deterministic for a caller with no
	// ordering of its own.
	if frames[0].Name != "a-east" || frames[1].Name != "b-west" {
		t.Errorf("frames not in sorted key order: %q, %q", frames[0].Name, frames[1].Name)
	}
	if frames[1].Len() != 2 {
		t.Errorf("b-west frame Len = %d, want 2", frames[1].Len())
	}
	if _, ok := frames[0].Field("value"); !ok {
		t.Error("value column missing")
	}
	if _, ok := frames[0].FirstOfKind(KindTime); !ok {
		t.Error("time column missing")
	}
}

func TestFramesFromSeriesNamesUngroupedByValue(t *testing.T) {
	res := map[string][]SeriesPoint[float64]{"": {{T: time.Now(), V: 1}}}
	frames := FramesFromSeries(res, "latency")
	if len(frames) != 1 || frames[0].Name != "latency" {
		t.Fatalf("ungrouped frame name = %q, want %q so a legend has something to show", frames[0].Name, "latency")
	}
}

func TestFrameFromRowsInfersKinds(t *testing.T) {
	when := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
	rows := []Row{
		{Record: map[string]any{
			"n":    42,
			"f":    1.5,
			"ns":   "17.25",
			"t":    when,
			"ts":   when.Format(time.RFC3339),
			"s":    "east",
			"flag": true,
		}},
	}
	fr := FrameFromRows(rows, RowFrameSpec{})

	want := map[string]FieldKind{
		"n": KindNumber, "f": KindNumber, "ns": KindNumber,
		"t": KindTime, "ts": KindTime,
		"s": KindString, "flag": KindNumber,
	}
	for name, kind := range want {
		f, ok := fr.Field(name)
		if !ok {
			t.Errorf("column %q missing", name)
			continue
		}
		if f.Kind != kind {
			t.Errorf("column %q kind = %v, want %v", name, f.Kind, kind)
		}
	}
	if f, _ := fr.Field("ns"); f.Nums[0] != 17.25 {
		t.Errorf("numeric-looking string parsed to %v, want 17.25 — servers hand back decimals as strings often enough that treating them as categories silently breaks an axis", f.Nums[0])
	}
}

func TestFrameFromRowsMissingValuesAreMarkers(t *testing.T) {
	rows := []Row{
		{Record: map[string]any{"a": 1.0, "s": "x"}},
		{Record: map[string]any{}}, // every column absent
	}
	fr := FrameFromRows(rows, RowFrameSpec{Columns: []string{"a", "s"}})
	af, _ := fr.Field("a")
	sf, _ := fr.Field("s")
	if !math.IsNaN(af.Nums[1]) {
		t.Errorf("missing number = %v, want NaN so a gap stays distinguishable from a real zero", af.Nums[1])
	}
	if sf.Strs[1] != "" {
		t.Errorf("missing string = %q, want empty", sf.Strs[1])
	}
}

func TestFrameFromRowsHonoursSpec(t *testing.T) {
	rows := []Row{{Record: map[string]any{"a": 1.0, "b": 2.0, "c": 3.0}}}

	fr := FrameFromRows(rows, RowFrameSpec{Columns: []string{"c", "a"}})
	if len(fr.Fields) != 2 || fr.Fields[0].Name != "c" || fr.Fields[1].Name != "a" {
		t.Errorf("explicit column order not honoured: %v", fieldNames(fr))
	}

	many := make([]Row, 10)
	for i := range many {
		many[i] = Row{Record: map[string]any{"a": float64(i)}}
	}
	capped := FrameFromRows(many, RowFrameSpec{Limit: 4})
	if capped.Len() != 4 {
		t.Errorf("Limit ignored: Len = %d, want 4", capped.Len())
	}

	united := FrameFromRows([]Row{
		{Record: map[string]any{"when": "2026-03-02T09:00:00Z"}},
	}, RowFrameSpec{Columns: []string{"when"}, TimeColumn: "when"})
	if f, _ := united.Field("when"); f.Kind != KindTime {
		t.Error("TimeColumn should force a time kind")
	}

	withUnit := FrameFromRows(rows, RowFrameSpec{
		Columns: []string{"a"},
		Units:   map[string]string{"a": "ms"},
	})
	if f, _ := withUnit.Field("a"); f.Unit != "ms" {
		t.Errorf("unit = %q, want %q", f.Unit, "ms")
	}
}

func TestRowFrameSpecFormats(t *testing.T) {
	rows := []Row{{Record: map[string]any{"a": 1.0, "b": 2.0}}}
	fr := FrameFromRows(rows, RowFrameSpec{
		Columns: []string{"a", "b"},
		Formats: map[string]numfmt.Format{
			"a": {Kind: numfmt.KindCurrency, Decimals: 2},
		},
	})
	want := numfmt.Format{Kind: numfmt.KindCurrency, Decimals: 2}
	if f, _ := fr.Field("a"); f.Format != want {
		t.Errorf("field a Format = %+v, want %+v", f.Format, want)
	}
	zero := numfmt.Format{}
	if f, _ := fr.Field("b"); f.Format != zero {
		t.Errorf("field b Format = %+v, want the zero Format", f.Format)
	}
}

// The ascending-time invariant is only useful if the OTHER columns move with
// the timestamps. A sort that reorders the time column alone would silently
// pair every value with the wrong instant — data corruption that looks like a
// working chart, which is exactly why this is asserted rather than assumed.
func TestFrameFromRowsSortsRowsTogether(t *testing.T) {
	base := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
	rows := []Row{
		{Record: map[string]any{"t": base.Add(3 * time.Hour), "v": 30.0, "tag": "c"}},
		{Record: map[string]any{"t": base.Add(1 * time.Hour), "v": 10.0, "tag": "a"}},
		{Record: map[string]any{"t": base.Add(2 * time.Hour), "v": 20.0, "tag": "b"}},
	}
	fr := FrameFromRows(rows, RowFrameSpec{Columns: []string{"t", "v", "tag"}, TimeColumn: "t"})

	tf, _ := fr.Field("t")
	vf, _ := fr.Field("v")
	gf, _ := fr.Field("tag")
	for i := 1; i < tf.Len(); i++ {
		if tf.Times[i].Before(tf.Times[i-1]) {
			t.Fatalf("time column not ascending at %d", i)
		}
	}
	wantV := []float64{10, 20, 30}
	wantTag := []string{"a", "b", "c"}
	for i := range wantV {
		if vf.Nums[i] != wantV[i] {
			t.Errorf("value[%d] = %v, want %v — a value drifted away from its timestamp", i, vf.Nums[i], wantV[i])
		}
		if gf.Strs[i] != wantTag[i] {
			t.Errorf("tag[%d] = %q, want %q", i, gf.Strs[i], wantTag[i])
		}
	}
}

func TestCoerceNumber(t *testing.T) {
	when := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
	cases := []struct {
		in   any
		want float64
	}{
		{float64(1.5), 1.5}, {float32(2.5), 2.5},
		{int(3), 3}, {int8(4), 4}, {int16(5), 5}, {int32(6), 6}, {int64(7), 7},
		{uint(8), 8}, {uint8(9), 9}, {uint16(10), 10}, {uint32(11), 11}, {uint64(12), 12},
		{true, 1}, {false, 0},
		{"13.5", 13.5}, {"  14  ", 14},
		{when, float64(when.UnixMilli())},
	}
	for _, c := range cases {
		if got := CoerceNumber(c.in); got != c.want {
			t.Errorf("CoerceNumber(%v) = %v, want %v", c.in, got, c.want)
		}
	}
	for _, bad := range []any{nil, "east", struct{}{}} {
		if !math.IsNaN(CoerceNumber(bad)) {
			t.Errorf("CoerceNumber(%v) should be NaN", bad)
		}
	}
}

func TestSeriesFramesAdapts(t *testing.T) {
	base := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
	src := &fakeSeriesSource{data: map[string][]SeriesPoint[float64]{
		"a": {{T: base, V: 1}, {T: base.Add(time.Minute), V: 2}},
	}}
	fs := SeriesFrames(src)

	reloads := 0
	fs.Changes().Subscribe(func(Change[Frame]) { reloads++ })

	var got []Frame
	fs.QueryFrames(SeriesQuery{Value: "cpu"}, func(f []Frame, err error) {
		if err != nil {
			t.Fatalf("QueryFrames: %v", err)
		}
		got = f
	})
	if len(got) != 1 || got[0].Name != "a" {
		t.Fatalf("frames = %v, want one named 'a'", got)
	}
	if _, ok := got[0].Field("cpu"); !ok {
		t.Error("value column should be named from SeriesQuery.Value")
	}

	src.changes.Publish(Change[float64]{Kind: ChangeUpdate})
	if reloads != 1 {
		t.Errorf("inner change published %d reloads, want 1", reloads)
	}
}

func TestSeriesFrames_CloseStopsForwarding(t *testing.T) {
	src := &fakeSeriesSource{data: map[string][]SeriesPoint[float64]{}}
	fs := SeriesFrames(src)
	reloads := 0
	fs.Changes().Subscribe(func(Change[Frame]) { reloads++ })

	fs.(*seriesFrames).Close()
	src.changes.Publish(Change[float64]{Kind: ChangeUpdate})
	if reloads != 0 {
		t.Errorf("publish after Close reached the adapter: %d reloads, want 0", reloads)
	}
}

func TestRowFramesAdapts(t *testing.T) {
	src := &fakeRows{rows: []Row{
		{Record: map[string]any{"x": 1.0, "y": 2.0}},
		{Record: map[string]any{"x": 3.0, "y": 4.0}},
	}}
	fs := RowFrames(src, RowFrameSpec{Columns: []string{"x", "y"}})

	reloads := 0
	fs.Changes().Subscribe(func(Change[Frame]) { reloads++ })

	var got []Frame
	fs.QueryFrames(SeriesQuery{}, func(f []Frame, err error) {
		if err != nil {
			t.Fatalf("QueryFrames: %v", err)
		}
		got = f
	})
	if len(got) != 1 || got[0].Len() != 2 {
		t.Fatalf("frames = %v, want one frame of 2 rows", got)
	}

	src.changes.Publish(Change[Row]{Kind: ChangeInsert})
	if reloads != 1 {
		t.Errorf("inner change published %d reloads, want 1", reloads)
	}
}

func TestRowFrames_CloseStopsForwarding(t *testing.T) {
	src := &fakeRows{rows: []Row{{Record: map[string]any{"x": 1.0, "y": 2.0}}}}
	fs := RowFrames(src, RowFrameSpec{Columns: []string{"x", "y"}})
	reloads := 0
	fs.Changes().Subscribe(func(Change[Frame]) { reloads++ })

	fs.(*rowFrames).Close()
	src.changes.Publish(Change[Row]{Kind: ChangeInsert})
	if reloads != 0 {
		t.Errorf("publish after Close reached the adapter: %d reloads, want 0", reloads)
	}
}

func TestStaticFramesServesLiterals(t *testing.T) {
	fr := NewFrame("f", NumberField("a", []float64{1}))
	fs := StaticFrames(fr)
	called := false
	fs.QueryFrames(SeriesQuery{}, func(got []Frame, err error) {
		called = true
		if len(got) != 1 || got[0].Name != "f" {
			t.Errorf("frames = %v, want the literal frame", got)
		}
	})
	// Synchronous delivery is what lets a test assert without pumping a
	// Poller, and what lets a designer preview paint on the first frame.
	if !called {
		t.Fatal("StaticFrames should call done synchronously")
	}
}

func TestSeriesQueryValueNameDefaults(t *testing.T) {
	if got := (SeriesQuery{}).ValueName(); got != "value" {
		t.Errorf("ValueName = %q, want %q", got, "value")
	}
	if got := (SeriesQuery{Value: "rps"}).ValueName(); got != "rps" {
		t.Errorf("ValueName = %q, want %q", got, "rps")
	}
}

func TestAggStdDevWire(t *testing.T) {
	if got := AggStdDev.Wire(); got != "stddev" {
		t.Errorf("AggStdDev.Wire() = %q, want %q — a mean±σ band depends on the server understanding this", got, "stddev")
	}
}

func TestFrameHelpers(t *testing.T) {
	fr := NewFrame("f",
		TimeField("t", []time.Time{time.Now()}),
		NumberField("a", []float64{1}),
		NumberField("b", []float64{2}),
		StringField("g", []string{"x"}),
	)
	if got := len(fr.NumberFields()); got != 2 {
		t.Errorf("NumberFields = %d, want 2", got)
	}
	if fr.FieldIndex("b") != 2 {
		t.Errorf("FieldIndex(b) = %d, want 2", fr.FieldIndex("b"))
	}
	if fr.FieldIndex("nope") != -1 {
		t.Error("FieldIndex of a missing column should be -1")
	}
	tagged := fr.WithMeta("bucket", time.Hour)
	if tagged.Meta["bucket"] != time.Hour {
		t.Error("WithMeta did not carry the annotation")
	}
	if fr.Meta != nil {
		t.Error("WithMeta must not mutate the receiver — frames pass by value between stages")
	}
}

func fieldNames(fr Frame) []string {
	out := make([]string, len(fr.Fields))
	for i, f := range fr.Fields {
		out[i] = f.Name
	}
	return out
}
