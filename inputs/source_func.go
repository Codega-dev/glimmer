package inputs

import "github.com/ricochet2200/glimmer/core"

// FuncSource adapts a fetch function into a DataSource — the third source
// kind beside SliceSource (in-memory items) and server query sources: rows
// computed on demand by calling Go code.
//
//   - Fetch resolves parent → items. It runs synchronously inside Page;
//     hosts with async work resolve first, then call Reload to publish.
//   - Key derives a stable RowKey from an item; Row builds the per-row
//     payload (Label, optional Cells).
//   - Cols is the column layout this source advertises to Tree on
//     SetSource.
//
// Windowing is honoured (Page slices the fetched items; limit == 0 means
// all remaining from offset). Reload publishes ChangeReload so Tree
// re-pages — which re-invokes Fetch, picking up whatever changed.
//
// **invariant:** Key(item) is stable across fetches and two items under one
// parent never share a Key; Fetch has no side effects visible to the tree
// beyond the rows it returns.
type FuncSource[T any] struct {
	Fetch func(parent RowKey) ([]T, error)
	Cols  []TreeColumn
	Key   func(T) RowKey
	Row   func(T) Row

	changes core.Publisher[Change]
}

// Columns returns the column layout this source advertises. May be nil,
// in which case Tree keeps its existing Columns.
func (s *FuncSource[T]) Columns() []TreeColumn { return s.Cols }

// Changes returns the broadcast point for row-level deltas. FuncSource only
// ever publishes ChangeReload (via Reload); per-row Insert/Update/Remove
// don't apply to computed rows — change the underlying data and Reload.
func (s *FuncSource[T]) Changes() *core.Publisher[Change] { return &s.changes }

// Page invokes Fetch, windows [offset, offset+limit), builds Rows, and
// invokes done synchronously. limit == 0 means "all remaining from offset".
// A nil Fetch or a Fetch error yields an empty page with the error.
func (s *FuncSource[T]) Page(parent RowKey, offset, limit int, done func(Page, error)) {
	if done == nil {
		return
	}
	if s.Fetch == nil {
		done(Page{Total: 0}, nil)
		return
	}
	items, err := s.Fetch(parent)
	if err != nil {
		done(Page{Total: 0}, err)
		return
	}
	total := len(items)
	if offset < 0 {
		offset = 0
	}
	if offset > total {
		offset = total
	}
	end := total
	if limit > 0 && offset+limit < end {
		end = offset + limit
	}
	rows := make([]Row, 0, end-offset)
	for i := offset; i < end; i++ {
		rows = append(rows, s.Row(items[i]))
	}
	done(Page{Items: rows, Total: total}, nil)
}

// Reload publishes ChangeReload for the whole tree. Tree re-pages on it,
// which re-invokes Fetch — call this after whatever Fetch reads changed.
func (s *FuncSource[T]) Reload() {
	s.changes.Publish(Change{Kind: ChangeReload, Parent: ""})
}
