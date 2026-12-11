package editors

import (
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

// testVariableFont returns the bundled variable font bytes both the CPU
// shaper and the resolver stub below can build weight-differentiated
// faces from.
func testVariableFont(t *testing.T) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "render", "fonts", "Geist-Variable.ttf"))
	if err != nil {
		t.Skipf("bundled variable font unavailable: %v", err)
	}
	return raw
}

type resolverCall struct {
	spec canvas.FaceSpec
}

// installWeightAwareResolver points render.CustomFaceResolver at real
// variable-font faces built per spec, recording every call. It is the
// shape hosts must implement so marked runs keep their emphasis in
// custom typefaces; before the fix the signature carried only
// (family, sizePx) and every run shaped at weight 400 upright.
func installWeightAwareResolver(t *testing.T, raw []byte) *[]resolverCall {
	t.Helper()
	src, err := canvas.ParseFaceSource(raw)
	if err != nil {
		t.Fatalf("parse font source: %v", err)
	}
	var calls []resolverCall
	prev := render.CustomFaceResolver
	render.CustomFaceResolver = func(spec canvas.FaceSpec) canvas.Face {
		calls = append(calls, resolverCall{spec})
		return src.Face(spec.SizePx, spec.Weight, spec.Italic)
	}
	t.Cleanup(func() { render.CustomFaceResolver = prev })
	return &calls
}

// TestCustomFont_BoldPaintsHeavier is the regression for marks vanishing
// in themed custom fonts: the same string through DrawRichStyledText in a
// resolver-provided typeface must put down measurably more ink bold than
// plain.
func TestCustomFont_BoldPaintsHeavier(t *testing.T) {
	raw := testVariableFont(t)
	calls := installWeightAwareResolver(t, raw)
	ink := func(bold bool) int {
		s := canvas.NewCPUSurface(400, 100)
		attr := render.TextAttr{
			Proportional: true, FontSize: render.BasicTextHeight,
			Bold: bold, FontFamily: "Geist",
		}
		render.DrawRichStyledText(s, "fledge widget", 10, 50,
			color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}, attr)
		img := s.Image()
		n := 0
		b := img.Bounds()
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				_, _, _, a := img.At(x, y).RGBA()
				if a > 0x8000 {
					n++
				}
			}
		}
		return n
	}
	plain, bold := ink(false), ink(true)
	if bold <= plain {
		t.Errorf("custom-font bold ink %d <= plain %d: weight not reaching the face", bold, plain)
	}
	for _, c := range *calls {
		if c.spec.Weight == 700 {
			return
		}
	}
	t.Error("resolver never received weight 700")
}

// TestCustomFont_ItalicPaintsSlanted is the slant half: an italic run in
// a resolver-provided typeface must resolve the italic cut, which shapes
// measurably different advances than the upright cut. Slant lives in the
// outlines, so this needs real italic bytes — an upright-only registry
// degrades to upright by design (see FaceRegistry.HasItalic).
func TestCustomFont_ItalicPaintsSlanted(t *testing.T) {
	upright, err := os.ReadFile(filepath.Join("..", "render", "fonts", "Geist-Variable.ttf"))
	if err != nil {
		t.Skipf("bundled upright font unavailable: %v", err)
	}
	slanted, err := os.ReadFile(filepath.Join("..", "render", "fonts", "Geist-Italic-Variable.ttf"))
	if err != nil {
		t.Skipf("bundled italic font unavailable: %v", err)
	}
	prev := render.CustomFaceResolver
	uprightSrc, err := canvas.ParseFaceSource(upright)
	if err != nil {
		t.Fatalf("parse upright source: %v", err)
	}
	slantedSrc, err := canvas.ParseFaceSource(slanted)
	if err != nil {
		t.Fatalf("parse italic source: %v", err)
	}
	render.CustomFaceResolver = func(spec canvas.FaceSpec) canvas.Face {
		if spec.Italic {
			return slantedSrc.Face(spec.SizePx, spec.Weight, spec.Italic)
		}
		return uprightSrc.Face(spec.SizePx, spec.Weight, spec.Italic)
	}
	t.Cleanup(func() { render.CustomFaceResolver = prev })
	ink := func(italic bool) (pixels, advance int) {
		s := canvas.NewCPUSurface(400, 100)
		attr := render.TextAttr{
			Proportional: true, FontSize: render.BasicTextHeight,
			Italic: italic, FontFamily: "Geist",
		}
		advance = render.DrawRichStyledText(s, "fledge widget", 10, 50,
			color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}, attr)
		img := s.Image()
		b := img.Bounds()
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				_, _, _, a := img.At(x, y).RGBA()
				if a > 0x8000 {
					pixels++
				}
			}
		}
		return pixels, advance
	}
	plainPixels, plainAdv := ink(false)
	italPixels, italAdv := ink(true)
	t.Logf("upright pixels=%d adv=%d slant pixels=%d adv=%d", plainPixels, plainAdv, italPixels, italAdv)
	if italAdv == plainAdv {
		t.Errorf("italic advances identically (%d): slant cut not selected", italAdv)
	}
}

// TestCustomFont_MeasureUsesRunFamily pins the caret-alignment half: a
// per-run custom family (font picker) must measure through the resolver
// like paint does, not through the role's bundled family.
func TestCustomFont_MeasureUsesRunFamily(t *testing.T) {
	raw := testVariableFont(t)
	calls := installWeightAwareResolver(t, raw)
	doc := NewDocNode()
	para := NewParagraphNode()
	para.AppendChild(NewTextRunNode("plain "))
	custom := NewTextRunNode("fancy")
	custom.SetAttr("fontFamily", "Geist")
	para.AppendChild(custom)
	doc.AppendChild(para)
	para.paragraphRuneWidths(&RenderCtx{Flavor: MarkdownFlavor{}, MaxW: 1000})
	for _, c := range *calls {
		if c.spec.Family == "Geist" {
			return
		}
	}
	t.Errorf("measurement never resolved the run's family (calls: %+v)", *calls)
}

// TestCustomFont_SynthesizedObliqueEndToEnd is the registry contract at
// the render level: a resolver with only upright bytes synthesizes slant
// for italic runs — pixels differ from upright while advances stay
// identical, so the caret never drifts from slanted glyphs.
func TestCustomFont_SynthesizedObliqueEndToEnd(t *testing.T) {
	raw := testVariableFont(t)
	src, err := canvas.ParseFaceSource(raw)
	if err != nil {
		t.Fatalf("parse font source: %v", err)
	}
	prev := render.CustomFaceResolver
	render.CustomFaceResolver = func(spec canvas.FaceSpec) canvas.Face {
		if spec.Italic {
			return src.ObliqueFace(spec.SizePx, spec.Weight)
		}
		return src.Face(spec.SizePx, spec.Weight, false)
	}
	t.Cleanup(func() { render.CustomFaceResolver = prev })
	paint := func(italic bool) (set map[[2]int]bool, advance int) {
		s := canvas.NewCPUSurface(400, 100)
		attr := render.TextAttr{
			Proportional: true, FontSize: render.BasicTextHeight,
			Italic: italic, FontFamily: "Geist",
		}
		advance = render.DrawRichStyledText(s, "fledge widget", 10, 50,
			color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}, attr)
		img := s.Image()
		b := img.Bounds()
		set = map[[2]int]bool{}
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				_, _, _, a := img.At(x, y).RGBA()
				if a > 0x8000 {
					set[[2]int{x, y}] = true
				}
			}
		}
		return set, advance
	}
	plainSet, plainAdv := paint(false)
	italSet, italAdv := paint(true)
	if plainAdv != italAdv {
		t.Errorf("synthesized advance %d != upright %d: shear must not move the pen", italAdv, plainAdv)
	}
	if len(plainSet) == 0 || len(italSet) == 0 {
		t.Fatalf("nothing painted (upright=%d oblique=%d)", len(plainSet), len(italSet))
	}
	same := len(plainSet) == len(italSet)
	if same {
		for p := range plainSet {
			if !italSet[p] {
				same = false
				break
			}
		}
	}
	if same {
		t.Error("synthesized pixels identical to upright: shear not reaching the raster")
	}
}
