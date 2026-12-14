package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// gutterTheme installs a base-4 light-ground theme with a visible primary so
// the scrollbar pixels the gutter tests scan differ from their backdrop.
func gutterTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{
		SpacingBase: 4,
		Primary:     color.RGBA{R: 0x20, G: 0x40, B: 0xc0, A: 0xff},
	}})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

var gutterBackdrop = color.RGBA{R: 0xf5, G: 0xf5, B: 0xf5, A: 0xff}

// TestDropdownRowsClearScrollbar: an overflowing dropdown paper lays its rows
// out ScrollbarGutter(dropdownScrollbarW()) (8px at base 4) narrower than the
// paper, so the rows end at r.X+192 at W 200 and the bar spans r.X+196..200
// with a clear tight gap between them.
func TestDropdownRowsClearScrollbar(t *testing.T) {
	gutterTheme(t)
	r := render.Rect{X: 0, Y: 0, W: 200, H: 100}
	d := newDropdownList("dl")
	setRowsFor(d.list, 100)
	d.Layout(r)
	if d.contentHeight() <= r.H {
		t.Fatalf("setup: 100 rows must overflow a %dpx body", r.H)
	}
	gutter := theme.Active().Tokens.ScrollbarGutter(dropdownScrollbarW())
	if gutter != 8 {
		t.Fatalf("gutter = %d, want 8 (4px bar + 4px tight gap at base 4)", gutter)
	}
	if w := d.list.Bounds().W; w != r.W-gutter {
		t.Errorf("rows laid out %dpx wide, want %d (paper %d minus the %dpx gutter)", w, r.W-gutter, r.W, gutter)
	}
	if d.Bounds().W != r.W {
		t.Errorf("dropdown bounds W = %d, want the paper's %d — the bar must not move", d.Bounds().W, r.W)
	}

	surf := canvas.NewCPUSurface(300, 200)
	surf.FillRect(surf.Bounds(), gutterBackdrop)
	d.Draw(surf)
	img := surf.Image()
	// The tight gap between the rows' right edge (r.X+192) and the bar
	// (r.X+196) stays clear: nothing paints into it.
	for y := r.Y; y < r.Y+r.H; y++ {
		for x := r.X + r.W - gutter; x < r.X + r.W - dropdownScrollbarW(); x++ {
			if got := img.RGBAAt(x, y); got != gutterBackdrop {
				t.Fatalf("gap pixel (%d,%d) = %v, want backdrop: content reaches into the gutter", x, y, got)
			}
		}
	}
	// The bar paints its 4px band at the paper's right edge (r.X+196..200).
	hit := false
	for y := r.Y; y < r.Y+r.H; y++ {
		if img.RGBAAt(r.X+r.W-1, y) != gutterBackdrop {
			hit = true
			break
		}
	}
	if !hit {
		t.Errorf("no bar pixel at x=%d: the bar does not span r.X+196..200", r.X+r.W-1)
	}
}

// TestDropdownNoGutterWithoutOverflow: a list whose content fits is laid out
// at the full paper width — the gutter is reserved only while it overflows.
func TestDropdownNoGutterWithoutOverflow(t *testing.T) {
	gutterTheme(t)
	r := render.Rect{X: 0, Y: 0, W: 200, H: 500}
	d := newDropdownList("dl")
	setRowsFor(d.list, 3)
	d.Layout(r)
	if d.contentHeight() > r.H {
		t.Fatalf("setup: 3 rows must fit a %dpx body", r.H)
	}
	if w := d.list.Bounds().W; w != r.W {
		t.Errorf("rows laid out %dpx wide, want the full %d: no overflow, no gutter", w, r.W)
	}
}

// TestDropdownGutterPressSelectsNoRow: on an overflowing list a press inside
// the gutter (between the rows' edge and the bar) selects no row, while a
// press over a row still selects it.
func TestDropdownGutterPressSelectsNoRow(t *testing.T) {
	gutterTheme(t)
	d := newDropdownList("dl")
	setRowsFor(d.list, 100)
	d.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 100})

	var activated *TreeNode
	d.list.activateOnClick = true
	d.list.SubscribeActivated(func(ev RowActivated) { activated = ev.Node })
	// The band of the third visible row, but x inside the gutter.
	d.list.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 194, Y: 8 + 2*d.list.RowHeightPx()}})
	if activated != nil {
		t.Errorf("press in the gutter selected %q, want no row", activated.Label)
	}
	// The same row band over the rows still activates.
	d.list.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 100, Y: 8 + 2*d.list.RowHeightPx()}})
	if activated == nil || activated.Label != "rowC" {
		t.Errorf("press over row 2 should activate rowC, got %v", activated)
	}
}