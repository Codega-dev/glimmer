package inputs

import (
	"strings"
	"testing"
)

// ticketRow is the host-side row of the Tickets-shaped fixtures: Texts holds
// the state name at load, Record the state id and name the dropdown reads.
type ticketRow struct {
	key     string
	texts   []string
	stateID string
	state   string
}

var ticketStates = []ComboOption{
	{Value: "s_applied", Label: "Applied"},
	{Value: "s_needs", Label: "Needs Answer"},
	{Value: "s_closed", Label: "Closed"},
}

func ticketStateName(id string) string {
	for _, o := range ticketStates {
		if o.Value == id {
			return o.Label
		}
	}
	return id
}

// ticketDropdown is a CellDropdownFor that reads only the Record, offering the
// other states (like transitions) with Display the current name.
func ticketDropdown(node *TreeNode, col int) *CellDropdown {
	if col != 1 {
		return nil
	}
	cur, _ := node.Record["stateId"].(string)
	name, _ := node.Record["state.name"].(string)
	var opts []ComboOption
	for _, o := range ticketStates {
		if o.Value != cur {
			opts = append(opts, o)
		}
	}
	return &CellDropdown{Options: opts, Value: cur, Display: name}
}

// recordOnlyMutator writes only Record, never Texts, and counts calls.
type recordOnlyMutator struct{ calls int }

func (m *recordOnlyMutator) InsertRow(cells []string, done func(ok bool)) {
	if done != nil {
		done(true)
	}
}
func (m *recordOnlyMutator) UpdateCell(node *TreeNode, col int, text string) {
	m.calls++
	node.Record["stateId"] = text
	node.Record["state.name"] = ticketStateName(text)
}
func (m *recordOnlyMutator) DeleteRow(node *TreeNode) {}

// ticketsTree builds a SliceSource-backed Tree: two Field-less columns, column
// 1 the dropdown column, and a Record-only mutator.
func ticketsTree(rows []ticketRow) (*Tree, *recordOnlyMutator) {
	src := &SliceSource[ticketRow]{
		Items: rows,
		Cols:  []TreeColumn{{Title: "Title"}, {Title: "State"}},
		Key:   func(r ticketRow) RowKey { return RowKey(r.key) },
		Row: func(r ticketRow) Row {
			return Row{
				Key:    RowKey(r.key),
				Label:  r.key,
				Texts:  r.texts,
				Record: map[string]any{"stateId": r.stateID, "state.name": r.state},
			}
		},
	}
	tt := NewTree("tickets")
	m := &recordOnlyMutator{}
	tt.Mutator = m
	tt.Designer.CellDropdownFor = ticketDropdown
	tt.SetSource(src)
	return tt, m
}

func needsAnswerRows(keys ...string) []ticketRow {
	var rows []ticketRow
	for _, k := range keys {
		rows = append(rows, ticketRow{key: k, texts: []string{k, "Needs Answer"}, stateID: "s_needs", state: "Needs Answer"})
	}
	return rows
}

func visibleIndex(tt *Tree, n *TreeNode) int {
	for i, v := range tt.VisibleNodes() {
		if v == n {
			return i
		}
	}
	return -1
}

func commitState(t *testing.T, tt *Tree, n *TreeNode, value string) {
	t.Helper()
	cb, ok := tt.cellFor(n, 1).(*ComboBox)
	if !ok {
		t.Fatalf("cell = %T, want *ComboBox", tt.cellFor(n, 1))
	}
	for i, o := range ticketDropdown(n, 1).Options {
		if o.Value == value {
			cb.commitIndex(i)
			return
		}
	}
	t.Fatalf("no option %q", value)
}

func TestTree_DropdownCommitInSortColumnMovesRow(t *testing.T) {
	tt, m := ticketsTree(needsAnswerRows("a", "b", "c", "d", "e"))
	tt.toggleSort(1) // ascending
	mid := tt.VisibleNodes()[2]
	commitState(t, tt, mid, "s_applied")
	if m.calls != 1 {
		t.Fatalf("mutator calls = %d, want 1", m.calls)
	}
	if got := visibleIndex(tt, mid); got != 0 {
		t.Errorf("ascending: committed row at %d, want 0", got)
	}
	tt.toggleSort(1) // descending
	if got, last := visibleIndex(tt, mid), len(tt.VisibleNodes())-1; got != last {
		t.Errorf("descending: committed row at %d, want %d", got, last)
	}
}

func TestTree_DropdownColumnSortsByShownText(t *testing.T) {
	rows := []ticketRow{
		{key: "a", texts: []string{"a", "Alpha"}, stateID: "s_needs", state: "Needs Answer"},
		{key: "b", texts: []string{"b", "Zulu"}, stateID: "s_applied", state: "Applied"},
		{key: "c", texts: []string{"c", "Mike"}, stateID: "s_closed", state: "Closed"},
	}
	tt, _ := ticketsTree(rows)
	tt.toggleSort(1)
	var got []string
	for _, n := range tt.VisibleNodes() {
		got = append(got, string(tt.RowKeyOf(n)))
	}
	if strings.Join(got, "") != "bca" { // Applied, Closed, Needs Answer
		t.Errorf("order = %v, want [b c a] (by shown text, not Texts)", got)
	}
}

func TestTree_DropdownCommitOutsideSortColumnKeepsOrder(t *testing.T) {
	tt, m := ticketsTree(needsAnswerRows("a", "b", "c", "d"))
	tt.toggleSort(0)
	before := append([]*TreeNode(nil), tt.VisibleNodes()...)
	commitState(t, tt, before[2], "s_applied")
	if m.calls != 1 {
		t.Fatalf("mutator calls = %d, want 1", m.calls)
	}
	after := tt.VisibleNodes()
	if len(after) != len(before) {
		t.Fatalf("rows = %d, want %d", len(after), len(before))
	}
	for i := range before {
		if after[i] != before[i] {
			t.Errorf("row %d changed after a commit outside the sort column", i)
		}
	}
}

// hostMutator is a static host's mutator: it stores the picked value in a map
// the host's CellDropdownFor reads.
type hostMutator struct {
	state map[*TreeNode]string
}

func (m *hostMutator) InsertRow(cells []string, done func(ok bool)) {
	if done != nil {
		done(true)
	}
}
func (m *hostMutator) UpdateCell(node *TreeNode, col int, text string) { m.state[node] = text }
func (m *hostMutator) DeleteRow(node *TreeNode)                        {}

func TestTree_StaticDropdownCommitInSortColumnMovesRow(t *testing.T) {
	tt := NewTree("static")
	tt.HideRoot = true
	tt.SetColumns([]TreeColumn{{Title: "Title"}, {Title: "State"}})
	root := &TreeNode{Label: "root", Expanded: true}
	hm := &hostMutator{state: map[*TreeNode]string{}}
	var nodes []*TreeNode
	for _, k := range []string{"a", "b", "c", "d", "e"} {
		n := &TreeNode{Label: k, Texts: []string{k, "unused"}}
		hm.state[n] = "s_needs"
		nodes = append(nodes, n)
		root.AppendChild(n)
	}
	tt.Mutator = hm
	tt.Designer.CellDropdownFor = func(n *TreeNode, col int) *CellDropdown {
		if col != 1 {
			return nil
		}
		cur := hm.state[n]
		var opts []ComboOption
		for _, o := range ticketStates {
			if o.Value != cur {
				opts = append(opts, o)
			}
		}
		return &CellDropdown{Options: opts, Value: cur, Display: ticketStateName(cur)}
	}
	tt.SetRoot(root)
	tt.toggleSort(1)
	mid := nodes[2]
	cb := tt.cellFor(mid, 1).(*ComboBox)
	cb.commitIndex(0) // options: Applied, Closed
	if hm.state[mid] != "s_applied" {
		t.Fatalf("state = %q, want s_applied", hm.state[mid])
	}
	if got := visibleIndex(tt, mid); got != 0 {
		t.Errorf("ascending: committed row at %d, want 0", got)
	}
	tt.toggleSort(1)
	if got, last := visibleIndex(tt, mid), len(tt.VisibleNodes())-1; got != last {
		t.Errorf("descending: committed row at %d, want %d", got, last)
	}
}

func TestTree_SortCallsDropdownHookOncePerRow(t *testing.T) {
	const n = 7
	tt, _ := ticketsTree(needsAnswerRows("a", "b", "c", "d", "e", "f", "g"))
	calls := 0
	tt.Designer.CellDropdownFor = func(node *TreeNode, col int) *CellDropdown {
		if col == 1 {
			calls++
		}
		return ticketDropdown(node, col)
	}
	tt.toggleSort(1)
	first := calls
	if first == 0 || first > n {
		t.Fatalf("hook calls in one sort pass = %d, want 1..%d", first, n)
	}
	calls = 0
	tt.refresh()
	if calls != first {
		t.Errorf("second identical refresh made %d hook calls, first made %d", calls, first)
	}
}

func TestDropdownShownText(t *testing.T) {
	opts := []ComboOption{{Value: "v1", Label: "One"}, {Value: "v2", Label: "Two"}}
	tests := []struct {
		name string
		dd   CellDropdown
		want string
	}{
		{"enabled option label beats Display", CellDropdown{Options: opts, Value: "v2", Display: "Shown"}, "Two"},
		{"enabled Display when off-list", CellDropdown{Options: opts, Value: "v9", Display: "Shown"}, "Shown"},
		{"enabled raw Value last", CellDropdown{Options: opts, Value: "v9"}, "v9"},
		{"disabled Display first", CellDropdown{Disabled: true, Options: opts, Value: "v2", Display: "Shown"}, "Shown"},
		{"disabled option label", CellDropdown{Disabled: true, Options: opts, Value: "v2"}, "Two"},
		{"disabled raw Value", CellDropdown{Disabled: true, Value: "v9"}, "v9"},
		{"no options Display", CellDropdown{Value: "v9", Display: "Shown"}, "Shown"},
		{"no options raw Value", CellDropdown{Value: "v9"}, "v9"},
	}
	tt := NewTree("t")
	tt.Mutator = &recordingMutator{}
	for _, tc := range tests {
		dd := tc.dd
		if got := tt.dropdownShownText(&dd); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}
