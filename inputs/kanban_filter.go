package inputs

import (
	"fmt"
	"sort"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/data"
	"time"

	"github.com/ricochet2200/glimmer/predicate"
)

// KanbanFilterField is one thing a board's cards may be filtered on. A board
// has no columns in the Tree sense — these fields are the filter vocabulary
// the host declares, and they need not appear on a card at all.
//
// **invariant:** Ref is stable: it is what a rule names and what a saved
// filter stores. A field's index in the host's list is the "column" index
// the filter interfaces speak of.
type KanbanFilterField struct {
	// Ref is what a rule names; stable, it is what a saved filter stores.
	Ref string
	// Title is what the chip bar shows.
	Title string
	// Kind is text, number, choice, date or flag (FilterKindAuto reads as text).
	Kind FilterKind
	// Options is the value list for a choice field; nil means free text.
	Options []ComboOption
}

// Compile-time proofs: a board drives the chip bar, the rule editor and the
// saved-filter picker through the same interfaces as a Tree.
var (
	_ FilterTarget    = (*Kanban)(nil)
	_ RuleTarget      = (*Kanban)(nil)
	_ savedQueryHost  = (*Kanban)(nil)
	_ savedFilterHost = (*Kanban)(nil)
)

// SetFilterFields replaces the filter vocabulary: one entry per thing a
// person's rules may name. Refs are unique — a duplicate keeps the first,
// and an empty ref is dropped. A field's index in this list is the "column"
// index the filter interfaces speak of.
//
// Rules follow their field across the change: a rule whose field's ref is
// still listed moves to that field's new index, and a rule whose field is
// gone is dropped. When that moves or drops a rule, the board refreshes and
// publishes as for any filter change.
func (kb *Kanban) SetFilterFields(fields []KanbanFilterField) {
	cp := make([]KanbanFilterField, 0, len(fields))
	seen := map[string]bool{}
	for _, f := range fields {
		if f.Ref == "" || seen[f.Ref] {
			continue
		}
		seen[f.Ref] = true
		f.Options = append([]ComboOption(nil), f.Options...)
		cp = append(cp, f)
	}
	rekeyed := kb.rekeyRules(cp)
	kb.filterFields = cp
	if len(cp) > 0 {
		kb.ensureFilterBar()
	}
	if rekeyed {
		kb.afterFilterMutation()
	}
	if kb.filterBar != nil {
		kb.filterBar.rebuild()
	}
	kb.syncBand()
	kb.Repaint()
}

// rekeyRules moves each rule from its field's index in the current
// vocabulary to that field's index in next, matching fields by Ref, and
// drops a rule whose field next no longer lists (or whose index is already
// past the end). It reports whether any rule moved or was dropped; the
// caller then refreshes every reader of the rules.
func (kb *Kanban) rekeyRules(next []KanbanFilterField) bool {
	if len(kb.rules) == 0 {
		return false
	}
	at := make(map[string]int, len(next))
	for i, f := range next {
		at[f.Ref] = i
	}
	out := make(map[int]predicate.Node, len(kb.rules))
	changed := false
	for col, n := range kb.rules {
		if col < 0 || col >= len(kb.filterFields) {
			changed = true
			continue
		}
		ni, ok := at[kb.filterFields[col].Ref]
		if !ok {
			changed = true
			continue
		}
		if ni != col {
			changed = true
		}
		out[ni] = n
	}
	if changed {
		kb.rules = out
	}
	return changed
}

// FilterFields returns a copy of the filter vocabulary in host order.
// Mutating the result does not affect the board.
func (kb *Kanban) FilterFields() []KanbanFilterField {
	out := make([]KanbanFilterField, len(kb.filterFields))
	for i, f := range kb.filterFields {
		out[i] = f
		out[i].Options = append([]ComboOption(nil), f.Options...)
	}
	return out
}

// SetFilterFieldOptions replaces the value list of the choice field naming
// ref, for a host whose value lists arrive later. An unknown ref is a no-op.
func (kb *Kanban) SetFilterFieldOptions(ref string, opts []ComboOption) {
	for i := range kb.filterFields {
		if kb.filterFields[i].Ref != ref {
			continue
		}
		kb.filterFields[i].Options = append([]ComboOption(nil), opts...)
		if kb.filterBar != nil {
			kb.filterBar.rebuild()
		}
		kb.Repaint()
		return
	}
}

// filterFieldIndex reports the field index of the field naming ref, or -1.
func (kb *Kanban) filterFieldIndex(ref string) int {
	for i := range kb.filterFields {
		if kb.filterFields[i].Ref == ref {
			return i
		}
	}
	return -1
}

// filterFieldIndexOK is filterFieldIndex as a resolve function for the
// shared rule helpers.
func (kb *Kanban) filterFieldIndexOK(ref string) (int, bool) {
	if i := kb.filterFieldIndex(ref); i >= 0 {
		return i, true
	}
	return 0, false
}

// FilterEnabled reports whether the board currently exposes filtering: true
// exactly while it has filter fields. The bar hides itself otherwise, so a
// board without fields shows no "Add filter" affordance (no dead control).
func (kb *Kanban) FilterEnabled() bool { return kb != nil && len(kb.filterFields) > 0 }

// FilterableColumns lists the fields a FilterBar offers for new filters, in
// field order: every field, by index and title.
func (kb *Kanban) FilterableColumns() []FilterColumn {
	if kb == nil {
		return nil
	}
	out := make([]FilterColumn, 0, len(kb.filterFields))
	for i, f := range kb.filterFields {
		title := f.Title
		if title == "" {
			title = f.Ref
		}
		out = append(out, FilterColumn{Index: i, Title: title})
	}
	return out
}

// ColumnFilters returns the rules that lower to a flat filter through
// nodeToColumnFilter (a copy, safe to retain). Nested rules read back
// through ColumnRule and RuleColumns instead.
func (kb *Kanban) ColumnFilters() map[int]ColumnFilter {
	out := map[int]ColumnFilter{}
	if kb == nil {
		return out
	}
	for col, n := range kb.rules {
		if nodeEmpty(n) {
			continue
		}
		if f, ok := nodeToColumnFilter(n); ok {
			out[col] = f.clone()
		}
	}
	return out
}

// SubscribeFilterChanged registers fn for changes to the rules or the
// logic, firing once per change with a copy of the flat filter set — and
// not when nothing changed.
func (kb *Kanban) SubscribeFilterChanged(fn func(map[int]ColumnFilter)) func() {
	return kb.filterPub.Subscribe(fn)
}

// SetColumnFilter installs (or, with an empty Value, removes) the filter
// for the field at col, storing filterToNode(ref, f) as its rule.
func (kb *Kanban) SetColumnFilter(col int, f ColumnFilter) {
	if kb == nil || col < 0 || col >= len(kb.filterFields) {
		return
	}
	if f.empty() {
		kb.ClearColumnFilter(col)
		return
	}
	kb.SetColumnRule(col, filterToNode(kb.filterFields[col].Ref, f))
}

// ClearColumnFilter removes any rule on the field at col.
func (kb *Kanban) ClearColumnFilter(col int) {
	kb.ClearColumnRule(col)
}

// ColumnFilterOptions returns the field's value set (nil → free text), used
// for the value field and to resolve a stored machine value to its label.
func (kb *Kanban) ColumnFilterOptions(col int) []ComboOption {
	if kb == nil || col < 0 || col >= len(kb.filterFields) {
		return nil
	}
	return append([]ComboOption(nil), kb.filterFields[col].Options...)
}

// ColumnFilterKind classifies the field at col (text/number/choice/date/
// flag) so the editor offers only the operators that make sense for it.
// FilterKindAuto reads as text.
func (kb *Kanban) ColumnFilterKind(col int) FilterKind {
	if kb == nil || col < 0 || col >= len(kb.filterFields) {
		return FilterKindText
	}
	if k := kb.filterFields[col].Kind; k != FilterKindAuto {
		return k
	}
	return FilterKindText
}

// FilterLogicOf reads how multiple rules combine (And/Or).
func (kb *Kanban) FilterLogicOf() FilterLogic { return kb.filterLogic }

// SetFilterLogic switches how multiple rules combine and re-applies.
func (kb *Kanban) SetFilterLogic(logic FilterLogic) {
	if kb == nil || kb.filterLogic == logic {
		return
	}
	kb.filterLogic = logic
	kb.afterFilterMutation()
}

// ColumnRule returns the authoritative predicate for the field at col.
func (kb *Kanban) ColumnRule(col int) predicate.Node {
	if kb == nil || col < 0 || col >= len(kb.filterFields) {
		return predicate.Node{}
	}
	if n, ok := kb.rules[col]; ok {
		return n
	}
	return predicate.Node{}
}

// SetColumnRule installs the authoritative predicate for the field at col.
// Redundant same-operator nesting normalizes away; a blank or incomplete
// node clears the field instead.
func (kb *Kanban) SetColumnRule(col int, n predicate.Node) {
	if kb == nil || col < 0 || col >= len(kb.filterFields) {
		return
	}
	n, ok := storableRule(n)
	if !ok {
		kb.ClearColumnRule(col)
		return
	}
	if old, ok := kb.rules[col]; ok && whereCanonicalEqual(old, n) {
		return
	}
	if kb.rules == nil {
		kb.rules = map[int]predicate.Node{}
	}
	kb.rules[col] = n
	kb.afterFilterMutation()
}

// ClearColumnRule removes any rule on the field at col.
func (kb *Kanban) ClearColumnRule(col int) {
	if kb == nil {
		return
	}
	if _, ok := kb.rules[col]; !ok {
		return
	}
	delete(kb.rules, col)
	kb.afterFilterMutation()
}

// ColumnSchema derives the ref provider for the field at col.
func (kb *Kanban) ColumnSchema(col int) predicate.Schema {
	if kb == nil || col < 0 || col >= len(kb.filterFields) {
		return predicate.SliceSchema{}
	}
	return predicate.SliceSchema{kb.kanbanFilterField(col)}
}

// FilterSchema derives the add-mode ref provider: one field per filter
// field, so the leaf's field picker chooses the field and Apply routes the
// rule to it. There are no row-state fields on a board.
func (kb *Kanban) FilterSchema() predicate.Schema {
	if kb == nil {
		return predicate.SliceSchema{}
	}
	fields := make([]predicate.Field, 0, len(kb.filterFields))
	for i := range kb.filterFields {
		fields = append(fields, kb.kanbanFilterField(i))
	}
	return predicate.SliceSchema(fields)
}

// kanbanFilterField builds one field's schema entry: kind- and
// option-aware like the Tree's, so the picker and the value editors agree
// on what the field offers.
func (kb *Kanban) kanbanFilterField(i int) predicate.Field {
	f := kb.filterFields[i]
	label := f.Title
	if label == "" {
		label = f.Ref
	}
	var opts []predicate.Option
	for _, o := range f.Options {
		opts = append(opts, predicate.Option{Value: o.Value, Label: o.Label})
	}
	return predicate.Field{Ref: f.Ref, Label: label, Kind: kanbanPredicateKind(f.Kind), Options: opts}
}

// kanbanPredicateKind maps a filter kind to its predicate family.
// FilterKindAuto reads as text.
func kanbanPredicateKind(k FilterKind) predicate.Kind {
	switch k {
	case FilterKindNumber:
		return predicate.KindNumber
	case FilterKindEnum:
		return predicate.KindChoice
	case FilterKindDate:
		return predicate.KindDate
	case FilterKindFlag:
		return predicate.KindFlag
	default:
		return predicate.KindText
	}
}

// ResolveRuleColumn routes an add-mode rule to its field: the first leaf
// in document order whose ref is a filter field.
func (kb *Kanban) ResolveRuleColumn(n predicate.Node) (int, bool) {
	return resolveRuleColumnRef(n, kb.filterFieldIndexOK)
}

// PushdownStatus is always true: a board never filters part of its cards —
// a bound filtering source applies the whole query itself, and otherwise
// the board filters the complete set it holds in memory.
func (kb *Kanban) PushdownStatus(col int) bool { return true }

// RuleColumns lists every field holding a rule, sorted. Drives chip
// rebuilds so nested rules — invisible to ColumnFilters — still read back
// on the bar.
func (kb *Kanban) RuleColumns() []int {
	if kb == nil {
		return nil
	}
	out := make([]int, 0, len(kb.rules))
	for col, n := range kb.rules {
		if !nodeEmpty(n) {
			out = append(out, col)
		}
	}
	sort.Ints(out)
	return out
}

// Query joins the rules under AND or OR the way Tree.Query does, with no
// sort: a board has no sort.
func (kb *Kanban) Query() TreeQuery {
	if kb == nil {
		return TreeQuery{}
	}
	return TreeQuery{Where: joinRuleColumns(kb.RuleColumns(), kb.ColumnRule, kb.filterLogic)}
}

// SubscribeQueryChanged registers fn to fire after any change to Query —
// from the chip bar, the rule editor, SetFilterLogic or SetQuery — once per
// change, and not when nothing changed. It uses the board's existing
// pub/sub, never a callback field.
func (kb *Kanban) SubscribeQueryChanged(fn func(TreeQuery)) func() {
	return kb.queryPub.Subscribe(fn)
}

// publishKanbanQueryChangedIfNeeded publishes the current Query when it
// differs from the last published value.
func (kb *Kanban) publishKanbanQueryChangedIfNeeded() {
	if kb == nil {
		return
	}
	cur := kb.Query()
	if cur.Equal(kb.lastQuery) {
		return
	}
	kb.lastQuery = cur
	kb.queryPub.Publish(cur)
}

// SetQuery replaces the whole rule set in one atomic step. It validates
// first and applies nothing on error: an unknown ref, a child naming two
// fields, a state ref (a board has no row state) and a sort (a board has
// no sort) all error.
func (kb *Kanban) SetQuery(q TreeQuery) error {
	if kb == nil {
		return fmt.Errorf("board query: nil board")
	}
	if q.Sort.Dir != SortNone {
		return fmt.Errorf("board query: a board has no sort")
	}
	emptyWhere := nodeEmpty(q.Where)
	split, err := splitQueryWhere(q.Where, kb.filterFieldIndexOK)
	if err != nil {
		return err
	}
	if len(split.free) > 0 {
		return fmt.Errorf("board query: a board has no row state")
	}
	wantLogic := kb.filterLogic
	if split.rooted {
		wantLogic = split.logic
	}
	// Join multiple children on one field under the root operator.
	wantRules := joinFieldGroups(split.groups, wantLogic)
	if emptyWhere {
		wantLogic = kb.filterLogic
	}
	return kb.applyKanbanQuery(wantRules, wantLogic)
}

// applyKanbanQuery swaps in wantRules and wantLogic, publishing once — and
// only when the query actually changed. Callers validate first; it never
// fails. A single rule keeps the current logic: with one rule the logic
// filters nothing differently.
func (kb *Kanban) applyKanbanQuery(wantRules map[int]predicate.Node, wantLogic FilterLogic) error {
	oldQ := kb.Query()
	if len(wantRules) <= 1 {
		wantLogic = kb.filterLogic
	}
	wantWhere := joinWantRules(wantRules, wantLogic)
	if kb.filterLogic == wantLogic && whereCanonicalEqual(oldQ.Where, wantWhere) {
		return nil
	}
	kb.filterLogic = wantLogic
	kb.rules = map[int]predicate.Node{}
	for col, n := range wantRules {
		if n, ok := storableRule(n); ok {
			kb.rules[col] = n
		}
	}
	kb.afterFilterMutation()
	return nil
}

// afterFilterMutation refreshes every downstream reader of the rules: the
// compiled programs, the bound filtering source, the lanes, the selection
// and both publishers. Mutators call it only when the rules or the logic
// actually changed.
func (kb *Kanban) afterFilterMutation() {
	kb.recompileKanbanRules()
	kb.syncFilterWhere()
	kb.reconcile()
	kb.clearFilteredSelection()
	kb.filterPub.Publish(kb.ColumnFilters())
	kb.publishKanbanQueryChangedIfNeeded()
	kb.Repaint()
}

// recompileKanbanRules rebuilds the per-field predicate programs from the
// authoritative rules. A rule that fails to compile keeps a nil entry and
// its field denies (fail closed).
func (kb *Kanban) recompileKanbanRules() {
	compiled := map[int]*predicate.Program{}
	for _, col := range kb.RuleColumns() {
		n := kb.ColumnRule(col)
		if nodeEmpty(n) {
			continue
		}
		if p, err := predicate.CompileIn(n, time.Local); err == nil {
			compiled[col] = p
		}
	}
	kb.compiled = compiled
}

// cardShown reports whether card c is shown: always true while a bound
// filtering source applies the query itself, else whether it passes the
// rules. This is the one "is this card filtered out" check the reconcile
// consults.
func (kb *Kanban) cardShown(c KanbanCard) bool {
	if kb == nil {
		return true
	}
	if _, ok := kb.source.(KanbanFilteringSource); ok {
		return true
	}
	return kb.cardPasses(c)
}

// visibleColumnCards is ColumnCards minus the filtered-out cards: a
// filtered-out card is in no lane and is not counted in a lane's header,
// and stays in Cards().
func (kb *Kanban) visibleColumnCards(col data.Key) []KanbanCard {
	cards := kb.ColumnCards(col)
	if _, ok := kb.source.(KanbanFilteringSource); ok {
		return cards
	}
	if len(kb.RuleColumns()) == 0 {
		return cards
	}
	out := make([]KanbanCard, 0, len(cards))
	for _, c := range cards {
		if kb.cardPasses(c) {
			out = append(out, c)
		}
	}
	return out
}

// cardPasses reports whether card satisfies the rules under the current
// FilterLogic. With no rules every card passes.
func (kb *Kanban) cardPasses(card KanbanCard) bool {
	cols := kb.RuleColumns()
	if len(cols) == 0 {
		return true
	}
	views := kb.cardViews(card)
	if kb.filterLogic == FilterLogicOr {
		for _, col := range cols {
			if kb.programMatchesCard(kb.compiled[col], views) {
				return true
			}
		}
		return false
	}
	for _, col := range cols {
		if !kb.programMatchesCard(kb.compiled[col], views) {
			return false
		}
	}
	return true
}

// programMatchesCard reports whether p holds for any list-entry view of the
// card. Scalar-only cards have exactly one view.
func (kb *Kanban) programMatchesCard(p *predicate.Program, views []predicate.Resolver) bool {
	if p == nil {
		return false
	}
	for _, v := range views {
		if p.Match(v) {
			return true
		}
	}
	return false
}

// cardViews builds one resolver per combination of the card's list entries:
// labels and assignees read per entry, so the two lists match when any
// entry matches. Any other ref reads the card's scalar slot; any ref beyond
// those is absent.
func (kb *Kanban) cardViews(card KanbanCard) []predicate.Resolver {
	ls := card.Labels
	if len(ls) == 0 {
		ls = []string{""}
	}
	as := card.Assignees
	if len(as) == 0 {
		as = []string{""}
	}
	views := make([]predicate.Resolver, 0, len(ls)*len(as))
	emptyLabels := len(card.Labels) == 0
	emptyAssignees := len(card.Assignees) == 0
	for _, l := range ls {
		for _, a := range as {
			var lv, av any
			if !emptyLabels {
				lv = l
			}
			if !emptyAssignees {
				av = a
			}
			views = append(views, kanbanCardResolver(card, lv, av))
		}
	}
	return views
}

// kanbanCardResolver reads one card view by the refs the board's rules may
// name: title, badge, iconLabel, column, labels and assignees. labels and
// assignees carry one entry of the card's list (nil when the card holds
// none); any other ref is absent.
func kanbanCardResolver(card KanbanCard, label, assignee any) predicate.Resolver {
	return func(ref string) any {
		switch ref {
		case "title":
			return card.Title
		case "badge":
			return card.Badge
		case "iconLabel":
			return card.IconLabel
		case "column":
			return string(card.Column)
		case "labels":
			return label
		case "assignees":
			return assignee
		}
		return nil
	}
}

// clearFilteredSelection clears the selection when the selected card is
// filtered out. A card that stays shown keeps it.
func (kb *Kanban) clearFilteredSelection() {
	if kb.selected == "" {
		return
	}
	for _, c := range kb.cards {
		if c.Key == kb.selected && kb.cardShown(c) {
			return
		}
	}
	kb.selectCard("")
}

// syncFilterWhere hands the live query's Where to a bound
// KanbanFilteringSource — at bind (through Update) and on every query
// change — so the source applies it over every card it serves. Only when
// the delegated query actually changed, so a refresh never re-queries by
// itself. A source without the interface filters nothing here: the board
// filters the complete set it holds in memory instead.
func (kb *Kanban) syncFilterWhere() {
	if kb == nil {
		return
	}
	fs, ok := kb.source.(KanbanFilteringSource)
	if !ok {
		kb.whereSrc = nil
		kb.whereKey = ""
		return
	}
	key := EncodeTreeQuery(TreeQuery{Where: kb.Query().Where})
	if kb.whereSrc == kb.source && kb.whereKey == key {
		return
	}
	kb.whereSrc = kb.source
	kb.whereKey = key
	fs.SetWhere(kb.Query().Where)
}

// ensureFilterBar lazily builds the board's own chip FilterBar, bound to
// the board itself, in the band's leading slot. Deferred so boards that
// never filter pay for neither a bar nor its subscription.
func (kb *Kanban) ensureFilterBar() *FilterBar {
	if kb.filterBar == nil {
		kb.filterBar = NewFilterBar(kb.ID()+"-filterbar", kb)
		kb.lead.AddChild(kb.filterBar)
	}
	return kb.filterBar
}

// OpenSavedFilterMenu opens the saved-filter picker's menu. It is the
// exported equivalent of the picker's openMenu, exposed for testing and
// the widget-shots tooling. No-op when no store is installed.
func (kb *Kanban) OpenSavedFilterMenu() {
	if kb == nil {
		return
	}
	kb.ensureFilterBar().openSavedMenu()
}

// OpenSavedFilterSave opens the save popover for a new filter. It is the
// exported equivalent of the picker's save flow, exposed for testing and
// the widget-shots tooling. No-op when no store is installed.
func (kb *Kanban) OpenSavedFilterSave() {
	if kb == nil {
		return
	}
	kb.ensureFilterBar().openSavedSave()
}

// DrawSavedFilterOverlay paints the saved-filter picker's floating UI —
// the open menu, the save popover and its open "Visible to" dropdown, the
// delete confirmation. In a live app the popup layer paints these, so this
// method exists only for the dispatcher-less render paths (notably
// cmd/widget-shots) where an open-picker screenshot would otherwise miss
// them. Each Draw is a no-op while closed, so calling this unconditionally
// never double-paints.
func (kb *Kanban) DrawSavedFilterOverlay(s canvas.Surface) {
	if kb == nil || kb.filterBar == nil || kb.filterBar.savedPicker == nil {
		return
	}
	p := kb.filterBar.savedPicker
	if p.menu != nil {
		p.menu.DrawOverlay(s)
	}
	if p.savePop != nil {
		p.savePop.Draw(s)
		// The dropdown is stacked above the popover, so it paints after.
		if p.savePanel != nil && p.savePanel.visibleTo != nil {
			p.savePanel.visibleTo.DrawOverlay(s)
		}
	}
	if p.deletePop != nil {
		p.deletePop.Draw(s)
	}
}

// savedSession returns the board's saved-filter session, bound to the
// board. The edited-flag sync rides the same query publication every filter
// path already emits (afterFilterMutation publishes queryPub): one
// subscription keeps the snapshot current.
func (kb *Kanban) savedSession() *savedFilterSession {
	if kb.saved.host == nil {
		kb.saved.host = kb
		kb.queryPub.Subscribe(func(TreeQuery) { kb.saved.syncAfterQuery() })
	}
	return &kb.saved
}

// SetSavedFilters installs the host's storage for this board's named
// filters, listing them at once; nil removes it. On the first successful
// List the viewer's Default applies — whoever authored it — but only while
// the live query is still the empty (pristine) query, so an edited query is
// never replaced.
func (kb *Kanban) SetSavedFilters(store SavedFilterStore) {
	if kb == nil {
		return
	}
	kb.savedSession().install(store)
}

// HasSavedFilterStore reports whether a SavedFilterStore is installed.
// The picker exists only while this is true (and the bar is visible).
func (kb *Kanban) HasSavedFilterStore() bool {
	return kb != nil && kb.savedSession().hasStore()
}

// SavedFilters returns the cached saved filters in store order. The copy
// is safe to retain; mutating it does not affect the board.
func (kb *Kanban) SavedFilters() []SavedFilter {
	if kb == nil {
		return nil
	}
	return kb.savedSession().cached()
}

// SavedFilterAudiences returns the audiences from the last successful
// listing — who the viewer may share a filter with — in offer order. Empty
// means the host offers no sharing. The copy is safe to retain.
func (kb *Kanban) SavedFilterAudiences() []SavedFilterAudience {
	if kb == nil {
		return nil
	}
	return kb.savedSession().audienceList()
}

// ActiveSavedFilter returns the applied saved filter. False means none
// is active ("All cards").
func (kb *Kanban) ActiveSavedFilter() (SavedFilter, bool) {
	if kb == nil {
		return SavedFilter{}, false
	}
	return kb.savedSession().active()
}

// SavedFilterEdited is true when an active filter exists and the live
// query no longer equals it.
func (kb *Kanban) SavedFilterEdited() bool {
	if kb == nil {
		return false
	}
	return kb.savedSession().edited()
}

// SavedFilterError carries the last store or apply error for the picker;
// "" means none. A later success clears it.
func (kb *Kanban) SavedFilterError() string {
	if kb == nil {
		return ""
	}
	return kb.savedSession().loadError()
}

// SavedFilterBusy reports whether a Save, SetDefault or Delete is in
// flight. Never true after a call to a synchronous store returns.
func (kb *Kanban) SavedFilterBusy() bool {
	if kb == nil {
		return false
	}
	return kb.savedSession().isBusy()
}

// SubscribeSavedFilterChanged registers fn to fire after any change to
// the list, the audiences, the active filter, the edited flag or the busy
// flag. It uses the board's existing pub/sub, never a callback field.
func (kb *Kanban) SubscribeSavedFilterChanged(fn func(SavedFilterState)) func() {
	if kb == nil {
		return func() {}
	}
	return kb.savedSession().subscribe(fn)
}

// ApplySavedFilter replaces the query with the saved filter's, like a
// host restoring a named view. If SetQuery errors (a field the filter
// names is gone) the active filter does not change and the error is kept
// for the picker; nothing is applied half-way.
func (kb *Kanban) ApplySavedFilter(id string) error {
	if kb == nil {
		return fmt.Errorf("saved filter: nil board")
	}
	return kb.savedSession().apply(id)
}

// ClearSavedFilter clears the query and the active filter ("All cards").
// Never fails: clearing is the empty query.
func (kb *Kanban) ClearSavedFilter() {
	if kb == nil {
		return
	}
	kb.savedSession().clear()
}

// SaveNewFilter stores the live query under name, shared with audience
// ("" keeps it private to the viewer), and makes it active. makeDefault
// then makes it the viewer's default through the store's SetDefault, once
// the save succeeded. The name is required, trimmed and unique among the
// viewer's own filters, and audience must be "" or one the listing
// offered; violations return an error and call no store.
func (kb *Kanban) SaveNewFilter(name, audience string, makeDefault bool) error {
	if kb == nil {
		return fmt.Errorf("saved filter: nil board")
	}
	return kb.savedSession().saveNew(name, audience, makeDefault)
}

// EditSavedFilter renames the stored filter, re-shares it with audience
// ("" makes it private), or both, keeping its stored query; the filter
// becomes active on success. A read-only filter, an unknown id, a blank or
// taken name, or an audience the listing does not offer (other than the
// filter's current one) returns an error and calls no store.
func (kb *Kanban) EditSavedFilter(id, name, audience string, makeDefault bool) error {
	if kb == nil {
		return fmt.Errorf("saved filter: nil board")
	}
	return kb.savedSession().rename(id, name, audience, makeDefault)
}

// SetDefaultSavedFilter makes the listed filter with id the viewer's
// default for this board through the store's SetDefault; "" clears it. An
// unknown id returns an error and calls no store.
func (kb *Kanban) SetDefaultSavedFilter(id string) error {
	if kb == nil {
		return fmt.Errorf("saved filter: nil board")
	}
	return kb.savedSession().setDefault(id)
}

// DeleteSavedFilter removes the stored filter. Deleting the active one
// keeps the live query and clears the active filter. A read-only or
// unknown filter returns an error and calls no store.
func (kb *Kanban) DeleteSavedFilter(id string) error {
	if kb == nil {
		return fmt.Errorf("saved filter: nil board")
	}
	return kb.savedSession().remove(id)
}

// SaveActiveFilterChanges overwrites the active filter with the live
// query ("Save changes"), keeping its name and audience. Without an active
// filter, or with a read-only one, it errors and calls no store.
func (kb *Kanban) SaveActiveFilterChanges() error {
	if kb == nil {
		return fmt.Errorf("saved filter: nil board")
	}
	return kb.savedSession().saveActiveChanges()
}

// RevertActiveFilter restores the active filter's query, clearing the
// edited flag. It is ApplySavedFilter for the active id.
func (kb *Kanban) RevertActiveFilter() error {
	if kb == nil {
		return fmt.Errorf("saved filter: nil board")
	}
	return kb.savedSession().revertActive()
}
