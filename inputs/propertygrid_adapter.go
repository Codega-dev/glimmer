package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
)

// propertyRowKey is the Record key a served Row carries its PropertyRow under.
const propertyRowKey = "propertyRow"

// propertyTreeSource presents a PropertySource as the Tree's DataSource. Every
// change of the inner source is republished as ChangeReload.
//
// **invariant:** the Record of every Row it serves holds the PropertyRow under propertyRowKey and nothing else.
type propertyTreeSource struct {
	inner   PropertySource
	cols    []TreeColumn
	changes core.Publisher[data.Change[Row]]
	unsub   func()
}

// newPropertyTreeSource subscribes to inner; close drops the subscription.
func newPropertyTreeSource(inner PropertySource, cols []TreeColumn) *propertyTreeSource {
	s := &propertyTreeSource{inner: inner, cols: cols}
	s.unsub = inner.Changes().Subscribe(func(data.Change[PropertyRow]) { s.reload() })
	return s
}

func (s *propertyTreeSource) close() { s.unsub() }

func (s *propertyTreeSource) reload() {
	s.changes.Publish(data.Change[Row]{Kind: data.ChangeReload})
}

// Columns returns the grid's current columns.
func (s *propertyTreeSource) Columns() []TreeColumn { return s.cols }

// Changes is the broadcast point the Tree watches.
func (s *propertyTreeSource) Changes() *core.Publisher[data.Change[Row]] { return &s.changes }

// Page fetches the inner window and wraps each PropertyRow in a Row.
func (s *propertyTreeSource) Page(parent data.Key, offset, limit int, done func(data.Page[Row], error)) {
	s.inner.Page(parent, offset, limit, func(page data.Page[PropertyRow], err error) {
		rows := make([]Row, len(page.Items))
		for i, r := range page.Items {
			rows[i] = Row{Key: r.Key, Label: propertyRowName(r), HasKids: r.HasKids, Record: map[string]any{propertyRowKey: r}}
		}
		done(data.Page[Row]{Items: rows, Total: page.Total}, err)
	})
}

// propertyRowName is the name column's text: Label, else Field.Label, else
// Field.Name.
func propertyRowName(r PropertyRow) string {
	switch {
	case r.Label != "":
		return r.Label
	case r.Field.Label != "":
		return r.Field.Label
	}
	return r.Field.Name
}

// Compile-time interface check.
var _ DataSource = (*propertyTreeSource)(nil)
