package inputs

import (
	"sort"
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// FilterOp is the comparison a ColumnFilter applies to a cell's text.
// The text operators (Contains / Equals / StartsWith) are case-
// insensitive; the numeric operators (GreaterThan / LessThan) parse
// both the cell text and the filter value as float64 and skip any cell
// that doesn't parse as a number; the set operators (IsOneOf /
// IsNotOneOf) test case-insensitive membership of a list of values.
//
// Hosts persist EncodeTreeQuery text, not operator ordinals. New
// operators stay append-only so existing ordinals never shift.
type FilterOp int

const (
	FilterContains FilterOp = iota
	FilterEquals
	FilterStartsWith
	FilterGreaterThan
	FilterLessThan
	// FilterIsOneOf matches a cell equal to any member of ColumnFilter.Values.
	FilterIsOneOf
	// FilterIsNotOneOf matches a cell equal to no member of ColumnFilter.Values.
	FilterIsNotOneOf
	// FilterNotEquals matches a cell that differs from the filter value — the
	// complement of FilterEquals over the same comparison (trimmed, case-
	// insensitive), so a column always offers "is" and "is not" together.
	FilterNotEquals
)

// IsSet reports whether op compares against a list of values
// (ColumnFilter.Values) rather than a single one (ColumnFilter.Value). It is
// the discriminator for which field of a ColumnFilter carries its operand —
// the filter UI, the in-memory predicate, and a host translating the filter
// into a source query all branch on it.
func (op FilterOp) IsSet() bool {
	return op == FilterIsOneOf || op == FilterIsNotOneOf
}

// filterOpLabels are the human-readable operator names shown in the
// filter popover's operator picker. Indexed by FilterOp.
var filterOpLabels = []string{
	FilterContains:    "Contains",
	FilterEquals:      "Equals",
	FilterStartsWith:  "Starts with",
	FilterGreaterThan: "Greater than",
	FilterLessThan:    "Less than",
	FilterIsOneOf:     "Is one of",
	FilterIsNotOneOf:  "Is not one of",
	FilterNotEquals:   "Not equals",
}

// FilterOpLabel returns op's human-readable name, as the filter UI's operator
// picker shows it. An unknown ordinal (a host that persisted an operator this
// build doesn't have) reads as "Equals" rather than an empty control.
func FilterOpLabel(op FilterOp) string {
	if int(op) < 0 || int(op) >= len(filterOpLabels) || filterOpLabels[op] == "" {
		return filterOpLabels[FilterEquals]
	}
	return filterOpLabels[op]
}

// FilterKind classifies a column for filtering: which operators its filter
// offers and whether its value is picked from a list or typed. Auto (the zero
// value) lets the Tree derive it — a date CellType is Date, a flag CellType
// is Flag, a numeric CellType is Number, a column with a known value set
// (ColumnFilterOptions) is Enum, otherwise Text. A host sets it explicitly
// to force a kind on a column whose cells aren't the built-in widget.
type FilterKind int

const (
	// FilterKindAuto derives the kind from CellType/ValueKind + the column's value set.
	FilterKindAuto FilterKind = iota
	// FilterKindText offers contains / equals / starts-with over a free-text
	// value, plus is-one-of / is-not-one-of over a list of them.
	FilterKindText
	// FilterKindNumber offers equals / greater-than / less-than over a typed
	// numeric value (no value dropdown, even when distinct values exist).
	FilterKindNumber
	// FilterKindEnum offers equals, is-one-of, and is-not-one-of, with the
	// value(s) picked from the column's option list (an enum, a relation, or
	// distinct loaded values).
	FilterKindEnum
	// FilterKindDate offers equals / greater-than / less-than over a typed
	// date value. The RuleEditor renders the before/after vocabulary over
	// the same leaves; the flat FilterOp set reuses greater/less-than so a
	// single-leaf date rule still lowers for push-down.
	FilterKindDate
	// FilterKindFlag offers equals over a true/false value; presence reads
	// through is-set / is-not-set leaves, which carry no operand. Appended,
	// never inserted: existing kind ordinals are stable.
	FilterKindFlag
)

// FilterOpsFor returns the operators a kind offers, in display order. Greater/
// less-than are numeric-only; contains/starts-with are text-only; equals and
// not-equals are always available. Every filter front-end derives its operator
// set from this — the funnel, the chip bar, and a design-time authoring surface
// in a consumer — so a column never offers a nonsensical operator ("greater
// than" on a string, "contains" on a number) and the vocabularies can't drift.
//
// The set operators (is one of / is not one of) go to the categorical kinds —
// an enum picks its list from the column's options, free text types it. A
// number column is left out on purpose: its members would compare as text, so
// "1.0" would miss a cell reading "1".
func FilterOpsFor(kind FilterKind) []FilterOp {
	switch kind {
	case FilterKindNumber:
		return []FilterOp{FilterEquals, FilterNotEquals, FilterGreaterThan, FilterLessThan}
	case FilterKindEnum:
		return []FilterOp{FilterEquals, FilterNotEquals, FilterIsOneOf, FilterIsNotOneOf}
	case FilterKindDate:
		return []FilterOp{FilterEquals, FilterNotEquals, FilterGreaterThan, FilterLessThan}
	case FilterKindFlag:
		return []FilterOp{FilterEquals, FilterNotEquals}
	default: // text
		return []FilterOp{FilterContains, FilterEquals, FilterNotEquals, FilterStartsWith, FilterIsOneOf, FilterIsNotOneOf}
	}
}

// isNumericCellType reports whether a CellType names the built-in number cell.
// Kept tiny and explicit (rather than sniffing cell values); a host that uses a
// different numeric cell sets TreeColumn.FilterKind = FilterKindNumber instead.
func isNumericCellType(cellType string) bool {
	switch cellType {
	case "NumberInput", "number":
		return true
	}
	return false
}

// isDateCellType reports whether a CellType names a date cell. Explicit like
// isNumericCellType; any other date widget forces FilterKindDate instead.
func isDateCellType(cellType string) bool {
	switch cellType {
	case "DateInput", "date", "Date", "Calendar":
		return true
	}
	return false
}

// isFlagCellType reports whether a CellType names a boolean cell. Explicit
// like isNumericCellType; any other toggle forces FilterKindFlag instead.
func isFlagCellType(cellType string) bool {
	switch cellType {
	case "Checkbox", "CheckBox", "Switch", "Flag", "Toggle", "checkbox", "switch", "flag":
		return true
	}
	return false
}

// ColumnFilterable reports whether column col offers a filter: the Tree's
// ShowFilter is on, col is in range, and the column is not marked NoFilter (a
// column whose value a fixed query filter already pins). It is the single gate
// the funnel badge and FilterableColumns (and through it the FilterBar) consult
// so a suppressed column never surfaces a filter affordance anywhere.
func (tt *Tree) ColumnFilterable(col int) bool {
	if !tt.ShowFilter || col < 0 || col >= len(tt.columns) {
		return false
	}
	return !tt.columns[col].NoFilter
}

// SetColumnNoFilter marks column col's filter affordance suppressed (or not),
// the runtime setter a data binding calls for a column pinned by a fixed
// (constant) filter. Out-of-range col is a no-op.
func (tt *Tree) SetColumnNoFilter(col int, v bool) {
	if col < 0 || col >= len(tt.columns) {
		return
	}
	tt.columns[col].NoFilter = v
	tt.staleColumnWidths()
	tt.RepaintSelf()
}

// ColumnFilterKind reports how column col should be filtered: its explicit
// TreeColumn.FilterKind when set, else derived — ValueKind date/bool or a date
// /flag CellType wins, then a numeric CellType → Number, a known value set →
// Enum, otherwise Text. Drives which operators the filter UI offers and
// whether its value is a dropdown or free text.
func (tt *Tree) ColumnFilterKind(col int) FilterKind {
	if col >= 0 && col < len(tt.columns) {
		if k := tt.columns[col].FilterKind; k != FilterKindAuto {
			return k
		}
		if tt.columns[col].ValueKind == "date" || isDateCellType(tt.columns[col].CellType) {
			return FilterKindDate
		}
		if tt.columns[col].ValueKind == "bool" || isFlagCellType(tt.columns[col].CellType) {
			return FilterKindFlag
		}
		if isNumericCellType(tt.columns[col].CellType) {
			return FilterKindNumber
		}
	}
	if len(tt.ColumnFilterOptions(col)) > 0 {
		return FilterKindEnum
	}
	return FilterKindText
}

// ColumnFilter is one column's active filter: an operator plus the operand to
// compare each cell against. It is pure data — Tree keeps a
// map[int]ColumnFilter (column index → filter) and re-flattens its
// visible rows whenever the set changes.
//
// Which operand field carries the filter follows from the operator: a set
// operator (FilterOp.IsSet — is one of / is not one of) reads Values and
// ignores Value; every other operator reads Value and ignores Values. A filter
// whose operand is empty is not a filter — SetColumnFilter drops it rather
// than blanking the table on a half-built predicate.
type ColumnFilter struct {
	Op     FilterOp
	Value  string
	Values []string
}

// empty reports whether the filter carries no operand for its operator, the
// "not a filter" state SetColumnFilter treats as a clear.
func (f ColumnFilter) empty() bool {
	if f.Op.IsSet() {
		return len(f.Values) == 0
	}
	return strings.TrimSpace(f.Value) == ""
}

// clone returns a filter that shares no memory with f, so a filter handed
// across the Tree boundary (in or out) can't be mutated through its Values
// slice afterwards. A nil Values stays nil — an absent set and an empty one
// read the same to matches, but a caller comparing filters shouldn't see one
// turn into the other on a round trip.
func (f ColumnFilter) clone() ColumnFilter {
	if f.Values != nil {
		// make+copy rather than append(nil, ...): appending nothing to a nil
		// slice yields nil, which would turn a caller's empty-but-present Values
		// into an absent one.
		vals := make([]string, len(f.Values))
		copy(vals, f.Values)
		f.Values = vals
	}
	return f
}

// FilterLogic controls how multiple active column filters combine when
// passesFilters evaluates a row.
type FilterLogic int

const (
	// FilterLogicAnd requires every active in-memory column filter to match. Default.
	FilterLogicAnd FilterLogic = iota
	// FilterLogicOr requires at least one active in-memory column filter to match.
	FilterLogicOr
)

// matches reports whether cell satisfies the filter. An empty operand
// matches everything (a half-typed filter shouldn't blank the
// grid); numeric operators against a non-numeric cell or value never
// match.
func (f ColumnFilter) matches(cell string) bool {
	if f.Op.IsSet() {
		if len(f.Values) == 0 {
			return true
		}
		return f.inValues(cell) == (f.Op == FilterIsOneOf)
	}
	if f.Value == "" {
		return true
	}
	switch f.Op {
	case FilterEquals:
		return strings.EqualFold(strings.TrimSpace(cell), strings.TrimSpace(f.Value))
	case FilterNotEquals:
		return !strings.EqualFold(strings.TrimSpace(cell), strings.TrimSpace(f.Value))
	case FilterStartsWith:
		return strings.HasPrefix(
			strings.ToLower(strings.TrimSpace(cell)),
			strings.ToLower(strings.TrimSpace(f.Value)))
	case FilterGreaterThan, FilterLessThan:
		cv, cerr := strconv.ParseFloat(strings.TrimSpace(cell), 64)
		fv, ferr := strconv.ParseFloat(strings.TrimSpace(f.Value), 64)
		if cerr != nil || ferr != nil {
			return false
		}
		if f.Op == FilterGreaterThan {
			return cv > fv
		}
		return cv < fv
	default: // FilterContains
		return strings.Contains(strings.ToLower(strings.TrimSpace(cell)), strings.ToLower(strings.TrimSpace(f.Value)))
	}
}

// inValues reports whether cell equals any member of Values, comparing the way
// FilterEquals does (trimmed, case-insensitive) so "is one of" is exactly
// "equals any of". Both set operators are derived from it, which keeps them
// each other's complement over the same cell.
func (f ColumnFilter) inValues(cell string) bool {
	for _, v := range f.Values {
		if strings.EqualFold(strings.TrimSpace(cell), strings.TrimSpace(v)) {
			return true
		}
	}
	return false
}

// filterPopupWidth() is the fixed pixel width of the column-filter popup.
const filterPopupWidthMult = 55

// loadedFilterValueCap is the most distinct values an unbound table's funnel
// lists from its loaded rows before falling back to a free-text field. The
// dropdown is type-to-filter, so a couple hundred searchable values stays
// usable; beyond that a picker is the wrong affordance.
const loadedFilterValueCap = 200

// columnFilterPopup is the per-column funnel front-end: a small panel — the
// shared type-aware [filterEditor] plus Clear / Apply and an optional AND/OR
// toggle — that a host mounts below a column's funnel icon. It drives the
// host's filter engine through the [FilterTarget] interface, so it is
// widget-agnostic: the Tree mounts it today and a separate Spreadsheet widget
// (also a FilterTarget) can mount the same popup. The host owns only mounting,
// positioning, and the onClose callback.
//
// **invariant:** the popup paints at its natural stacked height — Layout
// ignores a shorter rect (a squashed VerticalLayout would crush the editor's
// fields below their legible height, and a shrunk TextInput still paints its
// full-height box, overlapping its neighbour). It carries no paper chrome of
// its own: it is hosted in a [Popover] on the popup layer (see
// Tree.openFilterPopup), so the Popover paints the surface / border / shadow
// and the editor floats above the table instead of clipping against it.
type columnFilterPopup struct {
	*core.BaseWidget
	target  FilterTarget
	col     int
	onClose func()
	editor  *RuleEditor
}

// Layout self-sizes the popup vertically: this is a fixed editor panel, so it
// honours the natural height of the editor + buttons stack regardless of the
// height a caller (or the hosting Popover) passes. See the type invariant.
func (p *columnFilterPopup) Layout(r render.Rect) {
	r.H = p.Measure(render.Constraints{MaxW: r.W}).H
	p.BaseWidget.Layout(r)
}

// newColumnFilterPopup builds the funnel popup for col over target, pre-filled
// from any rule already active on that column. onClose dismisses it (the host
// detaches the popup). The editor is a Panel-density RuleEditor over the
// column's schema, so the funnel grows instead of switching modes: one
// condition is the whole popover, the combinator appearing with the second.
// A nested rule that cannot push down carries a caption instead of failing
// silently.
func newColumnFilterPopup(id string, target FilterTarget, col int, onClose func()) *columnFilterPopup {
	tok := theme.Active().Tokens
	p := &columnFilterPopup{
		BaseWidget: core.NewBaseWidget(id),
		target:     target,
		col:        col,
		onClose:    onClose,
	}
	// No paper chrome here — the hosting Popover paints the surface, border, and
	// shadow. Keep only the interior padding so the editor + buttons don't touch
	// the paper edges.
	pad := tok.Space(theme.InsetUnitSm)
	p.SetStyle(&render.Style{Padding: render.Box{Left: pad, Top: pad, Right: pad, Bottom: pad}})
	p.SetLayout(layout.NewVerticalLayout(tok.Space(theme.GapUnitTight)))
	p.SetStretch(0, 0)

	if rt, ok := target.(RuleTarget); ok {
		seed := rt.ColumnRule(col)
		if seed.Op == "" {
			seed = blankLeafFor(rt.ColumnSchema(col))
		}
		p.editor = NewRuleEditor(p.ID()+"-editor", rt.ColumnSchema(col), seed)
		if !rt.PushdownStatus(col) {
			p.AddChild(pushdownCaption(p.ID() + "-pushdown"))
		}
	} else {
		// Unreachable with the in-repo targets (the funnel always wraps
		// a Tree): a blank editor that clears on apply.
		p.editor = NewRuleEditor(p.ID()+"-editor", nil, predicate.Node{})
	}

	// Commit actions ride a button group whose spacer pins both to the
	// trailing edge, like the bar panel: Clear reads Text, Apply carries
	// Filled emphasis. Both entries are actions — they fire and dismiss,
	// never select.
	btns := NewButtonGroup(p.ID()+"-btns", theme.ButtonText)
	btns.Gap = tok.Space(theme.GapUnitDefault)
	btns.AddSpacer()
	btns.AddActionButton(p.ID()+"-clear", "Clear", func() { p.clear() })
	applyBtn := btns.AddActionButton(p.ID()+"-apply", "Apply", func() { p.apply() })
	btns.SetButtonVariant(applyBtn, theme.ButtonFilled)
	btns.SetSize(theme.ButtonSizeSmall)

	// AND/OR choice — only when another column already has an active filter
	// (the logic is irrelevant with a single active filter). First in the
	// popup, above the editor it combines: it changes how all filters
	// combine, so it reads before the filter it joins, not after the
	// footer that commits this one.
	otherActive := 0
	for k := range target.ColumnFilters() {
		if k != col {
			otherActive++
		}
	}
	if otherActive > 0 {
		combine := NewLabel(p.ID()+"-logic-caption", "Combine with other filters")
		combine.Typography = theme.UITextStyleCaption
		combine.TextColor = theme.TokenColor(theme.ColorOnSurfaceVariant)
		p.AddChild(combine)
		p.AddChild(p.buildLogicRow())
	}

	p.AddChild(p.editor)
	p.AddChild(NewSeparator(p.ID() + "-div"))
	p.AddChild(btns)
	return p
}

// buildLogicRow builds the AND/OR choice as one segmented ButtonGroup that
// switches how the target combines its active column filters. The group is
// the segmented selection control for the choice, so neither member reads
// as a second primary beside the footer's Apply: no ButtonFilled member, no
// per-button variant override.
func (p *columnFilterPopup) buildLogicRow() *ButtonGroup {
	group := NewSegmentedGroup(p.ID()+"-logic", "AND", "OR")
	group.SetSize(theme.ButtonSizeSmall)
	if p.target.FilterLogicOf() == FilterLogicOr {
		group.SetActive(1)
	} else {
		group.SetActive(0)
	}
	group.SubscribeChanged(func(idx int) {
		if idx == 1 {
			p.target.SetFilterLogic(FilterLogicOr)
		} else if idx == 0 {
			p.target.SetFilterLogic(FilterLogicAnd)
		}
	})
	return group
}

// apply commits the editor's rule as the column's filter and closes the
// popup. A blank or incomplete editor clears the filter.
func (p *columnFilterPopup) apply() {
	if rt, ok := p.target.(RuleTarget); ok {
		p.editor.CommitPendingText()
		rt.SetColumnRule(p.col, p.editor.Node())
	} else {
		p.target.ClearColumnFilter(p.col)
	}
	p.onClose()
}

// clear removes the column's filter and closes the popup.
func (p *columnFilterPopup) clear() {
	if rt, ok := p.target.(RuleTarget); ok {
		rt.ClearColumnRule(p.col)
	} else {
		p.target.ClearColumnFilter(p.col)
	}
	p.onClose()
}

// SetColumnFilter installs (or, with an empty Value, removes) the filter
// for col, then re-flattens the visible rows and notifies OnFilterChanged.
func (tt *Tree) SetColumnFilter(col int, f ColumnFilter) {
	if tt.filters == nil {
		tt.filters = map[int]ColumnFilter{}
		tt.staleColumnWidths()
	}
	if f.empty() {
		delete(tt.filters, col)
		tt.staleColumnWidths()
	} else {
		tt.filters[col] = f.clone()
		tt.staleColumnWidths()
	}
	tt.recompileRules()
	tt.applyFilters()
}

// ClearColumnFilter removes any filter on col and re-flattens.
func (tt *Tree) ClearColumnFilter(col int) {
	_, hasFlat := tt.filters[col]
	nestedRuleMu.RLock()
	_, hasNested := nestedRules[tt][col]
	nestedRuleMu.RUnlock()
	if !hasFlat && !hasNested {
		return
	}
	delete(tt.filters, col)
	tt.staleColumnWidths()
	nestedRuleMu.Lock()
	if m, ok := nestedRules[tt]; ok {
		delete(m, col)
	}
	nestedRuleMu.Unlock()
	tt.recompileRules()
	tt.applyFilters()
}

// SetCondRules installs the tree's declarative conditional-format rules:
// each rule paints matching cells with its Style before the CellStyleFor
// hook's per-cell override (first match wins per cell; the hook wins per
// slot over the rule). Operands are precompiled once here so paint pays no
// parsing per cell per frame; rules with an empty operand, an unknown
// operator, or an unparseable numeric threshold are dropped, never painted
// half-built. Nil clears. Repaints so the new formatting shows immediately.
func (tt *Tree) SetCondRules(rules []CondRule) {
	cp := make([]CondRule, len(rules))
	copy(cp, rules)
	tt.condRules = cp
	tt.condCompiled = compileCondRules(cp)
	tt.RepaintSelf()
}

// CondRules returns a copy of the active conditional-format rules, in
// evaluation order. Mutating the result does not affect the tree.
func (tt *Tree) CondRules() []CondRule {
	cp := make([]CondRule, len(tt.condRules))
	copy(cp, tt.condRules)
	return cp
}

// applyFilters re-flattens the visible rows with the current filter set,
// re-lays-out, fires OnFilterChanged + the change publisher with a copy of the
// set, and repaints.
func (tt *Tree) applyFilters() {
	tt.applyingFilters = true
	tt.refresh()
	tt.applyingFilters = false
	tt.Layout(tt.Bounds())
	cp := tt.ColumnFilters()
	tt.filterPub.Publish(cp)
	tt.publishQueryChangedIfNeeded()
	tt.Repaint()
}

// FilterEnabled reports whether this Tree currently exposes filtering — it is
// ShowFilter. A [FilterBar] bound to the Tree reads it to hide itself when
// filtering is off, so the host's auto-generated bar above a data-bound
// table shows no "Add filter" affordance until ShowFilter is turned on.
func (tt *Tree) FilterEnabled() bool { return tt.ShowFilter }

// ColumnFilters returns a copy of the active per-column filter set (column
// index → filter). The copy is deep — a set filter's Values slice is copied
// too — so the whole result is safe to retain; mutating it does not affect the
// Tree. A host data binding reads this to translate the funnel's predicate into
// a source filter. See SubscribeFilterChanged.
func (tt *Tree) ColumnFilters() map[int]ColumnFilter {
	cp := make(map[int]ColumnFilter, len(tt.filters))
	for k, v := range tt.filters {
		cp[k] = v.clone()
	}
	return cp
}

// SubscribeFilterChanged registers fn for column-filter changes (the funnel
// applying or clearing a predicate, or a bound source starting or stopping
// to apply a rule itself — see PushdownStatus) and returns an unsubscribe
// handle. The callback receives a copy of the current filter set. Filter
// UIs rebuild their chips and captions from it.
func (tt *Tree) SubscribeFilterChanged(fn func(map[int]ColumnFilter)) func() {
	return tt.filterPub.Subscribe(fn)
}

// passesFilters reports whether node n satisfies the active column rules
// under the current FilterLogic. Rules evaluate as compiled predicate
// programs over the node's display text and row state. Columns whose rule
// the bound source applies (syncSourceQuery delegated it) are skipped; for
// any other data rule a source-backed Tree is fetching the rest of the
// level, showing a loading row until it holds every row (see the
// bound-filter contract in tree_query.go).
// A Tree with no rules always returns true. Cells compare by their display
// text (cellDisplayText), so a field-keyed row filters on its Record
// value, not the empty positional fallback.
func (tt *Tree) passesFilters(n *TreeNode) bool {
	tt.filterEvals++
	cols := tt.RuleColumns()
	if len(cols) == 0 || n == nil {
		return true
	}
	resolve := tt.ruleResolver(n)
	hasInMemory := false
	for _, col := range cols {
		if tt.srcQuery.pushedCols[col] {
			continue
		}
		hasInMemory = true
		var matches bool
		if prog := tt.compiledRules[col]; prog != nil {
			matches = prog.Match(resolve)
		} else if f, ok := tt.filters[col]; ok {
			matches = f.matches(tt.cellDisplayText(n, col))
		} else {
			matches = false
		}
		if tt.filterLogic == FilterLogicOr {
			if matches {
				return true
			}
		} else {
			if !matches {
				return false
			}
		}
	}
	if !hasInMemory {
		return true // all filters handled server-side
	}
	return tt.filterLogic != FilterLogicOr // AND: all matched; OR: none matched
}

// SetFilterLogic switches how multiple active column filters combine and
// immediately re-flattens the visible rows. Fires SubscribeFilterChanged so
// a bound source can rebuild its query; call FilterLogicOf to read the logic
// alongside the filter map.
func (tt *Tree) SetFilterLogic(logic FilterLogic) {
	if tt.filterLogic == logic {
		return
	}
	tt.filterLogic = logic
	tt.applyFilters()
}

// FilterLogicOf returns the current filter logic (And or Or).
func (tt *Tree) FilterLogicOf() FilterLogic { return tt.filterLogic }

// distinctColumnValues returns up to limit distinct, non-empty values found in
// column col across every loaded row, sorted, as value==label options — the
// funnel dropdown source for an unbound table (filtered in memory by the
// displayed value). Returns nil when the column has no values or more than limit
// distinct ones (too many to enumerate — the funnel falls back to free text).
// Walks all loaded nodes, not the visible (post-filter) ones, so the option set
// doesn't shrink as the user filters. Source-backed rows contribute through
// the same walk: an in-memory slice holds complete data, so its options are
// as honest as a static tree's.
func (tt *Tree) distinctColumnValues(col, limit int) []ComboOption {
	if tt.root == nil && tt.source == nil {
		return nil
	}
	seen := make(map[string]bool)
	var values []string
	overflow := false
	consider := func(n *TreeNode) {
		if overflow || n.IsPlaceholder {
			return
		}
		if v := strings.TrimSpace(tt.cellDisplayText(n, col)); v != "" && !seen[v] {
			seen[v] = true
			values = append(values, v)
			if len(values) > limit {
				overflow = true
			}
		}
	}
	var walk func(n *TreeNode)
	walk = func(n *TreeNode) {
		for _, c := range n.Children {
			if overflow {
				return
			}
			consider(c)
			walk(c)
		}
	}
	if tt.root != nil {
		walk(tt.root)
	}
	for n := range tt.srcNodeKey {
		if overflow {
			break
		}
		consider(n)
	}
	if overflow || len(values) == 0 {
		return nil
	}
	sort.Strings(values)
	out := make([]ComboOption, len(values))
	for i, v := range values {
		out[i] = ComboOption{Value: v, Label: v}
	}
	return out
}

// ColumnFilterOptions returns the value set offered when filtering column col.
// The base list is the host's ColumnFilterOptionsFor options when it supplies
// them; else, for an EditChoice column, the Editor's Options followed by any
// loaded distinct value not among them (unbound or in-memory slice tables
// only); else — for an unbound table or an in-memory slice source — the
// distinct values already loaded in that column. A remotely-paged table's
// loaded rows are just one page, so a dropdown there would imply a false
// "complete" list; nil is returned and the filter UI falls back to a free-text
// value. A column with ValueIcons then lists the options whose value has an
// entry first, in ValueIcons order (the rest keep their order), and every
// option of a column with ValueIcons or chip style passes through valueOption's
// look (Label, Icon, Tone, Chip). A column with neither returns the base list
// as it is.
//
// This is the single option source of the filter popup, the filter bar, the
// rule editor and the Choice editor's look: the cell, the editor and the filter
// cannot disagree about a value.
func (tt *Tree) ColumnFilterOptions(col int) []ComboOption {
	var opts []ComboOption
	if tt.Designer.ColumnFilterOptionsFor != nil {
		opts = tt.Designer.ColumnFilterOptionsFor(col)
	}
	local := tt.source == nil || isSliceSource(tt.source)
	if len(opts) == 0 && col >= 0 && col < len(tt.columns) && tt.columns[col].Editor.Kind == EditChoice {
		have := make(map[string]bool)
		for _, o := range tt.columns[col].Editor.Options {
			have[o] = true
			opts = append(opts, ComboOption{Value: o, Label: o})
		}
		if local {
			for _, o := range tt.distinctColumnValues(col, loadedFilterValueCap) {
				if !have[o.Value] {
					opts = append(opts, o)
				}
			}
		}
	}
	if len(opts) == 0 && local {
		opts = tt.distinctColumnValues(col, loadedFilterValueCap)
	}
	if len(opts) == 0 || col < 0 || col >= len(tt.columns) {
		return opts
	}
	c := &tt.columns[col]
	if len(c.ValueIcons) == 0 && c.ValueStyle != ValueStyleChip {
		return opts
	}
	out := make([]ComboOption, len(opts))
	idx := make([]int, len(opts))
	for i, o := range opts {
		out[i] = tt.decorateOption(col, o)
		if k := valueIconIndex(c.ValueIcons, o.Value); k >= 0 {
			idx[i] = k
		} else {
			idx[i] = len(c.ValueIcons)
		}
	}
	order := make([]int, len(opts))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return idx[order[a]] < idx[order[b]] })
	sorted := make([]ComboOption, len(out))
	for i, k := range order {
		sorted[i] = out[k]
	}
	return sorted
}

// isSliceSource reports whether s is an in-memory *SliceSource[Row]: complete
// local data, so conveniences meant for unbound tables (distinct-value
// options) apply to it too.
func isSliceSource(s DataSource) bool {
	_, ok := s.(*SliceSource[Row])
	return ok
}

// FilterColumn identifies a column a FilterBar can build a filter on: its index
// in the Tree's column slice and its human title.
type FilterColumn struct {
	Index int
	Title string
}

// FilterableColumns lists the columns a FilterBar offers for new filters: every
// titled column, in column order. An untitled column is an action/affordance
// column (a trailing button slot) with no field to filter, so it is skipped.
func (tt *Tree) FilterableColumns() []FilterColumn {
	out := make([]FilterColumn, 0, len(tt.columns))
	for i := range tt.columns {
		title := tt.columns[i].Title
		if strings.TrimSpace(title) == "" || tt.columns[i].NoFilter {
			continue
		}
		out = append(out, FilterColumn{Index: i, Title: title})
	}
	return out
}

// OpenFilterPopup opens the column-filter editor for col. It is the
// exported equivalent of openFilterPopup, exposed for testing and the
// widget-shots tooling. Call layoutLikeHarness before this so the popup
// can position itself relative to the tree's established bounds.
func (tt *Tree) OpenFilterPopup(col int) { tt.openFilterPopup(col) }

// openFilterPopup mounts the filter editor for col in a [Popover] on the popup
// layer, anchored beneath the column's funnel. Living on the popup layer (not
// as a Tree child) lets it overflow the Tree's bounds — the editor never clips
// against a short table — and routes clicks into its fields. Any popup already
// open is closed first. Dismissal is the popup layer's job (click-outside); the
// press on the funnel that did it does not open another.
func (tt *Tree) openFilterPopup(col int) {
	// A zero-size point at the funnel's column, just under the header, so the
	// Popover opens beneath it (the Menu.Show point-anchor pattern). The
	// funnel rect is empty until a filter is active (it's an active-filter
	// badge), so a column reached before it has one — the FilterBar's picker, or
	// a host calling OpenFilterPopup — falls back to the header-left edge.
	x, _ := tt.headerColBounds(col)
	if fr := tt.columnFilterRect(col); !fr.IsEmpty() {
		x = fr.X
	}
	anchor := tt.filterAt.at(tt.ID()+"-filteranchor", col, render.Point{X: x, Y: tt.headerTop() + tt.headerH()})
	id := tt.ID() + "-filterpop"
	if PopoverClosedByPress(id, anchor) {
		return
	}
	tt.closeFilterPopup()
	content := newColumnFilterPopup(tt.ID()+"-filterpopup", tt, col, tt.closeFilterPopup)
	tt.filterPopup = content

	pop := NewPopover(id, anchor, content)
	pop.Fixed = true // an editor panel must not crop to the room below
	pop.MinWidth = filterPopupWidth()
	pop.SetOnDismiss(func() {
		tt.filterPopup = nil
		tt.filterPop = nil
		core.FireUnmount(pop)
	})
	tt.filterPop = pop
	pop.Show()
	tt.Repaint()
}

// closeFilterPopup dismisses the filter Popover when one is open (idempotent).
func (tt *Tree) closeFilterPopup() {
	if tt.filterPop != nil {
		tt.filterPop.Dismiss() // OnDismiss clears the fields below
	}
	tt.filterPopup = nil
	tt.filterPop = nil
	tt.Repaint()
}

func filterPopupWidth() int { return theme.Active().Tokens.Space(filterPopupWidthMult) }
