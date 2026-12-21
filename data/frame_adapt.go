package data

import (
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/numfmt"
	"github.com/ricochet2200/glimmer/timefmt"
)

// This file adapts every source shape glimmer already speaks into the frame
// contract, so binding a chart never means writing a new backend. A series
// source becomes one frame per group key; a row source becomes one wide frame
// of inferred columns; a literal slice of frames becomes a static source for
// previews and tests.

// FramesFromSeries converts a series query result into one frame per group
// key: fields are [time, <valueName>]. Keys are visited in sorted order so a
// caller that has no stable ordering of its own still gets a deterministic
// result; a chart layers its own key→colour stability on top.
//
// An empty key (the ungrouped case) yields a frame named after valueName
// rather than "", so a legend has something to show.
func FramesFromSeries(result map[string][]SeriesPoint[float64], valueName string) []Frame {
	if valueName == "" {
		valueName = "value"
	}
	keys := make([]string, 0, len(result))
	for k := range result {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	out := make([]Frame, 0, len(keys))
	for _, k := range keys {
		pts := result[k]
		times := make([]time.Time, len(pts))
		vals := make([]float64, len(pts))
		for i, p := range pts {
			times[i] = p.T
			vals[i] = p.V
		}
		name := k
		if name == "" {
			name = valueName
		}
		out = append(out, NewFrame(name,
			TimeField("time", times),
			NumberField(valueName, vals).WithLabel(name),
		))
	}
	return out
}

// seriesFrames adapts a SeriesSource[float64] to the frame contract. It can
// only ever serve one aggregate — the underlying interface returns a single
// value per bucket — so a multi-aggregate query degrades to its primary
// Aggregate rather than failing.
type seriesFrames struct {
	src     SeriesSource[float64]
	changes core.Publisher[Change[Frame]]
	unsub   func()
}

// SeriesFrames wraps a series source as a FrameSource. Change notifications
// are forwarded as a coarse reload: the inner source publishes deltas about
// float samples, which carry no frame-level identity to map onto.
func SeriesFrames(src SeriesSource[float64]) FrameSource {
	if src == nil {
		return nil
	}
	sf := &seriesFrames{src: src}
	sf.unsub = src.Changes().Subscribe(func(Change[float64]) {
		sf.changes.Publish(Change[Frame]{Kind: ChangeReload})
	})
	return sf
}

func (s *seriesFrames) Changes() *core.Publisher[Change[Frame]] { return &s.changes }

// Close unsubscribes from the wrapped series source, so a discarded
// seriesFrames stops forwarding its reloads.
func (s *seriesFrames) Close() {
	if s.unsub != nil {
		s.unsub()
	}
}

func (s *seriesFrames) QueryFrames(q SeriesQuery, done func([]Frame, error)) {
	s.src.Query(q, func(res map[string][]SeriesPoint[float64], err error) {
		if err != nil {
			done(nil, err)
			return
		}
		done(FramesFromSeries(res, q.ValueName()), nil)
	})
}

// Poll forwards to the wrapped source when it drains asynchronously.
func (s *seriesFrames) Poll() {
	if p, ok := s.src.(Poller); ok {
		p.Poll()
	}
}

// RowFrameSpec configures how a row source is projected into a frame.
//
// Columns names the Record keys to extract, in order. Leaving it empty means
// "every key present on the first row", sorted for determinism — enough for a
// preview, but a bound chart always names its columns so the frame's shape
// does not drift with the data.
//
// Limit caps how many rows are pulled. A scatter plot over a table is the
// motivating case and tens of thousands of points is already past what a
// reader can see, so the cap is a guardrail rather than a policy.
type RowFrameSpec struct {
	Columns []string
	Limit   int
	// TimeColumn, when named, is parsed as a timestamp even if its values
	// arrive as strings. Other columns are inferred.
	TimeColumn string
	// Units maps a column name to its display unit ("ms", "%").
	Units map[string]string
	// Formats maps a column name to the structured number format written
	// around its numbers. A column with no entry, or an entry whose Kind is
	// KindAuto, keeps the zero Format and formats by Unit as before.
	Formats map[string]numfmt.Format
}

const defaultRowFrameLimit = 5000

// FrameFromRows projects rows into one wide frame, inferring each column's
// kind from the first non-nil value it sees: a number (any Go numeric type),
// a time (time.Time, or a string that parses as RFC3339), else a string.
//
// Rows whose Record lacks a column contribute NaN / the zero time / "" — the
// missing-value markers the frame invariants define, so a gap stays visible as
// a gap.
func FrameFromRows(rows []Row, spec RowFrameSpec) Frame {
	cols := spec.Columns
	if len(cols) == 0 {
		cols = inferColumns(rows)
	}
	if len(cols) == 0 {
		return Frame{}
	}
	n := len(rows)
	if spec.Limit > 0 && n > spec.Limit {
		n = spec.Limit
	}
	rows = rows[:n]

	fr := Frame{Fields: make([]Field, 0, len(cols))}
	for _, c := range cols {
		kind := inferKind(rows, c)
		if c == spec.TimeColumn {
			kind = KindTime
		}
		f := buildField(rows, c, kind)
		if u := spec.Units[c]; u != "" {
			f = f.WithUnit(u)
		}
		if nf := spec.Formats[c]; nf.Kind != numfmt.KindAuto {
			f = f.WithFormat(nf)
		}
		fr.AddField(f)
	}
	sortFrameByTime(&fr)
	return fr
}

// inferColumns collects the union of Record keys across the rows, sorted.
// Scanning every row rather than only the first matters for sparse records,
// where an early row can be missing a column a later one has.
func inferColumns(rows []Row) []string {
	seen := map[string]bool{}
	var out []string
	for _, r := range rows {
		for k := range r.Record {
			if !seen[k] {
				seen[k] = true
				out = append(out, k)
			}
		}
	}
	sort.Strings(out)
	return out
}

// inferKind picks a column kind from the first row that actually carries a
// value for it.
func inferKind(rows []Row, col string) FieldKind {
	for _, r := range rows {
		v, ok := r.Record[col]
		if !ok || v == nil {
			continue
		}
		switch tv := v.(type) {
		case time.Time:
			return KindTime
		case float64, float32, int, int8, int16, int32, int64,
			uint, uint8, uint16, uint32, uint64, bool:
			return KindNumber
		case string:
			if _, ok := timefmt.ParseTime(tv); ok {
				return KindTime
			}
			// A numeric-looking string is a number: GraphQL and JSON both
			// hand back large integers and decimals as strings often enough
			// that treating them as categories would silently break an axis.
			if _, err := strconv.ParseFloat(tv, 64); err == nil {
				return KindNumber
			}
			return KindString
		}
	}
	return KindString
}

func buildField(rows []Row, col string, kind FieldKind) Field {
	switch kind {
	case KindTime:
		vals := make([]time.Time, len(rows))
		for i, r := range rows {
			vals[i], _ = coerceTime(r.Record[col])
		}
		return TimeField(col, vals)
	case KindString:
		vals := make([]string, len(rows))
		for i, r := range rows {
			vals[i] = coerceString(r.Record[col])
		}
		return StringField(col, vals)
	}
	vals := make([]float64, len(rows))
	for i, r := range rows {
		vals[i] = CoerceNumber(r.Record[col])
	}
	return NumberField(col, vals)
}

// CoerceNumber converts a Record value to float64, returning NaN when it is
// absent or not numeric. Exported because every consumer that binds a record
// field to a numeric channel needs exactly this coercion.
func CoerceNumber(v any) float64 {
	switch t := v.(type) {
	case nil:
		return math.NaN()
	case float64:
		return t
	case float32:
		return float64(t)
	case int:
		return float64(t)
	case int8:
		return float64(t)
	case int16:
		return float64(t)
	case int32:
		return float64(t)
	case int64:
		return float64(t)
	case uint:
		return float64(t)
	case uint8:
		return float64(t)
	case uint16:
		return float64(t)
	case uint32:
		return float64(t)
	case uint64:
		return float64(t)
	case bool:
		if t {
			return 1
		}
		return 0
	case time.Time:
		return float64(t.UnixMilli())
	case string:
		if f, err := strconv.ParseFloat(strings.TrimSpace(t), 64); err == nil {
			return f
		}
	}
	return math.NaN()
}

// coerceTime converts a Record value to a timestamp.
func coerceTime(v any) (time.Time, bool) {
	switch t := v.(type) {
	case time.Time:
		return t, true
	case string:
		return timefmt.ParseTime(t)
	case float64:
		return time.UnixMilli(int64(t)), true
	case int64:
		return time.UnixMilli(t), true
	}
	return time.Time{}, false
}

func coerceString(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case time.Time:
		return t.Format(time.RFC3339)
	case float64:
		return formatNum(t)
	case bool:
		return strconv.FormatBool(t)
	}
	return ""
}

// sortFrameByTime restores the ascending-time invariant for a frame built from
// rows, which arrive in whatever order the query's ORDER BY produced. Frames
// with no time column, or already-sorted ones, are left untouched — the common
// case costs one scan and no allocation.
func sortFrameByTime(fr *Frame) {
	ti := -1
	for i, f := range fr.Fields {
		if f.Kind == KindTime {
			ti = i
			break
		}
	}
	if ti < 0 {
		return
	}
	times := fr.Fields[ti].Times
	sorted := true
	for i := 1; i < len(times); i++ {
		if times[i].Before(times[i-1]) {
			sorted = false
			break
		}
	}
	if sorted {
		return
	}
	order := make([]int, len(times))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return times[order[a]].Before(times[order[b]]) })
	for i := range fr.Fields {
		fr.Fields[i] = permuteField(fr.Fields[i], order)
	}
}

// permuteField rebuilds a column in the given row order.
func permuteField(f Field, order []int) Field {
	switch f.Kind {
	case KindTime:
		out := make([]time.Time, len(order))
		for i, j := range order {
			out[i] = f.Times[j]
		}
		f.Times = out
	case KindString:
		out := make([]string, len(order))
		for i, j := range order {
			out[i] = f.Strs[j]
		}
		f.Strs = out
	default:
		out := make([]float64, len(order))
		for i, j := range order {
			out[i] = f.Nums[j]
		}
		f.Nums = out
	}
	return f
}

// rowFrames adapts a PagedSource[Row] to the frame contract — the path a
// scatter plot takes to the same server tables a Tree binds to.
type rowFrames struct {
	src     PagedSource[Row]
	spec    RowFrameSpec
	changes core.Publisher[Change[Frame]]
	unsub   func()
}

// RowFrames wraps a row source as a FrameSource, projecting each page through
// spec. The query's Range/Bucket/GroupBy are not meaningful here — a row
// source has no bucketing contract — so QueryFrames ignores them and pages up
// to spec.Limit rows.
func RowFrames(src PagedSource[Row], spec RowFrameSpec) FrameSource {
	if src == nil {
		return nil
	}
	if spec.Limit <= 0 {
		spec.Limit = defaultRowFrameLimit
	}
	rf := &rowFrames{src: src, spec: spec}
	rf.unsub = src.Changes().Subscribe(func(Change[Row]) {
		rf.changes.Publish(Change[Frame]{Kind: ChangeReload})
	})
	return rf
}

func (r *rowFrames) Changes() *core.Publisher[Change[Frame]] { return &r.changes }

// Close unsubscribes from the wrapped row source, so a discarded rowFrames
// stops forwarding its reloads.
func (r *rowFrames) Close() {
	if r.unsub != nil {
		r.unsub()
	}
}

func (r *rowFrames) QueryFrames(_ SeriesQuery, done func([]Frame, error)) {
	r.src.Page("", 0, r.spec.Limit, func(p Page[Row], err error) {
		if err != nil {
			done(nil, err)
			return
		}
		fr := FrameFromRows(p.Items, r.spec)
		if fr.Len() == 0 && len(fr.Fields) == 0 {
			done(nil, nil)
			return
		}
		done([]Frame{fr}, nil)
	})
}

func (r *rowFrames) Poll() {
	if p, ok := r.src.(Poller); ok {
		p.Poll()
	}
}

// staticFrames serves a fixed set of frames — previews, shots, and tests.
type staticFrames struct {
	frames  []Frame
	changes core.Publisher[Change[Frame]]
}

// StaticFrames wraps literal frames as a source. Useful for a host preview
// (a placed chart shows something before it is bound) and for tests that want
// a deterministic feed with no goroutines involved: done fires synchronously.
func StaticFrames(frames ...Frame) FrameSource {
	return &staticFrames{frames: frames}
}

func (s *staticFrames) Changes() *core.Publisher[Change[Frame]] { return &s.changes }

func (s *staticFrames) QueryFrames(_ SeriesQuery, done func([]Frame, error)) {
	done(s.frames, nil)
}

// SetFrames replaces the served frames and publishes a reload.
func (s *staticFrames) SetFrames(frames []Frame) {
	s.frames = frames
	s.changes.Publish(Change[Frame]{Kind: ChangeReload})
}

// trimFloat formats v with at most prec decimals, dropping trailing zeros so
// "1.500" reads as "1.5" and "2.000" as "2".
func trimFloat(v float64, prec int) string {
	s := strconv.FormatFloat(v, 'f', prec, 64)
	if prec == 0 || !strings.Contains(s, ".") {
		return s
	}
	s = strings.TrimRight(s, "0")
	return strings.TrimSuffix(s, ".")
}
