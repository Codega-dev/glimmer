package uml

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// EditableLabel is a click-to-edit text widget. While idle it renders as
// a Label; clicking it swaps in a focused TextInput with the value
// pre-selected. Pressing Enter or losing focus commits and fires
// OnCommit(text). Pressing Escape cancels.
//
// It composes an existing Label and TextInput rather than reimplementing
// either — text rendering, focus rules, selection, clipboard, and key
// handling all live in TextInput.
//
// **invariant:** Variant + Size are applied to the inner TextInput on
// every enterEdit() call, so callers can flip them between commits and
// the next edit picks up the change.
type EditableLabel struct {
	*core.BaseWidget
	// Variant selects the MUI TextField look while editing. Defaults to
	// TextInputFilled so in-row edits (UML cards, table cells) read as a
	// light tinted field rather than a heavyweight outlined popup.
	Variant theme.TextInputVariant
	// Size selects the field density while editing. Defaults to
	// TextInputSizeSmall to fit compact rows.
	Size theme.TextInputSize

	label    *inputs.Label
	input    *inputs.TextInput
	text     string
	editing  bool
	commit   core.Publisher[string]
	prevText string
}

// NewEditableLabel constructs an EditableLabel with initial text. Returns
// the widget — wire commit listeners via SubscribeCommitted. Defaults to
// the MUI Filled + Small TextField variant for in-row use; callers
// wanting a fully outlined edit set Variant = TextInputOutlined and Size
// = TextInputSizeMedium before the first interaction.
func NewEditableLabel(id, initial string) *EditableLabel {
	e := &EditableLabel{
		BaseWidget: core.NewBaseWidget(id),
		text:       initial,
		Variant:    theme.TextInputFilled,
		Size:       theme.TextInputSizeSmall,
	}

	e.label = inputs.NewLabel(id+"_lbl", initial)
	e.label.SetParent(e)
	e.label.OnMouseDown = func(ev *core.MouseEvent) {
		if ev.Button == core.MouseButtonLeft {
			e.enterEdit()
			ev.Handled = true
		}
	}

	e.input = inputs.NewTextInput(id + "_in")
	e.input.SetParent(e)
	e.input.SubscribeSubmitted(func() {
		e.commitEdit()
	})
	// Intercept Escape before TextInput's default key handling so the
	// existing arrow / delete / clipboard bindings keep working.
	innerKey := e.input.OnKeyDown
	e.input.OnKeyDown = func(ev *core.KeyEvent) {
		if ev.Key == core.KeyEscape {
			e.cancelEdit()
			ev.Handled = true
			return
		}
		if innerKey != nil {
			innerKey(ev)
		}
	}

	return e
}

// Text returns the current committed text.
func (e *EditableLabel) Text() string { return e.text }

// SetText updates the committed text and refreshes the displayed label.
// No-op while the user is actively editing.
func (e *EditableLabel) SetText(s string) {
	if e.editing {
		return
	}
	e.text = s
	e.label.Text = s
	e.label.Repaint()
}

// SubscribeCommitted registers fn to be called whenever a commit
// completes (Enter or blur after a real change). Returns an unsubscribe
// handle.
func (e *EditableLabel) SubscribeCommitted(fn func(string)) func() {
	return e.commit.Subscribe(fn)
}

// Editing reports whether the widget is currently in edit mode.
func (e *EditableLabel) Editing() bool { return e.editing }

func (e *EditableLabel) enterEdit() {
	if e.editing {
		return
	}
	e.editing = true
	e.prevText = e.text
	e.input.SetText(e.text)
	// Re-apply Variant + Size each time so callers can change them between
	// commits and the next edit reflects the change immediately.
	e.input.SetVariant(e.Variant)
	e.input.SetSize(e.Size)
	// Route through the dispatcher so keyboard events (OnTextInput,
	// OnKeyDown) actually arrive at the input on the very first click.
	// SetFocused alone only flips the widget's local flag — the
	// dispatcher would still send keys to whatever its handleFocusOnClick
	// landed on (typically nothing, since the label is not Focusable), so
	// the first keystroke would be dropped. Set the flag too so unit
	// tests that don't install a dispatcher still see a focused input.
	e.input.SetFocused(true)
	dispatch.SetFocus(e.input)
	e.input.SelectAll()
	e.Repaint()
}

func (e *EditableLabel) commitEdit() {
	if !e.editing {
		return
	}
	e.editing = false
	newText := e.input.Text()
	e.input.SetFocused(false)
	if newText != e.prevText {
		e.text = newText
		e.label.Text = newText
		e.commit.Publish(newText)
	}
	e.Repaint()
}

func (e *EditableLabel) cancelEdit() {
	if !e.editing {
		return
	}
	e.editing = false
	e.input.SetText(e.prevText)
	e.input.SetFocused(false)
	e.Repaint()
}

// Children returns whichever of label/input is active. Hit-testing only
// reaches the inactive one if it's listed, and we want the dispatcher to
// route mouse events to the live widget only.
func (e *EditableLabel) Children() []core.Widget {
	if e.editing {
		return []core.Widget{e.input}
	}
	return []core.Widget{e.label}
}

// Update propagates focus loss into a commit. The editor is in edit mode
// only while the inner TextInput is focused; once focus moves away the
// dispatcher clears IsFocused, which we observe here to fire the commit.
// updateWidgetTree walks Children() recursively so the inner input gets
// its own Update() through that path — we don't call it ourselves.
func (e *EditableLabel) Update() {
	e.BaseWidget.Update()
	if e.editing && !e.input.IsFocused() {
		e.commitEdit()
	}
}

// Measure delegates to the active child.
func (e *EditableLabel) Measure(c render.Constraints) render.Size {
	if e.editing {
		return e.input.Measure(c)
	}
	return e.label.Measure(c)
}

// Layout positions the active child to fill the widget's bounds.
func (e *EditableLabel) Layout(r render.Rect) {
	e.SetBounds(r)
	if e.editing {
		e.input.Layout(r)
	} else {
		e.label.Layout(r)
	}
}

// Draw paints the active child.
func (e *EditableLabel) Draw(s canvas.Surface) {
	if e.editing {
		e.input.Draw(s)
	} else {
		e.label.Draw(s)
	}
}
