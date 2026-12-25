package inputs

import (
	"image/color"

	"github.com/ricochet2200/glimmer/action"
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// buttonMinHeightUnits is the Material 3 button height floor (40dp at the default 4dp
// grid): both axes floor to theme.Space(buttonMinHeightUnits) so a squeezed
// button stays a clickable target. It's an intrinsic size hint, not a host
// knob (widgets own their size hints — docs/kb/contributing.md), so it's a
// package const multiple rather than a property panel-exposed field.
const buttonMinHeightUnits = 10

// buttonSmallHeightUnits is the dense-button height floor (32dp, the MUI
// small-button height): Size Small buttons floor here instead of the
// full-height 40dp, so Small actually shrinks (chips, tree "+" adders).
const buttonSmallHeightUnits = 8

// buttonLargeHeightUnits is the large-button height floor (48dp at the
// default grid, the Material 3 large-button height): Size Large buttons floor
// here instead of the 40dp Medium floor, so Large reads distinctly bigger.
const buttonLargeHeightUnits = 12

// Button is a clickable label with Material 3 button variant styling.
//
// **invariant:** a Filled, Outlined, Elevated or Text button that is not
// FullWidth and has no horizontal stretch caps its own Hints.Max.W at its
// natural width, so a stretching layout places it at the leading edge; an
// owner's own Hints.Max.W wins.
// **invariant:** writes to checked go through SetChecked (programmatic) or
// TriggerClick (user gesture); both call applyVisualState so the
// rChecked* resolved-style cache stays in step. Direct mutation is not
// possible (field is unexported).
// **invariant:** a non-empty Tooltip hosts exactly one plain ToolTip showing
// that text (created lazily through the Label's overflow seam, so nothing
// exists while it stays empty); an empty Tooltip hosts none of the button's
// own; the declared text wins over the label-overflow tooltip, so only one
// tooltip ever shows.
type Button struct {
	*Label
	hovered   bool
	pressed   bool
	focused   bool
	Checkable bool
	checked   bool
	Enabled   bool
	// Variant selects the Material 3 button style (Filled, Outlined, Elevated,
	// Text, Tab, Icon, Nav, Close). A new button is Text, the quietest
	// treatment; Filled is a stated choice (SetVariant) for the one primary
	// action of a container. Icon is the circular icon-button look as
	// styling only — no text required, but a label still renders if set. Nav
	// is the navigation-rail cell (icon-above-label with a SecondaryContainer
	// pill on select); set it via SetVariant so the icon-above layout is
	// applied too. Close is the dense dismiss affordance (12dp glyph in a
	// 16dp target); it ignores Size.
	Variant theme.ButtonVariant
	// VariantName, when non-empty, selects a variant by name (built-in or a
	// project-defined custom variant) and takes precedence over Variant. This is
	// the extensibility seam: a custom variant registered via
	// catalog.RegisterVariant is referenced here by name.
	VariantName string
	// Size selects the Material 3 density (Small / Medium / Large). Affects vertical
	// padding only; the variant chrome (fill, border, etc.) is unchanged.
	Size theme.ButtonSize

	// IconSize overrides the glyph px of an icon button (the ButtonIcon
	// variant); 0 falls back to the variant's density-derived size.
	IconSize int
	// iconPad overrides the per-side padding of an icon button (not Close);
	// 0 keeps the density-derived padding. Unexported: only the chat composer
	// sets it, through setIconPad.
	iconPad int
	Flat    bool // icon button: hover/pressed shift the icon tint only —
	// no state-layer background, no border change, no focus ring.
	// Checked/disabled keep their variant styles; only the transient
	// hover/pressed feedback flattens.
	// iconVariantSized records that the current min size came from the Icon
	// variant's density sizing, so leaving the variant restores the standard
	// button min without stomping a derived widget's custom min.
	iconVariantSized bool
	// hugWidth caps the button's own width to its content (see syncHugWidth).
	hugWidth bool
	// autoMaxW is the Hints.Max.W this widget set for itself last, so an
	// owner's own SetMaxSize is never overwritten.
	autoMaxW int

	// (IsIconOnly reports whether this is the square ButtonIcon variant.)

	// Menu, when non-empty, makes this a menu button: a click opens a
	// dropdown of these items (a "combobox styled as a button" — the button
	// shows its fixed label, not a selected value) in addition to publishing
	// Clicked. Editable in the host as a slice-of-struct field.
	Menu []menus.MenuItem
	menu *Menu // lazily built from Menu; reused across opens (List-based Menu)
	// actions is the registry forwarded to the lazily built menu, so a
	// menu-button's rows can name actions. Stored because the menu only
	// exists after the first click.
	actions *action.Registry
	// Loading swaps the label for a CircularProgress and disables click
	// dispatch. Mirrors MUI's `loading` prop on Button. Sized to match the
	// current text height so the button keeps its layout.
	Loading bool
	// FullWidth makes the button stretch horizontally to fill its parent's
	// width hint. Defaults false so size-to-content remains the natural
	// behaviour.
	FullWidth bool
	// Tooltip is the button's hover text (and its accessible name when the
	// button shows only an icon). Content, like Text and IconName, never a
	// style. Set it through SetTooltip; a direct field write (a generated
	// Build()) is reconciled on the next layout.
	Tooltip string
	// Clicks publish to clicked. Subscribe via SubscribeClicked — the only
	// click hook; a second subscriber never clobbers the first.

	// SuppressTabIndicator, when true with Variant=ButtonTab, skips the
	// self-painted 3dp Primary underline. Used by TabView's vertical
	// (rail) mode where the active indicator is a side bar painted by
	// the host — the underline would mark a second indicator on the
	// bottom edge of the rail cell.
	SuppressTabIndicator bool

	// Per-state overrides (nil falls back to the active theme's buttonStyles entry).
	NormalStyle       *render.Style
	HoverStyle        *render.Style
	PressStyle        *render.Style
	CheckedStyle      *render.Style
	CheckedHoverStyle *render.Style
	CheckedPressStyle *render.Style
	// DisabledStyle overrides the variant table's Disabled entry when the
	// button is !Enabled. A flat icon button sets it so a disabled toolbar
	// action greys its icon in place rather than falling back to the
	// filled-variant disabled pill.
	DisabledStyle *render.Style

	// pinnedCorners, when true, pins the corner radii to the resolved
	// style's per-corner fields: all-zero means square. A connected
	// ButtonGroup sets it so a middle segment's all-zero corner snapshot
	// stays square instead of falling back to the variant's uniform
	// BorderRadius. End segments already carry non-zero per-corner radii
	// and are unaffected.
	pinnedCorners bool

	// Style fields (unified model). Each overlays the colour/dimension the Variant
	// would otherwise paint: a zero value means "follow the Variant"; a set value
	// pins that slot to a theme token or a literal, and the interaction states are
	// re-derived from it (see overlayButtonFields). This is Button's realisation of
	// the framework's "every colour a widget paints is a token-defaulted,
	// overridable field" model — the same one Alert / Container use. Unset (the
	// default) leaves the button pixel-identical to its variant table entry.
	Fill        theme.ColorValue // resting surface fill (Normal background)
	TextColor   theme.ColorValue // label / icon tone
	BorderColor theme.ColorValue // border colour (paints only when a border width is > 0)
	BorderWidth theme.DimValue   // border width
	Elevation   theme.DimValue   // Material 3 elevation / shadow

	rNormal, rHover, rPressed                *render.Style
	rChecked, rCheckedHover, rCheckedPressed *render.Style
	// rDisabled is the variant's disabled style, resolved with the rest so a
	// disabled button keeps one stable pointer: variantStyles clones a fresh
	// style on every call once a style field is set, and picking from it per
	// layout restyled (and repainted) the button on every frame.
	rDisabled *render.Style
	// flatHover/flatPressed are the Flat interaction styles: the normal
	// chrome with only the state's tint applied (see flattenStyle).
	// Built in rebuildResolvedStyles so the pointer stays stable across
	// layouts like every other resolved style.
	flatHover, flatPressed *render.Style
	resolvedFor            *theme.Theme
	// resolvedFields is the style-field values the resolved styles were
	// built from. A generated Build() writes those fields directly, after
	// ApplyVariant has already resolved the styles, so a change to them must
	// rebuild the cache just as a theme change does.
	resolvedFields buttonStyleFields

	// sizedKey/sizedOut memoise applySize's clone. See sizedStyle.
	sizedKey sizedStyleKey
	sizedOut *render.Style

	// styleFor, when non-nil, overrides ButtonStylesForVariant(Variant) in
	// rebuildResolvedStyles. icon button sets this so its circular icon-button
	// style table is used instead of the text-button table.
	styleFor func(*theme.Theme) buttonStyles

	loadingSpinner *ProgressBar // circular (NewCircularProgress)

	clicked core.Publisher[struct{}]
}

// SubscribeClicked registers fn to be called each time the button is clicked.
// Returns a handle that unsubscribes fn when called.
func (b *Button) SubscribeClicked(fn func()) func() {
	return b.clicked.Subscribe(func(struct{}) { fn() })
}

// ConsumesCellClick marks the button as owning its click when it sits in a tree
// cell (an action-column button), so clicking it doesn't also select the row.
// Satisfies the tree's CellClickConsumer interface; inert outside a cell.
func (b *Button) ConsumesCellClick() bool { return true }

// IsHovered reports whether the cursor is currently over the button (as
// last reported by the dispatcher's OnHover event). Used by composites
// that gate per-row affordances on hover (e.g. TabView's close icon).
func (b *Button) IsHovered() bool { return b.hovered }

// SetHovered overrides the hover state, used by static shot scaffolding
// and tests that need to drive the hovered chrome without a live
// dispatcher. Production code reaches the same state via the dispatcher's
// OnHover event.
func (b *Button) SetHovered(v bool) {
	b.hovered = v
	b.applyVisualState()
}

// SetShotState forces the button's interaction state for a single static
// render (screenshot tooling), driving the same hovered/pressed/focused/Enabled
// flags the dispatcher would set and re-resolving the visual style through
// applyVisualState — so the shot shows the real hover/pressed/focus/disabled
// chrome. Satisfies catalog.ShotStater.
func (b *Button) SetShotState(s catalog.ShotState) bool {
	b.hovered, b.pressed, b.focused, b.Enabled = false, false, false, true
	ok := true
	switch s {
	case catalog.ShotNormal:
	case catalog.ShotHover:
		b.hovered = true
	case catalog.ShotFocus:
		b.focused = true
	case catalog.ShotPressed:
		b.pressed = true
	case catalog.ShotDisabled:
		b.Enabled = false
	default:
		ok = false
	}
	b.applyVisualState()
	return ok
}

// readLocked reports whether effective access is AccessRead and this button
// sits in a group: the group's read state gates its members. A standalone
// button is not gated by access alone.
func (b *Button) readLocked() bool {
	if core.EffectiveAccess(b) != core.AccessRead {
		return false
	}
	_, ok := b.Parent().(*ButtonGroup)
	return ok
}

func (b *Button) TriggerClick() {
	if !b.Enabled || b.Loading {
		return
	}
	if b.Checkable {
		b.checked = !b.checked
	}
	b.applyVisualState()
	b.clicked.Publish(struct{}{})
	b.openMenu()
}

// openMenu drops the menu-button dropdown anchored beneath the button when
// Menu is non-empty. No-op for a plain button.
func (b *Button) openMenu() {
	if len(b.Menu) == 0 {
		return
	}
	if b.menu == nil {
		b.menu = NewMenu(b.ID()+"_menu", b.Menu)
	} else {
		b.menu.Items = b.Menu
	}
	b.menu.SetActions(b.actions)
	b.menu.ShowAnchored(b)
}

// SetActions installs the action registry forwarded to the menu-button
// dropdown, so its rows can name actions. The menu is built lazily on the
// first click; the registry applies then, or at once when it exists. Nil
// restores literal rows.
func (b *Button) SetActions(reg *action.Registry) {
	b.actions = reg
	if b.menu != nil {
		b.menu.SetActions(reg)
	}
}

// Checked reports whether the button is in the checked state. Meaningful
// only when Checkable is true.
func (b *Button) Checked() bool { return b.checked }

func (b *Button) SetChecked(checked bool) {
	if b.checked == checked {
		return
	}
	b.checked = checked
	b.applyVisualState()
}

// SetEnabled updates the enabled state and refreshes the visual style.
// SetVariant changes the button's Material 3 style variant and immediately rebuilds
// all resolved state styles so the next draw reflects the new variant.
func (b *Button) SetVariant(v theme.ButtonVariant) {
	b.Variant = v
	// ButtonNav is the Material 3 nav-rail cell: its defining trait is icon-above-label
	// layout, so the one SetVariant call yields the whole cell look (the pill
	// comes from the variant's checked style). Leaving the variant restores
	// the default icon-beside layout.
	b.Label.IconAbove = v == theme.ButtonNav
	b.applyIconVariantSizing()
	b.rebuildResolvedStyles()
	b.applyVisualState()
}

// SetVariantName selects a variant by name (built-in or a project-defined
// custom variant registered via catalog.RegisterVariant) and rebuilds the
// resolved state styles so the next draw reflects it. VariantName wins over the
// typed Variant enum. Passing "" clears the name selection and falls back to
// the enum. This is the setter catalog.ApplyVariant drives; setting the bare
// field would not rebuild the theme-keyed style cache.
func (b *Button) SetVariantName(name string) {
	b.VariantName = name
	b.applyIconVariantSizing()
	b.rebuildResolvedStyles()
	b.applyVisualState()
}

func (b *Button) SetEnabled(enabled bool) {
	if b.Enabled == enabled {
		return
	}
	b.Enabled = enabled
	b.applyVisualState()
}

// SetSize swaps the Material 3 density (Small / Medium / Large), re-floors the
// intrinsic minimum to the density's height, and re-resolves the visual
// style so the next paint reflects the change. The re-floor only moves a
// Button-owned minimum (one of the density floors below): derived widgets
// that install their own shorter min (Chip's 24dp) keep it — clobbering it
// would unshrink them — as does any explicit user SetMinSize that differs
// from the floors.
func (b *Button) SetSize(s theme.ButtonSize) {
	prev := floorForSize(b.Size)
	b.Size = s
	next := floorForSize(s)
	if b.Hints.Min.W == prev {
		b.Hints.Min.W = next
	}
	if b.Hints.Min.H == prev {
		b.Hints.Min.H = next
	}
	b.applyIconVariantSizing()
	b.applyVisualState()
}

// UseCellVariant shrinks the button when the Tree mounts it as a cell: a
// Medium button fills the default row and touches both dividers, so the
// in-cell density contract renders controls Small (owner decision
// 2026-12-07). An explicit Small or Large is the author's choice and is
// kept — Medium is the zero value and reads as unset.
//
// **invariant:** UseCellVariant is idempotent — Small stays Small, Large
// stays Large.
func (b *Button) UseCellVariant() {
	if b.Size == theme.ButtonSizeMedium {
		b.SetSize(theme.ButtonSizeSmall)
	}
}

// floorForSize resolves the intrinsic height floor for a density.
func floorForSize(s theme.ButtonSize) int {
	if s == theme.ButtonSizeSmall {
		return theme.Active().Tokens.Space(buttonSmallHeightUnits)
	}
	if s == theme.ButtonSizeLarge {
		return theme.Active().Tokens.Space(buttonLargeHeightUnits)
	}
	return theme.Active().Tokens.Space(buttonMinHeightUnits)
}

// minFloor resolves the intrinsic height floor for the current Size.
func (b *Button) minFloor() int {
	return floorForSize(b.Size)
}

// buttonIconSize() is the rendered icon size used by SetStartIcon /
// SetEndIcon. MUI's button startIcon / endIcon spec is 18dp (medium
// button) — Label's default of 24 reads too large next to the button
// label, so we pre-resolve at this size and hand the image directly.
const buttonIconSizeMult = 4.5

// SetStartIcon sets the Material icon name rendered on the leading edge
// (before the label text). Mirrors MUI Button.startIcon. Pass "" to remove.
// A leading icon changes the leading padding (see applySize), so the style
// re-bakes here like every other style-affecting setter — otherwise a Measure
// before the first layout reports the icon-less padding and the button
// shrinks on the next pass.
func (b *Button) SetStartIcon(name string) {
	b.Label.IconName = name
	b.Label.IconTint = true
	if name == "" {
		b.Label.Icon = nil
	} else {
		b.Label.Icon = theme.Active().ResolveIcon(name, b.startGlyphSize())
	}
	b.applyVisualState()
	b.Repaint()
}

// SetEndIcon sets the Material icon name rendered on the trailing edge
// (after the label text). Mirrors MUI Button.endIcon. Pass "" to remove.
func (b *Button) SetEndIcon(name string) {
	b.Label.EndIconName = name
	b.Label.IconTint = true
	if name == "" {
		b.Label.EndIcon = nil
	} else {
		b.Label.EndIcon = theme.Active().ResolveIcon(name, b.startGlyphSize())
	}
	b.Repaint()
}

// isIconVariant reports whether this button uses the square icon-button family
// (Icon or Close) — VariantName "Icon"/"Close" (when set) wins over the typed
// enum. The Icon variant's glyph size, padding, and container min all scale
// with Size (density): Small is dense / no padding (a tree-style "+"), Large
// is comfortable (a nav-rail destination). Close is variant-sized (see
// iconVariantMetrics) and ignores Size.
func (b *Button) isIconVariant() bool {
	if b.VariantName != "" {
		return b.VariantName == "Icon" || b.VariantName == "Close"
	}
	return b.Variant == theme.ButtonIcon || b.Variant == theme.ButtonClose
}

// isCloseVariant reports whether this button uses the dense Close variant —
// VariantName "Close" (when set) wins over the typed ButtonClose enum.
func (b *Button) isCloseVariant() bool {
	if b.VariantName != "" {
		return b.VariantName == "Close"
	}
	return b.Variant == theme.ButtonClose
}

// iconVariantMetrics returns the density-derived glyph size and symmetric
// per-side padding for the icon-button family. An explicit SetIconSize
// overrides the glyph; the circular container is glyph + 2*pad on each axis.
// Close is variant-sized — the tab-close 12dp glyph in a 16dp target,
// regardless of Size — so every dismiss affordance shares one geometry.
func (b *Button) iconVariantMetrics() (glyph, pad int) {
	if b.isCloseVariant() {
		glyph = closeIconSize
		if b.IconSize > 0 {
			glyph = b.IconSize
		}
		pad = (closeButtonSize - glyph) / 2
		if pad < 0 {
			pad = 0
		}
		return glyph, pad
	}
	tk := theme.Active().Tokens
	switch b.Size {
	case theme.ButtonSizeSmall:
		glyph, pad = tk.Space(theme.IconUnitSm), 0 // dense: glyph hugs the container, no padding
	case theme.ButtonSizeLarge:
		glyph, pad = tk.Space(theme.IconUnitLg), tk.Space(3)
	default: // Medium
		glyph, pad = tk.Space(theme.IconUnitMd), tk.Space(2)
	}
	if b.IconSize > 0 {
		glyph = b.IconSize
	}
	if b.iconPad > 0 {
		pad = b.iconPad
	}
	return glyph, pad
}

// startGlyphSize is the size to rasterise the leading/trailing icon at:
// density-scaled for the Icon variant, otherwise the MUI start-icon spec.
func (b *Button) startGlyphSize() int {
	if b.isIconVariant() {
		glyph, _ := b.iconVariantMetrics()
		return glyph
	}
	return buttonIconSize()
}

// applyIconVariantSizing reconciles the container min size and re-rasterises
// the glyph(s) whenever the variant or density changes, so an Icon-variant
// button tracks its Size. A non-icon variant restores the standard button min
// only if a prior icon-variant pass shrank it — so a derived widget's custom
// min (e.g. a Chip's) is never stomped.
func (b *Button) applyIconVariantSizing() {
	if b.isIconVariant() {
		glyph, pad := b.iconVariantMetrics()
		side := glyph + 2*pad
		b.SetMinSize(side, side)
		b.iconVariantSized = true
		// The icon button stays square but follows the theme's global Shape
		// (ShapeInherit): Soft → rounded square, Pill/Round → a full circle
		// (square bounds + min/2), Sharp → square. It's not pinned to a circle.
		b.SetShape(render.ShapeInherit)
		if b.Label.IconName != "" {
			b.Label.Icon = theme.Active().ResolveIcon(b.Label.IconName, glyph)
		}
		if b.Label.EndIconName != "" {
			b.Label.EndIcon = theme.Active().ResolveIcon(b.Label.EndIconName, glyph)
		}
		// An icon-button glyph always follows the resolved text colour; the
		// rasterised mask is white, so tint must be on regardless of which
		// setter installed the icon (SetIconName, or a raw Label.Icon write
		// followed by SetVariant(ButtonIcon)).
		if b.Label.IconName != "" || b.Label.Icon != nil {
			b.Label.IconTint = true
		}
		return
	}
	// Only restore the default size + shape when leaving the icon variant
	// (iconVariantSized was set by a prior pass). Restore ShapeInherit so a
	// plain button follows the theme's global shape; a widget that never
	// entered the icon variant — e.g. a Chip, which sets its own Pill shape —
	// keeps its shape untouched.
	if b.iconVariantSized {
		minDim := theme.Active().Tokens.Space(buttonMinHeightUnits)
		b.SetMinSize(minDim, minDim)
		b.SetShape(render.ShapeInherit)
		b.iconVariantSized = false
	}
}

// SetLoading toggles the loading state. While loading, clicks are
// suppressed and a CircularProgress replaces the label glyphs. Returns
// the same widget for fluent setup.
func (b *Button) SetLoading(v bool) *Button {
	b.Loading = v
	if v && b.loadingSpinner == nil {
		b.loadingSpinner = NewCircularProgress(b.ID() + "_spin")
		b.loadingSpinner.Indeterminate = true
		// Bumped from text-height to ~20dp so the spinner reads at a
		// glance on top of the button's chrome.
		b.loadingSpinner.Size = 20
		b.loadingSpinner.Thickness = theme.Active().Tokens.Space(0.5)
		b.loadingSpinner.Rounded = true
		b.loadingSpinner.SetParent(b.Base())
	}
	// Match the spinner colour to the button's resolved text tone so it
	// stays visible on its own chrome (default Primary would be
	// invisible on a Filled-Primary button).
	if b.loadingSpinner != nil {
		if st := b.EffectiveStyle(); st != nil && st.TextColor != nil {
			b.loadingSpinner.Color = *st.TextColor
		}
	}
	b.applyVisualState()
	b.Repaint()
	return b
}

// SetFullWidth makes the button stretch horizontally to fill its parent's
// width hint (true) or shrink to natural content (false).
func (b *Button) SetFullWidth(v bool) {
	b.FullWidth = v
	if v {
		b.Base().SetStretch(1, 0)
	} else {
		b.Base().SetStretch(0, 0)
	}
	b.Repaint()
}

// syncHugWidth caps the button's own Hints.Max.W at its natural width, so a
// stretching layout places it at the leading edge, unless an owner set a cap
// of their own (a Hints.Max.W this widget did not write).
func (b *Button) syncHugWidth(natural int) {
	if b.Hints.Max.W != 0 && b.Hints.Max.W != b.autoMaxW {
		return
	}
	want := 0
	if b.hugWidth && !b.FullWidth && b.Hints.StretchH == 0 && b.hugsVariant() {
		want = natural
	}
	b.Hints.Max.W = want
	b.autoMaxW = want
}

// hugsVariant reports whether the button's effective variant is one of the
// four hug looks (Filled, Outlined, Elevated, Text). A VariantName selection
// wins over the typed Variant enum, resolved through the same option labels
// the catalog Variant picker offers; an unknown (project-registered custom)
// name never hugs.
func (b *Button) hugsVariant() bool {
	v := b.Variant
	if b.VariantName != "" {
		v = theme.ButtonTab
		for _, opt := range buttonVariantOptions {
			if ev, ok := opt.Value.(theme.ButtonVariant); ok && opt.Label == b.VariantName {
				v = ev
				break
			}
		}
	}
	switch v {
	case theme.ButtonFilled, theme.ButtonOutlined, theme.ButtonElevated, theme.ButtonText:
		return true
	}
	return false
}

// NewButton returns a Text button (theme.ButtonText), the quietest treatment,
// styled as Text from the start. Choose Filled deliberately (SetVariant) for
// the one primary action of a container.
func NewButton(id, text string) *Button {
	lbl := NewLabel(id, text)
	// Material 3 button labels are "Label Large" (14sp / medium weight). Without this
	// the label inherits the regular-weight UI face and buttons read thin.
	lbl.Typography = theme.UITextStyleButton
	// MUI Button.startIcon sits 8dp from the label — tighter than the
	// Material 3 list-item icon gap Label defaults to.
	lbl.IconGap = theme.Active().Tokens.Space(2)
	// A button's content is centred as a group and squeezed text ellipsises
	// with the hover tooltip from the shared overflow seam.
	lbl.Align = TextAlignCenter
	lbl.Truncate = TruncateEllipsis
	btn := &Button{Label: lbl, Enabled: true, Variant: theme.ButtonText, hugWidth: true}
	// A plain button leaves its shape at ShapeInherit (the zero value), so its
	// corner family follows the theme's global Shape token, resolved from the
	// button's own size at draw time. Variants that need a fixed family override
	// it: the icon variant sets Round (applyIconVariantSizing), Chip sets Pill,
	// FAB sets Soft.
	// Variant is set to Text before the first style resolve so the resting
	// style is the Text variant's from the start; Filled stays a deliberate
	// SetVariant choice.
	btn.rebuildResolvedStyles()
	btn.applyVisualState()
	// No theme-change hook: resolveVisualStyle already rebuilds lazily whenever
	// resolvedFor != theme.Active(), so a dedicated hook would be pure leak —
	// every Button ever constructed staying reachable from a permanent slice.

	bw := btn.Base()
	// Intrinsic minimum: a tight parent layout can squeeze the label, but the
	// button stays a clickable target rather than collapsing to a sliver. Both
	// axes floor to ButtonH (the Material 3 button height); derived widgets with a
	// shorter control height (Chip, tab buttons) override this with their own
	// SetMinSize in their constructors.
	minDim := theme.Active().Tokens.Space(buttonMinHeightUnits)
	bw.SetMinSize(minDim, minDim)
	bw.OnHover = func(ev *core.HoverEvent) {
		if btn.readLocked() {
			btn.hovered = false
			btn.pressed = false
			btn.applyVisualState()
			return
		}
		btn.hovered = ev.Entered
		btn.applyVisualState()
	}
	// Buttons are keyboard-focusable: this is what routes Enter/Space (the
	// OnKeyDown activation below) to the button and what shows the Material 3 focus ring
	// (see Draw). Same convention as Slider.
	bw.Focusable = true
	// A button is interactive, not static text: it joins the Tab order even
	// though it is built on a Label (which opts itself out).
	bw.SkipTabStop = false
	bw.OnFocus = func(ev *core.FocusEvent) {
		btn.focused = ev.Gained
		btn.Repaint()
	}
	bw.OnMouseDown = func(ev *core.MouseEvent) {
		if ev.Button != core.MouseButtonLeft || !btn.Enabled || btn.readLocked() {
			return
		}
		btn.pressed = true
		btn.applyVisualState()
	}
	bw.OnMouseUp = func(ev *core.MouseEvent) {
		if ev.Button != core.MouseButtonLeft {
			return
		}
		btn.pressed = false
		btn.applyVisualState()
	}
	bw.OnClick = func(ev *core.MouseEvent) {
		if ev.Button != core.MouseButtonLeft || btn.readLocked() {
			return
		}
		btn.TriggerClick()
	}
	bw.OnKeyDown = func(ev *core.KeyEvent) {
		if btn.readLocked() {
			return
		}
		if ev.Key == core.KeyEnter || ev.Key == core.KeySpace {
			btn.TriggerClick()
			ev.Handled = true
		}
	}
	return btn
}

// Layout records the new bounds, then re-resolves the visual style so the
// shape-derived corner radius (see applyShapeRadius) tracks the button's drawn
// size. applyVisualState only re-installs the style when it actually changed,
// so a fixed-size button settles after the first layout without per-frame churn.
func (b *Button) Layout(r render.Rect) {
	b.reconcileIconInstall()
	b.reconcileTooltip()
	b.Label.Layout(r)
	b.applyVisualState()
}

// reconcileIconInstall re-applies the tint (and, for the icon variant, the
// glyph size) for an icon installed by a direct field write — Button.IconName =
// "…" — rather than a setter. Generated .glimmer.go Build() emits exactly that,
// and does it AFTER catalog.ApplyVariant(…, "Icon"), so SetVariant's one-shot
// applyIconVariantSizing ran while IconName was still empty. A provider glyph is
// a white alpha mask, so without IconTint it paints invisible on a light button.
// Runs each layout so setter order never matters; the icon-variant re-resolve is
// self-guarded to fire once (until the glyph is cleared).
func (b *Button) reconcileIconInstall() {
	if b.Label.IconName != "" || b.Label.EndIconName != "" {
		b.Label.IconTint = true
	}
	if b.isIconVariant() && b.Label.Icon == nil && b.Label.IconName != "" {
		b.applyIconVariantSizing()
	}
}

// SetTooltip sets the button's hover text. Non-empty hosts one plain ToolTip
// (built on first use, retracked after) that outranks the label-overflow
// tooltip; "" hands the hosted tip back to the overflow rule, so hovering a
// fitting button shows nothing. Works for every variant, enabled or not.
func (b *Button) SetTooltip(text string) {
	b.Tooltip = text
	b.reconcileTooltip()
}

// reconcileTooltip installs Tooltip into the Label's overflow seam when it
// moved — from SetTooltip, or on layout after a direct field write.
func (b *Button) reconcileTooltip() {
	if b.Tooltip != b.Label.overflow.declared {
		b.Label.overflow.declare(b, b.Tooltip)
	}
}

// applyVisualState installs the chrome for the button's current state on the
// *derived* style channel, so an explicit style the owner set through SetStyle
// (the host's Style section, a generated Build()) overlays it instead of
// being overwritten one line later by the next layout pass.
func (b *Button) applyVisualState() {
	target := b.resolveVisualStyle()
	if b.DerivedStyle() != target {
		b.SetDerivedStyle(target)
	}
}

func (b *Button) resolveVisualStyle() *render.Style {
	t := theme.Active()
	if b.resolvedFor != t || b.resolvedFields != b.styleFields() {
		b.rebuildResolvedStyles()
	}
	var picked *render.Style
	switch {
	case !b.Enabled:
		if b.DisabledStyle != nil {
			picked = b.DisabledStyle
		} else if b.rDisabled != nil {
			picked = b.rDisabled
		}
	}
	if picked == nil && b.checked {
		switch {
		case b.pressed && b.rCheckedPressed != nil:
			picked = b.rCheckedPressed
		case b.hovered && b.rCheckedHover != nil:
			picked = b.rCheckedHover
		case b.rChecked != nil:
			picked = b.rChecked
		}
	}
	if picked == nil {
		switch {
		case b.pressed && b.rPressed != nil:
			picked = b.rPressed
		case b.hovered && b.rHover != nil:
			picked = b.rHover
		default:
			picked = b.rNormal
		}
		if b.Flat && b.Enabled {
			picked = b.flatPick(picked)
		}
	}
	return b.sizedStyle(picked)
}

// flatPick maps an interaction style to its Flat form: the normal
// chrome when idle, the cached tint-only style while hovered/pressed.
// picked arrives already resolved to the hovered/pressed/normal slot,
// so identity against rHover/rPressed selects the flat twin.
func (b *Button) flatPick(picked *render.Style) *render.Style {
	switch picked {
	case b.rPressed:
		if b.flatPressed != nil {
			return b.flatPressed
		}
	case b.rHover:
		if b.flatHover != nil {
			return b.flatHover
		}
	}
	return b.rNormal
}

// flattenStyle strips a state style down to its tint: the normal
// chrome with the interaction tint applied. Background, border, and
// elevation stay exactly as at rest, so the interaction reads as an
// icon-colour shift and nothing else. When the variant defines no tint
// delta of its own (Text keeps one tint across states), shift derives
// one from the resting tint — render.HoverColor for hover, render.PressedColor for
// pressed — so Flat buttons always answer the cursor.
func flattenStyle(normal, state *render.Style, shift func(color.RGBA) color.RGBA) *render.Style {
	if normal == nil {
		return state
	}
	if state == nil {
		return normal
	}
	flat := *normal
	flat.TextColor = flatTint(normal.TextColor, state.TextColor, shift)
	flat.StackedLabelColor = flatTint(normal.StackedLabelColor, state.StackedLabelColor, shift)
	return &flat
}

// flatTint selects the Flat tint: the state's own tint when it says
// something new, otherwise a derived shift of the resting tint.
func flatTint(resting, state *color.RGBA, shift func(color.RGBA) color.RGBA) *color.RGBA {
	if state != nil && (resting == nil || *state != *resting) {
		return state
	}
	if resting == nil {
		return state
	}
	shifted := shift(*resting)
	return &shifted
}

// sizedStyleKey captures everything applySize (and the applyShapeRadius it ends
// in) reads: the style it starts from, the active theme behind every Space()
// and ShapeRadius lookup, and the button's own density, shape, drawn size and
// icon arrangement.
type sizedStyleKey struct {
	base        *render.Style
	tokens      *theme.Theme
	size        theme.ButtonSize
	shape       render.ShapeRole
	w, h        int
	iconVariant bool
	leadingIcon bool
}

// sizedStyle is applySize memoised on its inputs. The memo is about pointer
// stability, not speed: Layout installs this style through SetStyle, which
// repaints — and Repaint bubbles to the root. applySize clones whenever the
// resolved corner radius or padding differs from the shared table entry, so
// without the memo every laid-out button handed back a fresh pointer on every
// layout pass, marked itself and its whole ancestor chain dirty, and the tree
// re-rasterised at the host's frame rate.
func (b *Button) sizedStyle(picked *render.Style) *render.Style {
	bnd := b.Bounds()
	k := sizedStyleKey{
		base:        picked,
		tokens:      theme.Active(),
		size:        b.Size,
		shape:       b.Shape(),
		w:           bnd.W,
		h:           bnd.H,
		iconVariant: b.isIconVariant(),
		leadingIcon: b.Label.IconName != "" && !b.Label.IconAbove,
	}
	if b.sizedOut != nil && b.sizedKey == k {
		return b.sizedOut
	}
	out := b.applySize(picked)
	b.sizedKey, b.sizedOut = k, out
	return out
}

// applySize returns a clone of s with padding adjusted to the current
// ButtonSize. Small uses a compact Space multiple (≈2dp vertical, kept
// horizontal); Medium keeps the theme default; Large bumps padding on
// all four sides so the button reads distinctly bigger than default.
// Returns the original style for Medium so we don't allocate when
// nothing changes.
func (b *Button) applySize(s *render.Style) *render.Style {
	if s == nil {
		return s
	}
	// Icon variant: symmetric padding scales with density (the circular
	// container grows/shrinks around the glyph). Small = 0 (dense / tree "+"),
	// Large = comfortable (nav-rail). Applied for every size, including Medium,
	// so the four sides stay equal.
	if b.isIconVariant() {
		_, pad := b.iconVariantMetrics()
		clone := *s
		clone.Padding = render.Box{Left: pad, Top: pad, Right: pad, Bottom: pad}
		return b.applyShapeRadius(&clone)
	}
	tk := theme.Active().Tokens
	// A leading icon tightens the leading padding, but only on the variants
	// padded with btnPad (Filled, Outlined, Elevated: 24dp → 16dp on the icon
	// side, the MUI/Material 3 icon+text rule, mirroring themes' btnPadIcon).
	// Text pads 12px and keeps it with or without a start icon.
	// (An icon-above Nav cell is not a leading icon, so it keeps symmetric pad.)
	leadingIcon := b.Label.IconName != "" && !b.Label.IconAbove
	trimsLeadingIcon := leadingIcon && (b.Variant == theme.ButtonFilled || b.Variant == theme.ButtonOutlined || b.Variant == theme.ButtonElevated)
	if b.Size == theme.ButtonSizeMedium && !trimsLeadingIcon {
		return b.applyShapeRadius(s)
	}
	clone := *s
	switch b.Size {
	case theme.ButtonSizeSmall:
		v := tk.Space(0.5)
		clone.Padding.Top = v
		clone.Padding.Bottom = v
	case theme.ButtonSizeLarge:
		v := tk.Space(3)
		// MUI's size=large bumps both vertical AND horizontal padding so
		// the button has visible breathing room around the label.
		clone.Padding.Top = v
		clone.Padding.Bottom = v
		hExtra := tk.Space(3)
		clone.Padding.Left = clone.Padding.Left + hExtra
		clone.Padding.Right = clone.Padding.Right + hExtra
	}
	if trimsLeadingIcon {
		clone.Padding.Left = clone.Padding.Left - tk.Space(2)
	}
	return b.applyShapeRadius(&clone)
}

// OpticalPad reports how far the button's label sits inside its box: the
// resolved resting style's right padding (the label's inset). Only a variant
// whose resting style paints no fill, no border and no elevation (Text and the
// other transparent-strip variants) has an invisible box edge, so only those
// report a non-zero pad; every variant that paints a container returns 0. The
// built-in container variants (Filled, Outlined, Elevated) always return 0,
// even when the active theme leaves their fill transparent (e.g. the empty
// test theme): their box edge is visible by construction. The icon family
// always returns 0: its padding is the structural circular container, not a
// label inset. A host (e.g. a dialog footer) pulls the box outward by this pad
// so the label lands on the host's inset.
func (b *Button) OpticalPad() int {
	t := theme.Active()
	if b.resolvedFor != t || b.resolvedFields != b.styleFields() {
		b.rebuildResolvedStyles()
	}
	if b.isIconVariant() {
		return 0
	}
	// Container variants paint a box edge by construction, regardless of what
	// the live tokens resolve their fill to.
	if b.styleFor == nil {
		switch b.Variant {
		case theme.ButtonFilled, theme.ButtonOutlined, theme.ButtonElevated:
			return 0
		}
	}
	n := b.rNormal
	if n == nil {
		return 0
	}
	if n.BackgroundColor != nil && n.BackgroundColor.A != 0 {
		return 0 // paints a fill: the box edge is visible
	}
	if n.BorderWidth != 0 {
		return 0 // paints a border: the box edge is visible
	}
	if n.Elevation != 0 {
		return 0 // paints a shadow: the box edge is visible
	}
	return b.sizedStyle(n).Padding.Right
}

// applyShapeRadius returns s with its BorderRadius replaced by the shape role
// resolved from the button's current drawn size. It clones only when the radius
// actually changes, so a Medium button whose bounds aren't laid out yet keeps
// the shared theme-table style (no allocation, no shared-style mutation). The
// re-resolve on Layout (see Button.Layout) installs the size-correct radius
// once bounds are known. Nav (icon-above) ignores BorderRadius, so the override
// is harmless there.
func (b *Button) applyShapeRadius(s *render.Style) *render.Style {
	if s == nil {
		return s
	}
	// A pinned connected middle segment keeps its snapshot corners: the
	// all-zero snapshot means square, so the shape-role radius must not
	// be merged back.
	if b.pinnedCorners {
		return s
	}
	bnd := b.Bounds()
	if bnd.W <= 0 || bnd.H <= 0 {
		// Not laid out yet: keep the theme table's radius (and its pointer
		// identity). Layout re-resolves with real bounds.
		return s
	}
	r := theme.ShapeRadius(b.Shape(), bnd.W, bnd.H)
	if r == s.BorderRadius {
		return s
	}
	clone := *s
	clone.BorderRadius = r
	return &clone
}

// drawFocusRing paints the Material 3 focus ring when the button holds keyboard focus:
// a rounded outline sitting in a small gap just outside the button, following
// the same shape-role radius as the button's own corners. Drawn only when
// enabled — a disabled button never shows focus. It lives outside the button's
// fill, which the Label style cannot reach, so it is painted here on top of the
// chrome rather than folded into the resolved style.
//
// Tab-strip buttons never paint the ring: the active-tab underline is already
// the selection chrome, and an outer box around the tab reads as a second,
// competing indicator (it lingered after every mouse click, since clicking a
// tab focuses it).
func (b *Button) drawFocusRing(surf canvas.Surface) {
	if !b.focused || !b.Enabled {
		return
	}
	if b.Variant == theme.ButtonTab {
		return
	}
	bnd := b.Bounds()
	if bnd.W <= 0 || bnd.H <= 0 {
		return
	}
	tok := theme.Active().Tokens
	gap := tok.Space(0.5)    // 2dp at the default grid: ring sits just outside
	stroke := tok.Space(0.5) // 2dp stroke — the Material 3 focus-indicator weight
	ring := render.Rect{X: bnd.X - gap, Y: bnd.Y - gap, W: bnd.W + 2*gap, H: bnd.H + 2*gap}
	radius := theme.ShapeRadius(b.Shape(), ring.W, ring.H)
	render.DrawRoundedOutline(surf, ring, radius, stroke, tok.Primary)
}

// Measure returns the embedded Label's natural size, then claims the
// constraint's full max width when FullWidth is set — without this, the
// MUI `fullWidth` prop is invisible in any pass that measures-then-
// layouts at natural size (e.g. the widget-shots renderer).
func (b *Button) Measure(c render.Constraints) render.Size {
	// Icon variant with no label: a square circular container sized by density
	// (glyph + 2*pad), bypassing the text-driven height so it stays a circle
	// rather than a UI-text-height-tall pill.
	if b.isIconVariant() && b.Label.Text == "" {
		glyph, pad := b.iconVariantMetrics()
		side := glyph + 2*pad
		b.syncHugWidth(side)
		return b.ClampToHints(render.Size{W: side, H: side}, c)
	}
	// The button shares its BaseWidget (and its Hints) with the embedded
	// Label, so Label.Measure clamps to the hug cap a previous pass wrote.
	// Lift our own cap before measuring, or a label that grew since
	// (SetText, a new icon) would stay clamped to its old width and never
	// grow back. An owner's own cap (Max.W != autoMaxW) stays in force;
	// syncHugWidth below rewrites what was lifted.
	if b.Hints.Max.W != 0 && b.Hints.Max.W == b.autoMaxW {
		b.Hints.Max.W = 0
	}
	sz := b.Label.Measure(c)
	natural := sz.W
	if c.MaxW > 0 {
		natural = b.Label.Measure(render.Constraints{}).W
	}
	b.syncHugWidth(natural)
	if b.FullWidth && c.MaxW > sz.W {
		sz.W = c.MaxW
	}
	// The density height floor governs text buttons (32dp at Small, 48dp at
	// Large — minFloor); the Icon variant's own density container min governs its
	// height instead (so a dense tree "+" can be smaller than 40dp).
	if !b.isIconVariant() {
		h := b.minFloor()
		if mx := b.Hints.Max.H; mx > 0 && mx < h {
			h = mx // an explicit height cap (the chat composer's Stop) beats the density floor
		}
		if sz.H < h {
			sz.H = h
		}
	}
	return sz
}

// Update advances any loading-spinner animation each frame.
func (b *Button) Update() {
	b.Label.Update()
	if b.Loading && b.loadingSpinner != nil {
		b.loadingSpinner.Update()
	}
}

// Draw paints the Material 3 elevation shadow (drawn straight to screen, since the
// Label's cached layer is clipped to the widget bounds and can't hold an
// outset shadow), then delegates to the embedded Label, then paints the
// loading spinner on top when active. The label text is suppressed in
// loading mode by temporarily blanking the Text + icons before delegating.
func (b *Button) Draw(s canvas.Surface) {
	if st := b.EffectiveStyle(); st != nil && st.Elevation > 0 {
		// Pass the style's BorderRadius so the elevation shadow follows
		// the rounded corners instead of overhanging as a hard rectangle.
		render.DrawElevationShadowRounded(s, b.Bounds(), st.BorderRadius, st.Elevation)
	}
	if !b.Loading {
		b.Label.Draw(s)
		b.drawTabIndicator(s)
		b.drawFlatAwareFocusRing(s)
		return
	}
	// Stash visible content while we render the spinner so the underlying
	// chrome (background fill / border / radius) still paints correctly.
	savedText := b.Label.Text
	savedIcon := b.Label.IconName
	savedEndIcon := b.Label.EndIconName
	b.Label.Text = ""
	b.Label.IconName = ""
	b.Label.EndIconName = ""
	b.Label.Draw(s)
	b.Label.Text = savedText
	b.Label.IconName = savedIcon
	b.Label.EndIconName = savedEndIcon

	if b.loadingSpinner != nil {
		bounds := b.Bounds()
		size := b.loadingSpinner.Size
		x := bounds.X + (bounds.W-size)/2
		y := bounds.Y + (bounds.H-size)/2
		b.loadingSpinner.Layout(render.Rect{X: x, Y: y, W: size, H: size})
		b.loadingSpinner.Draw(s)
	}
	b.drawTabIndicator(s)
	b.drawFlatAwareFocusRing(s)
}

// drawFlatAwareFocusRing paints the focus ring except on Flat buttons:
// a Flat badge is an indicator/handle, never a focused control, so a
// persistent outline would read as an active state it doesn't have.
func (b *Button) drawFlatAwareFocusRing(s canvas.Surface) {
	if b.Flat {
		return
	}
	b.drawFocusRing(s)
}

// drawTabIndicator paints a 3dp Primary underline along the bottom of
// the button when Variant=Tab and Checked. Matches the Material 3 active-tab
// indicator. TabView also paints this underline (for tabs with
// close-button slots), but the two render in the same colour at the
// same Y so the overlap is benign — standalone Tab buttons (preview
// shots, tests) now render correctly without needing a TabView wrapper.
func (b *Button) drawTabIndicator(s canvas.Surface) {
	if b.Variant != theme.ButtonTab || !b.checked || b.SuppressTabIndicator {
		return
	}
	tok := theme.Active().Tokens
	bounds := b.Bounds()
	// Inset the underline to the label column (the button's own horizontal text
	// padding) so it tracks the text rather than bleeding to the cell edges.
	padL, padR := 0, 0
	if st := b.EffectiveStyle(); st != nil {
		padL, padR = st.Padding.Left, st.Padding.Right
	}
	thickness := tok.Space(0.75) // 3dp active-tab underline
	bar := render.Rect{
		X: bounds.X + padL,
		Y: bounds.Bottom() - thickness,
		W: bounds.W - padL - padR,
		H: thickness,
	}
	if bar.W <= 0 {
		return
	}
	render.DrawRoundedFilled(s, bar, theme.ShapeRadius(render.Pill, bar.W, bar.H), tok.Primary)
}

// baseVariantStyles resolves the Variant's ButtonStyles before any style-field
// overlay: the styleFor override (icon button / FAB circular table) wins, else the
// typed Variant enum computed from live tokens (buttonStylesForVariant). This is
// the value the eff* accessors report (the widget's paint before per-instance
// overrides). VariantName is a round-trip label only — it no longer resolves style.
func (b *Button) baseVariantStyles(t *theme.Theme) buttonStyles {
	if b.styleFor != nil {
		return b.styleFor(t)
	}
	return buttonStylesForVariant(t.Tokens, b.Variant)
}

// variantStyles is the ButtonStyles the button actually paints: the Variant's
// base styles (baseVariantStyles) overlaid by any set style fields. With every
// field unset (the default) it returns the base unchanged, so a button styled
// only by its variant is pixel-identical to before the field model.
func (b *Button) variantStyles(t *theme.Theme) buttonStyles {
	return overlayButtonFields(b.baseVariantStyles(t), b, t.Tokens)
}

// overlayButtonFields overlays a Button's set style fields onto its variant
// ButtonStyles, re-deriving interaction states so a restyled fill keeps its
// hover / pressed feedback. Each state style it touches is cloned first — the
// input pointers alias the shared theme table and must not be mutated. A zero
// field leaves its slot untouched (so an all-default button returns bs verbatim).
func overlayButtonFields(bs buttonStyles, b *Button, tok theme.Tokens) buttonStyles {
	if b.Fill.IsZero() && b.TextColor.IsZero() && b.BorderColor.IsZero() &&
		b.BorderWidth.IsZero() && b.Elevation.IsZero() {
		return bs
	}
	fillSet := !b.Fill.IsZero()
	fill := b.Fill.Resolve(tok)
	textSet := !b.TextColor.IsZero()
	text := b.TextColor.Resolve(tok)
	borderSet := !b.BorderColor.IsZero()
	border := b.BorderColor.Resolve(tok)
	bwSet := !b.BorderWidth.IsZero()
	bw := b.BorderWidth.Resolve(tok)
	elSet := !b.Elevation.IsZero()
	el := b.Elevation.Resolve(tok)

	// stateFill blends the field fill with the Material 3 state layer for a state, so
	// hover/pressed keep reading as interaction feedback over the custom fill.
	overlay := func(src *render.Style, stateOpacity float64) *render.Style {
		if src == nil {
			src = &render.Style{}
		}
		s := *src // clone (shallow copy of value fields; pointer colour fields replaced below)
		if fillSet {
			bg := fill
			if stateOpacity > 0 {
				fg := text
				if !textSet && src.TextColor != nil {
					fg = *src.TextColor
				}
				bg = render.ApplyStateLayer(fill, fg, stateOpacity)
			}
			s.BackgroundColor = &bg
		}
		if textSet {
			tc := text
			s.TextColor = &tc
		}
		if bwSet {
			s.BorderWidth = bw
		}
		if (borderSet || bwSet) && s.BorderWidth > 0 {
			bc := border
			if !borderSet && src.BorderColor != nil {
				bc = *src.BorderColor
			}
			s.BorderColor = &bc
		}
		if elSet {
			s.Elevation = el
		}
		return &s
	}
	return buttonStyles{
		Normal:         overlay(bs.Normal, 0),
		Hover:          overlay(bs.Hover, render.StateHoverOpacity),
		Pressed:        overlay(bs.Pressed, render.StatePressedOpacity),
		Checked:        overlay(bs.Checked, render.StateSelectedOpacity),
		CheckedHover:   overlay(bs.CheckedHover, render.StateSelectedOpacity+render.StateHoverOpacity),
		CheckedPressed: overlay(bs.CheckedPressed, render.StateSelectedOpacity+render.StatePressedOpacity),
		Disabled:       bs.Disabled, // disabled tone stays the variant's inert look
	}
}

// The eff* accessors report each style slot's EFFECTIVE authored value — the
// override when set, else the Variant's resting (Normal) value recovered as a
// theme token. They back the catalog Get closures so the Variants editor /
// property panel always show a concrete, token-bound value even while the field is
// unset; editing one writes an override. Mirrors Alert / Container.
func (b *Button) restingNormal() *render.Style {
	n := b.baseVariantStyles(theme.Active()).Normal
	if n == nil {
		return &render.Style{}
	}
	return n
}

func colorOr(p *color.RGBA) color.RGBA {
	if p == nil {
		return color.RGBA{}
	}
	return *p
}

func (b *Button) effFill() theme.ColorValue {
	if !b.Fill.IsZero() {
		return b.Fill
	}
	return theme.ColorValueForColor(colorOr(b.restingNormal().BackgroundColor))
}

func (b *Button) effText() theme.ColorValue {
	if !b.TextColor.IsZero() {
		return b.TextColor
	}
	return theme.ColorValueForColor(colorOr(b.restingNormal().TextColor))
}

func (b *Button) effBorderColor() theme.ColorValue {
	if !b.BorderColor.IsZero() {
		return b.BorderColor
	}
	return theme.ColorValueForColor(colorOr(b.restingNormal().BorderColor))
}

func (b *Button) effBorderWidth() theme.DimValue {
	if !b.BorderWidth.IsZero() {
		return b.BorderWidth
	}
	return theme.DimValue{Literal: b.restingNormal().BorderWidth}
}

func (b *Button) effElevation() theme.DimValue {
	if !b.Elevation.IsZero() {
		return b.Elevation
	}
	return theme.DimValue{Literal: b.restingNormal().Elevation}
}

// invalidateStyleCache forces the resolved-style cache to rebuild on the next
// draw. The style-field setters call it (a field change alters the painted
// styles but not the active theme, so the resolvedFor guard wouldn't fire).
func (b *Button) invalidateStyleCache() {
	b.resolvedFor = nil
	b.Repaint()
}

// clearStyleSnapshots nils every per-state style override including
// DisabledStyle, reverting the button to the live variant table before a
// ButtonGroup rebuild. Explicit styles — pinned per-member variants, corner
// snapshots, switch segment styles — beat the variant forever otherwise.
func (b *Button) clearStyleSnapshots() {
	b.NormalStyle = nil
	b.HoverStyle = nil
	b.PressStyle = nil
	b.CheckedStyle = nil
	b.CheckedHoverStyle = nil
	b.CheckedPressStyle = nil
	b.DisabledStyle = nil
}

func (b *Button) rebuildResolvedStyles() {
	t := theme.Active()
	bs := b.variantStyles(t)
	b.rNormal = theme.ResolveStyle(b.NormalStyle, bs.Normal)
	b.rHover = theme.ResolveStyle(b.HoverStyle, bs.Hover)
	b.rPressed = theme.ResolveStyle(b.PressStyle, bs.Pressed)
	b.rChecked = theme.ResolveStyle(b.CheckedStyle, bs.Checked)
	b.rCheckedHover = theme.ResolveStyle(b.CheckedHoverStyle, bs.CheckedHover)
	b.rCheckedPressed = theme.ResolveStyle(b.CheckedPressStyle, bs.CheckedPressed)
	// A pinned middle segment snapshots all-zero corners: suppress the
	// variant's uniform radius merged back by ResolveStyle, so all-zero
	// stays square. End segments carry non-zero per-corner radii and skip
	// this. Disabled is the variant table entry directly and is unaffected.
	if b.pinnedCorners {
		if b.NormalStyle != nil && b.NormalStyle.BorderRadius == 0 && b.NormalStyle.BorderRadiusTL == 0 && b.NormalStyle.BorderRadiusTR == 0 && b.NormalStyle.BorderRadiusBL == 0 && b.NormalStyle.BorderRadiusBR == 0 && b.rNormal != nil && b.rNormal.BorderRadius != 0 {
			c := b.rNormal.CloneForWrite()
			c.BorderRadius = 0
			b.rNormal = c
		}
		if b.HoverStyle != nil && b.HoverStyle.BorderRadius == 0 && b.HoverStyle.BorderRadiusTL == 0 && b.HoverStyle.BorderRadiusTR == 0 && b.HoverStyle.BorderRadiusBL == 0 && b.HoverStyle.BorderRadiusBR == 0 && b.rHover != nil && b.rHover.BorderRadius != 0 {
			c := b.rHover.CloneForWrite()
			c.BorderRadius = 0
			b.rHover = c
		}
		if b.PressStyle != nil && b.PressStyle.BorderRadius == 0 && b.PressStyle.BorderRadiusTL == 0 && b.PressStyle.BorderRadiusTR == 0 && b.PressStyle.BorderRadiusBL == 0 && b.PressStyle.BorderRadiusBR == 0 && b.rPressed != nil && b.rPressed.BorderRadius != 0 {
			c := b.rPressed.CloneForWrite()
			c.BorderRadius = 0
			b.rPressed = c
		}
		if b.CheckedStyle != nil && b.CheckedStyle.BorderRadius == 0 && b.CheckedStyle.BorderRadiusTL == 0 && b.CheckedStyle.BorderRadiusTR == 0 && b.CheckedStyle.BorderRadiusBL == 0 && b.CheckedStyle.BorderRadiusBR == 0 && b.rChecked != nil && b.rChecked.BorderRadius != 0 {
			c := b.rChecked.CloneForWrite()
			c.BorderRadius = 0
			b.rChecked = c
		}
		if b.CheckedHoverStyle != nil && b.CheckedHoverStyle.BorderRadius == 0 && b.CheckedHoverStyle.BorderRadiusTL == 0 && b.CheckedHoverStyle.BorderRadiusTR == 0 && b.CheckedHoverStyle.BorderRadiusBL == 0 && b.CheckedHoverStyle.BorderRadiusBR == 0 && b.rCheckedHover != nil && b.rCheckedHover.BorderRadius != 0 {
			c := b.rCheckedHover.CloneForWrite()
			c.BorderRadius = 0
			b.rCheckedHover = c
		}
		if b.CheckedPressStyle != nil && b.CheckedPressStyle.BorderRadius == 0 && b.CheckedPressStyle.BorderRadiusTL == 0 && b.CheckedPressStyle.BorderRadiusTR == 0 && b.CheckedPressStyle.BorderRadiusBL == 0 && b.CheckedPressStyle.BorderRadiusBR == 0 && b.rCheckedPressed != nil && b.rCheckedPressed.BorderRadius != 0 {
			c := b.rCheckedPressed.CloneForWrite()
			c.BorderRadius = 0
			b.rCheckedPressed = c
		}
	}
	b.rDisabled = bs.Disabled
	b.flatHover = flattenStyle(b.rNormal, b.rHover, render.HoverColor)
	b.flatPressed = flattenStyle(b.rNormal, b.rPressed, render.PressedColor)
	b.resolvedFor = t
	b.resolvedFields = b.styleFields()
}

// buttonStyleFields is a snapshot of the style fields overlayButtonFields
// reads, so resolveVisualStyle can tell when one was written directly.
type buttonStyleFields struct {
	fill, text, border     theme.ColorValue
	borderWidth, elevation theme.DimValue
}

func (b *Button) styleFields() buttonStyleFields {
	return buttonStyleFields{b.Fill, b.TextColor, b.BorderColor, b.BorderWidth, b.Elevation}
}

func buttonIconSize() int { return theme.Active().Tokens.Space(buttonIconSizeMult) }
