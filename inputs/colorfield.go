package inputs

import (
	"image/color"
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// ColorField is glimmer's colour input: an Material 3 text field (floating Label,
// helper text, outline, error/required states, density) whose leading adornment
// is a clickable colour swatch followed by a fixed "#" prefix. Clicking the
// swatch opens the [ColorPickerDialog]; the text itself is editable — the user
// types the 8 hex digits (RRGGBBAA) after the "#", which they never type.
//
// It is the framework's colour-property editor: the host's property panel drops one
// for every color.RGBA property. The swatch is a plain style-painted BaseWidget
// (the framework paints its background from tokens) — no per-pixel drawing.
//
// It draws through TextInput's frame: the field state (Label, HelperText,
// Error + ErrorText, Required, Enabled, ReadOnly, Variant, Size) has one home,
// the inner field, and every setter here forwards to it, so a ColorField and a
// TextInput set up alike draw alike. Variants (the shared field set): Outlined
// (the default) draws the Material 3 notched outline for a standalone form
// field; Filled the tinted fill with an underline; Bare drops the decoration so
// the field sits flush inside a tree/table cell. The leading swatch keeps its
// thin chip border in every variant so a light colour stays visible.
//
// A read-only or disabled field cannot change its value: the swatch opens no
// picker and the hex text is not editable (read-only keeps it selectable and
// copyable; disabled paints the frame's disabled tones). The swatch still
// shows the colour — it is the value, not only a control.
//
// **invariant:** clicking the leading swatch opens the picker; the hex field is
// independently editable and commits on a valid 6- or 8-digit value or on blur.
// **invariant:** Color() reflects the last committed value — a dialog OK, a
// valid hex edit, or a programmatic SetColor.
type ColorField struct {
	*core.BaseWidget

	input  *TextInput
	swatch *core.BaseWidget

	// variant mirrors the frame's variant (the frame is authoritative:
	// SetVariant and the catalog's Variant spec both resync it) for the tree's
	// cellBare probe.
	variant   theme.TextInputVariant
	rgba      color.RGBA
	Swatches  []color.RGBA // quick-reference swatches; nil → registered theme palettes
	ShowAlpha bool

	hash       *Label // the fixed "#" prefix, hidden while bound to a token
	hashSpacer *core.BaseWidget
	picker     *ColorPickerDialog

	// ref is the bound theme token ("token:<palette>/<name>") when the field
	// tracks a token instead of a literal; "" when literal. refCancel removes the
	// theme-change hook that re-resolves ref; it is replaced on each rebind and
	// invoked on unmount.
	ref       string
	refCancel func()

	// syncing guards programmatic SetText calls (syncField/normalizeText) from
	// re-entering the change handler and re-parsing our own canonical output.
	syncing bool

	changed      core.Publisher[color.RGBA]
	valueChanged core.Publisher[string] // canonical value: a token ref or "#RRGGBBAA"
}

// colorFieldSwatchSize is the leading swatch's edge length inside the field.
const colorFieldSwatchSize = 18

// NewColorField builds a ColorField (opaque black until SetColor) from
// Build() (the color_field.glimmer.go declaration) and wires its behaviour.
// The id-only constructor keeps it palette-droppable; clicking the swatch
// opens the colour dialog while the hex text stays editable. Add a Label /
// HelperText for a labelled form field, and SetColor to seed a value.
// At read access it behaves and paints as read-only (no hex editing and no picker).
func NewColorField(id string) *ColorField {
	f := &ColorField{
		BaseWidget: core.NewBaseWidget(id),
		variant:    theme.TextInputOutlined,
		rgba:       initialPickerColor(),
		ShowAlpha:  true,
	}
	f.SetSelf(f)
	f.Build()
	f.wire()
	f.syncField()
	return f
}

// wire resolves the widgets Build() declared — by their fixed ids — into
// the struct's fields, assembles the leading adornment Build() cannot
// declare (see the Build comment), and attaches the behaviour: sizing the
// parser drops on save, the swatch click, the unmount hook, and the text
// subscriptions.
func (f *ColorField) wire() {
	id := f.ID()
	f.input = core.FindByID(f, id+"_field").(*TextInput)

	// Leading adornment: a clickable colour swatch followed by a fixed "#"
	// prefix. The swatch — not the text — opens the picker; the "#" is chrome,
	// so the editable text is just the 8 hex digits and the user never types it.
	f.swatch = core.NewBaseWidget(id + "_sw")
	f.swatch.SetMinSize(colorFieldSwatchSize, colorFieldSwatchSize)
	f.swatch.OnMouseDown = func(ev *core.MouseEvent) {
		if ev.Button != core.MouseButtonLeft || f.inert() {
			return
		}
		f.openPicker()
		ev.Handled = true
	}

	f.hash = NewLabel(id+"_hash", "#")
	f.hash.Inert = true // a click on the prefix falls through to focus the text

	// hashSpacer stands in for the "#" while it is hidden (token bound):
	// same width, invisible, so the adornment keeps the swatch + tight gap +
	// prefix width and the first glyph stays a tight gap past the swatch.
	f.hashSpacer = core.NewBaseWidget(id + "_hash_sp")
	f.hashSpacer.SetMinSize(render.MeasureUITextWidth("#"), 1)

	adorn := core.NewBaseWidget(id + "_adorn")
	adorn.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	adorn.SetLayoutCrossAlign(core.AlignCenter)
	adorn.AddChild(f.swatch)
	adorn.AddChild(f.hash)
	adorn.AddChild(f.hashSpacer)
	f.hashSpacer.SetVisible(false)
	f.input.SetStartAdornment(adorn)
	// The adornment ends in the "#" prefix, which should butt against the hex
	// digits ("#000000ff") rather than sit an icon-gap away from them. The
	// swatch-to-value distance is carried by the adornment's own spacing:
	// the swatch, the "#" and a tight gap, so the first glyph never touches
	// the swatch.
	f.input.StartAdornmentFlush = true

	// Release the token-binding hook when the field is permanently removed.
	f.AddUnmountCancel(func() {
		if f.refCancel != nil {
			f.refCancel()
		}
	})

	// Live-commit a valid value as the user types; sanitise input so a pasted
	// "#aabbccdd" / "AABBCCDD" (or a 6-digit "aabbcc") reduces to editable digits.
	f.input.SubscribeChanged(f.onTextChanged)
	// On blur / Enter, snap the text back to the committed colour's canonical
	// RRGGBBAA so a partial or invalid edit reverts.
	f.input.SubscribeBlurred(f.normalizeText)
	f.input.SubscribeSubmitted(f.normalizeText)
}

// applySwatchStyle repaints the leading swatch from the current colour using
// theme tokens for the border (the framework draws the style).
func (f *ColorField) applySwatchStyle() {
	tk := theme.Active().Tokens
	radius := theme.ShapeRadius(f.swatch.Shape(), colorFieldSwatchSize, colorFieldSwatchSize)
	bg := f.rgba
	stroke := tk.OutlineVariant
	f.swatch.SetDerivedStyle(&render.Style{
		BackgroundColor: &bg,
		BorderColor:     &stroke,
		BorderWidth:     1,
		BorderRadius:    radius,
	})
}

// syncField pushes the current colour into the swatch and the hex text.
func (f *ColorField) syncField() {
	f.applySwatchStyle()
	f.normalizeText()
}

// normalizeText resets the field to the committed colour's canonical RRGGBBAA
// digits (no '#', which is the fixed adornment). Guarded so the resulting
// SetText doesn't re-enter onTextChanged.
func (f *ColorField) normalizeText() {
	f.syncing = true
	f.input.SetText(rgbaHexDigits(f.rgba))
	f.syncing = false
	f.input.RepaintSelf()
}

// onTextChanged handles a user (or paste) edit: it sanitises the text to bare
// hex digits and, once a full RRGGBBAA value is present, commits it as the
// colour without rewriting the text mid-edit (so the caret doesn't jump).
func (f *ColorField) onTextChanged(s string) {
	if f.syncing {
		return
	}
	cleaned := sanitizeHexDigits(s)
	if cleaned != s {
		// Strip a pasted '#'/whitespace/non-hex or an over-long paste. This is
		// the one place the text is rewritten on input — acceptable since it
		// only fires when the raw text wasn't already canonical digits.
		f.syncing = true
		f.input.SetText(cleaned)
		f.syncing = false
	}
	// Commit on a full RRGGBBAA value or a 6-digit RRGGBB paste (keeping the
	// current alpha). decodeHexColor only succeeds for 6 or 8 digits; other
	// lengths are mid-edit, so wait for more input.
	c, ok := decodeHexColor(cleaned)
	if !ok {
		return
	}
	if len(cleaned) == 6 {
		c.A = f.rgba.A
	}
	if c == f.rgba {
		return
	}
	f.rgba = c
	f.applySwatchStyle()
	f.input.RepaintSelf()
	f.changed.Publish(c)
	f.valueChanged.Publish(encodeHexColor(c))
}

// rgbaHexDigits formats c as the 8 lower-case hex digits "rrggbbaa" (no '#') —
// theme.FormatHexColor's form with the leading '#' dropped, since the field's
// fixed "#" adornment supplies it.
func rgbaHexDigits(c color.RGBA) string {
	return theme.FormatHexColor(c)[1:]
}

// sanitizeHexDigits drops a leading '#' and surrounding space, keeps only hex
// digits (lower-cased), and caps the result at 8 chars — so a pasted
// "#AABBCCDD" and a typed "aabbccdd" both reduce to the same editable digits.
func sanitizeHexDigits(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "#")
	var b strings.Builder
	for _, r := range s {
		if b.Len() >= 8 {
			break
		}
		switch {
		case r >= '0' && r <= '9', r >= 'a' && r <= 'f':
			b.WriteRune(r)
		case r >= 'A' && r <= 'F':
			b.WriteRune(r - 'A' + 'a')
		}
	}
	return b.String()
}

// SetLabel sets the field's floating label.
func (f *ColorField) SetLabel(s string) { f.input.SetLabel(s) }

// Label returns the field's floating label.
func (f *ColorField) Label() string { return f.input.Label() }

// SetHelperText sets the supporting text shown below the field.
func (f *ColorField) SetHelperText(s string) { f.input.SetHelperText(s) }

// HelperText returns the field's supporting text.
func (f *ColorField) HelperText() string { return f.input.HelperText() }

// SetSize sets the field Size (Small / Medium / Large).
func (f *ColorField) SetSize(s theme.TextInputSize) { f.input.SetSize(s) }

// Size returns the field Size.
func (f *ColorField) Size() theme.TextInputSize { return f.input.Size() }

// Variant returns the field chrome variant (Outlined / Filled / Bare).
func (f *ColorField) Variant() theme.TextInputVariant { return f.input.Variant() }

// SetVariant swaps the field chrome. Bare drops the outline so the field sits
// flush inside a tree/table cell; Outlined draws the standalone form-field
// outline; Filled the tinted fill. The leading swatch keeps its chip border
// in every variant.
func (f *ColorField) SetVariant(v theme.TextInputVariant) {
	if f.input.Variant() == v {
		return
	}
	f.input.SetVariant(v)
	f.syncFrameState()
}

// syncFrameState follows a write to the frame (a setter here, or a catalog
// field spec writing the inner field directly): the variant mirror catches up
// and the field repaints.
func (f *ColorField) syncFrameState() {
	f.variant = f.input.Variant()
	f.RepaintSelf()
}

// SetError toggles the frame's error state (the 2px Error ring and the error
// text in place of the helper).
func (f *ColorField) SetError(v bool) { f.input.SetError(v) }

// Error reports whether the frame shows its error state.
func (f *ColorField) Error() bool { return f.input.Error() }

// SetErrorText sets the error supporting text shown while Error is on.
func (f *ColorField) SetErrorText(s string) { f.input.SetErrorText(s) }

// ErrorText returns the error supporting text.
func (f *ColorField) ErrorText() string { return f.input.ErrorText() }

// SetRequired marks the field required (the label's asterisk).
func (f *ColorField) SetRequired(v bool) { f.input.SetRequired(v) }

// Required reports whether the field is marked required.
func (f *ColorField) Required() bool { return f.input.Required }

// ValidationMessage returns the message Validate shows when a check fails.
// Empty (the default) uses the required message.
func (f *ColorField) ValidationMessage() string { return f.input.ValidationMessage() }

// SetValidationMessage replaces the message Validate shows when a check
// fails; empty restores the default.
func (f *ColorField) SetValidationMessage(s string) { f.input.SetValidationMessage(s) }

// ValidateOn returns when the field checks itself: ValidateAll only, or also
// on focus loss.
func (f *ColorField) ValidateOn() ValidateTrigger { return f.input.ValidateOn() }

// SetValidateOn changes when the field checks itself.
func (f *ColorField) SetValidateOn(v ValidateTrigger) { f.input.SetValidateOn(v) }

// Validate runs the field's checks through the embedded hex input: a required
// field may not be empty. The error, its text and the owned-error bookkeeping
// all live on that input, so blur and live re-checks behave exactly as they
// do for a plain TextInput.
func (f *ColorField) Validate() bool { return f.input.Validate() }

// SetEnabled toggles the frame's enabled state. A disabled field paints the
// frame's disabled tones, refuses edits and opens no picker.
func (f *ColorField) SetEnabled(v bool) { f.input.SetEnabled(v); f.RepaintSelf() }

// Enabled reports whether the field is enabled (true by default).
func (f *ColorField) Enabled() bool { return f.input.Enabled }

// SetReadOnly toggles the frame's read-only state: the faint read-only ring,
// the hex text selectable and copyable but not editable, and no picker.
func (f *ColorField) SetReadOnly(v bool) { f.input.SetReadOnly(v); f.RepaintSelf() }

// ReadOnly reports whether the field is read-only.
func (f *ColorField) ReadOnly() bool { return f.input.ReadOnly }

// inert reports whether the field cannot change its value: it is disabled or
// read-only, so the swatch opens no picker.
func (f *ColorField) inert() bool { return !f.input.Enabled || f.input.ReadOnlyEffective() }

// UseCellVariant bares the field when the Tree mounts it as a cell, so it sits
// flush in the grid. Satisfies the tree's TreeCellVariant interface.
func (f *ColorField) UseCellVariant() { f.SetVariant(theme.TextInputBare) }

// DesignActivate opens the colour picker — lets a design surface trigger editing
// on double-click while the field is Inert. It satisfies core.DesignActivatable.
func (f *ColorField) DesignActivate() { f.openPicker() }

// DialogOpen reports whether this field's modal colour picker is currently shown.
func (f *ColorField) DialogOpen() bool {
	return f.picker != nil && f.picker.IsOpen()
}

// Color returns the current RGBA (the resolved token value when bound).
func (f *ColorField) Color() color.RGBA { return f.rgba }

// ColorRef returns the bound token reference ("token:<palette>/<name>"), or ""
// when the field holds a literal color.
func (f *ColorField) ColorRef() string { return f.ref }

// Value returns the field's canonical value: its token reference when bound,
// else the "#RRGGBBAA" literal. This is what a host persists.
func (f *ColorField) Value() string {
	if f.ref != "" {
		return f.ref
	}
	return encodeHexColor(f.rgba)
}

// ColorValue returns the field's value as [theme.ColorValue] — the authored type
// a style slot stores. This is the seam that lets a picker drive a style
// slot directly: before it, the field spoke only the string form and style
// slots only the struct, so the two could not be connected.
//
// A binding this field holds but ColorValue cannot represent (a swatch in a
// palette other than the built-in theme) degrades to the resolved literal rather
// than reporting a token it isn't — see the scope note on [theme.ColorValue].
func (f *ColorField) ColorValue() theme.ColorValue {
	if v, ok := theme.ParseColorValue(f.Value()); ok {
		return v
	}
	return theme.LiteralColor(f.rgba)
}

// SetColorValue seeds the field from a [theme.ColorValue], binding the token
// when it carries one and setting a literal otherwise.
func (f *ColorField) SetColorValue(v theme.ColorValue) { f.applyValue(v.String()) }

// SubscribeColorValueChanged registers fn for canonical-value commits, decoded
// into a [theme.ColorValue]. Prefer it over SubscribeValueChanged when the host
// stores a ColorValue, so the string form never leaks into call sites.
func (f *ColorField) SubscribeColorValueChanged(fn func(theme.ColorValue)) func() {
	return f.valueChanged.Subscribe(func(s string) {
		if v, ok := theme.ParseColorValue(s); ok {
			fn(v)
		}
	})
}

// SetColor updates the field to a literal colour, clearing any token binding.
func (f *ColorField) SetColor(c color.RGBA) {
	if f.ref == "" && c == f.rgba {
		return
	}
	f.clearRef()
	f.rgba = c
	f.syncField()
	f.changed.Publish(c)
	f.valueChanged.Publish(encodeHexColor(c))
}

// SetColorRef binds the field to a named theme token, resolving it now and
// re-resolving on every live theme change so the swatch tracks the token. A
// non-ref string is ignored. While bound the hex text is replaced by the token
// name and made read-only; SetColor (or editing in the picker) unbinds.
func (f *ColorField) SetColorRef(ref string) {
	if !theme.IsColorRef(ref) {
		return
	}
	if f.refCancel != nil {
		f.refCancel()
		f.refCancel = nil
	}
	f.ref = ref
	f.input.typingOff = true
	if f.hash != nil {
		f.hash.SetVisible(false)
	}
	if f.hashSpacer != nil {
		f.hashSpacer.SetVisible(true)
	}
	resolve := func() bool {
		c, ok := theme.ResolveColorRef(ref)
		if ok {
			f.rgba = c
			f.applySwatchStyle()
		}
		return ok
	}
	resolve()
	f.showTokenName(ref)
	f.refCancel = theme.SubscribeThemeChange(func() {
		prev := f.rgba
		if resolve() {
			f.input.RepaintSelf()
			// Re-publish only when the token's resolved colour actually moved. A
			// theme rebuild that leaves it unchanged — notably the rebuild a theme
			// editor fires while committing THIS field's own value — must stay
			// silent: otherwise the change echoes back into the write that caused
			// it and re-enters the theme mutation, which hangs. A genuine edit to
			// the linked token still moves the value and propagates normally.
			if f.rgba != prev {
				f.changed.Publish(f.rgba)
			}
		}
	})
	f.changed.Publish(f.rgba)
	f.valueChanged.Publish(ref)
}

// applyValue seeds the field from a canonical value — a token ref or a
// "#RRGGBB(AA)" literal. It is deliberately not exported as SetValue: a
// Value()/SetValue getter/setter pair would be picked up by the schema
// generator as a property panel field. Hosts seed via SetColor / SetColorRef
// directly; the picker routes its result here.
func (f *ColorField) applyValue(v string) {
	if theme.IsColorRef(v) {
		f.SetColorRef(v)
		return
	}
	if c, ok := decodeHexColor(v); ok {
		f.SetColor(c)
	}
}

// clearRef drops any token binding and restores the editable hex
func (f *ColorField) clearRef() {
	if f.refCancel != nil {
		f.refCancel()
		f.refCancel = nil
	}
	f.ref = ""
	f.input.typingOff = false
	if f.hash != nil {
		f.hash.SetVisible(true)
	}
	if f.hashSpacer != nil {
		f.hashSpacer.SetVisible(false)
	}
}

// showTokenName puts the bound token's swatch name in the typing-off field.
func (f *ColorField) showTokenName(ref string) {
	_, name, _ := theme.ParseColorRef(ref)
	f.syncing = true
	f.input.SetText(name)
	f.syncing = false
	f.input.RepaintSelf()
}

// SubscribeChanged registers fn for resolved-colour notifications (fires for
// literal edits, token binds, and live token re-resolution).
func (f *ColorField) SubscribeChanged(fn func(color.RGBA)) func() {
	return f.changed.Subscribe(fn)
}

// SubscribeValueChanged registers fn for canonical-value commits — a token ref
// or "#RRGGBBAA". Unlike SubscribeChanged it does not fire on a live token
// re-resolution (the value string is unchanged), so a host persists the binding
// once rather than on every theme tick.
func (f *ColorField) SubscribeValueChanged(fn func(string)) func() {
	return f.valueChanged.Subscribe(fn)
}

func (f *ColorField) Measure(c render.Constraints) render.Size {
	sz := f.input.Measure(c)
	// The inner TextInput floors ITS OWN Base.Hints.Min in Measure; that never
	// reaches this wrapper's Base, which is what a parent layout — and a Tree
	// cell's row/column min probe (tree.go reads cell.Base().Hints.Min) — actually
	// read. Mirror the floor onto our own Base from the field's natural size so a
	// shrinking property panel row or narrow tree column can't crush the swatch+hex
	// below a legible size. Floor from the unconstrained natural (not the possibly
	// clamped sz) so a tight incoming constraint doesn't lower the declared min.
	nat := f.input.Measure(render.Constraints{})
	if base := f.Base(); base.Hints.Max.H == 0 && nat.H > base.Hints.Min.H {
		base.Hints.Min.H = nat.H
	}
	if base := f.Base(); base.Hints.Max.W == 0 && nat.W > base.Hints.Min.W {
		base.Hints.Min.W = nat.W
	}
	return sz
}

func (f *ColorField) Layout(r render.Rect) {
	f.SetBounds(r)
	if f.inert() && f.DialogOpen() && f.picker != nil && f.picker.Dialog() != nil {
		f.picker.Dialog().Close()
	}
	f.input.Layout(r)
}

// --- Color picker -------------------------------------------------------

func (f *ColorField) ensurePicker() {
	if f.picker == nil {
		f.picker = NewColorPickerDialog(f.ID() + "_picker")
	}
	f.picker.ShowAlpha = f.ShowAlpha
	f.picker.Swatches = f.Swatches
}

func (f *ColorField) openPicker() {
	if f.inert() {
		return // read-only or disabled: the value cannot change
	}
	f.ensurePicker()
	f.picker.OpenRef(f, f.Value(), f.applyValue)
}

var (
	_ core.Widget            = (*ColorField)(nil)
	_ core.DesignActivatable = (*ColorField)(nil)
)
