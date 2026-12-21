package data

import (
	"math"
	"time"

	"github.com/ricochet2200/glimmer/numfmt"
)

// FieldKind classifies what a Field holds. Exactly one of a Field's three
// payload slices is non-nil, and FieldKind says which — the discriminant a
// consumer switches on rather than testing each slice for nil.
type FieldKind int

const (
	// KindNumber: Nums is the payload. NaN is the explicit "no value here"
	// marker (see the Frame invariants) — never a sentinel like 0 or -1.
	KindNumber FieldKind = iota
	// KindTime: Times is the payload.
	KindTime
	// KindString: Strs is the payload — categories, group labels, ids.
	KindString
)

// String returns the lowercase kind name, used in wizard surfaces and debug
// dumps.
func (k FieldKind) String() string {
	switch k {
	case KindTime:
		return "time"
	case KindString:
		return "string"
	}
	return "number"
}

// Field is one typed column of a Frame.
//
// Unit is the display unit a chart axis formats against ("%", "ms", "bytes",
// "req/s"); an empty Unit formats as a plain number. Format is the structured
// number format written around the column's numbers; its zero value
// (numfmt.KindAuto) means "format by Unit as before". Label overrides Name
// for display — the source's column name stays the stable identity a chart
// layer binds by, while Label is what a human reads in a legend.
//
// Field is pure data: a Frame is passed by value between a source, a transform
// and the renderer, and slices are shared rather than copied. That is why
// transforms must produce new Fields instead of writing through the ones they
// were handed.
type Field struct {
	Name   string
	Kind   FieldKind
	Unit   string
	Format numfmt.Format
	Label  string

	Times []time.Time
	Nums  []float64
	Strs  []string
}

// NumberField builds a numeric column over v. The slice is retained, not
// copied.
func NumberField(name string, v []float64) Field {
	return Field{Name: name, Kind: KindNumber, Nums: v}
}

// TimeField builds a timestamp column over v.
func TimeField(name string, v []time.Time) Field {
	return Field{Name: name, Kind: KindTime, Times: v}
}

// StringField builds a categorical/label column over v.
func StringField(name string, v []string) Field {
	return Field{Name: name, Kind: KindString, Strs: v}
}

// WithUnit returns a copy of f carrying the given display unit.
func (f Field) WithUnit(u string) Field { f.Unit = u; return f }

// WithFormat returns a copy of f carrying the given number format.
func (f Field) WithFormat(nf numfmt.Format) Field { f.Format = nf; return f }

// WithLabel returns a copy of f carrying the given display label.
func (f Field) WithLabel(l string) Field { f.Label = l; return f }

// Len is the number of rows in the column.
func (f Field) Len() int {
	switch f.Kind {
	case KindTime:
		return len(f.Times)
	case KindString:
		return len(f.Strs)
	}
	return len(f.Nums)
}

// DisplayName is Label when set, else Name.
func (f Field) DisplayName() string {
	if f.Label != "" {
		return f.Label
	}
	return f.Name
}

// Num reads row i as a float64 so a numeric axis can project any column
// without switching on Kind: a time reads as Unix milliseconds (the scalar a
// time scale projects), a string reads as NaN because it has no position on a
// continuous axis. Out-of-range indices read NaN.
func (f Field) Num(i int) float64 {
	if i < 0 || i >= f.Len() {
		return math.NaN()
	}
	switch f.Kind {
	case KindTime:
		return float64(f.Times[i].UnixMilli())
	case KindString:
		return math.NaN()
	}
	return f.Nums[i]
}

// Time reads row i as a timestamp. A numeric column is interpreted as Unix
// milliseconds, which is the inverse of Num. Out-of-range indices read the
// zero Time.
func (f Field) Time(i int) time.Time {
	if i < 0 || i >= f.Len() {
		return time.Time{}
	}
	switch f.Kind {
	case KindTime:
		return f.Times[i]
	case KindNumber:
		return time.UnixMilli(int64(f.Nums[i]))
	}
	return time.Time{}
}

// Str reads row i as a display string. Numbers and times format compactly
// enough for a tooltip; a chart that needs axis-grade formatting does its own.
func (f Field) Str(i int) string {
	if i < 0 || i >= f.Len() {
		return ""
	}
	switch f.Kind {
	case KindTime:
		return f.Times[i].Format(time.RFC3339)
	case KindString:
		return f.Strs[i]
	}
	return formatNum(f.Nums[i])
}

// Frame is an aligned columnar table — the contract between a source, a
// transform chain and a renderer. Every Field is the same length, so row i is
// a coherent record across all columns and a renderer can walk indices without
// per-row bounds juggling.
//
// A Frame is the whole data surface a chart layer binds against: a layer names
// columns (x, y, lo, hi, color) and the frame supplies them. One series is
// either one numeric column of a wide frame, or one frame of a multi-frame
// result — never a distinct object type, which is what lets a group-by add ten
// series without any config change.
//
// **invariant:** every Field in Fields has the same Len; Frame.Len reports it.
// Helpers that build a Frame enforce this, and Valid re-checks it for frames
// assembled by hand.
// **invariant:** a Frame's time column, when present, is ascending. Sources
// deliver bucketed series in bucket order and the row adapter sorts; the
// renderer's projection and the crosshair's binary search both rely on it.
// **invariant:** a missing numeric value is NaN, never a sentinel — so a gap
// in a line and a real zero are distinguishable.
type Frame struct {
	// Name identifies the frame among a multi-frame result — typically the
	// group-by value a series query returned ("us-east-1", "" for ungrouped).
	// It is the default series label.
	Name string

	// Fields are the columns, in source order.
	Fields []Field

	// Meta carries out-of-band annotations a transform or source attaches:
	// the bucket duration a server aggregated at, the aggregate applied, a
	// note that the frame was downsampled. Charts surface it in tooltips
	// ("grouped by 1h") rather than interpreting it.
	Meta map[string]any
}

// NewFrame builds a frame from fields, without validating their lengths — use
// Valid when the caller cannot guarantee alignment.
func NewFrame(name string, fields ...Field) Frame {
	return Frame{Name: name, Fields: fields}
}

// Len is the row count: the length of the first field, or 0 for an empty
// frame. Per the alignment invariant every field shares it.
func (fr Frame) Len() int {
	if len(fr.Fields) == 0 {
		return 0
	}
	return fr.Fields[0].Len()
}

// Valid reports whether the alignment invariant holds. Cheap enough to assert
// at a source boundary, which is where hand-assembled frames enter.
func (fr Frame) Valid() bool {
	if len(fr.Fields) == 0 {
		return true
	}
	n := fr.Fields[0].Len()
	for _, f := range fr.Fields[1:] {
		if f.Len() != n {
			return false
		}
	}
	return true
}

// FieldIndex returns the position of the named column, or -1. Matching is
// exact and case-sensitive: a column name is an identity, not a label.
func (fr Frame) FieldIndex(name string) int {
	for i, f := range fr.Fields {
		if f.Name == name {
			return i
		}
	}
	return -1
}

// Field looks a column up by name.
func (fr Frame) Field(name string) (Field, bool) {
	if i := fr.FieldIndex(name); i >= 0 {
		return fr.Fields[i], true
	}
	return Field{}, false
}

// FirstOfKind returns the first column of the given kind — how a chart finds
// "the time column" when a layer leaves x unbound.
func (fr Frame) FirstOfKind(k FieldKind) (Field, bool) {
	for _, f := range fr.Fields {
		if f.Kind == k {
			return f, true
		}
	}
	return Field{}, false
}

// NumberFields returns every numeric column — the default y candidates when a
// layer binds no explicit column.
func (fr Frame) NumberFields() []Field {
	out := make([]Field, 0, len(fr.Fields))
	for _, f := range fr.Fields {
		if f.Kind == KindNumber {
			out = append(out, f)
		}
	}
	return out
}

// AddField appends a column. It does not check alignment; the caller owns the
// invariant (Valid re-checks).
func (fr *Frame) AddField(f Field) { fr.Fields = append(fr.Fields, f) }

// WithMeta returns a copy of fr carrying key=value in Meta, allocating the map
// on first use. The Fields slice is shared, not copied — Meta is annotation,
// not a data edit.
func (fr Frame) WithMeta(key string, value any) Frame {
	m := make(map[string]any, len(fr.Meta)+1)
	for k, v := range fr.Meta {
		m[k] = v
	}
	m[key] = value
	fr.Meta = m
	return fr
}

// FrameSource is the frame-shaped data contract a chart binds to. QueryFrames
// is asynchronous like every other source call: done fires when the result is
// ready, possibly from a background goroutine, and a consumer that owns a
// per-frame tick drains it through Poller.
//
// A source is free to ignore parts of q it cannot honour — a static in-memory
// frame ignores Range and Bucket entirely — but a server-backed one is
// expected to push Range, Bucket, Aggregate, Fill and GroupBy down, which is
// what makes zoom semantic rather than cosmetic.
//
// **invariant:** done fires exactly once per QueryFrames call, and every returned
// Frame satisfies the Frame invariants (equal-length fields, ascending time
// column).
type FrameSource interface {
	Source[Frame]
	QueryFrames(q SeriesQuery, done func([]Frame, error))
}

// formatNum renders a float compactly for tooltips and string coercion:
// integral values lose their decimal point, everything else keeps a short
// fraction. Axis labels use the chart's own unit-aware formatter instead.
func formatNum(v float64) string {
	if math.IsNaN(v) {
		return ""
	}
	if v == math.Trunc(v) && math.Abs(v) < 1e15 {
		return trimFloat(v, 0)
	}
	return trimFloat(v, 3)
}
