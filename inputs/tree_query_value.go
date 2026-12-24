package inputs

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/ricochet2200/glimmer/predicate"
)

// TreeQuery is a Tree's filter and sort as one value, naming columns by
// their rule ref (Field, else Title), never by index.
//
// **invariant:** Where names only column refs and state.* refs; Sort.Field
// names a column ref or is empty for natural order.
type TreeQuery struct {
	Where predicate.Node // zero = no filter; root and/or carries FilterLogic
	Sort  QuerySort      // zero = natural order
}

// QuerySort is one column's sort, naming the column by its rule ref.
type QuerySort struct {
	Field string  // a column ref, as in Where
	Dir   SortDir // SortNone = natural order
}

const treeQueryVersion = 1

type querySortWire struct {
	Field string `json:"field,omitempty"`
	Dir   string `json:"dir,omitempty"`
}

type queryWire struct {
	V     int             `json:"v"`
	Where *predicate.Node `json:"where,omitempty"`
	Sort  *querySortWire  `json:"sort,omitempty"`
}

// EncodeTreeQuery produces versioned JSON text that is canonical: equal
// queries encode to equal text, using predicate's canonical form for Where
// (canonical operators, order-independent and/or children, sorted set
// members, no Msg).
func EncodeTreeQuery(q TreeQuery) string {
	w := queryWire{V: treeQueryVersion}
	if !nodeEmpty(q.Where) {
		c := canonicalQueryNode(q.Where)
		if !nodeEmpty(c) {
			c := c
			w.Where = &c
		}
	}
	if q.Sort.Dir == SortAsc || q.Sort.Dir == SortDesc {
		if strings.TrimSpace(q.Sort.Field) != "" {
			dir := "asc"
			if q.Sort.Dir == SortDesc {
				dir = "desc"
			}
			w.Sort = &querySortWire{Field: q.Sort.Field, Dir: dir}
		} else {
			// A directional sort with no field is still encoded so the
			// value round-trips; SetQuery rejects it as unplaced.
			dir := "asc"
			if q.Sort.Dir == SortDesc {
				dir = "desc"
			}
			w.Sort = &querySortWire{Dir: dir}
		}
	}
	b, err := json.Marshal(w)
	if err != nil {
		return ""
	}
	return string(b)
}

// DecodeTreeQuery reads EncodeTreeQuery text back. Unknown versions,
// malformed JSON, unknown operators and unknown sort dirs error.
func DecodeTreeQuery(s string) (TreeQuery, error) {
	var w queryWire
	dec := json.NewDecoder(strings.NewReader(strings.TrimSpace(s)))
	dec.UseNumber()
	if err := dec.Decode(&w); err != nil {
		return TreeQuery{}, fmt.Errorf("tree query: %w", err)
	}
	if w.V != treeQueryVersion {
		return TreeQuery{}, fmt.Errorf("tree query: unknown version %d", w.V)
	}
	var q TreeQuery
	if w.Where != nil {
		c, err := canonicalQueryNodeChecked(*w.Where)
		if err != nil {
			return TreeQuery{}, err
		}
		if !nodeEmpty(c) {
			q.Where = c
		}
	}
	if w.Sort != nil {
		switch w.Sort.Dir {
		case "":
			// Empty dir reads as natural order.
		case "asc":
			q.Sort = QuerySort{Field: w.Sort.Field, Dir: SortAsc}
		case "desc":
			q.Sort = QuerySort{Field: w.Sort.Field, Dir: SortDesc}
		default:
			return TreeQuery{}, fmt.Errorf("tree query: unknown sort dir %q", w.Sort.Dir)
		}
	}
	return q, nil
}

// Equal compares the canonical encodings.
func (q TreeQuery) Equal(o TreeQuery) bool {
	return EncodeTreeQuery(q) == EncodeTreeQuery(o)
}

// columnQueryRef names col by its rule ref: Field, else Title.
func (tt *Tree) columnQueryRef(col int) string {
	if col < 0 || col >= len(tt.columns) {
		return ""
	}
	if tt.columns[col].Field != "" {
		return tt.columns[col].Field
	}
	return tt.columns[col].Title
}

// Query builds the field-keyed filter and sort value.
func (tt *Tree) Query() TreeQuery {
	if tt == nil {
		return TreeQuery{}
	}
	q := TreeQuery{Where: joinRuleColumns(tt.RuleColumns(), tt.ColumnRule, tt.FilterLogicOf())}
	if tt.sortActive() {
		q.Sort = QuerySort{Field: tt.columnQueryRef(tt.SortColumn), Dir: tt.SortDir}
	}
	return q
}

// SubscribeQueryChanged registers fn to fire after any change to Query —
// from the funnel, the chip bar, the rule editor, a header-click sort,
// SetFilterLogic or SetQuery — once per user action, and not when nothing
// changed. It uses the Tree's existing pub/sub, never a callback field.
func (tt *Tree) SubscribeQueryChanged(fn func(TreeQuery)) func() {
	return tt.queryPub.Subscribe(fn)
}

// publishQueryChangedIfNeeded publishes the current Query when it differs
// from the last published value.
func (tt *Tree) publishQueryChangedIfNeeded() {
	if tt == nil {
		return
	}
	cur := tt.Query()
	if cur.Equal(tt.lastQuery) {
		return
	}
	tt.lastQuery = cur
	tt.queryPub.Publish(cur)
}

func isStateRef(ref string) bool {
	return strings.HasPrefix(ref, "state.")
}

// querySplit is what SetQuery computes from a query's Where before it
// touches the Tree: the top-level children grouped per field index, the
// children naming no field, and the logic the root operator implies (and
// whether the root said one).
type querySplit struct {
	// groups holds the children naming a field, per field index.
	groups map[int][]predicate.Node
	// free holds the children naming no field (state.* refs only).
	free []predicate.Node
	// logic is what the root operator implies: OR for an OR root,
	// AND otherwise.
	logic FilterLogic
	// rooted reports whether the normalized root was an explicit and/or —
	// the root said one — rather than a bare leaf inheriting the live
	// logic.
	rooted bool
}

// splitQueryWhere sorts a query's top-level children by the field each one names.
// resolve maps a ref to a field index; refs that start with "state." name no field.
func splitQueryWhere(where predicate.Node, resolve func(ref string) (int, bool)) (querySplit, error) {
	var out querySplit
	if nodeEmpty(where) {
		return out, nil
	}
	norm := predicate.Normalize(where)
	var children []predicate.Node
	if norm.Op == predicate.OpAnd || norm.Op == predicate.OpOr {
		out.rooted = true
		if norm.Op == predicate.OpOr {
			out.logic = FilterLogicOr
		} else {
			out.logic = FilterLogicAnd
		}
		if len(norm.Args) == 0 {
			return out, nil
		}
		children = append([]predicate.Node(nil), norm.Args...)
	} else {
		children = []predicate.Node{norm}
	}

	// Split children per column.
	out.groups = map[int][]predicate.Node{}
	unplacedSet := map[string]bool{}
	var unplaced []string
	addUnplaced := func(ref string) {
		if !unplacedSet[ref] {
			unplacedSet[ref] = true
			unplaced = append(unplaced, ref)
		}
	}
	type multiErr struct {
		child predicate.Node
	}
	var multis []multiErr
	for _, ch := range children {
		refs := map[string]bool{}
		collectRuleRefs(ch, refs)
		var dataRefs []string
		for r := range refs {
			if !isStateRef(r) {
				dataRefs = append(dataRefs, r)
			}
		}
		colSet := map[int]bool{}
		var unknown []string
		for _, r := range dataRefs {
			c, ok := resolve(r)
			if !ok {
				unknown = append(unknown, r)
			} else {
				colSet[c] = true
			}
		}
		for _, r := range unknown {
			addUnplaced(r)
		}
		if len(unknown) > 0 {
			continue
		}
		if len(colSet) > 1 {
			multis = append(multis, multiErr{child: ch})
			continue
		}
		if len(colSet) == 0 {
			out.free = append(out.free, ch)
			continue
		}
		var col int
		for c := range colSet {
			col = c
		}
		out.groups[col] = append(out.groups[col], ch)
	}
	if len(unplaced) > 0 {
		sort.Strings(unplaced)
		return querySplit{}, fmt.Errorf("tree query: unknown ref(s) %s", strings.Join(quotedAll(unplaced), ", "))
	}
	if len(multis) > 0 {
		// Name the first offending child, as stored canonically.
		return querySplit{}, fmt.Errorf("tree query: child touches two columns: %s", multis[0].child.Canonical())
	}
	return out, nil
}

// SetQuery replaces the whole rule set and the sort in one atomic step.
// It validates first and applies nothing on error.
func (tt *Tree) SetQuery(q TreeQuery) error {
	if tt == nil {
		return fmt.Errorf("tree query: nil tree")
	}
	if q.Sort.Dir != SortNone && q.Sort.Dir != SortAsc && q.Sort.Dir != SortDesc {
		return fmt.Errorf("tree query: unknown sort dir %v", int(q.Sort.Dir))
	}
	emptyWhere := nodeEmpty(q.Where)
	naturalSort := q.Sort.Dir == SortNone
	if emptyWhere && naturalSort {
		return tt.applyQuery(nil, tt.filterLogic, -1, SortNone)
	}

	split, err := splitQueryWhere(q.Where, tt.columnByRef)
	if err != nil {
		return err
	}
	// A root that normalizes to no children clears everything, dropping
	// even the sort — as before.
	if !emptyWhere && split.rooted && len(split.groups) == 0 && len(split.free) == 0 {
		return tt.applyQuery(nil, tt.filterLogic, -1, SortNone)
	}
	wantLogic := tt.filterLogic
	if split.rooted {
		wantLogic = split.logic
	}

	// Sort field.
	wantSortCol, wantSortDir := -1, SortNone
	if !naturalSort {
		if strings.TrimSpace(q.Sort.Field) == "" {
			return fmt.Errorf("tree query: sort field is empty")
		} else if c, ok := tt.columnByRef(q.Sort.Field); !ok {
			return fmt.Errorf("tree query: unknown ref(s) %s", strings.Join(quotedAll([]string{q.Sort.Field}), ", "))
		} else {
			wantSortCol, wantSortDir = c, q.Sort.Dir
		}
	}

	// Join multiple children on the same column under the root operator.
	wantRules := joinFieldGroups(split.groups, wantLogic)
	rootOp := logicOp(wantLogic)
	if len(split.free) > 0 {
		var stateRule predicate.Node
		if len(split.free) == 1 {
			stateRule = split.free[0]
		} else {
			stateRule = predicate.Node{Op: rootOp, Args: append([]predicate.Node(nil), split.free...)}
		}
		if len(wantRules) > 0 {
			// Merge into the smallest column under the same root
			// operator: AND/OR is associative, so folding the
			// column-independent state rule into one column keeps
			// the same verdict while giving it a host column.
			smallest := -1
			for c := range wantRules {
				if smallest < 0 || c < smallest {
					smallest = c
				}
			}
			// Rebuild from the group plus the state rule so a
			// multi-child column keeps every child flat under one root.
			lst := append(append([]predicate.Node(nil), split.groups[smallest]...), stateRule)
			if len(lst) == 1 {
				wantRules[smallest] = lst[0]
			} else {
				wantRules[smallest] = predicate.Node{Op: rootOp, Args: lst}
			}
		} else {
			if len(tt.columns) == 0 {
				return fmt.Errorf("tree query: no column to host state rule")
			}
			wantRules[0] = stateRule
		}
	}
	if emptyWhere {
		wantLogic = tt.filterLogic
	}
	return tt.applyQuery(wantRules, wantLogic, wantSortCol, wantSortDir)
}

func quotedAll(in []string) []string {
	out := make([]string, len(in))
	for i, s := range in {
		out[i] = fmt.Sprintf("%q", s)
	}
	return out
}

// applyQuery replaces the rule set, logic and sort, publishing once per
// signal and refreshing once. Callers validate first; it never fails.
func (tt *Tree) applyQuery(wantRules map[int]predicate.Node, wantLogic FilterLogic, wantSortCol int, wantSortDir SortDir) error {
	oldQ := tt.Query()
	oldLogic := tt.filterLogic
	// Canonical where comparison.
	wantWhere := joinWantRules(wantRules, wantLogic)
	wantQ := TreeQuery{Where: wantWhere}
	if wantSortDir == SortAsc || wantSortDir == SortDesc {
		wantQ.Sort = QuerySort{Field: tt.columnQueryRef(wantSortCol), Dir: wantSortDir}
	}
	filterChanged := oldLogic != wantLogic || !whereCanonicalEqual(oldQ.Where, wantWhere)
	sortChanged := oldQ.Sort != wantQ.Sort
	// A logic-only difference with zero or one rule filters nothing
	// differently; keep the stored logic but do not publish.
	if len(wantRules) <= 1 && len(tt.RuleColumns()) <= 1 && oldLogic == tt.filterLogic {
		if oldLogic != wantLogic && nodeEmpty(wantWhere) {
			wantLogic = oldLogic
			filterChanged = !whereCanonicalEqual(oldQ.Where, wantWhere)
		} else if oldLogic != wantLogic {
			// Single-rule queries stay bare: logic is irrelevant, so a
			// bare SetQuery keeps the current logic.
			single := len(wantRules) <= 1
			if single {
				wantLogic = oldLogic
				filterChanged = !whereCanonicalEqual(oldQ.Where, wantWhere)
			}
		}
	}
	if !filterChanged && !sortChanged {
		return nil
	}

	// Build the new stores without publishing per column.
	if tt.filters == nil {
		tt.filters = map[int]ColumnFilter{}
	}
	// Clear first, then fill: stale entries must not survive.
	for col := range tt.filters {
		if _, ok := wantRules[col]; !ok {
			delete(tt.filters, col)
		}
	}
	nestedRuleMu.Lock()
	m, _ := nestedRules[tt]
	if m == nil {
		m = map[int]predicate.Node{}
		nestedRules[tt] = m
	}
	for col := range m {
		if _, ok := wantRules[col]; !ok {
			delete(m, col)
		}
	}
	for col, rule := range wantRules {
		n, ok := storableRule(rule)
		if !ok {
			delete(tt.filters, col)
			delete(m, col)
			continue
		}
		if f, ok := nodeToColumnFilter(n); ok && tt.ruleTargetsOwnColumn(col, n) {
			tt.filters[col] = f.clone()
			delete(m, col)
		} else {
			m[col] = n
			delete(tt.filters, col)
		}
	}
	// Drop empty nested map entry bookkeeping is unnecessary; an empty
	// map reads as no rules.
	nestedRuleMu.Unlock()
	tt.staleColumnWidths()

	tt.filterLogic = wantLogic
	tt.SortColumn = wantSortCol
	tt.SortDir = wantSortDir

	tt.recompileRules()
	tt.applyingFilters = true
	if tt.source != nil && sortChanged {
		tt.resetPageOffset()
	}
	tt.refresh()
	tt.applyingFilters = false
	tt.Layout(tt.Bounds())
	if filterChanged {
		tt.filterPub.Publish(tt.ColumnFilters())
	}
	if sortChanged {
		tt.sortChangedPub.Publish(SortChangedEvent{Column: wantSortCol, Dir: wantSortDir})
	}
	tt.lastQuery = tt.Query()
	tt.queryPub.Publish(tt.lastQuery)
	tt.Repaint()
	return nil
}

// The helpers below are the rule-set plumbing a Tree and a Kanban share:
// both key rules by field index and join them under their FilterLogic the
// same way, so Query, SetQuery and the apply step read one definition.

// logicOp is the and/or operator rules join under for logic.
func logicOp(logic FilterLogic) string {
	if logic == FilterLogicOr {
		return predicate.OpOr
	}
	return predicate.OpAnd
}

// joinRules joins per-field rules into one Where: none is the zero node,
// one stays bare, more sit under logic's and/or root in the given order.
func joinRules(rules []predicate.Node, logic FilterLogic) predicate.Node {
	switch len(rules) {
	case 0:
		return predicate.Node{}
	case 1:
		return rules[0]
	}
	return predicate.Node{Op: logicOp(logic), Args: rules}
}

// joinRuleColumns is Query's Where: the rule of each listed field, in
// order, skipping empty ones, joined under logic.
func joinRuleColumns(cols []int, rule func(col int) predicate.Node, logic FilterLogic) predicate.Node {
	rules := make([]predicate.Node, 0, len(cols))
	for _, col := range cols {
		if n := rule(col); !nodeEmpty(n) {
			rules = append(rules, n)
		}
	}
	return joinRules(rules, logic)
}

// joinFieldGroups turns SetQuery's per-field children into one rule per
// field: a lone child stays as it is, several join under logic's root
// operator.
func joinFieldGroups(groups map[int][]predicate.Node, logic FilterLogic) map[int]predicate.Node {
	out := make(map[int]predicate.Node, len(groups))
	for col, lst := range groups {
		if len(lst) == 1 {
			out[col] = lst[0]
		} else {
			out[col] = predicate.Node{Op: logicOp(logic), Args: append([]predicate.Node(nil), lst...)}
		}
	}
	return out
}

// storableRule normalizes n the way the rule stores keep it, pruning empty
// leaves. False means nothing storable remains (empty or incomplete).
func storableRule(n predicate.Node) (predicate.Node, bool) {
	n = predicate.Normalize(n)
	n = pruneEmptyLeaves(n)
	if nodeEmpty(n) || !ruleComplete(n) {
		return predicate.Node{}, false
	}
	return n, true
}

// joinWantRules is the Where a candidate rule set would read back as: the
// storable rules in field order, joined like Query joins them, so an apply
// step compares old and want canonically and never sees a leaf the store
// would drop.
func joinWantRules(wantRules map[int]predicate.Node, logic FilterLogic) predicate.Node {
	cols := make([]int, 0, len(wantRules))
	for c := range wantRules {
		cols = append(cols, c)
	}
	sort.Ints(cols)
	kept := make([]predicate.Node, 0, len(cols))
	for _, c := range cols {
		if n, ok := storableRule(wantRules[c]); ok {
			kept = append(kept, n)
		}
	}
	return joinRules(kept, logic)
}

func whereCanonicalEqual(a, b predicate.Node) bool {
	if nodeEmpty(a) && nodeEmpty(b) {
		return true
	}
	if nodeEmpty(a) || nodeEmpty(b) {
		return false
	}
	return EncodeTreeQuery(TreeQuery{Where: a}) == EncodeTreeQuery(TreeQuery{Where: b})
}

// canonicalQueryNode renders n in canonical form: canonical operators,
// order-independent and/or children, sorted set members, no Msg.
func canonicalQueryNode(n predicate.Node) predicate.Node {
	n = predicate.Normalize(n)
	return canonNode(n)
}

func canonicalQueryNodeChecked(n predicate.Node) (predicate.Node, error) {
	// Validate operators before canonicalizing so unknown spellings error
	// instead of round-tripping silently.
	var check func(e predicate.Node) error
	check = func(e predicate.Node) error {
		if _, ok := predicate.Canonicalize(e.Op); !ok {
			return fmt.Errorf("tree query: unknown op %q", e.Op)
		}
		switch e.Op {
		case predicate.OpAnd, predicate.OpOr:
			// Clauses arrive canonicalized, but be permissive: an alias
			// word that canonicalizes to and/or still validates here.
			if len(e.Args) == 0 {
				return fmt.Errorf("tree query: %s needs at least one arg", e.Op)
			}
			for _, a := range e.Args {
				if err := check(a); err != nil {
					return err
				}
			}
		case predicate.OpNot:
			if e.Arg == nil && len(e.Args) == 0 {
				return fmt.Errorf("tree query: not takes exactly one arg")
			}
			if e.Arg != nil {
				if err := check(*e.Arg); err != nil {
					return err
				}
			}
			for _, a := range e.Args {
				if err := check(a); err != nil {
					return err
				}
			}
		default:
			c, _ := predicate.Canonicalize(e.Op)
			switch c {
			case predicate.OpAnd, predicate.OpOr:
				if len(e.Args) == 0 {
					return fmt.Errorf("tree query: %s needs at least one arg", c)
				}
				for _, a := range e.Args {
					if err := check(a); err != nil {
						return err
					}
				}
			case predicate.OpNot:
				if e.Arg == nil && len(e.Args) == 0 {
					return fmt.Errorf("tree query: not takes exactly one arg")
				}
				if e.Arg != nil {
					if err := check(*e.Arg); err != nil {
						return err
					}
				}
				for _, a := range e.Args {
					if err := check(a); err != nil {
						return err
					}
				}
			default:
				if strings.TrimSpace(e.Ref) == "" {
					return fmt.Errorf("tree query: %s needs a ref", e.Op)
				}
			}
		}
		return nil
	}
	if err := check(n); err != nil {
		return predicate.Node{}, err
	}
	return canonicalQueryNode(n), nil
}

func canonNode(n predicate.Node) predicate.Node {
	op, ok := predicate.Canonicalize(n.Op)
	if !ok {
		out := n
		if n.Args != nil {
			args := make([]predicate.Node, len(n.Args))
			for i, a := range n.Args {
				args[i] = canonNode(a)
			}
			out.Args = args
		}
		if n.Arg != nil {
			arg := canonNode(*n.Arg)
			out.Arg = &arg
		}
		return out
	}
	out := predicate.Node{Op: op, Ref: n.Ref, ValRef: n.ValRef}
	switch op {
	case predicate.OpAnd, predicate.OpOr:
		args := make([]predicate.Node, 0, len(n.Args))
		for _, a := range n.Args {
			args = append(args, canonNode(a))
		}
		sort.SliceStable(args, func(i, j int) bool {
			bi, _ := json.Marshal(args[i])
			bj, _ := json.Marshal(args[j])
			return string(bi) < string(bj)
		})
		out.Args = args
	case predicate.OpNot:
		if n.Arg != nil {
			arg := canonNode(*n.Arg)
			out.Arg = &arg
		}
		if len(n.Args) > 0 {
			args := make([]predicate.Node, 0, len(n.Args))
			for _, a := range n.Args {
				args = append(args, canonNode(a))
			}
			out.Args = args
		}
	case predicate.OpEmpty, predicate.OpNotEmpty:
		// Presence carries no operand.
	case predicate.OpIn, predicate.OpNotIn:
		out.Val = canonicalSetVal(n.Val)
	default:
		if n.ValRef == "" {
			out.Val = n.Val
		}
	}
	return out
}

func canonicalSetVal(v any) any {
	elems := querySetElems(v)
	if len(elems) == 0 {
		return []any{}
	}
	type keyed struct {
		key string
		val any
	}
	ks := make([]keyed, 0, len(elems))
	for _, e := range elems {
		b, _ := json.Marshal(e)
		ks = append(ks, keyed{string(b), e})
	}
	sort.SliceStable(ks, func(i, j int) bool { return ks[i].key < ks[j].key })
	out := make([]any, 0, len(ks))
	prev := ""
	for i, k := range ks {
		if i > 0 && k.key == prev {
			continue
		}
		prev = k.key
		out = append(out, k.val)
	}
	return out
}

func querySetElems(v any) []any {
	switch t := v.(type) {
	case nil:
		return nil
	case string:
		if strings.TrimSpace(t) == "" {
			return nil
		}
		return []any{t}
	case json.Number:
		return []any{t.String()}
	case []string:
		if len(t) == 0 {
			return nil
		}
		out := make([]any, len(t))
		for i, s := range t {
			out[i] = s
		}
		return out
	case []any:
		if len(t) == 0 {
			return nil
		}
		out := make([]any, len(t), len(t))
		copy(out, t)
		// Normalize json.Number elements to their string form so a
		// decoded float and an authored int compare canonically.
		for i, e := range out {
			if num, ok := e.(json.Number); ok {
				out[i] = num.String()
			}
		}
		return out
	default:
		return []any{v}
	}
}
