package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
)

// PropertyRowKind classifies a row in a PropertyGrid.
type PropertyRowKind int

const (
	// PropertyValue is the name and a value editor picked from Field.Type
	// (the zero value).
	PropertyValue PropertyRowKind = iota
	// PropertySection is a section header across the row (the name in the
	// Overline role, no value).
	PropertySection
	// PropertyNote is the name and read-only muted text (Note), for a
	// summary such as "2 conditions" or a value no editor can carry.
	PropertyNote
	// PropertyCommand is the name and a Text button labelled Note; a click
	// publishes Activated (a summary that opens an editor elsewhere).
	PropertyCommand
)

// PropertyToggle is the checkbox state in a PropertyGrid row's toggle
// column.
type PropertyToggle int

const (
	// ToggleNone leaves the toggle cell empty (no checkbox).
	ToggleNone PropertyToggle = iota
	// ToggleOff is an unchecked checkbox.
	ToggleOff
	// ToggleOn is a checked checkbox.
	ToggleOn
)

// PropertyRow is pure data describing one row of a PropertyGrid. Every
// field is exported.
//
// **invariant:** a Secret row's Value is never rendered.
type PropertyRow struct {
	// Key is unique within the source; the key edits and actions report.
	Key data.Key
	// Kind classifies the row.
	Kind PropertyRowKind
	// Label is the name column; empty reads Field.Label, then Field.Name.
	Label string
	// Field is the type descriptor for a PropertyValue row: the editor
	// comes from Field.Type, choices from Field.Options, the tooltip from
	// Field.Doc. The grid never calls Field.Get or Field.Set.
	Field catalog.FieldSpec
	// Value is the current value, of the Go type Field.Default has.
	Value any
	// Note is the text of a PropertyNote row or the button label of a
	// PropertyCommand row.
	Note string
	// ReadOnly makes a PropertyValue row show its value as text (a bool as
	// a disabled checkbox) and build no editor.
	ReadOnly bool
	// Secret masks a FieldString row: the editor shows bullets, is never
	// seeded with Value, and shows Note as its placeholder; read-only, the
	// row shows Note, else a fixed mask. The grid never shows a secret's
	// value.
	Secret bool
	// Muted paints the name in the muted label role.
	Muted bool
	// Toggle is the row's checkbox in the grid's toggle column; ToggleNone
	// leaves the cell empty.
	Toggle PropertyToggle
	// ToggleLocked shows the checkbox state but prevents changes (a
	// built-in variant).
	ToggleLocked bool
	// Actions lists the grid's declared actions this row shows, in any
	// order (the grid draws them in its declared order).
	Actions []string
	// HasKids reports that the source serves rows under Key.
	HasKids bool
}

// PropertySource serves PropertyRow pages. A source serves the top-level
// rows for parent "" and the children of a row with HasKids for parent
// row.Key; Page may answer asynchronously, and a source that delivers
// from a background goroutine implements data.Poller (the grid drains it
// from Update).
//
// **invariant:** a key is unique across every level the source serves.
// **invariant:** a row with HasKids answers Page(row.Key, ...) with its
// children; a row without it is never asked.
// **invariant:** ChangeReload is the only change a grid needs; it re-pages
// every expanded level.
type PropertySource interface {
	data.PagedSource[PropertyRow]
}

// PropertySliceSource is an in-memory, writable PropertySource.
//
// **invariant:** Page calls done before it returns.
// **invariant:** every mutator publishes exactly one ChangeReload on the
// calling goroutine.
type PropertySliceSource struct {
	rows    []PropertyRow
	kids    map[data.Key][]PropertyRow
	changes core.Publisher[data.Change[PropertyRow]]
}

// NewPropertySliceSource builds a PropertySliceSource seeded with rows
// (copied).
func NewPropertySliceSource(rows ...PropertyRow) *PropertySliceSource {
	return &PropertySliceSource{rows: append([]PropertyRow(nil), rows...)}
}

// SetRows replaces the top-level rows (copied) and publishes ChangeReload.
func (s *PropertySliceSource) SetRows(rows []PropertyRow) {
	s.rows = append([]PropertyRow(nil), rows...)
	s.changes.Publish(data.Change[PropertyRow]{Kind: data.ChangeReload})
}

// SetKids replaces the children of parent (copied); an empty slice deletes
// the entry. Publishes ChangeReload.
func (s *PropertySliceSource) SetKids(parent data.Key, rows []PropertyRow) {
	if s.kids == nil {
		s.kids = map[data.Key][]PropertyRow{}
	}
	if len(rows) == 0 {
		delete(s.kids, parent)
	} else {
		s.kids[parent] = append([]PropertyRow(nil), rows...)
	}
	s.changes.Publish(data.Change[PropertyRow]{Kind: data.ChangeReload})
}

// Changes is the broadcast point subscribers watch.
func (s *PropertySliceSource) Changes() *core.Publisher[data.Change[PropertyRow]] {
	return &s.changes
}

// Page serves the rows for parent: top-level rows for "", children for any
// other parent. Windows [offset, offset+limit); limit <= 0 means all
// remaining. Total is the level's full count. A nil done returns.
func (s *PropertySliceSource) Page(parent data.Key, offset, limit int, done func(data.Page[PropertyRow], error)) {
	if done == nil {
		return
	}
	var items []PropertyRow
	if parent == "" {
		items = s.rows
	} else {
		items = s.kids[parent]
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
	window := append([]PropertyRow(nil), items[offset:end]...)
	done(data.Page[PropertyRow]{Items: window, Total: total}, nil)
}

// Compile-time interface check.
var _ PropertySource = (*PropertySliceSource)(nil)
