package render

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
)

// Family is the bundled-typeface selector — canvas.Family, so render and the
// backends share one enum. Sans is the UI/body face (Geist), Mono the code face
// (Geist Mono), Serif the heading face (Roboto Serif, subset to Latin). Each
// ships upright + italic cuts, and weight is the variable `wght` axis, so a
// theme dials thickness per role rather than swapping files.
type Family = canvas.Family

const (
	FamilySans  = canvas.FamilySans
	FamilyMono  = canvas.FamilyMono
	FamilySerif = canvas.FamilySerif
)

// WeightRegular / WeightBold are the conventional axis stops; themes may
// pick any value in between (the axis is continuous).
const (
	WeightRegular = 400
	WeightBold    = 700
)

// gotextFace returns a canvas.Face for (family, pixel size, weight, italic).
// Since the Surface flip, render measures through canvas's pure-Go go-text
// engine regardless of which backend ultimately draws — the metrics are
// backend-independent (the GPU backend shapes with the same go-text version), so
// render itself no longer imports ebiten. Drawing bundled text goes through
// dst.NewFace / dst.DrawText, which picks the drawing backend's own face.
func gotextFace(fam Family, sizePx float64, weight int, italic bool) canvas.Face {
	return canvas.CPUFace(fam, sizePx, weight, italic)
}

// CustomFaceResolver resolves a custom FontFamily name to a sized canvas
// face. Set once at startup by the host application after its font
// registry is ready; never mutated after that. Nil means only the three
// bundled faces (Sans, Mono, Serif) are available. The returned Face must
// be drawable on the live backend — hosts build it with
// gpu.NewEbitenFaceBytes so custom-font runs render on the GPU (and fall
// back to the bundled family headlessly).
//
// The spec carries family, size, weight, and slant together: a resolver
// that drops the axes renders every marked run (bold/italic) in the base
// cut — the marks silently vanish for themed custom fonts. Registries
// answer italic from a real slanted cut when one is registered, else from
// an oblique-sheared upright face when ObliqueAllowed permits synthesis,
// else (gated families, unregistered families) nil so the caller falls
// back to the bundled face.
var CustomFaceResolver func(canvas.FaceSpec) canvas.Face

// faceForAttr returns the canvas.Face for attr. When attr.FontFamily is set and
// CustomFaceResolver is registered, the resolver is tried first — with the
// run's full spec, so marked runs keep their emphasis in custom
// typefaces; falls back to the bundled face when the resolver returns nil.
func faceForAttr(attr TextAttr) canvas.Face {
	fam := FamilyMono
	if attr.Proportional {
		fam = attr.Family
	}
	if attr.FontFamily != "" && CustomFaceResolver != nil {
		if f := CustomFaceResolver(canvas.FaceSpec{
			Family: attr.FontFamily,
			Fam:    fam,
			SizePx: attrEm(attr),
			Weight: weightForAttr(attr),
			Italic: attr.Italic,
		}); f != nil {
			return f
		}
	}
	return gotextFace(fam, attrEm(attr), weightForAttr(attr), attr.Italic)
}

// faceAscent is the face ascent as a float (callers that round it themselves).
func faceAscent(f canvas.Face) float64 { return float64(f.Ascent()) }

// faceTextHeight is the face line height in pixels.
func faceTextHeight(f canvas.Face) int { return f.Height() }

// faceAscentPx is the baseline-to-top distance in pixels.
func faceAscentPx(f canvas.Face) int { return f.Ascent() }

// faceCapHeight is the baseline-to-cap-top distance in pixels.
func faceCapHeight(f canvas.Face) int { return f.CapHeight() }

// faceAdvanceWidth is the pen advance of s in face f.
func faceAdvanceWidth(f canvas.Face, s string) int { return f.Advance(s) }

// faceCaretOffsets returns len([]rune(s))+1 cumulative pixel X offsets (see
// canvas.Face.CaretOffsets).
func faceCaretOffsets(f canvas.Face, s string) []int { return f.CaretOffsets(s) }

// DrawFontPreview draws s left-aligned and vertically centered in rect, using
// the named custom font (custom != "" → resolved via CustomFaceResolver) or the
// bundled family fam, ellipsized to fit. Falls back to the default UI face when
// no face is available (e.g. a custom font that hasn't finished loading), so a
// row still shows its name. Used by font pickers to render each option in its
// own typeface.
func DrawFontPreview(dst canvas.Surface, s string, rect Rect, col color.Color, fam Family, custom string, emPx float64) {
	if dst == nil || rect.W <= 0 || rect.H <= 0 {
		return
	}
	if emPx <= 0 {
		emPx = uiEmPx
	}
	var face canvas.Face
	if custom != "" {
		if CustomFaceResolver != nil {
			// Previews show the typeface, not its marks.
			face = CustomFaceResolver(canvas.FaceSpec{Family: custom, SizePx: emPx, Weight: WeightRegular})
		}
	} else {
		// Bundled: the drawing backend's own face, so the preview draws on either
		// surface.
		face = dst.NewFace(fam, emPx, WeightRegular, false)
	}
	if face == nil {
		y := rect.Y + (rect.H-UITextHeight)/2 + UITextBaseline
		DrawUIText(dst, FitTextWithEllipsis(s, rect.W), rect.X, y, col)
		return
	}
	baselineY := rect.Y + (rect.H-face.Height())/2 + face.Ascent()
	dst.DrawText(faceFitEllipsis(s, rect.W, face), face, image.Pt(rect.X, baselineY), col)
}

// faceFitEllipsis truncates s with a trailing ellipsis to fit maxW in face f.
func faceFitEllipsis(s string, maxW int, f canvas.Face) string {
	if maxW <= 0 {
		return ""
	}
	if f.Advance(s) <= maxW {
		return s
	}
	const ell = "…"
	ew := f.Advance(ell)
	if maxW < ew {
		return ""
	}
	r := []rune(s)
	lo, hi := 0, len(r)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if f.Advance(string(r[:mid]))+ew <= maxW {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return string(r[:SnapGrapheme(r, lo)]) + ell
}
