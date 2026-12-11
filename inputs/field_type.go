package inputs

import (
	"math"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// A text field's text roles, after Material 3's text field: the input text and
// the resting label (the label sitting inside the field, at the value's size)
// are Body large, and the floated label and the supporting text (helper, error,
// counter) are Body small. In glimmer's UI type scale those are Body and
// Caption. The value and placeholder are unstyled text, which is Body already.
//
// **invariant:** every size a field paints its label and supporting text at,
// and every line height, baseline, width and wrap measured for them, comes from
// these two roles under the active theme, so a theme retuning Body or Caption
// retunes every field. No field text is a scale of the default face.
const (
	fieldRestingLabelRole = theme.UITextStyleBody
	fieldFloatedLabelRole = theme.UITextStyleCaption
	fieldSupportingRole   = theme.UITextStyleCaption
)

// fieldCaption is the TextAttr the floated label and supporting text paint in.
func fieldCaption() render.TextAttr { return theme.UIText(fieldSupportingRole) }

// fieldCaptionMetrics is the line height and ascent of the Caption role.
func fieldCaptionMetrics() (height, ascent int) { return theme.UITextMetrics(fieldSupportingRole) }

// fieldCaptionLineHeight is the Caption role's line height: the floated label's
// strip and one supporting-text line.
func fieldCaptionLineHeight() int {
	h, _ := fieldCaptionMetrics()
	return h
}

// fieldLabelAttr is the face the label paints in at float progress p (0 resting,
// 1 floated): the FontSize interpolates between the two roles' and rounds to an
// int, keeping the role's family and weight. The endpoints are exactly the
// roles.
func fieldLabelAttr(p float64) render.TextAttr {
	rest := render.EnsureAttrDefaults(theme.UIText(fieldRestingLabelRole))
	float := render.EnsureAttrDefaults(theme.UIText(fieldFloatedLabelRole))
	if p <= 0 {
		return rest
	}
	if p >= 1 {
		return float
	}
	a := rest
	if p >= 0.5 {
		a = float
	}
	a.FontSize = int(math.Round(float64(rest.FontSize)*(1-p) + float64(float.FontSize)*p))
	return a
}
