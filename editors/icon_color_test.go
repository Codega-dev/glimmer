package editors_test

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	. "github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// paintIcon draws the icon of src on the theme's surface.
func paintIcon(t *testing.T, src string) *image.RGBA {
	t.Helper()
	fl := MarkdownFlavor{}
	var emb *EmbedNode
	for _, leaf := range LeavesInOrder(fl.Parse(src)) {
		if e, ok := leaf.(*EmbedNode); ok {
			emb = e
		}
	}
	if emb == nil {
		t.Fatalf("%q holds no icon", src)
	}
	s := canvas.NewCPUSurface(64, 64)
	s.FillRect(image.Rect(0, 0, 64, 64), theme.Active().Tokens.Surface)
	emb.Renderer.Paint(s, render.Point{X: 8, Y: 8})
	return s.Image()
}

// drawnIn reports whether img is the icon in plain (drawn in ink) redrawn in
// tone: each pixel is the page blended with the colour by the same coverage.
func drawnIn(img, plain *image.RGBA, page, ink, tone color.RGBA) bool {
	blend := func(a, b uint8, w float64) float64 { return float64(a)*(1-w) + float64(b)*w }
	inked := false
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			p, g := plain.RGBAAt(x, y), img.RGBAAt(x, y)
			// Coverage from the channel where ink and page differ most.
			w := 0.0
			for _, ch := range [][3]uint8{{p.R, page.R, ink.R}, {p.G, page.G, ink.G}, {p.B, page.B, ink.B}} {
				if d := float64(ch[2]) - float64(ch[1]); d > 40 || d < -40 {
					w = (float64(ch[0]) - float64(ch[1])) / d
					break
				}
			}
			want := [3]float64{blend(page.R, tone.R, w), blend(page.G, tone.G, w), blend(page.B, tone.B, w)}
			for i, v := range [3]uint8{g.R, g.G, g.B} {
				if d := float64(v) - want[i]; d > 3 || d < -3 {
					return false
				}
			}
			inked = inked || w > 0.2
		}
	}
	return inked
}

func TestIconColor(t *testing.T) {
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	for name, th := range map[string]*theme.Theme{"light": themes.Light(), "dark": themes.Dark()} {
		theme.SetTheme(th)
		tok := th.Tokens
		page, text := tok.Surface, tok.OnSurface
		plain := paintIcon(t, "![Notes](icon:notes)")
		if !drawnIn(plain, plain, page, text, text) {
			t.Fatalf("%s: the plain icon draws nothing in the text colour", name)
		}

		want := map[string]color.RGBA{
			"primary": tok.Primary, "info": tok.Info, "success": tok.Success,
			"warning": tok.Warning, "error": tok.Error,
		}
		for i, n := range theme.CategoricalNames {
			want[strings.ToLower(n)] = th.CategoricalTone(i).Strong
		}
		for colour, tone := range want {
			src := "![Notes](icon:notes?color=" + colour + ")"
			img := paintIcon(t, src)
			drawn := tone
			if render.ContrastRatio(tone, page) < render.MarkContrastMin {
				// Too faint to read: moved toward the text colour, no further than needed.
				drawn = render.TowardContrast(tone, text, render.MarkContrastMin, page)
			}
			if !drawnIn(img, plain, page, text, drawn) {
				t.Errorf("%s %s: not drawn in the theme's tone %v", name, colour, drawn)
			}
			if drawn != tone && render.ContrastRatio(drawn, page) < render.MarkContrastMin {
				t.Errorf("%s %s: %v is not readable on the page", name, colour, drawn)
			}
			if drawnIn(img, plain, page, text, text) {
				t.Errorf("%s %s: drawn in the text colour", name, colour)
			}
			up := paintIcon(t, "![Notes](icon:notes?color="+strings.ToUpper(colour)+")")
			if !drawnIn(up, plain, page, text, drawn) {
				t.Errorf("%s %s: upper case is not the same colour", name, colour)
			}
		}

		// A value of its own: as it is where it reads, else moved toward the text colour.
		for hex, own := range map[string]color.RGBA{"b3261e": {R: 0xb3, G: 0x26, B: 0x1e, A: 255}, "F4F4A0": {R: 0xf4, G: 0xf4, B: 0xa0, A: 255}, "101010": {R: 16, G: 16, B: 16, A: 255}} {
			drawn := render.TowardContrast(own, text, render.MarkContrastMin, page)
			if render.ContrastRatio(drawn, page) < render.MarkContrastMin {
				t.Errorf("%s %s: %v is not readable on the page", name, hex, drawn)
			}
			if img := paintIcon(t, "![Notes](icon:notes?color="+hex+")"); !drawnIn(img, plain, page, text, drawn) {
				t.Errorf("%s %s: not drawn in %v", name, hex, drawn)
			}
		}

		for _, bad := range []string{"nonsense", "#ff0000", "f00", "ff000080", "rgb(255,0,0)", ""} {
			if img := paintIcon(t, "![Notes](icon:notes?color="+bad+")"); !drawnIn(img, plain, page, text, text) {
				t.Errorf("%s: colour %q is not drawn in the text colour", name, bad)
			}
		}
	}

	fl := MarkdownFlavor{}
	for _, src := range []string{
		"![Notes](icon:notes?color=info)",
		"A ![Notes](icon:notes?color=teal) and ![Bell](icon:bell) in a line",
		"![Notes](icon:notes?color=nonsense)",
		"![Notes](icon:notes?color=b3261e&inverse)",
	} {
		if got := fl.Serialize(fl.Parse(src)); got != src {
			t.Errorf("round trip changed %q into %q", src, got)
		}
	}
}

// TestIconInverse checks that an inverse icon is a box of its colour with the glyph in
// whichever of the page's two colours reads better on it.
func TestIconInverse(t *testing.T) {
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	for name, th := range map[string]*theme.Theme{"light": themes.Light(), "dark": themes.Dark()} {
		theme.SetTheme(th)
		tok := th.Tokens
		for query, fill := range map[string]color.RGBA{
			"inverse":              tok.OnSurface,
			"color=nope&inverse":   tok.OnSurface,
			"color=b3261e&inverse": render.TowardContrast(color.RGBA{R: 0xb3, G: 0x26, B: 0x1e, A: 255}, tok.OnSurface, render.MarkContrastMin, tok.Surface),
			// CommonMark reads the reference as "&".
			"color=nope&amp;inverse": tok.OnSurface,
		} {
			img := paintIcon(t, "![Notes](icon:notes?"+query+")")
			ink := render.BestInk(fill, tok.Surface, tok.OnSurface)
			filled, inked := 0, 0
			for y := 0; y < 64; y++ {
				for x := 0; x < 64; x++ {
					switch c := img.RGBAAt(x, y); {
					case c == fill:
						filled++
					case x > 11 && x < 21 && y > 11 && y < 21 && render.ContrastRatio(c, ink) < render.ContrastRatio(c, fill):
						inked++ // well inside the box: the glyph's strokes, thinner than a pixel
					}
				}
			}
			if filled < 60 || inked < 5 {
				t.Errorf("%s %s: %d pixels of the box, %d of the glyph", name, query, filled, inked)
			}
			if render.ContrastRatio(ink, fill) < render.MarkContrastMin {
				t.Errorf("%s %s: the glyph does not read on its box", name, query)
			}
		}
	}
}
