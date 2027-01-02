package scenes

import (
	"errors"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/inputs"
)

// dataStateSceneSource is a DataSource for the Tree data-state scenes: it
// never answers (waiting) or answers with an error (failed).
type dataStateSceneSource struct {
	changes core.Publisher[data.Change[inputs.Row]]
	fail    bool
}

func (s *dataStateSceneSource) Columns() []inputs.TreeColumn {
	return []inputs.TreeColumn{{Title: "Name", Field: "name"}, {Title: "Detail", Field: "detail"}}
}
func (s *dataStateSceneSource) Changes() *core.Publisher[data.Change[inputs.Row]] {
	return &s.changes
}
func (s *dataStateSceneSource) Page(_ inputs.RowKey, _, _ int, done func(data.Page[inputs.Row], error)) {
	if s.fail {
		done(data.Page[inputs.Row]{}, errors.New("the rows could not be loaded"))
		return
	}
	// Waiting: never answer.
}

func init() {
	Register("tree-waiting", 660, 420, func() core.Widget {
		tt := inputs.NewTree("tree-waiting")
		tt.SetSource(&dataStateSceneSource{})
		return tt
	})
	Register("tree-failed", 660, 420, func() core.Widget {
		tt := inputs.NewTree("tree-failed")
		tt.SetSource(&dataStateSceneSource{fail: true})
		return tt
	})
}
