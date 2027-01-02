package slides

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

const twoColumns = head + "# Harbour\n\nBoats at noon.\n\n||\n\nLeft\n\n||\n\nRight\n"

// ground is the colour of an empty corner of the show's first slide, and darkest the
// red of its darkest pixel.
func ground(t *testing.T, s *Show) (corner color.RGBA, darkest uint8) {
	t.Helper()
	img := paint(s.Slide(0), 640, PaintOptions{})
	darkest = 0xff
	for i := 0; i < len(img.Pix); i += 4 {
		darkest = min(darkest, img.Pix[i])
	}
	return img.RGBAAt(2, 2), darkest
}

// Slides are ink on white in a dark window, unless the host says otherwise.
func TestGround(t *testing.T) {
	white := color.RGBA{0xff, 0xff, 0xff, 0xff}
	s := NewShow(flavor())
	s.SetSource(twoColumns)
	for name, th := range map[string]*theme.Theme{"light": themes.Light(), "dark": themes.Dark()} {
		useTheme(t, th)
		s.SetGround(GroundPaper)
		if c, dark := ground(t, s); c != white || dark > 0x60 {
			t.Errorf("%s: on paper the slide is %v with ink down to %x", name, c, dark)
		}
		paper := s.Slide(0)
		told := 0
		cancel := s.Subscribe(func() { told++ })
		s.SetGround(GroundWindow)
		cancel()
		if c, _ := ground(t, s); c != th.Tokens.Surface || told != 1 {
			t.Errorf("%s: on the window's ground the slide is %v, want %v; %d notices", name, c, th.Tokens.Surface, told)
		}
		for i, p := range s.Slide(0).flow {
			if q := paper.flow[i]; p.x != q.x || p.y != q.y || p.text.Size() != q.text.Size() {
				t.Errorf("%s: text %d is %v at %v, %v, on paper %v at %v, %v", name, i, p.text.Size(), p.x, p.y, q.text.Size(), q.x, q.y)
			}
		}
	}
}

// A theme sets the type and the space of slides; what it leaves is the default.
func TestThemeStylesSlides(t *testing.T) {
	useTheme(t, themes.Light())
	plain := Layout(slideOf(t, twoColumns), flavor())

	th := themes.Light()
	th.Slides.Padding = 100
	th.Slides.ColumnGap = 200
	th.Slides.TextStyles[theme.EditorTextStyleH1] = theme.TextStyle{Rem: 4, Color: red}
	useTheme(t, th)
	d := Layout(slideOf(t, twoColumns), flavor())
	if d.flow[0].x != 100 || d.flow[0].y != 100 {
		t.Errorf("the text starts at %v, %v, want 100, 100", d.flow[0].x, d.flow[0].y)
	}
	if got := d.flow[2].x - d.flow[1].x; got != (CanvasW-200-200)/2+200 {
		t.Errorf("the columns are %v apart", got)
	}
	if d.flow[0].text.Size().H <= plain.flow[0].text.Size().H*5/4 {
		t.Error("the heading is no larger")
	}
	if d.flow[1].text.Size() != plain.flow[1].text.Size() {
		t.Error("text the theme says nothing about changed")
	}
	found := false
	img := paint(d, CanvasW, PaintOptions{})
	for i := 0; i < len(img.Pix) && !found; i += 4 {
		found = img.Pix[i] == red.R && img.Pix[i+1] == red.G && img.Pix[i+2] == red.B
	}
	if !found {
		t.Error("the heading is not in the theme's colour")
	}
}
