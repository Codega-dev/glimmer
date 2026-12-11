package inputs

import (
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// bulkFixture is a static multi-select table whose Owner column offers the same
// people to every row and whose State column offers moves that depend on the
// row, the shape a workflow transition column has.
type bulkFixture struct {
	tt     *Tree
	kids   []*TreeNode
	owner  map[*TreeNode]string
	state  map[*TreeNode]string
	moves  map[string][]ComboOption
	writes []bulkWrite
}

type bulkWrite struct {
	row, value string
	col        int
}

func (f *bulkFixture) InsertRow([]string, func(bool)) {}
func (f *bulkFixture) DeleteRow(*TreeNode)            {}
func (f *bulkFixture) UpdateCell(n *TreeNode, col int, v string) {
	f.writes = append(f.writes, bulkWrite{row: n.Label, col: col, value: v})
}

func newBulkFixture(t *testing.T, states ...string) *bulkFixture {
	t.Helper()
	gridTheme(t)
	tt, kids := multiDelTree(t, len(states))
	tt.Deletable = false
	tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "Owner"}, {Title: "State"}})
	f := &bulkFixture{
		tt: tt, kids: kids,
		owner: map[*TreeNode]string{}, state: map[*TreeNode]string{},
		moves: map[string][]ComboOption{},
	}
	for i, k := range kids {
		f.owner[k] = "u1"
		f.state[k] = states[i]
	}
	people := []ComboOption{{Value: "u1", Label: "Ann"}, {Value: "u2", Label: "Bob"}}
	tt.Designer.CellDropdownFor = func(n *TreeNode, col int) *CellDropdown {
		switch col {
		case 1:
			return &CellDropdown{Options: people, Value: f.owner[n]}
		case 2:
			return &CellDropdown{Options: f.moves[f.state[n]], Value: f.state[n], Display: f.state[n], BulkPrompt: "Choose a move", BulkNone: "No common move"}
		}
		return nil
	}
	tt.Mutator = f
	return f
}

func (f *bulkFixture) layout() {
	f.tt.trailingGroupFor() // built lazily; a band-less Tree may not have one yet
	f.tt.Layout(render.Rect{X: 0, Y: 0, W: 800, H: 300})
}

func (f *bulkFixture) selectAll() {
	for _, k := range f.kids {
		f.tt.Select(k)
	}
	f.layout()
}

func TestBulkEdit_ActionsFollowTheSelection(t *testing.T) {
	f := newBulkFixture(t, "a", "b")
	f.tt.Deletable = true
	f.tt.trailingGroupFor()
	f.layout()
	if f.tt.trailingEditBtn.Base().IsVisible() || f.tt.trailingClearBtn.Base().IsVisible() || f.tt.trailingCountShown() {
		t.Fatal("selection actions must hide with nothing selected")
	}

	f.selectAll()
	if got, want := f.tt.trailingEditBtn.Text, "Edit (2)"; got != want {
		t.Errorf("Edit label = %q, want %q", got, want)
	}
	if got, want := f.tt.trailingCount.Text, "2 selected"; got != want {
		t.Errorf("count = %q, want %q", got, want)
	}
	if !f.tt.trailingClearBtn.Base().IsVisible() || !f.tt.trailingCountShown() {
		t.Fatal("count and clear must show with a selection")
	}

	f.tt.trailingClearBtn.TriggerClick()
	f.layout()
	if f.tt.SelectionCount() != 0 {
		t.Errorf("selection after clear = %d, want 0", f.tt.SelectionCount())
	}
	if f.tt.trailingEditBtn.Base().IsVisible() {
		t.Error("Edit must hide once the selection is cleared")
	}
}

// Selecting rows must not move the header: the band holds one row either way.
func TestBulkEdit_SelectionDoesNotMoveTheHeader(t *testing.T) {
	f := newBulkFixture(t, "a", "b")
	f.tt.ShowFilter = true
	f.tt.Deletable = true
	f.layout()
	before := f.tt.headerTop()
	f.selectAll()
	if got := f.tt.headerTop(); got != before {
		t.Errorf("headerTop moved from %d to %d when rows were selected", before, got)
	}
}

// With no dropdown column there is nothing for Edit to open.
func TestBulkEdit_EditHiddenWithoutDropdowns(t *testing.T) {
	f := newBulkFixture(t, "a")
	f.tt.Deletable = true
	f.tt.Designer.CellDropdownFor = nil
	f.selectAll()
	if f.tt.trailingEditBtn.Base().IsVisible() {
		t.Error("Edit must hide when no column offers a dropdown")
	}
	if !f.tt.trailingDelBtn.Base().IsVisible() {
		t.Error("Delete must still show")
	}
}

// When no column has a common choice the panel could change nothing.
func TestBulkEdit_EditHiddenWhenNothingIsCommon(t *testing.T) {
	f := newBulkFixture(t, "a", "b")
	f.tt.Designer.CellDropdownFor = func(n *TreeNode, col int) *CellDropdown {
		if col != 2 {
			return nil
		}
		return &CellDropdown{Options: f.moves[f.state[n]], Value: f.state[n]}
	}
	f.moves["a"] = []ComboOption{{Value: "x", Label: "Verify"}}
	f.moves["b"] = []ComboOption{{Value: "y", Label: "Retry"}}
	f.selectAll()
	if f.tt.trailingEditBtn.Base().IsVisible() {
		t.Error("Edit must hide when the selection shares no choice in any column")
	}
}

func TestCommonOptionLabels(t *testing.T) {
	verify := func(v string) ComboOption { return ComboOption{Value: v, Label: "Verify"} }
	dismiss := ComboOption{Value: "d", Label: "Dismiss"}
	retry := ComboOption{Value: "r", Label: "Retry"}
	cases := []struct {
		name string
		dds  []*CellDropdown
		want []string
	}{
		{"shared by label across different values", []*CellDropdown{
			{Options: []ComboOption{verify("x"), dismiss}},
			{Options: []ComboOption{retry, verify("y"), dismiss}},
		}, []string{"Verify", "Dismiss"}},
		{"nothing shared", []*CellDropdown{
			{Options: []ComboOption{verify("x")}},
			{Options: []ComboOption{retry}},
		}, nil},
		{"a disabled row has nothing to commit", []*CellDropdown{
			{Options: []ComboOption{verify("x")}},
			{Options: []ComboOption{verify("y")}, Disabled: true},
		}, nil},
		{"a label naming two values in one row is left out", []*CellDropdown{
			{Options: []ComboOption{verify("x"), verify("z"), dismiss}},
			{Options: []ComboOption{verify("y"), dismiss}},
		}, []string{"Dismiss"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := commonOptionLabels(c.dds); !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}

// TestBulkEditEmptyOptionsOffersNothing verifies a dropdown with no options
// empties the intersection, so the bulk edit panel never offers a pick a row
// cannot take.
func TestBulkEditEmptyOptionsOffersNothing(t *testing.T) {
	dds := []*CellDropdown{
		{Options: []ComboOption{{Value: "d", Label: "Dismiss"}}},
		{Value: "s_done"},
	}
	if got := commonOptionLabels(dds); got != nil {
		t.Errorf("commonOptionLabels with a no-options row = %v, want nil", got)
	}
}

func TestBulkEditRows_SharedMixedAndPrompt(t *testing.T) {
	f := newBulkFixture(t, "a", "b")
	f.owner[f.kids[1]] = "u2"
	f.moves["a"] = []ComboOption{{Value: "x", Label: "Verify"}}
	f.moves["b"] = []ComboOption{{Value: "y", Label: "Verify"}}

	rows := f.tt.bulkEditRows(f.kids)
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want Owner and State only (Name has no dropdown)", len(rows))
	}
	owner, state := rows[0], rows[1]
	if owner.title != "Owner" || !owner.mixed {
		t.Errorf("owner = %+v, want a Mixed Owner row", owner)
	}
	if state.prompt != "Choose a move" || !reflect.DeepEqual(state.options, []string{"Verify"}) {
		t.Errorf("state = %+v, want the prompt and the shared verb", state)
	}

	f.owner[f.kids[1]] = "u1"
	owner = f.tt.bulkEditRows(f.kids)[0]
	if owner.mixed || owner.current != "Ann" {
		t.Errorf("owner = %+v, want the shared value Ann", owner)
	}
}

// A column only some rows can edit stays out of the panel.
func TestBulkEditRows_SkipsColumnsNotEveryRowOffers(t *testing.T) {
	f := newBulkFixture(t, "a", "b")
	inner := f.tt.Designer.CellDropdownFor
	f.tt.Designer.CellDropdownFor = func(n *TreeNode, col int) *CellDropdown {
		if col == 1 && n == f.kids[1] {
			return nil
		}
		return inner(n, col)
	}
	for _, r := range f.tt.bulkEditRows(f.kids) {
		if r.col == 1 {
			t.Error("Owner must be left out when one selected row has no dropdown for it")
		}
	}
}

func TestBulkEdit_ApplyWritesEachRowsOwnValue(t *testing.T) {
	f := newBulkFixture(t, "a", "b")
	f.owner[f.kids[1]] = "u2"
	f.moves["a"] = []ComboOption{{Value: "x", Label: "Verify"}}
	f.moves["b"] = []ComboOption{{Value: "y", Label: "Verify"}}
	f.selectAll()

	f.tt.openBulkEdit()
	p := f.tt.bulkEdit
	if p == nil {
		t.Fatal("the Edit action must open the panel")
	}
	if p.applyBtn.Base().IsVisible() {
		t.Fatal("Apply must hide until a pick would change something")
	}
	p.picks[1] = "Bob"
	p.picks[2] = "Verify"
	p.syncApply()
	if !p.applyBtn.Base().IsVisible() {
		t.Fatal("Apply must show after a pick")
	}
	p.applyBtn.TriggerClick()

	// The second row already belongs to Bob, so only the first row's owner
	// is written; each row's State write uses its own target.
	want := []bulkWrite{
		{row: "row0", col: 1, value: "u2"},
		{row: "row0", col: 2, value: "x"},
		{row: "row1", col: 2, value: "y"},
	}
	if !reflect.DeepEqual(f.writes, want) {
		t.Errorf("writes = %+v, want %+v", f.writes, want)
	}
	if f.tt.bulkEdit != nil {
		t.Error("Apply must close the panel")
	}
	if f.tt.SelectionCount() != 0 {
		t.Error("Apply must clear the selection")
	}
}

// An unpicked field must read as unpicked. A ComboBox defaults to its first
// option, which here would show a value nobody chose.
func TestBulkEdit_FieldsStartUnpicked(t *testing.T) {
	f := newBulkFixture(t, "a", "b")
	f.owner[f.kids[1]] = "u2"
	f.moves["a"] = []ComboOption{{Value: "x", Label: "Verify"}}
	f.moves["b"] = []ComboOption{{Value: "y", Label: "Verify"}}
	f.selectAll()
	f.tt.openBulkEdit()
	combos := bulkEditCombos(f.tt.bulkEdit)
	if len(combos) != 2 {
		t.Fatalf("combos = %d, want Owner and State", len(combos))
	}
	if got := combos[0].Selected; got != -1 {
		t.Errorf("Mixed Owner selected index = %d, want -1", got)
	}
	if got := combos[0].Placeholder(); got != "Mixed" {
		t.Errorf("Mixed Owner placeholder = %q", got)
	}
	if got := combos[1].Selected; got != -1 {
		t.Errorf("State selected index = %d, want -1", got)
	}
	if got := combos[1].Placeholder(); got != "Choose a move" {
		t.Errorf("State placeholder = %q", got)
	}
}

func bulkEditCombos(w core.Widget) []*ComboBox {
	var out []*ComboBox
	for _, c := range w.Children() {
		if cb, ok := c.(*ComboBox); ok {
			out = append(out, cb)
			continue
		}
		out = append(out, bulkEditCombos(c)...)
	}
	return out
}

func TestBulkEdit_CancelWritesNothing(t *testing.T) {
	f := newBulkFixture(t, "a")
	f.selectAll()
	f.tt.openBulkEdit()
	f.tt.bulkEdit.picks[1] = "Bob"
	f.tt.closeBulkEdit()
	if len(f.writes) != 0 {
		t.Errorf("writes = %+v, want none", f.writes)
	}
	if f.tt.SelectionCount() != 1 {
		t.Error("Cancel must keep the selection")
	}
}
