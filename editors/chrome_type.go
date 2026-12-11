package editors

import (
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// chromeTextAttr is the TextAttr the editor's chrome text paints with: the
// Body role's size in the monospace face — the completion popup, the find
// bar, the hover popup, and the remote username pill all resolve their face
// here so they track the active theme's type scale instead of the fixed
// reference em.
//
// **invariant:** chrome text is the Body role's FontSize in the monospace
// face, so at the default BaseFontSize it paints byte-identical to the old
// reference-em path (DrawBasicText / BasicText* metrics) and the widget-shot
// goldens do not move; at a retuned base the chrome grows with the rest of
// the type scale.
func chromeTextAttr() render.TextAttr {
	attr := theme.UIText(theme.UITextStyleBody)
	attr.Family = render.FamilyMono
	return attr
}

// chromeTextMetrics is the line height and ascent chromeTextAttr paints at
// under the active theme — the numbers a chrome site centres its baseline
// with and sizes its rows by.
func chromeTextMetrics() (height, ascent int) {
	return render.RichTextMetrics(chromeTextAttr())
}
