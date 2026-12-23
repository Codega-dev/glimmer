package inputs

import (
	"fmt"
	"sort"
	"sync"

	"time"

	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/theme"
)

// RuleTarget is the rule-level surface a Tree offers over FilterTarget:
// the authoritative per-column predicate, its ref provider, and whether
// the column's rule applies without loading every row first. Popups and
// the chip bar edit through this when the target implements it and fall
// back to the flat ColumnFilter API otherwise.
//
// **invariant:** ColumnRule/SetColumnRule/ClearColumnRule agree: the
// rule a setter stores reads back from ColumnRule, RuleColumns lists
// exactly the columns holding rules, and PushdownStatus is false exactly
// for a source-backed Tree's data rule that its source cannot apply.
type RuleTarget interface {
	FilterTarget
	// ColumnRule returns the authoritative predicate for col.
	ColumnRule(col int) predicate.Node
	// SetColumnRule installs the authoritative predicate for col. A
	// blank or incomplete node clears the column instead.
	SetColumnRule(col int, n predicate.Node)
	// ClearColumnRule removes any rule on col (flat or nested).
	ClearColumnRule(col int)
	// ColumnSchema derives the ref provider for col.
	ColumnSchema(col int) predicate.Schema
	// FilterSchema derives the add-mode ref provider: one field per
	// filterable column, so the leaf's field picker chooses the column
	// and Apply routes the rule to it. Same completion source as
	// ColumnSchema, so the two views can never offer different fields.
	FilterSchema() predicate.Schema
	// ResolveRuleColumn routes an add-mode rule to its column: the first
	// leaf in document order naming a column field. State-only rules name
	// no column and resolve false — the panel then commits nothing.
	ResolveRuleColumn(n predicate.Node) (int, bool)
	// PushdownStatus reports whether col's rule applies without first
	// loading every row (static rows, client-state rules, or a rule the
	// bound source applies itself).
	PushdownStatus(col int) bool
	// RuleColumns lists every column holding a rule, sorted.
	RuleColumns() []int
}

// Compile-time guard: a Tree is a valid RuleTarget.
var _ RuleTarget = (*Tree)(nil)

var nestedRuleMu sync.RWMutex

var nestedRules = map[*Tree]map[int]predicate.Node{}

// ColumnRule returns the authoritative predicate for col: the nested rule
// when one is stored, else the column's flat ColumnFilter as a leaf.
func (tt *Tree) ColumnRule(col int) predicate.Node {
	if tt == nil {
		return predicate.Node{}
	}
	nestedRuleMu.RLock()
	if m, ok := nestedRules[tt]; ok {
		if n, ok := m[col]; ok {
			nestedRuleMu.RUnlock()
			return n
		}
	}
	nestedRuleMu.RUnlock()
	filters := tt.ColumnFilters()
	f, ok := filters[col]
	if !ok {
		return predicate.Node{}
	}
	return columnFilterToNode(col, f, tt)
}

// SetColumnRule sets the authoritative predicate for col. Redundant
// same-operator nesting normalizes away first; blank, incomplete, or
// operand-less nodes clear the column; single-leaf nodes lower to
// ColumnFilter (preserving the emitted-code ABI); anything else records
// a nested rule. Either form reaches a bound FilteringSource whole (see
// syncSourceQuery); where it applies is decided there, not here.
func (tt *Tree) SetColumnRule(col int, n predicate.Node) {
	if tt == nil {
		return
	}
	// A cleared value box is not a filter: prune operand-less leaves so a
	// half-built second leaf filters by the leaves that are filled in
	// instead of blanking the table on Apply. Whatever is left must name
	// its fields, or the column clears like a blank draft.
	n = predicate.Normalize(n)
	n = pruneEmptyLeaves(n)
	if !ruleComplete(n) || nodeEmpty(n) {
		tt.ClearColumnRule(col)
		return
	}
	// Only a leaf over the column's own field lowers: ColumnFilter has no
	// ref, so lowering a row-state (or other-column) leaf would silently
	// re-aim it at this column's text.
	if f, ok := nodeToColumnFilter(n); ok && tt.ruleTargetsOwnColumn(col, n) {
		tt.SetColumnFilter(col, f)
		nestedRuleMu.Lock()
		if m, ok := nestedRules[tt]; ok {
			delete(m, col)
		}
		nestedRuleMu.Unlock()
		tt.recompileRules()
		tt.applyFilters()
		return
	}
	nestedRuleMu.Lock()
	m, ok := nestedRules[tt]
	if !ok {
		m = map[int]predicate.Node{}
		nestedRules[tt] = m
	}
	m[col] = n
	nestedRuleMu.Unlock()
	tt.recompileRules()
	tt.applyFilters()
}

// ClearColumnRule removes any rule on col (flat and nested) and
// re-flattens.
func (tt *Tree) ClearColumnRule(col int) {
	if tt == nil {
		return
	}
	nestedRuleMu.Lock()
	if m, ok := nestedRules[tt]; ok {
		delete(m, col)
	}
	nestedRuleMu.Unlock()
	if tt.filters != nil {
		delete(tt.filters, col)
		tt.staleColumnWidths()
	}
	tt.recompileRules()
	tt.applyFilters()
}

// ruleTargetsOwnColumn reports whether every leaf of n references col's
// own field (its Field, or its Title when it has no Field) — the only
// rules a ref-less ColumnFilter can represent.
func (tt *Tree) ruleTargetsOwnColumn(col int, n predicate.Node) bool {
	if col < 0 || col >= len(tt.columns) {
		return false
	}
	own := tt.columns[col].Field
	if own == "" {
		own = tt.columns[col].Title
	}
	refs := map[string]bool{}
	collectRuleRefs(n, refs)
	for ref := range refs {
		if ref != own {
			return false
		}
	}
	return len(refs) > 0
}

// ruleComplete reports whether n is committable: every leaf names a
// field. Blank drafts clear the column instead of filtering everything
// out (or nothing at all).
func ruleComplete(n predicate.Node) bool {
	complete := true
	var walk func(e predicate.Node)
	walk = func(e predicate.Node) {
		switch e.Op {
		case predicate.OpAnd, predicate.OpOr:
			for _, a := range e.Args {
				walk(a)
			}
		case predicate.OpNot:
			if e.Arg != nil {
				walk(*e.Arg)
			} else {
				complete = false
			}
		default:
			if e.Op == "" {
				complete = false
				return
			}
			if len(e.Ref) == 0 {
				complete = false
			}
		}
	}
	walk(n)
	return complete
}

// pruneEmptyLeaves drops group children carrying no operand for their
// operator, recursing into nested groups. Fresh slices throughout: the
// input may alias the editor's live model. A pruned-to-nothing group (or
// a None whose inner emptied, which matches everything) reads as empty
// to nodeEmpty, so the column clears instead of filtering on nothing.
func pruneEmptyLeaves(n predicate.Node) predicate.Node {
	switch n.Op {
	case predicate.OpAnd, predicate.OpOr:
		kept := make([]predicate.Node, 0, len(n.Args))
		for _, a := range n.Args {
			a = pruneEmptyLeaves(a)
			if !nodeEmpty(a) {
				kept = append(kept, a)
			}
		}
		n.Args = kept
		return n
	case predicate.OpNot:
		if inner, ok := predicate.AsNone(n); ok {
			pruned := pruneEmptyLeaves(predicate.Node{Op: predicate.OpOr, Args: inner})
			return predicate.None(pruned.Args)
		}
		if n.Arg != nil {
			arg := pruneEmptyLeaves(*n.Arg)
			n.Arg = &arg
		}
		return n
	default:
		return n
	}
}

// RuleColumns lists every column holding a rule (flat or nested),
// sorted. Drives chip rebuilds so nested rules — invisible to
// ColumnFilters — still read back on the bar.
func (tt *Tree) RuleColumns() []int {
	if tt == nil {
		return nil
	}
	set := map[int]bool{}
	for col := range tt.filters {
		set[col] = true
	}
	nestedRuleMu.RLock()
	for col := range nestedRules[tt] {
		set[col] = true
	}
	nestedRuleMu.RUnlock()
	out := make([]int, 0, len(set))
	for col := range set {
		out = append(out, col)
	}
	sort.Ints(out)
	return out
}

// recompileRules rebuilds the per-column predicate programs from the
// authoritative rules. Called by every filter mutation; a rule that
// fails to compile keeps a nil entry and the legacy matcher applies
// (flat) or the column denies (nested-only, fail closed).
func (tt *Tree) recompileRules() {
	compiled := map[int]*predicate.Program{}
	for _, col := range tt.RuleColumns() {
		n := tt.ColumnRule(col)
		if n.Op == "" {
			continue
		}
		if p, err := predicate.CompileIn(n, time.Local); err == nil {
			compiled[col] = p
		}
	}
	tt.compiledRules = compiled
}

// ruleResolver builds the per-node resolver for predicate programs:
// column refs read display text (by Field, falling back to Title),
// state.selected/disabled read live row state, state.hovered is false
// (filtering never runs inside a hover gesture — paint-time conditional
// formatting resolves it live instead), and unknown refs are absent.
func (tt *Tree) ruleResolver(n *TreeNode) predicate.Resolver {
	refCol := map[string]int{}
	for i := range tt.columns {
		if tt.columns[i].Field != "" {
			if _, ok := refCol[tt.columns[i].Field]; !ok {
				refCol[tt.columns[i].Field] = i
			}
		}
		if _, ok := refCol[tt.columns[i].Title]; !ok && tt.columns[i].Title != "" {
			refCol[tt.columns[i].Title] = i
		}
	}
	return func(ref string) any {
		switch ref {
		case "state.selected":
			if n == nil {
				return "false"
			}
			return boolCellStr(tt.IsSelected(n))
		case "state.disabled":
			if n == nil {
				return "false"
			}
			return boolCellStr(n.Disabled)
		case "state.hovered":
			return "false"
		}
		col, ok := refCol[ref]
		if !ok || n == nil {
			return nil
		}
		return tt.cellDisplayText(n, col)
	}
}

// PushdownStatus reports whether col's rule is applied without loading
// every row first: true for a static Tree (it holds every row) or one bound
// to an in-memory SliceSource, which holds every row, for a rule over
// client-side row state only, and for a rule the bound source applies
// itself. False means the source cannot apply the rule, so the Tree fetches
// the whole level and filters in memory — the column funnel captions that
// cost ("filtered after loading"); the chip bar stays silent. See the
// bound-filter contract in tree_query.go.
func (tt *Tree) PushdownStatus(col int) bool {
	if tt == nil || tt.source == nil || isSliceSource(tt.source) {
		return true
	}
	n := tt.ColumnRule(col)
	if nodeEmpty(n) || ruleIsLocalState(n) {
		return true
	}
	return tt.srcQuery.pushedCols[col]
}

// ColumnSchema derives the ref provider for col from its column config,
// options, and row-state flags.
func (tt *Tree) ColumnSchema(col int) predicate.Schema {
	fields := []predicate.Field{
		tt.columnFilterField(col),
		rowSelectedField, rowHoveredField, rowDisabledField,
	}
	return predicate.SliceSchema(fields)
}

// FilterSchema derives the add-mode ref provider: one field per filterable
// column plus the row-state flags. The funnel's per-column schema and the
// bar's add panel share this field builder, so they can never offer
// different fields.
func (tt *Tree) FilterSchema() predicate.Schema {
	var fields []predicate.Field
	for _, fc := range tt.FilterableColumns() {
		fields = append(fields, tt.columnFilterField(fc.Index))
	}
	fields = append(fields, rowSelectedField, rowHoveredField, rowDisabledField)
	return predicate.SliceSchema(fields)
}

// Row-state flag fields, shared by both schema entry points.
var (
	rowSelectedField = predicate.Field{Ref: "state.selected", Label: "Row selected", Kind: predicate.KindFlag, Group: "Row"}
	rowHoveredField  = predicate.Field{Ref: "state.hovered", Label: "Row hovered", Kind: predicate.KindFlag, Group: "Row"}
	rowDisabledField = predicate.Field{Ref: "state.disabled", Label: "Row disabled", Kind: predicate.KindFlag, Group: "Row"}
)

// columnFilterField builds one column's schema field: kind- and
// option-aware like the funnel's operator lists, so the picker and the
// value editors agree on what the column offers.
func (tt *Tree) columnFilterField(col int) predicate.Field {
	title := ""
	field := ""
	kind := FilterKindText
	if col >= 0 && col < len(tt.columns) {
		title = tt.columns[col].Title
		field = tt.columns[col].Field
		kind = tt.ColumnFilterKind(col)
	}
	ref := field
	if ref == "" {
		ref = title
	}
	pkind := predicate.KindText
	switch kind {
	case FilterKindNumber:
		pkind = predicate.KindNumber
	case FilterKindEnum:
		pkind = predicate.KindChoice
	case FilterKindDate:
		pkind = predicate.KindDate
	case FilterKindFlag:
		pkind = predicate.KindFlag
	}
	var opts []predicate.Option
	for _, o := range tt.ColumnFilterOptions(col) {
		opts = append(opts, predicate.Option{Value: o.Value, Label: o.Label, Icon: o.Icon, Tone: o.Tone.String(), Chip: o.Chip})
	}
	return predicate.Field{Ref: ref, Label: title, Kind: pkind, Options: opts}
}

// ResolveRuleColumn routes an add-mode rule to its column: the first leaf
// in document order naming a column field.
func (tt *Tree) ResolveRuleColumn(n predicate.Node) (int, bool) {
	return resolveRuleColumnRef(n, tt.columnByRef)
}

// resolveRuleColumnRef routes an add-mode rule through resolve: the first
// leaf in document order whose ref it accepts. Shared by the Tree (column
// refs) and the Kanban (filter-field refs) so both panels route the same
// way; state-only rules name no column and resolve false.
func resolveRuleColumnRef(n predicate.Node, resolve func(ref string) (int, bool)) (int, bool) {
	var walk func(e predicate.Node) (int, bool)
	walk = func(e predicate.Node) (int, bool) {
		switch e.Op {
		case predicate.OpAnd, predicate.OpOr:
			for i := range e.Args {
				if col, ok := walk(e.Args[i]); ok {
					return col, true
				}
			}
		case predicate.OpNot:
			if e.Arg != nil {
				return walk(*e.Arg)
			}
		default:
			if e.Ref != "" {
				if col, ok := resolve(e.Ref); ok {
					return col, true
				}
			}
		}
		return 0, false
	}
	return walk(n)
}

// columnByRef resolves a ref to its column index by Field, then Title.
// Linear scan, no allocation: columns are few and both paint and filter
// resolve per cell.
func (tt *Tree) columnByRef(ref string) (int, bool) {
	for i := range tt.columns {
		if tt.columns[i].Field != "" && tt.columns[i].Field == ref {
			return i, true
		}
	}
	for i := range tt.columns {
		if tt.columns[i].Title != "" && tt.columns[i].Title == ref {
			return i, true
		}
	}
	return 0, false
}

// pushdownCaption renders the "filtered after loading" note for a rule the
// bound source cannot apply, so the Tree loads every row before filtering.
// The funnel popup shows it beside the rule it describes. The chip bar does
// not: there the note took a line of the band away from the filters.
func pushdownCaption(id string) *Label {
	lbl := NewLabel(id, "filtered after loading")
	lbl.Typography = theme.UITextStyleCaption
	return lbl
}

// filterOpFromCanonical maps a canonical predicate word to the funnel's
// FilterOp. Only the funnel's vocabulary lowers; gte/lte, temporal,
// regex, and presence operators stay nested (in-memory).
func filterOpFromCanonical(op string) (FilterOp, bool) {
	switch op {
	case predicate.OpEq:
		return FilterEquals, true
	case predicate.OpNe:
		return FilterNotEquals, true
	case predicate.OpContains:
		return FilterContains, true
	case predicate.OpStartsWith:
		return FilterStartsWith, true
	case predicate.OpGt:
		return FilterGreaterThan, true
	case predicate.OpLt:
		return FilterLessThan, true
	case predicate.OpIn:
		return FilterIsOneOf, true
	case predicate.OpNotIn:
		return FilterIsNotOneOf, true
	}
	return FilterEquals, false
}

// blankLeafFor seeds a fresh funnel leaf: the column's own field with
// its kind's first operator — except flags, which seed is-set so the fresh
// leaf needs no operand to commit. The funnel edits one column, so a blank
// rule starts there instead of forcing a field pick (the guard editor,
// with no implicit column, keeps the unset state).
func blankLeafFor(s predicate.Schema) predicate.Node {
	if s == nil {
		return predicate.Node{Op: predicate.OpEq}
	}
	for _, f := range s.Fields() {
		if f.Group != "" || f.Ref == "" || f.Ref == "state.selected" || f.Ref == "state.hovered" || f.Ref == "state.disabled" {
			continue
		}
		if f.Kind == predicate.KindFlag {
			return predicate.Node{Op: predicate.OpNotEmpty, Ref: f.Ref}
		}
		op := predicate.OpEq
		if ops := predicate.OpsFor(f.Kind); len(ops) > 0 {
			op = ops[0]
		}
		return predicate.Node{Op: op, Ref: f.Ref}
	}
	return predicate.Node{Op: predicate.OpEq}
}

func columnFilterToNode(col int, f ColumnFilter, tt *Tree) predicate.Node {
	ref := ""
	if tt != nil && col >= 0 && col < len(tt.columns) {
		ref = tt.columns[col].Field
		if ref == "" {
			ref = tt.columns[col].Title
		}
	}
	return filterToNode(ref, f)
}

// filterToNode renders f as a predicate leaf naming ref: the body of
// columnFilterToNode without the column lookup, so a second widget can
// build the same leaves from its own refs.
func filterToNode(ref string, f ColumnFilter) predicate.Node {
	word := f.Op.String()
	canonical, ok := predicate.Canonicalize(word)
	if !ok {
		return predicate.Node{}
	}
	n := predicate.Node{Op: canonical, Ref: ref}
	if f.Op.IsSet() {
		vals := make([]any, len(f.Values))
		for i, v := range f.Values {
			vals[i] = v
		}
		n.Val = vals
	} else {
		n.Val = f.Value
	}
	return n
}

func nodeToColumnFilter(n predicate.Node) (ColumnFilter, bool) {
	leaves, ok := predicate.Flatten(n)
	if !ok || len(leaves) != 1 {
		return ColumnFilter{}, false
	}
	leaf := leaves[0]
	canonical, ok := predicate.Canonicalize(leaf.Op)
	if !ok {
		return ColumnFilter{}, false
	}
	op, ok := filterOpFromCanonical(canonical)
	if !ok {
		return ColumnFilter{}, false
	}
	f := ColumnFilter{Op: op}
	switch op {
	case FilterIsOneOf, FilterIsNotOneOf:
		switch t := leaf.Val.(type) {
		case nil:
			// Cleared multi-select lowers to an empty set, which the
			// tree drops like any other empty operand.
		case []string:
			f.Values = append([]string(nil), t...)
		case []any:
			for _, x := range t {
				f.Values = append(f.Values, fmt.Sprint(x))
			}
		case string:
			if t != "" {
				f.Values = []string{t}
			}
		default:
			f.Values = []string{fmt.Sprint(leaf.Val)}
		}
	default:
		if leaf.Val == nil {
			f.Value = ""
		} else if s, ok := leaf.Val.(string); ok {
			f.Value = s
		} else {
			f.Value = fmt.Sprint(leaf.Val)
		}
	}
	return f, true
}
