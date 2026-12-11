package inputs

import (
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/predicate"
)

// RowKey is the stable identity of a row across fetches and across
// mutations. Aliased to data.Key so a Tree source and any other widget
// source (combobox, autocomplete) share one key type.
type RowKey = data.Key

// ChangeKind, the Change* constants, and the Poller interface are
// re-exported from data so existing Tree consumers keep working
// without importing the data package directly.
type ChangeKind = data.ChangeKind

const (
	ChangeInsert = data.ChangeInsert
	ChangeUpdate = data.ChangeUpdate
	ChangeRemove = data.ChangeRemove
	ChangeReload = data.ChangeReload
)

// Poller is the optional UI-thread-marshalling escape hatch, aliased to
// data.Poller. Tree.Update calls Poll() each frame on the UI goroutine.
type Poller = data.Poller

// Row is what a DataSource hands back for one row in a Tree. Aliased to
// data.Row so a Tree source and a bound container (Container
// SetSource) share one payload type — see data.Row for the field-by-field
// contract.
//
// Tree-specific reading: Cells is optional and per-column. A nil entry at
// index i means "fall through to Tree.CellFor for column i" (or render
// empty when CellFor is unset). HasKids drives the expand caret; children
// are fetched lazily on first expand via Page(parent=row.Key, …).
// Subheader marks the row as a non-interactive section header (skips
// selection / hover). Texts is the raw per-column string values the Tree
// commits back when Editable is set.
type Row = data.Row

// Page is one window of rows under a parent. Aliased to data.Page[Row]
// so a Tree source can be consumed via the generic data.PagedSource[Row]
// interface unchanged.
//
// Total >= 0 means a sized source: Tree may request any window and renders
// a real scrollbar.
//
// Total == -1 means a streaming/cursor source: Tree only ever requests
// the next page (offset == len(already-fetched), limit == pageSize). The
// source keeps its own cursor and returns Page{Items: nil, Total: -1}
// when exhausted.
type Page = data.Page[Row]

// Change is one row-level delta. Aliased to data.Change[Row].
// Population by Kind:
//
//   - Insert: Parent, Index, Key, Item.
//   - Update: Key, optionally Item.
//   - Remove: Key.
//   - Reload: Parent ("" = whole tree).
type Change = data.Change[Row]

// DataSource feeds rows to a Tree. It is data.PagedSource[Row] plus the
// Tree-specific Columns() bundle so a single SetSource call can pick up
// both the data and its column layout in one shot.
//
// The two intended implementations are:
//
//   - SliceSource[T] (shipped) — wraps an in-memory []T.
//   - a GraphQL source (in the host) — wraps a list query with
//     subscription-driven change broadcasts.
//
// Page (inherited from data.PagedSource[Row]) is asynchronous: it
// returns immediately and invokes done later, possibly from another
// goroutine. Tree marshals UI work via Repaint, which BaseWidget makes
// goroutine-safe.
//
// **invariant:** for a given (parent, key) the source returns the same
// Key on every Page call and Columns returns a stable slice.
// **invariant:** every Change a source publishes refers to keys
// consistent with what Page has returned (or has yet to return on
// the next page).
type DataSource interface {
	data.PagedSource[Row]
	Columns() []TreeColumn
}

// FilteringSource is a DataSource that applies a bound Tree's column rules
// itself, over every row it serves: in its query (a server source) or over
// the complete set it holds. A Tree never judges a filter against only the
// rows it has paged in — it hands a rule to a FilteringSource that accepts
// it, and otherwise loads every row of the level before filtering in
// memory (see Tree's bound-filter contract in tree_query.go).
//
// Rules arrive keyed by column index; a rule's leaves reference columns by
// their TreeColumn.Field (or Title when the column has no Field), exactly
// as the source's Columns() declares them. Row-state references
// (state.selected, state.hovered) are never handed to a source.
//
// **invariant:** SetRules applies to every row the source serves, never a
// window of them, and the source publishes ChangeReload once the served
// set reflects the new rules.
// **invariant:** SupportsRule depends only on (col, rule) and the source's
// own schema; a Tree calls it before SetRules and never hands the source a
// rule it refused.
type FilteringSource interface {
	DataSource
	// SupportsRule reports whether the source can apply rule on col over
	// its whole row set.
	SupportsRule(col int, rule predicate.Node) bool
	// SetRules replaces the active rules (nil clears them). logic combines
	// the per-column rules: FilterLogicAnd requires all, FilterLogicOr any.
	SetRules(rules map[int]predicate.Node, logic FilterLogic)
}

// SortingSource is a DataSource that orders every row it serves by a
// Tree's sort column. A Tree sorts in memory only a level whose every row
// it holds; it hands the sort to a SortingSource that accepts the column,
// and otherwise loads every row of the level first.
//
// **invariant:** SetSort orders the whole served set, and the source
// publishes ChangeReload once the served order reflects it.
// **invariant:** SupportsSort depends only on col and the source's own
// schema; a Tree never calls SetSort for a column the source refused.
type SortingSource interface {
	DataSource
	// SupportsSort reports whether the source can order its rows by col.
	SupportsSort(col int) bool
	// SetSort orders the rows by col in dir; dir SortNone (any col)
	// restores the source's natural order.
	SetSort(col int, dir SortDir)
}

// AggregatingSource is a DataSource that reduces a column over every row it
// serves under the rules it accepted through SetRules (a FilteringSource),
// or over every row when it filters nothing. A Tree's totals row (ShowTotals
// with a TreeColumn.Aggregate) asks it instead of loading every row: the
// Tree delegates only when the source accepts every aggregated column and no
// rule filters in memory, and otherwise reduces in memory once it holds the
// complete root level (see tree_totals.go). The reduction covers the root
// level — the rows served for the parent "" — never their children.
//
// done is invoked on the UI goroutine, like a Page callback (a source that
// answers from another goroutine marshals through Poller). value is a number
// (any Go numeric type), a string the source formatted itself, or nil when
// there is nothing to reduce (the average, minimum or maximum of no values).
//
// **invariant:** Aggregate calls done exactly once, and the value covers every
// row the source serves under the rules it accepted, never a window of them.
// **invariant:** SupportsAggregate depends only on (col, agg) and the
// source's own schema; a Tree never asks Aggregate for a pair it refused.
type AggregatingSource interface {
	DataSource
	// SupportsAggregate reports whether the source can reduce col with agg
	// over its whole row set.
	SupportsAggregate(col int, agg ColumnAggregate) bool
	// Aggregate reduces col with agg over every served row and reports the
	// result through done.
	Aggregate(col int, agg ColumnAggregate, done func(value any, err error))
}
