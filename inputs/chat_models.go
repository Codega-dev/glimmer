package inputs

import (
	"unicode"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// ChatModel is one entry in the composer's model picker. ID is what is sent;
// Label is shown (empty shows ID); Group is the heading the entry sits under
// (empty means no heading); Efforts are the model's reasoning effort levels in
// display order (lowest first; empty means the model has none); DefaultEffort
// is one of Efforts or empty.
type ChatModel struct {
	ID            string
	Label         string
	Group         string
	Efforts       []string
	DefaultEffort string
}

// ChatModelChoice is the picker's current selection: a model ID and an effort
// level (empty when the model has no effort levels).
type ChatModelChoice struct {
	Model  string
	Effort string
}

// ChatContext keys for the model picker. snapshotContext adds them to
// ChatContext.Values when models are set; the effort key is left out when
// the effort is empty.
const (
	ChatContextModel  = "model"
	ChatContextEffort = "effort"
)

func (m ChatModel) displayLabel() string {
	if m.Label != "" {
		return m.Label
	}
	return m.ID
}

func (m ChatModel) hasEffort(e string) bool {
	for _, v := range m.Efforts {
		if v == e {
			return true
		}
	}
	return false
}

// effortForModel resolves the effort for model m given the previous effort:
// keep it when m lists it, else m.DefaultEffort when listed, else the first
// level, else empty.
func effortForModel(m ChatModel, prev string) string {
	if prev != "" && m.hasEffort(prev) {
		return prev
	}
	if m.DefaultEffort != "" && m.hasEffort(m.DefaultEffort) {
		return m.DefaultEffort
	}
	if len(m.Efforts) > 0 {
		return m.Efforts[0]
	}
	return ""
}

func modelByID(models []ChatModel, id string) (ChatModel, bool) {
	for _, m := range models {
		if m.ID == id {
			return m, true
		}
	}
	return ChatModel{}, false
}

// formatEffort renders an effort level for the effort label: first letter
// upper case, xhigh reads XHigh.
func formatEffort(e string) string {
	if e == "xhigh" {
		return "XHigh"
	}
	if e == "" {
		return ""
	}
	r := []rune(e)
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

// SetModels replaces the picker's list. Empty hides the picker (and the
// effort label). The current choice is kept when its model is still listed
// (its effort re-resolved by the effort rule); otherwise the first model
// becomes the choice. Publishes nothing.
func (c *Chat) SetModels(models []ChatModel) {
	prevModel, prevEffort := c.modelChoice.Model, c.modelChoice.Effort
	c.models = append([]ChatModel(nil), models...)
	c.modelChoice = ChatModelChoice{}
	if len(c.models) > 0 {
		if m, ok := modelByID(c.models, prevModel); ok {
			c.modelChoice = ChatModelChoice{Model: m.ID, Effort: effortForModel(m, prevEffort)}
		} else {
			m := c.models[0]
			c.modelChoice = ChatModelChoice{Model: m.ID, Effort: effortForModel(m, "")}
		}
	}
	c.rebuildModelPicker()
	if b := c.Bounds(); b.W > 0 && b.H > 0 {
		c.Layout(b)
	}
	c.Repaint()
}

// Models returns a copy of the picker's list.
func (c *Chat) Models() []ChatModel {
	return append([]ChatModel(nil), c.models...)
}

// SetModelChoice selects modelID (and effort) without publishing. An unknown
// model id is ignored; an effort the model does not list is replaced by the
// effort rule.
func (c *Chat) SetModelChoice(modelID, effort string) {
	m, ok := modelByID(c.models, modelID)
	if !ok {
		return
	}
	if !m.hasEffort(effort) {
		effort = effortForModel(m, effort)
	}
	c.modelChoice = ChatModelChoice{Model: m.ID, Effort: effort}
	c.syncModelPicker()
}

// ModelPicker returns the model picker's ComboBox, or nil when no models
// are set. It is the first control in .composer.options.
func (c *Chat) ModelPicker() *ComboBox { return c.modelCombo }

// ModelChoice returns the current model id and effort; both empty when no
// models are set.
func (c *Chat) ModelChoice() (modelID, effort string) {
	if len(c.models) == 0 {
		return "", ""
	}
	return c.modelChoice.Model, c.modelChoice.Effort
}

// SubscribeModelChanged registers fn to run on the UI goroutine after the
// person picks a model or an effort. Returns an unsubscribe handle.
func (c *Chat) SubscribeModelChanged(fn func(ChatModelChoice)) func() {
	return c.modelChanged.Subscribe(fn)
}

// publishModelChanged fires ModelChanged with the current choice.
func (c *Chat) publishModelChanged() {
	c.modelChanged.Publish(c.modelChoice)
}

// rebuildModelPicker builds (or removes) the model ComboBox and the effort
// label as the first controls of optBar, before any SetDropdowns picker.
// SetDropdowns re-runs it after rebuilding its own pickers, so the model
// picker stays first regardless of call order.
func (c *Chat) rebuildModelPicker() {
	if c.modelCombo != nil {
		c.optBar.RemoveChild(c.modelCombo)
		c.modelCombo = nil
	}
	if c.effortLabel != nil {
		c.optBar.RemoveChild(c.effortLabel)
		c.effortLabel = nil
	}
	if len(c.models) == 0 {
		c.optBar.SetVisible(len(c.optCombos) > 0)
		return
	}
	labels := make([]string, len(c.models))
	for i, m := range c.models {
		labels[i] = m.displayLabel()
	}
	box := NewComboBox(c.ID()+".composer.opt.model", labels)
	box.SetComboVariant(ComboAutocomplete)
	box.SetVariant(theme.TextInputBare)
	box.SetSize(theme.TextInputSizeSmall)
	box.MinWidth = 0
	box.SortOptions = false
	box.GroupBy = func(idx int, _ string) string { return c.models[idx].Group }
	box.SubscribeChanged(func(ev ComboChangeEvent) {
		c.onModelPicked(ev.Index)
	})
	box.onCursorMoved = c.refreshModelEffortFooter
	c.modelCombo = box
	c.optBar.InsertChild(box, 0)
	lbl := NewLabel(c.ID()+".composer.opt.effort", "")
	lbl.SetTextColor(theme.Active().Tokens.OnSurfaceVariant)
	c.effortLabel = lbl
	c.optBar.InsertChild(lbl, 1)
	c.optBar.SetVisible(true)
	c.syncModelPicker()
}

// syncModelPicker reflects modelChoice in the picker combo and the effort
// label, without publishing. The combo's selection is set through SetValue
// with the model label: the trigger then shows the label, and
// ComboAutocomplete stays searchable by label.
func (c *Chat) syncModelPicker() {
	if c.modelCombo == nil {
		return
	}
	m, ok := modelByID(c.models, c.modelChoice.Model)
	if ok {
		c.modelCombo.SetValue(m.displayLabel())
	}
	if c.effortLabel != nil {
		if ok && len(m.Efforts) > 0 && c.modelChoice.Effort != "" {
			c.effortLabel.SetText(formatEffort(c.modelChoice.Effort))
			c.effortLabel.SetVisible(true)
		} else {
			c.effortLabel.SetVisible(false)
		}
	}
}

// onModelPicked handles a model row pick (click or Enter). The combo
// collapses itself; the effort rule re-resolves the effort for the new model.
func (c *Chat) onModelPicked(idx int) {
	if idx < 0 || idx >= len(c.models) {
		return
	}
	m := c.models[idx]
	c.modelChoice = ChatModelChoice{Model: m.ID, Effort: effortForModel(m, c.modelChoice.Effort)}
	c.syncModelPicker()
	c.publishModelChanged()
}

// focusedModel returns the model the open picker is showing the effort row
// for: the keyboard cursor's model, else the selected model. nil when the
// picker is closed or the cursor sits on no model.
func (c *Chat) focusedModel() *ChatModel {
	if c.modelCombo == nil || !c.modelCombo.Expanded() {
		return nil
	}
	if idx := c.modelCombo.cursorIndex(); idx >= 0 && idx < len(c.models) {
		return &c.models[idx]
	}
	return nil
}

// refreshModelEffortFooter rebuilds the picker's pinned footer content for
// the model the cursor or selection is on: a segmented group of its effort
// levels, or no content when it has none. Called on open and whenever the
// cursor or the filter moves.
func (c *Chat) refreshModelEffortFooter() {
	box := c.modelCombo
	if box == nil || !box.Expanded() {
		return
	}
	m := c.focusedModel()
	if m == nil || len(m.Efforts) == 0 {
		box.SetFooterContent(nil)
		return
	}
	holder := NewContainer(box.ID() + ".efforts")
	holder.SetVariant(theme.ContainerPlain)
	holder.SetLayout(layout.NewHorizontalLayout(0))
	holder.SetLayoutCrossAlign(core.AlignCenter)
	grp := NewSegmentedGroup(box.ID()+".effort-group", m.Efforts...)
	grp.SetSize(theme.ButtonSizeSmall)
	for i := range m.Efforts {
		if btn := grp.Button(i); btn != nil {
			btn.SubscribeClicked(func() { c.onModelEffortPicked(m.ID, i) })
		}
	}
	if i := indexOfString(m.Efforts, c.modelChoice.Effort); i >= 0 {
		grp.SetActive(i)
	}
	holder.AddChild(grp)
	box.SetFooterContent(holder)
}

// onModelEffortPicked handles an effort button press in the open picker. The
// model stays as chosen (efforts follow the cursor's model only for display;
// picking one selects it). The list stays open.
func (c *Chat) onModelEffortPicked(modelID string, idx int) {
	m, ok := modelByID(c.models, modelID)
	if !ok || idx < 0 || idx >= len(m.Efforts) {
		return
	}
	if c.modelChoice.Model != m.ID {
		c.modelChoice = ChatModelChoice{Model: m.ID, Effort: m.Efforts[idx]}
	} else {
		c.modelChoice.Effort = m.Efforts[idx]
	}
	c.syncModelPicker()
	c.refreshModelEffortFooter()
	c.publishModelChanged()
}

func indexOfString(xs []string, s string) int {
	for i, x := range xs {
		if x == s {
			return i
		}
	}
	return -1
}
