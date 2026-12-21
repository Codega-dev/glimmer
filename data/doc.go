// Package data is glimmer's generic widget-facing data layer. Widgets bind
// to a Source[T] for live, paged, optionally subscription-driven data
// without caring whether the rows come from an in-memory slice, a remote
// GraphQL list, or a future cache.
//
// The interfaces specialise from generic to widget-specific:
//
//   - Source[T] — base: a change broadcast every consumer subscribes to.
//   - PagedSource[T] — adds Page(parent, offset, limit, done) for Trees and
//     paged lists.
//   - ItemSource[T] — adds Get(key, done) for dropdowns / pickers that
//     resolve a known key to a row on demand.
//   - QuerySource[T] — adds Query(filter, offset, limit, done) for
//     autocomplete and text-filtered lists.
//
// One backend type may implement several of these — gqlsource.Source, for
// instance, implements both PagedSource (for Trees) and ItemSource (for
// pickers that resolve foreign-key labels).
//
// Charts consume a second, columnar shape: FrameSource hands back Frames —
// aligned typed columns — rather than per-item records. Frame is the contract
// between a source, a stat transform and a renderer, and every source shape
// above adapts into it (SeriesFrames, RowFrames, StaticFrames), so binding a
// chart to a table a Tree already reads takes no new backend.
//
// Derived values ride beside rows, not inside them: ComputedCache[K, V]
// memoizes batch resolutions (per-row asks folded into one background
// fetch, TTL, singleflight dedup, failure backoff, Drain-to-repaint) for cells
// computed elsewhere – legal moves, SLA standings – where the row query
// cannot reach.
//
// **invariant:** every Source returns the same Key for the same logical
// row across calls; Source[T] consumers cache by Key.
// **invariant:** Changes is the only mid-life mutation channel — a Source
// never mutates a previously-returned Page in place.
// **invariant:** every Field of a Frame has the same length, a Frame's time
// column (when present) is ascending, and a missing numeric value is NaN
// rather than a sentinel.
package data
