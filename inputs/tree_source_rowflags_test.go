package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// flagSource is a SliceSource over labelled rows carrying per-row chrome
// flags through Row (not TreeNode literals).
func flagSource() *SliceSource[string] {
	return &SliceSource[string]{
		Items: []string{"plain", "locked", "rule", "fancy"},
		Cols:  []TreeColumn{{Title: "Name"}},
		Key:   func(s string) RowKey { return RowKey(s) },
		Row: func(s string) Row {
			r := Row{Key: RowKey(s), Label: s, Texts: []string{s}}
			switch s {
			case "locked":
				r.Disabled = true
				r.NoDelete = true
			case "rule":
				r.Separator = true
				r.Disabled = true
			case "fancy":
				r.Detail = "supporting line"
				r.Icon = "star"
			}
			return r
		},
	}
}

// TestSource_RowFlagsMaterializeOnNodes pins the row-model parity that
// single-mode unification needs: every per-row TreeNode capability a
// hand-built tree has must also arrive via Row, or unifying would delete
// features.
func TestSource_RowFlagsMaterializeOnNodes(t *testing.T) {
	gridTheme(t)
	tt := NewTree("t")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	src := flagSource()
	tt.SetSource(src)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 300})

	byLabel := map[string]*TreeNode{}
	for _, n := range tt.VisibleNodes() {
		byLabel[n.Label] = n
	}
	for _, want := range []string{"plain", "locked", "rule", "fancy"} {
		if byLabel[want] == nil {
			t.Fatalf("row %q did not page in", want)
		}
	}
	if !byLabel["locked"].Disabled || !byLabel["locked"].NoDelete {
		t.Error("Disabled/NoDelete did not survive the Row → node adapter")
	}
	if !byLabel["rule"].IsSeparator {
		t.Error("Separator did not survive the Row → node adapter")
	}
	if got := byLabel["fancy"].Detail; got != "supporting line" {
		t.Errorf("Detail = %q, want the supporting line", got)
	}
	if got := byLabel["fancy"].Icon; got != "star" {
		t.Errorf("Icon = %q, want star", got)
	}

	// The mapped guards must actually guard: a Disabled source row refuses
	// selection, and a NoDelete source row survives the bulk path. Source
	// rows leave the tree through the backend, so wire OnDelete to the
	// slice the way a bound page would wire it to its mutation.
	tt.SubscribeRowsChanged(func(ev RowsChanged) {
		if ev.Kind == RowsDeleted {
			src.Remove(tt.RowKeyOf(ev.Node))
		}
	})
	tt.Selection = SelectionMulti
	tt.SetSelected(byLabel["locked"], true)
	if tt.IsSelected(byLabel["locked"]) {
		t.Error("a Disabled source row entered the selection via SetSelected")
	}
	tt.SetSelected(byLabel["plain"], true)
	tt.SetSelected(byLabel["fancy"], true)
	tt.Deletable = true
	// NoDelete on a *selected* row: force-select past the guard the way a
	// shift-range can, then prove deleteSelected still spares it.
	tt.selected[byLabel["locked"]] = true
	tt.deleteSelected()
	tt.Layout(tt.Bounds())
	survived := false
	for _, n := range tt.VisibleNodes() {
		if n.Label == "locked" {
			survived = true
		}
		if n.Label == "plain" || n.Label == "fancy" {
			t.Errorf("deletable selected row %q survived deleteSelected", n.Label)
		}
	}
	if !survived {
		t.Error("a NoDelete source row was removed by deleteSelected")
	}
}

// TestSource_RowFlagsUpdateFlow pins the update half: a ChangeUpdate that
// flips a scalar flag reaches the materialised node (overwrite, not merge
// — a server clearing Disabled must take effect).
func TestSource_RowFlagsUpdateFlow(t *testing.T) {
	gridTheme(t)
	items := []string{"a"}
	src := &SliceSource[string]{
		Items: items,
		Cols:  []TreeColumn{{Title: "Name"}},
		Key:   func(s string) RowKey { return RowKey(s) },
		Row:   func(s string) Row { return Row{Key: RowKey(s), Label: s, Disabled: s == "a"} },
	}
	tt := NewTree("t")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.SetSource(src)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 200})

	var node *TreeNode
	for _, n := range tt.VisibleNodes() {
		if n.Label == "a" {
			node = n
		}
	}
	if node == nil {
		t.Fatal("row a did not page in")
	}
	if !node.Disabled {
		t.Fatal("precondition: row a should materialise Disabled")
	}
	src.Row = func(s string) Row { return Row{Key: RowKey(s), Label: s} }
	src.Update("a", "a")
	if node.Disabled {
		t.Error("ChangeUpdate clearing Disabled did not reach the node")
	}
}
