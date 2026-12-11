package inputs_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// This file is package inputs_test so it can build the real Light and Dark
// themes (themes imports inputs). Plan 678: surfaces separate.

// stepThemes are the two shipped themes every surface rule must hold in.
var stepThemes = []struct {
	name string
	th   func() *theme.Theme
}{
	{"Light", themes.Light},
	{"Dark", themes.Dark},
}

// useTheme installs th for the rest of the test and restores the previous one.
func useTheme(t *testing.T, th *theme.Theme) {
	t.Helper()
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	theme.SetTheme(th)
}

// minSurfaceStep is the least contrast a stepped surface keeps against its
// parent: two ladder steps measure about 1.15:1 on Surface in light.
const minSurfaceStep = 1.12

func chanDiff(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

// nearRGBA reports whether a and b differ by at most tol in every channel.
func nearRGBA(a, b color.RGBA, tol int) bool {
	return chanDiff(a.R, b.R) <= tol && chanDiff(a.G, b.G) <= tol &&
		chanDiff(a.B, b.B) <= tol && chanDiff(a.A, b.A) <= tol
}

// overGround composites the straight-alpha colour c over the opaque ground g.
func overGround(c, g color.RGBA) color.RGBA {
	a := int(c.A)
	mix := func(x, y uint8) uint8 { return uint8((int(x)*a + int(y)*(255-a) + 127) / 255) }
	return color.RGBA{R: mix(c.R, g.R), G: mix(c.G, g.G), B: mix(c.B, g.B), A: 0xff}
}

// groundSurface returns a w×h CPU surface painted in c.
func groundSurface(w, h int, c color.RGBA) *canvas.CPUSurface {
	s := canvas.NewCPUSurface(w, h)
	s.FillRect(s.Bounds(), c)
	return s
}

func TestSurfaceTwoStepsFrom(t *testing.T) {
	for _, tc := range stepThemes {
		t.Run(tc.name, func(t *testing.T) {
			useTheme(t, tc.th())
			tok := theme.Active().Tokens
			cases := []struct {
				name         string
				parent, want color.RGBA
			}{
				{"ground→Surface", tok.SurfaceDim, tok.Surface},
				{"SurfaceLow→SurfaceHigh", tok.SurfaceLow, tok.SurfaceHigh},
				{"Surface→SurfaceHighest", tok.Surface, tok.SurfaceHighest},
				// The top of the ladder steps DOWN two, never one or clamped.
				{"SurfaceHigh→SurfaceLow", tok.SurfaceHigh, tok.SurfaceLow},
				{"SurfaceHighest→Surface", tok.SurfaceHighest, tok.Surface},
			}
			for _, c := range cases {
				got := tok.SurfaceTwoStepsFrom(c.parent)
				if got != c.want {
					t.Errorf("%s: got %v, want %v", c.name, got, c.want)
				}
				if r := render.ContrastRatio(got, c.parent); r < minSurfaceStep {
					t.Errorf("%s: ratio to parent %.3f:1, want ≥ %.2f:1", c.name, r, minSurfaceStep)
				}
			}

			// A custom mid-grey that is no ladder tone steps from its nearest
			// tone: one unit off Surface is nearest Surface, so it steps to
			// SurfaceHighest.
			custom := tok.Surface
			if custom.R < 0xff {
				custom.R++
			} else {
				custom.R--
			}
			if got := tok.SurfaceTwoStepsFrom(custom); got != tok.SurfaceHighest {
				t.Errorf("custom %v (nearest Surface): got %v, want SurfaceHighest %v", custom, got, tok.SurfaceHighest)
			}
		})
	}
}

// cardPixel samples the centre of a laid-out card.
func cardPixel(img *image.RGBA, c *inputs.Card) color.RGBA {
	b := c.Bounds()
	return img.RGBAAt(b.X+b.W/2, b.Y+b.H/2)
}

func TestFilledCardVisibleOnParent(t *testing.T) {
	for _, tc := range stepThemes {
		t.Run(tc.name, func(t *testing.T) {
			useTheme(t, tc.th())
			tok := theme.Active().Tokens
			const W, H = 320, 240
			cardRect := render.Rect{X: 60, Y: 60, W: 160, H: 100}
			parentAt := image.Pt(8, H/2) // inside the parent's padding, clear of the card

			check := func(name string, img *image.RGBA, card *inputs.Card, parentWant, cardWant color.RGBA) {
				t.Helper()
				p, c := img.RGBAAt(parentAt.X, parentAt.Y), cardPixel(img, card)
				if !nearRGBA(p, parentWant, 1) {
					t.Errorf("%s: parent pixel %v, want %v", name, p, parentWant)
				}
				if !nearRGBA(c, cardWant, 1) {
					t.Errorf("%s: card pixel %v, want %v", name, c, cardWant)
				}
				if c == p {
					t.Errorf("%s: card pixel equals its parent's (%v): the card is invisible", name, c)
				}
				if r := render.ContrastRatio(c, p); r < minSurfaceStep {
					t.Errorf("%s: card vs parent %.3f:1, want ≥ %.2f:1", name, r, minSurfaceStep)
				}
			}

			// Inside a Filled Container (Surface): SurfaceHighest.
			{
				parent := inputs.NewContainer("parent")
				card := inputs.NewCard("card")
				card.SetCardVariant(inputs.CardFilled)
				parent.AddChild(card)
				parent.Layout(render.Rect{W: W, H: H})
				card.Layout(cardRect)
				s := groundSurface(W, H, tok.SurfaceDim)
				parent.Draw(s)
				check("in a Filled Container", s.Image(), card, tok.Surface, tok.SurfaceHighest)
			}

			// Directly on the ground: Surface, as a card has always looked there.
			{
				card := inputs.NewCard("card")
				card.SetCardVariant(inputs.CardFilled)
				card.Layout(cardRect)
				s := groundSurface(W, H, tok.SurfaceDim)
				card.Draw(s)
				check("on the ground", s.Image(), card, tok.SurfaceDim, tok.Surface)
			}

			// Inside an Elevated card (SurfaceHigh): two steps DOWN, SurfaceLow.
			{
				outer := inputs.NewCard("outer")
				card := inputs.NewCard("card")
				card.SetCardVariant(inputs.CardFilled)
				outer.AddChild(card) // into the outer card's body; its layout places it
				outer.Layout(render.Rect{W: W, H: H})
				s := groundSurface(W, H, tok.SurfaceDim)
				outer.Draw(s)
				check("in an Elevated card", s.Image(), card, tok.SurfaceHigh, tok.SurfaceLow)
			}

			// A Fill override still wins.
			{
				want := color.RGBA{R: 0x12, G: 0x60, B: 0x34, A: 0xff}
				parent := inputs.NewContainer("parent")
				card := inputs.NewCard("card")
				card.SetCardVariant(inputs.CardFilled)
				card.Fill = theme.ColorValueForColor(want)
				parent.AddChild(card)
				parent.Layout(render.Rect{W: W, H: H})
				card.Layout(cardRect)
				s := groundSurface(W, H, tok.SurfaceDim)
				parent.Draw(s)
				if got := cardPixel(s.Image(), card); got != want {
					t.Errorf("Fill override: card pixel %v, want %v", got, want)
				}
			}

			// Elevated and Outlined cards on a Surface container render as
			// before: SurfaceHigh and Surface.
			for _, v := range []struct {
				name string
				v    inputs.CardVariant
				want color.RGBA
			}{
				{"Elevated", inputs.CardElevated, tok.SurfaceHigh},
				{"Outlined", inputs.CardOutlined, tok.Surface},
			} {
				parent := inputs.NewContainer("parent")
				card := inputs.NewCard("card")
				card.SetCardVariant(v.v)
				parent.AddChild(card)
				parent.Layout(render.Rect{W: W, H: H})
				card.Layout(cardRect)
				s := groundSurface(W, H, tok.SurfaceDim)
				parent.Draw(s)
				if got := cardPixel(s.Image(), card); !nearRGBA(got, v.want, 1) {
					t.Errorf("%s card: pixel %v, want %v (unchanged)", v.name, got, v.want)
				}
			}

			// A plain Filled Container does not step: it is still Surface.
			{
				parent := inputs.NewContainer("parent")
				child := inputs.NewContainer("child")
				parent.AddChild(child)
				if got := child.EffectiveFill(); got != tok.Surface {
					t.Errorf("nested Filled Container: fill %v, want Surface %v (containers do not step)", got, tok.Surface)
				}
			}
		})
	}
}

// fieldOnHigh lays w out at r and paints it over a SurfaceHigh-filled surface.
func fieldOnHigh(w interface {
	Layout(render.Rect)
	Draw(canvas.Surface)
}, r render.Rect, W, H int) *image.RGBA {
	s := groundSurface(W, H, theme.Active().Tokens.SurfaceHigh)
	w.Layout(r)
	w.Draw(s)
	return s.Image()
}

func TestOutlinedFieldTransparent(t *testing.T) {
	for _, tc := range stepThemes {
		t.Run(tc.name, func(t *testing.T) {
			useTheme(t, tc.th())
			tok := theme.Active().Tokens
			const W, H = 300, 120
			// The disabled ring is OnSurface at the disabled-container opacity
			// (Plan 690's Material 3 disabled state).
			disabled := render.WithOpacity(tok.OnSurface, render.DisabledContainerOpacity)
			states := []struct {
				name   string
				set    func(*inputs.TextInput)
				border color.RGBA
			}{
				{"resting", func(*inputs.TextInput) {}, tok.Outline},
				{"focused", func(ti *inputs.TextInput) { ti.SetFocused(true) }, tok.Primary},
				{"error", func(ti *inputs.TextInput) { ti.SetError(true) }, tok.Error},
				{"disabled", func(ti *inputs.TextInput) { ti.SetEnabled(false) }, overGround(disabled, tok.SurfaceHigh)},
			}
			for _, st := range states {
				ti := inputs.NewTextInput("ti")
				ti.SetVariant(theme.TextInputOutlined)
				st.set(ti)
				h := ti.Measure(render.Constraints{}).H
				r := render.Rect{X: 20, Y: 20, W: 240, H: h}
				img := fieldOnHigh(ti, r, W, H)
				// Body: right of centre, clear of any text.
				if got := img.RGBAAt(r.X+r.W*3/4, r.Y+r.H/2); !nearRGBA(got, tok.SurfaceHigh, 1) {
					t.Errorf("TextInput %s: body pixel %v, want the parent's SurfaceHigh %v", st.name, got, tok.SurfaceHigh)
				}
				if got := img.RGBAAt(r.X, r.Y+r.H/2); !nearRGBA(got, st.border, 3) {
					t.Errorf("TextInput %s: border pixel %v, want %v", st.name, got, st.border)
				}
			}

			cb := inputs.NewComboBox("cb", []string{"a", "b"})
			cb.Trigger().SetVariant(theme.TextInputOutlined)
			h := cb.Measure(render.Constraints{}).H
			r := render.Rect{X: 20, Y: 20, W: 240, H: h}
			img := fieldOnHigh(cb, r, W, H)
			if got := img.RGBAAt(r.X+r.W/2, r.Y+r.H/2); !nearRGBA(got, tok.SurfaceHigh, 1) {
				t.Errorf("ComboBox: body pixel %v, want the parent's SurfaceHigh %v", got, tok.SurfaceHigh)
			}
			if got := img.RGBAAt(r.X, r.Y+r.H/2); !nearRGBA(got, tok.Outline, 3) {
				t.Errorf("ComboBox: border pixel %v, want Outline %v", got, tok.Outline)
			}
		})
	}
}

func TestOutlinedNotchIsAGap(t *testing.T) {
	for _, tc := range stepThemes {
		t.Run(tc.name, func(t *testing.T) {
			useTheme(t, tc.th())
			tok := theme.Active().Tokens
			const W, H = 300, 120
			const label = "Name"
			ti := inputs.NewTextInput("ti")
			ti.SetVariant(theme.TextInputOutlined)
			ti.SetLabel(label)
			ti.SetText("value")
			ti.SetFocused(true)
			h := ti.Measure(render.Constraints{}).H
			r := render.Rect{X: 20, Y: 20, W: 240, H: h}
			img := fieldOnHigh(ti, r, W, H)

			// The top border's row: the first Primary pixel down a column far
			// right of the label.
			colX := r.X + r.W - 30
			borderY := -1
			for y := r.Y; y < r.Y+r.H; y++ {
				if nearRGBA(img.RGBAAt(colX, y), tok.Primary, 3) {
					borderY = y
					break
				}
			}
			if borderY < 0 {
				t.Fatal("no top border found")
			}
			padL := theme.FieldPadding(tok).Left
			labelW := render.MeasureRichText(label, theme.UIText(theme.UITextStyleCaption)) + 4
			left, right := r.X+padL-2, r.X+padL-2+labelW-1 // the notch's 2px halo ends
			for _, x := range []int{left, left + 1, right - 1, right} {
				if got := img.RGBAAt(x, borderY); !nearRGBA(got, tok.SurfaceHigh, 1) {
					t.Errorf("notch at (%d,%d) = %v, want the parent's SurfaceHigh %v (a gap, not a patch)", x, borderY, got, tok.SurfaceHigh)
				}
			}
			for _, x := range []int{left - 2, right + 2} {
				if got := img.RGBAAt(x, borderY); !nearRGBA(got, tok.Primary, 3) {
					t.Errorf("border beside the notch at (%d,%d) = %v, want Primary %v", x, borderY, got, tok.Primary)
				}
			}
		})
	}
}

func TestDarkPapersHaveOutline(t *testing.T) {
	for _, tc := range stepThemes {
		t.Run(tc.name, func(t *testing.T) {
			useTheme(t, tc.th())
			tok := theme.Active().Tokens
			dark := tc.name == "Dark"
			const W, H = 900, 700
			edgeWant := tok.SurfaceHigh // the paper fill: no outline
			if dark {
				edgeWant = tok.OutlineVariant
			}

			// A Popover paper (unanchored: the paper is its bounds).
			paper := render.Rect{X: 100, Y: 100, W: 200, H: 160}
			pop := inputs.NewPopover("pop", nil, nil)
			pop.SetBounds(paper)
			s := groundSurface(W, H, tok.SurfaceDim)
			pop.Draw(s)
			img := s.Image()
			if got := img.RGBAAt(paper.X, paper.Y+paper.H/2); !nearRGBA(got, edgeWant, 3) {
				t.Errorf("Popover paper edge = %v, want %v", got, edgeWant)
			}
			if !dark {
				// Light is byte-identical to the base paper: shadow, then the
				// borderless menu surface.
				ref := groundSurface(W, H, tok.SurfaceDim)
				st := *inputs.MenuSurfaceChrome(tok)
				st.BorderRadius = theme.ShapeRadius(tok.Shape, paper.W, paper.H)
				render.DrawElevationShadowRounded(ref, paper, st.BorderRadius, st.Elevation)
				render.DrawBackgroundBorder(ref, &st, paper)
				if !sameImage(img, ref.Image()) {
					t.Error("light Popover paper differs from the base render")
				}
			}

			// A floating Dialog.
			d := dialogs.NewDialog("dlg")
			d.DesignMode = true
			d.Show(W, H)
			t.Cleanup(d.Close)
			b := d.Bounds()
			s = groundSurface(W, H, tok.SurfaceDim)
			d.Draw(s)
			img = s.Image()
			if got := img.RGBAAt(b.X, b.Y+b.H/2); !nearRGBA(got, edgeWant, 3) {
				t.Errorf("Dialog edge = %v, want %v", got, edgeWant)
			}
			if !dark {
				ref := groundSurface(W, H, tok.SurfaceDim)
				fill := tok.SurfaceHigh
				radius := theme.ShapeRadius(d.Shape(), b.W, b.H)
				st := render.Style{BackgroundColor: &fill, BorderRadius: radius, Elevation: 3}
				render.DrawElevationShadowRounded(ref, b, radius, 3)
				render.DrawBackgroundBorder(ref, &st, b)
				if !sameImage(img, ref.Image()) {
					t.Error("light Dialog differs from the base render")
				}
			}

			// The MenuBar strip is not a floating paper: no outline in either theme.
			mb := inputs.NewMenuBar("mb")
			mb.Add("File", inputs.NewMenu("file", []menus.MenuItem{{Label: "Open"}}))
			strip := render.Rect{X: 40, Y: 40, W: 400, H: mb.Measure(render.Constraints{}).H}
			mb.SetBounds(strip)
			s = groundSurface(W, H, tok.SurfaceDim)
			mb.Draw(s)
			if got := s.Image().RGBAAt(strip.X, strip.Y+strip.H/2); !nearRGBA(got, tok.SurfaceHigh, 1) {
				t.Errorf("MenuBar strip edge = %v, want its fill SurfaceHigh %v (no outline)", got, tok.SurfaceHigh)
			}
		})
	}
}

func sameImage(a, b *image.RGBA) bool {
	if a.Bounds() != b.Bounds() {
		return false
	}
	for i := range a.Pix {
		if a.Pix[i] != b.Pix[i] {
			return false
		}
	}
	return true
}
