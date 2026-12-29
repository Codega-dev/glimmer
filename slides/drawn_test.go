package slides

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/slidescript"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

var red = color.RGBA{R: 0xd0, G: 0x20, B: 0x20, A: 0xff}

// harbour stands in for the pictures of a deck: quarters of flat colour.
func harbour(url string) image.Image {
	if strings.Contains(url, "missing") {
		return nil
	}
	w, h := 1600, 900
	if strings.Contains(url, "small") {
		w, h = 320, 180
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	quarter := [4]color.RGBA{{0x9c, 0xc4, 0xe4, 0xff}, {0xe4, 0xc4, 0x9c, 0xff}, {0x9c, 0xe4, 0xb0, 0xff}, red}
	for y := range h {
		for x := range w {
			img.SetRGBA(x, y, quarter[2*(2*y/h)+2*x/w])
		}
	}
	return img
}

func flavor() editors.MarkdownFlavor { return editors.MarkdownFlavor{OnLoadImage: harbour} }

func useTheme(t *testing.T, th *theme.Theme) {
	t.Helper()
	was := theme.Active()
	theme.SetTheme(th)
	t.Cleanup(func() { theme.SetTheme(was) })
}

// slideOf is the first slide of a deck whose text follows an empty config.
func slideOf(t *testing.T, src string) slidescript.Slide {
	t.Helper()
	deck, err := slidescript.Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	if len(deck.Slides) == 0 {
		t.Fatalf("no slide in %q", src)
	}
	return deck.Slides[0]
}

func paint(d *Drawn, w int, o PaintOptions) *image.RGBA {
	s := canvas.NewCPUSurface(w, w*9/16)
	d.Paint(s, render.Rect{W: w, H: w * 9 / 16}, o)
	return s.Image()
}

// shows is the colour at a place given in percent of the slide.
func shows(img *image.RGBA, x, y float64) color.RGBA {
	return img.RGBAAt(int(x/100*float64(img.Rect.Dx())), int(y/100*float64(img.Rect.Dy())))
}

const head = "---\ntitle: Harbour tour\n---\n\n"

func TestPaintSampleDeck(t *testing.T) {
	dir := os.Getenv("SLIDES_OUT")
	if dir == "" {
		t.Skip("set SLIDES_OUT to a folder for pictures of testdata/tour.ss")
	}
	useTheme(t, themes.Light())
	src, err := os.ReadFile(cmpOr(os.Getenv("SLIDES_DECK"), "testdata/tour.ss"))
	if err != nil {
		t.Fatal(err)
	}
	deck, err := slidescript.Parse(string(src))
	if err != nil {
		t.Fatal(err)
	}
	for i, s := range deck.Slides {
		f, err := os.Create(filepath.Join(dir, "slide"+string(rune('a'+i))+".png"))
		if err != nil {
			t.Fatal(err)
		}
		d := Layout(s, flavor())
		t.Logf("slide %d: fit %.3f clipped %v", i+1, d.Fit(), d.Clipped())
		_ = png.Encode(f, paint(d, 1280, PaintOptions{Step: AllSteps}))
		f.Close()
	}
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// A slide is laid out the same whatever the window's scale and theme are.
func TestLayoutDoesNotFollowTheWindow(t *testing.T) {
	src := head + "# A heading that is long enough to wrap onto a second line of the slide\n\nSome text, " +
		strings.Repeat("and more of it, ", 30) + "\n\n- one\n- two\n"
	heights := map[string]int{}
	for _, scale := range []float64{1, 1.5, 2} {
		for name, build := range map[string]func() *theme.Theme{"light": themes.Light, "dark": themes.Dark} {
			was := render.UIScale()
			render.SetUIScale(scale)
			useTheme(t, build())
			d := Layout(slideOf(t, src), flavor())
			heights[name] = d.flow[0].text.Size().H
			if img := paint(d, 640, PaintOptions{}); shows(img, 1, 1) != (color.RGBA{0xff, 0xff, 0xff, 0xff}) {
				t.Errorf("%s: the slide's ground is %v", name, shows(img, 1, 1))
			}
			if theme.Active().Tokens.SpacingBase == 0 || render.UIScale() != scale {
				t.Error("drawing changed the window's scale")
			}
			render.SetUIScale(was)
		}
		if heights["light"] != heights["dark"] {
			t.Errorf("light and dark differ: %v", heights)
		}
		if first, ok := heights["first"]; ok && first != heights["light"] {
			t.Errorf("scale %v: height %d, want %d", scale, heights["light"], first)
		}
		heights["first"] = heights["light"]
	}
}

func TestTextShrinksToFit(t *testing.T) {
	useTheme(t, themes.Light())
	line := strings.Repeat("Boats leave at noon from the north pier. ", 4) + "\n\n"
	few := Layout(slideOf(t, head+strings.Repeat(line, 3)), flavor())
	many := Layout(slideOf(t, head+strings.Repeat(line, 12)), flavor())
	flood := Layout(slideOf(t, head+strings.Repeat(line, 90)), flavor())
	if few.Fit() != 1 || few.Clipped() {
		t.Errorf("a short slide: fit %v, clipped %v", few.Fit(), few.Clipped())
	}
	if f := many.Fit(); f >= 1 || f <= minFit || many.Clipped() {
		t.Errorf("a full slide: fit %v, clipped %v", f, many.Clipped())
	}
	if flood.Fit() != minFit || !flood.Clipped() {
		t.Errorf("a flooded slide: fit %v, clipped %v", flood.Fit(), flood.Clipped())
	}
}

// Adding text shrinks the words, not the picture among them.
func TestPicturesKeepTheirSizeWhenTextShrinks(t *testing.T) {
	useTheme(t, themes.Light())
	of := func(words int) float64 {
		d := Layout(slideOf(t, head+"![pier](small.png)\n\n"+strings.Repeat("Boats leave at noon. ", words)), flavor())
		w := 0.0
		img := paint(d, 1280, PaintOptions{})
		for x := range 1280 {
			if img.RGBAAt(x, int(d.look.style.Padding*d.Fit())+5) != (color.RGBA{0xff, 0xff, 0xff, 0xff}) {
				w++
			}
		}
		return w
	}
	few, many := of(5), of(600)
	if math.Abs(few-320) > 2 || math.Abs(many-320) > 2 {
		t.Errorf("the picture is %v wide beside little text and %v beside much, want 320", few, many)
	}
}

func TestVerticalPlace(t *testing.T) {
	useTheme(t, themes.Light())
	y := map[string]float64{}
	for _, v := range []string{"top", "middle", "center", "bottom"} {
		d := Layout(slideOf(t, head+"---\nvalign: "+v+"\n---\n\n# Hello\n"), flavor())
		y[v] = d.flow[0].y
	}
	if !(y["top"] == themedStyle(theme.Active()).Padding && y["top"] < y["middle"] && y["middle"] == y["center"] && y["middle"] < y["bottom"]) {
		t.Errorf("places: %v", y)
	}
}

// inkSpan is the first and last column of the slide with ink on it, in percent.
func inkSpan(img *image.RGBA) (first, last float64) {
	first, last = 100, 0
	for x := range img.Rect.Dx() {
		for y := range img.Rect.Dy() {
			if img.RGBAAt(x, y).G < 0x80 {
				at := 100 * float64(x) / float64(img.Rect.Dx())
				first, last = math.Min(first, at), math.Max(last, at)
				break
			}
		}
	}
	return first, last
}

func TestHorizontalAlign(t *testing.T) {
	useTheme(t, themes.Light())
	for align, want := range map[string]func(a, b float64) bool{
		"left":   func(a, b float64) bool { return a < 4 && b < 50 },
		"center": func(a, b float64) bool { return math.Abs(a+b-100) < 1 },
		"right":  func(a, b float64) bool { return a > 50 && b > 96 },
	} {
		for _, text := range []string{"# Harbour\n", "Boats at noon\n"} {
			a, b := inkSpan(paint(Layout(slideOf(t, head+"---\nalign: "+align+"\n---\n\n"+text), flavor()), 1280, PaintOptions{}))
			if !want(a, b) {
				t.Errorf("%s: %q spans %.1f%% to %.1f%%", align, text, a, b)
			}
		}
	}
}

func TestBackgrounds(t *testing.T) {
	useTheme(t, themes.Dark())
	for bg, want := range map[string]color.RGBA{
		"'#d02020'": red, "rgb(208, 32, 32)": red, "pier.png": {0x9c, 0xc4, 0xe4, 0xff}, "white": {0xff, 0xff, 0xff, 0xff},
		"missing.png": {0xff, 0xff, 0xff, 0xff},
	} {
		img := paint(Layout(slideOf(t, head+"---\nbackground: "+bg+"\n---\n\nx\n"), flavor()), 320, PaintOptions{})
		if got := shows(img, 10, 10); got != want {
			t.Errorf("%s: %v, want %v", bg, got, want)
		}
	}
	// A crop to the lower right quarter fills the slide with it.
	img := paint(Layout(slideOf(t, head+"---\nbackground: pier.png\ncrop: left=50% top=50%\n---\n\nx\n"), flavor()), 320, PaintOptions{})
	if a, b := shows(img, 3, 3), shows(img, 97, 97); a != red || b != red {
		t.Errorf("cropped: %v and %v, want the red quarter", a, b)
	}
}

func TestCalloutsAppearStepByStep(t *testing.T) {
	useTheme(t, themes.Light())
	d := Layout(slideOf(t, head+"Text\n\n:::node x=50% y=50% width=20%\n![x](small.png)\n:::\n\n"+
		":::node x=80% y=10% step=2\n![x](small.png)\n:::\n"), flavor())
	at := func(o PaintOptions) (always, second bool) {
		img := paint(d, 640, o)
		return shows(img, 52, 52) == (color.RGBA{0x9c, 0xc4, 0xe4, 0xff}), shows(img, 82, 12) == (color.RGBA{0x9c, 0xc4, 0xe4, 0xff})
	}
	for step, want := range map[int]bool{0: false, 1: false, 2: true, AllSteps: true} {
		if always, second := at(PaintOptions{Step: step}); !always || second != want {
			t.Errorf("step %d: first %v, second %v", step, always, second)
		}
	}
	if _, second := at(PaintOptions{Step: 2, Reveal: 0.4}); second {
		t.Error("a callout coming in is already opaque")
	}
	if shows(paint(d, 640, PaintOptions{Step: 2, Reveal: 0.4}), 82, 12) == (color.RGBA{0xff, 0xff, 0xff, 0xff}) {
		t.Error("a callout coming in is not there at all")
	}
}

// width=20% holds a picture of 25% to the callout's width.
func TestCalloutWidthLimitsItsPicture(t *testing.T) {
	useTheme(t, themes.Light())
	d := Layout(slideOf(t, head+":::node x=10% y=10% width=20%\n![x](small.png)\n:::\n"), flavor())
	if c := d.callouts[0]; c.w != CanvasW*0.2 || math.Abs(c.h-144) > 1 {
		t.Errorf("callout is %v × %v", c.w, c.h)
	}
}

func TestTurnedCallout(t *testing.T) {
	useTheme(t, themes.Light())
	d := Layout(slideOf(t, head+":::node x=30% y=30% width=320px rotate=90deg\n![x](small.png)\n:::\n"), flavor())
	img := paint(d, 1280, PaintOptions{})
	// 320 × 180 at (384, 216) turned a quarter clockwise about (544, 306): its
	// lower left (green) quarter is now upper left.
	if got := img.RGBAAt(544-45, 306-80); got != (color.RGBA{0x9c, 0xe4, 0xb0, 0xff}) {
		t.Errorf("upper left is %v", got)
	}
	if got := img.RGBAAt(544-120, 306); got != (color.RGBA{0xff, 0xff, 0xff, 0xff}) {
		t.Errorf("beside the turned box is %v", got)
	}
}

func TestSpotlightDimsTheRest(t *testing.T) {
	useTheme(t, themes.Light())
	for shape, corner := range map[string]bool{"rect": true, "circle": false} {
		img := paint(Layout(slideOf(t, head+"---\nbackground: white\n---\n\n:::spotlight x=40% y=40% w=20% h=20% shape="+shape+"\n:::\n"), flavor()), 640, PaintOptions{})
		if shows(img, 50, 50).R != 0xff || shows(img, 10, 10).R > 0x70 {
			t.Errorf("%s: inside %v, outside %v", shape, shows(img, 50, 50), shows(img, 10, 10))
		}
		if lit := shows(img, 41, 41).R == 0xff; lit != corner {
			t.Errorf("%s: the corner of the box is lit: %v", shape, lit)
		}
	}
}

// A region at the middle of the picture, twice enlarged, shows the picture
// about its own middle, and moves with a crop.
func TestRegionEnlargesThePicture(t *testing.T) {
	useTheme(t, themes.Light())
	d := Layout(slideOf(t, head+"---\nbackground: pier.png\n---\n\n:::region x=52% y=52% w=20% h=20% grow=2\n:::\n"), flavor())
	img := paint(d, 640, PaintOptions{})
	if got := shows(img, 62, 62); got != red {
		t.Errorf("middle of the region: %v", got)
	}
	// 53% is inside the red quarter, 9 from the middle: at twice the size it
	// shows what is at 57.5%, still red; enlarging about the wrong point would
	// bring in another quarter.
	if got := shows(img, 53, 53); got != red {
		t.Errorf("corner of the region: %v", got)
	}
	if got := shows(img, 5, 5); got == red {
		t.Error("the region is not where it was put")
	}
}

func TestLength(t *testing.T) {
	for in, want := range map[string]float64{"20%": 256, "150px": 150, "150": 150, " 5 % ": 64} {
		if got, ok := length(in, CanvasW); !ok || math.Abs(got-want) > 1e-9 {
			t.Errorf("length(%q) = %v, %v", in, got, ok)
		}
	}
	for _, in := range []string{"", "auto", "2em", "NaN", "Inf%"} {
		if _, ok := length(in, CanvasW); ok {
			t.Errorf("length(%q) is taken", in)
		}
	}
	for in, want := range map[string]float64{"90deg": math.Pi / 2, "-15": -math.Pi / 12, "0.25turn": math.Pi / 2, "100grad": math.Pi / 2, "1rad": 1, "x": 0} {
		if got := angleOf(in); math.Abs(got-want) > 1e-9 {
			t.Errorf("angleOf(%q) = %v, want %v", in, got, want)
		}
	}
}
