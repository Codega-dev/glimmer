package theme

import "github.com/ricochet2200/glimmer/render"

// UIText resolves the active theme's UI text style role v to the TextAttr that
// paints it: the role's size, weight, slant, underline, bundled family and
// custom FontFamily, always in the proportional face. Inherit resolves to Body —
// text with no style is Body, which is also what the default UI face
// (render.DrawUIText) paints, since SetTheme binds that face to the Body role.
// A role the theme left unpopulated (FontSize 0) yields a TextAttr with
// FontSize 0, which render's EnsureAttrDefaults fills with the bound Body size.
//
// Widgets outside inputs that paint a role-styled run themselves (chrome text
// that is not a child Label) resolve its face here, so they and a Label with
// the same Typography never drift apart when a theme retunes the scale.
func UIText(v UITextStyleVariant) render.TextAttr {
	if v == UITextStyleInherit || v < 0 || v >= uiTextStyleVariantCount {
		v = UITextStyleBody
	}
	ts := Active().Tokens.UITextStyles[v]
	return render.TextAttr{
		FontSize:  ts.FontSize,
		Bold:      ts.Bold,
		Italic:    ts.Italic,
		Underline: ts.Underline,
		// UI roles always render in the proportional face for the role's
		// family (sans for body/labels, serif for headings) — never the
		// monospace fallback that Proportional:false selects.
		Proportional: true,
		Family:       ts.Family,
		Weight:       ts.Weight,
		// Custom typeface (a Google font etc.); render tries the
		// CustomFaceResolver first and falls back to Family when unset.
		FontFamily: ts.FontFamily,
	}
}

// UITextMetrics is the line height and ascent role v paints at under the
// active theme (Inherit = Body), through render.RichTextMetrics — the numbers a
// widget outside inputs centres a role-styled run's baseline with.
func UITextMetrics(v UITextStyleVariant) (height, ascent int) {
	return render.RichTextMetrics(UIText(v))
}

// bindUITextSizes binds render's default UI face to t's Body role and its small
// face to t's Label role. A nil theme or an unpopulated role passes 0, which
// restores render's reference em for that face.
func bindUITextSizes(t *Theme) {
	var body, small int
	if t != nil {
		body = t.Tokens.UITextStyles[UITextStyleBody].FontSize
		small = t.Tokens.UITextStyles[UITextStyleLabel].FontSize
	}
	render.SetUITextSizes(body, small)
}
