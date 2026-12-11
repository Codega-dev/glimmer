package inputs

import (
	"maps"
	"slices"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

// kanbanCardSettings is Board settings' Cards tab: which declared card fields
// the tiles show, the field whose value colours a card's stripe, and the
// tile density. Every edit applies to the board at once through the board's
// own setters (SetShownCardFields, SetCardColorBy, SetCardCompact), which
// save it when a layout store is installed. Its fixed part is declared in
// kanban_card_settings.glimmer.go; the field options mirror the board's
// vocabulary, so sync fills them.
//
// **invariant:** after sync the Fields checkboxes list one option per
// declared field in vocabulary order, checked exactly when the field shows;
// Colour by lists "None" then each declared field, with the board's
// colour-by field selected (None while it has none or names an undeclared
// field); Density selects Compact exactly while the board is compact.
// **invariant:** sync never fires an edit: it writes a control only where it
// differs, through paths that publish nothing, under the syncing flag.
type kanbanCardSettings struct {
	*Container

	board *Kanban

	fields  *Checkbox
	colorBy *ComboBox
	density *ButtonGroup

	// keys are the field keys index-aligned with the Fields options;
	// colorPairs the Colour by options last written.
	keys       []string
	colorPairs []ComboOption
	// syncing is set while sync writes the controls, so the writes are not
	// taken for edits.
	syncing bool
}

// kanbanDensityCompact is the Density group's index of "Compact"; 0 is
// "Comfortable".
const kanbanDensityCompact = 1

// newKanbanCardSettings builds the Cards tab <id> bound to board.
func newKanbanCardSettings(id string, board *Kanban) *kanbanCardSettings {
	c := &kanbanCardSettings{Container: NewContainer(id), board: board}
	c.SetSelf(c)
	c.Build()
	c.wire()
	c.sync()
	return c
}

// part is the id of the tab's named part: <cards>.<name>.
func (c *kanbanCardSettings) part(name string) string { return c.ID() + "." + name }

// wire makes the receiver Plain (Build's ApplyVariant cannot reach a type
// that embeds a Container), resolves the parts Build declared and subscribes
// the controls.
func (c *kanbanCardSettings) wire() {
	c.Container.SetVariant(theme.ContainerPlain)
	c.fields = core.FindByID(c, c.part("fields")).(*Checkbox)
	c.colorBy = core.FindByID(c, c.part("colorby")).(*ComboBox)
	c.density = core.FindByID(c, c.part("density")).(*ButtonGroup)
	c.fields.SubscribeChanged(func(sel []int) {
		if c.syncing {
			return
		}
		keys := make([]string, 0, len(sel))
		for _, i := range sel {
			if i >= 0 && i < len(c.keys) {
				keys = append(keys, c.keys[i])
			}
		}
		c.board.SetShownCardFields(keys)
	})
	c.colorBy.SubscribeChanged(func(ev ComboChangeEvent) {
		if !c.syncing {
			c.board.SetCardColorBy(ev.Value)
		}
	})
	c.density.SubscribeChanged(func(i int) {
		if !c.syncing {
			c.board.SetCardCompact(i == kanbanDensityCompact)
		}
	})
}

// sync brings the controls in line with the board's vocabulary and its
// current card layout, without firing an edit.
func (c *kanbanCardSettings) sync() {
	c.syncing = true
	defer func() { c.syncing = false }()
	kb := c.board

	keys := make([]string, 0, len(kb.cardFields))
	labels := make([]string, 0, len(kb.cardFields))
	pairs := []ComboOption{{Value: "", Label: "None"}}
	for _, f := range kb.cardFields {
		keys = append(keys, f.Key)
		labels = append(labels, f.Label)
		pairs = append(pairs, ComboOption{Value: f.Key, Label: f.Label})
	}
	c.keys = keys
	if !slices.Equal(c.fields.Options, labels) {
		c.fields.Options = labels
		c.fields.Repaint()
	}
	shown := kb.shownCardFieldKeys()
	sel := map[int]bool{}
	for i, k := range keys {
		if slices.Contains(shown, k) {
			sel[i] = true
		}
	}
	if !maps.Equal(sel, c.fields.Selected) {
		c.fields.Selected = sel
		c.fields.Repaint()
	}

	if !slices.Equal(c.colorPairs, pairs) {
		c.colorPairs = pairs
		c.colorBy.SetOptionPairs(pairs)
	}
	want := ""
	if f, ok := kb.colorByField(); ok {
		want = f.Key
	}
	if c.colorBy.Selected < 0 || c.colorBy.Value() != want {
		c.colorBy.SetValue(want)
	}

	idx := 0
	if kb.cardCompact {
		idx = kanbanDensityCompact
	}
	if c.density.Active() != idx {
		c.density.SetActive(idx)
	}
}
