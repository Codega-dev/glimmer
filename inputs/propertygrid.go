package inputs

import (
	"slices"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// PropertyAction declares one row action of a PropertyGrid. Pure data.
type PropertyAction struct {
	// Name identifies the action; a row lists it in PropertyRow.Actions.
	Name string
	// Icon is a semantic icon name.
	Icon string
	// Tooltip is the verb.
	Tooltip string
}

// PropertyEdited reports a value the user changed.
type PropertyEdited struct {
	Key   data.Key
	Field string
	Value any
}

// PropertyToggled reports a click on a row's toggle checkbox.
type PropertyToggled struct {
	Key data.Key
	On  bool
}

// PropertyActionEvent reports a click on a row action. Anchor is the button
// clicked, so a host can anchor a popover to it.
type PropertyActionEvent struct {
	Key    data.Key
	Action string
	Anchor core.Widget
}

// PropertyActivated reports a click on a PropertyCommand row's button. Anchor
// is that button.
type PropertyActivated struct {
	Key    data.Key
	Anchor core.Widget
}

// PropertyGridDensity selects how roomy a PropertyGrid's rows are.
type PropertyGridDensity int

const (
	// PropertyGridCompact is dense Tree rows and small editors (the default).
	PropertyGridCompact PropertyGridDensity = iota
	// PropertyGridStandard is roomy rows.
	PropertyGridStandard
)

const (
	// propertyGridMinWMult and propertyGridMinHMult are the grid's size floor
	// in Space multiples: below this the grid collapses and a palette drop
	// preview is invisible.
	propertyGridMinWMult = 24
	propertyGridMinHMult = 12
)

// PropertyGrid shows name and value rows served by a PropertySource, nested
// like a Tree. It composes a Tree, so indent, keyboard navigation, hover and
// selection washes come from there.
//
// Variants:
//   - Compact (default): dense rows and small editors.
//   - Standard: roomy rows.
//
// **invariant:** the grid never calls a row's FieldSpec.Get or FieldSpec.Set; it shows Value and publishes Edited.
// **invariant:** an edit never reloads the source, so the editor under the caret keeps focus; only the host's ChangeReload rebuilds rows.
// **invariant:** every cell id is derived from the grid id and the row key, so ids are stable across reloads.
// **invariant:** the columns are [toggle] name value [actions]: the toggle column exists only with a toggle title, the actions column only with declared actions.
// **invariant:** the grid keeps a Space-based minimum size on both axes and its Tree scrolls both axes (OverflowX/OverflowY Auto), so no row cell escapes the grid at any granted size.
type PropertyGrid struct {
	*core.BaseWidget

	gridTree    *Tree
	source      PropertySource
	adapter     *propertyTreeSource
	toggleTitle string
	actions     []PropertyAction
	density     PropertyGridDensity

	// ValueWidthMult is the value column's width as a spacing-grid multiple.
	ValueWidthMult float64
	// NameMinMult is the name column's minimum width as a spacing-grid
	// multiple.
	NameMinMult float64

	edited    core.Publisher[PropertyEdited]
	toggled   core.Publisher[PropertyToggled]
	action    core.Publisher[PropertyActionEvent]
	activated core.Publisher[PropertyActivated]
	// lastAccessInit / lastAccessRead track the effective access the
	// cells were last built at, so Layout invalidates on a change.
	lastAccessInit bool
	lastAccessRead bool
}

// NewPropertyGrid builds an empty grid; rows arrive through SetSource. At
// AccessRead every row behaves as ReadOnly.
//
// Show, hide or dim: a read-only row shows text, never a disabled editor (a
// bool shows a disabled checkbox, the Tree's own read-only bool); an action not
// listed by a row is absent from that row; a locked toggle dims.
func NewPropertyGrid(id string) *PropertyGrid {
	grid := &PropertyGrid{BaseWidget: core.NewBaseWidget(id), ValueWidthMult: 32, NameMinMult: 22}
	grid.SetSelf(grid)
	grid.Build()
	grid.wire()
	grid.lastAccessInit, grid.lastAccessRead = true, grid.accessRead()
	return grid
}

// wire resolves the Tree Build() declared and attaches the cell builder. The
// field is gridTree, not tree: TestTreeBindingsConformance matches fields by
// name across the package, and NotificationList already owns tree.
func (g *PropertyGrid) wire() {
	g.gridTree = core.FindByID(g, g.ID()+"-tree").(*Tree)
	g.gridTree.CellFor = g.cellFor
	g.applyColumns()
	g.applyDensity()
}

// SetSource binds the grid to src; nil detaches.
func (g *PropertyGrid) SetSource(src PropertySource) {
	if g.adapter != nil {
		g.adapter.close()
		g.adapter = nil
	}
	g.source = src
	if src == nil {
		g.gridTree.SetSource(nil)
	} else {
		g.adapter = newPropertyTreeSource(src, g.columns())
		g.gridTree.SetSource(g.adapter)
	}
	g.Repaint()
}

// Source returns the bound PropertySource, or nil.
func (g *PropertyGrid) Source() PropertySource { return g.source }

// DataState reports the bound source's load state via the inner Tree.
func (g *PropertyGrid) DataState() (data.State, error) {
	if g.gridTree == nil {
		return data.StateWaiting, nil
	}
	return g.gridTree.DataState()
}

// Update drains a polling source, then runs the base update.
func (g *PropertyGrid) Update() {
	data.PollIfPoller(g.source)
	g.BaseWidget.Update()
}

// SetToggleTitle titles the leading checkbox column; "" removes it.
func (g *PropertyGrid) SetToggleTitle(title string) {
	g.toggleTitle = title
	g.applyColumns()
	g.Repaint()
}

// SetActions declares the row actions (copied), drawn in this order.
func (g *PropertyGrid) SetActions(actions []PropertyAction) {
	g.actions = slices.Clone(actions)
	g.applyColumns()
	g.Repaint()
}

// SetDensity selects the row density.
func (g *PropertyGrid) SetDensity(d PropertyGridDensity) {
	g.density = d
	g.applyDensity()
	g.applyColumns()
	g.Repaint()
}

// Density returns the row density.
func (g *PropertyGrid) Density() PropertyGridDensity { return g.density }

// ExpandKey expands the visible row keyed key and reports whether such a row
// is showing.
func (g *PropertyGrid) ExpandKey(key data.Key) bool { return g.gridTree.ExpandKey(key) }

// SetValueWidthMult sets the value column's width as a spacing-grid multiple.
func (g *PropertyGrid) SetValueWidthMult(mult float64) {
	g.ValueWidthMult = mult
	g.applyColumns()
	g.Repaint()
}

// SetNameMinMult sets the name column's minimum width as a spacing-grid
// multiple.
func (g *PropertyGrid) SetNameMinMult(mult float64) {
	g.NameMinMult = mult
	g.applyColumns()
	g.Repaint()
}

// SubscribeEdited registers fn for value edits.
func (g *PropertyGrid) SubscribeEdited(fn func(PropertyEdited)) func() {
	return g.edited.Subscribe(fn)
}

// SubscribeToggled registers fn for toggle clicks.
func (g *PropertyGrid) SubscribeToggled(fn func(PropertyToggled)) func() {
	return g.toggled.Subscribe(fn)
}

// SubscribeAction registers fn for row action clicks.
func (g *PropertyGrid) SubscribeAction(fn func(PropertyActionEvent)) func() {
	return g.action.Subscribe(fn)
}

// SubscribeActivated registers fn for PropertyCommand button clicks.
func (g *PropertyGrid) SubscribeActivated(fn func(PropertyActivated)) func() {
	return g.activated.Subscribe(fn)
}

// columns is the current column layout: [toggle] name value [actions].
func (g *PropertyGrid) columns() []TreeColumn {
	tk := theme.Active().Tokens
	var cols []TreeColumn
	if g.toggleTitle != "" {
		cols = append(cols, TreeColumn{Title: g.toggleTitle, Sizing: ColumnContent})
	}
	cols = append(cols,
		TreeColumn{Title: "", Sizing: ColumnAuto, MinWidth: tk.Space(g.NameMinMult)},
		TreeColumn{Title: "", Sizing: ColumnFixed, Width: tk.Space(g.ValueWidthMult)},
	)
	if len(g.actions) > 0 {
		cols = append(cols, TreeColumn{Title: "", Sizing: ColumnContent})
	}
	return cols
}

// applyColumns pushes the column layout to the Tree and rebuilds bound rows.
// The Tree's header stays suppressed unless a toggle title gives it the one
// titled column to show.
func (g *PropertyGrid) applyColumns() {
	cols := g.columns()
	g.gridTree.SetColumns(cols)
	g.gridTree.SuppressHeader = g.toggleTitle == ""
	if g.adapter != nil {
		g.adapter.cols = cols
		g.adapter.reload()
	}
}

// applyDensity maps the density onto the Tree's dense mode.
func (g *PropertyGrid) applyDensity() {
	g.gridTree.SetDense(g.density == PropertyGridCompact)
}

// accessRead reports whether the grid's effective access is AccessRead.
func (g *PropertyGrid) accessRead() bool {
	return core.EffectiveAccess(g) == core.AccessRead
}

// Layout invalidates the underlying Tree's cell cache when effective
// access changed since the last layout, so a parent's SetAccess reaches
// the grid through its normal frame without the host touching internals.
func (g *PropertyGrid) Layout(r render.Rect) {
	read := g.accessRead()
	if g.lastAccessInit && read != g.lastAccessRead && g.gridTree != nil {
		g.gridTree.invalidateCellCache()
	}
	g.lastAccessInit, g.lastAccessRead = true, read
	g.BaseWidget.Layout(r)
}

// cellFor builds the widget for one row and column from the row's record.
func (g *PropertyGrid) cellFor(node *TreeNode, col int) core.Widget {
	row, ok := node.Record[propertyRowKey].(PropertyRow)
	if !ok {
		return nil // a placeholder for a page still in flight
	}
	if g.accessRead() {
		row.ReadOnly = true
	}
	if g.toggleTitle != "" {
		col-- // the toggle column is -1, so name and value keep fixed indexes
	}
	id := g.ID() + "-" + string(row.Key)
	switch col {
	case -1:
		return g.toggleCell(id+"-toggle", row)
	case 0:
		return g.nameCell(id+"-name", row)
	case 1:
		w := g.rowValueCell(id+"-val", row)
		w.Base().SetStretch(1, 0)
		return w
	}
	return g.actionsCell(id, row)
}

func (g *PropertyGrid) toggleCell(id string, row PropertyRow) core.Widget {
	if row.Toggle == ToggleNone {
		return NewLabel(id, "")
	}
	box := NewCheckbox(id, []string{""})
	box.SetChecked(row.Toggle == ToggleOn)
	box.Enabled = !row.ToggleLocked && !g.accessRead()
	box.SubscribeChanged(func([]int) {
		if g.accessRead() {
			return
		}
		g.toggled.Publish(PropertyToggled{Key: row.Key, On: box.Checked()})
	})
	return box
}

func (g *PropertyGrid) nameCell(id string, row PropertyRow) core.Widget {
	name := NewLabel(id, propertyRowName(row))
	if row.Kind == PropertySection {
		name.Typography = theme.UITextStyleOverline
	}
	if row.Muted {
		name.SetTextColor(theme.Active().Tokens.OnSurfaceVariant)
	}
	if row.Field.Doc != "" {
		name.overflow.declare(name, row.Field.Doc)
	}
	return name
}

// rowValueCell builds the value column's widget for the row's kind.
func (g *PropertyGrid) rowValueCell(id string, row PropertyRow) core.Widget {
	switch row.Kind {
	case PropertySection:
		return NewLabel(id, "")
	case PropertyNote:
		note := NewLabel(id, row.Note)
		note.Typography = theme.UITextStyleCaption
		return note
	case PropertyCommand:
		button := NewButton(id, row.Note)
		button.SetSize(theme.ButtonSizeSmall)
		button.SetEnabled(!g.accessRead())
		button.SubscribeClicked(func() {
			if g.accessRead() {
				return
			}
			g.activated.Publish(PropertyActivated{Key: row.Key, Anchor: button})
		})
		return button
	}
	return g.valueCell(id, row)
}

// actionsCell lays out the row's actions in the grid's declared order.
func (g *PropertyGrid) actionsCell(id string, row PropertyRow) core.Widget {
	box := core.NewBaseWidget(id + "-actions")
	box.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	for _, a := range g.actions {
		if !slices.Contains(row.Actions, a.Name) {
			continue
		}
		button := NewButton(id+"-act-"+a.Name, "")
		catalog.ApplyVariant(button, "Button", "Icon")
		button.SetIconName(a.Icon)
		button.SetTooltip(a.Tooltip)
		button.SetEnabled(!g.accessRead())
		button.SubscribeClicked(func() {
			if g.accessRead() {
				return
			}
			g.action.Publish(PropertyActionEvent{Key: row.Key, Action: a.Name, Anchor: button})
		})
		box.AddChild(button)
	}
	return box
}
