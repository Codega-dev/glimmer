package inputs

import (
	"fmt"
	"sort"
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// FilterTarget is the narrow surface a [FilterBar] drives. A Tree satisfies it,
// so a bar binds to a table without the bar depending on the whole Tree. The
// split keeps the bar a standalone widget today and makes a later "Tree renders
// its own bar" pivot a change of owner, not a rewrite.
//
// **invariant:** the predicate/push-down semantics live in the target, not the
// bar — the bar only edits the target's filter set and renders it as chips.
// **invariant:** the bar's chips reflect exactly the target's authoritative
// rules (RuleColumns when it implements RuleTarget, else ColumnFilters) —
// every rebuild is driven from the target, never from bar-local filter state.
type FilterTarget interface {
	// FilterEnabled reports whether the target currently exposes filtering. A
	// bar hides itself when this is false, so a table with filtering switched
	// off shows no "Add filter" affordance (no dead control).
	FilterEnabled() bool
	// FilterableColumns lists the columns offered for new filters (index + title).
	FilterableColumns() []FilterColumn
	// ColumnFilters returns the active per-column filter set (a copy).
	ColumnFilters() map[int]ColumnFilter
	// SubscribeFilterChanged fires after any filter is applied or cleared,
	// and when where a filter applies changes (PushdownStatus).
	SubscribeFilterChanged(func(map[int]ColumnFilter)) func()
	// SetColumnFilter installs (empty value clears) a column's filter.
	SetColumnFilter(col int, f ColumnFilter)
	// ClearColumnFilter removes a column's filter.
	ClearColumnFilter(col int)
	// ColumnFilterOptions returns a column's value set (nil → free text), used
	// for the value field and to resolve a stored machine value to its label.
	ColumnFilterOptions(col int) []ComboOption
	// ColumnFilterKind classifies a column (text/number/choice/date/flag) so
	// the editor offers only the operators that make sense for it.
	ColumnFilterKind(col int) FilterKind
	// FilterLogicOf / SetFilterLogic read and switch how multiple active column
	// filters combine (And/Or). The funnel front-end exposes the toggle; the
	// chip bar leaves it And.
	FilterLogicOf() FilterLogic
	SetFilterLogic(FilterLogic)
}

// Compile-time guard: a Tree is a valid FilterTarget.
var _ FilterTarget = (*Tree)(nil)

// filterChipOrPrefix is the joiner shown at the start of every chip after the first
// when the target combines filters with FilterLogicOr; it is chip wording, kept with
// the phrases so one table is translated.
const filterChipOrPrefix = "or "

// filterOpChipPhrase maps an operator to the natural-language phrase shown in a
// chip ("Status is Paid", "Order # is greater than 1000"). Indexed by FilterOp.
var filterOpChipPhrase = []string{
	FilterContains:    "contains",
	FilterEquals:      "is",
	FilterStartsWith:  "starts with",
	FilterGreaterThan: "is greater than",
	FilterLessThan:    "is less than",
	FilterIsOneOf:     "is one of",
	FilterIsNotOneOf:  "is not one of",
	FilterNotEquals:   "is not",
}

// chipValueCap is how many members of a set filter a chip spells out before it
// summarises the rest as "+N". A chip wraps as one unit, so an uncapped
// twelve-value "is one of" would push every other filter off the bar.
const chipValueCap = 3

// filterBarIconUnits and filterBarIconPadUnits size the bar's icon-only
// controls — the add button and the saved-filter picker's bookmark face — in
// Space units. The glyph is the Medium icon button's (IconUnitMd, 20dp), so it
// sits at the weight of every default icon button; the padding is what makes
// glyph plus padding on both sides equal filterBarMinHeightUnits, so each
// control is a square as tall as the bar's height floor and fills the band
// instead of floating in it. (The Medium button's own 8dp padding would make
// it 36dp, taller than the band's selection actions.)
const (
	filterBarIconUnits    = theme.IconUnitMd
	filterBarIconPadUnits = (filterBarMinHeightUnits - filterBarIconUnits) / 2.0
)

// styleBarIconButton gives one of the bar's icon-only controls its
// band-filling size and the primary tone. The tone is a token, so it follows
// a theme switch; both survive the picker's switch to its labelled face and
// back, because they live on the Button's fields and no variant overrides
// them.
func styleBarIconButton(b *Button) {
	tok := theme.Active().Tokens
	b.TextColor = theme.ColorValue{Token: "Primary"}
	b.invalidateStyleCache()
	b.SetIconSize(tok.Space(filterBarIconUnits))
	b.setIconPad(tok.Space(filterBarIconPadUnits))
}

// FilterBar is a standalone filter UI for a table: a wrapping row that opens
// with a filter-glyph icon button (tooltip "Add filter"; a column-picker +
// operator/value popover) and continues with one chip per active filter (each
// removable, each clickable to edit). It edits a bound [FilterTarget]'s filter
// set and rebuilds its chips whenever that set changes, so the bar and the
// table stay in lockstep.
//
// It is the Material 3/filter-builder-style replacement for the per-column header
// funnel: same predicate engine and server push-down underneath (it only calls
// the target's filter API), a chip bar on top. Compose it above a Tree.
//
// The bar tracks its target's FilterEnabled(): when the target has filtering
// switched off it hides itself entirely (the layout collapses it), so the
// host's auto-generated bar above a data-bound table only appears where a
// filter would actually take effect.
//
// **invariant:** the bar's chips reflect exactly target.ColumnFilters() — every
// rebuild is driven from the target, never from bar-local filter state.
// **invariant:** the bar is visible only while target.FilterEnabled() is true.
// **invariant:** children run controls first, filters after: the saved-filter
// picker (only while the target hosts a store), the add button, then one chip
// per rule in column order — and nothing else.
type FilterBar struct {
	*core.BaseWidget

	target FilterTarget
	addBtn *Button
	chips  map[int]*Chip
	unsub  func()
	pop    *Popover

	// savedPicker is the saved-filter picker at the head of the bar,
	// present only while the target hosts a store. Created lazily in
	// rebuild so a bar over a store-less target never pays for it.
	savedPicker *savedFilterPicker
	savedUnsub  func()
}

// NewFilterBar builds a filter bar bound to target from Build() (the
// filter_bar.glimmer.go declaration) and wires its behaviour. The bar
// subscribes to the target's filter changes for its lifetime; call Close
// to unsubscribe when the bar is discarded.
func NewFilterBar(id string, target FilterTarget) *FilterBar {
	b := &FilterBar{
		BaseWidget: core.NewBaseWidget(id),
		target:     target,
		chips:      map[int]*Chip{},
	}
	// Self before Build: the parts Build declares take the bar, not its embedded
	// BaseWidget, as their parent, so their chains reach whatever hosts the bar.
	b.SetSelf(b)
	b.Build()
	b.wire()

	b.rebuild()
	if target != nil {
		b.unsub = target.SubscribeFilterChanged(func(map[int]ColumnFilter) {
			b.rebuild()
			b.Repaint()
		})
	}
	return b
}

// wire resolves the widget Build() declared — by its fixed id — into the
// struct's field and attaches the behaviour: opening the editor panel.
// It runs once from NewFilterBar; chips rebuild through rebuild().
// When the target hosts saved filters it also subscribes to them, so the
// picker appears the moment a store is installed, not on the next chip
// edit.
func (b *FilterBar) wire() {
	b.addBtn = core.FindByID(b, b.ID()+"-add").(*Button)
	styleBarIconButton(b.addBtn)
	b.addBtn.SubscribeClicked(func() { b.openPanel(-1, b.addBtn) })
	b.addBtn.SetTooltip("Add filter")
	if host, ok := b.target.(savedFilterHost); ok && host != nil {
		b.savedUnsub = host.SubscribeSavedFilterChanged(func(SavedFilterState) {
			b.rebuild()
			b.Repaint()
		})
	}
}

// Close unsubscribes the bar from its target and dismisses any open popover.
// Call when removing the bar so its subscription does not outlive it.
func (b *FilterBar) Close() {
	if b.unsub != nil {
		b.unsub()
		b.unsub = nil
	}
	if b.savedUnsub != nil {
		b.savedUnsub()
		b.savedUnsub = nil
	}
	if b.savedPicker != nil {
		b.savedPicker.Close()
		b.savedPicker = nil
	}
	b.closePanel()
}

// rebuild repopulates the bar from the target's current rule set: the
// saved-filter picker first (only while the target hosts a store), then the
// add button, then a chip per active rule (column order). The controls lead
// and the chips trail, so "Add filter" stays where it was as filters come and
// go instead of being pushed along (and onto the next line) by every chip.
// Nested rules — invisible to ColumnFilters — read back as summary chips.
//
// The bar never captions where a rule applies (PushdownStatus): the band
// holds controls and filters only. The column funnel captions it, in a popup
// with room for the note.
func (b *FilterBar) rebuild() {
	host, hasSaved := b.target.(savedFilterHost)
	keepSaved := hasSaved && host != nil && host.HasSavedFilterStore()
	// The add button and a still-valid saved picker are persistent controls
	// re-attached below: detach them so the clear does not unmount them. The
	// previous chips are transient and cleared terminally.
	b.DetachChild(b.addBtn)
	if b.savedPicker != nil {
		if keepSaved {
			b.DetachChild(b.savedPicker)
		} else {
			b.RemoveChild(b.savedPicker)
		}
	}
	b.ClearChildren()
	b.chips = map[int]*Chip{}
	if keepSaved {
		if b.savedPicker == nil {
			b.savedPicker = newSavedFilterPicker(b.ID()+"-saved", host)
		}
		b.AddChild(b.savedPicker)
	} else if b.savedPicker != nil {
		b.savedPicker.Close()
		b.savedPicker = nil
	}
	b.AddChild(b.addBtn)
	or := b.target != nil && b.target.FilterLogicOf() == FilterLogicOr
	if rt, ok := b.target.(RuleTarget); ok && b.target != nil {
		for i, col := range rt.RuleColumns() {
			ch := b.makeRuleChip(rt, col, or && i > 0)
			b.chips[col] = ch
			b.AddChild(ch)
		}
	} else if b.target != nil {
		filters := b.target.ColumnFilters()
		cols := make([]int, 0, len(filters))
		for col := range filters {
			cols = append(cols, col)
		}
		sort.Ints(cols)
		for i, col := range cols {
			ch := b.makeChip(col, filters[col], or && i > 0)
			b.chips[col] = ch
			b.AddChild(ch)
		}
	}
	b.SyncVisibility()
}

// makeRuleChip builds the chip for one column rule: the legacy label for
// flat filters (preserving option-label resolution), the statement
// summary for nested rules.
func (b *FilterBar) makeRuleChip(rt RuleTarget, col int, orPrefix bool) *Chip {
	node := rt.ColumnRule(col)
	if f, ok := nodeToColumnFilter(node); ok {
		return b.makeChip(col, f, orPrefix)
	}
	label := predicate.SummarizeWithSchema(node, rt.FilterSchema())
	if orPrefix {
		label = filterChipOrPrefix + label
	}
	ch := NewChip(fmt.Sprintf("%s-chip-%d", b.ID(), col), label)
	ch.ChipVariant = ChipOutlined
	ch.Deletable = true
	ch.Clickable = true
	c := col
	ch.SubscribeDeleted(func() { rt.ClearColumnRule(c) })
	ch.SubscribeClicked(func() { b.openPanel(c, b.chips[c]) })
	return ch
}

// SyncVisibility re-derives the bar's own visibility from its target: the bar is
// visible only while the target's filtering is enabled (FilterEnabled) — a no
// dead control, so "Add filter" collapses out of the layout where filtering is
// off. rebuild applies this automatically; call it directly after external code
// may have toggled the bar's visible flag (e.g. a parent panel that shows or
// hides a whole section as a group), so the bar is never left showing over a
// table whose filtering is off. Because the framework reads visibility through
// Base().IsVisible(), the bar can't enforce this itself against such a caller —
// the caller re-syncs instead of forcing the bar visible.
func (b *FilterBar) SyncVisibility() {
	b.SetVisible(b.target != nil && b.target.FilterEnabled())
}

// makeChip builds the removable/clickable chip for one active filter. When
// the target implements RuleTarget the delete routes through ClearColumnRule
// so flat and nested rules clear together; otherwise it clears the flat
// filter directly.
func (b *FilterBar) makeChip(col int, f ColumnFilter, orPrefix bool) *Chip {
	label := b.chipLabel(col, f)
	if orPrefix {
		label = filterChipOrPrefix + label
	}
	ch := NewChip(fmt.Sprintf("%s-chip-%d", b.ID(), col), label)
	ch.ChipVariant = ChipOutlined
	ch.Deletable = true
	ch.Clickable = true
	c := col
	ch.SubscribeDeleted(func() {
		if rt, ok := b.target.(RuleTarget); ok {
			rt.ClearColumnRule(c)
			return
		}
		b.target.ClearColumnFilter(c)
	})
	ch.SubscribeClicked(func() { b.openPanel(c, b.chips[c]) })
	return ch
}

// chipLabel formats "Title phrase value" for a filter, resolving a machine
// value (FK id / enum) back to its option label. A set filter reads its
// operand from Values instead ("Status is one of Paid, Pending").
func (b *FilterBar) chipLabel(col int, f ColumnFilter) string {
	phrase := "is"
	if int(f.Op) >= 0 && int(f.Op) < len(filterOpChipPhrase) {
		phrase = filterOpChipPhrase[f.Op]
	}
	operand := b.valueLabel(col, f.Value)
	if f.Op.IsSet() {
		operand = b.valuesLabel(col, f.Values)
	}
	parts := []string{b.columnTitle(col), phrase, operand}
	return strings.TrimSpace(strings.Join(parts, " "))
}

// valuesLabel renders a set filter's members as their option labels, comma
// separated, spelling out at most chipValueCap of them and summarising the
// rest as "+N".
func (b *FilterBar) valuesLabel(col int, values []string) string {
	labels := make([]string, 0, len(values))
	for _, v := range values {
		if len(labels) == chipValueCap {
			return fmt.Sprintf("%s +%d", strings.Join(labels, ", "), len(values)-chipValueCap)
		}
		labels = append(labels, b.valueLabel(col, v))
	}
	return strings.Join(labels, ", ")
}

// columnTitle returns col's human title, or "" when it isn't a filterable column.
func (b *FilterBar) columnTitle(col int) string {
	for _, fc := range b.target.FilterableColumns() {
		if fc.Index == col {
			return fc.Title
		}
	}
	return ""
}

// valueLabel resolves a stored machine value to its option label, falling back
// to the raw value when the column has no matching option (free-text filters).
func (b *FilterBar) valueLabel(col int, value string) string {
	for _, o := range b.target.ColumnFilterOptions(col) {
		if o.Value == value {
			return o.Label
		}
	}
	return value
}

// openPanel opens the add/edit popover anchored to anchor. col < 0 is add mode
// (a column picker appears); col >= 0 edits that column's filter directly. The
// press on anchor that closed the popover does not open it again.
func (b *FilterBar) openPanel(col int, anchor core.Widget) {
	id := b.ID() + "-pop"
	if b.target == nil || anchor == nil || PopoverClosedByPress(id, anchor) {
		return
	}
	b.closePanel()
	panel := newFilterPanel(b.ID()+"-panel", b.target, col, func() { b.closePanel() })
	pop := NewPopover(id, anchor, panel)
	pop.Fixed = true
	pop.MinWidth = filterPanelMinWidth()
	pop.SetOnDismiss(func() {
		b.pop = nil
		core.FireUnmount(pop)
	})
	b.pop = pop
	pop.Show()
}

// ensureSavedPicker returns the picker, building it (and rebuilding the
// bar around it) on first use. Nil when the target hosts no store.
func (b *FilterBar) ensureSavedPicker() *savedFilterPicker {
	host, ok := b.target.(savedFilterHost)
	if !ok || host == nil || !host.HasSavedFilterStore() {
		return nil
	}
	if b.savedPicker == nil {
		b.savedPicker = newSavedFilterPicker(b.ID()+"-saved", host)
		b.rebuild()
	}
	return b.savedPicker
}

// openSavedMenu opens the picker's menu, ensuring the picker exists
// first. No-op without a store. Seams for the Tree's exported openers,
// used by tests and the widget-shots tooling.
func (b *FilterBar) openSavedMenu() {
	if p := b.ensureSavedPicker(); p != nil {
		p.OpenMenu()
	}
}

// openSavedSave opens the save popover for a new filter, ensuring the
// picker exists first. No-op without a store.
func (b *FilterBar) openSavedSave() {
	if p := b.ensureSavedPicker(); p != nil {
		p.OpenSaveNew()
	}
}

// closePanel dismisses the add/edit popover when one is open.
func (b *FilterBar) closePanel() {
	if b.pop != nil {
		b.pop.Dismiss()
		b.pop = nil
	}
}

// filterPanelMinWidth() floors the add/edit popover so the operator labels and
// value field never crush below a legible width.
const filterPanelMinWidthMult = 65

// filterPanel is the Popover content for adding or editing one filter. In
// add mode (col < 0) it shows a blank rule over every filterable column —
// the leaf's field picker chooses the column, so no sidebar is needed —
// and Apply routes the rule to the column its first field names. In edit
// mode (col >= 0) the column is fixed and the editor is shown directly,
// seeded from the existing filter. Apply commits to the target and
// dismisses; Cancel just dismisses.
//
// **invariant:** apply only writes a filter when a column resolves
// (p.col >= 0, or add mode with a column-bound first field) — anything
// else commits nothing.
type filterPanel struct {
	*core.BaseWidget

	target     FilterTarget
	col        int
	add        bool
	right      *core.BaseWidget
	ruleEditor *RuleEditor
	onCommit   func()
}

// newFilterPanel builds the panel. onCommit is called after Apply or Cancel so
// the owner can dismiss the popover.
func newFilterPanel(id string, target FilterTarget, col int, onCommit func()) *filterPanel {
	tok := theme.Active().Tokens
	p := &filterPanel{
		BaseWidget: core.NewBaseWidget(id),
		target:     target,
		col:        col,
		onCommit:   onCommit,
	}
	p.SetLayout(layout.NewVerticalLayout(tok.Space(theme.GapUnitDefault)))
	pad := tok.Space(theme.InsetUnitSm)
	p.SetStyle(&render.Style{Padding: render.Box{Left: pad, Top: pad, Right: pad, Bottom: pad}})

	p.right = core.NewBaseWidget(id + "-right")
	p.right.SetLayout(layout.NewVerticalLayout(tok.Space(theme.GapUnitDefault)))
	p.right.SetStretch(1, 0)

	if col < 0 {
		if _, ok := target.(RuleTarget); ok {
			p.add = true
			p.AddChild(p.right)
			p.buildAddEditor()
		} else {
			p.SetLayout(layout.NewHorizontalLayout(tok.Space(theme.GapUnitLoose)))
			p.AddChild(p.buildColumnList())
			p.AddChild(p.right)
		}
	} else {
		p.AddChild(p.right)
		p.buildEditor(col, target.ColumnFilters()[col])
	}
	return p
}

// buildColumnList is the add-mode left pane: a vertical stack of text buttons,
// one per filterable column, each of which fills the right pane on click.
func (p *filterPanel) buildColumnList() *core.BaseWidget {
	tok := theme.Active().Tokens
	list := core.NewBaseWidget(p.ID() + "-cols")
	list.SetLayout(layout.NewVerticalLayout(tok.Space(theme.GapUnitTight)))
	for _, fc := range p.target.FilterableColumns() {
		col := fc.Index
		btn := NewButton(fmt.Sprintf("%s-col-%d", p.ID(), col), fc.Title)
		btn.SetSize(theme.ButtonSizeSmall)
		btn.SetVariant(theme.ButtonText)
		btn.SubscribeClicked(func() { p.buildEditor(col, p.target.ColumnFilters()[col]) })
		list.AddChild(btn)
	}
	return list
}

// buildAddEditor fills the pane with a blank rule over every filterable
// column: the leaf's field picker is the column chooser, prefilled with
// the first column. The editor is Panel density — one leaf is the whole
// popover, +condition below it — like the funnel it reads back as.
func (p *filterPanel) buildAddEditor() {
	rt := p.target.(RuleTarget)
	schema := rt.FilterSchema()
	node := blankLeafFor(schema)
	p.col = -1
	p.ruleEditor = NewRuleEditor(p.ID()+"-editor", schema, node)
	p.right.AddChild(p.ruleEditor)
	p.right.AddChild(NewSeparator(p.ID() + "-div"))
	p.right.AddChild(p.buttonRow())
	p.Repaint()
}

// buttonRow builds the Cancel / Apply filter footer: the DialogActions
// save/cancel shape (Text Cancel, spacer, Filled confirm), so this
// popover orders and weighs its pair like every other editor. Both entries
// are actions — they fire and dismiss, never select. Stretched so the spacer
// separates the pair across the panel.
func (p *filterPanel) buttonRow() core.Widget {
	grp := NewDialogActionsGroup(p.ID()+"-btns", "Cancel", "Apply filter", p.cancel, p.apply)
	grp.SetSize(theme.ButtonSizeSmall)
	grp.SetStretch(1, 0)
	return grp
}

// buildEditor fills the right pane with a fresh editor for col (seeded from
// the column's rule) plus a Cancel / Apply filter button row, replacing any
// prior editor. Rule targets get a Panel RuleEditor over the filter
// schema — every filterable column, like the add panel — so a group grown
// here can name any column and a cross-column group authored in add mode
// stays readable. A FilterTarget that is not a RuleTarget gets no editor pane.
func (p *filterPanel) buildEditor(col int, seed ColumnFilter) {
	for _, c := range append([]core.Widget(nil), p.right.Children()...) {
		p.right.RemoveChild(c)
	}
	p.col = col
	p.add = false
	p.ruleEditor = nil
	if rt, ok := p.target.(RuleTarget); ok {
		schema := rt.FilterSchema()
		node := rt.ColumnRule(col)
		if node.Op == "" {
			// Blank seeds target the edited column (like the funnel),
			// while the picker still offers every filterable column.
			node = blankLeafFor(rt.ColumnSchema(col))
			if node.Ref == "" {
				node = blankLeafFor(schema)
			}
			if !seed.empty() {
				// A flat seed carries op+operand; the column supplies the ref.
				seeded := columnFilterToNode(col, seed, nil)
				seeded.Ref = node.Ref
				node = seeded
			}
		}
		p.ruleEditor = NewRuleEditor(fmt.Sprintf("%s-editor-%d", p.ID(), col), schema, node)
		p.right.AddChild(p.ruleEditor)
	}

	p.right.AddChild(NewSeparator(p.ID() + "-div"))
	p.right.AddChild(p.buttonRow())
	p.Repaint()
}

// apply commits the editor's rule to the target and fires onCommit so the
// owner dismisses the popover. Edit mode writes its column; add mode
// routes by the rule's first column-bound field, committing nothing when
// no field names a column.
func (p *filterPanel) apply() {
	if p.ruleEditor != nil {
		if rt, ok := p.target.(RuleTarget); ok {
			// Flush typed-but-unconfirmed combo text first: what the
			// user sees is what gets committed.
			p.ruleEditor.CommitPendingText()
			col := p.col
			if p.add {
				c, ok := rt.ResolveRuleColumn(p.ruleEditor.Node())
				if !ok {
					if p.onCommit != nil {
						p.onCommit()
					}
					return
				}
				col = c
			}
			if col >= 0 {
				rt.SetColumnRule(col, p.ruleEditor.Node())
			}
		}
	}
	if p.onCommit != nil {
		p.onCommit()
	}
}

// cancel dismisses without committing.
func (p *filterPanel) cancel() {
	if p.onCommit != nil {
		p.onCommit()
	}
}

func filterPanelMinWidth() int { return theme.Active().Tokens.Space(filterPanelMinWidthMult) }
