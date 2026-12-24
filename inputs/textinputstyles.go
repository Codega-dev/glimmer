package inputs

import (
	"image/color"
	"sync"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// textInputState is the interaction state a field's chrome resolves for:
// resting, hovered, focused, error, read-only (unfocused and focused) and
// disabled. Hover darkens the outline to OnSurface; read-only keeps the value
// at full strength behind a faint OutlineVariant ring.
type textInputState int

const (
	textInputNormal textInputState = iota
	textInputFocused
	textInputError
	textInputDisabled
	textInputHover
	textInputReadOnly
	textInputReadOnlyFocused
)

// textInputStateOf reads the widget's current chrome state. Precedence:
// disabled, error, read-only (focused or not), focused, hover, normal.
// Read-only and disabled fields never enter the hover state.
func (t *TextInput) textInputStateOf() textInputState {
	switch {
	case !t.Enabled:
		return textInputDisabled
	case t.hasError:
		return textInputError
	case t.ReadOnlyEffective() && t.focused:
		return textInputReadOnlyFocused
	case t.ReadOnlyEffective():
		return textInputReadOnly
	case t.focused:
		return textInputFocused
	case t.hovered:
		return textInputHover
	}
	return textInputNormal
}

// textInputChrome derives the field box for one variant and state.
//
// Outlined rings the whole box: 1dp Outline at rest, 1dp OnSurface on hover,
// 2dp Primary when focused, 2dp Error in error, a faint 1dp OutlineVariant
// read-only ring (2dp OutlineVariant while focused, so focus stays visible
// without the editable Primary), and 1dp OnSurface at the disabled-container
// opacity when disabled. The body stays transparent in every state: the page
// behind the field is the fill.
// Filled conveys state through a bottom underline over a SurfaceHigh fill —
// its idle underline is what keeps the field reading as enabled — with the
// render hover layer on hover, and the Material 3 disabled fill (the enabled
// fill at the disabled-content opacity, composited over the parent, so it
// reads fainter than the enabled fill and lighter than the ground) when
// disabled.
// Bare is a spreadsheet cell: no chrome at rest, a 2dp ring when active.
func textInputChrome(t theme.Tokens, v theme.TextInputVariant, st textInputState) *render.Style {
	switch v {
	case theme.TextInputFilled:
		return filledChrome(t, st)
	case theme.TextInputBare:
		return bareChrome(t, st)
	default:
		return outlinedChrome(t, st)
	}
}

// fieldActiveBorderWidth is the M3 active-indicator weight a field's outline,
// underline or ring takes when focused or in error; the resting width is 1.
const fieldActiveBorderWidth = 2

func outlinedChrome(t theme.Tokens, st textInputState) *render.Style {
	var border color.RGBA
	width := 1
	switch st {
	case textInputFocused:
		border, width = t.Primary, fieldActiveBorderWidth
	case textInputError:
		border, width = t.Error, fieldActiveBorderWidth
	case textInputDisabled:
		border = render.WithOpacity(t.OnSurface, render.DisabledContainerOpacity)
	case textInputReadOnly:
		border = t.OutlineVariant
	case textInputReadOnlyFocused:
		border, width = t.OutlineVariant, fieldActiveBorderWidth
	case textInputHover:
		border = t.OnSurface
	default:
		border = t.Outline
	}
	// theme.OutlinedField's body is transparent in every state: the page
	// behind the field is the fill.
	return theme.OutlinedField(t, border, width)
}

func filledChrome(t theme.Tokens, st textInputState) *render.Style {
	switch st {
	case textInputDisabled:
		// The enabled fill at the disabled-content opacity, composited over
		// the parent: fainter than the enabled fill and lighter than the
		// ground in both themes.
		s := theme.FilledField(t, render.WithOpacity(t.SurfaceHigh, render.DisabledContentOpacity))
		return withUnderline(s, render.WithOpacity(t.OnSurface, render.DisabledContentOpacity), 1)
	case textInputHover:
		s := theme.FilledField(t, render.HoverColor(t.SurfaceHigh))
		return withUnderline(s, t.OnSurface, 1)
	case textInputReadOnly:
		s := theme.FilledField(t, t.SurfaceHigh)
		return withUnderline(s, t.OutlineVariant, 1)
	case textInputReadOnlyFocused:
		s := theme.FilledField(t, t.SurfaceHigh)
		return withUnderline(s, t.OutlineVariant, fieldActiveBorderWidth)
	}
	fill := t.SurfaceHigh
	under, width := t.OnSurfaceVariant, 1
	switch st {
	case textInputFocused:
		under, width = t.Primary, fieldActiveBorderWidth
	case textInputError:
		under, width = t.Error, fieldActiveBorderWidth
	}
	s := theme.FilledField(t, fill)
	return withUnderline(s, under, width)
}

func bareChrome(t theme.Tokens, st textInputState) *render.Style {
	switch st {
	case textInputFocused:
		return theme.BareField(t, t.Primary, fieldActiveBorderWidth)
	case textInputError:
		return theme.BareField(t, t.Error, fieldActiveBorderWidth)
	default:
		return theme.BareField(t, color.RGBA{}, 0)
	}
}

// withUnderline stamps the indicator colour and thickness into the style's
// border fields. TextInput reads those as a bottom-only underline for the
// Filled variant, where Outlined reads the same fields as a full rect border.
func withUnderline(s *render.Style, col color.RGBA, w int) *render.Style {
	c := col
	s.BorderColor = &c
	s.BorderWidth = w
	return s
}

// textInputChromeMemo shares textInputChrome's result per (variant, state)
// across every field for the active theme. chrome runs on every Measure and
// Draw of every field, and rebuilding the Style there was the largest source
// of allocation in a window full of table cells. Cleared on a theme change
// and keyed on the theme pointer as well, so a swapped theme can never serve
// a stale box.
//
// **invariant:** the memoised styles are read-only; a caller that overlays
// its own fields copies first (see chrome).
var textInputChromeMemo struct {
	sync.Mutex
	theme *theme.Theme
	m     map[textInputChromeBaseKey]*render.Style
}

// textInputChromeBaseKey carries the scaled label line height as well:
// FilledField's top padding is derived from it, and the UI scale can move
// without the theme pointer changing.
type textInputChromeBaseKey struct {
	variant theme.TextInputVariant
	state   textInputState
	floatH  int
}

// This hook is package-level and installed once in init(), never cancelled:
// there is no per-instance widget to anchor an unmount-driven cancellation to,
// and a single process-lifetime registration never accumulates the way a
// per-widget-constructor one would.
func init() {
	theme.SubscribeThemeChange(func() {
		textInputChromeMemo.Lock()
		textInputChromeMemo.m = nil
		textInputChromeMemo.Unlock()
	})
}

// sharedTextInputChrome is textInputChrome for the active theme, memoised.
func sharedTextInputChrome(v theme.TextInputVariant, st textInputState) *render.Style {
	th := theme.Active()
	k := textInputChromeBaseKey{variant: v, state: st, floatH: fieldCaptionLineHeight()}
	m := &textInputChromeMemo
	m.Lock()
	defer m.Unlock()
	if m.m == nil || m.theme != th {
		m.m = map[textInputChromeBaseKey]*render.Style{}
		m.theme = th
	}
	if s, ok := m.m[k]; ok {
		return s
	}
	s := textInputChrome(th.Tokens, v, st)
	m.m[k] = s
	return s
}

// textInputChromeKey is what the derived chrome depends on, so the memo
// rebuilds exactly when one of them moves.
type textInputChromeKey struct {
	variant theme.TextInputVariant
	state   textInputState
	scale   int

	fill, text, border color.RGBA
	hasFill, hasBorder bool
	width              int
}

// chrome resolves the field box for the current variant and state with the
// widget's own style fields overlaid, rebuilt only when something it depends on
// moves: ResolveStyle keys its cache on the pointer it is handed, so a freshly
// built Style every frame would re-resolve every frame. Box padding is stamped
// by themedStyle from fieldBoxGeom, not here.
//
// The key carries the floated label's line height (the Caption role at the UI
// scale in force) because Filled's top padding is derived from it, which a
// table computed once at theme-build time could not track.
func (t *TextInput) chrome() *render.Style {
	st := t.textInputStateOf()
	base := sharedTextInputChrome(t.variant, st)

	key := textInputChromeKey{
		variant: t.variant, state: st,
		scale: fieldCaptionLineHeight(),
		width: t.BorderWidth.Or(base.BorderWidth),
		text:  t.TextColor.Or(*base.TextColor),
	}
	if base.BackgroundColor != nil {
		key.fill, key.hasFill = t.Fill.Or(*base.BackgroundColor), true
	} else if !t.Fill.IsZero() {
		key.fill, key.hasFill = t.Fill.Resolve(theme.Active().Tokens), true
	}
	if base.BorderColor != nil {
		key.border, key.hasBorder = t.BorderColor.Or(*base.BorderColor), true
	} else if !t.BorderColor.IsZero() {
		key.border, key.hasBorder = t.BorderColor.Resolve(theme.Active().Tokens), true
	}

	if t.chromeStyle == nil || t.chromeKey != key {
		// base is shared across every field (sharedTextInputChrome): copy
		// before overlaying this field's own colours.
		cp := *base
		s := &cp
		if key.hasFill {
			f := key.fill
			s.BackgroundColor = &f
		}
		txt := key.text
		s.TextColor = &txt
		if key.hasBorder {
			b := key.border
			s.BorderColor = &b
		}
		s.BorderWidth = key.width
		t.chromeStyle, t.chromeKey = s, key
	}
	return t.chromeStyle
}

// effFill / effText / effBorderColor / effBorderWidth report what the property panel
// should show for the field's current variant and state: the override when set,
// else the derived default recovered to its theme token.
func (t *TextInput) effFill() theme.ColorValue {
	if !t.Fill.IsZero() {
		return t.Fill
	}
	base := sharedTextInputChrome(t.variant, t.textInputStateOf())
	if base.BackgroundColor == nil {
		return theme.ColorValue{}
	}
	return theme.ColorValueForColor(*base.BackgroundColor)
}

func (t *TextInput) effText() theme.ColorValue {
	if !t.TextColor.IsZero() {
		return t.TextColor
	}
	base := sharedTextInputChrome(t.variant, t.textInputStateOf())
	return theme.ColorValueForColor(*base.TextColor)
}

func (t *TextInput) effBorderColor() theme.ColorValue {
	if !t.BorderColor.IsZero() {
		return t.BorderColor
	}
	base := sharedTextInputChrome(t.variant, t.textInputStateOf())
	if base.BorderColor == nil {
		return theme.ColorValue{}
	}
	return theme.ColorValueForColor(*base.BorderColor)
}

func (t *TextInput) effBorderWidth() theme.DimValue {
	if !t.BorderWidth.IsZero() {
		return t.BorderWidth
	}
	base := sharedTextInputChrome(t.variant, t.textInputStateOf())
	return theme.DimValue{Literal: base.BorderWidth}
}
