package inputs

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
)

// chipAlignTheme installs a deterministic theme with a real icon provider and
// the Button UI text style populated, so the chip's label takes the styled
// path (the same face it paints with in production).
func chipAlignTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	tk := theme.Tokens{
		SpacingBase:      4,
		OnSurface:        color.RGBA{R: 0xe6, G: 0xe0, B: 0xe9, A: 0xff},
		OnSurfaceVariant: color.RGBA{R: 0xe6, G: 0xe0, B: 0xe9, A: 0xff},
		SurfaceHigh:      color.RGBA{R: 0x36, G: 0x34, B: 0x3b, A: 0xff},
		Primary:          color.RGBA{R: 0xd0, G: 0xbc, B: 0xff, A: 0xff},
		OnPrimary:        color.RGBA{R: 0xe6, G: 0xe0, B: 0xe9, A: 0xff},
		Surface:          color.RGBA{R: 0x1c, G: 0x1b, B: 0x1f, A: 0xff},
	}
	tk.UITextStyles[theme.UITextStyleButton] = theme.TextStyle{FontSize: 14, Weight: 500}
	theme.SetTheme(&theme.Theme{Tokens: tk, Icons: material.Set})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

func paintChip(c *Chip, w, h int) *image.RGBA {
	c.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	s := canvas.NewCPUSurface(w, h)
	c.Draw(s)
	return s.Image()
}

func paintEmptyChip(variant ChipVariant, size ChipSize, w, h int) *image.RGBA {
	e := NewChip("empty", "")
	e.SetChipVariant(variant)
	e.SetChipSize(size)
	e.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	s := canvas.NewCPUSurface(w, h)
	e.Draw(s)
	return s.Image()
}

func chipContentBox(full, empty *image.RGBA) render.Rect {
	b := full.Bounds()
	minX, minY := 1<<30, 1<<30
	maxX, maxY := -1, -1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if full.RGBAAt(x, y) != empty.RGBAAt(x, y) {
				if x < minX {
					minX = x
				}
				if y < minY {
					minY = y
				}
				if x > maxX {
					maxX = x
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if maxX < 0 {
		return render.Rect{}
	}
	return render.Rect{X: minX, Y: minY, W: maxX - minX + 1, H: maxY - minY + 1}
}

func TestChip_ContentCentredWhenWider(t *testing.T) {
	chipAlignTheme(t)
	const w = 240
	// Plain.
	plain := NewChip("c", "Hello")
	h := plain.Measure(render.Constraints{}).H
	ink := chipContentBox(paintChip(plain, w, h), paintEmptyChip(ChipFilled, ChipSizeMedium, w, h))
	if ink.IsEmpty() {
		t.Fatal("plain chip painted no content ink")
	}
	if got, want := ink.X+ink.W/2, w/2; !within1(got, want) {
		t.Errorf("plain chip ink centre = %d, want within 1px of %d (ink %+v)", got, want, ink)
	}
	// With a leading icon.
	iconed := NewChip("c", "Hello")
	iconed.Icon = "home"
	ih := iconed.Measure(render.Constraints{}).H
	iink := chipContentBox(paintChip(iconed, w, ih), paintEmptyChip(ChipFilled, ChipSizeMedium, w, ih))
	if iink.IsEmpty() {
		t.Fatal("icon chip painted no content ink")
	}
	if got, want := iink.X+iink.W/2, w/2; !within1(got, want) {
		t.Errorf("icon chip ink centre = %d, want within 1px of %d (ink %+v)", got, want, iink)
	}
	// Deletable: the X sits a fixed gap after the label and the group centres.
	del := NewChip("c", "Hello")
	del.Deletable = true
	del.Clickable = true
	dh := del.Measure(render.Constraints{}).H
	del.Layout(render.Rect{X: 0, Y: 0, W: w, H: dh})
	dr := del.deleteRect()
	if dr.W == 0 {
		t.Fatal("deletable chip has no delete rect")
	}
	d := del.dims()
	shift := del.Label.centreShift(del.Label.themedStyle())
	wantX := del.Bounds().X + del.padLeft() + shift + del.labelExtent() + d.gap
	if dr.X != wantX {
		t.Errorf("deleteRect.X = %d, want padLeft + centreShift + labelExtent + gap = %d", dr.X, wantX)
	}
	groupL := del.Bounds().X + del.padLeft() + shift
	groupR := dr.Right()
	if got, want := (groupL+groupR)/2, del.Bounds().X+w/2; !within1(got, want) {
		t.Errorf("deletable group centre = %d, want within 1px of %d [%d,%d)", got, want, groupL, groupR)
	}
	dink := chipContentBox(paintChip(del, w, dh), paintEmptyChip(ChipFilled, ChipSizeMedium, w, dh))
	if dink.IsEmpty() {
		t.Fatal("deletable chip painted no content ink")
	}
}

// TestChip_KeepsOwnHeightInTallRow asserts a chip keeps its own height when
// its row is taller (it is laid out at its natural height and centred, see
// TestChip_CentresInTallerGrantedRect), and that an explicit SetMaxSize wins.
func TestChip_KeepsOwnHeightInTallRow(t *testing.T) {
	chipAlignTheme(t)
	for _, size := range []ChipSize{ChipSizeMedium, ChipSizeSmall} {
		c := NewChip("c", "Hello")
		c.SetChipSize(size)
		wantH := c.dims().height
		root := NewContainer("root")
		root.SetLayout(layout.NewHorizontalLayout(0))
		root.AddChild(c)
		tall := testutil.NewFakeLeaf("tall", 40, 60)
		root.AddChild(tall)
		root.Measure(render.Constraints{MaxW: 400, MaxH: 200})
		// Lay out taller than natural (the container carries its own
		// padding, so 60px would shrink the row below the chip): the tall
		// sibling stretches while the chip keeps its own height.
		root.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 120})
		if got := c.Bounds().H; got != wantH {
			t.Errorf("size %v: chip laid out at H=%d in a tall row, want its own %d", size, got, wantH)
		}
	}
	// A caller's explicit max wins over the pin.
	c := NewChip("c", "Hello")
	c.Measure(render.Constraints{})
	c.SetMaxSize(0, 20)
	pinned := c.Base().Hints.Max.H
	c.Measure(render.Constraints{})
	if got := c.Base().Hints.Max.H; got != 20 {
		t.Errorf("explicit SetMaxSize height not respected: got %d, want 20 (was %d)", got, pinned)
	}
}

// TestChip_CentresInTallerGrantedRect asserts a chip laid out in a row
// taller than its own height sits centred vertically, so its frame
// centre lines up with taller siblings instead of hugging the top.
func TestChip_CentresInTallerGrantedRect(t *testing.T) {
	chipAlignTheme(t)
	c := NewChip("c", "Required")
	root := NewContainer("root")
	root.SetLayout(layout.NewHorizontalLayout(0))
	root.AddChild(c)
	root.AddChild(testutil.NewFakeLeaf("tall", 40, 60))
	root.Measure(render.Constraints{MaxW: 400, MaxH: 200})
	root.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 120})
	wantH := c.dims().height
	if got := c.Bounds().H; got != wantH {
		t.Fatalf("chip H = %d, want its own %d", got, wantH)
	}
	tall := root.Children()[1]
	chipCentre, tallCentre := c.Bounds().Y+c.Bounds().H/2, tall.Bounds().Y+tall.Bounds().H/2
	d := chipCentre - tallCentre
	if d < 0 {
		d = -d
	}
	if d > 1 {
		t.Errorf("chip centre %d, tall sibling centre %d: off by %dpx", chipCentre, tallCentre, d)
	}
	// A direct Layout into a taller rect centres too.
	c.Layout(render.Rect{X: 0, Y: 0, W: 100, H: 60})
	if got, want := c.Bounds().Y, (60-wantH)/2; got != want {
		t.Errorf("direct layout: chip Y = %d, want centred %d", got, want)
	}
}
