package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
)

// hangableRows serves rows, then hangs on the next fetch until released.
type hangableRows struct {
	items   []data.Row
	hang    bool
	changes core.Publisher[data.Change[data.Row]]
}

func (s *hangableRows) Changes() *core.Publisher[data.Change[data.Row]] { return &s.changes }
func (s *hangableRows) Page(_ data.Key, offset, limit int, done func(data.Page[data.Row], error)) {
	if s.hang {
		return
	}
	end := len(s.items)
	if offset > end {
		offset = end
	}
	if limit > 0 && offset+limit < end {
		end = offset + limit
	}
	done(data.Page[data.Row]{Items: s.items[offset:end], Total: len(s.items)}, nil)
}

func TestContainerKeepsChildrenWhileReloading(t *testing.T) {
	src := &hangableRows{items: []data.Row{{Key: "1", Label: "One"}, {Key: "2", Label: "Two"}}}
	c := NewContainer("reload-container")
	c.SetSource(src, func() (core.Widget, func(data.Row)) {
		l := NewLabel("reload-row", "")
		return l, func(r data.Row) { l.SetText(r.Label) }
	})
	if len(c.rows.order) != 2 {
		t.Fatalf("rows after first fetch = %d, want 2", len(c.rows.order))
	}
	src.hang = true
	src.changes.Publish(data.Change[data.Row]{Kind: data.ChangeReload})
	if len(c.rows.order) != 2 {
		t.Fatalf("rows during reload = %d, want 2 kept", len(c.rows.order))
	}
	if len(c.Base().Children()) < 2 {
		t.Fatalf("children during reload = %d, want 2 kept", len(c.Base().Children()))
	}
	if st, _ := c.DataState(); st != data.StateReady {
		t.Fatalf("state during reload = %v, want ready (held rows)", st)
	}
}
