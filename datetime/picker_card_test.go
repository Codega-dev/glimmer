package datetime

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// cardSentinel is the ground every card test paints onto: no token uses
// magenta, so a pixel left magenta is unpainted — outside the rounded card.
var cardSentinel = color.RGBA{R: 0xFF, G: 0x00, B: 0xFF, A: 0xFF}

// drawOnSentinel fills a w×h surface with the sentinel, draws pick over it
// and returns the pixels.
func drawOnSentinel(pick core.Widget, w, h int) *image.RGBA {
	surf := canvas.NewCPUSurface(w, h)
	surf.FillRect(image.Rect(0, 0, w, h), cardSentinel)
	pick.Draw(surf)
	return surf.Image()
}

// TestStaticPickersShareCard pins the card rule (Plan 929.2): every static
// picker — analog, digital and multi time, date-time and date — sits in one
// rounded card. The four extreme corners stay off the rounded shape (the
// sentinel ground shows through), the header takes the card's top corners
// (Primary just inside them and mid-height along the left edge), and the
// card's SurfaceLow reaches the bottom and left edges below the header.
func TestStaticPickersShareCard(t *testing.T) {
	useLightTheme(t)
	tok := theme.Active().Tokens
	v := time.Date(2026, time.May, 28, 9, 30, 0, 0, time.UTC)

	analog := NewTimePickerStatic("card-analog")
	analog.SetValue(v)
	digital := NewTimePickerStaticKind("card-digital", ClockDigital)
	digital.SetValue(v)
	multi := NewTimePickerStaticKind("card-multi", ClockDigitalMulti)
	multi.SetValue(v)
	dateTime := NewDateTimePickerStatic("card-datetime")
	dateTime.SetValue(v)
	date := NewDatePickerStatic("card-date")
	date.SetValue(v)

	inset := tok.Space(theme.InsetUnitSm)
	cases := []struct {
		name string
		pick core.Widget
	}{
		{"analog", analog},
		{"digital", digital},
		{"multi", multi},
		{"date-time", dateTime},
		{"date", date},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sz := tc.pick.Measure(render.Constraints{})
			tc.pick.Layout(render.Rect{W: sz.W, H: sz.H})
			img := drawOnSentinel(tc.pick, sz.W, sz.H)

			// The rounded card leaves the four extreme corners unpainted.
			for _, pt := range [][2]int{{0, 0}, {sz.W - 1, 0}, {0, sz.H - 1}, {sz.W - 1, sz.H - 1}} {
				if c := img.RGBAAt(pt[0], pt[1]); c != cardSentinel {
					t.Errorf("corner (%d, %d) = %v; want sentinel %v (outside the rounded card)",
						pt[0], pt[1], c, cardSentinel)
				}
			}
			// The header takes the top corners: Primary just inside the
			// top-left arc, and mid-height along the left edge.
			if c := img.RGBAAt(inset, 0); c != tok.Primary {
				t.Errorf("header pixel (%d, 0) = %v; want Primary %v", inset, c, tok.Primary)
			}
			if y := tok.PickerToolbarHeight / 2; img.RGBAAt(0, y) != tok.Primary {
				t.Errorf("header pixel (0, %d) = %v; want Primary %v", y, img.RGBAAt(0, y), tok.Primary)
			}
			// Below the header the card's SurfaceLow reaches the bottom and
			// left edges: clock bodies sit one inset inside, and the
			// calendar and the Plain date-time row let the card show.
			if c := img.RGBAAt(inset, sz.H-1); c != tok.SurfaceLow {
				t.Errorf("card pixel (%d, %d) = %v; want SurfaceLow %v", inset, sz.H-1, c, tok.SurfaceLow)
			}
			if c := img.RGBAAt(0, sz.H-12); c != tok.SurfaceLow {
				t.Errorf("card pixel (0, %d) = %v; want SurfaceLow %v", sz.H-12, c, tok.SurfaceLow)
			}
		})
	}
}

// TestStaticTimePickerBodyInset pins the clock-body inset: the analog clock
// sits one InsetUnitSm inside the card on every side. The shell's natural
// size carries the inset on all four sides, so the body's grant is the
// shell minus twice the inset, and the measured height is the toolbar plus
// the clock plus twice the inset.
func TestStaticTimePickerBodyInset(t *testing.T) {
	useLightTheme(t)
	tok := theme.Active().Tokens
	inset := tok.Space(theme.InsetUnitSm)
	p := NewTimePickerStatic("card-inset")
	p.SetValue(time.Date(2026, time.May, 28, 9, 30, 0, 0, time.UTC))
	sz := p.Measure(render.Constraints{})
	clockH := p.body.Measure(render.Constraints{}).H
	p.Layout(render.Rect{W: sz.W, H: sz.H})

	body := p.body.Bounds()
	if body.X != inset {
		t.Errorf("body X = %d; want %d (one inset from the card edge)", body.X, inset)
	}
	if body.Y != tok.PickerToolbarHeight+inset {
		t.Errorf("body Y = %d; want %d (toolbar height + one inset)", body.Y, tok.PickerToolbarHeight+inset)
	}
	if want := sz.W - 2*inset; body.W != want {
		t.Errorf("body W = %d; want %d (natural W - 2×inset)", body.W, want)
	}
	if want := tok.PickerToolbarHeight + clockH + 2*inset; sz.H != want {
		t.Errorf("measured H = %d; want %d (toolbar height + clock H + 2×inset)", sz.H, want)
	}
}

// TestStaticDateTimeSizeUnchanged pins that the date-time body's move from a
// Filled row to a Plain one keeps the picker's size: the body sits flush (no
// inset), so the measured height is the toolbar plus the body's Measure, and
// the row carries InsetUnitLg padding on every side — the same padding the
// Filled variant derived for it.
func TestStaticDateTimeSizeUnchanged(t *testing.T) {
	useLightTheme(t)
	tok := theme.Active().Tokens
	p := NewDateTimePickerStatic("card-dt-size")
	p.SetValue(time.Date(2026, time.May, 28, 14, 30, 0, 0, time.UTC))
	sz := p.Measure(render.Constraints{})
	bodyH := p.body.Measure(render.Constraints{}).H
	if want := tok.PickerToolbarHeight + bodyH; sz.H != want {
		t.Errorf("measured H = %d; want %d (toolbar height + body Measure H, body flush)", sz.H, want)
	}
	pad := tok.Space(theme.InsetUnitLg)
	rowPad := p.body.row.EffectivePadding()
	sides := []struct {
		name string
		got  int
	}{
		{"Left", rowPad.Left},
		{"Top", rowPad.Top},
		{"Right", rowPad.Right},
		{"Bottom", rowPad.Bottom},
	}
	for _, s := range sides {
		if s.got != pad {
			t.Errorf("body row %s padding = %d; want %d (InsetUnitLg)", s.name, s.got, pad)
		}
	}
}

// TestStaticDatePickerUnchanged pins that the static DatePicker keeps its
// look under the shell's card: it already read as one card through the
// Calendar's own surface, so the header still takes the top corners
// (Primary just inside them), the bottom band still reads SurfaceLow, and
// the four extreme corners stay off the rounded shape.
func TestStaticDatePickerUnchanged(t *testing.T) {
	useLightTheme(t)
	tok := theme.Active().Tokens
	p := NewDatePickerStatic("card-dp")
	p.SetValue(time.Date(2026, time.May, 28, 0, 0, 0, 0, time.UTC))
	sz := p.Measure(render.Constraints{})
	p.Layout(render.Rect{W: sz.W, H: sz.H})
	img := drawOnSentinel(p, sz.W, sz.H)

	for _, pt := range [][2]int{{0, 0}, {sz.W - 1, 0}, {0, sz.H - 1}, {sz.W - 1, sz.H - 1}} {
		if c := img.RGBAAt(pt[0], pt[1]); c != cardSentinel {
			t.Errorf("corner (%d, %d) = %v; want sentinel %v", pt[0], pt[1], c, cardSentinel)
		}
	}
	if c := img.RGBAAt(8, 0); c != tok.Primary {
		t.Errorf("header pixel (8, 0) = %v; want Primary %v", c, tok.Primary)
	}
	if c := img.RGBAAt(8, sz.H-1); c != tok.SurfaceLow {
		t.Errorf("card pixel (8, %d) = %v; want SurfaceLow %v", sz.H-1, c, tok.SurfaceLow)
	}
}
