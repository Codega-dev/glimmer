package book

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"time"

	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Brand is whose document a book is. Every field is optional, and what is
// empty leaves no trace: no placeholder, no empty line.
type Brand struct {
	// Name stands at the head of the cover when there is no Logo. A Logo
	// replaces it, since a logo says the name already.
	Name string
	// LegalName is who the legal line at the foot of the cover names, in full:
	// "Harbour Ferry Company Ltd". See Words.Legal and Book.Year.
	LegalName string
	// Website is printed at the foot of the cover as it is written.
	Website string
	// Confidential is the line that says who may read the document. It is
	// printed whole, on as many lines as it takes, in the footer of every
	// sheet and at the foot of the cover.
	Confidential string
	// Logo is the picture at the head of the cover. Give one with a transparent
	// ground, in colours made for Cover: the light form for a dark cover. One
	// that would not show on Cover is set on a plate in the colour of the sheet.
	// It is up to 48 logical pixels high and 240 wide, keeps its proportions,
	// and is never drawn larger than its own pixels: at themes.PrintScale give
	// it at least 150 pixels of height.
	Logo image.Image
	// Mark is the small picture beside the title in the running header, drawn
	// as high as the text. It stands on the white sheet, so give the dark form,
	// with a transparent ground and at least 50 pixels of height.
	Mark image.Image
	// Cover is the ground of the cover. The zero colour takes the theme's
	// Primary. Any colour works: the text on it is made light or dark to read.
	Cover color.RGBA
	// Accent colours what the book adds to the text: section numbers, and the
	// labels and page numbers on the cover. It is lightened or darkened where
	// it would not read. The zero colour takes the ink on the cover, and the
	// theme's Primary inside.
	Accent color.RGBA
}

// legalLine is the line at the foot of the cover, empty without a LegalName.
func (b Book) legalLine() string {
	if strings.TrimSpace(b.Brand.LegalName) == "" {
		return ""
	}
	line := fmt.Sprintf(b.Words.Legal, b.year(), b.Brand.LegalName)
	return strings.Join(strings.Fields(line), " ") // no year leaves a gap
}

// year is the year of the legal line: Year, or that of the first fact that is
// a date.
func (b Book) year() string {
	if b.Year != "" {
		return b.Year
	}
	for _, f := range b.Facts {
		if t, err := time.Parse(time.DateOnly, strings.TrimSpace(f.Value)); err == nil {
			return t.Format("2006")
		}
	}
	return ""
}

// inks are the colours of text and lines on one ground.
//
// **invariant:** ink, quiet and accent hold render.TextContrastMin on ground.
type inks struct {
	ground, ink, quiet, accent, hair color.RGBA
}

// Shares of the ground mixed into the cover's ink for secondary text and for
// lines.
const (
	quietShare = 0.22
	hairShare  = 0.65
)

// coverInks are the colours of the cover, whatever its ground.
func (b Book) coverInks() inks {
	tk := theme.Active().Tokens
	in := inks{ground: tk.Primary}
	if b.Brand.Cover.A != 0 {
		in.ground = b.Brand.Cover
	}
	in.ground = render.Opaque(in.ground)
	// Black or white reads on every ground; the theme's own lightest or darkest
	// tone moves toward it only as far as it must.
	white, black := render.HSLToRGB(0, 0, 1, 0xff), render.HSLToRGB(0, 0, 0, 0xff)
	light, dark := tk.SurfaceDim, tk.OnSurface
	if render.RelLuminance(light) < render.RelLuminance(dark) {
		light, dark = dark, light
	}
	end, start := render.BestInk(in.ground, white, black), dark
	if end == white {
		start = light
	}
	in.ink = render.TowardContrast(start, end, render.TextContrastMin, in.ground)
	in.quiet = render.TowardContrast(render.MixRGB(in.ink, in.ground, quietShare), in.ink, render.TextContrastMin, in.ground)
	in.hair = render.MixRGB(in.ink, in.ground, hairShare)
	in.accent = in.ink
	if b.Brand.Accent.A != 0 {
		in.accent = render.TowardContrast(render.Opaque(b.Brand.Accent), in.ink, render.TextContrastMin, in.ground)
	}
	return in
}

// sheetInks are the colours of the sheets inside.
func (b Book) sheetInks() inks {
	tk := theme.Active().Tokens
	in := inks{ground: tk.SurfaceDim, ink: tk.OnSurface, quiet: tk.OnSurfaceVariant, accent: tk.Primary, hair: tk.OutlineVariant}
	if b.Brand.Accent.A != 0 {
		in.accent = render.EnsureContrast(render.Opaque(b.Brand.Accent), in.ground, render.TextContrastMin)
	}
	return in
}

// picture is img as a widget no larger than maxW by maxH, nor than its own
// pixels; nil for a picture with no area.
func picture(id string, img image.Image, maxW, maxH int) (w *inputs.Image, size render.Size) {
	if img == nil || img.Bounds().Empty() {
		return nil, render.Size{}
	}
	pw, ph := float64(img.Bounds().Dx()), float64(img.Bounds().Dy())
	k := min(1, float64(maxW)/pw, float64(maxH)/ph)
	return inputs.NewImage(id, img), render.Size{W: max(1, int(math.Round(pw*k))), H: max(1, int(math.Round(ph*k)))}
}

// lostShare is how much of what a picture shows is lost on ground: the share
// of its solid pixels too close to it to make out.
func lostShare(img image.Image, ground color.RGBA) float64 {
	const samples, solid = 160, 0x80
	r := img.Bounds()
	shown, lost := 0, 0
	for y := r.Min.Y; y < r.Max.Y; y += max(1, r.Dy()/samples) {
		for x := r.Min.X; x < r.Max.X; x += max(1, r.Dx()/samples) {
			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			if c.A < solid {
				continue
			}
			shown++
			if render.ContrastRatio(color.RGBA{R: c.R, G: c.G, B: c.B, A: 0xff}, ground) < render.MarkContrastMin {
				lost++
			}
		}
	}
	return float64(lost) / float64(max(1, shown))
}

// needsPlate reports whether a logo loses a part of itself on the cover and
// less of it on the sheet's colour.
func needsPlate(logo image.Image, ground, sheet color.RGBA) bool {
	const part = 0.1
	lost := lostShare(logo, ground)
	return lost > part && lostShare(logo, sheet) < lost
}
