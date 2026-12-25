package inputs

import (
	"image"
	"image/color"
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TextAlign controls horizontal text alignment within a label's bounds.
type TextAlign int

const (
	TextAlignLeft   TextAlign = iota
	TextAlignCenter           // centers text in bounds (ignoring padding for centering calc)
	TextAlignRight
)

// TruncationMode controls overflow behaviour when text is wider than available space.
type TruncationMode int

const (
	TruncateNone     TruncationMode = iota // clip silently (default)
	TruncateEllipsis                       // replace overflow with "…"
	TruncateWrap                           // wrap to multiple lines; the row grows to fit
)

// Label renders a single string, optionally with a leading icon.
//
// **invariant:** TextAttr takes precedence over Typography when both are set;
// Typography is ignored unless TextAttr is nil.
type Label struct {
	*core.BaseWidget
	Text     string
	TextAttr *render.TextAttr

	// Runs, when non-empty, is the label's text as a sequence of styled
	// runs: mixed weights, italics, colours and links in one paragraph.
	// Each run maps to a render.StyledRun in the label's effective face
	// (the Body role when Inherit / nil): Strong is weight 700, Italic and
	// Underline come from the run, and color resolves against the active
	// theme at draw time — a zero Color uses the label's text colour, or
	// the link colour when Link is set — so a token colour follows light
	// and dark. Link is passed through as the run's StyledRun.Link. The
	// runs replace Text for drawing, measuring, selection (hit-test and
	// copy work in rune offsets of the concatenated run text) and
	// PaintedText; Text is left as set. A label with runs always takes the
	// wrapped path, but with neither Wrap nor TruncateWrap set it breaks
	// only at '\n'; truncation modes other than wrapping do not apply. It
	// draws no icons, BeginEdit does nothing, SplitPrint declines, and an
	// empty slice leaves every other behaviour unchanged.
	Runs []LabelRun
	// linkActivated backs SubscribeLinkActivated: every activation of a link
	// run publishes the classified target before routing the href.
	linkActivated core.Publisher[core.LinkTarget]
	// linkPressRun is the link run armed by a mouse press, stored as run
	// index+1 so the zero value means "no press armed".
	linkPressRun int
	// focusedLinkRun is the link run stop that currently holds the label's
	// link focus, or -1 when none is focused.
	focusedLinkRun int
	// linkInit records that the zero-value focus/press state was seeded.
	linkInit bool
	// linkHasFocus records that the label itself currently holds keyboard
	// focus (so the focused run draws its outline).
	linkHasFocus bool
	// linkRunsActive records whether the last sync saw at least one link run.
	linkRunsActive bool
	// linkRunsSeen remembers the Runs slice observed last sync so assigning
	// a new slice resets the focused run.
	linkRunsSeen      []LabelRun
	linkRunsSeenFirst *LabelRun
	linkRunsSeenLen   int
	// linkRunsSaved records that link runs changed Focusable / SkipTabStop
	// and the values to restore when they go away.
	linkRunsSaved     bool
	linkRunsPrevFocus bool
	linkRunsPrevSkip  bool
	// linkHandlersOwned records that this label installed its own link
	// handlers (the non-Selectable path) and must remove them when link runs
	// go away.
	linkHandlersOwned bool
	linkPrevMouseDown func(*core.MouseEvent)
	linkPrevMouseUp   func(*core.MouseEvent)
	linkPrevKeyDown   func(*core.KeyEvent)
	linkPrevFocus     func(*core.FocusEvent)
	// TextColor overlays the derived text tone; zero follows the theme.
	TextColor    theme.ColorValue
	textStyle    *render.Style
	textStyleKey color.RGBA
	// wrapMemo holds the last display-text wrap (see wrapDisplayLines).
	wrapMemo labelWrapMemo
	// Typography selects a UI text style preset (Title, Subtitle, Body, Label,
	// Caption, Button, Overline, Placeholder). When set, Label derives a
	// TextAttr from theme.Active().Tokens.UITextStyles[Typography] and renders at
	// the preset's font size + weight. TextAttr (when set) takes precedence
	// over Typography. Inherit (the zero value) paints the Body role, through
	// the default UI face (theme.SetTheme binds that face to Body), so it moves
	// with BaseFontSize like every other role. Document/editor
	// text uses TextAttr built from EditorTextStyles, not this UI field. It is a
	// text-scale property, distinct from a widget's styling Variant.
	Typography theme.UITextStyleVariant
	Icon       image.Image // leading icon; resolved from IconName via theme if nil
	IconName   string      // semantic name (e.g. theme.IconSave); resolved at draw time if Icon is nil
	// IconGap overrides the gap between the leading icon and the text.
	// Zero uses the themed Tokens.Space(theme.IconLabelGapUnits) (the Material 3 list-item value);
	// components with a tighter spec — notably Button (8dp) — set it.
	IconGap int
	// EndIcon / EndIconName mirror Icon / IconName but render to the right
	// of the text with a 4dp gap. Used by MUI Button.endIcon, ListItem
	// trailing icons, and any "[label →]"-style affordance. Resolution
	// rules match the leading slot.
	EndIcon     image.Image
	EndIconName string
	// IconSize overrides the rendered size (px, square) of icons resolved from
	// IconName / EndIconName. Zero uses the 24dp Material 3 default. Set it to the text
	// size when the icon should read as part of the caption rather than as a
	// standalone affordance.
	IconSize int
	// IconTint, when true, recolors an explicitly supplied Icon / EndIcon
	// image to the label's resolved text color via a ColorScale multiply.
	// The image must be a white-with-alpha-premultiplied mask. Leave false
	// for full-color icons that should render as-is. It does NOT gate the
	// IconName / EndIconName path: a glyph resolved through
	// theme.IconProvider is a tintable mask by contract (icons.Set
	// rasterises RGB = A), so it is always tinted — see iconIsMask.
	IconTint bool
	// IconAbove, when true, stacks the leading Icon ABOVE the text
	// (centered horizontally) instead of placing it on the leading
	// edge beside the text. Used by widgets like BottomNavigation
	// where the Material 3 cell layout is icon-on-top, label-below. Ignored
	// when there is no leading icon. EndIcon (when set) still renders
	// on the trailing edge.
	IconAbove bool
	// iconSlot is the width in px of an empty leading icon slot; a label
	// with no icon of its own lays its text out as if an icon of this
	// width, followed by the usual iconGap, came first; it paints nothing.
	// Zero for every Label that does not ask for it.
	iconSlot int
	Wrap     bool
	Align    TextAlign
	Truncate TruncationMode
	// overflow owns the resting ellipsis-and-hover seam: TruncateEllipsis
	// fits through it, so hovering a dropped label shows the whole text.
	overflow         overflowTip
	lastRenderedText string
	lastRenderedIcon image.Image
	lastRenderedAttr render.TextAttr
	hadRenderedAttr  bool

	// Editable, when true, allows the label to enter an in-place edit
	// mode on double-click. Off by default; production renders are
	// unchanged. Prefer SetEditable(true) to direct field assignment —
	// it also sets Focusable so the click that initiates editing routes
	// keyboard focus to the label, and wires the double-click handler
	// that calls BeginEdit.
	Editable bool

	// Selectable, when true, allows the user to click-drag to select
	// text and copy it (Ctrl+C / Ctrl+A select-all). On by default: text
	// on screen is copyable unless the author opts out. Use SetSelectable
	// rather than direct assignment — it also sets Focusable and wires
	// the mouse and key handlers.
	Selectable bool

	// updatePub is published once per frame from Update. A
	// data-binding value-sink subscribes to drain its async source's Poll on
	// the UI goroutine. Subscribe via SubscribeUpdate.
	updatePub core.Publisher[struct{}]

	// Selection state for Selectable mode.
	selAnchor   int  // rune index where the current drag or selection started
	selHead     int  // rune index at the selection's current end
	selDragging bool // true while a mouse drag is extending the selection

	// Edit-mode internal state. editBuf holds the working text while
	// editing; editCursor is the rune index in editBuf where the next
	// character would be inserted (and where the caret paints).
	// selectAll, set by BeginEdit, treats the whole buffer as selected
	// so the first printable keystroke (or Backspace / Delete) replaces
	// everything — matches the "double-click to rename, type to replace"
	// pattern users expect from inline rename affordances. The flag
	// clears on any character or cursor-moving key.
	// editedPub fires after each commit with the new text — subscribe via
	// SubscribeEdited.
	// editTail is the part of a multi-line Text a single-line edit never
	// touches: everything from the first line break onward, captured verbatim
	// at BeginEdit and re-joined at CommitEdit. The inline editor is
	// single-line by construction (OnTextInput and paste both drop breaks),
	// so a non-wrapping label edits only its visible first line — and because
	// blur auto-commits, the hidden lines must survive an edit that never
	// meant to touch them. Empty for single-line Text and for wrapping
	// labels (whose edit path handles the full buffer).
	editing    bool
	editBuf    []rune
	editTail   string
	editCursor int
	selectAll  bool
	// gate is the SetEditCheck validation seam (see labelEditGate); nil until
	// a check or message callback is installed.
	gate      *labelEditGate
	editedPub core.Publisher[string]

	// editValue is the optional raw value an edit starts from. Empty
	// hasEditValue=false means "use Text" (today's behaviour). A host
	// shows a formatted Text but edits the underlying value — e.g. a
	// tree cell showing "Oct 27, 2025" while the edit box starts from
	// the raw "2026-10-27T11:18:03.987023-04:00" — by setting it via
	// SetEditValue. BeginEdit seeds the buffer from it when set and
	// from Text otherwise; CancelEdit leaves Text and the edit value
	// untouched. It is a value seam, not styling: it never paints.
	editValue    string
	hasEditValue bool
}

// effectiveAttr returns the TextAttr to use for this label: the explicit
// TextAttr if set, otherwise one derived from the active theme's text style
// preset for Variant, otherwise nil (use the default UI face).
func (l *Label) effectiveAttr() *render.TextAttr {
	if l.TextAttr != nil {
		return l.TextAttr
	}
	return UITextAttr(l.Typography)
}

// UITextAttr resolves a UI text style token to the TextAttr that renders it, or
// nil for Inherit / an unpopulated role (draw with the default UI face, which
// SetTheme binds to the Body role — so nil still paints as Body).
//
// Exported because a widget that paints a text run itself — a Tree's header
// strip and its section headings, which are chrome rather than child widgets —
// must resolve its face from the same token a Label with that Typography would,
// or the two drift apart the moment a theme retunes the scale. It delegates to
// theme.UIText, the one role resolver, which widgets outside inputs call
// directly.
func UITextAttr(v theme.UITextStyleVariant) *render.TextAttr {
	if v == theme.UITextStyleInherit {
		return nil
	}
	if theme.Active().Tokens.UITextStyles[v].FontSize == 0 {
		return nil
	}
	attr := theme.UIText(v)
	return &attr
}

// displayText returns the text after applying any per-variant case
// transformation (e.g. UpperCase for Overline / Button). In edit mode
// the live buffer is returned verbatim — case transforms are skipped so
// the user sees what they typed, not a per-variant remapping.
func (l *Label) displayText() string {
	if len(l.Runs) > 0 {
		return l.runsText()
	}
	if l.editing {
		return string(l.editBuf)
	}
	text := l.Text
	if !l.wrapActive() {
		text = singleLine(text)
	}
	if l.Typography != theme.UITextStyleInherit {
		ts := theme.Active().Tokens.UITextStyles[l.Typography]
		if ts.UpperCase {
			return strings.ToUpper(text)
		}
	}
	return text
}

// singleLine collapses multi-line text to its first line plus an ellipsis
// marking the hidden remainder. This is the label's READING of a break, not
// its safety net: the text backends already render a break in a single-line
// call as a space (canvas.SingleLine), so nothing overstrikes without this —
// but a non-wrapping label showing "line one line two line three" run
// together says less than "line one…", which at least admits there is
// more. Trailing newlines hide nothing, so they trim without an ellipsis.
func singleLine(s string) string {
	s = strings.TrimRight(s, "\r\n")
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		return s[:i] + "…"
	}
	return s
}
func NewLabel(id, text string) *Label {
	l := &Label{BaseWidget: core.NewBaseWidget(id), Text: text}
	// Text on screen is copyable: selection handlers on, tab order
	// untouched (SkipTabStop keeps every caption out of the Tab cycle
	// while click-to-focus still routes keyboard copy here).
	l.SkipTabStop = true
	l.SetSelectable(true)
	return l
}

// SetText replaces the label's text and schedules a repaint. Equivalent to
// assigning Text directly and calling Repaint; provided as the uniform
// setter a data binding's value-sink writes through (mirrors Badge.SetCount).
func (l *Label) SetText(s string) {
	if l.Text == s {
		return
	}
	l.Text = s
	l.overflow.sync(s)
	l.Repaint()
}

// --- Connect-tab handlers -------------------------------------------------
//
// These setters let the host's Connect tab wire another widget's signal
// into a Label: a NumberInput's Changed(float64) → SetFontSizeRem (or
// SetFontSizePx) / SetFontWeight / SetPadding*, a color input's
// Changed(color.RGBA) → SetTextColor, a FontPicker's Changed(string) →
// SetFontFamily, any string source → SetText. Each is registered as a catalog
// Method on the Label entry — keep the two in sync.
// attrOverride returns the label's mutable TextAttr, seeding it from the
// currently effective attributes the first time so changing one axis (e.g.
// family) doesn't discard the label's Variant-derived size/weight.
func (l *Label) attrOverride() *render.TextAttr {
	if l.TextAttr == nil {
		if base := l.effectiveAttr(); base != nil {
			a := *base
			l.TextAttr = &a
		} else {
			l.TextAttr = &render.TextAttr{Proportional: true}
		}
	}
	return l.TextAttr
}

// SetFontSizeRem overrides the font size as a multiple of the theme's
// "1 rem" base (theme.Tokens.BaseFontSize) — the same rem→px resolution the
// theme builder applies to every type-scale role, so a label sized in rem
// rescales with the base. The featured size handler: rem tracks global text
// sizing where a fixed px size would not. Non-positive values are ignored.
func (l *Label) SetFontSizeRem(rem float64) {
	if rem <= 0 {
		return
	}
	base := theme.Active().Tokens.BaseFontSize
	if base <= 0 {
		return // misconfigured theme; leave the label's current size intact
	}
	l.SetFontSizePx(float64(base) * rem)
}

// SetFontSizePx overrides the rendered font size in logical pixels. Prefer
// SetFontSizeRem unless the size must stay pinned regardless of the base —
// e.g. pixel-exact alignment to a fixed asset, opting out of global text
// scaling, or matching an external px spec. Non-positive values are ignored —
// a 0px label would vanish.
func (l *Label) SetFontSizePx(px float64) {
	if px <= 0 {
		return
	}
	a := l.attrOverride()
	a.FontSize = int(px + 0.5)
	a.EmPx = 0 // px is authoritative; drop any prior fractional em
	l.Repaint()
}

// SetFontWeight overrides the variable-font weight axis (100–900). Non-positive
// values are ignored. Handler for a numeric input's Changed(float64).
func (l *Label) SetFontWeight(weight float64) {
	if weight <= 0 {
		return
	}
	l.attrOverride().Weight = int(weight + 0.5)
	l.Repaint()
}

// SetFontFamily selects the typeface by family name (e.g. "Roboto Flex"),
// resolved at paint time via the custom face resolver with a fallback to the
// bundled proportional face. An empty name clears the custom family. Handler
// for a FontPicker's Changed(string).
func (l *Label) SetFontFamily(family string) {
	a := l.attrOverride()
	a.FontFamily = family
	a.Proportional = true
	l.Repaint()
}

// SetUnderline toggles an underline on the label's text. Like the other
// TextAttr setters it routes through attrOverride, so it composes with a
// Variant-derived face without discarding its size/weight.
func (l *Label) SetUnderline(on bool) {
	l.attrOverride().Underline = on
	l.Repaint()
}

// SetStrikethrough toggles a line through the label's text — the decoration the
// Theme page's Strikethrough role previews.
func (l *Label) SetStrikethrough(on bool) {
	l.attrOverride().Strikethrough = on
	l.Repaint()
}

// SetHighlight paints a background behind the text run (the inline-code chip /
// mark highlight). A zero-alpha colour clears it. Routes through attrOverride so
// it survives later size/weight/family edits.
func (l *Label) SetHighlight(c color.RGBA) {
	a := l.attrOverride()
	if c.A == 0 {
		a.Bg = nil
	} else {
		a.Bg = c
	}
	l.Repaint()
}

// mutateStyle applies fn to a copy of the label's explicit style (preserving
// any fields already set) and installs the result. Used by the style-mutating
// handlers so each one touches a single field without clobbering the others.
func (l *Label) mutateStyle(fn func(*render.Style)) {
	st := render.Style{}
	if l.Style() != nil {
		st = *l.Style()
	}
	fn(&st)
	l.SetStyle(&st)
}

// SetTextColor overrides the label's text color, preserving any other explicit
// style fields. Handler for a color input's Changed(color.RGBA). Setting the
// color it already has does nothing, so a host may call it on every draw.
func (l *Label) SetTextColor(c color.RGBA) {
	if st := l.Style(); st != nil && st.TextColor != nil && *st.TextColor == c {
		return
	}
	cc := c
	l.mutateStyle(func(st *render.Style) { st.TextColor = &cc })
}

// resolvedTextColor returns the colour the label paints text in: an explicit
// per-instance Style.TextColor wins; otherwise the active UI variant's per-role
// Color (when opaque) so a theme can colour each type-scale role; otherwise the
// theme's OnSurface. TextAttr (an explicit face override) suppresses the variant
// colour, mirroring the TextAttr-over-Variant invariant.
func (l *Label) resolvedTextColor(st *render.Style) color.Color {
	if st.TextColor != nil {
		return *st.TextColor
	}
	if l.TextAttr == nil && l.Typography != theme.UITextStyleInherit {
		if c := theme.Active().Tokens.UITextStyles[l.Typography].Color; c.A > 0 {
			return c
		}
	}
	return theme.Active().Tokens.OnSurface
}

// ResolvedTextColor returns the color this label paints its text in — the
// per-instance style override, else the active typography variant color, else
// the theme's OnSurface. It is the effective on-screen color a contrast check
// compares against the background behind the label, without re-deriving the
// resolution order.
func (l *Label) ResolvedTextColor() color.RGBA {
	c := l.resolvedTextColor(l.themedStyle())
	if rgba, ok := c.(color.RGBA); ok {
		return rgba
	}
	r, g, b, a := c.RGBA()
	return color.RGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)}
}

// SetPaddingTop / SetPaddingBottom / SetPaddingLeft / SetPaddingRight override
// one edge of the label's padding (in pixels), leaving the other edges and the
// rest of the style intact. Handlers for a numeric input's Changed(float64);
// negative values clamp to zero.
func (l *Label) SetPaddingTop(px float64) {
	l.mutateStyle(func(st *render.Style) { st.Padding.Top = clampPad(px) })
}
func (l *Label) SetPaddingBottom(px float64) {
	l.mutateStyle(func(st *render.Style) { st.Padding.Bottom = clampPad(px) })
}
func (l *Label) SetPaddingLeft(px float64) {
	l.mutateStyle(func(st *render.Style) { st.Padding.Left = clampPad(px) })
}
func (l *Label) SetPaddingRight(px float64) {
	l.mutateStyle(func(st *render.Style) { st.Padding.Right = clampPad(px) })
}

// clampPad rounds a float padding value to a non-negative pixel count.
func clampPad(px float64) int {
	if px <= 0 {
		return 0
	}
	return int(px + 0.5)
}

// Update publishes once per frame (the framework calls Update on every widget
// in the tree). A data-binding value-sink subscribes to drain its async query
// result onto the UI goroutine and write it via SetText — the Label is the
// per-frame poll owner the way a Tree is for its own DataSource.
// No subscribers is a no-op.
func (l *Label) Update() {
	l.syncLinkRuns()
	l.updatePub.Publish(struct{}{})
}

// SubscribeUpdate registers fn to fire once per frame from Update (the
// per-frame poll hook a data binding uses). Returns a handle that
// unsubscribes fn when called.
func (l *Label) SubscribeUpdate(fn func()) func() {
	return l.updatePub.Subscribe(func(struct{}) { fn() })
}

// labelTextColor is the resting tone of body text on a surface.
func labelTextColor(t theme.Tokens) color.RGBA { return t.OnSurface }

// themedStyle merges this label's explicit render.Style with its derived text
// tone, rebuilt only when the resolved colour changes so ResolveStyle's
// pointer-keyed cache keeps holding.
//
// The field is named TextColor, which Button and Chat — both of which embed
// *Label — already declare themselves. That shadowing is deliberate and
// harmless: the outer field wins for those two, so a Button's text colour stays
// the one Button derives from its variant, and a plain Label gets its own.
func (l *Label) themedStyle() *render.Style {
	col := l.TextColor.Or(labelTextColor(theme.Active().Tokens))
	if l.textStyle == nil || l.textStyleKey != col {
		c := col
		l.textStyle = &render.Style{TextColor: &c}
		l.textStyleKey = col
	}
	return l.ResolveStyle(l.textStyle)
}

// effTextColor reports the tone the property panel should show: the override when
// set, else the derived default recovered to its theme token.
func (l *Label) effTextColor() theme.ColorValue {
	if !l.TextColor.IsZero() {
		return l.TextColor
	}
	return theme.ColorValueForColor(labelTextColor(theme.Active().Tokens))
}
