package inputs

import (
	"strconv"
	"sync/atomic"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// This file renders RuleEditor groups as one hierarchical Tree: group
// header rows carry the combinator, leaf rows carry the chip sentences.
// The Tree owns uniform row height, hover/selection washes, keyboard
// navigation, and the drop-gap preview; the editor owns the model the
// rows mirror. Record keys below are the mapping between them.

// Record keys on rule rows. Values are model pointers into the editor's
// live tree; rows are rebuilt on every structural commit, so they never
// outlive the model shape they were built from.
const (
	ruleRowKindKey   = "ruleKind"   // "ruleGroup" | "ruleLeaf"
	ruleRowGroupKey  = "ruleGroup"  // *predicate.Node: the group (header: own; leaf: parent)
	ruleRowParentKey = "ruleParent" // *predicate.Node: containing group (headers only, nil at root)
	ruleRowLeafKey   = "ruleLeaf"   // *predicate.Node: the leaf (leaf rows only)
	ruleRowRootKey   = "ruleRoot"   // bool: header of the model root
)

// RuleTreeMimeBase is the drag payload MIME family for rule leaves. Each
// editor mints its own parameter, so drops across editors never match and
// predicates cannot leak between surfaces sharing a panel.
const RuleTreeMimeBase = "application/x-glimmer-rule-leaf"

var ruleEditorSeq atomic.Int64

// ruleTreeMime mints a per-editor drag MIME so drops across editors
// never match and predicates cannot leak between surfaces sharing a panel.
func ruleTreeMime() string {
	return RuleTreeMimeBase + ";ed=" + strconv.Itoa(int(ruleEditorSeq.Add(1)))
}

// buildRuleTree constructs the editor's Tree: headerless, single stretch
// column, hierarchical reorder, horizontal scroll on narrow hosts.
// Minimal chrome (no row dividers) and no paper box: each chip carries
// its own outlined shell, floating on the host surface like the mockup.
// Grips stay visible (RowDragAlways): rearranging is the point here.
//
// The column is Auto, not Content: it fits the sentence, then shares
// leftover space. That leftover is what the body's delete slot comes out
// of — a Content column would stop at the sentence width and the slot
// would carve 28px out of the value segment instead.
func (e *RuleEditor) buildRuleTree(id string) *Tree {
	tt := NewTree(id)
	tt.HideRoot = true
	tt.SuppressHeader = true
	tt.MinimalChrome = true
	tt.flatSurface = true
	tt.SetDense(true)
	// The editor's indent multiple drives the per-level step; groups never
	// collapse, so rows keep the indent but reserve no caret slot.
	tt.Indent = int(e.IndentMult)
	tt.SuppressCaret = true
	// The cell inset is the grip→content gap (the grip paints flush with
	// its gutter's trailing edge): one GapMult, the same as the gap between
	// rows.
	tt.CellPad = theme.Active().Tokens.Space(e.GapMult)
	tt.SetColumns([]TreeColumn{{Title: "", Sizing: ColumnAuto}})
	tt.OverflowX = OverflowAuto
	tt.RowReorder = RowReorderHierarchical
	tt.RowDragAlways = true
	// Deletable gives every leaf the Tree's hover-only trailing delete
	// (plus keyboard delete) with NoDelete guarding group headers — the
	// mockup shows no resting delete affordance, and a hand-built × in
	// every row would double it. Deletion commits through ruleOnDeleteRow.
	tt.Deletable = true
	tt.SubscribeRowsChanged(func(ev RowsChanged) {
		if ev.Kind == RowsDeleted {
			e.ruleOnDeleteRow(ev.Node)
		}
	})
	tt.CellFor = e.ruleCellFor
	tt.RowPayload = e.ruleRowPayload
	tt.AcceptedRowTypes = []string{e.mime}
	tt.SubscribeRowDrop(e.ruleOnRowDrop)
	return tt
}

// rebuildRuleRows mirrors the model into Tree rows: one header row per
// group (combinator lives there), one row per leaf, hierarchy mirroring
// Args nesting. Fresh nodes every rebuild, all expanded.
func (e *RuleEditor) rebuildRuleRows() {
	// SetRoot drops every cached cell, so the live-leaf table restarts:
	// only cells rebuilt through leafCell below are on screen.
	e.live = map[*predicate.Node]*Condition{}
	root := &TreeNode{Expanded: true}
	if isRuleGroupNode(&e.model) {
		root.Children = []*TreeNode{e.buildGroupRow(&e.model, nil, true)}
	} else {
		root.Children = []*TreeNode{e.buildLeafRow(&e.model, nil)}
	}
	e.tree.SetRoot(root)
	e.tree.Refresh()
	// The cells build lazily on draw, so there is nothing live to equalise
	// yet; leafCell re-runs it as each row materialises.
	e.equaliseConditions()
}

func isRuleGroupNode(n *predicate.Node) bool {
	return n.Op == predicate.OpAnd || n.Op == predicate.OpOr || n.Op == predicate.OpNot
}

// buildGroupRow builds the header row for group: combinator, adders, and
// (off-root) nothing else — deletion rides the leaf affordances and the
// panel. Children mirror Args in order, so display order is evaluation
// order.
func (e *RuleEditor) buildGroupRow(group, parent *predicate.Node, isRoot bool) *TreeNode {
	node := &TreeNode{Expanded: true, NoDelete: true}
	if node.Record == nil {
		node.Record = map[string]any{}
	}
	node.Record[ruleRowKindKey] = "ruleGroup"
	node.Record[ruleRowGroupKey] = group
	node.Record[ruleRowParentKey] = parent
	node.Record[ruleRowRootKey] = isRoot
	args := groupArgs(group)
	for i := range *args {
		child := &(*args)[i]
		if isRuleGroupNode(child) {
			node.Children = append(node.Children, e.buildGroupRow(child, group, false))
		} else {
			node.Children = append(node.Children, e.buildLeafRow(child, group))
		}
	}
	// A rendered group always shows at least its header; empties replant
	// on commit, so a childless header here only ever comes from SetNode.
	return node
}

// buildLeafRow builds one leaf row carrying the leaf pointer.
func (e *RuleEditor) buildLeafRow(leaf, parent *predicate.Node) *TreeNode {
	node := &TreeNode{Expanded: true}
	if node.Record == nil {
		node.Record = map[string]any{}
	}
	node.Record[ruleRowKindKey] = "ruleLeaf"
	node.Record[ruleRowGroupKey] = parent
	node.Record[ruleRowLeafKey] = leaf
	return node
}

// ruleCellFor renders header cells (combinator + adders) and leaf cells
// (the chip sentence). Called once per visible row; results are cached
// per node, and nodes are rebuilt on every structural commit. Every
// cell passes through styleCell so retained descendant rules land on
// the same build path as the widgets — including lazily materialised
// cells a post-refresh walk could never reach.
func (e *RuleEditor) ruleCellFor(node *TreeNode, col int) core.Widget {
	kind, _ := node.Record[ruleRowKindKey].(string)
	if kind == "ruleGroup" {
		cell := e.headerCell(node)
		e.styleCell(cell)
		return cell
	}
	leaf, _ := node.Record[ruleRowLeafKey].(*predicate.Node)
	parent, _ := node.Record[ruleRowGroupKey].(*predicate.Node)
	if leaf == nil {
		return NewLabel(e.nextID()+"-broken", "")
	}
	cell := e.leafCell(leaf, parent)
	e.styleCell(cell)
	return cell
}

// headerCell renders one group header: the All/Any/None switch when the
// group holds 2+ children. Adders live in the bar above the rows
// the tree (and the Inline "+" beside the leaf), not here — the mockup
// keeps the combinator row to the switch alone.
func (e *RuleEditor) headerCell(node *TreeNode) core.Widget {
	group, _ := node.Record[ruleRowGroupKey].(*predicate.Node)
	box := core.NewBaseWidget(e.nextID())
	box.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(e.GapMult)))
	box.SetStretch(1, 0)
	if group != nil && len(*groupArgs(group)) > 1 {
		combinators := []string{"All", "Any", "None"}
		tg := NewSegmentedGroup(e.nextID(), combinators...)
		tg.StyleRole = ruleRoleCombinator
		tg.SetSize(theme.ButtonSizeSmall)
		cur := e.combinatorFor(group)
		for i, opt := range combinators {
			if opt == cur {
				tg.SetActive(i)
			}
		}
		gg := group
		tg.SubscribeChanged(func(idx int) {
			if idx < 0 || idx >= len(combinators) {
				return
			}
			e.applyCombinator(gg, combinators[idx])
		})
		box.AddChild(tg)
	}
	// An empty header (a single-child group shows no toggle) takes no
	// floor: it stays the row's sliver rather than claiming a full pitch.
	if len(box.Children()) > 0 {
		e.refloorCell(box, nil)
	}
	return box
}

// appendCondition appends a blank leaf to the root group, wrapping a
// lone-leaf model into an And group first. The Full footer and the
// Inline "+" share it.
func (e *RuleEditor) appendCondition() {
	if e.accessRead() {
		return
	}
	if isRuleGroupNode(&e.model) {
		args := groupArgs(&e.model)
		*args = append(*args, predicate.Node{Op: predicate.OpEq})
	} else {
		old := e.model
		e.model = predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{old, {Op: predicate.OpEq}}}
	}
	e.refresh()
	e.fire()
}

// appendGroup appends a nested group (with its own blank leaf) to
// the root, wrapping a lone-leaf model the same way. The nested group
// takes the opposite combinator of its parent, so it always means
// something: same-operator nesting renders a second, redundant
// combinator row for one flat list, and Normalize below would lift it
// straight back out. A lone leaf wraps into an All of the leaf and an
// Any subgroup, matching the mockup's Title-plus-nested-Any shape.
func (e *RuleEditor) appendGroup() {
	if e.accessRead() {
		return
	}
	nestedOp := predicate.OpOr
	switch rootOp(e.model) {
	case predicate.OpOr:
		nestedOp = predicate.OpAnd
	}
	nested := predicate.Node{Op: nestedOp, Args: []predicate.Node{{Op: predicate.OpEq}}}
	if isRuleGroupNode(&e.model) {
		args := groupArgs(&e.model)
		*args = append(*args, nested)
	} else {
		old := e.model
		e.model = predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{old, nested}}
	}
	e.model = predicate.Normalize(e.model)
	e.refresh()
	e.fire()
}

// rootOp reports the root's effective combinator for nesting decisions:
// Or stays Or, a None root combines its inner leaves with Any, and
// anything else (And, or a lone leaf wrapping into one) reads as All.
func rootOp(n predicate.Node) string {
	if n.Op == predicate.OpOr || n.Op == predicate.OpNot {
		return predicate.OpOr
	}
	return predicate.OpAnd
}

// adderBar builds the add actions above the rows, right-aligned: the Tree's
// own pattern, whose Add row action sits in a top band over its rows as a
// Small Text group with a leading plus. Adding is chrome over the list, not
// a row inside it, so the actions carry no outline and never compete with
// the chips. They act on the root group, the level guards and filters
// actually edit. withGroup adds "Add group" (Full density); the funnel
// popover (Panel) offers "Add condition" only, which grows a second leaf
// and with it the combinator.
func (e *RuleEditor) adderBar(withGroup bool) *ButtonGroup {
	bar := NewButtonGroup(e.nextID(), theme.ButtonText)
	bar.StyleRole = ruleRoleAdder
	bar.SetSize(theme.ButtonSizeSmall)
	bar.Gap = theme.Active().Tokens.Space(1)
	bar.SetStretch(1, 0)
	bar.AddSpacer() // pins the actions to the trailing edge
	add := bar.AddActionButton(e.nextID(), "Add condition", func() { e.appendCondition() })
	add.SetStartIcon(theme.IconAdd)
	if withGroup {
		grp := bar.AddActionButton(e.nextID(), "Add group", func() { e.appendGroup() })
		grp.SetStartIcon(theme.IconAdd)
	}
	return bar
}

// groupArgs resolves the child list a group's add/delete commits act
// on. None-groups (Not wrapping a single Or) keep children in Arg.Args,
// not Args — appending to Args on one would fork a second, invisible
// child list the display never mirrors.
func groupArgs(group *predicate.Node) *[]predicate.Node {
	if group.Op == predicate.OpNot && group.Arg != nil {
		return &group.Arg.Args
	}
	return &group.Args
}

// groupLeafIndex locates leaf in group's DISPLAYED children (groupArgs,
// so None-group leaves resolve instead of missing). -1 when absent.
func groupLeafIndex(group, leaf *predicate.Node) int {
	if group == nil || leaf == nil {
		return -1
	}
	args := groupArgs(group)
	for i := range *args {
		if &(*args)[i] == leaf {
			return i
		}
	}
	return -1
}

// groupContainsLeaf reports whether leaf is one of group's displayed children.
func groupContainsLeaf(group, leaf *predicate.Node) bool {
	return groupLeafIndex(group, leaf) >= 0
}

// modelNodePath locates target in the displayed tree as child indices from
// the root, following groupArgs so None-group children resolve. A nil path
// is the root itself.
func modelNodePath(root, target *predicate.Node) ([]int, bool) {
	if root == target {
		return nil, true
	}
	if !isRuleGroupNode(root) {
		return nil, false
	}
	args := groupArgs(root)
	for i := range *args {
		if p, ok := modelNodePath(&(*args)[i], target); ok {
			return append([]int{i}, p...), true
		}
	}
	return nil, false
}

// nodeAtPath walks an index path from the root. Nil when the path leaves
// the displayed tree.
func nodeAtPath(root *predicate.Node, path []int) *predicate.Node {
	n := root
	for _, i := range path {
		if !isRuleGroupNode(n) {
			return nil
		}
		args := groupArgs(n)
		if i < 0 || i >= len(*args) {
			return nil
		}
		n = &(*args)[i]
	}
	return n
}

// equalNodePaths reports whether two index paths name the same node.
func equalNodePaths(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// isPathPrefix reports whether a is a strict prefix of b: b nests past a,
// so a removal inside a shifts b's next component down when it sat below
// the removed leaf.
func isPathPrefix(a, b []int) bool {
	if len(a) >= len(b) {
		return false
	}
	return equalNodePaths(a, b[:len(a)])
}

// ruleOnDeleteRow commits the Tree's delete affordance (hover ✕,
// keyboard): splices the leaf out of its group, replants an emptied
// group with a blank leaf so the model stays emittable, and publishes.
// Group headers never reach here (NoDelete); an unknown row is a no-op.
func (e *RuleEditor) ruleOnDeleteRow(n *TreeNode) {
	if e.accessRead() {
		return
	}
	if n == nil {
		return
	}
	leaf, _ := n.Record[ruleRowLeafKey].(*predicate.Node)
	group, _ := n.Record[ruleRowGroupKey].(*predicate.Node)
	if leaf == nil || group == nil || !e.modelContains(group) {
		return
	}
	args := groupArgs(group)
	idx := -1
	for i := range *args {
		if &(*args)[i] == leaf {
			idx = i
			break
		}
	}
	if idx < 0 {
		return
	}
	*args = append((*args)[:idx], (*args)[idx+1:]...)
	if len(*args) == 0 {
		*args = []predicate.Node{{Op: predicate.OpEq}}
	}
	e.refresh()
	e.fire()
}

// ruleRowPayload offers single leaf rows for dragging. Headers never
// drag (group moves are out of scope), and neither does anything when the
// model root is a lone leaf (nothing to reorder against).
func (e *RuleEditor) ruleRowPayload(set []*TreeNode) *dnd.Payload {
	if e.accessRead() {
		return nil
	}
	if len(set) != 1 {
		return nil
	}
	rec := set[0].Record
	if rec[ruleRowKindKey] != "ruleLeaf" {
		return nil
	}
	if !isRuleGroupNode(&e.model) {
		return nil
	}
	return &dnd.Payload{Type: e.mime, Data: set[0]}
}

// ruleOnRowDrop commits a leaf drop: resolves the target to a group and
// slot, splices the model, replants emptied groups, and publishes.
// Dropping onto a leaf means after it (leaves cannot parent); dropping
// onto a header appends to that group.
//
// The splice runs on a deep copy addressed by index paths, not by the row
// records' node pointers: removing a leaf shifts its later siblings to new
// addresses, so a target pointer captured before the removal can dangle
// and the move silently loses the leaf.
func (e *RuleEditor) ruleOnRowDrop(ev *RowDropEvent) {
	if e.accessRead() {
		return
	}
	dragged, ok := ev.Payload.(*TreeNode)
	if !ok || dragged == nil {
		return
	}
	drec := dragged.Record
	if drec[ruleRowKindKey] != "ruleLeaf" {
		return
	}
	sleaf, _ := drec[ruleRowLeafKey].(*predicate.Node)
	sgroup, _ := drec[ruleRowGroupKey].(*predicate.Node)
	if sleaf == nil || sgroup == nil || !e.modelContains(sgroup) || !groupContainsLeaf(sgroup, sleaf) {
		return
	}
	tgroup, tindex, ok := e.dropTargetSlot(ev.Target, ev.Zone)
	if !ok {
		return
	}
	sidx := groupLeafIndex(sgroup, sleaf)
	if sidx < 0 {
		return
	}
	sgroupPath, ok := modelNodePath(&e.model, sgroup)
	if !ok {
		return
	}
	tgroupPath, ok := modelNodePath(&e.model, tgroup)
	if !ok {
		return
	}
	if equalNodePaths(sgroupPath, tgroupPath) && (sidx == tindex || sidx+1 == tindex) {
		ev.Accepted = true
		return
	}
	// Capture before mutating: removal shifts the backing array in place,
	// so reading through the pointer afterwards aliases the wrong leaf.
	moved := *sleaf
	model := copyPredicateNode(e.model)
	sg := nodeAtPath(&model, sgroupPath)
	sargs := groupArgs(sg)
	*sargs = append((*sargs)[:sidx], (*sargs)[sidx+1:]...)
	if len(*sargs) == 0 {
		*sargs = []predicate.Node{{Op: predicate.OpEq}}
	}
	// The removal shifted every path through the source group: a target
	// below the removed leaf moves up one, whether it is the same group
	// or a group nested past it.
	if equalNodePaths(sgroupPath, tgroupPath) {
		if sidx < tindex {
			tindex--
		}
	} else if isPathPrefix(sgroupPath, tgroupPath) && tgroupPath[len(sgroupPath)] > sidx {
		adj := append([]int(nil), tgroupPath...)
		adj[len(sgroupPath)]--
		tgroupPath = adj
	}
	tg := nodeAtPath(&model, tgroupPath)
	if tg == nil {
		return
	}
	targs := groupArgs(tg)
	if tindex < 0 {
		tindex = 0
	}
	if tindex > len(*targs) {
		tindex = len(*targs)
	}
	*targs = append(*targs, predicate.Node{})
	copy((*targs)[tindex+1:], (*targs)[tindex:])
	(*targs)[tindex] = moved
	e.model = model
	e.refresh()
	e.fire()
	ev.Accepted = true
}

// dropTargetSlot resolves a drop target row and zone to a group and
// insertion slot. A nil target appends to the model root group.
func (e *RuleEditor) dropTargetSlot(target *TreeNode, zone RowDropZone) (*predicate.Node, int, bool) {
	if !isRuleGroupNode(&e.model) {
		return nil, 0, false
	}
	if target == nil {
		return &e.model, len(*groupArgs(&e.model)), true
	}
	rec := target.Record
	switch rec[ruleRowKindKey] {
	case "ruleGroup":
		group, _ := rec[ruleRowGroupKey].(*predicate.Node)
		if group == nil || !e.modelContains(group) {
			return nil, 0, false
		}
		if zone == RowDropInto {
			return group, len(*groupArgs(group)), true
		}
		parent, _ := rec[ruleRowParentKey].(*predicate.Node)
		if parent == nil {
			if zone == RowDropBefore {
				return &e.model, 0, true
			}
			return &e.model, len(*groupArgs(&e.model)), true
		}
		idx := modelGroupIndex(parent, group)
		if idx < 0 {
			return nil, 0, false
		}
		if zone == RowDropAfter {
			idx++
		}
		return parent, idx, true
	default: // leaf rows (and anything unmarked): siblings, Into reads as After
		group, _ := rec[ruleRowGroupKey].(*predicate.Node)
		leaf, _ := rec[ruleRowLeafKey].(*predicate.Node)
		if group == nil || leaf == nil || !e.modelContains(group) {
			return nil, 0, false
		}
		idx := groupLeafIndex(group, leaf)
		if idx < 0 {
			return nil, 0, false
		}
		if zone == RowDropAfter || zone == RowDropInto {
			idx++
		}
		return group, idx, true
	}
}

// modelContains reports whether group is live in the editor's model.
func (e *RuleEditor) modelContains(group *predicate.Node) bool {
	if group == nil {
		return false
	}
	if group == &e.model {
		return true
	}
	found := false
	var walk func(n *predicate.Node)
	walk = func(n *predicate.Node) {
		for i := range n.Args {
			if &n.Args[i] == group {
				found = true
				return
			}
			walk(&n.Args[i])
		}
		if n.Arg != nil {
			// None-groups nest their children one level down.
			walk(n.Arg)
		}
	}
	walk(&e.model)
	return found
}

// modelLeafIndex locates a node among a group's RAW Args children — the
// right lookup for child groups nested in a parent (a None node itself
// sits in its parent's Args; only its own children live elsewhere). Leaf
// lookups must use groupLeafIndex instead, which follows the displayed
// children.
func modelLeafIndex(group, leaf *predicate.Node) int {
	if group == nil || leaf == nil {
		return -1
	}
	for i := range group.Args {
		if &group.Args[i] == leaf {
			return i
		}
	}
	return -1
}

// ruleMessageUnits is the message field's fixed width in Space units
// (200px): empty or filled, every row's box is the same width.
const ruleMessageUnits = 50

// equaliseConditions gives every live leaf Condition the same width: the
// widest natural Condition width in the editor, floored onto each Condition
// (a Condition floored wider stretches its field/operator/value segments
// evenly). Equal widths are what line the message boxes up in one column.
//
// Hand-rolled layout, called from several places (rebuildRuleRows, leafCell,
// the Condition and message change handlers, SyncOptions), because the Tree
// has one ColumnAuto column: the proper answer — the message as a second
// Tree column — is blocked by a framework bug where a TextInput returned
// from CellFor for a second column is laid out but never drawn. Delete this
// when that bug is fixed and the message becomes a column.
func (e *RuleEditor) equaliseConditions() {
	if e.tree != nil && len(e.tree.columns) > 0 && len(e.live) == 0 {
		if e.tree.columns[0].MinWidth != 0 {
			e.tree.columns[0].MinWidth = 0
			e.tree.staleColumnWidths()
		}
		return
	}
	if len(e.live) == 0 {
		return
	}
	w := 0
	for _, cond := range e.live {
		// Reset the floor first so a sentence that got shorter lets the
		// group shrink again (assign, do not ratchet).
		cond.Hints.Min.W = 0
		if got := cond.Measure(render.Constraints{MaxW: 4096}).W; got > w {
			w = got
		}
	}
	maxBox := 0
	for _, cond := range e.live {
		cond.Hints.Min.W = w
		if box, ok := cond.Base().Parent().(*core.BaseWidget); ok {
			e.refloorCell(box, cond)
			if box.Hints.Min.W > maxBox {
				maxBox = box.Hints.Min.W
			}
		}
	}
	// Floor the single Tree column at the widest leaf row (plus its lead and
	// padding; the trailing delete slot is reserved outside every column, see
	// Tree.trailingReserveW) so a narrow host
	// scrolls horizontally instead of crushing the rows. The Tree probes
	// only the first visible cell for its content floor and the header
	// carries none, so without this the column would shrink to the viewport
	// and clip the fixed-width message boxes.
	if e.tree != nil && len(e.tree.columns) > 0 && maxBox > 0 {
		floor := maxBox + 2*e.tree.cellPad() + e.tree.maxCol0Lead()
		if e.tree.columns[0].MinWidth != floor {
			e.tree.columns[0].MinWidth = floor
			e.tree.staleColumnWidths()
		}
	}
}

// leafCell renders one leaf as a composed Condition plus the editor-owned
// chrome around it: the denial-message box (Full density with allowMsg)
// and the Inline "+" that grows the rule in place. The field/operator/
// value sentence itself — states, carry-over, validation, caption — is the
// Condition widget's job, not a second copy of it. The row itself is
// transparent — the Tree scrolls narrow hosts horizontally, so the row
// never wraps — uniform height by construction. The drag grip lives in
// the Tree's leading gutter and deletion rides the Tree's hover/keyboard
// affordance: the row carries neither.
func (e *RuleEditor) leafCell(n, parent *predicate.Node) core.Widget {
	box := core.NewBaseWidget(e.nextID())
	// Centered at natural heights: the row carries one GapMult of breathing
	// room (see refloorCell), so top-alignment left the hover wash hanging
	// below the chip; centering splits the slack above/below it.
	bl := layout.NewHorizontalLayout(theme.Active().Tokens.Space(e.GapMult))
	bl.CrossAlign = core.AlignCenter
	box.SetLayout(bl)
	// No shell and full stretch: the row fills the column width (a box
	// around the row would double the condition's border), floored at the
	// Condition plus the fixed-width message field when one is present — a
	// narrow host scrolls the Tree horizontally instead of crushing the
	// boxes (see refloorCell).
	box.SetStretch(1, 0)
	cond := NewCondition(e.nextID(), e.schema, *n)
	cond.SetSegmentRoles(ConditionSegmentRoles{
		Field:    ruleRoleField,
		Operator: ruleRoleOperator,
		Value:    ruleRoleValue,
	})
	if e.optSrc != nil {
		cond.SetOptionSource(e.optSrc)
	}
	if len(e.valSrcs) > 0 {
		cond.SetValueSources(e.valSrcs)
	}
	if e.live == nil {
		e.live = map[*predicate.Node]*Condition{}
	}
	e.live[n] = cond
	ln := n
	cond.SubscribeChanged(func(ev ConditionChangeEvent) {
		if e.accessRead() {
			return
		}
		// Write through the model pointer: the Tree row records alias
		// this node, so structural commits (delete, drop, combinator)
		// keep seeing the edited leaf. Msg rides along untouched —
		// the condition never edits it. No refresh: value edits must
		// not steal focus (same cells stay), and structural edits
		// rebuild inside the condition itself. But the edit may have
		// resized the row (picked field, new caption), so drop the
		// tree's measurement caches — otherwise the row keeps the
		// column width and row spacing measured before the edit and
		// clips or overlaps its neighbours.
		*ln = copyPredicateNode(ev.Node)
		e.refloorCell(box, cond)
		e.equaliseConditions()
		e.tree.invalidateCellMetrics()
		e.fire()
	})
	box.AddChild(cond)
	if e.allowMsg && e.density == RuleFull {
		msg := NewTextInput(e.nextID())
		msg.StyleRole = ruleRoleMessage
		msg.SetVariant(theme.TextInputOutlined)
		msg.SetSize(theme.TextInputSizeSmall)
		// The label names what the text is even once it is filled in; the
		// placeholder says when it is used.
		msg.SetLabel("Log message")
		msg.SetPlaceholder("message if blocked")
		msg.SetText(n.Msg)
		// The note keeps one stable width, empty or filled, so every row's
		// message box starts at the same x: Space(ruleMessageUnits) wide,
		// never hugging its text and never shrinking.
		msgW := theme.Active().Tokens.Space(ruleMessageUnits)
		msg.Hints.Min.W = msgW
		msg.Hints.Max.W = msgW
		ln := n
		msg.SubscribeChanged(func(s string) {
			if e.accessRead() {
				return
			}
			ln.Msg = s
			e.refloorCell(box, cond)
			e.equaliseConditions()
			e.tree.invalidateCellMetrics()
			e.fire()
		})
		box.AddChild(msg)
	}
	if e.density == RuleInline {
		// The Inline "+" grows the rule in place: a blank leaf beside
		// this one (wrapping a lone leaf into a group when needed). An
		// icon-only Small button, no text glyph, so the row keeps the
		// condition's height.
		plus := NewButton(e.nextID(), "")
		plus.StyleRole = ruleRoleAdder
		plus.SetVariant(theme.ButtonIcon)
		plus.SetStartIcon(theme.IconAdd)
		plus.SetSize(theme.ButtonSizeSmall)
		plus.SetTooltip("Add condition")
		plus.SubscribeClicked(func() {
			if e.accessRead() {
				return
			}
			e.appendCondition()
		})
		box.AddChild(plus)
	}
	e.refloorCell(box, cond)
	e.equaliseConditions()
	return box
}

// refloorCell sets the cell's readability floor so Tree columns never
// squeeze the sentence below legibility (ComboBox draws past crushed
// bounds): the Condition's natural width — widened to the equalised group
// width by equaliseConditions — plus one editor gap plus the fixed message
// width when the cell carries a message field, and one editor gap of
// breathing room below the content, so a row sits at chip height + GapMult.
// Called at build and after value/message edits, which can outgrow the
// previous floor. The height floor re-derives from the unclamped natural
// height each time, so a caption that cleared does not ratchet the row
// taller. A nil condition (a header cell) floors the height only.
func (e *RuleEditor) refloorCell(box *core.BaseWidget, cond *Condition) {
	if cond != nil {
		w := cond.Measure(render.Constraints{MaxW: 4096}).W
		if ruleCellMessage(box) != nil {
			w += theme.Active().Tokens.Space(e.GapMult) + theme.Active().Tokens.Space(ruleMessageUnits)
		}
		box.Hints.Min.W = w
	}
	gap := theme.Active().Tokens.Space(e.GapMult)
	box.Hints.Min.H = 0
	box.Hints.Min.H = box.Measure(render.Constraints{MaxW: 4096}).H + gap
}

// ruleCellMessage returns the leaf cell's message TextInput, if it has one.
func ruleCellMessage(box *core.BaseWidget) *TextInput {
	for _, ch := range box.Children() {
		if ti, ok := ch.(*TextInput); ok && ti.Base().StyleRole == ruleRoleMessage {
			return ti
		}
	}
	return nil
}

func modelGroupIndex(parent, group *predicate.Node) int {
	return modelLeafIndex(parent, group)
}
