package inputs

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// The bar paints the same picture wherever it sits. Its fill and divider
// lines were painted at the bar's screen position inside its own layer, so
// anywhere but the window's corner they were shifted or lost.
func TestToolbar_PaintsItsFrameWhereItSits(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{
		SpacingBase:    4,
		Surface:        color.RGBA{R: 0xee, G: 0xe8, B: 0xf0, A: 0xff},
		OnSurface:      color.RGBA{A: 0xff},
		OutlineVariant: color.RGBA{R: 0x90, G: 0x90, B: 0x98, A: 0xff},
	}})
	t.Cleanup(func() { theme.SetTheme(prev) })

	paint := func(x, y int) (*image.RGBA, *Toolbar) {
		tb, _, _ := sectionBar()
		surf := canvas.NewCPUSurface(1200, 200)
		tb.Layout(render.Rect{X: x, Y: y, W: 1000, H: 48})
		tb.Draw(surf)
		return surf.Image(), tb
	}
	home, _ := paint(0, 0)
	moved, tb := paint(70, 90)
	for y := range 48 {
		for x := range 1000 {
			if a, b := home.RGBAAt(x, y), moved.RGBAAt(x+70, y+90); a != b {
				t.Fatalf("pixel %d,%d of the bar is %v at the corner but %v when moved", x, y, a, b)
			}
		}
	}
	lines := 0
	for _, ch := range tb.Children() {
		if _, ok := ch.(*Separator); !ok {
			continue
		}
		r := ch.Bounds()
		mid := r.Y + r.H/2
		if line, beside := moved.RGBAAt(r.X+r.W/2, mid), moved.RGBAAt(r.X, mid); line == beside {
			t.Errorf("divider %s paints no line (%v)", ch.ID(), line)
		}
		lines++
	}
	if lines != 2 {
		t.Errorf("the bar shows %d dividers, want 2", lines)
	}
}
