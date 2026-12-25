package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// childChips returns the bar's chip children in order.
func childChips(b *FilterBar) []*Chip {
	var out []*Chip
	for _, c := range b.Children() {
		if ch, ok := c.(*Chip); ok {
			out = append(out, ch)
		}
	}
	return out
}

// A fresh bar over a table with one active filter shows one chip plus the add
// button, and the chip reads "Title phrase value".
func TestFilterBar_ChipPerFilter(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "Status"}})
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "open"})

	b := NewFilterBar("bar", tt)
	chips := childChips(b)
	if len(chips) != 1 {
		t.Fatalf("want 1 chip, got %d", len(chips))
	}
	if got := chips[0].Label.Text; got != "Status is open" {
		t.Errorf("chip label = %q, want %q", got, "Status is open")
	}
	// the add button is the other child, and it leads the chip
	kids := b.Children()
	if len(kids) != 2 {
		t.Fatalf("want add button + chip = 2 children, got %d", len(kids))
	}
	if kids[0] != core.Widget(b.addBtn) || kids[1] != core.Widget(chips[0]) {
		t.Errorf("children = [%s %s], want the add button before the chip", kids[0].ID(), kids[1].ID())
	}
}

// The bar reads controls first, filters after: the saved-filter picker (while
// a store is installed), then "Add filter", then the chips in column order.
// Chips used to sit between the two, so every filter set pushed "Add filter"
// along the bar and, on a narrow table, onto a line of its own.
func TestFilterBar_AddButtonLeadsChips(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "Status"}})
	tt.ShowFilter = true
	tt.SetSavedFilters(NewMemorySavedFilterStore())
	b := NewFilterBar("bar", tt)
	defer b.Close()

	order := func() []string {
		var out []string
		for _, c := range b.Children() {
			switch w := c.(type) {
			case *savedFilterPicker:
				out = append(out, "picker")
			case *Button:
				if w == b.addBtn {
					out = append(out, "add")
				} else {
					out = append(out, "button "+w.ID())
				}
			case *Chip:
				out = append(out, "chip "+w.Label.Text)
			default:
				out = append(out, "other "+c.ID())
			}
		}
		return out
	}

	if got, want := order(), []string{"picker", "add"}; !equalStrings(got, want) {
		t.Fatalf("no filters: bar = %q, want %q", got, want)
	}
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "open"})
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "ab"})
	want := []string{"picker", "add", "chip Name contains ab", "chip Status is open"}
	if got := order(); !equalStrings(got, want) {
		t.Fatalf("two filters: bar = %q, want %q", got, want)
	}

	// Laid out, the order is also what the eye meets: "Add filter" starts
	// left of (or above) every chip.
	b.Layout(render.Rect{W: 900, H: 40})
	add := b.addBtn.Bounds()
	for _, ch := range childChips(b) {
		cb := ch.Bounds()
		if cb.Y == add.Y && cb.X < add.Right() {
			t.Errorf("chip %q at x=%d sits before Add filter (right edge %d) on the same line", ch.Label.Text, cb.X, add.Right())
		}
		if cb.Y < add.Y {
			t.Errorf("chip %q at y=%d sits above Add filter (y=%d)", ch.Label.Text, cb.Y, add.Y)
		}
	}
}

// Operator phrasing reads naturally in the chip.
func TestFilterBar_ChipPhrasing(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "Order #"}})
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterGreaterThan, Value: "1000"})
	b := NewFilterBar("bar", tt)
	if got := childChips(b)[0].Label.Text; got != "Order # is greater than 1000" {
		t.Errorf("chip = %q, want %q", got, "Order # is greater than 1000")
	}
}

// A machine value (FK id / enum) is shown by its option label, not the raw id.
func TestFilterBar_ChipResolvesValueLabel(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "Role"}})
	tt.Designer.ColumnFilterOptionsFor = func(int) []ComboOption {
		return []ComboOption{{Value: "r2", Label: "Viewer"}}
	}
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterEquals, Value: "r2"})
	b := NewFilterBar("bar", tt)
	if got := childChips(b)[0].Label.Text; got != "Role is Viewer" {
		t.Errorf("chip = %q, want %q (label, not machine value)", got, "Role is Viewer")
	}
}

// The bar tracks the target: applying and clearing filters re-derives the chips.
func TestFilterBar_RebuildsOnFilterChange(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "Status"}})
	b := NewFilterBar("bar", tt)
	if n := len(childChips(b)); n != 0 {
		t.Fatalf("no filters: want 0 chips, got %d", n)
	}
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "ab"})
	if n := len(childChips(b)); n != 1 {
		t.Errorf("after set: want 1 chip, got %d", n)
	}
	tt.ClearColumnFilter(0)
	if n := len(childChips(b)); n != 0 {
		t.Errorf("after clear: want 0 chips, got %d", n)
	}
}

// The bar is a no-dead-control: over a target with filtering off (ShowFilter
// false — the designer auto-generates a bar for every data-bound tree) it hides
// itself; turning ShowFilter on and re-deriving makes it visible again.
func TestFilterBar_HiddenWhenFilteringDisabled(t *testing.T) {
	tt := NewTree("t") // ShowFilter defaults false
	tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "Status"}})

	b := NewFilterBar("bar", tt)
	if b.IsVisible() {
		t.Errorf("ShowFilter off: bar should be hidden")
	}

	tt.ShowFilter = true
	b.rebuild()
	if !b.IsVisible() {
		t.Errorf("ShowFilter on: bar should be visible")
	}
}

// Untitled (action) columns are not offered for new filters.
func TestFilterableColumns_SkipsUntitled(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: ""}, {Title: "Status"}})
	cols := tt.FilterableColumns()
	if len(cols) != 2 || cols[0].Index != 0 || cols[1].Index != 2 {
		t.Errorf("FilterableColumns = %+v, want indices [0,2] (untitled skipped)", cols)
	}
}

// ─── ColumnFilterKind ────────────────────────────────────────────────────────

// A column with no options is Text; a numeric CellType or an explicit FilterKind
// is Number.
func TestColumnFilterKind_Derivation(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{
		{Title: "Name"}, // no options → Text
		{Title: "Amount", CellType: "NumberInput"},     // numeric cell → Number
		{Title: "Score", FilterKind: FilterKindNumber}, // explicit → Number
	})
	if k := tt.ColumnFilterKind(0); k != FilterKindText {
		t.Errorf("col0 kind = %d, want Text", k)
	}
	if k := tt.ColumnFilterKind(1); k != FilterKindNumber {
		t.Errorf("col1 (NumberInput cell) kind = %d, want Number", k)
	}
	if k := tt.ColumnFilterKind(2); k != FilterKindNumber {
		t.Errorf("col2 (explicit) kind = %d, want Number", k)
	}
}

// A column with a known value set derives Enum; an explicit Number wins over it.
func TestColumnFilterKind_EnumAndOverride(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{
		{Title: "Role"},
		{Title: "Amount", FilterKind: FilterKindNumber},
	})
	tt.Designer.ColumnFilterOptionsFor = func(col int) []ComboOption {
		return []ComboOption{{Value: "r1", Label: "admin"}}
	}
	if k := tt.ColumnFilterKind(0); k != FilterKindEnum {
		t.Errorf("options column kind = %d, want Enum", k)
	}
	if k := tt.ColumnFilterKind(1); k != FilterKindNumber {
		t.Errorf("explicit Number (despite options) = %d, want Number", k)
	}
}

// The add-panel editor for a number column offers numeric operators (no
// contains) and a numeric text value field, not a dropdown. The leaf is a
// composed Condition: numbers type into a numeric TextInput (a NumberInput
// always holds a number, so a fresh condition would read "> 0" while
// storing nothing).
func TestFilterPanel_NumberColumn_TypeAwareOps(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "Amount", FilterKind: FilterKindNumber}})
	p := newFilterPanel("p", tt, -1, func() {})
	p.buildEditor(0, ColumnFilter{})
	cbs := ruleEditorCombos(p.ruleEditor)
	if len(cbs) != 2 {
		t.Fatalf("number leaf wants field/op combos + typed value, got %d combos", len(cbs))
	}
	if got := cbs[1].Options(); !sameLabels(got, []string{"is", "is not", ">", ">=", "<", "<=", "is not set", "is set"}) {
		t.Errorf("number ops = %v, want the numeric set", got)
	}
	if !hasNumericTextInput(p.ruleEditor) {
		t.Error("number column should type its value in a numeric TextInput, not a dropdown")
	}
}

// barLabels returns the text of every bare Label child of the bar. The bar
// holds controls and chips only, so anything here is a caption.
func barLabels(b *FilterBar) []string {
	var out []string
	for _, c := range b.Children() {
		if lbl, ok := c.(*Label); ok {
			out = append(out, lbl.Text)
		}
	}
	return out
}

// A nested rule renders as one summary chip; flat filters keep their legacy
// phrasing. The bar carries no caption about where the rule applies, whatever
// the source can or cannot do: "filtered after loading" used to take a line
// of the band on a source that cannot filter, and PushdownStatus still
// reports the fact for the column funnel and for hosts.
func TestFilterBar_NestedRuleChipNoCaption(t *testing.T) {
	nested := predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpContains, Ref: "Name", Val: "a"},
		{Op: predicate.OpContains, Ref: "Name", Val: "p"},
	}}
	cols := []TreeColumn{{Title: "Name"}}
	rows := []Row{{Key: "apple", Label: "apple"}, {Key: "pear", Label: "pear"}}

	for _, tc := range []struct {
		name       string
		bind       func(tt *Tree)
		wantPushed bool
	}{
		{"static rows", func(tt *Tree) { tt.SetColumns(cols) }, true},
		{"source that cannot filter", func(tt *Tree) { tt.SetSource(&pagedRows{rows: rows, cols: cols}) }, false},
		{"source that applies the rule", func(tt *Tree) { tt.SetSource(&filteringRows{pagedRows: pagedRows{rows: rows, cols: cols}}) }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := NewTable("t")
			tc.bind(tt)
			b := NewFilterBar("bar", tt)
			defer b.Close()
			tt.SetColumnRule(0, nested)
			chips := childChips(b)
			if len(chips) != 1 {
				t.Fatalf("want 1 nested chip, got %d", len(chips))
			}
			if got := chips[0].Label.Text; got != "Name contains a and Name contains p" {
				t.Errorf("nested chip = %q", got)
			}
			if got := tt.PushdownStatus(0); got != tc.wantPushed {
				t.Errorf("PushdownStatus = %v, want %v", got, tc.wantPushed)
			}
			if got := barLabels(b); len(got) != 0 {
				t.Errorf("bar shows caption(s) %q, want none", got)
			}
		})
	}
}

// hasNumericTextInput reports whether a numeric TextInput sits anywhere
// under w (the Condition's number value editor).
func hasNumericTextInput(w core.Widget) bool {
	if ti, ok := w.(*TextInput); ok && ti.Type == theme.TextInputTypeNumber {
		return true
	}
	for _, ch := range w.Children() {
		if hasNumericTextInput(ch) {
			return true
		}
	}
	return false
}

// ─── filterPanel ─────────────────────────────────────────────────────────────

// Add-mode panel: no sidebar — the editor arrives immediately over every
// filterable column, the field picker prefills the first column, and Apply
// routes the rule to the picked column. onCommit (dismissal) fires always.
func TestFilterPanel_AddMode_PickApply(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	// No rows + no host options → the column has no value set, so the editor is
	// a free-text field (exercises the valEd path).

	committed := 0
	p := newFilterPanel("p", tt, -1, func() { committed++ })
	if p.ruleEditor == nil {
		t.Fatal("add mode should build the editor immediately, with no column list")
	}
	for _, c := range p.Children() {
		if c.ID() == "p-cols" {
			t.Fatal("add mode must not show the column-picker sidebar")
		}
	}
	// Blank leaf lowers to an empty operand → apply commits nothing.
	p.apply()
	if len(tt.ColumnFilters()) != 0 {
		t.Fatalf("apply with no value: want 0 filters, got %v", tt.ColumnFilters())
	}
	// Type a free-text value, apply → the picked column gains the filter.
	texts := ruleEditorTexts(p.ruleEditor)
	if len(texts) == 0 {
		t.Fatal("text leaf should offer a free-text value field")
	}
	texts[0].SetText("apple")
	p.apply()
	if f, ok := tt.ColumnFilters()[0]; !ok || f.Value != "apple" {
		t.Errorf("after apply: want col-0 filter value apple, got %v", tt.ColumnFilters())
	}
	if committed != 2 {
		t.Errorf("onCommit fired %d times, want 2", committed)
	}
}

// Add-mode panel offers every filterable column in the leaf's field picker
// and routes Apply to the picked column.
func TestFilterPanel_AddMode_RoutesToPickedColumn(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "Status"}})
	p := newFilterPanel("p", tt, -1, func() {})

	cbs := ruleEditorCombos(p.ruleEditor)
	if len(cbs) == 0 {
		t.Fatal("add-mode leaf should offer a field picker")
	}
	var names []string
	for _, o := range cbs[0].Options() {
		names = append(names, o)
	}
	foundName, foundStatus := false, false
	for _, n := range names {
		if n == "Name" {
			foundName = true
		}
		if n == "Status" {
			foundStatus = true
		}
	}
	if !foundName || !foundStatus {
		t.Fatalf("field picker = %v, want both Name and Status", names)
	}
	// Pick Status, type a value, apply → the filter lands on column 1.
	for i, o := range cbs[0].Options() {
		if o == "Status" {
			cbs[0].commitIndex(i)
			break
		}
	}
	cbs = ruleEditorCombos(p.ruleEditor)
	if len(cbs) < 3 {
		t.Fatalf("picked leaf should offer field, operator and value combos, got %d", len(cbs))
	}
	cbs[2].Trigger().SetText("open")
	cbs[2].CommitPendingText()
	p.apply()
	if _, ok := tt.ColumnFilters()[1]; !ok {
		t.Errorf("after apply: want filter on col 1, got %v", tt.ColumnFilters())
	}
	if _, ok := tt.ColumnFilters()[0]; ok {
		t.Errorf("after apply: col 0 must stay unfiltered, got %v", tt.ColumnFilters())
	}
}

// Panel density grows like the funnel: an Add condition action above the
// rows, no inline adder, and the combinator appears with the second leaf.
func TestRulePanel_AddConditionFooter(t *testing.T) {
	installCardTheme(t)
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	p := newFilterPanel("p", tt, 0, func() {})
	add := findPanelButton(p.ruleEditor, "Add condition")
	if add == nil {
		t.Fatal("Panel editor should offer Add condition above the rows")
	}
	if findPanelButton(p.ruleEditor, "Add group") != nil {
		t.Error("Panel editor offers Add group; nesting is Full-density only")
	}
	if got := p.ruleEditor.Node(); isRuleGroupNode(&got) {
		t.Fatalf("single leaf should not render a group, got %+v", got)
	}
	add.TriggerClick()
	got := p.ruleEditor.Node()
	if !isRuleGroupNode(&got) || len(*groupArgs(&got)) != 2 {
		t.Fatalf("after Add condition: want a 2-leaf group, got %+v", got)
	}
}

// findPanelButton locates a Button by its label under w.
func findPanelButton(w core.Widget, text string) *Button {
	var found *Button
	var walk func(core.Widget)
	walk = func(x core.Widget) {
		if found != nil {
			return
		}
		if b, ok := x.(*Button); ok && b.Label != nil && b.Label.Text == text {
			found = b
			return
		}
		for _, ch := range x.Children() {
			walk(ch)
		}
	}
	walk(w)
	return found
}

// TestFilterPanel_AddMode_TypedValueCommitsOnApply: typing a value into
// the suggestion combo without picking an option, then hitting Apply,
// stores the typed text — visible input is never silently dropped.
func TestFilterPanel_AddMode_TypedValueCommitsOnApply(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.Designer.ColumnFilterOptionsFor = func(int) []ComboOption {
		return []ComboOption{{Value: "apple", Label: "apple"}, {Value: "apricot", Label: "apricot"}}
	}
	p := newFilterPanel("p", tt, -1, func() {})
	if p.ruleEditor == nil {
		t.Fatal("add mode should build the editor immediately")
	}
	cbs := ruleEditorCombos(p.ruleEditor)
	var val *ComboBox
	for _, cb := range cbs {
		if cb.Multiple {
			continue
		}
		val = cb
	}
	if val == nil {
		t.Fatal("no value combo found")
	}
	val.Trigger().SetText("apricot")
	p.apply()
	cols := tt.FilterableColumns()
	if len(cols) == 0 {
		t.Fatal("no filterable columns")
	}
	f, ok := tt.ColumnFilters()[cols[0].Index]
	if !ok || f.Value != "apricot" {
		t.Errorf("after apply: want filter value apricot, got %v", tt.ColumnFilters())
	}
}

// Edit-mode panel: opens seeded from the existing filter; Cancel commits nothing.
func TestFilterPanel_EditMode_SeedAndCancel(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterStartsWith, Value: "ap"})

	committed := 0
	p := newFilterPanel("p", tt, 0, func() { committed++ })
	if p.ruleEditor == nil {
		t.Fatal("edit mode should build the editor immediately")
	}
	if got := p.ruleEditor.Node(); got.Op != "starts_with" || got.Ref != "Name" {
		t.Errorf("editor seed = %+v, want {starts_with Name}", got)
	} else if v, _ := got.Val.(string); v != "ap" {
		t.Errorf("editor seed value = %v, want ap", got.Val)
	}
	p.cancel()
	if committed != 1 {
		t.Errorf("cancel: onCommit fired %d times, want 1", committed)
	}
	// Cancel must not change the filter.
	if f := tt.ColumnFilters()[0]; f.Value != "ap" {
		t.Errorf("cancel changed the filter to %v", f)
	}
}

// Regression (Tickets page, 2026-10-19): "Type is Task" read as filtered
// after loading for good, because the GraphQL source refused the rule until
// its schema arrived and accepted it on a later refresh — with no filter
// edit to make anything re-read PushdownStatus. A change in where a rule
// applies must be announced on its own. (The bar captioned it then; the bar
// carries no caption now, and the announcement is what the funnel and hosts
// still rely on.)
func TestTree_AnnouncesLateDelegation(t *testing.T) {
	ready := false
	src := &filteringRows{
		pagedRows: pagedRows{rows: []Row{{Key: "a", Label: "a"}}, cols: []TreeColumn{{Title: "Name"}}},
		accept:    func(int, predicate.Node) bool { return ready },
	}
	tt := NewTable("t")
	tt.SetSource(src)
	b := NewFilterBar("bar", tt)
	defer b.Close()

	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "a"})
	if tt.PushdownStatus(0) {
		t.Fatal("while the source refuses the rule, PushdownStatus must report the full load")
	}
	if got := barLabels(b); len(got) != 0 {
		t.Fatalf("bar shows caption(s) %q while the source refuses the rule, want none", got)
	}
	notified := 0
	tt.SubscribeFilterChanged(func(map[int]ColumnFilter) { notified++ })

	ready = true // the schema lands
	tt.Refresh()
	if !tt.PushdownStatus(0) {
		t.Fatal("the source now applies the rule; PushdownStatus must say so")
	}
	if len(src.rules) != 1 {
		t.Fatalf("the rule never reached the source: %v", src.rules)
	}
	tt.Refresh()
	if notified != 1 {
		t.Fatalf("delegation change announced %d times, want once (and not again on an idle refresh)", notified)
	}
}

// Regression: the edit panel for one column's chip must offer every
// filterable column in each leaf's field picker — not just the edited
// column — so a second condition can name another column and a
// cross-column group authored in add mode stays readable. Before the
// fix the panel was scoped to ColumnSchema(col) (the edited column plus
// row states), so the blank leaf in the screenshot offered only
// "Type + 3 states" instead of the table's fields; clearing the filter
// and reopening add mode (FilterSchema) worked again.
func TestFilterPanel_EditMode_OffersEveryColumn(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "Type"}, {Title: "Assignee"}})
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterIsOneOf, Values: []string{"Task", "Dev"}})

	p := newFilterPanel("p", tt, 1, func() {})
	if p.ruleEditor == nil {
		t.Fatal("edit mode should build the editor immediately")
	}
	// Grow a second condition, like the screenshot's blank row.
	p.ruleEditor.appendCondition()
	cbs := ruleEditorCombos(p.ruleEditor)
	var fields []string
	for _, cb := range cbs {
		for _, o := range cb.Options() {
			if o == "Name" || o == "Type" || o == "Assignee" {
				fields = append(fields, o)
			}
		}
	}
	for _, want := range []string{"Name", "Type", "Assignee"} {
		found := false
		for _, f := range fields {
			if f == want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("edit field picker offers %v, want every column (missing %q)", fields, want)
		}
	}
}

// Regression: a cross-column group authored in add mode (routed to its
// first field's column) must read back in edit mode with every ref
// known — the editor schema is the filter schema, not the single
// column's — or the second leaf degrades to "unknown field".
func TestFilterPanel_EditMode_KeepsCrossColumnRefs(t *testing.T) {
	tt := NewTable("t")
	tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "Status"}})
	p := newFilterPanel("p", tt, -1, func() {})
	ed := p.ruleEditor
	ed.appendCondition()
	n := ed.Node()
	if len(n.Args) != 2 {
		t.Fatalf("want 2 leaves, got %s", n.Canonical())
	}
	n.Args[0] = predicate.Node{Op: predicate.OpEq, Ref: "Name", Val: "a"}
	n.Args[1] = predicate.Node{Op: predicate.OpEq, Ref: "Status", Val: "b"}
	ed.SetNode(n)
	p.apply()
	cols := tt.RuleColumns()
	if len(cols) == 0 {
		t.Fatal("cross-column apply stored no rule")
	}
	pe := newFilterPanel("pe", tt, cols[0], func() {})
	en := pe.ruleEditor.Node()
	leaves, ok := predicate.Flatten(en)
	if !ok || len(leaves) != 2 {
		t.Fatalf("edit seed = %s, want the 2-leaf group back", en.Canonical())
	}
	refs := map[string]bool{}
	for _, l := range leaves {
		refs[l.Ref] = true
	}
	if !refs["Name"] || !refs["Status"] {
		t.Fatalf("edit seed refs = %v, want both Name and Status", refs)
	}
}
