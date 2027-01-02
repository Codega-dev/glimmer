package inputs

import (
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func (c *ComboBox) Measure(cs render.Constraints) render.Size {
	if c.syncAdornments() {
		c.Repaint()
	}
	// Sync the value text before measuring so the input sees the actual
	// option string (longest option, in MaxOptionWidth terms). Editable
	// variants leave the input's live text (the filter) alone.
	if !c.filtering {
		// Layout and Draw then find nothing changed, so the repaint is asked for here.
		if label := c.triggerLabel(); c.input.text != label {
			c.input.text = label
			c.input.RepaintSelf()
		}
	}
	natural := c.input.Measure(cs)
	// Both branches size as text + the trigger's chromeWidth: the very box
	// the trigger fits its resting text into, so a combo laid out at its
	// natural width never ellipsizes its own value or prompt.
	chrome := c.input.chromeWidth(c.input.themedStyle())
	if c.MinWidth > 0 {
		// Standalone: the input only knows about the current value, not the
		// full option set. Reserve room for the widest option (and the
		// prompt) so the trigger never resizes as the selection changes,
		// then enforce the floor so a short-option combo still reads as a
		// control.
		textW := render.MeasureUITextWidth(c.input.text)
		if ph := render.MeasureUITextWidth(c.input.placeholder); ph > textW {
			textW = ph
		}
		for _, o := range c.options {
			if w := render.MeasureUITextWidth(o); w > textW {
				textW = w
			}
		}
		if w := textW + chrome; w > natural.W {
			natural.W = w
		}
		if natural.W < c.MinWidth {
			natural.W = c.MinWidth
		}
	} else {
		// Compact: TextInput.Measure floors non-bare fields at the MUI 220px
		// form-field default, which is wrong for an inline picker. Hug the
		// shown value — or the prompt, when there is none — so the box fits
		// its content. The trade-off (resize on selection change) is
		// documented on MinWidth.
		textW := render.MeasureUITextWidth(c.input.text)
		if c.input.text == "" {
			textW = render.MeasureUITextWidth(c.input.placeholder)
		}
		natural.W = textW + chrome
	}
	// Own the trigger's natural height as the intrinsic minimum so a shrinking
	// parent layout can't crush the field and clip its floating label — mirrors
	// the TextInput / NumberInput Min.H floor (CLAUDE.md size-hints contract).
	// Skip when the height is pinned to a fixed size (Max.H != 0).
	if base := c.Base(); base.Hints.Max.H == 0 && natural.H > base.Hints.Min.H {
		base.Hints.Min.H = natural.H
	}
	if c.waitingData() && cs.MaxH > natural.H {
		natural.H = min(80, cs.MaxH)
	}
	return c.ClampToHints(natural, cs)
}
func (c *ComboBox) Layout(r render.Rect) {
	if c.inert() && c.Expanded() {
		c.collapse()
	}
	c.layoutDataState()
	// Repaint only when the chrome actually moved: an unconditional
	// Repaint here re-rasterises the whole tree at the frame rate, since
	// parents re-run child Layout on every pass.
	if c.syncAdornments() {
		c.Repaint()
	}
	// The typing seam follows the variant and the read-only state, however
	// they were set (SetComboVariant re-derives it without the read-only
	// rule), so a read-only trigger's value stays selectable.
	c.syncTriggerTyping()
	if !c.filtering { // editable variants keep the input's live filter text
		newText := c.triggerLabel()
		if c.input.text != newText {
			c.input.text = newText
			c.input.RepaintSelf()
		}
	}
	c.SetBounds(r)
	c.input.Layout(r)
}

// Children exposes the underlying TextInput so the dispatcher routes
// hover / focus events through it (state-layer hover, focus ring).
// Mouse clicks land on the input first but ReadOnly suppresses its
// caret + selection behaviour; the click bubbles up to ComboBox where
// handleClick opens the dropdown. The failed icon is listed only while
// it shows, so its retry click routes then.
func (c *ComboBox) Children() []core.Widget {
	out := []core.Widget{c.input}
	if c.failedData() {
		out = append(out, c.dataErrorFor().IconWidget())
	}
	return out
}

// triggerLabel returns the text painted in the trigger field for the
// current Selection. When ChipDisplay+Multiple is on, returns "" — the
// chip adornment renders the selections instead and the text would
// duplicate them. RenderValue wins when set; otherwise multi-select
// joins selected values with commas and single-select uses Options[Selected].
func (c *ComboBox) triggerLabel() string {
	if c.ChipDisplay && c.Multiple {
		return ""
	}
	if st, _ := c.selectedChipOption(); st.chip {
		return "" // the chip adornment shows it
	}
	sel := c.Selection()
	if c.RenderValue != nil {
		return c.RenderValue(sel)
	}
	if !c.Multiple {
		if c.Selected >= 0 && c.Selected < len(c.options) {
			return c.options[c.Selected]
		}
		return ""
	}
	return c.selectionSummary()
}

// selectionSummary joins the selected option labels with ", " — the string
// the trigger paints when it is not showing chips, and the string the
// trigger's overflow seam tracks when chips carry the selection instead.
func (c *ComboBox) selectionSummary() string {
	sel := c.Selection()
	if len(sel) == 0 {
		return ""
	}
	parts := make([]string, len(sel))
	for i, idx := range sel {
		parts[i] = c.options[idx]
	}
	return strings.Join(parts, ", ")
}
func (c *ComboBox) Draw(s canvas.Surface) {
	if c.inert() && c.Expanded() {
		c.collapse()
	}
	c.drawDataState(s)
	// Trigger chrome (background, border, focus ring, hover state-layer)
	// is painted by the embedded TextInput; we just sync its visible
	// text + adornment wiring, then let it draw. The chevron paints
	// itself as the EndAdornment; the chip paints itself as the
	// StartAdornment when present. Focus state is event-driven (see
	// syncTriggerFocus). The per-frame text sync uses direct field
	// access (same package) to avoid bubbling Repaints / publishing
	// spurious changed events; the explicit !=/RepaintSelf branch in
	// Layout above invalidates the chrome cache when the derived
	// trigger text actually changes.
	c.syncAdornments()
	if !c.filtering { // editable variants keep the input's live filter text
		// A value set since the last Layout: without this the kept picture of the
		// old one would be drawn, and Layout would find nothing changed.
		if label := c.triggerLabel(); c.input.text != label {
			c.input.text = label
			c.input.RepaintSelf()
		}
	}
	c.input.Draw(s)
}
