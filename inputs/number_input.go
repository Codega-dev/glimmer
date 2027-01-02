package inputs

import (
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Geometry constants. The vertical geometry is the frame's own: the Spinner
// buttons are squares of the embedded TextInput's box height and the
// Adornment column measures that box (fieldBoxFloor: 24 / 40 / 48 for Small /
// Medium / Large), so neither can make the field taller than its frame.
const (
	// numberFieldHPad() mirrors the outlined-field horizontal padding
	// (theme.SpacingLg). Used by digitsWidth() to derive the field's
	// intrinsic width from Digits.
	numberFieldHPadMult = 4
	// numberAdornmentBoxW() is the width of the stacked +/- end-adornment
	// chevron column for the default NumberInputAdornment style. Wide
	// enough to give the chevrons a comfortable hit target and to make
	// the left divider clearly separate the column from the value.
	numberAdornmentBoxWMult = 7
)

// NumberInputStyle selects how (and whether) the +/- affordances are
// presented relative to the value field:
//
//   - NumberInputPlain (default) drops the stepper affordance entirely: a
//     bare value field that reads as an ordinary outlined TextField but
//     only accepts numeric input. The value is range-clamped and still
//     arrow-key steppable when focused, but the mouse wheel is ignored so
//     scrolling the page can never nudge it. This is the default because a
//     visible stepper is more often clutter (and a wheel-edit hazard) than
//     a help; opt into a stepper only where stepping is the primary
//     interaction.
//
//   - NumberInputSpinner is the MUI "NumberSpinner" look: square −/+
//     buttons placed flanking the value field. Larger hit targets, ideal
//     for touch devices and narrow value ranges (quantity steppers).
//
//   - NumberInputAdornment is the MUI "NumberField (outlined)" look: a
//     single outlined TextField with the +/- buttons stacked vertically
//     inside the field's right edge as end-adornments. Reads as one
//     compact form field. Mirrors MUI's NumberField
//     (https://mui.com/material-ui/react-number-field/).
type NumberInputStyle int

const (
	// NumberInputPlain is iota 0 so it is both the zero value and the
	// constructor default — a NumberInput with no style set is a plain
	// numeric text field.
	NumberInputPlain NumberInputStyle = iota
	NumberInputSpinner
	NumberInputAdornment
)

// NumberInput is a numeric editor that wraps a TextInput plus an optional
// pair of increment/decrement affordances. Three styles control the visual
// layout: [NumberInputPlain] (default — a bare numeric text field, no
// stepper), [NumberInputSpinner] (MUI NumberSpinner, square buttons
// flanking the field), and [NumberInputAdornment] (MUI NumberField, +/-
// stacked inside the field's right edge).
//
// Drives Value via the text input, the spinners, the mouse wheel (when
// hovered), or the arrow keys (when the input is focused). Clamps to
// [Min, Max] when the range is non-zero (Min == Max == 0 means
// unbounded). Label / HelperText / Error / Required / Variant / Size are
// proxied to the embedded TextInput so the field renders identically to
// a plain MUI TextField with the spinner affordances bolted on.
//
// It draws through TextInput's frame: the field state (Label, HelperText,
// Error + ErrorText, Required, Enabled, ReadOnly, Variant, Size) has one
// copy, on the embedded TextInput, and the catalog registers the shared
// inputs.FieldSpecs for it.
//
// Variants supported (mirrors MUI):
//   - Style: Plain | Adornment | Spinner (visual layout of +/- affordances)
//   - Variant: Outlined (default) | Filled | Bare — the shared field set
//   - Size: Small (24) | Medium (40, default) | Large (48) — the frame's box
//   - Min / Max / Step props (Step is inclusive of spinner clicks,
//     mouse-wheel ticks, and arrow-key nudges)
//   - Label / Required / HelperText / Error / ErrorText supporting-text
//   - Auto-validation: typing a value outside [Min, Max] flips Error
//
// Steppers show, hide or dim by state: a read-only or disabled field hides
// them (the Spinner buttons go and the field spans the whole width; the
// Adornment column leaves the end slot so the value runs to the padding) —
// no control of the set can act. Otherwise each step button is enabled
// unless the value sits at its own limit: at Max only + dims, at Min only
// −, a state signal while its sibling still works.
//
// **invariant:** value is the authoritative numeric value; it is always
// within [Min, Max] when that range is non-zero (Min != Max), and the
// embedded TextInput's displayed text reflects value at all times.
type NumberInput struct {
	*core.BaseWidget
	value    float64
	Min      float64
	Max      float64
	Step     float64
	Decimals int // -1 (default) means render as an integer
	Digits   int // preferred digit capacity (default 3)

	// Grouping inserts thousands separators into the displayed text
	// (en-US grouping: ',' every three digits, '.' decimal point).
	// Display only — committed Value stays a plain float64. Default
	// false so existing fields render byte-identical text.
	Grouping bool

	// Currency is the ISO 4217 code (e.g. "USD") driving display
	// precision when Decimals is -1 and no explicit precision was set:
	// CurrencyPrecision maps it to fractional digits (USD→2, JPY→0,
	// unknown→2). Empty (default) means no currency behavior. Exact
	// money arithmetic stays in project models (int64 minor units —
	// the same pattern the host's accounting handlers use); the widget
	// guarantees exact display/commit text, not exact accumulation.
	Currency string

	// SpinnerStyle picks the visual layout of the +/- affordances.
	// Default is [NumberInputPlain] (a bare numeric text field). Named
	// SpinnerStyle (not Style) to avoid colliding with BaseWidget.SetStyle
	// which takes *render.Style.
	SpinnerStyle NumberInputStyle

	// The field state — Enabled, ReadOnly, Error, HelperText, ErrorText,
	// Required, Label — lives on the embedded TextInput frame (one copy):
	// the setters write the frame and the getters read it. derivedErr is
	// the auto-derived "Must be between Min and Max" text syncFrameState
	// installed as the frame's error text (Error on, no authored text), or
	// "" when the frame's error text is the author's own.
	derivedErr string

	// steppersHidden records whether the steppers are hidden for a read-only
	// or disabled field (refreshButtonState), so the end slot is rebuilt
	// only when that flips.
	steppersHidden bool

	// upGlyph / downGlyph record what each Spinner step button's baked
	// glyph was built for (see syncStepButton).
	upGlyph, downGlyph stepGlyphKey

	changed core.Publisher[float64]

	input      *TextInput
	upButton   *Button           // present in Spinner style; nil in Adornment
	downButton *Button           // present in Spinner style; nil in Adornment
	adornment  *spinnerAdornment // present in Adornment style; nil in Spinner

	// prefix holds the leading text adornment (currency or unit prefix such
	// as "$"); suffix holds the trailing units adornment (such as "s", "px",
	// "frames"). Stored so Prefix()/Suffix() round-trip for the property panel
	// and so rebuildAffordances can re-compose the EndAdornment without
	// losing the units when the spinner style changes.
	prefix string
	suffix string

	suppressEcho bool // guards the text→value path from re-syncing the text
}

// NewNumberInput builds a numeric field. At read access it behaves and
// paints as read-only (no typing, wheel, arrow keys or steppers).
func NewNumberInput(id string) *NumberInput {
	n := &NumberInput{
		BaseWidget:   core.NewBaseWidget(id),
		Step:         1,
		Decimals:     -1,
		Digits:       3,
		SpinnerStyle: NumberInputPlain,
	}
	n.SetStretch(1, 0)

	n.input = NewTextInput(id + "_in")
	// Numeric type filters keystrokes to digits, '.', and '-' at the source
	// (textinput.OnTextInput), so the field genuinely "only accepts numbers"
	// rather than accepting anything and flagging an error after the fact.
	n.input.Type = theme.TextInputTypeNumber
	// Numbers read best right-aligned: digits sit next to the spinner and
	// columns of values line up (the spreadsheet convention).
	n.input.Align = TextAlignRight
	n.input.SubscribeChanged(func(s string) {
		if n.suppressEcho {
			return
		}
		if s == "" || s == "-" {
			n.SetError(false)
			return // mid-edit; wait for a valid number
		}
		v, err := strconv.ParseFloat(s, 64)
		if err != nil {
			n.SetError(true)
			return
		}
		// A value below Min while typing may be a prefix of a valid one (e.g.
		// "6" on the way to "600" in a [100,900] field), so it is NOT flagged
		// live — the blur handler clamps and clears it on commit. Only an
		// over-Max value is definitively wrong (more digits only grow it), so
		// that errors immediately.
		if n.Max > n.Min && v > n.Max {
			n.SetError(true)
		} else {
			n.SetError(false)
		}
		n.applyValue(v, false)
	})
	n.AddChild(n.input)

	// On commit (focus loss) snap the field to its clamped, in-range value and
	// clear any transient typing error, so typing a prefix like "6" toward
	// "600" — or an out-of-range final value — never leaves the field stuck red
	// or showing text that disagrees with the clamped value. A ValidateOnBlur
	// field (or one already showing a validation error) checks itself instead,
	// so a tab-through surfaces a required-empty error without waiting for
	// save, and a still-failing error is not clobbered by the host's
	// SetError(false).
	n.input.SubscribeBlurred(func() {
		if n.suppressEcho {
			return
		}
		// ValidateOnBlur checks the typed text (before the clamp snap, which
		// would clear a required-empty field's error); otherwise the snap
		// clears the transient typing error — unless Validate already owns a
		// validation error, which the snap would clobber.
		if n.input.ValidateOn() == ValidateOnBlur {
			n.Validate()
			n.applyValue(n.value, true)
		} else {
			n.applyValue(n.value, true)
			if n.input.ownsError {
				n.Validate()
			} else {
				n.SetError(false)
			}
		}
	})

	// Number fields select-all on focus (the spinner convention) so typing or
	// pasting replaces the value instead of inserting into it — otherwise
	// editing "400" by pasting "600" yields "400600", an out-of-range number
	// that errors. Wraps the TextInput's own focus handler rather than replacing
	// it.
	prevFocus := n.input.OnFocus
	n.input.OnFocus = func(ev *core.FocusEvent) {
		if prevFocus != nil {
			prevFocus(ev)
		}
		if ev.Gained {
			n.input.SelectAll()
		}
	}

	n.OnWheel = func(ev *core.WheelEvent) {
		if ev.DY == 0 || n.inert() {
			return
		}
		// Plain style never steps on the wheel — it's a pure numeric text
		// field. The stepper styles step only when the field is focused, so
		// scrolling the page past an unfocused field can't nudge its value
		// (the React Aria / Qt convention; avoids the classic wheel footgun
		// of accidentally editing a number while scrolling).
		if n.SpinnerStyle == NumberInputPlain || !n.input.IsFocused() {
			return
		}
		if ev.DY > 0 {
			n.applyValue(n.value+n.Step, true)
		} else {
			n.applyValue(n.value-n.Step, true)
		}
		ev.Handled = true
	}
	n.OnKeyDown = func(ev *core.KeyEvent) {
		if n.inert() {
			return
		}
		// Shift+Arrow nudges by 10x Step, mirroring MUI's `largeStep`.
		step := n.Step
		if ev.Modifiers.Has(core.ModShift) {
			step *= 10
		}
		switch ev.Key {
		case core.KeyArrowUp:
			n.applyValue(n.value+step, true)
			ev.Handled = true
		case core.KeyArrowDown:
			n.applyValue(n.value-step, true)
			ev.Handled = true
		}
	}

	n.refreshText()
	n.rebuildAffordances()
	return n
}

// rebuildAffordances installs the +/- affordances appropriate for the
// current Style, tearing down the old set. Called from NewNumberInput
// and SetStyle. The TextInput stays put across style swaps so caret
// state survives a Style change at runtime.
func (n *NumberInput) rebuildAffordances() {
	// Tear down any existing spinner buttons / adornment.
	if n.upButton != nil {
		n.RemoveChild(n.upButton)
		n.upButton = nil
	}
	if n.downButton != nil {
		n.RemoveChild(n.downButton)
		n.downButton = nil
	}
	n.adornment = nil
	n.input.SetEndAdornment(nil)
	n.input.EndAdornmentFlush = false
	n.input.SquareCorners = false
	n.steppersHidden = n.inert()

	switch n.SpinnerStyle {
	case NumberInputAdornment:
		n.adornment = newSpinnerAdornment(n.ID()+"_sp",
			func() { n.applyValue(n.value+n.Step, true) },
			func() { n.applyValue(n.value-n.Step, true) },
		)
	case NumberInputSpinner:
		n.upButton = newSpinnerStepButton(n.ID()+"_up", theme.IconAdd, func() { n.applyValue(n.value+n.Step, true) })
		n.downButton = newSpinnerStepButton(n.ID()+"_dn", theme.IconRemove, func() { n.applyValue(n.value-n.Step, true) })
		// Spinner sandwiches the input between square buttons; the input
		// must drop its rounded corners so the three segments join as one
		// rectangle (refreshButtonState restores them while the buttons
		// are hidden).
		n.input.SquareCorners = true
		n.AddChild(n.downButton)
		n.AddChild(n.upButton)
	default: // NumberInputPlain
		// No stepper affordance: the teardown above already cleared the
		// adornment / buttons, so a plain value field is all that remains.
	}
	// Re-compose the trailing adornment so a units suffix survives style
	// swaps and coexists with the Adornment spinner column.
	n.syncEndAdornment()
	n.refreshButtonState()
}

// syncStartAdornment rebuilds the leading adornment from the stored prefix.
func (n *NumberInput) syncStartAdornment() {
	if n.prefix == "" {
		n.input.SetStartAdornment(nil)
		return
	}
	n.input.SetStartAdornment(newPrefixAdornment(n.ID()+"_prefix", n.prefix))
}

// syncEndAdornment rebuilds the trailing adornment from the stored suffix
// and the current spinner style. A suffix and the Adornment spinner share
// the single TextInput EndAdornment slot, so when both are present they
// are composed in a numberEndGroup (units text left of the +/- column);
// otherwise whichever is present occupies the slot alone.
//
// A read-only or disabled field leaves the spinner column out of the slot
// (the column is hidden: no stepper can act), so the value runs to the
// padding.
func (n *NumberInput) syncEndAdornment() {
	hasSpinner := n.adornment != nil && !n.inert()
	hasSuffix := n.suffix != ""
	switch {
	case hasSpinner && hasSuffix:
		n.input.SetEndAdornment(newNumberEndGroup(n.ID()+"_end", n.suffix, n.adornment))
		n.input.EndAdornmentFlush = true
	case hasSpinner:
		n.input.SetEndAdornment(n.adornment)
		n.input.EndAdornmentFlush = true
	case hasSuffix:
		n.input.SetEndAdornment(newPrefixAdornment(n.ID()+"_suffix", n.suffix))
		n.input.EndAdornmentFlush = false
	default:
		n.input.SetEndAdornment(nil)
		n.input.EndAdornmentFlush = false
	}
}

// SetSpinnerStyle swaps the spinner-affordance layout at runtime. Named
// SetSpinnerStyle (not SetStyle) to avoid colliding with the embedded
// BaseWidget.SetStyle method which takes *render.Style.
func (n *NumberInput) SetSpinnerStyle(s NumberInputStyle) {
	if n.SpinnerStyle == s {
		return
	}
	n.SpinnerStyle = s
	n.rebuildAffordances()
	n.Repaint()
}

// SubscribeChanged registers fn to be called whenever the numeric value changes.
func (n *NumberInput) SubscribeChanged(fn func(float64)) func() {
	return n.changed.Subscribe(fn)
}

// SubscribeBlurred registers fn to be called when the field loses focus — the
// "done editing" boundary, e.g. for persisting after a typing burst rather than
// on every keystroke. Returns a handle that unsubscribes fn when called.
func (n *NumberInput) SubscribeBlurred(fn func()) func() {
	return n.input.SubscribeBlurred(fn)
}

// Value returns the current numeric value.
func (n *NumberInput) Value() float64 { return n.value }

func (n *NumberInput) SetValue(v float64) { n.applyValue(v, true) }

func (n *NumberInput) SetRange(min, max float64) {
	n.Min, n.Max = min, max
	n.applyValue(n.value, true) // re-clamp
	n.syncErrorText()           // the derived range message follows the bounds
}

// SetError toggles the frame's error state (the 2px Error ring and the
// error row) and repaints.
func (n *NumberInput) SetError(err bool) {
	if n.input.Error() == err {
		return
	}
	n.input.SetError(err)
	n.syncFrameState()
}

// Error reports whether the frame shows its error state.
func (n *NumberInput) Error() bool { return n.input.Error() }

// SetErrorText sets the frame's error supporting text. Empty with Error on
// falls back to the derived "Must be between Min and Max" message when
// bounds are set.
func (n *NumberInput) SetErrorText(s string) {
	n.input.SetErrorText(s)
	n.derivedErr = ""
	n.syncFrameState()
}

// ErrorText returns the authored error text ("" when the frame shows the
// derived range message).
func (n *NumberInput) ErrorText() string {
	if t := n.input.ErrorText(); t != n.derivedErr {
		return t
	}
	return ""
}

// SetHelperText sets the frame's helper text, shown below the box when the
// field is not in error.
func (n *NumberInput) SetHelperText(s string) {
	n.input.SetHelperText(s)
	n.syncFrameState()
}

// HelperText returns the frame's helper text.
func (n *NumberInput) HelperText() string { return n.input.HelperText() }

// SetLabel proxies the Label through to the embedded TextInput (MUI's
// floating / fixed label above the field).
func (n *NumberInput) SetLabel(label string) {
	n.input.SetLabel(label)
}

// Label returns the embedded TextInput's Label (the floating label
// above the field).
func (n *NumberInput) Label() string { return n.input.Label() }

// SetRequired marks the field as required (appends a red asterisk to
// the Label). Proxied to the embedded TextInput.
func (n *NumberInput) SetRequired(required bool) {
	n.input.SetRequired(required)
	n.syncFrameState()
}

// Required reports whether the field is marked required — the getter half of
// SetRequired, so the property panel can surface and round-trip it.
func (n *NumberInput) Required() bool { return n.input.Required }

// ValidationMessage returns the message Validate shows when a check fails.
// Empty (the default) uses each check's own default message: the required
// message, or the range message for an out-of-range value. The setting lives
// on the embedded TextInput, which the field's catalog writes to.
func (n *NumberInput) ValidationMessage() string { return n.input.ValidationMessage() }

// SetValidationMessage replaces the message Validate shows when a check
// fails; empty restores the per-check defaults.
func (n *NumberInput) SetValidationMessage(s string) { n.input.SetValidationMessage(s) }

// ValidateOn returns when the field checks itself: ValidateAll only, or also
// on focus loss.
func (n *NumberInput) ValidateOn() ValidateTrigger { return n.input.ValidateOn() }

// SetValidateOn changes when the field checks itself.
func (n *NumberInput) SetValidateOn(v ValidateTrigger) { n.input.SetValidateOn(v) }

// Validate runs the field's checks: a required field may not be empty, and
// the typed value must parse and lie within [Min, Max] when the range is set.
// On a failure it shows the failure (sets the error and its text —
// ValidationMessage, or the required message, or the existing range message)
// and reports false; on a pass it clears only an error it showed itself
// (restoring the host's error text) and reports true, leaving a host-set
// error untouched. The error, its text and the owned-error bookkeeping all
// live on the embedded TextInput (set directly, bypassing the frame's
// derived range-text sync so the shown text is authoritative).
func (n *NumberInput) Validate() bool {
	raw := strings.ReplaceAll(n.input.Text(), ",", "")
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "-" || trimmed == "." {
		if n.Required() {
			n.input.showValidationError(n.input.requiredMessage())
			return false
		}
		n.input.clearValidationError()
		return true
	}
	v, err := strconv.ParseFloat(trimmed, 64)
	if err != nil {
		msg := n.input.ValidationMessage()
		if msg == "" {
			msg = "Enter a number"
		}
		n.input.showValidationError(msg)
		return false
	}
	if n.Max > n.Min && (v < n.Min || v > n.Max) {
		msg := n.input.ValidationMessage()
		if msg == "" {
			msg = n.rangeErrorText()
		}
		n.input.showValidationError(msg)
		return false
	}
	n.input.clearValidationError()
	return true
}

// revalidateAfterChange re-runs Validate once a validation error has shown,
// so the error clears as soon as the value is fixed (the Material
// behaviour), whatever ValidateOn says.
func (n *NumberInput) revalidateAfterChange() {
	if n.input.ownsError {
		n.Validate()
	}
}

// SetPlaceholder / Placeholder proxy the embedded TextInput's placeholder
// (ghost text shown while the value field is empty).
func (n *NumberInput) SetPlaceholder(s string) { n.input.SetPlaceholder(s) }
func (n *NumberInput) Placeholder() string     { return n.input.Placeholder() }

// Align / SetAlign forward the embedded TextInput's value alignment. A
// NumberInput defaults to TextAlignRight (digits by the spinner, columns line
// up); exposed as a direct method pair so the property panel can surface and
// round-trip it.
func (n *NumberInput) Align() TextAlign { return n.input.Align }
func (n *NumberInput) SetAlign(a TextAlign) {
	n.input.Align = a
	n.input.Repaint()
}

// Variant returns the embedded TextInput's MUI variant (Filled / Outlined /
// Bare). Settable via SetVariant.
func (n *NumberInput) Variant() theme.TextInputVariant { return n.input.Variant() }

// SetVariant proxies the MUI variant through to the embedded TextInput.
// Default is Outlined (the shared field default).
func (n *NumberInput) SetVariant(v theme.TextInputVariant) {
	n.input.SetVariant(v)
	n.syncFrameState()
}

// Size returns the embedded TextInput's density (Medium / Small). Settable
// via SetSize — the getter half SetSize always lacked, so the property panel and
// callers can read back what was set.
func (n *NumberInput) Size() theme.TextInputSize { return n.input.Size() }

// SetSize proxies the field Size (Small / Medium / Large) through to the
// embedded TextInput; the Spinner step buttons follow it (a Small field gets
// Small Icon Buttons, so a step button never outgrows its square).
func (n *NumberInput) SetSize(s theme.TextInputSize) {
	n.input.SetSize(s)
	n.syncFrameState()
}

// SetEnabled toggles the frame's enabled state. When false the field and
// value render at disabled tones and every interaction (typing, wheel,
// arrow keys, steppers) is suppressed. Mirrors MUI's `disabled` prop.
func (n *NumberInput) SetEnabled(enabled bool) {
	n.input.SetEnabled(enabled)
	n.syncFrameState()
}

// Enabled reports whether the frame is enabled (true by default).
func (n *NumberInput) Enabled() bool { return n.input.Enabled }

// SetReadOnly toggles the frame's read-only state: the value stays
// selectable and copyable behind the faint read-only ring, but typing,
// wheel, arrow keys and steppers are suppressed. Mirrors MUI's `readOnly`.
func (n *NumberInput) SetReadOnly(readOnly bool) {
	n.input.SetReadOnly(readOnly)
	n.syncFrameState()
}

// ReadOnly reports whether the frame is read-only.
func (n *NumberInput) ReadOnly() bool { return n.input.ReadOnly }

// inert reports whether no value-mutating interaction can act: the field
// is disabled or read-only.
func (n *NumberInput) inert() bool { return !n.input.Enabled || n.input.ReadOnlyEffective() }

// syncFrameState re-derives everything that follows the frame's state after
// a setter (or a catalog FieldSpec, which writes the frame directly) moved
// it: the derived range error text and the steppers.
func (n *NumberInput) syncFrameState() {
	n.syncErrorText()
	n.refreshButtonState()
	n.Repaint()
}

// syncErrorText feeds the frame the out-of-range auto-error: with Error on
// and no authored error text, the frame shows the derived "Must be between
// Min and Max" message; any authored text wins, and turning Error off (or
// clearing the bounds) withdraws the derived text.
func (n *NumberInput) syncErrorText() {
	cur := n.input.ErrorText()
	if n.derivedErr != "" && cur == n.derivedErr {
		cur = "" // ours, not the author's
	}
	n.derivedErr = ""
	if cur == "" && n.input.Error() {
		if d := n.rangeErrorText(); d != "" {
			n.derivedErr = d
			cur = d
		}
	}
	n.input.SetErrorText(cur)
}

// Prefix returns the leading text adornment (currency or unit prefix such
// as "$"). Empty means no prefix. Settable via SetPrefix — the getter half
// SetPrefix always lacked, so the property panel can surface and round-trip it.
func (n *NumberInput) Prefix() string { return n.prefix }

// SetPrefix installs a leading text adornment (currency or unit prefix
// such as "$" or "kg") inside the field's left edge. Pass "" to clear.
// Mirrors MUI's `InputAdornment position="start"` text content.
func (n *NumberInput) SetPrefix(text string) {
	if n.prefix == text {
		return
	}
	n.prefix = text
	n.syncStartAdornment()
	n.input.Repaint()
	n.Repaint()
}

// Suffix returns the trailing units adornment (such as "s", "px", or
// "frames"). Empty means no suffix. Settable via SetSuffix — the getter
// half SetSuffix always lacked, so the property panel can surface and
// round-trip it.
func (n *NumberInput) Suffix() string { return n.suffix }

// SetSuffix installs a trailing text adornment (unit suffix such as " px",
// " degrees", or " frames") inside the field's right edge. Pass "" to clear.
// Mirrors MUI's `InputAdornment position="end"` text content and Qt's
// QSpinBox.setSuffix(). Coexists with the Adornment spinner style: when
// both are present the suffix renders left of the +/- column.
func (n *NumberInput) SetSuffix(text string) {
	if n.suffix == text {
		return
	}
	n.suffix = text
	n.syncEndAdornment()
	n.input.Repaint()
	n.Repaint()
}

// effectiveErrorText returns the authored ErrorText if set, otherwise the
// derived "Must be between Min and Max" message when bounds are configured.
func (n *NumberInput) effectiveErrorText() string {
	if t := n.ErrorText(); t != "" {
		return t
	}
	return n.rangeErrorText()
}

// rangeErrorText is the derived out-of-range message, "" when unbounded.
func (n *NumberInput) rangeErrorText() string {
	if n.Max > n.Min {
		return "Must be between " + strconv.FormatFloat(n.Min, 'f', -1, 64) +
			" and " + strconv.FormatFloat(n.Max, 'f', -1, 64)
	}
	return ""
}

func (n *NumberInput) applyValue(v float64, syncText bool) {
	if n.Max > n.Min {
		if v < n.Min {
			v = n.Min
		}
		if v > n.Max {
			v = n.Max
		}
	}
	if v == n.value && !syncText {
		return
	}
	changed := v != n.value
	n.value = v
	if syncText {
		n.refreshText()
	}
	n.refreshButtonState()
	if changed {
		n.changed.Publish(v)
		n.Repaint()
	}
	// A shown validation error clears as soon as the value is fixed, whatever
	// ValidateOn says — the spinner, wheel, arrow keys and programmatic sets
	// all funnel through here.
	n.revalidateAfterChange()
}

func (n *NumberInput) refreshText() {
	s := formatNumber(n.value, effectiveDecimals(n.Decimals, n.Currency), n.Grouping)
	if n.input.text == s {
		return
	}
	n.suppressEcho = true
	n.input.text = s
	if n.input.caretPos > len([]rune(s)) {
		n.input.caretPos = len([]rune(s))
	}
	n.suppressEcho = false
	n.input.Repaint()
}

// effectiveDecimals resolves the fractional digits to display: an
// explicit Decimals (>= 0) always wins; otherwise a set Currency maps
// through CurrencyPrecision; with neither set the historic integer
// default (-1 → 0 digits) is preserved.
func effectiveDecimals(decimals int, currency string) int {
	if decimals >= 0 {
		return decimals
	}
	if strings.TrimSpace(currency) != "" {
		return CurrencyPrecision(currency)
	}
	return 0
}

// CurrencyPrecision maps an ISO 4217 code to its minor-unit digits.
// Zero-decimal currencies (JPY, KRW, VND, and peers) map to 0; three-
// decimal ones (BHD, KWD, OMR, and peers) map to 3; everything else —
// including unknown or empty codes — maps to 2.
func CurrencyPrecision(code string) int {
	switch strings.ToUpper(strings.TrimSpace(code)) {
	case "BIF", "CLP", "DJF", "GNF", "ISK", "JPY", "KMF", "KRW",
		"PYG", "RWF", "UGX", "UYI", "VND", "VUV", "XAF", "XOF", "XPF":
		return 0
	case "BHD", "IQD", "JOD", "KWD", "LYD", "OMR", "TND":
		return 3
	default:
		return 2
	}
}

// formatNumber renders v with prec fractional digits (half-up),
// inserting ',' thousands separators into the integer part when
// grouping is true. Grouping follows en-US placement; full locale
// decimal/group separators are a follow-up, not this change.
func formatNumber(v float64, prec int, grouping bool) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return strconv.FormatFloat(v, 'f', prec, 64)
	}
	scale := math.Pow(10, float64(prec))
	rounded := math.Round(v*scale) / scale
	// Eliminate negative zero so "-0.00" never renders for tiny negatives.
	if rounded == 0 {
		rounded = 0
	}
	s := strconv.FormatFloat(rounded, 'f', prec, 64)
	if !grouping {
		return s
	}
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	intPart, fracPart := s, ""
	if i := strings.IndexByte(s, '.'); i >= 0 {
		intPart, fracPart = s[:i], s[i:]
	}
	s = groupDigits(intPart) + fracPart
	if neg {
		s = "-" + s
	}
	return s
}

// groupDigits inserts ',' every three digits into a bare integer part.
func groupDigits(intPart string) string {
	if len(intPart) <= 3 {
		return intPart
	}
	var b strings.Builder
	lead := len(intPart) % 3
	if lead == 0 {
		lead = 3
	}
	b.WriteString(intPart[:lead])
	for i := lead; i < len(intPart); i += 3 {
		b.WriteByte(',')
		b.WriteString(intPart[i : i+3])
	}
	return b.String()
}

// refreshButtonState applies the stepper show / hide / dim rule (see
// NumberInput): a read-only or disabled field hides the steppers; otherwise
// + is disabled (dimmed) only at Max and − only at Min, mirroring MUI's
// stepper. Works for both styles.
func (n *NumberInput) refreshButtonState() {
	hide := n.inert()
	atMin := n.Max > n.Min && n.value <= n.Min
	atMax := n.Max > n.Min && n.value >= n.Max
	upOn := !atMax && !hide
	dnOn := !atMin && !hide
	for _, b := range []*Button{n.upButton, n.downButton} {
		if b != nil && b.IsVisible() == hide {
			b.SetVisible(!hide)
			n.Repaint()
		}
	}
	if n.SpinnerStyle == NumberInputSpinner {
		// The frame joins the square buttons as one rectangle; alone it
		// keeps its own corners.
		n.input.SquareCorners = !hide
	}
	if n.steppersHidden != hide {
		n.steppersHidden = hide
		n.syncEndAdornment()
		n.input.Repaint()
		n.Repaint()
	}
	if n.upButton != nil {
		n.upButton.SetEnabled(upOn)
	}
	if n.downButton != nil {
		n.downButton.SetEnabled(dnOn)
	}
	n.syncStepButtons()
	if n.adornment != nil {
		n.adornment.size = n.input.Size()
		n.adornment.setEnabledUp(upOn)
		n.adornment.setEnabledDown(dnOn)
	}
}

// Input returns the embedded TextInput so callers can attach validators.
func (n *NumberInput) Input() *TextInput { return n.input }

// digitsWidth returns the pixel width needed to fit Digits "0" glyphs
// inside the value field, plus the field's left/right padding plus (in
// Adornment style) the end-adornment column plus any prefix / suffix
// units text so the value glyphs never overlap the adornments.
func (n *NumberInput) digitsWidth() int {
	d := n.Digits
	if d < 1 {
		d = 1
	}
	zeroW := render.MeasureUITextWidth("0")
	w := zeroW*d + 2*numberFieldHPad()
	if n.SpinnerStyle == NumberInputAdornment {
		// Reserve the adornment column inside the field's right padding so
		// the value glyphs never overlap the +/- chevrons.
		w += numberAdornmentBoxW()
	}
	if n.prefix != "" {
		w += render.MeasureUITextWidth(n.prefix)
	}
	if n.suffix != "" {
		w += render.MeasureUITextWidth(n.suffix)
		if n.SpinnerStyle == NumberInputAdornment {
			// The composed suffix+spinner group separates the units text
			// from the +/- column with numberEndGap.
			w += numberEndGap()
		}
	}
	return w
}

// DigitsWidth returns the total intrinsic width a NumberInput needs to fit
// its current Digits capacity. For Spinner style it includes the two
// flanking buttons; for Adornment style the adornment column is already
// inside the field, so the total is just digitsWidth().
func (n *NumberInput) DigitsWidth() int {
	w := n.digitsWidth()
	if n.SpinnerStyle == NumberInputSpinner {
		w += 2 * n.spinnerSide()
	}
	return w
}

// spinnerSide is the Spinner step button's edge: the frame's box height
// (24 / 40 / 48 for Small / Medium / Large at the default theme), so the
// buttons are squares that sit on the box rows and never make the field
// taller than its frame.
func (n *NumberInput) spinnerSide() int {
	return n.input.fieldHeight(n.input.themedStyle())
}

func (n *NumberInput) Measure(c render.Constraints) render.Size {
	w := n.DigitsWidth()
	// The frame sits between the Spinner buttons, so its label and its
	// helper / error row must fit inside the width the buttons leave.
	buttons := 0
	if n.SpinnerStyle == NumberInputSpinner {
		buttons = 2 * n.spinnerSide()
	}

	// Grow the widget if the floating label would not fit in the value
	// strip (left of the adornment column). Without this, a long label
	// would draw over the divider into the +/- column.
	if label := n.labelDisplay(); label != "" {
		labelW := render.MeasureUITextWidth(label) + 2*numberFieldHPad() + 6 + buttons
		if n.SpinnerStyle == NumberInputAdornment {
			labelW += numberAdornmentBoxW()
		}
		if n.prefix != "" {
			labelW += render.MeasureUITextWidth(n.prefix)
		}
		if n.suffix != "" {
			labelW += render.MeasureUITextWidth(n.suffix)
			if n.SpinnerStyle == NumberInputAdornment {
				labelW += numberEndGap()
			}
		}
		if labelW > w {
			w = labelW
		}
	}
	// Grow if the supporting-text row would otherwise be clipped — the
	// helper / error message should be fully visible inline with the field.
	if support := n.supportingTextDisplay(); support != "" {
		sw := render.MeasureRichText(support, fieldCaption()) + 2*numberFieldHPad() + buttons
		if sw > w {
			w = sw
		}
	}

	// w is the field's legible floor (digits / label / supporting text). Own it
	// as the intrinsic minimum width so a shrinking parent — e.g. a grid column
	// that can't fit every cell — never crushes the label below where it clips
	// (CLAUDE.md size-hints contract). Skip when the width is pinned to a fixed
	// size (Max.W != 0) so an explicit host override still wins.
	if base := n.Base(); base.Hints.Max.W == 0 && w > base.Hints.Min.W {
		base.Hints.Min.W = w
	}

	// The frame's natural Measure is the height in every style: label row,
	// box and the helper / error row (painted once, by the frame). The
	// Spinner buttons are squares of the box, so they add width only.
	inW := w - buttons
	h := n.input.Measure(render.Constraints{MaxW: inW, MaxH: c.MaxH}).H
	// Own h as the intrinsic minimum height so a shrinking parent layout can't
	// crush the field and clip its floating label — the height-axis twin of the
	// Min.W floor above (CLAUDE.md size-hints contract). Skip when the height is
	// pinned to a fixed size (Max.H != 0) so an explicit override still wins.
	if base := n.Base(); base.Hints.Max.H == 0 && h > base.Hints.Min.H {
		base.Hints.Min.H = h
	}
	return n.ClampToHints(render.Size{W: w, H: h}, c)
}

// labelDisplay returns the label text (with " *" appended for required)
// or "" when no label is set. Used by Measure to size around the label.
func (n *NumberInput) labelDisplay() string {
	if n.input.Label() == "" {
		return ""
	}
	if n.input.Required {
		return n.input.Label() + " *"
	}
	return n.input.Label()
}

// supportingTextDisplay returns whichever of ErrorText / HelperText is
// currently visible below the field, or "" if no supporting row is shown.
func (n *NumberInput) supportingTextDisplay() string {
	if n.Error() {
		return n.effectiveErrorText()
	}
	return n.HelperText()
}

func (n *NumberInput) Layout(r render.Rect) {
	n.SetBounds(r)
	n.refreshButtonState()

	switch n.SpinnerStyle {
	case NumberInputSpinner:
		n.layoutSpinner(r)
	default:
		n.layoutAdornment(r)
	}
}

// layoutAdornment lays out the embedded TextInput at full width; its own
// Layout positions the EndAdornment (our spinnerAdornment) at the field's
// right edge. When the parent layout hands us more vertical space than
// the field needs (e.g. a Horizontal container with AlignStretch
// cross-axis), center the field in the allocated rect so the chevrons
// don't strand at the top — mirrors what layoutSpinner already does.
func (n *NumberInput) layoutAdornment(r render.Rect) {
	if h := n.input.Measure(render.Constraints{MaxW: r.W}).H; r.H > h {
		r.Y += (r.H - h) / 2
		r.H = h
	}
	n.input.Layout(r)
}

// layoutSpinner lays out the flanking-button layout: square − on the left,
// the frame in the middle, square + on the right. The buttons are squares of
// the frame's box height and sit on the box rows only (below the Outlined
// label reserve), so the borders meet flush along the top and bottom edges;
// the frame's helper / error row paints once, under the box between them.
//
// While the field is read-only or disabled the buttons are hidden and the
// frame takes the whole width.
// spinnerDividers reports whether the frame's drawChrome must thin the
// shared seam to one border-width divider: a Spinner NumberInput with
// visible step buttons in the Outlined variant.
func (n *NumberInput) spinnerDividers() bool {
	return n.SpinnerStyle == NumberInputSpinner && !n.steppersHidden && n.input != nil && n.input.Variant() == theme.TextInputOutlined
}

func (n *NumberInput) layoutSpinner(r render.Rect) {
	side := n.spinnerSide()
	if n.steppersHidden {
		if h := n.input.Measure(render.Constraints{MaxW: r.W}).H; r.H > h {
			r.Y += (r.H - h) / 2
			r.H = h
		}
		n.input.Layout(r)
		return
	}
	inputW := r.W - 2*side
	if inputW < 0 {
		inputW = 0
	}
	if h := n.input.Measure(render.Constraints{MaxW: inputW}).H; r.H > h {
		r.Y += (r.H - h) / 2
		r.H = h
	}
	bodyTop := r.Y + n.input.naturalLabelRow()
	if n.downButton != nil {
		n.downButton.Layout(render.Rect{X: r.X, Y: bodyTop, W: side, H: side})
	}
	n.input.Layout(render.Rect{X: r.X + side, Y: r.Y, W: inputW, H: r.H})
	if n.upButton != nil {
		n.upButton.Layout(render.Rect{X: r.X + side + inputW, Y: bodyTop, W: side, H: side})
	}
	n.syncStepButtons()
}

// newSpinnerStepButton builds the square +/- stepper flanking the value
// field in NumberInputSpinner style. Composed from the shared Button Icon
// chrome — hover/press state-layer wash and disabled fade come from
// circleBtnStyles, the same table every other icon button in the package
// resolves through — instead of a hand-rolled widget with its own
// hot/pressed bools and FillRect-painted borders. syncStepButton applies
// what follows the field: the Button Size, the shape (the value field's
// role for an Outlined field, Sharp otherwise), the border and the
// state-tinted glyph.
// applySpinnerStepCorners pins a Spinner step button's outer corners to
// the value field's shape role and its inner corners to square, so the
// group reads as one rounded control; the disabled frame carries the same
// corners. The DisabledStyle's own TextColor stays the disabled tone.
func applySpinnerStepCorners(b *Button, right bool, field *TextInput) {
	r := theme.ShapeRadius(field.Shape(), b.Bounds().W, b.Bounds().H)
	if b.Bounds().W <= 0 || b.Bounds().H <= 0 {
		r = theme.ShapeRadius(field.Shape(), fieldBoxFloor(field.Size()), fieldBoxFloor(field.Size()))
	}
	tl, tr, bl, br := 0, 0, 0, 0
	if right {
		tr, br = r, r
	} else {
		tl, bl = r, r
	}
	// Already pinned to these corners with this border: re-pinning would
	// rebuild the resolved styles and dirty the frame on every pass.
	if b.pinnedCorners && b.NormalStyle != nil && b.DisabledStyle != nil &&
		b.NormalStyle.BorderRadiusTL == tl && b.NormalStyle.BorderRadiusTR == tr &&
		b.NormalStyle.BorderRadiusBL == bl && b.NormalStyle.BorderRadiusBR == br &&
		b.NormalStyle.BorderColor != nil && *b.NormalStyle.BorderColor == b.BorderColor.Resolve(theme.Active().Tokens) &&
		b.NormalStyle.BorderWidth == b.BorderWidth.Resolve(theme.Active().Tokens) {
		return
	}
	b.pinnedCorners = true
	pin := func(s *render.Style) *render.Style {
		if s == nil {
			return nil
		}
		c := s.CloneForWrite()
		c.BorderRadius = 0
		c.BorderRadiusTL, c.BorderRadiusTR, c.BorderRadiusBL, c.BorderRadiusBR = tl, tr, bl, br
		bc := b.BorderColor.Resolve(theme.Active().Tokens)
		c.BorderColor = &bc
		c.BorderWidth = b.BorderWidth.Resolve(theme.Active().Tokens)
		return c
	}
	b.NormalStyle = pin(b.rNormal)
	b.HoverStyle = pin(b.rHover)
	b.PressStyle = pin(b.rPressed)
	b.DisabledStyle = pin(b.rDisabled)
	b.rebuildResolvedStyles()
	b.applyVisualState()
}

func newSpinnerStepButton(id, icon string, onTap func()) *Button {
	b := NewButton(id, "")
	b.SetVariant(theme.ButtonIcon)
	b.SetShape(render.Sharp)
	b.SetStartIcon(icon)
	b.Label.Align = TextAlignCenter
	switch icon {
	case theme.IconAdd:
		b.SetTooltip("Increase")
	case theme.IconRemove:
		b.SetTooltip("Decrease")
	}
	if onTap != nil {
		b.SubscribeClicked(func() { onTap() })
	}
	return b
}

// syncStepButtons brings both Spinner step buttons in line with the field:
// see syncStepButton. Called from refreshButtonState and layoutSpinner, so a
// Size, Variant, state or theme change reaches the buttons.
func (n *NumberInput) syncStepButtons() {
	n.upGlyph = syncStepButton(n.upButton, theme.IconAdd, true, n.input, n.upGlyph)
	n.downGlyph = syncStepButton(n.downButton, theme.IconRemove, false, n.input, n.downGlyph)
}

// stepButtonSize maps a field Size to the Icon Button Size of its Spinner
// step buttons (Small → Small: a 16px glyph, no padding; Medium → Medium,
// 20px; Large → Large, 24px), so the button's min size never exceeds the
// 24 / 40 / 48 square it is laid out in.
func stepButtonSize(s theme.TextInputSize) theme.ButtonSize {
	switch s {
	case theme.TextInputSizeSmall:
		return theme.ButtonSizeSmall
	case theme.TextInputSizeLarge:
		return theme.ButtonSizeLarge
	default:
		return theme.ButtonSizeMedium
	}
}

// stepGlyphKey is what a step button's baked glyph depends on, and the glyph
// baked for it.
type stepGlyphKey struct {
	theme *theme.Theme
	px    int
	tint  color.RGBA
	glyph image.Image
}

// syncStepButton applies the field's Size, its variant's border (an
// Outlined field boxes each button with the Outline token; Filled and Bare
// leave them borderless) and the glyph tint, and returns the glyph key.
//
// The glyph is baked in the button's own resolved state colour — the Icon
// variant's OnSurfaceVariant at rest, WithOpacity(OnSurface,
// DisabledContentOpacity) when disabled — and handed to the Label untinted.
// Label's tinted-icon path forces the tint opaque (label_draw.go), which
// painted a disabled step glyph in full-strength OnSurface: darker than the
// enabled one. A baked translucent glyph composites over the ground, so a
// disabled step button reads lighter in both themes.
//
// For an Outlined field the button pins only its outer corners to the
// value field's shape role (ShapeRadius on the field's shape), keeping the
// inner corners square and its DisabledStyle carrying the same frame, so
// the group reads as one rounded control and a disabled step keeps its
// frame while only its glyph dims.
func syncStepButton(b *Button, icon string, right bool, field *TextInput, key stepGlyphKey) stepGlyphKey {
	if b == nil {
		return stepGlyphKey{}
	}
	v, size := field.Variant(), field.Size()
	if bs := stepButtonSize(size); b.Size != bs {
		b.SetSize(bs)
		key = stepGlyphKey{} // SetSize re-rasterised the glyph
	}
	shape := render.Sharp
	if v == theme.TextInputOutlined {
		shape = field.Shape()
	}
	b.SetShape(shape)
	border, width := theme.ColorValue{}, theme.DimValue{}
	if v == theme.TextInputOutlined {
		border, width = theme.TokenColor(theme.ColorOutline), theme.DimValue{Literal: 1}
	}
	if b.BorderColor != border || b.BorderWidth != width {
		b.BorderColor, b.BorderWidth = border, width
		b.invalidateStyleCache()
		b.applyVisualState()
	}
	if v == theme.TextInputOutlined {
		applySpinnerStepCorners(b, right, field)
	}
	tint := theme.Active().Tokens.OnSurfaceVariant
	if st := b.resolveVisualStyle(); st != nil && st.TextColor != nil {
		tint = *st.TextColor
	}
	want := stepGlyphKey{theme: theme.Active(), px: b.startGlyphSize(), tint: tint, glyph: key.glyph}
	if want == key && key.glyph != nil && b.Label.Icon == key.glyph {
		// Button.Layout turns the tint back on for every named icon, on every
		// pass; the glyph is still the baked one, so there is nothing to repaint.
		b.Label.IconTint = false
		return key
	}
	img := theme.Active().ResolveIcon(icon, want.px)
	if img == nil {
		return stepGlyphKey{}
	}
	ib := img.Bounds()
	baked := canvas.NewCPUSurface(ib.Dx(), ib.Dy())
	baked.DrawImageRectTinted(img, image.Rect(0, 0, ib.Dx(), ib.Dy()), tint)
	want.glyph = baked.Image()
	b.Label.Icon = want.glyph
	b.Label.IconTint = false
	b.Label.Repaint()
	return want
}

// spinnerAdornment is the stacked +/- end-adornment widget used by
// NumberInputAdornment style. Renders two small chevron buttons stacked
// vertically inside the right edge of the TextInput. Matches MUI's
// NumberField outlined look.
type spinnerAdornment struct {
	*core.BaseWidget
	size      theme.TextInputSize // the host field's Size: the column is its box tall
	hotUp     bool
	hotDown   bool
	enabledUp bool
	enabledDn bool
	onUp      func()
	onDown    func()
}

func newSpinnerAdornment(id string, onUp, onDown func()) *spinnerAdornment {
	a := &spinnerAdornment{
		BaseWidget: core.NewBaseWidget(id),
		enabledUp:  true,
		enabledDn:  true,
		onUp:       onUp,
		onDown:     onDown,
	}
	a.OnMouseMove = func(ev *core.MouseMoveEvent) {
		// Top half = up, bottom half = down.
		mid := a.Bounds().Y + a.Bounds().H/2
		newHotUp := ev.Pos.Y < mid
		newHotDown := !newHotUp
		if newHotUp != a.hotUp || newHotDown != a.hotDown {
			a.hotUp, a.hotDown = newHotUp, newHotDown
			a.RepaintSelf()
		}
	}
	a.OnHover = func(ev *core.HoverEvent) {
		if !ev.Entered {
			a.hotUp, a.hotDown = false, false
			a.RepaintSelf()
		}
	}
	a.OnMouseDown = func(ev *core.MouseEvent) {
		if ev.Button != core.MouseButtonLeft {
			return
		}
		mid := a.Bounds().Y + a.Bounds().H/2
		if ev.Pos.Y < mid {
			if a.enabledUp && a.onUp != nil {
				a.onUp()
			}
		} else {
			if a.enabledDn && a.onDown != nil {
				a.onDown()
			}
		}
		ev.Handled = true
	}
	return a
}

func (a *spinnerAdornment) setEnabledUp(en bool) {
	if a.enabledUp != en {
		a.enabledUp = en
		a.RepaintSelf()
	}
}
func (a *spinnerAdornment) setEnabledDown(en bool) {
	if a.enabledDn != en {
		a.enabledDn = en
		a.RepaintSelf()
	}
}

func (a *spinnerAdornment) Measure(c render.Constraints) render.Size {
	// Adornment column: ~28dp wide and the frame's box height (24 / 40 / 48
	// for Small / Medium / Large), so the column never makes the field taller
	// than its frame. The host (TextInput in EndAdornmentFlush mode)
	// stretches H to the field's full height so the left-edge divider runs
	// the full vertical span of the field.
	return a.ClampToHints(render.Size{W: numberAdornmentBoxW(), H: fieldBoxFloor(a.size)}, c)
}

func (a *spinnerAdornment) Draw(s canvas.Surface) {
	tok := theme.Active().Tokens
	r := a.Bounds()
	halfH := r.H / 2

	// Hover background per half — Surface-tinted state layer. Drawn first
	// so the divider line + glyphs paint on top of it.
	if a.hotUp && a.enabledUp {
		c := render.HoverColor(tok.SurfaceDim)
		s.FillRect(image.Rect(r.X+1, r.Y, r.X+1+(r.W-1), r.Y+halfH), c)
	}
	if a.hotDown && a.enabledDn {
		c := render.HoverColor(tok.SurfaceDim)
		s.FillRect(image.Rect(r.X+1, r.Y+halfH, r.X+1+(r.W-1), r.Y+halfH+(r.H-halfH)), c)
	}

	// Left-edge vertical divider splits the value strip from the +/- column.
	// A centered ~60%-height hairline in OutlineVariant (not a full-height,
	// full-strength stroke): the default field is the Filled underline-only
	// variant, so a tall Outline line would float with nothing to connect to
	// and read as a half-drawn border. Inset by SpacingSm top and bottom.
	divY := r.Y + tok.Space(2)
	divH := r.H - 2*tok.Space(2)
	s.FillRect(image.Rect(r.X, divY, r.X+1, divY+divH), tok.OutlineVariant)

	upColor := tok.OnSurfaceVariant
	dnColor := tok.OnSurfaceVariant
	if !a.enabledUp {
		upColor = render.WithOpacity(tok.OnSurface, render.DisabledContentOpacity)
	}
	if !a.enabledDn {
		dnColor = render.WithOpacity(tok.OnSurface, render.DisabledContentOpacity)
	}

	innerX := r.X + 1
	innerW := r.W - 1
	upCx := innerX + innerW/2
	dnCx := innerX + innerW/2
	upCy := r.Y + halfH/2
	dnCy := r.Y + halfH + halfH/2

	// Prefer the real Material Symbols icons (keyboard_arrow_up /
	// keyboard_arrow_down) so the visual exactly matches MUI's
	// NumberField. Falls back to a line-drawn chevron when the active
	// theme doesn't expose an icon provider.
	//
	// Icon size scales with the available half-cell. In a Medium (40) or
	// Large (48) box each half is 20 / 24px and a 16px icon centers
	// comfortably. A Small box is 24, so each half is 12px; a 16px icon
	// would overflow it and clip at the field's top edge. Cap to halfH-2
	// so the icon keeps a 1-px breathing margin top and bottom; floor at
	// 10 so the glyph stays legible (10px chevrons at Small).
	iconSize := 16
	if max := halfH - 2; max < iconSize {
		iconSize = max
	}
	if iconSize < 10 {
		iconSize = 10
	}
	if up := theme.Active().ResolveIcon(theme.IconKeyboardArrowUp, iconSize); up != nil {
		drawTintedIcon(s, up, upCx, upCy, upColor)
	} else {
		drawChevron(s, upCx, upCy, true, upColor)
	}
	if dn := theme.Active().ResolveIcon(theme.IconKeyboardArrowDown, iconSize); dn != nil {
		drawTintedIcon(s, dn, dnCx, dnCy, dnColor)
	} else {
		drawChevron(s, dnCx, dnCy, false, dnColor)
	}
	return
}

// drawTintedIcon paints icon centered on (cx, cy) with its RGB channels
// scaled to col so the Material Symbols glyph picks up the requested
// foreground tone (disabled opacity, OnSurfaceVariant, etc).
func drawTintedIcon(s canvas.Surface, icon image.Image, cx, cy int, col color.Color) {
	if icon == nil {
		return
	}
	x := cx - icon.Bounds().Dx()/2
	y := cy - icon.Bounds().Dy()/2
	dst := image.Rect(x, y, x+icon.Bounds().Dx(), y+icon.Bounds().Dy())
	if rc, ok := col.(color.RGBA); ok {
		s.DrawImageRectTinted(icon, dst, rc)
	} else {
		s.DrawImageRect(icon, dst)
	}
}

// prefixAdornment is a small leading text label rendered inside the
// TextInput's StartAdornment slot for currency / unit prefixes such as
// "$" or "kg". Painted in OnSurfaceVariant so it reads as a secondary
// label, matching MUI's `InputAdornment position="start"` text style.
type prefixAdornment struct {
	*core.BaseWidget
	text string
}

func newPrefixAdornment(id, text string) *prefixAdornment {
	p := &prefixAdornment{
		BaseWidget: core.NewBaseWidget(id),
		text:       text,
	}
	// A press on the label is a press on the field: it is hit-transparent, so
	// the frame takes it and puts the caret in the text.
	p.Inert = true
	return p
}

func (p *prefixAdornment) Measure(c render.Constraints) render.Size {
	w := render.MeasureUITextWidth(p.text)
	return p.ClampToHints(render.Size{W: w, H: render.UITextHeight}, c)
}

func (p *prefixAdornment) Draw(s canvas.Surface) {
	tok := theme.Active().Tokens
	r := p.Bounds()
	y := r.Y + render.UITextBaseline
	render.DrawUIText(s, p.text, r.X, y, tok.OnSurfaceVariant)
}

// PaintedText reports the prefix text, painted at the adornment's bounds in
// OnSurfaceVariant. Satisfies [core.TextPainter].
func (p *prefixAdornment) PaintedText() []core.TextRun {
	if p.text == "" || !laidOut(p.Bounds()) {
		return nil
	}
	return []core.TextRun{uiTextRun(p.text, p.Bounds(), theme.Active().Tokens.OnSurfaceVariant, zeroFill)}
}

// numberEndGap is the horizontal gap between the units suffix text and the
// Adornment spinner column inside a numberEndGroup.
func numberEndGap() int {
	return theme.Active().Tokens.Space(theme.GapUnitTight)
}

// numberEndGroup composes a units suffix label with the Adornment spinner
// column in the single TextInput EndAdornment slot. TextInput gives the
// group the field's full body height in flush mode; the suffix centers
// vertically while the spinner fills the height so its divider spans the
// field.
type numberEndGroup struct {
	*core.BaseWidget
	suffix  *prefixAdornment
	spinner *spinnerAdornment
}

func newNumberEndGroup(id, suffix string, spinner *spinnerAdornment) *numberEndGroup {
	g := &numberEndGroup{
		BaseWidget: core.NewBaseWidget(id),
		suffix:     newPrefixAdornment(id+"_suffix", suffix),
		spinner:    spinner,
	}
	g.AddChild(g.suffix)
	// The spinner is owned by the NumberInput (refreshButtonState reaches it
	// via n.adornment), so the group must NOT adopt it as a BaseWidget child
	// (AddChild). Draw and layout reach it directly; Children exposes it for
	// hit-testing, and the group is its parent while it lives in the group, so
	// a press on + or - has a chain to the field (focus, access, repaint).
	// When the spinner leaves the group the frame links it again.
	spinner.SetParent(g)
	return g
}

func (g *numberEndGroup) Measure(c render.Constraints) render.Size {
	suf := g.suffix.Measure(render.Constraints{})
	sp := g.spinner.Measure(render.Constraints{})
	h := suf.H
	if sp.H > h {
		h = sp.H
	}
	return g.ClampToHints(render.Size{W: suf.W + numberEndGap() + sp.W, H: h}, c)
}

func (g *numberEndGroup) Layout(r render.Rect) {
	g.SetBounds(r)
	sufW := render.MeasureUITextWidth(g.suffix.text)
	spW := numberAdornmentBoxW()
	sufH := render.UITextHeight
	sufY := r.Y + (r.H-sufH)/2
	g.suffix.Layout(render.Rect{X: r.X, Y: sufY, W: sufW, H: sufH})
	g.spinner.Layout(render.Rect{X: r.X + sufW + numberEndGap(), Y: r.Y, W: spW, H: r.H})
}

func (g *numberEndGroup) Children() []core.Widget {
	return []core.Widget{g.suffix, g.spinner}
}

func (g *numberEndGroup) Draw(s canvas.Surface) {
	g.suffix.Draw(s)
	g.spinner.Draw(s)
}

// drawChevron paints an up or down keyboard-arrow glyph centred on
// (cx, cy). Resolves through the active icon set (Material's
// `keyboard_arrow_up` / `keyboard_arrow_down`) so the affordance reads
// as a sharp AA glyph instead of a stepped two-line approximation.
func drawChevron(s canvas.Surface, cx, cy int, up bool, col color.Color) {
	name := theme.IconKeyboardArrowDown
	if up {
		name = theme.IconKeyboardArrowUp
	}
	const sz = 16 // fits the spinner-column width without crowding the divider
	var img image.Image
	img = theme.Active().ResolveIcon(name, sz)
	rgba, ok := col.(color.RGBA)
	if !ok {
		r, g, b, a := col.RGBA()
		rgba = color.RGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)}
	}
	render.DrawIcon(s, img, cx, cy, rgba)
}

func numberFieldHPad() int     { return theme.Active().Tokens.Space(numberFieldHPadMult) }
func numberAdornmentBoxW() int { return theme.Active().Tokens.Space(numberAdornmentBoxWMult) }
