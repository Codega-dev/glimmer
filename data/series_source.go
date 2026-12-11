package data

import "time"

// SeriesPoint[T] is one (timestamp, value) sample in a time series. T
// is the value type — usually float64 for charting, but the source is
// generic so callers can store int counts, time.Duration latencies, or
// any other scalar without losing type safety.
type SeriesPoint[T any] struct {
	T time.Time
	V T
}

// Range is the closed-open time window a series query covers. Start is
// inclusive, End is exclusive — matches Postgres `recorded_at >= start
// AND recorded_at < end`, which is what the codegen server emits.
//
// Range is also handy for the date/time-range picker shipping with the
// glimmer datetime widget family; both widgets and the SeriesQuery
// below speak the same shape.
type Range struct {
	Start time.Time
	End   time.Time
}

// AggregateKind is the per-bucket reduction. Mirrors the server's
// SeriesAggregate enum so callers stay wire-compatible across the
// network.
type AggregateKind int

const (
	AggAvg AggregateKind = iota
	AggSum
	AggMin
	AggMax
	AggFirst
	AggLast
	AggCount
	// AggStdDev is the per-bucket sample standard deviation. It exists so a
	// mean±σ or standard-error band survives server-side bucketing: once the
	// raw rows stay on the server, spread is unrecoverable from a single
	// aggregated value per bucket, so a chart that wants an honest error band
	// must ask for the spread alongside the mean (see SeriesQuery.Aggregates).
	AggStdDev
)

// Wire returns the lowercase enum text the codegen server's GraphQL
// `aggregate:` argument expects.
func (a AggregateKind) Wire() string {
	switch a {
	case AggSum:
		return "sum"
	case AggMin:
		return "min"
	case AggMax:
		return "max"
	case AggFirst:
		return "first"
	case AggLast:
		return "last"
	case AggCount:
		return "count"
	case AggStdDev:
		return "stddev"
	}
	return "avg"
}

// FillKind decides how the source handles bucket gaps.
//
//   - FillNone: gaps are absent — the bucket simply doesn't appear in
//     the response. Charts render a break in the line.
//   - FillLOCF: "last observation carried forward" — gaps inherit the
//     previous bucket's value. Good for state-like metrics
//     (connection_count, queue_depth).
//   - FillInterpolate: linear interpolation between neighbours. Good
//     for continuous-ish metrics (temperature, throughput).
type FillKind int

const (
	FillNone FillKind = iota
	FillLOCF
	FillInterpolate
)

// Wire returns the GraphQL enum text the server's `fill:` argument
// expects.
func (f FillKind) Wire() string {
	switch f {
	case FillLOCF:
		return "LOCF"
	case FillInterpolate:
		return "INTERPOLATE"
	}
	return "NONE"
}

// SeriesGroupBy is one grouping axis for a chart query. Either a plain
// column name (Column != "" and Depth == 0) or an ltree path-prefix
// group (Column != "" and Depth > 0 → server emits
// `subpath(<column>, 0, Depth)`).
type SeriesGroupBy struct {
	Column string
	Depth  int
}

// SeriesQuery is the chart-side request shape. Maps 1:1 to the
// server's `<series>Series(range, bucket, aggregate, fill, filter,
// groupBy)` field.
type SeriesQuery struct {
	Range     Range
	Bucket    time.Duration
	Aggregate AggregateKind
	Fill      FillKind
	GroupBy   []SeriesGroupBy
	// Filter is an opaque filter map matching the server's `<table>Filter`
	// input. The source layer formats it into the right GraphQL shape;
	// the chart widget passes it through unchanged.
	Filter map[string]any

	// Aggregates, when non-empty, asks for SEVERAL reductions of the same
	// bucket in one round trip — avg alongside stddev and count, say. A
	// FrameSource answers with one numeric column per entry, named by the
	// kind's Wire() text; Aggregate is then ignored.
	//
	// This is what makes uncertainty honest on server-bucketed data: the
	// spread that a mean±σ band needs cannot be recovered downstream once the
	// server has already collapsed each bucket to one number, so it has to be
	// requested up front. A source that cannot serve multiple aggregates
	// falls back to Aggregate alone.
	Aggregates []AggregateKind

	// Value names the numeric column a single-aggregate result lands in.
	// Empty means "value". Multi-aggregate results ignore it — those columns
	// are named by their aggregate.
	Value string
}

// ValueName is the column name a single-aggregate result uses.
func (q SeriesQuery) ValueName() string {
	if q.Value != "" {
		return q.Value
	}
	return "value"
}

// SeriesSource[T] is the chart-binding interface. Query asks for the
// per-group bucketed points described by q; done fires with the
// resulting map (key → ordered points). The returned map's iteration
// order is not guaranteed, but each slice is ordered by Bucket
// ascending. Empty groupBy ⇒ the response has one entry keyed "".
//
// Changes() broadcasts events from the live <series>Events
// subscription. A consumer typically re-issues Query on receipt
// (debounced) to refresh the chart with the latest data.
//
// **invariant:** done fires exactly once per Query call, and each returned
// slice is ordered by Bucket ascending.
type SeriesSource[T any] interface {
	Source[T]
	Query(q SeriesQuery, done func(map[string][]SeriesPoint[T], error))
}
