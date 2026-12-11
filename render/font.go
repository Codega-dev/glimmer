package render

import "math"

// baseEmLogicalPx is the reference em in logical pixels at UI-scale 1.0: the
// em FontSize 16 converts to, the mono face's em, and the default UI face's em
// until SetUITextSizes binds it to the theme's Body role (which, at the default
// BaseFontSize, is this same 12px em). The editor renders document content
// larger than chrome (see editorDocScale): reading text wants to be bigger
// than glanceable UI, the same split browsers/editors make.
// baseEmSmallLogicalPx (badge counts, subscripts) trails it by one; it is the
// small face's em until a Label role size is bound.
const (
	baseEmLogicalPx      = 12.0
	baseEmSmallLogicalPx = 11.0
)

// baseEmPx / baseEmSmallPx are the *physical* ems actually rasterized: the
// logical base × the global UI scale. SetUIScale updates them so glyph atlases
// are built at native resolution on high-DPI displays (crisp, not upscaled).
var (
	uiScale       = 1.0
	baseEmPx      = baseEmLogicalPx
	baseEmSmallPx = baseEmSmallLogicalPx
)

// uiBodyFontSize / uiSmallFontSize are the default UI faces' sizes in FontSize
// units, bound by SetUITextSizes from the active theme's Body and Label roles
// (0 = unset: the reference ems). uiEmPx / uiEmSmallPx are the physical ems
// derived from them (emForHeight of the bound size, or baseEmPx /
// baseEmSmallPx while unset) — what DrawUIText, DrawUITextSmall, the UIText*
// metrics and the matching measure and caret functions rasterize.
var (
	uiBodyFontSize  int
	uiSmallFontSize int
	uiEmPx          = baseEmLogicalPx
	uiEmSmallPx     = baseEmSmallLogicalPx
)

// basicTextHeightLogical is the monospace line height at UI-scale 1.0. It is
// the reference unit for TextAttr.FontSize (which is expressed in these
// units), captured once at init and never scaled — so FontSize semantics stay
// stable across DPI while the rasterized em (baseEmPx) scales underneath.
// The 13 initializer is a placeholder until init runs; with the bundled face
// the captured value is 16.
var basicTextHeightLogical = 13

// BaseEm is the reference em in physical pixels (12 logical px × UI scale) —
// the em FontSize 16 (basicTextHeightLogical) converts to. It does not follow
// SetUITextSizes. The editor multiplies it by its document scale to render
// body/code larger than chrome.
func BaseEm() float64 { return baseEmPx }

// UIEm is the default UI face's em in physical pixels: the em DrawUIText and
// MeasureUITextWidth rasterize, which SetUITextSizes binds to the active
// theme's Body role. Equal to BaseEm while no size is bound.
func UIEm() float64 { return uiEmPx }

// SetUITextSizes binds the default UI face to FontSize body and the small face
// (DrawUITextSmall, MeasureUITextWidthSmall, UITextHeightSmall) to FontSize
// small, both in FontSize units, and re-derives the UIText* metrics. A
// non-positive size unbinds that face, restoring the reference em (12 logical
// px for body, 11 for small) exactly. An unset TextAttr.FontSize resolves to
// the bound body size (EnsureAttrDefaults), so a run with no size reads as
// Body too.
//
// **invariant:** the default UI face is the active theme's Body role and the
// small face its Label role; theme.SetTheme is the only caller. FontSize
// semantics — emForHeight, BaseEm, basicTextHeightLogical, the mono face and
// its BasicText* metrics, and the scaled-text API (emForScale) — do not depend
// on it.
func SetUITextSizes(body, small int) {
	if body < 0 {
		body = 0
	}
	if small < 0 {
		small = 0
	}
	uiBodyFontSize, uiSmallFontSize = body, small
	deriveUIEms()
	recomputeMetrics()
}

// deriveUIEms re-derives uiEmPx / uiEmSmallPx from the bound sizes at the
// current UI scale (emForHeight carries the scale through baseEmPx).
func deriveUIEms() {
	uiEmPx = baseEmPx
	if uiBodyFontSize > 0 {
		uiEmPx = emForHeight(uiBodyFontSize)
	}
	uiEmSmallPx = baseEmSmallPx
	if uiSmallFontSize > 0 {
		uiEmSmallPx = emForHeight(uiSmallFontSize)
	}
}

// UIScale returns the current global UI scale — DeviceScaleFactor × user zoom.
// 1.0 means logical pixels map 1:1 to physical pixels.
func UIScale() float64 { return uiScale }

// SetUIScale sets the global UI scale and re-derives every font metric so text
// rasterizes at the new physical size; the sizes SetUITextSizes bound stay
// bound and their ems re-derive at the new scale. Non-positive f is ignored. Geometry
// tokens scale separately (themes rebuild reads UIScale); callers that change
// the scale at runtime must rebuild the active theme and relayout afterwards.
func SetUIScale(f float64) {
	if f <= 0 {
		return
	}
	uiScale = f
	baseEmPx = baseEmLogicalPx * f
	baseEmSmallPx = baseEmSmallLogicalPx * f
	deriveUIEms()
	recomputeMetrics()
}

// Metric vars derived once at init from the base faces. They keep the names
// the rest of the codebase already reads; the values now come from the
// GoTextFace engine (gotext_face.go) instead of x/image.
//
// BasicText* are the monospace (code) metrics, at the reference em; UIText*
// the proportional (sans) metrics of the default UI face (the bound Body role);
// UIText*Small the small face used for badges (the bound Label role).
var (
	BasicTextHeight   = 13
	BasicTextBaseline = 11
	BasicGlyphAdvance = 7

	UITextHeight        = 13
	UITextBaseline      = 11
	UITextHeightSmall   = 12
	UITextBaselineSmall = 10
)

func init() {
	// Capture the FontSize reference unit from the unscaled mono face before
	// any UI scaling is applied.
	refMono := gotextFace(FamilyMono, baseEmLogicalPx, WeightRegular, false)
	basicTextHeightLogical = faceTextHeight(refMono)
	recomputeMetrics()
}

// recomputeMetrics re-derives the exported text metric vars: the mono
// BasicText* from the reference em (baseEmPx), the sans UIText* from the bound
// default UI ems (uiEmPx / uiEmSmallPx). Called at init, on every SetUIScale
// and on every SetUITextSizes so layout code (which reads these as physical
// line heights / baselines / advances) tracks the active scale and theme.
func recomputeMetrics() {
	mono := gotextFace(FamilyMono, baseEmPx, WeightRegular, false)
	BasicTextHeight = faceTextHeight(mono)
	BasicTextBaseline = int(math.Round(faceAscent(mono)))
	if a := faceAdvanceWidth(mono, " "); a > 0 {
		BasicGlyphAdvance = a
	}

	sans := gotextFace(FamilySans, uiEmPx, WeightRegular, false)
	UITextHeight = faceTextHeight(sans)
	UITextBaseline = int(math.Round(faceAscent(sans)))

	small := gotextFace(FamilySans, uiEmSmallPx, WeightRegular, false)
	UITextHeightSmall = faceTextHeight(small)
	UITextBaselineSmall = int(math.Round(faceAscent(small)))
}

// emForScale maps a heading/variable scale (1.0 = body) to a pixel em size.
func emForScale(scale float64) float64 {
	if scale <= 0 {
		scale = 1
	}
	return baseEmPx * scale
}

// emForHeight maps a TextAttr.FontSize (expressed in basicTextHeightLogical
// units) to a physical pixel em size, so a caller setting FontSize gets the
// proportional em at the active UI scale. The denominator is the *logical*
// reference (never scaled): baseEmPx carries the scale, so emForHeight grows
// with UIScale without FontSize values needing to change.
func emForHeight(h int) float64 {
	if h <= 0 {
		return baseEmPx
	}
	return baseEmPx * float64(h) / float64(basicTextHeightLogical)
}

// MainGlyphAdvanceAtScale returns the monospace cell advance at the given
// scale. Used by the editor's fixed-cell caret math for code.
func MainGlyphAdvanceAtScale(scale float64) int {
	if scale <= 0 {
		scale = 1
	}
	if scale == 1 {
		return BasicGlyphAdvance
	}
	if a := faceAdvanceWidth(gotextFace(FamilyMono, emForScale(scale), WeightRegular, false), " "); a > 0 {
		return a
	}
	return BasicGlyphAdvance
}

// MainLineHeightAtScale / MainBaselineAtScale: monospace line height and
// baseline at scale.
func MainLineHeightAtScale(scale float64) int {
	if scale == 1 || scale <= 0 {
		return BasicTextHeight
	}
	return faceTextHeight(gotextFace(FamilyMono, emForScale(scale), WeightRegular, false))
}

func MainBaselineAtScale(scale float64) int {
	if scale == 1 || scale <= 0 {
		return BasicTextBaseline
	}
	return int(math.Round(faceAscent(gotextFace(FamilyMono, emForScale(scale), WeightRegular, false))))
}

// UILineHeightAtScale / UIBaselineAtScale: proportional (sans) line height
// and baseline at scale × the reference em. The editor's prose layout uses
// these. Scale 1 reads the cached UIText* metrics only while the default UI
// face sits at the reference em; once SetUITextSizes moves it, scale 1 still
// means the reference em, not the bound Body role.
func UILineHeightAtScale(scale float64) int {
	if (scale == 1 || scale <= 0) && uiEmPx == baseEmPx {
		return UITextHeight
	}
	return faceTextHeight(gotextFace(FamilySans, emForScale(scale), WeightRegular, false))
}

func UIBaselineAtScale(scale float64) int {
	if (scale == 1 || scale <= 0) && uiEmPx == baseEmPx {
		return UITextBaseline
	}
	return int(math.Round(faceAscent(gotextFace(FamilySans, emForScale(scale), WeightRegular, false))))
}

// UICapHeightSmall is the cap/digit height of the small sans face — for
// optically centring numeric glyphs (badge counts) that have no descender.
func UICapHeightSmall() int {
	return faceCapHeight(gotextFace(FamilySans, uiEmSmallPx, WeightRegular, false))
}
