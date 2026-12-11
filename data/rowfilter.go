package data

import (
	"fmt"
	"strings"

	"github.com/ricochet2200/glimmer/core"
)

// RowOp is the comparison a RowClause applies to a field's printed value.
type RowOp int

const (
	// RowEq: the field's printed value equals Value exactly.
	RowEq RowOp = iota
	// RowNeq: the field is present and its printed value differs from Value.
	RowNeq
	// RowContains: case-insensitive substring match.
	RowContains
)

// RowClause is one field predicate over a Row's Record. Values are compared
// in printed form (fmt.Sprint), so bool and numeric fields match their
// natural spellings ("true", "3"). A nil Record value prints as "".
type RowClause struct {
	Field string
	Op    RowOp
	Value string
}

// MatchRow reports whether r satisfies every clause (AND semantics; an
// empty clause list matches everything). A clause whose Field is absent
// from r.Record fails — including RowNeq, mirroring SQL's NULL != x — so
// filtering never resurrects rows the source doesn't describe.
func MatchRow(r Row, clauses []RowClause) bool {
	for _, c := range clauses {
		v, ok := r.Record[c.Field]
		if !ok {
			return false
		}
		s := ""
		if v != nil {
			s = fmt.Sprint(v)
		}
		switch c.Op {
		case RowNeq:
			if s == c.Value {
				return false
			}
		case RowContains:
			if !strings.Contains(strings.ToLower(s), strings.ToLower(c.Value)) {
				return false
			}
		default: // RowEq
			if s != c.Value {
				return false
			}
		}
	}
	return true
}

// filteredRows is a clause-filtered view over an in-memory row source: the
// consumer pages the view, the view fetches the parent's full window from
// the inner source, keeps the matching rows, and serves the requested
// window from that. Built for function/slice sources — a server source
// pushes its filter down in the query instead of wrapping.
//
// **invariant:** the view reads the parent's complete row set (FetchAll)
// before filtering and windowing, so a match the inner source serves on a
// later page is never missed — whatever the inner source's paging.
// **invariant:** every inner change surfaces as ChangeReload — filtered
// offsets shift under any delta, so per-row deltas are never forwarded
// as-is.
type filteredRows struct {
	inner   PagedSource[Row]
	clauses []RowClause
	changes core.Publisher[Change[Row]]
	unsub   func()
}

// FilterRows returns a clause-filtered view of src (AND semantics, matched
// by MatchRow). Rows the clauses reject disappear from every Page; Total
// reports the filtered count so scrollbars size to what is visible.
func FilterRows(src PagedSource[Row], clauses ...RowClause) PagedSource[Row] {
	f := &filteredRows{inner: src, clauses: clauses}
	f.unsub = src.Changes().Subscribe(func(Change[Row]) {
		f.changes.Publish(Change[Row]{Kind: ChangeReload, Parent: ""})
	})
	return f
}

func (f *filteredRows) Changes() *core.Publisher[Change[Row]] { return &f.changes }

// Close unsubscribes from the inner source, so a discarded filtered view
// stops forwarding its reloads.
func (f *filteredRows) Close() {
	if f.unsub != nil {
		f.unsub()
	}
}

// Page reads the parent's complete row set from the inner source
// (FetchAll), filters, and windows [offset, offset+limit); limit <= 0
// serves all remaining matches from offset.
func (f *filteredRows) Page(parent Key, offset, limit int, done func(Page[Row], error)) {
	if done == nil {
		return
	}
	FetchAll(f.inner, parent, func(items []Row, err error) {
		if err != nil {
			done(Page[Row]{}, err)
			return
		}
		kept := make([]Row, 0, len(items))
		for _, r := range items {
			if MatchRow(r, f.clauses) {
				kept = append(kept, r)
			}
		}
		total := len(kept)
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
		done(Page[Row]{Items: kept[offset:end], Total: total}, nil)
	})
}
