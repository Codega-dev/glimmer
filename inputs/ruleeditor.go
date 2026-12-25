package inputs

import (
	"fmt"
	"strings"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// RuleDensity selects how much chrome a RuleEditor shows. One widget,
// four densities — variants, not separate widgets.
type RuleDensity int

const (
	RuleCollapsed RuleDensity = iota
	RuleInline
	RulePanel
	RuleFull
)

// RuleEditor edits one predicate tree as chip sentences in group rails
// with an All/Any/None combinator. Each leaf is a composed Condition —
// the field/operator/value sentence, its states and its validation live
// there, not in a second copy here. The editor owns the group rails, the
// combinator, drag-and-drop between groups, and the Full-density message
// boxes and adders. It composes Condition, Tree, Label, Button,
// ButtonGroup (Segmented) and Separator — no custom painting for shells,
// dividers or rails.
//
// Generated children carry StyleRoles ("rule-field", "rule-operator",
// "rule-value", "rule-message", "rule-adder", "rule-combinator") so a
// variant's Descendants list styles them without touching this code;
// the leaf roles are forwarded into each composed Condition, and the
// Full variant pins the mockup look that way. Roles are matched
// exactly — a variant naming any other role styles nothing.
//
// **invariant:** the rendered tree always matches the model; structural
// edits rebuild, text edits mutate in place so focus survives typing.
// **invariant:** every group holds at least one child; deleting the last
// plants a blank leaf so the model is always emittable.
// **invariant:** a leaf's operand editor matches its operator arity —
// the Condition enforces it, so empty/not_empty show no value field.
// **invariant:** the message field exists only when allowMsg is true.
type RuleEditor struct {
	*core.BaseWidget

	model    predicate.Node
	schema   predicate.Schema
	density  RuleDensity
	allowMsg bool
	seq      int
	mime     string
	tree     *Tree
	// lastAccessInit / lastAccessRead track the effective access the
	// view was last refreshed at, so Layout refreshes on a change.
	lastAccessInit bool
	lastAccessRead bool

	// schemaName is the registered name the schema was set by — the form a
	// glimmer file writes ("" when the schema was set as a value or never
	// named). SetSchemaName writes it; SetSchema clears it (a value replaces
	// a name).
	schemaName string

	// optSrc is the live value list behind the schema's refs, forwarded to
	// every leaf Condition. Arrival never rewrites the model - SyncOptions
	// rebuilds value segments around stored values instead.
	optSrc predicate.OptionSource
	// valSrcs are the live widget outputs offered as leaf values, forwarded
	// the same way.
	valSrcs []ValueSource
	// live tracks the materialized leaf Conditions by their model pointer,
	// so SetSchema/SetOptionSource/SyncOptions reach exactly the cells on
	// screen. Reset by rebuildRuleRows: SetRoot drops every cached cell,
	// so anything not re-registered through leafCell is gone.
	live map[*predicate.Node]*Condition

	// descendantRules is the retained variant Descendants list, applied
	// to every built cell (cells rebuild on structural commits, so a
	// one-shot application would not stick). Set through
	// SetDescendantRules — directly, or by catalog.ApplyVariant on a
	// variant carrying Descendants.
	descendantRules []catalog.DescendantRule

	changed core.Publisher[predicate.Node]

	Fill       theme.ColorValue
	ChipFill   theme.ColorValue
	ChipBorder theme.ColorValue
	RailColor  theme.ColorValue
	TextColor  theme.ColorValue
	MutedColor theme.ColorValue

	// IndentMult is the rule tree's per-level nesting indent in Space
	// units, wired to the Tree's Indent (whole multiples). GapMult is the
	// editor's one spacing rhythm: the gap between rows, between a row's
	// chips, before the adder row, and between the drag grip and the row's
	// content (the Tree's cell inset) — so the grip sits as far from its
	// sentence as one line sits from the next. The default is
	// theme.GapUnitTight (1 Space unit, 4 px at base 4); a whole-multiple
	// default keeps rows on the 4 px grid.
	IndentMult float64
	GapMult    float64
}

// accessRead reports whether the editor's effective access is AccessRead.
func (e *RuleEditor) accessRead() bool {
	return core.EffectiveAccess(e) == core.AccessRead
}

// Layout refreshes the view when effective access changed since the last
// layout, so a parent's SetAccess reaches the editor through its normal
// frame without the host touching internals.
func (e *RuleEditor) Layout(r render.Rect) {
	read := e.accessRead()
	if !e.lastAccessInit || read != e.lastAccessRead {
		// Refresh on first layout too: construction ran refresh() while
		// the editor was parentless (write access), so mounting under
		// an already-read parent must switch to the read layout here.
		e.refresh()
	}
	e.lastAccessInit, e.lastAccessRead = true, read
	e.BaseWidget.Layout(r)
}

// NewRuleEditor builds the editor over init (blank leaf when empty) at
// RulePanel density; SetVariant picks another. Redundant same-operator
// nesting normalizes away on the way in, so a loaded tree can never open
// showing back-to-back combinators for one flat list. At AccessRead the
// sentence still shows, but no chip opens an editor and nothing can be
// added or removed.
func NewRuleEditor(id string, schema predicate.Schema, init predicate.Node) *RuleEditor {
	if init.Op == "" {
		init = predicate.Node{Op: predicate.OpEq}
	}
	e := &RuleEditor{
		BaseWidget: core.NewBaseWidget(id),
		model:      predicate.Normalize(init), schema: schema, density: RulePanel,
		mime:       ruleTreeMime(),
		IndentMult: 3, GapMult: theme.GapUnitTight,
	}
	e.Build()
	e.refresh()
	// Seed the remembered access from the parent chain at construction
	// so a first Layout under an already-read parent sees the read
	// layout, not a stale write one.
	e.lastAccessInit, e.lastAccessRead = true, e.accessRead()
	return e
}

// Build creates the static shell; refresh fills it from the model.
func (e *RuleEditor) Build() {
	e.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(e.GapMult)))
	e.SetStretch(1, 0)
	e.clearView()
}

// clearView empties the rendered children: the cached rule tree is detached
// so it can be re-attached live, while everything else (an ephemeral
// collapsed label) is torn down terminally.
func (e *RuleEditor) clearView() {
	for _, ch := range append([]core.Widget(nil), e.Base().Children()...) {
		if e.tree != nil && ch == core.Widget(e.tree) {
			e.DetachChild(ch)
		} else {
			e.RemoveChild(ch)
		}
	}
}

// Node reports the edited tree as a deep copy.
func (e *RuleEditor) Node() predicate.Node { return copyPredicateNode(e.model) }

func copyPredicateNode(n predicate.Node) predicate.Node {
	out := n
	if n.Args != nil {
		out.Args = make([]predicate.Node, len(n.Args))
		for i, a := range n.Args {
			out.Args[i] = copyPredicateNode(a)
		}
	}
	if n.Arg != nil {
		c := copyPredicateNode(*n.Arg)
		out.Arg = &c
	}
	if vs, ok := n.Val.([]string); ok {
		out.Val = append([]string(nil), vs...)
	}
	if vs, ok := n.Val.([]any); ok {
		out.Val = append([]any(nil), vs...)
	}
	return out
}

// SetNode reseeds the tree silently and rebuilds. Redundant nesting
// normalizes away like a fresh build.
func (e *RuleEditor) SetNode(n predicate.Node) {
	if n.Op == "" {
		n = predicate.Node{Op: predicate.OpEq}
	}
	e.model = predicate.Normalize(n)
	e.refresh()
}

// SetPredicateText reseeds the tree from canonical predicate text, silently
// (no Changed). Text that does not parse, and "", seed a blank leaf.
func (e *RuleEditor) SetPredicateText(text string) {
	trimmed := strings.TrimSpace(text)
	n, err := predicate.Parse(trimmed, nil)
	if err != nil || trimmed == "" {
		n = predicate.Node{Op: predicate.OpEq}
	}
	e.SetNode(n)
}

// PredicateText returns the edited tree as canonical predicate text.
func (e *RuleEditor) PredicateText() string { return e.Node().Canonical() }

// SetSchema swaps the schema every leaf edits against, forwarding to the
// materialized leaves; later cells build against it too. Stored leaves are
// kept and re-checked, never rewritten. A value replaces a name: schemaName
// is cleared.
func (e *RuleEditor) SetSchema(s predicate.Schema) {
	e.schema = s
	e.schemaName = ""
	for _, cond := range e.live {
		cond.SetSchema(s)
	}
}

// SetSchemaName points the editor at a registered schema
// (predicate.RegisterSchema), so a glimmer file can name one by text. An
// unknown name leaves the schema and the name unchanged.
func (e *RuleEditor) SetSchemaName(name string) {
	s, ok := predicate.LookupSchema(name)
	if !ok {
		return
	}
	e.SetSchema(s)
	e.schemaName = name
}

// SchemaName returns the registered name the schema was set by, "" when it
// was set as a value or never named.
func (e *RuleEditor) SchemaName() string { return e.schemaName }

// SetOptionSource attaches the live value list behind the schema's refs,
// forwarding to the materialized leaves; later cells pick it up at build.
func (e *RuleEditor) SetOptionSource(src predicate.OptionSource) {
	e.optSrc = src
	for _, cond := range e.live {
		cond.SetOptionSource(src)
	}
}

// SetValueSources offers live widget outputs as leaf values, forwarding to
// the materialized leaves; later cells pick them up at build. A picked one
// stores {"widget","field"} as the leaf value; the host resolves it.
func (e *RuleEditor) SetValueSources(srcs []ValueSource) {
	e.valSrcs = append([]ValueSource(nil), srcs...)
	for _, cond := range e.live {
		cond.SetValueSources(e.valSrcs)
	}
}

// SyncOptions re-reads the option source in every materialized leaf,
// rebuilding only value segments whose list changed. Reports whether any
// leaf rebuilt. Hosts call it after the source's Poll names changed refs;
// leaves whose list is unchanged are untouched, so focus survives.
func (e *RuleEditor) SyncOptions() bool {
	synced := false
	for _, cond := range e.live {
		if cond.SyncOptions() {
			synced = true
			if box, ok := cond.Base().Parent().(*core.BaseWidget); ok {
				e.refloorCell(box, cond)
			}
		}
	}
	if synced {
		e.equaliseConditions()
	}
	if synced && e.tree != nil {
		e.tree.invalidateCellMetrics()
		e.Repaint()
	}
	return synced
}

// Variant reports the editor's density.
func (e *RuleEditor) Variant() RuleDensity { return e.density }

// SetVariant switches the density and rebuilds the rows. It returns e so a
// construction can chain it: NewRuleEditor(…).SetVariant(RuleFull).
func (e *RuleEditor) SetVariant(d RuleDensity) *RuleEditor {
	e.density = d
	e.refresh()
	return e
}

func (e *RuleEditor) densityName() string {
	switch e.density {
	case RuleCollapsed:
		return "Collapsed"
	case RuleInline:
		return "Inline"
	case RuleFull:
		return "Full"
	default:
		return "Panel"
	}
}

func (e *RuleEditor) setDensityName(s string) {
	switch s {
	case "Collapsed":
		e.SetVariant(RuleCollapsed)
	case "Inline":
		e.SetVariant(RuleInline)
	case "Full":
		e.SetVariant(RuleFull)
	default:
		e.SetVariant(RulePanel)
	}
}

// StyleRoles tag generated children for variant descendant styling.
// A variant's Descendants list names these roles — never widget IDs,
// which are minted per build and unstable across refreshes.
const (
	ruleRoleField      = "rule-field"
	ruleRoleOperator   = "rule-operator"
	ruleRoleValue      = "rule-value"
	ruleRoleMessage    = "rule-message"
	ruleRoleAdder      = "rule-adder"
	ruleRoleCombinator = "rule-combinator"
)

// SetDescendantRules retains rules for every built cell and styles
// current children now. Implements catalog.DescendantStyler, so
// catalog.ApplyVariant delivers a variant's Descendants here — and, by
// re-applying at ruleCellFor time, the styling survives the structural
// rebuilds that replace every child on each commit.
func (e *RuleEditor) SetDescendantRules(rules []catalog.DescendantRule) {
	e.descendantRules = append([]catalog.DescendantRule(nil), rules...)
	e.refresh()
}

// styleCell applies the retained descendant rules to one freshly built
// cell subtree. Called by ruleCellFor for headers and leaves alike, so
// styling lands on the same build path as the widgets themselves —
// including cells the Tree materialises lazily, which a post-refresh
// walk could never reach.
func (e *RuleEditor) styleCell(cell core.Widget) {
	if len(e.descendantRules) == 0 {
		return
	}
	// Registration validation makes apply-time failure unreachable for
	// registered variants; hand-built rule lists degrade to unstyled
	// children rather than a broken editor, so the error is dropped by
	// design — refresh has no channel for it.
	_ = catalog.ApplyDescendantStyles(cell, e.descendantRules)
}

// SetAllowMsg declares whether denial messages are a concept here.
func (e *RuleEditor) SetAllowMsg(v bool) {
	e.allowMsg = v
	e.refresh()
}

// Summary renders the collapsed one-line reading.
func (e *RuleEditor) Summary() string {
	return predicate.SummarizeWithSchema(e.model, e.schema)
}

// Complete reports whether every leaf names a field.
func (e *RuleEditor) Complete() bool {
	complete := true
	var walk func(n predicate.Node)
	walk = func(n predicate.Node) {
		switch n.Op {
		case predicate.OpAnd, predicate.OpOr:
			for _, a := range n.Args {
				walk(a)
			}
		case predicate.OpNot:
			if n.Arg != nil {
				walk(*n.Arg)
			} else {
				complete = false
			}
		default:
			if strings.TrimSpace(n.Ref) == "" {
				complete = false
			}
		}
	}
	walk(e.model)
	return complete
}

// CommitPendingText settles every composed leaf Condition (free-solo value
// combos commit pending trigger text, closed combos revert to committed),
// so a commit button pressed with typed text reads what the user sees.
// Call before Node when committing (Apply); edits publish normally.
func (e *RuleEditor) CommitPendingText() {
	if e.tree == nil {
		return
	}
	var walk func(w core.Widget)
	walk = func(w core.Widget) {
		if c, ok := w.(*Condition); ok {
			c.CommitPendingText()
		}
		for _, ch := range w.Children() {
			walk(ch)
		}
	}
	walk(e.tree)
}

// SubscribeChanged registers fn for every edit.
func (e *RuleEditor) SubscribeChanged(fn func(predicate.Node)) func() {
	return e.changed.Subscribe(fn)
}

// AcceptsChildren reports false: children mirror the model.
func (e *RuleEditor) AcceptsChildren() bool { return false }

func (e *RuleEditor) fire() {
	if e.accessRead() {
		return
	}
	e.changed.Publish(e.Node())
}

func (e *RuleEditor) nextID() string {
	e.seq++
	return fmt.Sprintf("%s-w%d", e.ID(), e.seq)
}

// refresh rebuilds the view from the model: a collapsed sentence, or
// the rule Tree with rows mirrored from the predicate tree.
func (e *RuleEditor) refresh() {
	e.clearView()
	if e.accessRead() && e.density != RuleCollapsed {
		e.refreshReadOnly()
		return
	}
	if e.density == RuleCollapsed {
		lbl := NewLabel(e.nextID(), e.Summary())
		lbl.Truncate = TruncateEllipsis
		e.AddChild(lbl)
		return
	}
	if e.tree == nil {
		e.tree = e.buildRuleTree(e.ID() + "-tree")
	}
	// The tree is rebuilt from the model below; keep its indent and its
	// grip→content inset on the editor's multiples so a variant retune
	// lands without rebuilding it.
	e.tree.Indent = int(e.IndentMult)
	e.tree.CellPad = theme.Active().Tokens.Space(e.GapMult)
	if vl, ok := e.LayoutEngine().(*layout.VerticalLayout); ok {
		vl.Spacing = theme.Active().Tokens.Space(e.GapMult)
	}
	// The add actions sit above the rows, like the Tree's own Add row.
	// The funnel popover (Panel) grows instead of switching modes: one leaf
	// is the whole popover, and Add condition reveals the combinator by
	// growing a second leaf. Group nesting stays a Full-density affordance.
	if e.density == RuleFull || e.density == RulePanel {
		bar := e.adderBar(e.density == RuleFull)
		e.styleCell(bar)
		e.AddChild(bar)
	}
	e.AddChild(e.tree)
	e.rebuildRuleRows()
}

// refreshReadOnly shows the sentence as static text: no adder bar, no
// editable tree. The model is untouched.
func (e *RuleEditor) refreshReadOnly() {
	lbl := NewLabel(e.nextID(), e.Summary())
	lbl.Truncate = TruncateEllipsis
	e.AddChild(lbl)
}

func (e *RuleEditor) combinatorFor(n *predicate.Node) string {
	if _, ok := predicate.AsNone(*n); ok {
		return "None"
	}
	if n.Op == predicate.OpAnd {
		return "All"
	}
	return "Any"
}

func (e *RuleEditor) applyCombinator(n *predicate.Node, choice string) {
	if e.accessRead() {
		return
	}
	switch choice {
	case "All":
		if n.Op == predicate.OpNot && n.Arg != nil {
			n.Args = n.Arg.Args
			n.Arg = nil
		}
		n.Op = predicate.OpAnd
	case "Any":
		if n.Op == predicate.OpNot && n.Arg != nil {
			n.Args = n.Arg.Args
			n.Arg = nil
		}
		n.Op = predicate.OpOr
	case "None":
		args := n.Args
		if n.Op == predicate.OpNot && n.Arg != nil {
			args = n.Arg.Args
		}
		*n = predicate.None(args)
	}
	// Switching a nested group onto its parent's combinator would stack a
	// redundant second pill for one flat list — normalize it away.
	e.model = predicate.Normalize(e.model)
	e.refresh()
	e.fire()
}
