package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// installPolishTheme installs a Light-equivalent theme (spacing grid,
// Soft shape family, button type role, and the colour roles the button
// variant tables read) so geometry is deterministic: the shared ambient
// theme in a full-suite run is whatever the previous test left behind, and
// the themes package itself cannot be imported here. Restored on cleanup.
func installPolishTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	tk := theme.Tokens{
		Primary:          color.RGBA{R: 0x67, G: 0x50, B: 0xA4, A: 0xFF},
		OnPrimary:        color.RGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF},
		Surface:          color.RGBA{R: 0xFE, G: 0xF7, B: 0xFF, A: 0xFF},
		OnSurface:        color.RGBA{R: 0x1D, G: 0x1B, B: 0x20, A: 0xFF},
		OnSurfaceVariant: color.RGBA{R: 0x49, G: 0x45, B: 0x4F, A: 0xFF},
		SurfaceVariant:   color.RGBA{R: 0xE7, G: 0xE0, B: 0xEC, A: 0xFF},
		SurfaceHighest:   color.RGBA{R: 0xE6, G: 0xE0, B: 0xE9, A: 0xFF},
		Outline:          color.RGBA{R: 0x79, G: 0x74, B: 0x7E, A: 0xFF},
		OutlineVariant:   color.RGBA{R: 0xCA, G: 0xC4, B: 0xD0, A: 0xFF},
		SpacingBase:      4,
		BaseFontSize:     16,
		Shape:            render.Soft,
	}
	tk.UITextStyles[theme.UITextStyleButton] = theme.TextStyle{
		FontSize: 14, LineHeight: 18, Weight: 500, Color: tk.OnSurface,
	}
	theme.SetTheme(&theme.Theme{Tokens: tk})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// TestSwitchGroup_DisabledMeasuresLikeEnabled pins that a disabled switch
// keeps its enabled measure: the disabled segment style carries the same
// padding as the normal state, so both segments stay off the 40px minimum
// and the group measures 2 × the widest label at 40px tall.
func TestSwitchGroup_DisabledMeasuresLikeEnabled(t *testing.T) {
	installPolishTheme(t)
	bg := NewSwitchGroup("s", "Off", "On")
	enabled := bg.Measure(render.Constraints{MaxW: 204})
	enabledPads := []render.Box{
		bg.Button(0).EffectiveStyle().Padding,
		bg.Button(1).EffectiveStyle().Padding,
	}
	widest := max(bg.Button(0).Measure(render.Constraints{}).W, bg.Button(1).Measure(render.Constraints{}).W)
	if enabled.W != 2*widest || enabled.H != 40 {
		t.Fatalf("enabled size=%dx%d, want %dx40", enabled.W, enabled.H, 2*widest)
	}
	bg.SetEnabled(false)
	disabled := bg.Measure(render.Constraints{MaxW: 204})
	if disabled != enabled {
		t.Fatalf("disabled size=%dx%d, want enabled size %dx%d", disabled.W, disabled.H, enabled.W, enabled.H)
	}
	for i := 0; i < 2; i++ {
		if got := bg.Button(i).EffectiveStyle().Padding; got != enabledPads[i] {
			t.Fatalf("segment %d disabled padding=%v, want enabled padding %v", i, got, enabledPads[i])
		}
	}
}

// connectedCorners reads the rendered corner radii of a member.
func connectedCorners(b *Button) (tl, tr, bl, br, radius int) {
	st := b.EffectiveStyle()
	if st == nil {
		return 0, 0, 0, 0, 0
	}
	return st.BorderRadiusTL, st.BorderRadiusTR, st.BorderRadiusBL, st.BorderRadiusBR, st.BorderRadius
}

// assertConnectedShape pins the connected-group contract for one variant:
// end buttons round only their outer corners, the middle is fully square
// with BorderRadius 0.
func assertConnectedShape(t *testing.T, bg *ButtonGroup, what string) {
	t.Helper()
	bg.Layout(render.Rect{X: 0, Y: 0, W: 360, H: 48})
	tl, tr, bl, br, _ := connectedCorners(bg.Button(0))
	if tl == 0 || bl == 0 || tr != 0 || br != 0 {
		t.Fatalf("%s button 0 corners TL/TR/BL/BR=%d/%d/%d/%d, want rounded left, square right",
			what, tl, tr, bl, br)
	}
	tl, tr, bl, br, r := connectedCorners(bg.Button(1))
	if tl != 0 || tr != 0 || bl != 0 || br != 0 || r != 0 {
		t.Fatalf("%s button 1 corners TL/TR/BL/BR=%d/%d/%d/%d radius=%d, want all square",
			what, tl, tr, bl, br, r)
	}
	tl, tr, bl, br, _ = connectedCorners(bg.Button(2))
	if tl != 0 || bl != 0 || tr == 0 || br == 0 {
		t.Fatalf("%s button 2 corners TL/TR/BL/BR=%d/%d/%d/%d, want square left, rounded right",
			what, tl, tr, bl, br)
	}
}

// TestButtonGroup_ConnectedMiddleSegmentIsSquare pins that a connected
// 3-button group rounds only the outer corners: the middle segment is
// square (BorderRadius 0) in normal, hover and checked states.
func TestButtonGroup_ConnectedMiddleSegmentIsSquare(t *testing.T) {
	installPolishTheme(t)
	for _, variant := range []theme.ButtonVariant{theme.ButtonFilled, theme.ButtonOutlined} {
		bg := NewButtonGroup("conn", variant)
		bg.AddButton("conn-a", "A")
		bg.AddButton("conn-b", "B")
		bg.AddButton("conn-c", "C")
		assertConnectedShape(t, bg, "normal")

		// Hover keeps the square seam.
		for i := 0; i < 3; i++ {
			bg.Button(i).SetHovered(true)
		}
		assertConnectedShape(t, bg, "hover")
		for i := 0; i < 3; i++ {
			bg.Button(i).SetHovered(false)
		}

		// Checked keeps the square seam.
		bg.Select(1)
		assertConnectedShape(t, bg, "checked")
	}
}

// TestButtonGroup_ConnectedSeamHasNoNotch pins the seam paint: the pixels
// at the top and bottom row of the seam between segments 0 and 1 are the
// Filled fill colour, with no background showing through.
func TestButtonGroup_ConnectedSeamHasNoNotch(t *testing.T) {
	installPolishTheme(t)
	bg := NewButtonGroup("seam", theme.ButtonFilled)
	bg.AddButton("seam-a", "A")
	bg.AddButton("seam-b", "B")
	bg.AddButton("seam-c", "C")
	bg.Layout(render.Rect{X: 0, Y: 0, W: 360, H: 48})
	surf := canvas.NewCPUSurface(360, 48)
	bg.Draw(surf)
	img := surf.Image()

	fill := bg.Button(0).EffectiveStyle()
	if fill == nil || fill.BackgroundColor == nil {
		t.Fatal("no Filled background to compare against")
	}
	want := *fill.BackgroundColor
	b0, b1 := bg.Button(0).Bounds(), bg.Button(1).Bounds()
	if b0.Right() != b1.X {
		t.Fatalf("segments do not abut: b0 right=%d b1 left=%d", b0.Right(), b1.X)
	}
	seam := b1.X
	top, bottom := b0.Y, b0.Bottom()-1
	for _, pt := range [][2]int{{seam - 1, top}, {seam, top}, {seam - 1, bottom}, {seam, bottom}} {
		if got := img.RGBAAt(pt[0], pt[1]); got != want {
			t.Fatalf("seam pixel (%d,%d)=%v, want fill %v (background showing through)",
				pt[0], pt[1], got, want)
		}
	}
}

// TestButtonGroup_SingleAndGappedGroupsKeepRounding pins that connected
// corner pinning only applies to multi-member flush groups: a lone member
// keeps full rounding, and a gapped group keeps every segment rounded.
func TestButtonGroup_SingleAndGappedGroupsKeepRounding(t *testing.T) {
	installPolishTheme(t)
	solo := NewButtonGroup("solo", theme.ButtonFilled)
	solo.AddButton("solo-a", "A")
	solo.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 48})
	tl, tr, bl, br, _ := connectedCorners(solo.Button(0))
	if tl == 0 || tr == 0 || bl == 0 || br == 0 {
		t.Fatalf("single member corners TL/TR/BL/BR=%d/%d/%d/%d, want full rounding",
			tl, tr, bl, br)
	}

	gapped := NewButtonGroup("gap", theme.ButtonFilled)
	gapped.Gap = 8
	gapped.AddButton("gap-a", "A")
	gapped.AddButton("gap-b", "B")
	gapped.AddButton("gap-c", "C")
	gapped.Layout(render.Rect{X: 0, Y: 0, W: 360, H: 48})
	for i := 0; i < 3; i++ {
		tl, tr, bl, br, r := connectedCorners(gapped.Button(i))
		if tl == 0 && tr == 0 && bl == 0 && br == 0 && r == 0 {
			t.Fatalf("gapped member %d is square, want full rounding", i)
		}
	}
}
