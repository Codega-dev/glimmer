package inputs_test

// Avatar geometry and legibility tests for Plan 521: Circular is a true
// circle in every theme, Size drives the box, the frame centres in larger
// bounds, the catalog Size field repaints through SetSize, and initials
// reach 4.5:1 on every hash tone and the Primary fallback in both themes.
//
// Pixel tests draw headless on a CPU surface. The surface starts
// transparent, so unpainted pixels read as ground (alpha 0) and any painted
// pixel — even an anti-aliased fringe — has alpha above 0.

import (
	"fmt"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func paintAvatar(a *inputs.Avatar, w, h int) *canvas.CPUSurface {
	a.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	s := canvas.NewCPUSurface(w, h)
	a.Draw(s)
	return s
}

func alphaAt(s *canvas.CPUSurface, x, y int) uint8 {
	return s.Image().RGBAAt(x, y).A
}

// TestAvatarCircularIsACircle pins the Circle step: a 40px Circular avatar
// paints a true circle (render.Pill) regardless of the theme's global Shape
// — the corners stay ground and the middle of each edge is fully filled.
// Rounded still follows the theme shape (Soft keeps its 8px radius, Sharp
// goes square) and honours an explicit Style BorderRadius; Square fills the
// corner.
func TestAvatarCircularIsACircle(t *testing.T) {
	for _, shape := range []render.ShapeRole{render.Soft, render.Pill, render.Sharp} {
		shape := shape
		t.Run(fmt.Sprintf("circular/shape=%v", shape), func(t *testing.T) {
			th := themes.Light()
			th.Tokens.Shape = shape
			prev := theme.Active()
			theme.SetTheme(th)
			t.Cleanup(func() { theme.SetTheme(prev) })

			a := inputs.NewAvatar("av", "RS")
			if a.Variant != inputs.AvatarCircular {
				t.Fatalf("default Variant = %v, want AvatarCircular", a.Variant)
			}
			s := paintAvatar(a, 40, 40)
			for _, p := range [][2]int{{0, 0}, {39, 0}, {0, 39}, {39, 39}, {3, 3}, {36, 3}, {3, 36}, {36, 36}} {
				if got := alphaAt(s, p[0], p[1]); got != 0 {
					t.Errorf("shape %v: corner pixel (%d,%d) alpha = %#x, want transparent ground",
						shape, p[0], p[1], got)
				}
			}
			for _, p := range [][2]int{{20, 1}, {20, 38}, {1, 20}, {38, 20}} {
				if got := alphaAt(s, p[0], p[1]); got != 0xff {
					t.Errorf("shape %v: edge-centre pixel (%d,%d) alpha = %#x, want fully filled",
						shape, p[0], p[1], got)
				}
			}
		})
	}

	t.Run("rounded/soft-keeps-8px-radius", func(t *testing.T) {
		th := themes.Light()
		th.Tokens.Shape = render.Soft
		prev := theme.Active()
		theme.SetTheme(th)
		t.Cleanup(func() { theme.SetTheme(prev) })

		a := inputs.NewAvatar("av", "RS")
		a.Variant = inputs.AvatarRounded
		s := paintAvatar(a, 40, 40)
		// (2,2) sits just inside the 8px corner arc: mostly covered, with a
		// faint anti-aliased fringe, so it reads clearly filled (> half).
		if got := alphaAt(s, 2, 2); got <= 0x80 {
			t.Errorf("rounded corner pixel (2,2) alpha = %#x, want filled (8px radius)", got)
		}
		if got := alphaAt(s, 0, 0); got != 0 {
			t.Errorf("rounded corner pixel (0,0) alpha = %#x, want transparent", got)
		}
	})

	t.Run("rounded/follows-sharp-theme", func(t *testing.T) {
		th := themes.Light()
		th.Tokens.Shape = render.Sharp
		prev := theme.Active()
		theme.SetTheme(th)
		t.Cleanup(func() { theme.SetTheme(prev) })

		a := inputs.NewAvatar("av", "RS")
		a.Variant = inputs.AvatarRounded
		s := paintAvatar(a, 40, 40)
		if got := alphaAt(s, 0, 0); got != 0xff {
			t.Errorf("rounded-under-Sharp corner (0,0) alpha = %#x, want filled (square)", got)
		}
	})

	t.Run("rounded/explicit-border-radius-wins", func(t *testing.T) {
		th := themes.Light()
		th.Tokens.Shape = render.Sharp
		prev := theme.Active()
		theme.SetTheme(th)
		t.Cleanup(func() { theme.SetTheme(prev) })

		a := inputs.NewAvatar("av", "RS")
		a.Variant = inputs.AvatarRounded
		a.SetStyle(&render.Style{BorderRadius: 12})
		s := paintAvatar(a, 40, 40)
		if got := alphaAt(s, 0, 0); got != 0 {
			t.Errorf("rounded with BorderRadius 12 corner (0,0) alpha = %#x, want transparent", got)
		}
	})

	t.Run("square/fills-corner", func(t *testing.T) {
		prev := theme.Active()
		theme.SetTheme(themes.Light())
		t.Cleanup(func() { theme.SetTheme(prev) })

		a := inputs.NewAvatar("av", "RS")
		a.Variant = inputs.AvatarSquare
		s := paintAvatar(a, 40, 40)
		if got := alphaAt(s, 0, 0); got != 0xff {
			t.Errorf("square corner (0,0) alpha = %#x, want filled", got)
		}
	})
}

// TestAvatarSizeFieldDrivesMeasureAndMin pins the owns-its-size step: a
// direct Size write moves both Measure and Hints.Min, SetSize moves both,
// and an owner's own SetMinSize is never overwritten by a later Measure.
func TestAvatarSizeFieldDrivesMeasureAndMin(t *testing.T) {
	maxC := render.Constraints{MaxW: 200, MaxH: 200}

	a := inputs.NewAvatar("a", "RS")
	a.Size = 24
	if got := a.Measure(maxC); got.W != 24 || got.H != 24 {
		t.Fatalf("direct Size=24: Measure = %v, want 24x24", got)
	}
	if got := a.Hints.Min; got.W != 24 || got.H != 24 {
		t.Fatalf("direct Size=24: Hints.Min = %v, want 24x24", got)
	}

	a.SetSize(32)
	if got := a.Measure(maxC); got.W != 32 || got.H != 32 {
		t.Fatalf("SetSize(32): Measure = %v, want 32x32", got)
	}
	if got := a.Hints.Min; got.W != 32 || got.H != 32 {
		t.Fatalf("SetSize(32): Hints.Min = %v, want 32x32", got)
	}

	a.SetMinSize(30, 30)
	if got := a.Measure(maxC); got.W != 32 || got.H != 32 {
		t.Fatalf("owner min 30 with Size 32: Measure = %v, want 32x32", got)
	}
	if got := a.Hints.Min; got.W != 30 || got.H != 30 {
		t.Fatalf("owner SetMinSize(30,30) was overwritten: Hints.Min = %v", got)
	}
}

// inkRows reports the topmost and bottommost rows holding any ink, and
// whether any ink was found at all.
func inkRows(s *canvas.CPUSurface) (top, bottom int, found bool) {
	img := s.Image()
	b := img.Bounds()
	top, bottom = -1, -1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if img.RGBAAt(x, y).A != 0 {
				if !found {
					top = y
					found = true
				}
				bottom = y
				break
			}
		}
	}
	return top, bottom, found
}

func inkCols(s *canvas.CPUSurface) (left, right int, found bool) {
	img := s.Image()
	b := img.Bounds()
	left, right = -1, -1
	for x := b.Min.X; x < b.Max.X; x++ {
		for y := b.Min.Y; y < b.Max.Y; y++ {
			if img.RGBAAt(x, y).A != 0 {
				if !found {
					left = x
					found = true
				}
				right = x
				break
			}
		}
	}
	return left, right, found
}

// TestAvatarFrameCentredInLargerBounds pins the centred-frame step: laid
// out at 40x56 with Size 40 the ink sits vertically centred, and laid out
// at exactly its size the frame fills the bounds. No label or icon, so the
// ink is the fill alone.
func TestAvatarFrameCentredInLargerBounds(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })

	a := inputs.NewAvatar("a", "")
	a.Size = 40
	s := paintAvatar(a, 40, 56)
	top, bottom, found := inkRows(s)
	if !found {
		t.Fatal("no ink painted in 40x56 bounds")
	}
	if centre := float64(top+bottom) / 2; centre < 27 || centre > 29 {
		t.Errorf("ink rows %d..%d: vertical centre = %.1f, want within 1px of 28", top, bottom, centre)
	}
	if top != 8 || bottom != 47 {
		t.Errorf("ink rows = %d..%d, want 8..47 (40px frame centred in 56px height)", top, bottom)
	}

	exact := inputs.NewAvatar("b", "")
	exact.Size = 40
	s2 := paintAvatar(exact, 40, 40)
	top, bottom, found = inkRows(s2)
	left, right, foundCols := inkCols(s2)
	if !found || !foundCols {
		t.Fatal("no ink painted in 40x40 bounds")
	}
	if top != 0 || bottom != 39 || left != 0 || right != 39 {
		t.Errorf("exact-size ink rows %d..%d cols %d..%d, want full 0..39 span",
			top, bottom, left, right)
	}
}

// avatarResolvedColor reads a catalog color slot (Fill, TextColor) for the
// widget and resolves it against the active theme, so the test observes the
// exact colours Draw paints with through the same seams the host uses.
func avatarResolvedColor(t *testing.T, a *inputs.Avatar, slot string) color.RGBA {
	t.Helper()
	fs, ok := catalog.FieldSpecFor("Avatar", slot)
	if !ok {
		t.Fatalf("Avatar has no catalog field %q", slot)
	}
	cv, ok := fs.Get(a).(theme.ColorValue)
	if !ok {
		t.Fatalf("Avatar %s Get = %T, want theme.ColorValue", slot, fs.Get(a))
	}
	return cv.Resolve(theme.Active().Tokens)
}

// avatarContrastRatio is the WCAG 2.x contrast ratio between two colours.
func avatarContrastRatio(a, b color.RGBA) float64 {
	la, lb := render.RelLuminance(a), render.RelLuminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// TestAvatarInitialsContrast pins the legible-foreground step through the
// real derivation: for both themes, with Fill unset, labels bucketed by
// their resolved fill must cover all 20 hash tones (the ten palette hues at two strengths), and the resolved
// foreground must reach 4.5:1 against each tone — plus the Primary fallback
// (empty label) and AutoColorOff.
func TestAvatarInitialsContrast(t *testing.T) {
	for _, tc := range []struct {
		name string
		th   *theme.Theme
	}{
		{"light", themes.Light()},
		{"dark", themes.Dark()},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			prev := theme.Active()
			theme.SetTheme(tc.th)
			t.Cleanup(func() { theme.SetTheme(prev) })
			tok := theme.Active().Tokens

			byFill := map[color.RGBA]string{}
			for i := 0; len(byFill) < 20 && i < 10000; i++ {
				label := fmt.Sprintf("user-%d", i)
				a := inputs.NewAvatar("probe", label)
				fill := avatarResolvedColor(t, a, "Fill")
				if _, seen := byFill[fill]; !seen {
					byFill[fill] = label
				}
			}
			if len(byFill) != 20 {
				t.Fatalf("labels cover %d distinct fills, want all 20 hash tones", len(byFill))
			}
			for fill, label := range byFill {
				a := inputs.NewAvatar("probe", label)
				fg := avatarResolvedColor(t, a, "TextColor")
				if r := avatarContrastRatio(fg, fill); r < 4.5 {
					t.Errorf("tone fill %#v (label %q): foreground %#v contrast = %.2f, want >= 4.5",
						fill, label, fg, r)
				}
			}

			for _, tc := range []struct {
				name  string
				label string
				off   bool
			}{
				{"primary-fallback", "", false},
				{"autocolor-off", "user-7", true},
			} {
				a := inputs.NewAvatar("probe", tc.label)
				a.AutoColorOff = tc.off
				fill := avatarResolvedColor(t, a, "Fill")
				if fill != tok.Primary {
					t.Errorf("%s: fill = %#v, want Primary %#v", tc.name, fill, tok.Primary)
				}
				fg := avatarResolvedColor(t, a, "TextColor")
				if r := avatarContrastRatio(fg, fill); r < 4.5 {
					t.Errorf("%s: foreground %#v on %#v contrast = %.2f, want >= 4.5",
						tc.name, fg, fill, r)
				}
			}
		})
	}
}

// TestAvatarCatalogSizeRepaints pins the catalog seam: writing the Style
// Size field routes through SetSize, so Measure follows the write.
func TestAvatarCatalogSizeRepaints(t *testing.T) {
	fs, ok := catalog.FieldSpecFor("Avatar", "Size")
	if !ok {
		t.Fatal("Avatar has no catalog field Size")
	}
	maxC := render.Constraints{MaxW: 200, MaxH: 200}
	a := inputs.NewAvatar("a", "RS")
	if got := a.Measure(maxC); got.W != 40 || got.H != 40 {
		t.Fatalf("initial Measure = %v, want 40x40", got)
	}
	fs.Set(a, 32)
	if got := fs.Get(a); got != 32 {
		t.Fatalf("catalog Size Get after Set = %v, want 32", got)
	}
	if got := a.Measure(maxC); got.W != 32 || got.H != 32 {
		t.Fatalf("Measure after catalog Size=32 = %v, want 32x32", got)
	}
}
