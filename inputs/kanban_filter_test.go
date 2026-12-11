package inputs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/theme"
)

// filterFieldBoard builds a board with lanes and cards whose slots feed the
// filter refs under test, plus fields for badge (choice), labels (text) and
// assignees (text).
func filterFieldBoard() *Kanban {
	kb := NewKanban("kb")
	kb.SetColumns([]KanbanColumn{
		{Key: "todo", Title: "To Do"},
		{Key: "doing", Title: "Doing"},
	})
	kb.SetCards([]KanbanCard{
		{Key: "a", Column: "todo", Title: "First", Badge: "P1", Labels: []string{"bug"}, Assignees: []string{"Ada"}},
		{Key: "b", Column: "todo", Title: "Second", Badge: "P2"},
		{Key: "c", Column: "doing", Title: "Third", Badge: "P1", Labels: []string{"bug", "perf"}, Assignees: []string{"Grace"}},
	})
	kb.SetFilterFields([]KanbanFilterField{
		{Ref: "badge", Title: "Badge", Kind: FilterKindEnum, Options: []ComboOption{{Value: "P1", Label: "P1"}, {Value: "P2", Label: "P2"}}},
		{Ref: "labels", Title: "Label", Kind: FilterKindText},
		{Ref: "assignees", Title: "Assignee", Kind: FilterKindText},
	})
	return kb
}

// shownTiles counts the card tiles in lane col's body.
func shownTiles(kb *Kanban, col data.Key) int {
	lane := kb.laneByKey[col]
	n := 0
	for _, ch := range lane.body.Children() {
		if _, ok := ch.(*Card); ok {
			n++
		}
	}
	return n
}

func badgeIsOneOf(vals ...string) predicate.Node {
	return filterToNode("badge", ColumnFilter{Op: FilterIsOneOf, Values: vals})
}

// TestKanbanFilter_IconLabelRef pins the in-memory ref rename: the board
// resolves iconLabel to the card's IconLabel, and overline resolves to
// nothing.
func TestKanbanFilter_IconLabelRef(t *testing.T) {
	card := KanbanCard{Key: "a", Column: "todo", Title: "First", Icon: theme.IconFilter, IconLabel: "Bug"}
	resolve := kanbanCardResolver(card, nil, nil)
	if got := resolve("iconLabel"); got != "Bug" {
		t.Fatalf(`ref iconLabel = %v, want the card's IconLabel`, got)
	}
	if got := resolve("overline"); got != nil {
		t.Fatalf(`ref overline = %v, want absent`, got)
	}

	kb := NewKanban("kb")
	kb.SetColumns([]KanbanColumn{{Key: "todo", Title: "To Do"}})
	kb.SetCards([]KanbanCard{
		{Key: "a", Column: "todo", Title: "First", Icon: theme.IconFilter, IconLabel: "Bug"},
		{Key: "b", Column: "todo", Title: "Second", Icon: "build", IconLabel: "Feature"},
	})
	kb.SetFilterFields([]KanbanFilterField{{Ref: "iconLabel", Title: "Kind", Kind: FilterKindText}})
	kb.SetColumnRule(0, filterToNode("iconLabel", ColumnFilter{Op: FilterEquals, Value: "Bug"}))
	if got := shownTiles(kb, "todo"); got != 1 {
		t.Fatalf("todo tiles = %d, want only the card whose IconLabel matches", got)
	}
	if kb.tileByKey["a"] == nil || kb.tileByKey["b"] != nil {
		t.Fatal("iconLabel rule kept the wrong tiles")
	}
}

func TestKanbanFilter_NoFieldsBandEmpty(t *testing.T) {
	kb := testBoard()
	if kb.FilterEnabled() {
		t.Fatal("FilterEnabled = true with no filter fields")
	}
	layoutBoard(kb, 600, 400)
	if kb.filterBar != nil {
		t.Fatal("no filter bar built with no filter fields")
	}
	if got := kb.band.Bounds(); got.W != 0 || got.H != 0 {
		t.Fatalf("empty band bounds = %v, want zero", got)
	}
}

func TestKanbanFilter_FieldsEnableBar(t *testing.T) {
	kb := testBoard()
	kb.SetFilterFields([]KanbanFilterField{{Ref: "badge", Title: "Badge", Kind: FilterKindEnum}})
	if !kb.FilterEnabled() {
		t.Fatal("FilterEnabled = false with a filter field")
	}
	if kb.filterBar == nil {
		t.Fatal("no filter bar after fields were set")
	}
	// Refs are unique: the duplicate keeps the first.
	kb.SetFilterFields([]KanbanFilterField{
		{Ref: "badge", Title: "Badge", Kind: FilterKindEnum},
		{Ref: "badge", Title: "Other", Kind: FilterKindText},
	})
	if got := kb.FilterFields(); len(got) != 1 || got[0].Title != "Badge" {
		t.Fatalf("FilterFields = %+v, want the single first entry", got)
	}
}

func TestKanbanFilter_ChoiceRuleFiltersLanes(t *testing.T) {
	kb := filterFieldBoard()
	filterPubs, queryPubs := 0, 0
	unsubF := kb.SubscribeFilterChanged(func(map[int]ColumnFilter) { filterPubs++ })
	defer unsubF()
	unsubQ := kb.SubscribeQueryChanged(func(TreeQuery) { queryPubs++ })
	defer unsubQ()

	kb.SetColumnRule(0, badgeIsOneOf("P1"))
	if got := shownTiles(kb, "todo"); got != 1 {
		t.Fatalf("todo tiles = %d, want 1", got)
	}
	if got := shownTiles(kb, "doing"); got != 1 {
		t.Fatalf("doing tiles = %d, want 1", got)
	}
	if got := kb.laneByKey["todo"].count.Text; got != "1" {
		t.Fatalf("todo header count = %q, want %q", got, "1")
	}
	if got := kb.laneByKey["doing"].count.Text; got != "1" {
		t.Fatalf("doing header count = %q, want %q", got, "1")
	}
	if got := len(kb.Cards()); got != 3 {
		t.Fatalf("Cards() = %d, want 3 (filtered-out cards stay)", got)
	}
	if filterPubs != 1 || queryPubs != 1 {
		t.Fatalf("pubs = %d/%d, want 1/1", filterPubs, queryPubs)
	}
	// The same rule again changes nothing and publishes nothing.
	kb.SetColumnRule(0, badgeIsOneOf("P1"))
	if filterPubs != 1 || queryPubs != 1 {
		t.Fatalf("pubs after no-op = %d/%d, want 1/1", filterPubs, queryPubs)
	}
	kb.ClearColumnRule(0)
	if got := shownTiles(kb, "todo"); got != 2 {
		t.Fatalf("todo tiles after clear = %d, want 2", got)
	}
	if filterPubs != 2 || queryPubs != 2 {
		t.Fatalf("pubs after clear = %d/%d, want 2/2", filterPubs, queryPubs)
	}
}

func TestKanbanFilter_LogicAndOr(t *testing.T) {
	newRuled := func() *Kanban {
		kb := filterFieldBoard()
		kb.SetColumnRule(0, badgeIsOneOf("P1"))
		kb.SetColumnRule(1, filterToNode("labels", ColumnFilter{Op: FilterEquals, Value: "perf"}))
		return kb
	}
	kb := newRuled()
	// AND: only c (P1 and labelled perf).
	if got := shownTiles(kb, "todo"); got != 0 {
		t.Fatalf("AND todo tiles = %d, want 0", got)
	}
	if got := shownTiles(kb, "doing"); got != 1 {
		t.Fatalf("AND doing tiles = %d, want 1", got)
	}
	kb.SetFilterLogic(FilterLogicOr)
	// OR: a (P1) and c (P1, perf); b matches neither.
	if got := shownTiles(kb, "todo"); got != 1 {
		t.Fatalf("OR todo tiles = %d, want 1", got)
	}
	if got := shownTiles(kb, "doing"); got != 1 {
		t.Fatalf("OR doing tiles = %d, want 1", got)
	}
}

func TestKanbanFilter_QueryRoundTrip(t *testing.T) {
	kb := filterFieldBoard()
	kb.SetColumnRule(0, badgeIsOneOf("P1"))
	kb.SetColumnRule(2, filterToNode("assignees", ColumnFilter{Op: FilterEquals, Value: "Grace"}))
	kb.SetFilterLogic(FilterLogicOr)
	q := kb.Query()
	if q.Sort.Dir != SortNone {
		t.Fatalf("board Query carries a sort: %+v", q.Sort)
	}
	fresh := filterFieldBoard()
	if err := fresh.SetQuery(q); err != nil {
		t.Fatalf("SetQuery: %v", err)
	}
	if !fresh.Query().Equal(q) {
		t.Fatalf("round trip mismatch:\n got %+v\nwant %+v", fresh.Query(), q)
	}
	if EncodeTreeQuery(fresh.Query()) != EncodeTreeQuery(q) {
		t.Fatal("round trip encodings differ")
	}
	if got := fresh.FilterLogicOf(); got != FilterLogicOr {
		t.Fatalf("logic = %v, want Or", got)
	}
}

func TestKanbanFilter_SetQueryErrorsApplyNothing(t *testing.T) {
	kb := filterFieldBoard()
	kb.SetColumnRule(0, badgeIsOneOf("P1"))
	before := kb.Query()
	cases := map[string]TreeQuery{
		"unknown ref":      {Where: predicate.Node{Op: predicate.OpEq, Ref: "nope", Val: "x"}},
		"two fields":       {Where: predicate.Node{Op: predicate.OpOr, Args: []predicate.Node{{Op: predicate.OpAnd, Args: []predicate.Node{{Op: predicate.OpEq, Ref: "badge", Val: "P1"}, {Op: predicate.OpEq, Ref: "labels", Val: "bug"}}}}}},
		"state ref":        {Where: predicate.Node{Op: predicate.OpEq, Ref: "state.selected", Val: "true"}},
		"sort":             {Where: badgeIsOneOf("P1"), Sort: QuerySort{Field: "badge", Dir: SortAsc}},
		"sort without ref": {Where: badgeIsOneOf("P1"), Sort: QuerySort{Dir: SortAsc}},
	}
	for name, q := range cases {
		if err := kb.SetQuery(q); err == nil {
			t.Errorf("%s: SetQuery succeeded, want an error", name)
			continue
		} else if name == "sort" || name == "sort without ref" {
			if !strings.Contains(err.Error(), "a board has no sort") {
				t.Errorf("%s: error = %q, want it to name the missing sort", name, err)
			}
		} else if name == "state ref" {
			if !strings.Contains(err.Error(), "no row state") {
				t.Errorf("%s: error = %q, want it to name the missing row state", name, err)
			}
		} else if name == "unknown ref" {
			if !strings.HasPrefix(err.Error(), "tree query: unknown ref(s)") {
				t.Errorf("%s: error = %q, want the Tree's unknown-ref text", name, err)
			}
		} else if name == "two fields" {
			if !strings.HasPrefix(err.Error(), "tree query: child touches two columns:") {
				t.Errorf("%s: error = %q, want the Tree's two-column text", name, err)
			}
		}
		if !kb.Query().Equal(before) {
			t.Errorf("%s: failed SetQuery changed the rules", name)
		}
	}
	if got := len(kb.RuleColumns()); got != 1 {
		t.Fatalf("RuleColumns = %d after failed SetQueries, want 1", got)
	}
}

// kanbanFilterFake is a KanbanSource that also implements
// KanbanFilteringSource: it records every Where and serves its whole set
// regardless, so a test can tell whether the board filtered in memory.
type kanbanFilterFake struct {
	items   []KanbanCard
	changes core.Publisher[data.Change[KanbanCard]]
	where   predicate.Node
	wheres  int
}

func (f *kanbanFilterFake) Page(_ data.Key, offset, limit int, done func(data.Page[KanbanCard], error)) {
	total := len(f.items)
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
	window := append([]KanbanCard(nil), f.items[offset:end]...)
	done(data.Page[KanbanCard]{Items: window, Total: total}, nil)
}

func (f *kanbanFilterFake) Changes() *core.Publisher[data.Change[KanbanCard]] {
	return &f.changes
}

func (f *kanbanFilterFake) SetWhere(where predicate.Node) {
	f.where = where
	f.wheres++
	f.changes.Publish(data.Change[KanbanCard]{Kind: data.ChangeReload})
}

func TestKanbanFilter_FilteringSource(t *testing.T) {
	fake := &kanbanFilterFake{items: []KanbanCard{
		{Key: "a", Column: "todo", Title: "First", Badge: "P1"},
		{Key: "rogue", Column: "todo", Title: "Rogue", Badge: "P9"},
	}}
	kb := NewKanban("kb")
	kb.SetColumns([]KanbanColumn{{Key: "todo", Title: "To Do"}})
	kb.SetFilterFields([]KanbanFilterField{{Ref: "badge", Title: "Badge", Kind: FilterKindEnum}})
	kb.SetSource(fake)
	kb.Update()
	if fake.wheres != 1 {
		t.Fatalf("SetWhere calls at bind = %d, want 1", fake.wheres)
	}
	if !nodeEmpty(fake.where) {
		t.Fatalf("Where at bind = %+v, want zero", fake.where)
	}
	kb.SetColumnRule(0, badgeIsOneOf("P1"))
	if fake.wheres != 2 {
		t.Fatalf("SetWhere calls after a query change = %d, want 2", fake.wheres)
	}
	if EncodeTreeQuery(TreeQuery{Where: fake.where}) != EncodeTreeQuery(kb.Query()) {
		t.Fatal("the source did not receive the query's Where")
	}
	// The fake serves a card the rule would reject, and the board does no
	// filtering of its own: it shows.
	if kb.tileByKey["rogue"] == nil {
		t.Fatal("board filtered in memory while a filtering source is bound")
	}
	if got := shownTiles(kb, "todo"); got != 2 {
		t.Fatalf("todo tiles = %d, want 2 (no in-memory filtering)", got)
	}
}

func TestKanbanFilter_PlainSourceFiltersInMemory(t *testing.T) {
	src := NewKanbanSliceSource(
		KanbanCard{Key: "a", Column: "todo", Title: "First", Badge: "P1"},
		KanbanCard{Key: "rogue", Column: "todo", Title: "Rogue", Badge: "P9"},
	)
	kb := NewKanban("kb")
	kb.SetColumns([]KanbanColumn{{Key: "todo", Title: "To Do"}})
	kb.SetFilterFields([]KanbanFilterField{{Ref: "badge", Title: "Badge", Kind: FilterKindEnum}})
	kb.SetSource(src)
	if got := shownTiles(kb, "todo"); got != 2 {
		t.Fatalf("todo tiles before filtering = %d, want 2", got)
	}
	kb.SetColumnRule(0, badgeIsOneOf("P1"))
	if kb.tileByKey["rogue"] != nil {
		t.Fatal("rogue card still has a tile after filtering")
	}
	if got := shownTiles(kb, "todo"); got != 1 {
		t.Fatalf("todo tiles = %d, want 1", got)
	}
	if got := kb.laneByKey["todo"].count.Text; got != "1" {
		t.Fatalf("todo header count = %q, want %q", got, "1")
	}
	if got := len(kb.Cards()); got != 2 {
		t.Fatalf("Cards() = %d, want 2 (the source still holds every card)", got)
	}
}

func TestKanbanFilter_SelectionClearsWhenFilteredOut(t *testing.T) {
	kb := filterFieldBoard()
	kb.selectCard("b")
	kb.SetColumnRule(0, badgeIsOneOf("P1"))
	if got := kb.SelectedCardKey(); got != "" {
		t.Fatalf("selected = %q after its card filtered out, want cleared", got)
	}
}

func TestKanbanFilter_SavedFilters(t *testing.T) {
	kb := filterFieldBoard()
	store := NewMemorySavedFilterStore()
	kb.SetSavedFilters(store)
	bar := kb.filterBar
	if bar == nil {
		t.Fatal("no filter bar to host the picker")
	}
	if p := findSavedPicker(bar); p == nil {
		t.Fatal("no picker in the bar with a store installed")
	}
	kb.SetColumnRule(0, badgeIsOneOf("P1"))
	if err := kb.SaveNewFilter("P1 only", "", false); err != nil {
		t.Fatalf("save-new: %v", err)
	}
	if a, ok := kb.ActiveSavedFilter(); !ok || a.Name != "P1 only" {
		t.Fatalf("active = %+v/%v, want P1 only", a, ok)
	}
	// Editing a rule sets Edited; revert clears it and restores the rules.
	kb.SetColumnRule(0, badgeIsOneOf("P2"))
	if !kb.SavedFilterEdited() {
		t.Fatal("Edited = false after editing the rule")
	}
	if err := kb.RevertActiveFilter(); err != nil {
		t.Fatalf("revert: %v", err)
	}
	if kb.SavedFilterEdited() {
		t.Fatal("Edited still true after revert")
	}
	if got := len(kb.RuleColumns()); got != 1 {
		t.Fatalf("RuleColumns after revert = %d, want 1", got)
	}
	// Applying a saved filter whose ref the board no longer has leaves the
	// rules unchanged and sets SavedFilterError.
	before := kb.Query()
	seeded := store.Seed(SavedFilter{Name: "Gone", Query: TreeQuery{Where: predicate.Node{Op: predicate.OpEq, Ref: "gone", Val: "x"}}})
	kb.Update()
	if err := kb.ApplySavedFilter(seeded.ID); err == nil {
		t.Fatal("applying an unknown-ref filter succeeded, want an error")
	}
	if !kb.Query().Equal(before) {
		t.Fatal("failed apply changed the rules")
	}
	if kb.SavedFilterError() == "" {
		t.Fatal("SavedFilterError empty after a failed apply")
	}
	// Save-new still makes the filter active through the picker path.
	kb.ClearColumnRule(0)
	if err := kb.SaveNewFilter("All", "", false); err != nil {
		t.Fatalf("second save-new: %v", err)
	}
	if a, ok := kb.ActiveSavedFilter(); !ok || a.Name != "All" {
		t.Fatalf("active = %+v/%v, want All", a, ok)
	}
}

func TestKanbanFilter_Chips(t *testing.T) {
	kb := filterFieldBoard()
	kb.SetColumnRule(0, badgeIsOneOf("P1"))
	kb.SetColumnRule(1, filterToNode("labels", ColumnFilter{Op: FilterEquals, Value: "bug"}))
	bar := kb.filterBar
	var chips []*Chip
	for _, ch := range bar.Children() {
		if c, ok := ch.(*Chip); ok {
			chips = append(chips, c)
		}
	}
	if len(chips) != 2 {
		t.Fatalf("chips = %d, want one per rule", len(chips))
	}
	// Deleting a chip clears that rule.
	chips[0].deleted.Publish(struct{}{})
	if got := len(kb.RuleColumns()); got != 1 {
		t.Fatalf("RuleColumns after chip delete = %d, want 1", got)
	}
}

// Regression: SetFilterFields used to swap the vocabulary while rules (keyed
// by field index) stayed put, so a reorder left a rule on the wrong field
// and a shrink left one past the end. Rules now follow their field by Ref.
func TestKanbanFilter_SetFilterFieldsRekeysRules(t *testing.T) {
	kb := filterFieldBoard()
	grace := filterToNode("assignees", ColumnFilter{Op: FilterEquals, Value: "Grace"})
	kb.SetColumnRule(0, badgeIsOneOf("P1"))
	kb.SetColumnRule(2, grace)
	before := kb.Query()
	filterPubs, queryPubs := 0, 0
	unsubF := kb.SubscribeFilterChanged(func(map[int]ColumnFilter) { filterPubs++ })
	defer unsubF()
	unsubQ := kb.SubscribeQueryChanged(func(TreeQuery) { queryPubs++ })
	defer unsubQ()

	// The same vocabulary again moves nothing and publishes nothing.
	kb.SetFilterFields(kb.FilterFields())
	if filterPubs != 0 || queryPubs != 0 {
		t.Fatalf("pubs after same fields = %d/%d, want 0/0", filterPubs, queryPubs)
	}

	// Reorder: each rule moves with its field; the query reads the same.
	f := kb.FilterFields()
	kb.SetFilterFields([]KanbanFilterField{f[2], f[1], f[0]})
	if got := kb.RuleColumns(); len(got) != 2 || got[0] != 0 || got[1] != 2 {
		t.Fatalf("RuleColumns after reorder = %v, want [0 2]", got)
	}
	if !whereCanonicalEqual(kb.ColumnRule(0), grace) {
		t.Fatalf("rule 0 after reorder = %s, want the assignees rule", kb.ColumnRule(0).Canonical())
	}
	if !whereCanonicalEqual(kb.ColumnRule(2), badgeIsOneOf("P1")) {
		t.Fatalf("rule 2 after reorder = %s, want the badge rule", kb.ColumnRule(2).Canonical())
	}
	if !kb.Query().Equal(before) {
		t.Fatalf("query after reorder = %+v, want %+v", kb.Query(), before)
	}
	if filterPubs != 1 || queryPubs != 0 {
		t.Fatalf("pubs after reorder = %d/%d, want 1/0", filterPubs, queryPubs)
	}
	// Still only c (P1 and Grace).
	if got := shownTiles(kb, "todo"); got != 0 {
		t.Fatalf("todo tiles after reorder = %d, want 0", got)
	}
	if got := shownTiles(kb, "doing"); got != 1 {
		t.Fatalf("doing tiles after reorder = %d, want 1", got)
	}

	// Shrink: the assignees rule is dropped, the badge rule moves to 1.
	kb.SetFilterFields([]KanbanFilterField{f[1], f[0]})
	if got := kb.RuleColumns(); len(got) != 1 || got[0] != 1 {
		t.Fatalf("RuleColumns after shrink = %v, want [1]", got)
	}
	want := TreeQuery{Where: badgeIsOneOf("P1")}
	if !kb.Query().Equal(want) {
		t.Fatalf("query after shrink = %+v, want %+v", kb.Query(), want)
	}
	if filterPubs != 2 || queryPubs != 1 {
		t.Fatalf("pubs after shrink = %d/%d, want 2/1", filterPubs, queryPubs)
	}
	// P1 alone: a in todo, c in doing.
	if got := shownTiles(kb, "todo"); got != 1 {
		t.Fatalf("todo tiles after shrink = %d, want 1", got)
	}
	if got := shownTiles(kb, "doing"); got != 1 {
		t.Fatalf("doing tiles after shrink = %d, want 1", got)
	}

	// Shrink past every ruled field: no rule survives, every card shows.
	kb.SetFilterFields([]KanbanFilterField{f[1]})
	if got := kb.RuleColumns(); len(got) != 0 {
		t.Fatalf("RuleColumns after dropping every ruled field = %v, want none", got)
	}
	if got := shownTiles(kb, "todo"); got != 2 {
		t.Fatalf("todo tiles with no rules = %d, want 2", got)
	}
}
