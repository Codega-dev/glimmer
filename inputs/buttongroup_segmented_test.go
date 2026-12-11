package inputs_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// The segmented-strip tests below render headless on a CPU surface the size
// of the laid-out bounds, pre-filled with the Surface token, under both the
// Light and Dark themes.

// withBothThemes runs fn under the Light and Dark themes, restoring the
// theme afterwards.
func withBothThemes(t *testing.T, fn func(t *testing.T, tk theme.Tokens)) {
	t.Helper()
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	for _, th := range []struct {
		name string
		set  func()
	}{
		{"light", func() { theme.SetTheme(themes.Light()) }},
		{"dark", func() { theme.SetTheme(themes.Dark()) }},
	} {
		th.set()
		t.Run(th.name, func(t *testing.T) { fn(t, theme.Active().Tokens) })
	}
}

// paintSegmented lays bg out at r and paints it onto a Surface-prefilled CPU
// surface, returning the surface image.
func paintSegmented(bg *inputs.ButtonGroup, tk theme.Tokens, r render.Rect) *image.RGBA {
	bg.Layout(r)
	surf := canvas.NewCPUSurface(r.W, r.H)
	surf.FillRect(image.Rect(0, 0, r.W, r.H), tk.Surface)
	bg.Draw(surf)
	return surf.Image()
}

// pxNear reports whether a and b agree within tol per RGB channel (surfaces
// are pre-filled opaque, so stored pixels are straight alpha).
func pxNear(a, b color.RGBA, tol int) bool {
	dr := int(a.R) - int(b.R)
	dg := int(a.G) - int(b.G)
	db := int(a.B) - int(b.B)
	if dr < 0 {
		dr = -dr
	}
	if dg < 0 {
		dg = -dg
	}
	if db < 0 {
		db = -db
	}
	return dr <= tol && dg <= tol && db <= tol
}

// over blends a source-over-destination composite with an opaque dst, mirroring
// the CPU surface's source-over fill.
func over(src, dst color.RGBA) color.RGBA {
	blend := func(s, d uint8) uint8 {
		a := float64(src.A) / 255
		return uint8(float64(s)*a + float64(d)*(1-a) + 0.5)
	}
	return color.RGBA{R: blend(src.R, dst.R), G: blend(src.G, dst.G), B: blend(src.B, dst.B), A: 255}
}

// outlineRuns counts the runs of outline-coloured pixels (±8 per channel)
// along a row (horizontal strip) or column (vertical strip), skipping masked
// positions. Label glyph AA edges ramp through tones that can mimic Outline,
// so callers mask the label spans (see labelColMask / labelRowMask): what
// remains is the strip's own chrome.
func outlineRuns(img *image.RGBA, tk theme.Tokens, horizontal bool, fixed, from, to int, skip []bool) []int {
	var runs []int
	inRun := false
	start := 0
	at := func(i int) color.RGBA {
		if horizontal {
			return img.RGBAAt(i, fixed)
		}
		return img.RGBAAt(fixed, i)
	}
	for i := from; i < to; i++ {
		if i < len(skip) && skip[i] {
			if inRun {
				runs = append(runs, i-start)
				inRun = false
			}
			continue
		}
		if pxNear(at(i), tk.Outline, 8) {
			if !inRun {
				inRun = true
				start = i
			}
			continue
		}
		if inRun {
			runs = append(runs, i-start)
			inRun = false
		}
	}
	if inRun {
		runs = append(runs, to-start)
	}
	return runs
}

// labelColMask marks the columns covered by member labels (plus a 2px halo
// for AA spill and measure rounding), so chrome run-counting is not
// confounded by glyph edges. Dividers sit at segment starts and edges at the
// strip ends, at least the Button's horizontal padding (Space(3)) clear of
// the ink, so the halo never swallows chrome.
func labelColMask(bg *inputs.ButtonGroup, w int) []bool {
	skip := make([]bool, w)
	for i := 0; i < bg.Len(); i++ {
		btn := bg.Button(i)
		if btn == nil {
			continue
		}
		b := bg.EntryBounds(i)
		tw := render.MeasureUITextWidth(btn.Text)
		for x := b.X + (b.W-tw)/2 - 2; x <= b.X+(b.W+tw)/2+2; x++ {
			if x >= 0 && x < w {
				skip[x] = true
			}
		}
	}
	return skip
}

// labelRowMask marks the rows covered by member labels, for the vertical
// strip, whose labels share one column: each member's content box (its
// bounds minus its resolved vertical padding), the row-wise twin of
// labelColMask. It is geometric, not ink-coloured, because a glyph stem's
// anti-aliased edge can land on the centre column at an Outline-like grey
// (the base-18 type scale put one of Month's stems there), which an ink
// test would miss and count as chrome. Dividers sit at segment starts and
// edges at the strip ends, inside the padding band, so the mask never
// swallows chrome.
func labelRowMask(bg *inputs.ButtonGroup, h int) []bool {
	skip := make([]bool, h)
	for i := 0; i < bg.Len(); i++ {
		btn := bg.Button(i)
		if btn == nil {
			continue
		}
		b := bg.EntryBounds(i)
		top, bottom := 0, 0
		if st := btn.EffectiveStyle(); st != nil {
			top, bottom = st.Padding.Top, st.Padding.Bottom
		}
		for y := b.Y + top; y < b.Y+b.H-bottom; y++ {
			if y >= 0 && y < h {
				skip[y] = true
			}
		}
	}
	return skip
}

func rgbaOf(c color.RGBA) *color.RGBA { out := c; return &out }

func colorEq(a *color.RGBA, b *color.RGBA) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// segCornerRadiiOf reads a member's snapshot corner rounding (zero when the
// group is disconnected or the style is unset).
func segCornerRadiiOf(b *inputs.Button) (tl, tr, bl, br int) {
	if b == nil || b.NormalStyle == nil {
		return 0, 0, 0, 0
	}
	return b.NormalStyle.BorderRadiusTL, b.NormalStyle.BorderRadiusTR,
		b.NormalStyle.BorderRadiusBL, b.NormalStyle.BorderRadiusBR
}

func intEq(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestSegmentedHeightMatchesButtonSize pins the strip's vertical contract:
// segments are exactly as tall as a lone Button with the same label at the
// same Size — Medium is Space(10) (40px at base 4), Small is Space(8) — and
// the horizontal width is 3 × the widest member width.
func TestSegmentedHeightMatchesButtonSize(t *testing.T) {
	withBothThemes(t, func(t *testing.T, tk theme.Tokens) {
		for _, size := range []theme.ButtonSize{theme.ButtonSizeSmall, theme.ButtonSizeMedium, theme.ButtonSizeLarge} {
			bg := inputs.NewSegmentedGroup("g", "Day", "Week", "Month")
			bg.SetSize(size)
			lone := inputs.NewButton("lone", "Day")
			lone.SetSize(size)
			wantH := lone.Measure(render.Constraints{}).H
			got := bg.Measure(render.Constraints{})
			if got.H != wantH {
				t.Fatalf("size %v: group H=%d, want lone Button H=%d", size, got.H, wantH)
			}
			widest := 0
			for i := 0; i < bg.Len(); i++ {
				if w := bg.Button(i).Measure(render.Constraints{}).W; w > widest {
					widest = w
				}
			}
			if got.W != 3*widest {
				t.Fatalf("size %v: group W=%d, want 3×widest member %d", size, got.W, 3*widest)
			}
		}
		if got := inputs.NewSegmentedGroup("m", "Day").Measure(render.Constraints{}).H; got != tk.Space(10) {
			t.Fatalf("Medium height=%d, want Space(10)=%d", got, tk.Space(10))
		}
		sm := inputs.NewSegmentedGroup("s", "Day")
		sm.SetSize(theme.ButtonSizeSmall)
		if got, want := sm.Measure(render.Constraints{}).H, tk.Space(8); got != want {
			t.Fatalf("Small height=%d, want Space(8)=%d", got, want)
		}
	})
}

// TestSegmentedEqualWidthsAndFill pins the tiling contract: laid out at its
// measure every segment's bounds have equal W; laid out 300px wider, the
// segments still tile the strip exactly (widths sum to the strip width, no
// gap, the last segment taking the remainder).
func TestSegmentedEqualWidthsAndFill(t *testing.T) {
	withBothThemes(t, func(t *testing.T, tk theme.Tokens) {
		_ = tk
		bg := inputs.NewSegmentedGroup("g", "Day", "Week", "Month")
		m := bg.Measure(render.Constraints{})
		bg.Layout(render.Rect{X: 0, Y: 0, W: m.W, H: m.H})
		w0 := bg.EntryBounds(0).W
		for i := 1; i < 3; i++ {
			if got := bg.EntryBounds(i).W; got != w0 {
				t.Fatalf("at measure: segment %d W=%d, want %d", i, got, w0)
			}
		}
		wide := render.Rect{X: 0, Y: 0, W: m.W + 300, H: m.H}
		bg.Layout(wide)
		sum := 0
		for i := 0; i < 3; i++ {
			sum += bg.EntryBounds(i).W
		}
		if sum != wide.W {
			t.Fatalf("300px wider: widths sum=%d, want strip width %d", sum, wide.W)
		}
		for i := 1; i < 3; i++ {
			if got, want := bg.EntryBounds(i).X, bg.EntryBounds(i-1).X+bg.EntryBounds(i-1).W; got != want {
				t.Fatalf("segment %d X=%d, want %d (no gap)", i, got, want)
			}
		}
		if got := bg.EntryBounds(2).X + bg.EntryBounds(2).W; got != wide.W {
			t.Fatalf("last segment right edge=%d, want %d", got, wide.W)
		}
	})
}

// TestSegmentedSingleOutlineNoDoubledDividers pins the frame contract: one
// 1px Outline ring and one 1px divider per internal boundary — never a
// doubled line — with nothing selected and with segment 1 selected (whose
// interior then reads Primary). The vertical strip holds the same counts
// down its centre column.
func TestSegmentedSingleOutlineNoDoubledDividers(t *testing.T) {
	withBothThemes(t, func(t *testing.T, tk theme.Tokens) {
		bg := inputs.NewSegmentedGroup("g", "Day", "Week", "Month")
		m := bg.Measure(render.Constraints{})
		img := paintSegmented(bg, tk, render.Rect{X: 0, Y: 0, W: m.W, H: m.H})
		cy := m.H / 2
		mask := labelColMask(bg, m.W)
		if runs := outlineRuns(img, tk, true, cy, 0, m.W, mask); len(runs) != 4 {
			t.Fatalf("rest: Outline runs=%v, want 4 one-pixel runs (2 edges + 2 dividers)", runs)
		} else {
			for _, w := range runs {
				if w != 1 {
					t.Fatalf("rest: Outline runs=%v, want every run 1px (no doubled line)", runs)
				}
			}
		}
		bg.Select(1)
		img = paintSegmented(bg, tk, render.Rect{X: 0, Y: 0, W: m.W, H: m.H})
		if runs := outlineRuns(img, tk, true, cy, 0, m.W, mask); len(runs) != 4 {
			t.Fatalf("selected: Outline runs=%v, want 4 one-pixel runs", runs)
		} else {
			for _, w := range runs {
				if w != 1 {
					t.Fatalf("selected: Outline runs=%v, want every run 1px", runs)
				}
			}
		}
		seg1 := bg.EntryBounds(1)
		x := seg1.X + 3
		for y := 1; y < m.H-1; y++ {
			if got := img.RGBAAt(x, y); !pxNear(got, tk.Primary, 2) {
				t.Fatalf("selected interior (%d,%d)=%v, want Primary %v", x, y, got, tk.Primary)
			}
		}
		// Vertical: the same counts down the centre column.
		vbg := inputs.NewSegmentedGroup("v", "Day", "Week", "Month")
		vbg.Vertical = true
		vbg.RefreshConnectedStyles()
		vm := vbg.Measure(render.Constraints{})
		vimg := paintSegmented(vbg, tk, render.Rect{X: 0, Y: 0, W: vm.W, H: vm.H})
		cx := vm.W / 2
		vmask := labelRowMask(vbg, vm.H)
		if runs := outlineRuns(vimg, tk, false, cx, 0, vm.H, vmask); len(runs) != 4 {
			t.Fatalf("vertical: Outline runs=%v, want 4 one-pixel runs", runs)
		} else {
			for _, w := range runs {
				if w != 1 {
					t.Fatalf("vertical: Outline runs=%v, want every run 1px", runs)
				}
			}
		}
	})
}

// TestSegmentedSelectedColours pins the fill/label contract: segment 1
// selected — its label ink holds OnPrimary and no OnSurface; segments 0 and
// 2 rest transparent (interior reads Surface) with OnSurface labels.
func TestSegmentedSelectedColours(t *testing.T) {
	withBothThemes(t, func(t *testing.T, tk theme.Tokens) {
		bg := inputs.NewSegmentedGroup("g", "Day", "Week", "Month")
		bg.Select(1)
		m := bg.Measure(render.Constraints{})
		img := paintSegmented(bg, tk, render.Rect{X: 0, Y: 0, W: m.W, H: m.H})
		hasInk := func(seg int, col color.RGBA, tol int) bool {
			b := bg.EntryBounds(seg)
			for y := b.Y + 1; y < b.Y+b.H-1; y++ {
				for x := b.X + 1; x < b.X+b.W-1; x++ {
					if pxNear(img.RGBAAt(x, y), col, tol) {
						return true
					}
				}
			}
			return false
		}
		if !hasInk(1, tk.OnPrimary, 8) {
			t.Fatal("selected segment has no OnPrimary label ink")
		}
		if hasInk(1, tk.OnSurface, 8) {
			t.Fatal("selected segment has OnSurface pixels, want OnPrimary labels only")
		}
		for _, seg := range []int{0, 2} {
			b := bg.EntryBounds(seg)
			// Interior clear of the label (left padding zone) reads Surface.
			if got := img.RGBAAt(b.X+3, b.Y+b.H/2); !pxNear(got, tk.Surface, 2) {
				t.Fatalf("segment %d rest interior=%v, want Surface %v", seg, got, tk.Surface)
			}
			if !hasInk(seg, tk.OnSurface, 8) {
				t.Fatalf("segment %d has no OnSurface label ink", seg)
			}
		}
	})
}

// TestSegmentedOuterCornersOnly pins the corner contract: the strip's
// top-left pixel rounds away (not Outline) while the first divider's top
// pixel is Outline; the member snapshots round only the strip's outer ends
// with the Soft role. Vertical: the same at the top-left and the left end
// of the first divider.
func TestSegmentedOuterCornersOnly(t *testing.T) {
	withBothThemes(t, func(t *testing.T, tk theme.Tokens) {
		bg := inputs.NewSegmentedGroup("g", "Day", "Week", "Month")
		m := bg.Measure(render.Constraints{})
		bg.Layout(render.Rect{X: 0, Y: 0, W: m.W, H: m.H})
		h := bg.Button(0).Bounds().H
		r := theme.ShapeRadius(render.Soft, h, h)
		if r <= 0 {
			t.Fatal("Soft radius should round the outer corners, got 0")
		}
		if tl, tr, bl, br := segCornerRadiiOf(bg.Button(0)); tl != r || tr != 0 || bl != r || br != 0 {
			t.Fatalf("first segment corners=%d/%d/%d/%d, want %d/0/%d/0", tl, tr, bl, br, r, r)
		}
		if tl, tr, bl, br := segCornerRadiiOf(bg.Button(1)); tl != 0 || tr != 0 || bl != 0 || br != 0 {
			t.Fatalf("middle segment corners=%d/%d/%d/%d, want square", tl, tr, bl, br)
		}
		if tl, tr, bl, br := segCornerRadiiOf(bg.Button(2)); tl != 0 || tr != r || bl != 0 || br != r {
			t.Fatalf("last segment corners=%d/%d/%d/%d, want 0/%d/0/%d", tl, tr, bl, br, r, r)
		}
		img := paintSegmented(bg, tk, render.Rect{X: 0, Y: 0, W: m.W, H: m.H})
		if got := img.RGBAAt(0, 0); pxNear(got, tk.Outline, 8) {
			t.Fatalf("strip top-left=%v, want rounded away (not Outline)", got)
		}
		divX := bg.EntryBounds(1).X
		if got := img.RGBAAt(divX, 1); !pxNear(got, tk.Outline, 8) {
			t.Fatalf("first divider top (%d,1)=%v, want Outline %v", divX, got, tk.Outline)
		}
		vbg := inputs.NewSegmentedGroup("v", "Day", "Week", "Month")
		vbg.Vertical = true
		vbg.RefreshConnectedStyles()
		vm := vbg.Measure(render.Constraints{})
		vimg := paintSegmented(vbg, tk, render.Rect{X: 0, Y: 0, W: vm.W, H: vm.H})
		if got := vimg.RGBAAt(0, 0); pxNear(got, tk.Outline, 8) {
			t.Fatalf("vertical strip top-left=%v, want rounded away", got)
		}
		divY := vbg.EntryBounds(1).Y
		if got := vimg.RGBAAt(1, divY); !pxNear(got, tk.Outline, 8) {
			t.Fatalf("vertical first divider left end (1,%d)=%v, want Outline", divY, got)
		}
		if tl, tr, _, _ := segCornerRadiiOf(vbg.Button(0)); tl != r || tr != r {
			t.Fatalf("vertical first segment top corners=%d/%d, want %d/%d", tl, tr, r, r)
		}
		if _, _, bl, br := segCornerRadiiOf(vbg.Button(2)); bl != r || br != r {
			t.Fatalf("vertical last segment bottom corners=%d/%d, want %d/%d", bl, br, r, r)
		}
	})
}

// TestSegmentedStateLayers pins the interaction contract: hovering segment 2
// washes its interior with OnSurface at StateHoverOpacity over Surface; a
// hovered selected segment reads HoverColor(Primary). The styles derive those
// fills from the render constants (no literal opacities in applySegment).
func TestSegmentedStateLayers(t *testing.T) {
	withBothThemes(t, func(t *testing.T, tk theme.Tokens) {
		bg := inputs.NewSegmentedGroup("g", "Day", "Week", "Month")
		hover := bg.Button(2)
		if got, want := hover.HoverStyle.BackgroundColor, rgbaOf(render.WithOpacity(tk.OnSurface, render.StateHoverOpacity)); !colorEq(got, want) {
			t.Fatalf("hover fill=%v, want WithOpacity(OnSurface, StateHoverOpacity)=%v", got, want)
		}
		if got, want := hover.PressStyle.BackgroundColor, rgbaOf(render.WithOpacity(tk.OnSurface, render.StatePressedOpacity)); !colorEq(got, want) {
			t.Fatalf("press fill=%v, want WithOpacity(OnSurface, StatePressedOpacity)=%v", got, want)
		}
		hover.SetHovered(true)
		m := bg.Measure(render.Constraints{})
		img := paintSegmented(bg, tk, render.Rect{X: 0, Y: 0, W: m.W, H: m.H})
		b := bg.EntryBounds(2)
		want := over(render.WithOpacity(tk.OnSurface, render.StateHoverOpacity), tk.Surface)
		if got := img.RGBAAt(b.X+4, b.Y+b.H/2); !pxNear(got, want, 2) {
			t.Fatalf("hovered interior=%v, want hover wash over Surface %v", got, want)
		}
		hover.SetHovered(false)

		bg.Select(1)
		sel := bg.Button(1)
		if got, want := sel.CheckedHoverStyle.BackgroundColor, rgbaOf(render.HoverColor(tk.Primary)); !colorEq(got, want) {
			t.Fatalf("checked-hover fill=%v, want HoverColor(Primary)=%v", got, want)
		}
		if got, want := sel.CheckedPressStyle.BackgroundColor, rgbaOf(render.PressedColor(tk.Primary)); !colorEq(got, want) {
			t.Fatalf("checked-press fill=%v, want PressedColor(Primary)=%v", got, want)
		}
		sel.SetHovered(true)
		img = paintSegmented(bg, tk, render.Rect{X: 0, Y: 0, W: m.W, H: m.H})
		sb := bg.EntryBounds(1)
		if got := img.RGBAAt(sb.X+3, sb.Y+sb.H/2); !pxNear(got, render.HoverColor(tk.Primary), 2) {
			t.Fatalf("hovered selected interior=%v, want HoverColor(Primary) %v", got, render.HoverColor(tk.Primary))
		}
		sel.SetHovered(false)
	})
}

// TestSegmentedDisabled pins the disabled contract: with segment 0 selected,
// SetEnabled(false) dims the outline and dividers to OnSurface at
// DisabledContainerOpacity over Surface, washes the selected interior the
// same, and dims every label to OnSurface at DisabledContentOpacity.
func TestSegmentedDisabled(t *testing.T) {
	withBothThemes(t, func(t *testing.T, tk theme.Tokens) {
		bg := inputs.NewSegmentedGroup("g", "Day", "Week", "Month")
		bg.Select(0)
		bg.SetEnabled(false)
		m := bg.Measure(render.Constraints{})
		img := paintSegmented(bg, tk, render.Rect{X: 0, Y: 0, W: m.W, H: m.H})
		dimLine := over(render.WithOpacity(tk.OnSurface, render.DisabledContainerOpacity), tk.Surface)
		// Outline along the top edge over an unselected segment (Surface beneath).
		b2 := bg.EntryBounds(2)
		if got := img.RGBAAt(b2.X+b2.W/2, 0); !pxNear(got, dimLine, 8) {
			t.Fatalf("disabled outline=%v, want dimmed %v", got, dimLine)
		}
		// Divider between segments 1 and 2.
		divX := bg.EntryBounds(2).X
		if got := img.RGBAAt(divX, m.H/2); !pxNear(got, dimLine, 8) {
			t.Fatalf("disabled divider=%v, want dimmed %v", got, dimLine)
		}
		// Selected segment interior carries the container wash.
		b0 := bg.EntryBounds(0)
		if got := img.RGBAAt(b0.X+4, b0.Y+b0.H/2); !pxNear(got, dimLine, 8) {
			t.Fatalf("disabled selected interior=%v, want wash %v", got, dimLine)
		}
		// Every label dims to DisabledContentOpacity; no full-strength ink.
		dimInk := over(render.WithOpacity(tk.OnSurface, render.DisabledContentOpacity), tk.Surface)
		foundDim := false
		for y := 0; y < m.H && !foundDim; y++ {
			for x := 0; x < m.W; x++ {
				if pxNear(img.RGBAAt(x, y), dimInk, 12) {
					foundDim = true
					break
				}
			}
		}
		if !foundDim {
			t.Fatal("no DisabledContentOpacity label ink found")
		}
		for i := 0; i < 3; i++ {
			b := bg.EntryBounds(i)
			for y := b.Y + 1; y < b.Y+b.H-1; y++ {
				for x := b.X + 1; x < b.X+b.W-1; x++ {
					if pxNear(img.RGBAAt(x, y), tk.OnSurface, 12) {
						t.Fatalf("segment %d has full-strength OnSurface at (%d,%d)", i, x, y)
					}
				}
			}
		}
	})
}

// TestSegmentedSelectionModes pins the click contracts: the Segmented
// variant (AllowNone false) keeps the active segment on re-click with no
// Changed publish; AllowNone re-click clears to -1 and publishes -1; the
// SegmentedMulti variant toggles members independently with ascending
// CheckedIndices, and SetCheckedIndices checks exactly its set silently.
func TestSegmentedSelectionModes(t *testing.T) {
	bg := inputs.NewButtonGroup("m", theme.ButtonOutlined)
	if err := catalog.ApplyVariant(bg, "ButtonGroup", "Segmented"); err != nil {
		t.Fatalf("ApplyVariant Segmented: %v", err)
	}
	bg.AddButton("a", "A")
	bg.AddButton("b", "B")
	bg.AddButton("c", "C")
	var published []int
	bg.SubscribeChanged(func(idx int) { published = append(published, idx) })
	bg.Button(0).TriggerClick()
	if bg.Active() != 0 {
		t.Fatalf("Active=%d, want 0", bg.Active())
	}
	published = nil
	bg.Button(0).TriggerClick()
	if bg.Active() != 0 {
		t.Fatalf("after re-click Active=%d, want 0 (1-hot heals)", bg.Active())
	}
	if len(published) != 0 {
		t.Fatalf("re-click published %v, want nothing", published)
	}
	bg.AllowNone = true
	bg.Button(0).TriggerClick()
	if bg.Active() != -1 {
		t.Fatalf("after AllowNone re-click Active=%d, want -1", bg.Active())
	}
	if len(published) != 1 || published[0] != -1 {
		t.Fatalf("published=%v, want [-1]", published)
	}

	multi := inputs.NewButtonGroup("mm", theme.ButtonOutlined)
	if err := catalog.ApplyVariant(multi, "ButtonGroup", "SegmentedMulti"); err != nil {
		t.Fatalf("ApplyVariant SegmentedMulti: %v", err)
	}
	multi.AddButton("a", "A")
	multi.AddButton("b", "B")
	multi.AddButton("c", "C")
	var mpub []int
	multi.SubscribeChanged(func(idx int) { mpub = append(mpub, idx) })
	multi.Button(2).TriggerClick()
	multi.Button(0).TriggerClick()
	if got := multi.CheckedIndices(); !intEq(got, []int{0, 2}) {
		t.Fatalf("CheckedIndices=%v, want [0 2] ascending", got)
	}
	if multi.Active() != -1 {
		t.Fatalf("multi Active=%d, want -1", multi.Active())
	}
	mpub = nil
	multi.SetCheckedIndices([]int{0, 2})
	if got := multi.CheckedIndices(); !intEq(got, []int{0, 2}) {
		t.Fatalf("after SetCheckedIndices CheckedIndices=%v, want [0 2]", got)
	}
	multi.SetCheckedIndices([]int{1})
	if got := multi.CheckedIndices(); !intEq(got, []int{1}) {
		t.Fatalf("after SetCheckedIndices [1] CheckedIndices=%v, want [1]", got)
	}
	if len(mpub) != 0 {
		t.Fatalf("SetCheckedIndices published %v, want nothing", mpub)
	}
}

// TestSetActiveIsSilent pins the programmatic restore path: SetActive sets
// the selection without publishing; SetActive(-1) clears; Select still
// publishes.
func TestSetActiveIsSilent(t *testing.T) {
	bg := inputs.NewSegmentedGroup("g", "Day", "Week", "Month")
	var published []int
	bg.SubscribeChanged(func(idx int) { published = append(published, idx) })
	bg.SetActive(2)
	if bg.Active() != 2 {
		t.Fatalf("Active=%d, want 2", bg.Active())
	}
	for i := 0; i < 3; i++ {
		if got, want := bg.Button(i).Checked(), i == 2; got != want {
			t.Fatalf("member %d checked=%v, want %v", i, got, want)
		}
	}
	if len(published) != 0 {
		t.Fatalf("SetActive published %v, want nothing", published)
	}
	bg.SetActive(-1)
	if bg.Active() != -1 {
		t.Fatalf("after SetActive(-1) Active=%d, want -1", bg.Active())
	}
	for i := 0; i < 3; i++ {
		if bg.Button(i).Checked() {
			t.Fatalf("member %d checked after clear, want all unchecked", i)
		}
	}
	bg.Select(1)
	if bg.Active() != 1 {
		t.Fatalf("Active=%d after Select(1), want 1", bg.Active())
	}
	if len(published) != 1 || published[0] != 1 {
		t.Fatalf("published=%v, want [1]", published)
	}
}

// TestLookVariantsPinLook pins the variant→look wiring: Segmented and
// SegmentedMulti select the strip, Switch the pill, and every action-bar
// face selects Actions; MultiToggle is true only for SegmentedMulti. No
// ButtonGroup builtin names the retired Pill field.
func TestLookVariantsPinLook(t *testing.T) {
	want := map[string]struct {
		look  inputs.ButtonGroupLook
		multi bool
	}{
		"Segmented":       {inputs.ButtonGroupSegmented, false},
		"SegmentedMulti":  {inputs.ButtonGroupSegmented, true},
		"Switch":          {inputs.ButtonGroupSwitch, false},
		"Filled":          {inputs.ButtonGroupActions, false},
		"Outlined":        {inputs.ButtonGroupActions, false},
		"Elevated":        {inputs.ButtonGroupActions, false},
		"Text":            {inputs.ButtonGroupActions, false},
		"DialogActions":   {inputs.ButtonGroupActions, false},
		"StackedActions":  {inputs.ButtonGroupActions, false},
		"ToolbarFloating": {inputs.ButtonGroupActions, false},
	}
	for name, w := range want {
		bg := inputs.NewButtonGroup("v", theme.ButtonFilled)
		if err := catalog.ApplyVariant(bg, "ButtonGroup", name); err != nil {
			t.Fatalf("ApplyVariant %s: %v", name, err)
		}
		if bg.Look != w.look {
			t.Errorf("%s: Look=%v, want %v", name, bg.Look, w.look)
		}
		if bg.MultiToggle != w.multi {
			t.Errorf("%s: MultiToggle=%v, want %v", name, bg.MultiToggle, w.multi)
		}
	}
	for _, v := range catalog.VariantsFor("ButtonGroup") {
		for _, o := range v.FieldOverrides {
			if o.Field == "Pill" {
				t.Errorf("variant %s still overrides Pill", v.Name)
			}
		}
		for _, f := range v.InspectorFields {
			if f == "Pill" {
				t.Errorf("variant %s still inspects Pill", v.Name)
			}
		}
	}
}

// TestSwitchLookUnchanged pins the Switch look's pixel contract: equal-width
// segments, a SurfaceVariant pill track, a 2px Primary track outline, and a
// SurfaceHighest thumb over the active slot.
func TestSwitchLookUnchanged(t *testing.T) {
	withBothThemes(t, func(t *testing.T, tk theme.Tokens) {
		bg := inputs.NewSwitchGroup("s", "Off", "On")
		bg.SetSwitchOn(true)
		if bg.Look != inputs.ButtonGroupSwitch {
			t.Fatalf("NewSwitchGroup Look=%v, want Switch", bg.Look)
		}
		r := render.Rect{X: 0, Y: 0, W: 220, H: 80}
		img := paintSegmented(bg, tk, r)
		b0, b1 := bg.EntryBounds(0), bg.EntryBounds(1)
		if b0.W != b1.W || b0.W != 110 {
			t.Fatalf("switch widths=%d/%d, want 110/110", b0.W, b1.W)
		}
		if got := img.RGBAAt(b0.X+10, r.H/2); !pxNear(got, tk.SurfaceVariant, 2) {
			t.Fatalf("track=%v, want SurfaceVariant %v", got, tk.SurfaceVariant)
		}
		if got := img.RGBAAt(r.W/2, 0); !pxNear(got, tk.Primary, 2) {
			t.Fatalf("track outline row 0=%v, want Primary %v", got, tk.Primary)
		}
		if got := img.RGBAAt(r.W/2, 1); !pxNear(got, tk.Primary, 2) {
			t.Fatalf("track outline row 1=%v, want Primary (2px ring)", got)
		}
		if got := img.RGBAAt(b1.X+12, b1.Y+b1.H/2); !pxNear(got, tk.SurfaceHighest, 2) {
			t.Fatalf("thumb=%v, want SurfaceHighest %v", got, tk.SurfaceHighest)
		}
	})
}

// TestActionsLookUnchanged pins the action-bar look the plan leaves alone: a
// connected Filled group keeps natural member widths with rounded outer
// corners and square joints, and the gapped DialogActions footer keeps its
// gap with actions that never check.
func TestActionsLookUnchanged(t *testing.T) {
	withBothThemes(t, func(t *testing.T, tk theme.Tokens) {
		bg := inputs.NewButtonGroup("ab", theme.ButtonFilled)
		bg.AddActionButton("a", "One", nil)
		bg.AddActionButton("b", "Two", nil)
		bg.AddActionButton("c", "Three", nil)
		if bg.Look != inputs.ButtonGroupActions {
			t.Fatalf("default Look=%v, want Actions", bg.Look)
		}
		m := bg.Measure(render.Constraints{})
		bg.Layout(render.Rect{X: 0, Y: 0, W: m.W, H: m.H})
		for i := 0; i < 3; i++ {
			want := bg.Button(i).Measure(render.Constraints{}).W
			if got := bg.EntryBounds(i).W; got != want {
				t.Fatalf("action %d W=%d, want natural %d (connected keeps widths)", i, got, want)
			}
		}
		if tl, tr, bl, br := segCornerRadiiOf(bg.Button(0)); tl == 0 || bl == 0 || tr != 0 || br != 0 {
			t.Fatalf("first action corners=%d/%d/%d/%d, want rounded left only", tl, tr, bl, br)
		}
		if tl, tr, bl, br := segCornerRadiiOf(bg.Button(2)); tr == 0 || br == 0 || tl != 0 || bl != 0 {
			t.Fatalf("last action corners=%d/%d/%d/%d, want rounded right only", tl, tr, bl, br)
		}
		img := paintSegmented(bg, tk, render.Rect{X: 0, Y: 0, W: m.W, H: m.H})
		b := bg.EntryBounds(1)
		// Fill clear of the centred label (left padding zone).
		if got := img.RGBAAt(b.X+4, b.Y+b.H/2); !pxNear(got, tk.Primary, 8) {
			t.Fatalf("filled action interior=%v, want Primary %v", got, tk.Primary)
		}
		dlg := inputs.NewDialogActionsGroup("dlg", "Cancel", "OK", nil, nil)
		if dlg.Gap != tk.Space(2) || dlg.Gap <= 0 {
			t.Fatalf("DialogActions Gap=%d, want Space(2)=%d", dlg.Gap, tk.Space(2))
		}
		if dlg.Active() != -1 {
			t.Fatalf("DialogActions Active=%d, want -1 (actions never select)", dlg.Active())
		}
	})
}
