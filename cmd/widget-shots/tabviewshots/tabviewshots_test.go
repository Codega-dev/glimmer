package tabviewshots

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/scenes"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func findShot(name string) (Shot, bool) {
	for _, s := range All() {
		if s.Name == name {
			return s, true
		}
	}
	return Shot{}, false
}

func TestVerticalSpacerShotHasRoom(t *testing.T) {
	s, ok := findShot("tabview-vertical-spacer")
	if !ok {
		t.Fatal("tabview-vertical-spacer shot not found")
	}
	w := s.Make()
	sz := w.Measure(render.Constraints{MaxW: s.W - 16, MaxH: s.H - 16})
	rw, rh := sz.W, sz.H
	if rw > s.W-16 {
		rw = s.W - 16
	}
	if rh > s.H-16 {
		rh = s.H - 16
	}
	w.Layout(render.Rect{X: (s.W - rw) / 2, Y: (s.H - rh) / 2, W: rw, H: rh})
	// Last two real tabs: indices RailLen-1 and RailLen-2 skipping spacer.
	// vertical-spacer has tabs at 0,1, spacer at 2, tab at 3.
	b1 := w.HeaderButton(1)
	b2 := w.HeaderButton(3)
	if b1 == nil || b2 == nil {
		// Fallback: render differs from spacer-less copy and lowest tab near bottom.
		t.Fatal("expected header buttons at 1 and 3")
	}
	gap := b2.Bounds().Y - (b1.Bounds().Y + b1.Bounds().H)
	if gap <= b1.Bounds().H {
		t.Errorf("gap between last two tabs = %d, want larger than one tab height %d", gap, b1.Bounds().H)
	}
	// Lowest tab near canvas bottom (within 80px).
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	defer theme.SetTheme(prev)
	img := scenes.Render(scenes.Scene{Name: s.Name, W: s.W, H: s.H, Make: func() core.Widget { return s.Make() }})
	bg := theme.Active().Tokens.SurfaceDim
	low := -1
	b := img.Bounds()
	for y := b.Max.Y - 1; y >= b.Min.Y; y-- {
		for x := b.Min.X; x < b.Max.X; x++ {
			if img.RGBAAt(x, y) != bg {
				low = y
				break
			}
		}
		if low >= 0 {
			break
		}
	}
	if low < 0 {
		t.Fatal("no painted pixels")
	}
	if dist := (b.Max.Y - 1) - low; dist > 80 {
		t.Errorf("lowest painted row %d is %dpx from canvas bottom, want within 80px", low, dist)
	}
}

func TestScrollableShotOverflows(t *testing.T) {
	prev := theme.Active()
	defer theme.SetTheme(prev)
	theme.SetTheme(themes.Light())
	bg := theme.Active().Tokens.SurfaceDim
	s, ok := findShot("tabview-scrollable")
	if !ok {
		t.Fatal("tabview-scrollable shot not found")
	}
	w := s.Make()
	sz := w.Measure(render.Constraints{MaxW: s.W - 16, MaxH: s.H - 16})
	rw, rh := sz.W, sz.H
	if rw > s.W-16 {
		rw = s.W - 16
	}
	if rh > s.H-16 {
		rh = s.H - 16
	}
	w.Layout(render.Rect{X: (s.W - rw) / 2, Y: (s.H - rh) / 2, W: rw, H: rh})
	if got := w.Bounds().W; got != 320 {
		t.Errorf("laid-out width = %d, want 320", got)
	}
	if !w.StripOverflows() {
		t.Errorf("StripOverflows = false, want true (strip should overflow at 320 wide)")
	}
	img := scenes.Render(scenes.Scene{Name: s.Name, W: s.W, H: s.H, Make: func() core.Widget { return s.Make() }})
	if got := scenes.TouchedEdges(img, bg); got != "" {
		t.Errorf("TouchedEdges = %q, want empty", got)
	}
	// Sum of the eight tab labels' measured widths exceeds 320.
	total := 0
	for i := 0; i < w.RailLen(); i++ {
		btn := w.HeaderButton(i)
		if btn == nil {
			continue
		}
		sz := btn.Measure(render.Constraints{MaxW: 1 << 14, MaxH: w.StripHeight})
		total += sz.W
	}
	if total <= 320 {
		t.Errorf("sum of tab widths = %d, want > 320", total)
	}
}
