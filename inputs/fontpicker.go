package inputs

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// FontSelectEvent is what a FontPicker publishes on family selection when a
// SubscribeSelect subscriber is present. The host loads the font (download,
// parse, register) and must call Ready when the face is available, which
// fires SubscribeChanged. With no select subscriber, SubscribeChanged fires
// immediately on selection.
type FontSelectEvent struct {
	// Family is the picked font family name.
	Family string
	// Ready signals the face is loaded; calling it fires SubscribeChanged.
	Ready func()
}

// FontPicker is a ComboBox (in its editable ComboAutocomplete variant) pre-wired
// for font family selection. Each row in the dropdown renders in its own
// typeface (via FaceFor) so the user can preview the font before selecting it.
//
// OnSelect-style handshake: when the user picks a family with a SubscribeSelect
// subscriber present, the host loads the font (download, parse, register) and
// must call Ready when the face is available. SubscribeChanged fires after
// Ready is called. With no select subscriber, SubscribeChanged fires
// immediately on selection.
//
// **invariant:** ComboBox is non-nil after NewFontPicker returns.
// **invariant:** FaceFor may be nil; rows fall back to the UI font when nil
// or when the face for a family is not yet loaded.
type FontPicker struct {
	*ComboBox

	// FaceFor returns the loaded face for family at emPx, or nil if not
	// yet available. Set before the picker is first shown.
	FaceFor func(family string, emPx float64) canvas.Face

	// selectPub broadcasts a FontSelectEvent on selection. Subscribe via
	// SubscribeSelect.
	selectPub core.Publisher[FontSelectEvent]

	changed core.Publisher[string]
}

// NewFontPicker returns a FontPicker over the three bundled font families — it
// is self-contained, so a dropped picker works in any glimmer app with no host
// wiring. A host extends it with SetQuerySource (inherited from ComboBox),
// which swaps in a catalog-backed QuerySource for full Google-Fonts search.
func NewFontPicker(id string) *FontPicker {
	ac := NewComboBox(id, BundledFamilies())
	ac.SetComboVariant(ComboAutocomplete) // type-to-filter font names

	fp := &FontPicker{ComboBox: ac}
	ac.RenderRow = fp.renderRow

	ac.SubscribeChanged(func(ev ComboChangeEvent) {
		family := ev.Value
		if !fp.selectPub.HasSubscribers() {
			fp.changed.Publish(family)
			return
		}
		fp.selectPub.Publish(FontSelectEvent{Family: family, Ready: func() {
			fp.changed.Publish(family)
		}})
	})

	return fp
}

// BundledFamilies returns the display names of glimmer's three always-available
// font families (no download needed). A bare FontPicker offers exactly these;
// SetQuerySource swaps in a catalog-backed QuerySource for more.
func BundledFamilies() []string {
	return []string{
		render.FamilySans.TypefaceName(),
		render.FamilySerif.TypefaceName(),
		render.FamilyMono.TypefaceName(),
	}
}

// SubscribeChanged fires after the selected font is ready to use (after
// a SubscribeSelect subscriber calls Ready, or immediately if none). The string
// is the font family name (e.g. "Roboto Flex", "Crimson Pro").
func (fp *FontPicker) SubscribeChanged(fn func(family string)) func() {
	return fp.changed.Subscribe(fn)
}

// SubscribeSelect registers fn to fire on the UI goroutine when the user
// picks a family. Call ev.Ready (from any goroutine) when the face is loaded.
// Returns a handle that unsubscribes fn when called.
func (fp *FontPicker) SubscribeSelect(fn func(FontSelectEvent)) func() {
	return fp.selectPub.Subscribe(fn)
}

// renderRow paints one dropdown row in the previewed font's own typeface. The
// ComboBox List already paints the row's hover/selection background underneath,
// so this only draws the label. render.DrawFontPreview resolves the face (a
// bundled family directly, a curated family via render.CustomFaceResolver),
// ellipsizes it to fit, and falls back to the UI face until the face has
// loaded — so a row always shows its name.
func (fp *FontPicker) renderRow(dst canvas.Surface, rect render.Rect, _ int, label string) {
	tok := theme.Active().Tokens
	fam, custom := fpFamilyFor(label)
	fpRowPadX := tok.Space(theme.InsetUnitMd)
	inner := render.Rect{X: rect.X + fpRowPadX, Y: rect.Y, W: rect.W - 2*fpRowPadX, H: rect.H}
	render.DrawFontPreview(dst, label, inner, tok.OnSurface, fam, custom, render.UIEm())
}

// fpFamilyFor maps a row label to the (family, custom-name) pair
// render.DrawFontPreview expects: a bundled family resolves through the Family
// enum (custom == ""); any other name resolves through render.CustomFaceResolver.
func fpFamilyFor(label string) (render.Family, string) {
	switch label {
	case render.FamilySans.TypefaceName():
		return render.FamilySans, ""
	case render.FamilySerif.TypefaceName():
		return render.FamilySerif, ""
	case render.FamilyMono.TypefaceName():
		return render.FamilyMono, ""
	default:
		return render.FamilySans, label
	}
}
