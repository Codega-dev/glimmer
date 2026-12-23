package inputs

import (
	"image/color"

	"github.com/ricochet2200/glimmer/theme"
)

// tokenForColor returns the (foreground, background) tone for the group's
// configured Color. Wraps the shared tokenPair helper so the resolve
// rules match Checkbox / Radio. Default returns the theme's default
// Primary pair so callers who never call SetColor get unchanged styling.
func (bg *ButtonGroup) tokenForColor() (fg, bgCol color.RGBA) {
	if !bg.colorSet {
		tk := theme.Active().Tokens
		return tk.OnPrimary, tk.Primary
	}
	return tokenPair(bg.color)
}

// tonesButtons reports whether anything has asked for a tone. A group nobody
// has coloured leaves its buttons on the variant's own styles untouched, which
// is not the same as toning them with the default pair — the connected-corner
// styles would be rewritten for no reason.
func (bg *ButtonGroup) tonesButtons() bool {
	return bg.colorSet || !bg.Fill.IsZero() || !bg.TextColor.IsZero()
}

// toneColors overlays the style fields on the SetColor-derived pair.
func (bg *ButtonGroup) toneColors() (fg, bgCol color.RGBA) {
	dfg, dbg := bg.tokenForColor()
	return bg.TextColor.Or(dfg), bg.Fill.Or(dbg)
}

// effFill and effTextColor report the override when set, else recover the
// derived tone as a token so the property panel shows a concrete slot.
func (bg *ButtonGroup) effFill() theme.ColorValue {
	if !bg.Fill.IsZero() {
		return bg.Fill
	}
	_, dbg := bg.tokenForColor()
	return theme.ColorValueForColor(dbg)
}
func (bg *ButtonGroup) effTextColor() theme.ColorValue {
	if !bg.TextColor.IsZero() {
		return bg.TextColor
	}
	dfg, _ := bg.tokenForColor()
	return theme.ColorValueForColor(dfg)
}

// resolvedElevation is the elevation the rail's frame paints with: the
// override when set, else flat 0 (no frame — the historical transparent
// rail). Both the frame fill tone and the drop shadow read from it.
func (bg *ButtonGroup) resolvedElevation() int {
	if !bg.Elevation.IsZero() {
		return bg.Elevation.Resolve(theme.Active().Tokens)
	}
	return 0
}

// effElevation reports the override when set, else the flat default, so
// the property panel shows a concrete slot before anything is overridden.
func (bg *ButtonGroup) effElevation() theme.DimValue {
	if !bg.Elevation.IsZero() {
		return bg.Elevation
	}
	return theme.DimValue{}
}

// frameFill is the bar fill at the resolved elevation: the Fill override
// when set, else the tonal-elevation tone (a raised bar reads lighter with
// no Fill pin, so theme edits cascade).
func (bg *ButtonGroup) frameFill(elev int) color.RGBA {
	return bg.Fill.Or(theme.Active().Tokens.SurfaceAtElevation(elev))
}

// wantsFrame reports whether the rail paints a bar frame behind its
// members: set Fill or Elevation opts in, zero keeps the transparent rail.
func (bg *ButtonGroup) wantsFrame() bool {
	return !bg.Fill.IsZero() || !bg.Elevation.IsZero()
}

// Select activates the button at idx (no-op if out of range or already
// active). Select(-1) clears the rail to none (same as Deselect).
// Unlike a user re-click — which clears an AllowNone rail — re-selecting
// the active destination is idempotent, so programmatic re-application
// (row deliveries, form reloads) never toggles a settled rail off.
func (bg *ButtonGroup) Select(idx int) {
	if idx < 0 {
		bg.Deselect()
		return
	}
	if bg.kindAt(idx) != kindButton {
		return
	}
	if idx == bg.active {
		if btn := bg.buttons[idx]; btn != nil {
			btn.SetChecked(true)
		}
		return
	}
	bg.selectButton(idx)
}

// Deselect clears the rail to none: Active() becomes -1 and every member is
// unchecked. Publishes -1; no-op when the rail already rests at none.
func (bg *ButtonGroup) Deselect() {
	if bg.active < 0 {
		return
	}
	bg.active = -1
	for _, btn := range bg.buttons {
		if btn == nil {
			continue
		}
		btn.SetChecked(false)
	}
	bg.changed.Publish(-1)
}

// Active returns the index of the currently selected button, or -1.
func (bg *ButtonGroup) Active() int { return bg.active }

// Len returns the number of buttons in the group.
func (bg *ButtonGroup) Len() int { return len(bg.buttons) }

// Button returns the button at idx, or nil if out of range or if the entry
// at idx is a spacer.
func (bg *ButtonGroup) Button(idx int) *Button {
	bg.flushStyles()
	if idx < 0 || idx >= len(bg.buttons) {
		return nil
	}
	return bg.buttons[idx]
}

// AddSpacer appends a spacer entry — a non-interactive, non-rendered slot
// that consumes leftover main-axis space at Layout time. Returns the sparse
// index occupied by the spacer. Buttons added afterwards keep counting from
// that index, so a tab at index 3 stays at 3 regardless of whether index 1
// is a spacer.
func (bg *ButtonGroup) AddSpacer() int {
	idx := len(bg.buttons)
	bg.buttons = append(bg.buttons, nil)
	bg.entryKind = append(bg.entryKind, kindSpacer)
	bg.rebuildConnectedStyles()
	bg.Repaint()
	return idx
}

// IsSpacer reports whether the entry at idx is a spacer.
func (bg *ButtonGroup) IsSpacer(idx int) bool {
	return bg.kindAt(idx) == kindSpacer
}

// AddDivider appends a divider entry — a fixed-width painted vertical line
// (horizontal rail) separating command groups, the toolbar's group rhythm.
// Unlike a spacer it never flexes (its width is fixed) and unlike a button
// it never folds into the ⋮ menu (chrome has no menu representation).
// Returns the sparse index occupied by the divider.
func (bg *ButtonGroup) AddDivider() int {
	idx := len(bg.buttons)
	bg.buttons = append(bg.buttons, nil)
	bg.entryKind = append(bg.entryKind, kindDivider)
	bg.Repaint()
	return idx
}

// dividerWidth is the fixed main-axis slot of a divider entry: a hairline
// plus symmetric breathing room off the Space grid (never flush, so the
// line reads as a separator rather than a button edge).
func (bg *ButtonGroup) dividerWidth() int {
	pad := theme.Active().Tokens.Space(1)
	if pad < 2 {
		pad = 2 // conformance:ignore custom-spacing -- fixed 2px floor keeps the divider slot on a zero grid
	}
	return pad*2 + 1
}

// SetPinnedCount fixes the leading-N fold exemption for CollapseToMenu:
// entries below this entry index never fold, however narrow the grant.
// Negative clamps to 0.
func (bg *ButtonGroup) SetPinnedCount(n int) {
	if n < 0 {
		n = 0
	}
	bg.PinnedCount = n
	bg.Repaint()
}

// Reset drops every entry (destinations, actions, spacers, dividers),
// clears selection, tones, and the folded set, and repaints. A host that
// rebuilds a rail wholesale (the editor toolbar refreshing from a new
// flavor) resets and repopulates instead of tearing down the widget.
func (bg *ButtonGroup) Reset() {
	for _, btn := range bg.buttons {
		if btn != nil {
			btn.SetParent(nil)
		}
	}
	bg.buttons = nil
	bg.entryKind = nil
	bg.variantOverride = nil
	bg.active = -1
	bg.clearOverflow()
	bg.Repaint()
}

// IsAction reports whether the entry at idx is an action button (added
// via AddActionButton) — clickable but not selectable.
func (bg *ButtonGroup) IsAction(idx int) bool {
	return bg.kindAt(idx) == kindAction
}

// IsDestination reports whether the entry at idx is a destination button
// (added via AddButton or AddChild) — the kind that participates in
// selection and maps to a StackedWidget page.
func (bg *ButtonGroup) IsDestination(idx int) bool {
	return bg.kindAt(idx) == kindButton
}

// kindAt returns the entry kind at idx, defaulting to kindButton when
// entryKind is shorter than buttons (e.g. legacy code paths). A nil slot
// is a divider only when marked so, else a spacer — the slices can never
// disagree on "this slot is a spacer."
func (bg *ButtonGroup) kindAt(idx int) entryKind {
	if idx < 0 || idx >= len(bg.buttons) {
		return kindSpacer
	}
	if bg.buttons[idx] == nil {
		// A nil slot is a divider only when marked so; otherwise it is a
		// flexible spacer — the slices can never disagree on which.
		if idx < len(bg.entryKind) && bg.entryKind[idx] == kindDivider {
			return kindDivider
		}
		return kindSpacer
	}
	if idx < len(bg.entryKind) {
		return bg.entryKind[idx]
	}
	return kindButton
}

// DestinationCount returns the number of destination entries (those that
// participate in selection and map to a StackedWidget page). Spacers and
// action buttons are excluded.
func (bg *ButtonGroup) DestinationCount() int {
	n := 0
	for i := range bg.buttons {
		if bg.kindAt(i) == kindButton {
			n++
		}
	}
	return n
}

// StackIndex returns the position of railIdx among the *destination*
// entries, or -1 if railIdx is a spacer / action / out of range. This is
// the index that parallel content (e.g. a StackedWidget's pages) should
// use for the entry.
func (bg *ButtonGroup) StackIndex(railIdx int) int {
	if bg.kindAt(railIdx) != kindButton {
		return -1
	}
	n := 0
	for i := 0; i < railIdx; i++ {
		if bg.kindAt(i) == kindButton {
			n++
		}
	}
	return n
}

// RailIndex returns the sparse index of the n-th destination entry
// (0-based), or -1 if n is out of range. The inverse of StackIndex.
func (bg *ButtonGroup) RailIndex(n int) int {
	if n < 0 {
		return -1
	}
	seen := 0
	for i := range bg.buttons {
		if bg.kindAt(i) != kindButton {
			continue
		}
		if seen == n {
			return i
		}
		seen++
	}
	return -1
}

// SubscribeChanged registers fn to be called when the active button changes.
func (bg *ButtonGroup) SubscribeChanged(fn func(int)) func() {
	return bg.changed.Subscribe(fn)
}
