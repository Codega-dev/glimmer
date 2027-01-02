package inputs

import (
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/theme"
)

// ChatContext is the composer's option snapshot carried with a submission.
// Values maps dropdown ID to its selected value (for example "model" to
// "agentloop / flan"). Empty when the chat has no dropdowns.
type ChatContext struct {
	Values map[string]string
}

// Get reports the selected value for id, or "" when absent.
func (c ChatContext) Get(id string) string {
	if c.Values == nil {
		return ""
	}
	return c.Values[id]
}

// Clone returns a copy so later dropdown changes never mutate a submission
// already published.
func (c ChatContext) Clone() ChatContext {
	if c.Values == nil {
		return ChatContext{}
	}
	out := make(map[string]string, len(c.Values))
	for k, v := range c.Values {
		out[k] = v
	}
	return ChatContext{Values: out}
}

// ChatDropdown declares one composer option picker. ID is the stable key
// carried in ChatContext.Values (for example "model", "thinking",
// "backend"); Label is reserved for a future titled layout and currently
// unused; Options lists the choices in display order; Selected names the
// initial cursor (-1 or out of range means nothing selected); OnChange,
// when non-nil, runs on the UI goroutine after a user commit.
type ChatDropdown struct {
	ID       string
	Label    string
	Options  []string
	Selected int
	OnChange func(string)
}

// snapshotContext reads the live dropdown values. Must run on the UI
// goroutine; trySend already does. When models are set it also adds the
// model picker's choice: ChatContextModel always, ChatContextEffort only
// when the chosen model has an effort.
func (c *Chat) snapshotContext() ChatContext {
	out := make(map[string]string, len(c.optCombos)+2)
	for id, box := range c.optCombos {
		opts := box.Options()
		if box.Selected >= 0 && box.Selected < len(opts) {
			out[id] = opts[box.Selected]
		}
	}
	if len(c.models) > 0 {
		if model, effort := c.ModelChoice(); model != "" {
			out[ChatContextModel] = model
			if effort != "" {
				out[ChatContextEffort] = effort
			}
		}
	}
	if len(out) == 0 {
		return ChatContext{}
	}
	return ChatContext{Values: out}
}

// SetDropdowns replaces the composer's dropdowns. Empty (the default) hides
// them; otherwise one borderless picker per entry (a Bare, small combo: its
// text and a chevron) lays out left to right in the bar under the input,
// after the + button. They are no taller than the bar's icon buttons, so
// adding them never changes the composer's height; when the chat is too
// narrow for everything they give up width and shorten their text, and the
// buttons keep theirs. Order is the slice order — sorting stays off so
// caller priority (model, thinking, backend) survives.
//
// A dropdown whose ID is "model" or "effort" is refused (left out) while
// models are set: those keys belong to the model picker (SetModels), so the
// two never collide in ChatContext.Values.
func (c *Chat) SetDropdowns(defs []ChatDropdown) {
	c.optCombos = map[string]*ComboBox{}
	// Terminal: the previous dropdown pickers are discarded, not reused.
	c.optBar.ClearChildren()
	for _, d := range defs {
		if len(c.models) > 0 && (d.ID == ChatContextModel || d.ID == ChatContextEffort) {
			continue
		}
		d := d
		box := NewComboBox(c.ID()+".composer.opt."+d.ID, append([]string(nil), d.Options...))
		box.SetVariant(theme.TextInputBare)
		box.SetSize(theme.TextInputSizeSmall)
		box.MinWidth = 0
		box.SortOptions = false
		if d.Selected >= 0 && d.Selected < len(d.Options) {
			box.Selected = d.Selected
		}
		box.SubscribeChanged(func(ev ComboChangeEvent) {
			if d.OnChange != nil {
				d.OnChange(ev.Value)
			}
			c.Repaint()
		})
		c.optCombos[d.ID] = box
		c.optBar.AddChild(box)
	}
	c.rebuildModelPicker()
	if b := c.Bounds(); b.W > 0 && b.H > 0 {
		c.Layout(b)
	}
	c.Repaint()
}

// DropdownValue reports the live value of dropdown id, or "" when the
// dropdown is absent or nothing is selected.
func (c *Chat) DropdownValue(id string) string {
	box, ok := c.optCombos[id]
	if !ok {
		return ""
	}
	opts := box.Options()
	if box.Selected < 0 || box.Selected >= len(opts) {
		return ""
	}
	return opts[box.Selected]
}

// SetDropdownOptions replaces the options of dropdown id, keeping the
// selection when it still fits (ComboBox clamps it otherwise). No-op
// when the dropdown is absent. Subscribers do not fire. Use it to feed
// server-driven lists (models) without rebuilding the whole bar.
func (c *Chat) SetDropdownOptions(id string, options []string) {
	box, ok := c.optCombos[id]
	if !ok {
		return
	}
	box.SetOptions(options)
	if b := c.Bounds(); b.W > 0 && b.H > 0 {
		c.Layout(b)
	}
	c.Repaint()
}

// SetDropdownValue selects the first option of dropdown id equal to
// value. No-op when the dropdown is absent or carries no such option.
// Subscribers do not fire — it mirrors external state (a toolbar, a
// restored session), it never routes a user commit.
func (c *Chat) SetDropdownValue(id, value string) {
	box, ok := c.optCombos[id]
	if !ok {
		return
	}
	for i, o := range box.Options() {
		if o == value {
			box.Selected = i
			box.Repaint()
			return
		}
	}
}

// SetPlusMenu replaces the composer's leading + button menu. Empty hides
// the menu affordance; the + button stays as an attach entry point and
// simply publishes Clicked when pressed with no items.
func (c *Chat) SetPlusMenu(items []menus.MenuItem) {
	c.plusBtn.Menu = append([]menus.MenuItem(nil), items...)
}

// SetComposerText replaces the composer's input text and moves the caret
// to the end. Menu actions use it to stage a prefix (for example
// "Commands…" staging "/"); it never submits.
func (c *Chat) SetComposerText(s string) {
	c.input.SetText(s)
	n := len([]rune(s))
	c.input.SetSelection(n, n)
	c.syncComposerHeight()
	c.Repaint()
}

// AppendPlusMenuItem adds one item to the composer's + button menu.
func (c *Chat) AppendPlusMenuItem(item menus.MenuItem) {
	c.plusBtn.Menu = append(c.plusBtn.Menu, item)
}

// PlusMenu returns the composer's leading + button menu items.
func (c *Chat) PlusMenu() []menus.MenuItem {
	return append([]menus.MenuItem(nil), c.plusBtn.Menu...)
}
