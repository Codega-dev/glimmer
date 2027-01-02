package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/undo"
)

// TextInput is the single-line editable text widget. It is also the editing
// engine that NumberInput (and any future input widget that wants a one-line
// text field with the standard keyboard/mouse shortcuts) embeds — handling
// selection, mouse drag, double-click, key repeat, clipboard, and word
// navigation in one place so callers don't reimplement them.
//
// The selection is described by two rune indices, [selAnchor, caretPos]: the
// anchor stays where the user started selecting, the caret follows the focus.
// When they're equal there is no selection and a single caret is rendered.
//
// **invariant:** selAnchor and caretPos are valid rune indices into text
// (0 ≤ index ≤ len([]rune(text))); every mutation that changes text also
// clamps both indices to the new length before returning.
type TextInput struct {
	*core.BaseWidget
	text        string
	placeholder string
	Enabled     bool

	// Fill / TextColor / BorderColor / BorderWidth overlay the variant- and
	// state-derived field chrome; a zero value follows the theme.
	Fill        theme.ColorValue
	TextColor   theme.ColorValue
	BorderColor theme.ColorValue
	BorderWidth theme.DimValue

	chromeStyle *render.Style
	chromeKey   textInputChromeKey
	// ReadOnly marks the field read-only for users: no typing, deletion,
	// paste, cut, undo, caret blink or IME; mouse press, drag, double-click
	// and Shift+arrows still move the selection, and Ctrl+C / Ctrl+A work
	// (masked Password text still refuses copy). The value paints at full
	// strength behind a faint OutlineVariant ring — distinct from disabled.
	// Composers that own the typing surface (ComboBox's trigger, ColorField's
	// token-bound state) use the unexported typingOff seam instead, keeping
	// the normal look. Write it via SetReadOnly.
	ReadOnly bool
	// typingOff is the composer seam (inputs package only): the same input
	// guards ReadOnly has today — no editing and no selection or caret —
	// but the normal look and hover. ComboBox's trigger and ColorField's
	// token-bound field set it so neither suddenly paints the read-only
	// outline; SetContent sets it while composer content owns the value area.
	typingOff bool
	hasError  bool   // true → error outline + supporting text colour (read via Error)
	errorText string // shown below the field in Tokens.Error when hasError

	validationMessage string          // replaces every default validation message when set
	validateOn        ValidateTrigger // extra check moment besides ValidateAll
	ownsError         bool            // the error showing is this field's own validation error
	prevError         bool            // hasError before the validation error showed
	prevErrorText     string          // errorText before the validation error showed
	helperText        string          // shown below the field when !hasError (Tokens.OnSurfaceVariant)

	// MUI TextField surface ─────────────────────────────────────────────────
	variant  theme.TextInputVariant // Outlined (default), Filled, Bare
	size     theme.TextInputSize    // Medium (default), Small
	Type     theme.TextInputType    // Text, Password, Number, Email (write via SetType)
	label    string                 // floating / fixed above the field
	Required bool                   // appends red asterisk to Label

	// Align positions the value text within the field. Default
	// TextAlignLeft (like a text field). NumberInput defaults to
	// TextAlignRight so digits sit by the spinner and columns of numbers
	// line up. Honoured by the caret / selection / click geometry, not just
	// the draw, so editing a right-aligned field still lands the caret on
	// the glyph under the cursor.
	Align TextAlign

	// RevealToggle, when true and Type is Password, installs an eye
	// Button (the Icon variant) as the EndAdornment that peeks at the text. It shows only
	// while the field has text and no other end adornment is in use. Write
	// it via SetRevealToggle so the adornment follows.
	RevealToggle bool
	revealed     bool
	revealBtn    *Button

	// Multiline ─────────────────────────────────────────────────────────────
	Multiline bool
	MinRows   int // logical rows; 0 → 1 (single-line)
	MaxRows   int // 0 → unbounded grow

	// SubmitOnEnter makes plain Enter submit even in Multiline mode, with
	// Shift+Enter inserting the newline instead — the chat-composer binding.
	// Without it, multiline Enter inserts a newline and only Ctrl+Enter
	// submits. Single-line fields always submit on Enter regardless.
	SubmitOnEnter bool

	// pasteImagePub is consulted before a Ctrl+V text paste: a subscriber
	// sets ev.Consumed to claim the keystroke, inserting no text. It exists
	// because the OS clipboard holds one payload in several formats at
	// once: copying a screenshot leaves an image alongside a text
	// rendering of it, and a field that wants the image has to claim the
	// paste before the text branch runs. No subscribers (the default) leaves
	// paste text-only. Chat subscribes to stage the image as an attachment.
	// Subscribe via SubscribePasteImage.
	pasteImagePub core.Publisher[*PasteImageEvent]

	// Counter ───────────────────────────────────────────────────────────────
	MaxLength   int  // 0 → unbounded
	ShowCounter bool // render len(Text)/MaxLength below the field

	// Columns is the intrinsic width of the field in characters, used to
	// derive Measure's natural width. Mirrors HTML `<input size>` and GTK
	// `width-chars`. 0 → fall back to textInputDefaultWidth.
	Columns int

	// Adornments — optional widgets painted inside the field's left/right
	// edges (icons, password visibility toggle). nil means no slot.
	//
	// **invariant:** an adornment's parent is this frame for as long as it is
	// installed. The fields stay exported and assignable; code in this
	// package assigns through setStartAdornment / setEndAdornment (linked at
	// once), and the frame links whatever else was assigned directly no later
	// than its next Layout (linkAdornments), and cuts the link of one that was
	// replaced or removed.
	StartAdornment core.Widget
	EndAdornment   core.Widget

	// linkedStart / linkedEnd are the adornments linkAdornments last gave this
	// frame as their parent, so it can cut the link when one is replaced.
	linkedStart, linkedEnd core.Widget

	// leadingIconName / trailingIconName remember the icon-set name last
	// passed to SetLeadingIcon / SetTrailingIcon so it round-trips (the
	// property panel edits these via the LeadingIcon / TrailingIcon catalog
	// fields). Empty when the adornment is unset or a non-icon widget was
	// assigned to StartAdornment / EndAdornment directly.
	leadingIconName  string
	trailingIconName string

	// EndAdornmentFlush, when true, positions the EndAdornment flush with
	// the field's right outline (no right-padding gap) and stretches it to
	// the full field height. Used by NumberInput's spinner-adornment column
	// so the +/- chevrons own the right strip of the field with a visible
	// divider between them and the value.
	EndAdornmentFlush bool

	// StartAdornmentFlush, when true, butts the text directly against the
	// StartAdornment instead of leaving the icon-sized gap. Used by ColorField,
	// whose adornment ends in a "#" prefix that should hug the hex digits
	// ("#000000ff", not "#  000000ff").
	StartAdornmentFlush bool

	// SquareCorners, when true, suppresses the themed BorderRadius so the
	// field renders with sharp corners. Used when the input is embedded
	// between square buttons (NumberInput's spinner style) so the joined
	// chrome reads as one rectangle with no rounded interior.
	SquareCorners bool

	// ContentInsetX adds horizontal inset to the text, caret, and
	// selection on top of the variant's padding. A container sets it
	// when it lays the field across a surface larger than a form field
	// — notably a Tree grid cell: the field's box fills the whole cell
	// (so a focused outline frames it, spreadsheet-style) while the text
	// stays inset by the cell padding so it aligns with non-editor
	// cells. Zero for a standalone field.
	ContentInsetX int

	// FloatLabel, when true, forces the notched-outline label to its
	// floated position regardless of focus/value state. Used by
	// composite widgets (ComboBox with chip-display) that fill the
	// value area with their own content but still want the label
	// floated into the top border instead of sitting idle in the
	// value area where it would collide.
	FloatLabel bool

	// content, when non-nil, is a composer-owned widget laid out in the
	// value area (see SetContent): the frame draws it after the chrome and
	// routes it in Children, and paints no text, placeholder or caret.
	content core.Widget

	// overflow owns the resting ellipsis-and-hover seam: a single-line,
	// unfocused field whose text (or placeholder) is wider than the content
	// box draws ellipsized and shows the whole string on hover. Focused
	// editing never draws through it — the ellipsis is a resting
	// presentation, never an edit of the value.
	overflow overflowTip
	// overflowFull, when non-empty, is the string the overflow seam tracks
	// instead of the field's text — set by composers whose value area is
	// filled by their own content (ComboBox ChipDisplay chips) but whose
	// hover should still name the full selection.
	overflowFull string

	// hoverChained records the hosted widgets (adornments, content) whose
	// OnHover the frame has chained into its own hover state, so chaining
	// happens once per widget even though Layout runs every frame.
	hoverChained map[core.Widget]bool

	focused   bool
	hovered   bool // pointer inside the frame or a hosted widget (adornments, content)
	caretPos  int
	changed   core.Publisher[string]
	submitted core.Publisher[struct{}]
	blurred   core.Publisher[struct{}]

	selAnchor   int  // rune index; equals caretPos when no selection
	dragging    bool // mouse drag selection in progress
	caretBlink  int  // frame counter for caret blink
	floatTick   int  // 0..MotionDurationShort; advances toward target
	floatTarget int  // 0 = idle, 1 = floated (focused or has value)
	// floatSnapped guards the "snap to target on first Layout" path so it
	// fires exactly once per widget lifetime, even when the dispatcher
	// runs Update before the first Layout (the normal case for a freshly
	// constructed widget — Update increments floatTick to 1 before
	// Layout's snap-when-zero check). Without this guard, every newly-
	// mounted field with a non-empty value (e.g. a property panel NumberInput
	// pre-filled to "0" by the renderer) animated its label up over a
	// handful of frames every time the property panel rebuilt.
	floatSnapped bool
	scrollLine   int // top visible line index (multiline + content > MaxRows)
	// scrollAcc is the sub-line pixel accumulator behind ScrollBy: dy
	// pixels that have not yet formed a whole multiline row.
	scrollAcc int
	wheel     core.WheelSteps // the part of a line the wheel has asked for so far

	// Local undo machinery — see textinput_ops.go for opSetText.
	// localHistory tracks per-keystroke edits scoped to this widget.
	// Independent of any page-scoped history propagated via SetHistory.
	localHistory *undo.History
	// Frame tick when the last opSetText was pushed. Compared against
	// the live frame counter on each replaceSelection to decide whether
	// a new mutation should coalesce into the prior undo entry.
	lastEditTick int
	// frameTick advances on every Update so the coalescer has a clock
	// without depending on time.Time (and thus reproducible in tests).
	frameTick int
	// runStart* capture the state at the beginning of a coalesced
	// typing run — what the run-start undo entry's inverse needs to
	// restore. Refreshed when a fresh (non-coalesced) edit is pushed
	// and used to rebuild the combined inverse on each subsequent
	// coalesced keystroke.
	runStartText       string
	runStartCaret      int
	runStartAnchor     int
	runStartScrollLine int
	// runActive is true while the most recent edit is still
	// coalescable — set on every push, cleared by breakCoalesce.
	runActive bool
}

// Text returns the current value.
func (t *TextInput) Text() string { return t.text }

// SetText replaces the value, publishes Changed when it transitions, and
// repaints. The caret is clamped to the new length, and the scroll position
// too (clampScrollLine), so the painted window always intersects the new
// text — a multiline field scrolled to the end that receives a short text
// (a data binding refresh, a form reset) no longer paints blank rows until
// the user types or scrolls.
func (t *TextInput) SetText(s string) {
	if t.text == s {
		return
	}
	t.text = s
	if n := len([]rune(s)); t.caretPos > n {
		t.caretPos = n
	}
	if t.selAnchor > t.caretPos {
		t.selAnchor = t.caretPos
	}
	t.clampScrollLine()
	t.overflow.sync(s)
	t.breakCoalesce()
	t.syncRevealToggle()
	t.changed.Publish(t.text)
	if t.ownsError {
		t.Validate() // live re-check: the error clears once the value is fixed
	}
	t.Repaint()
}

// SetEnabled toggles the enabled state and repaints. A disabled field
// renders at disabled tones and ignores typing and pointer input.
func (t *TextInput) SetEnabled(enabled bool) {
	if t.Enabled == enabled {
		return
	}
	t.Enabled = enabled
	t.syncAdornmentTones()
	t.RepaintSelf()
}

// syncAdornmentTones re-tints the frame-installed icon adornments for the
// enabled state: the disabled-content opacity when disabled, the resting
// OnSurfaceVariant otherwise. Only labels the frame installed as tinted
// icons (IconTint) are touched.
func (t *TextInput) syncAdornmentTones() {
	tok := theme.Active().Tokens
	col := tok.OnSurfaceVariant
	if !t.Enabled {
		col = render.WithOpacity(tok.OnSurface, render.DisabledContentOpacity)
	}
	for _, w := range []core.Widget{t.StartAdornment, t.EndAdornment} {
		if lbl, ok := w.(*Label); ok && lbl.IconTint {
			lbl.SetDerivedStyle(&render.Style{TextColor: &col})
		}
	}
}

// setHovered records the pointer-inside state and repaints. Read-only and
// disabled fields never enter the hover state.
func (t *TextInput) setHovered(entered bool) {
	if !t.Enabled || t.ReadOnlyEffective() {
		return
	}
	if t.hovered == entered {
		return
	}
	t.hovered = entered
	t.Repaint()
}

// syncHoverChain chains a hosted widget's OnHover into the frame's hover
// state (calling the widget's own handler first), so the field stays hovered
// while the pointer is over an adornment or composer content. The dispatcher
// delivers hover only to the deepest hit widget, so without the chain a field
// would lose hover the moment the pointer crosses its eye button. Each widget
// is chained once.
func (t *TextInput) syncHoverChain() {
	t.chainHoverFor(t.StartAdornment)
	t.chainHoverFor(t.EndAdornment)
	t.chainHoverFor(t.content)
}

// chainHoverFor chains one hosted widget's OnHover into setHovered.
func (t *TextInput) chainHoverFor(w core.Widget) {
	if w == nil {
		return
	}
	if t.hoverChained == nil {
		t.hoverChained = map[core.Widget]bool{}
	}
	if t.hoverChained[w] {
		return
	}
	t.hoverChained[w] = true
	bw := w.Base()
	prev := bw.OnHover
	bw.OnHover = func(ev *core.HoverEvent) {
		if prev != nil {
			prev(ev)
		}
		t.setHovered(ev.Entered)
	}
}

// Label returns the floating / fixed label string above the field.
func (t *TextInput) Label() string { return t.label }

// SetLabel updates the field label and repaints.
func (t *TextInput) SetLabel(s string) {
	if t.label == s {
		return
	}
	t.label = s
	t.Repaint()
}

// Placeholder returns the placeholder string shown when the value is empty.
func (t *TextInput) Placeholder() string { return t.placeholder }

// SetPlaceholder updates the placeholder and repaints.
func (t *TextInput) SetPlaceholder(s string) {
	if t.placeholder == s {
		return
	}
	t.placeholder = s
	if t.text == "" {
		t.overflow.sync(s)
	}
	t.Repaint()
}

// setStartAdornment installs w in the start slot (nil clears it) and links it
// to this frame at once. Assigning the StartAdornment field directly still
// works; the frame then links it at its next Layout.
func (t *TextInput) setStartAdornment(w core.Widget) {
	t.StartAdornment = w
	t.linkAdornments()
	t.Repaint()
}

// setEndAdornment is the end-slot counterpart of setStartAdornment.
func (t *TextInput) setEndAdornment(w core.Widget) {
	t.EndAdornment = w
	t.linkAdornments()
	t.Repaint()
}

// linkAdornments makes this frame the parent of the widgets in the adornment
// slots and cuts the link of a widget that left a slot. The dispatcher's
// stale-focus sweep, core.EffectiveAccess and Repaint all walk the parent
// chain, so a slot widget without the link loses focus one frame after it
// gains it. It is cheap and idempotent: Layout calls it every pass.
func (t *TextInput) linkAdornments() {
	t.linkedStart = t.linkSlot(t.linkedStart, t.StartAdornment, t.EndAdornment)
	t.linkedEnd = t.linkSlot(t.linkedEnd, t.EndAdornment, t.StartAdornment)
}

// linkSlot links cur, the widget now in a slot, and cuts the link of prev, the
// widget this frame linked there before, when it is no longer installed in
// either slot.
func (t *TextInput) linkSlot(prev, cur, other core.Widget) core.Widget {
	if prev != nil && prev != cur && prev != other && prev.Base().Parent() == core.Widget(t) {
		prev.Base().SetParent(nil)
	}
	if cur != nil {
		if cur.Base().Parent() != core.Widget(t) {
			cur.Base().SetParent(t)
		}
		return cur
	}
	return nil
}

// SetLeadingIcon places a tinted icon (resolved from the active theme's icon
// set, at IconUnitMd) as the field's start adornment — the search-magnifier /
// mail-icon pattern (MUI InputAdornment position="start"). The text insets
// past it automatically via the existing StartAdornment layout. Pass "" to
// clear. For a non-icon adornment, set StartAdornment directly.
func (t *TextInput) SetLeadingIcon(name string) {
	t.leadingIconName = name
	t.setStartAdornment(t.iconAdornment(name))
	t.Repaint()
}

// LeadingIcon returns the icon-set name set by SetLeadingIcon, or "" when the
// start adornment is unset or a non-icon widget.
func (t *TextInput) LeadingIcon() string { return t.leadingIconName }

// SetTrailingIcon is the end-adornment counterpart of SetLeadingIcon (MUI
// InputAdornment position="end").
func (t *TextInput) SetTrailingIcon(name string) {
	t.trailingIconName = name
	t.setEndAdornment(t.iconAdornment(name))
	t.Repaint()
}

// TrailingIcon returns the icon-set name set by SetTrailingIcon, or "" when
// the end adornment is unset or a non-icon widget.
func (t *TextInput) TrailingIcon() string { return t.trailingIconName }

// iconAdornment builds the tinted-icon Label used by SetLeadingIcon /
// SetTrailingIcon, or nil when name is empty. The glyph follows the field's
// Size (16px in a Small field, 20px otherwise), so no adornment the frame
// installs is taller than 24 at Small.
func (t *TextInput) iconAdornment(name string) core.Widget {
	if name == "" {
		return nil
	}
	tok := theme.Active().Tokens
	sz := tok.Space(theme.IconUnitMd)
	if t.size == theme.TextInputSizeSmall {
		sz = tok.Space(theme.IconUnitSm)
	}
	lbl := NewLabel(t.ID()+"_adorn", "")
	lbl.Inert = true // a press on the icon is a press on the field: the caret goes in the text
	lbl.IconName = name
	lbl.IconTint = true
	if img := theme.Active().ResolveIcon(name, sz); img != nil {
		lbl.Icon = img
	}
	col := tok.OnSurfaceVariant
	if !t.Enabled {
		col = render.WithOpacity(tok.OnSurface, render.DisabledContentOpacity)
	}
	lbl.SetDerivedStyle(&render.Style{TextColor: &col})
	return lbl
}

// HelperText returns the supporting-text string shown below the field when
// not in the Error state.
func (t *TextInput) HelperText() string { return t.helperText }

// SetHelperText updates the supporting text and repaints.
func (t *TextInput) SetHelperText(s string) {
	if t.helperText == s {
		return
	}
	t.helperText = s
	t.Repaint()
}

// ErrorText returns the supporting-text string shown below the field when
// in the Error state.
func (t *TextInput) ErrorText() string { return t.errorText }

// SetErrorText updates the error supporting text and repaints.
func (t *TextInput) SetErrorText(s string) {
	if t.errorText == s {
		return
	}
	t.errorText = s
	t.ownsError = false // the host took the error text over
	t.Repaint()
}

// Error reports whether the field is showing its error visual state.
func (t *TextInput) Error() bool { return t.hasError }

// SetError toggles the error visual state and repaints.
func (t *TextInput) SetError(v bool) {
	if t.hasError == v {
		return
	}
	t.hasError = v
	t.ownsError = false // the host took the error state over
	t.Repaint()
}

// ReadOnlyEffective reports whether the field is read-only for editing: either its
// own ReadOnly setter wrote true, or effective access (own or ancestor)
// is AccessRead. The ReadOnly field itself keeps reporting only what the
// setter wrote. AccessHidden is not read-only here — visibility handles it.
func (t *TextInput) ReadOnlyEffective() bool {
	return t.ReadOnly || core.EffectiveAccess(t) == core.AccessRead
}

// SetReadOnly toggles the read-only state and repaints.
func (t *TextInput) SetReadOnly(v bool) {
	if t.ReadOnly == v {
		return
	}
	t.ReadOnly = v
	t.Repaint()
}

// SetRequired toggles the required mark and repaints.
func (t *TextInput) SetRequired(v bool) {
	if t.Required == v {
		return
	}
	t.Required = v
	t.Repaint()
}

// ValidationMessage returns the text shown when a check fails; empty means
// the default message.
func (t *TextInput) ValidationMessage() string { return t.validationMessage }

// SetValidationMessage sets the text shown when a check fails; empty uses the
// default message ("{Label} is required", or "Required" without a label).
func (t *TextInput) SetValidationMessage(s string) {
	if t.validationMessage == s {
		return
	}
	t.validationMessage = s
	t.Repaint()
}

// ValidateOn returns when the field checks itself besides ValidateAll.
func (t *TextInput) ValidateOn() ValidateTrigger { return t.validateOn }

// SetValidateOn chooses when the field checks itself besides ValidateAll.
func (t *TextInput) SetValidateOn(v ValidateTrigger) { t.validateOn = v }

// Validate checks that a Required field is not empty. On failure it shows the
// validation message as the field's error; on a pass it clears only an error
// it showed itself. It reports whether the value passed.
func (t *TextInput) Validate() bool {
	if t.Required && t.text == "" {
		t.showValidationError(t.requiredMessage())
		return false
	}
	t.clearValidationError()
	return true
}

// Variant returns the MUI TextField variant (Filled / Outlined / Bare).
func (t *TextInput) Variant() theme.TextInputVariant { return t.variant }

// SetVariant changes the visual variant and repaints.
func (t *TextInput) SetVariant(v theme.TextInputVariant) {
	if t.variant == v {
		return
	}
	t.variant = v
	t.Repaint()
}

// UseCellVariant bares the field when the Tree mounts it as a cell, so an
// editable cell sits flush in the grid instead of drawing a form outline.
// Satisfies the tree's TreeCellVariant interface.
func (t *TextInput) UseCellVariant() { t.SetVariant(theme.TextInputBare) }

// Size returns the Material 3 density of the field: Medium (40dp), Small
// (the 24dp dense box) or Large (48dp). Bare keeps its cell geometry at any
// Size: it is the table-cell face, not a form field.
func (t *TextInput) Size() theme.TextInputSize { return t.size }

// SetSize changes the density and repaints. The password eye and the icon
// adornments follow the Size (a Small eye is a Small Icon Button), so a
// Small field with its eye showing stays 24dp tall.
func (t *TextInput) SetSize(s theme.TextInputSize) {
	if t.size == s {
		return
	}
	t.size = s
	if t.leadingIconName != "" {
		t.setStartAdornment(t.iconAdornment(t.leadingIconName))
	}
	if t.trailingIconName != "" {
		t.setEndAdornment(t.iconAdornment(t.trailingIconName))
	}
	t.syncRevealToggle()
	t.Repaint()
}

// IsFocused reports whether the text input currently has keyboard focus.
func (t *TextInput) IsFocused() bool { return t.focused }

// SetFocused updates the focused state and repaints. Used by the system focus
// manager, by tests, and by composer hosts: a host whose SetContent widget
// gains or loses focus calls this from its own focus handler so the frame
// shows the focused ring.
func (t *TextInput) SetFocused(v bool) {
	if t.focused == v {
		return
	}
	t.focused = v
	t.Repaint()
}

// SetShotState forces the field's interaction state for a single static render
// (screenshot tooling), driving the same focused/Enabled flags the dispatcher
// would set; themedStyle re-resolves them at draw time. A text field models a
// distinct focused and disabled look but no hover/pressed chrome, so those
// report false and the caller skips them. Satisfies catalog.ShotStater.
func (t *TextInput) SetShotState(s catalog.ShotState) bool {
	t.focused, t.Enabled = false, true
	ok := true
	switch s {
	case catalog.ShotNormal:
	case catalog.ShotFocus:
		t.focused = true
	case catalog.ShotDisabled:
		t.Enabled = false
	default:
		ok = false // no distinct hover/pressed chrome
	}
	t.Repaint()
	return ok
}

// CaretPosition returns the current caret position as a rune index.
func (t *TextInput) CaretPosition() int { return t.caretPos }

// SetCaretPosition moves the caret to the given rune index. Callers should
// ensure pos is within [0, len(runes(Text))]; the widget clamps on draw. An
// index that falls inside a visible character (a caller that counted bytes,
// or split a cluster in half) is moved back to that character's start, so the
// caret never paints between two code points of one grapheme cluster.
func (t *TextInput) SetCaretPosition(pos int) {
	runes := []rune(t.text)
	if pos < 0 {
		pos = 0
	}
	if pos > len(runes) {
		pos = len(runes)
	}
	t.caretPos = render.SnapGrapheme(runes, pos)
}

// SetContentInsetX sets the horizontal content inset (see ContentInsetX).
// Implements the inset-editor interface a Tree uses to lay an editor
// cell out edge-to-edge while keeping its text aligned with plain cells.
func (t *TextInput) SetContentInsetX(px int) { t.ContentInsetX = px }

// Content returns the composer-owned value-area widget installed by
// SetContent, or nil when the field paints its own text.
func (t *TextInput) Content() core.Widget { return t.content }

// SetContent installs a composer-owned widget in the value area, between the
// adornments and inside the padding. With content set the frame lays it out
// (centred vertically; the box grows past the size floor like a multiline
// field when the content is taller), draws it after the chrome, routes it in
// Children (clicks reach it; like the adornment slots it needs no AddChild
// override — TextInput is not a core.ChildHost), paints no text, placeholder,
// selection or caret, sets typingOff, and floats the label.
//
// This is the seam that lets DateField, ChipInput and any later composer draw
// through this frame instead of redrawing it (fld-composites and fld-datetime
// are its users). Focus stays the host's: the host calls SetFocused from its
// own focus handler as the content gains and loses focus. Pass nil to remove
// the content and restore the text surface.
//
// **invariant:** the content's parent is this frame for as long as it is
// installed, so everything that walks the parent chain reaches it: the
// dispatcher's stale-focus sweep (a focused widget whose chain does not reach
// the root loses focus on the next frame), core.EffectiveAccess, and
// Repaint's bubble.
func (t *TextInput) SetContent(w core.Widget) {
	if t.content == w {
		return
	}
	if old := t.content; old != nil && old.Base().Parent() == core.Widget(t) {
		old.Base().SetParent(nil)
	}
	t.content = w
	if w != nil {
		w.Base().SetParent(t)
	}
	t.typingOff = w != nil
	t.Repaint()
}

// SubscribeChanged registers fn to be called whenever the text value changes.
// Returns a handle that unsubscribes fn when called.
func (t *TextInput) SubscribeChanged(fn func(string)) func() {
	return t.changed.Subscribe(fn)
}

// SubscribeSubmitted registers fn to be called when the user presses Enter.
// Returns a handle that unsubscribes fn when called.
func (t *TextInput) SubscribeSubmitted(fn func()) func() {
	return t.submitted.Subscribe(func(struct{}) { fn() })
}

// SubscribeBlurred registers fn to be called when the field loses keyboard
// focus — the natural "done editing" boundary for committing or persisting the
// value. Returns a handle that unsubscribes fn when called.
func (t *TextInput) SubscribeBlurred(fn func()) func() {
	return t.blurred.Subscribe(func(struct{}) { fn() })
}

// PasteImageEvent is what a TextInput publishes before a Ctrl+V text paste.
// A subscriber sets Consumed to claim the keystroke (inserting no text) —
// e.g. Chat stages the clipboard image as an attachment instead.
type PasteImageEvent struct {
	// Consumed, when set by a subscriber, consumes the keystroke.
	Consumed bool
}

// SubscribePasteImage registers fn to fire before a Ctrl+V text paste.
// Set ev.Consumed to claim the paste. Returns a handle that unsubscribes fn
// when called.
func (t *TextInput) SubscribePasteImage(fn func(*PasteImageEvent)) func() {
	return t.pasteImagePub.Subscribe(fn)
}

// NewTextInput builds a single-line text field. At read access it behaves and
// paints as read-only (no typing, caret or selection editing).
func NewTextInput(id string) *TextInput {
	w := &TextInput{
		BaseWidget: core.NewBaseWidget(id),
		variant:    theme.TextInputOutlined,
		caretPos:   0,
		Enabled:    true,
	}
	w.localHistory = undo.New(w)
	w.Focusable = true
	w.SetStretch(1, 0)
	// No intrinsic min-width: the Bare variant is deliberately content-sized
	// for table/tree cells, and a stretchy field is grown rather than crushed.
	// A fixed width comes from Columns or the host's Fixed-size override.

	w.OnFocus = func(ev *core.FocusEvent) {
		w.focused = ev.Gained
		w.caretBlink = 0
		// Focus transition is a coalescing boundary: typing in one
		// field then re-focusing and typing more should not merge
		// into a single undo step.
		w.breakCoalesce()
		if !ev.Gained {
			// Drop selection when focus leaves so the next focus doesn't
			// inherit a half-selected range from a stale interaction.
			w.selAnchor = w.caretPos
			w.dragging = false
			// Blur is a commit boundary: subscribers (e.g. a "save on blur"
			// persister) run once the user moves off the field.
			w.blurred.Publish(struct{}{})
			if w.validateOn == ValidateOnBlur && w.Enabled && !w.ReadOnlyEffective() {
				w.Validate()
			}
		}
		w.Repaint()
	}
	// The frame tracks pointer-inside itself, chaining (not replacing) the
	// overflow seam's OnHover: AttachToolTip wraps this handler, so the
	// tooltip and the hover state share it.
	prevHover := w.OnHover
	w.OnHover = func(ev *core.HoverEvent) {
		if prevHover != nil {
			prevHover(ev)
		}
		w.setHovered(ev.Entered)
	}
	w.OnMouseDown = func(ev *core.MouseEvent) {
		if !w.Enabled || w.typingOff || ev.Button != core.MouseButtonLeft {
			return
		}
		pos := w.caretFromXY(ev.Pos.X, ev.Pos.Y)
		// caretFromXY already answers at a character boundary; the snap is
		// the guard that keeps it so.
		w.caretPos = render.SnapGrapheme([]rune(w.text), pos)
		if !ev.Modifiers.Has(core.ModShift) {
			w.selAnchor = pos
		}
		w.dragging = true
		w.caretBlink = 0
		// Mouse click is a caret jump; the next typed char starts a
		// new undo run.
		w.breakCoalesce()
		w.Repaint()
	}
	w.OnMouseMove = func(ev *core.MouseMoveEvent) {
		if !w.dragging {
			return
		}
		if !ev.Buttons.IsPressed(core.MouseButtonLeft) {
			w.dragging = false
			return
		}
		w.caretPos = render.SnapGrapheme([]rune(w.text), w.caretFromXY(ev.Pos.X, ev.Pos.Y))
		w.caretBlink = 0
		w.Repaint()
	}
	w.OnMouseUp = func(ev *core.MouseEvent) {
		if ev.Button == core.MouseButtonLeft {
			w.dragging = false
		}
	}
	w.OnDoubleClick = func(ev *core.MouseEvent) {
		if !w.Enabled || w.typingOff || ev.Button != core.MouseButtonLeft {
			return
		}
		// Desktop convention: double-click selects the word at the click
		// position. Word boundaries follow isWordSep (whitespace +
		// non-underscore punctuation), so file names like
		// "untitled.glimmer.go" select each dotted segment as its own
		// word — typing then replaces just that segment.
		pos := w.caretFromXY(ev.Pos.X, ev.Pos.Y)
		runes := []rune(w.text)
		if pos < 0 {
			pos = 0
		}
		if pos > len(runes) {
			pos = len(runes)
		}
		// If the click landed on a separator (or past the end), there's
		// no word at this position — fall back to SelectAll so the
		// gesture still has an effect.
		if pos == len(runes) || isWordSep(runes[pos]) {
			w.SelectAll()
			return
		}
		start, end := pos, pos
		for start > 0 && !isWordSep(runes[start-1]) {
			start--
		}
		for end < len(runes) && !isWordSep(runes[end]) {
			end++
		}
		w.SetSelection(start, end)
	}
	w.OnTextInput = func(r rune) {
		if !w.Enabled || w.ReadOnlyEffective() || w.typingOff {
			return
		}
		if !acceptsTextInputRune(w, r) {
			return
		}
		// MaxLength rejects new input that would exceed the cap. Replacing
		// a selection with a string of equal length is allowed since the
		// net length doesn't grow.
		if w.MaxLength > 0 {
			cur := len([]rune(w.text))
			a, b := w.SelectionRange()
			projected := cur - (b - a) + 1
			if projected > w.MaxLength {
				return
			}
		}
		w.replaceSelection(string(r))
	}
	w.OnKeyDown = func(ev *core.KeyEvent) {
		if !w.Enabled || w.typingOff {
			return
		}
		w.handleKey(ev)
	}
	w.OnWheel = func(ev *core.WheelEvent) {
		if !w.Multiline {
			return
		}
		// One notch = one line. Negative dy scrolls up (reveals earlier
		// lines); positive scrolls down. Clamps to [0, lineCount-MaxRows].
		w.scrollLine += w.wheel.Take(-ev.DY)
		w.clampScrollLine()
		w.Repaint()
	}
	return w
}

// acceptsTextInputRune is the one per-rune acceptance rule for a TextInput:
// control characters are rejected, and a Type=Number field accepts only
// digits, decimal point, and minus. Typing (OnTextInput) and paste both run
// their input through it, so the two can never drift: a rune the field would
// refuse to type is a rune the field refuses to paste.
func acceptsTextInputRune(t *TextInput, r rune) bool {
	if r < 32 || r == 127 || r == '\n' || r == '\r' || r == '\t' {
		return false
	}
	if t.Type == theme.TextInputTypeNumber {
		return (r >= '0' && r <= '9') || r == '.' || r == '-'
	}
	return true
}

// scrollRowHeight is the painted row height that converts pixel deltas
// into whole lines for ScrollBy. The multiline hit-test in
// textinput_caret.go uses the same row height, with a 16 fallback.
func (t *TextInput) scrollRowHeight() int {
	if h := render.UITextHeight; h > 0 {
		return h
	}
	return 16
}

// multilineScrollable reports whether this field can scroll at all: a
// multiline field with a row cap whose content overflows the cap.
func (t *TextInput) multilineScrollable() bool {
	if !t.Multiline || t.MaxRows <= 0 {
		return false
	}
	return t.maxScrollLine() > 0
}

// maxScrollLine is the highest valid scrollLine: painted row count minus
// MaxRows, never negative.
func (t *TextInput) maxScrollLine() int {
	if !t.Multiline || t.MaxRows <= 0 {
		return 0
	}
	m := t.wrappedTotalNow() - t.MaxRows
	if m < 0 {
		return 0
	}
	return m
}

// ScrollBy implements core.Scroller for Multiline fields: it converts dy
// pixels to whole lines (keeping the sub-line remainder in scrollAcc),
// clamps scrollLine with clampScrollLine, and repaints. It returns the
// pixels that could not move because the first or last line was
// reached; dx cannot move a TextInput, so it is unapplied.
func (t *TextInput) ScrollBy(dx, dy int) (restX, restY int) {
	if dx == 0 && dy == 0 {
		return 0, 0
	}
	if !t.multilineScrollable() {
		return dx, dy
	}
	rowH := t.scrollRowHeight()
	acc := t.scrollAcc + dy
	dl := acc / rowH
	target := t.scrollLine + dl
	maxScroll := t.maxScrollLine()
	newLine := target
	if newLine < 0 {
		newLine = 0
	}
	if newLine > maxScroll {
		newLine = maxScroll
	}
	applied := newLine - t.scrollLine
	if applied != 0 {
		t.scrollLine = newLine
		t.clampScrollLine()
		t.Repaint()
	}
	clamped := target < 0 || target > maxScroll
	if clamped {
		// The unmovable lines' pixels go to the parent for chaining;
		// keep no sub-line debt for them in this widget.
		t.scrollAcc = 0
		restY = dy - applied*rowH
	} else {
		t.scrollAcc = acc - applied*rowH
		restY = 0
	}
	return dx, restY
}

// CanScroll implements core.Scroller. A TextInput scrolls vertically
// only; at is ignored. It reports whether a touch that started at at
// may scroll this widget in the requested direction.
func (t *TextInput) CanScroll(at render.Point, dx, dy int) bool {
	if !t.multilineScrollable() || dx != 0 {
		return false
	}
	if dy > 0 {
		return t.scrollLine < t.maxScrollLine()
	}
	if dy < 0 {
		return t.scrollLine > 0
	}
	return false
}

var (
	_ core.Scroller = (*TextInput)(nil)
)
