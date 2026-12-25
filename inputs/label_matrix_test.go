package inputs

import (
	"fmt"
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// --- harness ---------------------------------------------------------------
//
// The matrix below paints a Label onto a white surface in a single ink colour
// and reads the result back, so every assertion compares a claim the widget
// makes (Measure, IconRect, EndIconRect, TextRect) against the pixels it
// actually painted. Tests that recompute the layout math and check it against
// itself pass while Draw and its accessors drift apart — which is exactly the
// class of bug that reaches a designer as "the click misses the icon" or "the
// caption sits under the chevron".

// labelInk is the one colour every painted thing in the matrix uses, chosen so
// no anti-aliased blend of it and the white ground can be mistaken for ground.
var labelInk = color.RGBA{R: 0xd0, A: 0xff}

// matrixTheme installs a deterministic theme with a real icon provider. The
// provider matters: half the matrix resolves glyphs through IconName, and a
// theme without one silently paints nothing (a blank image, no error).
func matrixTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{
		Tokens: theme.Tokens{
			SpacingBase:      4,
			BaseFontSize:     14,
			SurfaceDim:       color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
			OnSurface:        labelInk,
			OnSurfaceVariant: labelInk,
		},
		Icons: material.Set,
	})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// paint lays l out at w×h (origin 0,0), draws it over a white ground, and
// returns the image.
func paint(l *Label, w, h int) *image.RGBA {
	l.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	s := canvas.NewCPUSurface(w, h)
	s.FillRect(image.Rect(0, 0, w, h), color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
	l.Draw(s)
	return s.Image()
}

// inkBox returns the bounding box of painted (non-ground) pixels within the
// column range [x0, x1), or an empty rect when nothing was painted there.
// Restricting by column lets a caller ask "did anything paint under the end
// icon slot?" without re-deriving the layout.
func inkBox(img *image.RGBA, x0, x1 int) render.Rect {
	minX, minY, maxX, maxY := 1<<30, 1<<30, -1, -1
	b := img.Bounds()
	if x0 < b.Min.X {
		x0 = b.Min.X
	}
	if x1 > b.Max.X {
		x1 = b.Max.X
	}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := x0; x < x1; x++ {
			c := img.RGBAAt(x, y)
			if c.R > 0xf0 && c.G > 0xf0 && c.B > 0xf0 && c.A == 0xff {
				continue // ground
			}
			if c.A == 0 {
				continue // untouched
			}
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
	if maxX < 0 {
		return render.Rect{}
	}
	return render.Rect{X: minX, Y: minY, W: maxX - minX + 1, H: maxY - minY + 1}
}

// allInk is inkBox over the whole image.
func allInk(img *image.RGBA) render.Rect { return inkBox(img, 0, img.Bounds().Dx()) }

// --- the configuration matrix ----------------------------------------------

// labelCase is one point in Label's configuration space.
type labelCase struct {
	name string
	set  func(*Label)
}

// contentCases sweeps the axes that decide what a Label paints: which icon
// slots are filled, whether the icon stacks, the text length, the truncation
// mode, alignment, wrapping, and an explicit type face. Each is applied to a
// fresh label so cases never contaminate each other.
func contentCases() []labelCase {
	texts := []struct{ name, text string }{
		{"empty", ""},
		{"short", "Hi"},
		{"long", "A caption long enough to overflow a narrow label"},
		{"multiline", "first line\nsecond line\nthird"},
		{"unicode", "→ café 日本語 ✓"},
	}
	icons := []struct {
		name string
		set  func(*Label)
	}{
		{"noicon", func(*Label) {}},
		{"lead", func(l *Label) { l.IconName = "home" }},
		{"end", func(l *Label) { l.EndIconName = "arrow_forward" }},
		{"both", func(l *Label) { l.IconName = "home"; l.EndIconName = "arrow_forward" }},
		{"above", func(l *Label) { l.IconName = "home"; l.IconAbove = true }},
		{"smalllead", func(l *Label) { l.IconName = "home"; l.IconSize = 12 }},
	}
	modes := []struct {
		name string
		set  func(*Label)
	}{
		{"plain", func(*Label) {}},
		{"ellipsis", func(l *Label) { l.Truncate = TruncateEllipsis }},
		{"wrap", func(l *Label) { l.Wrap = true }},
		{"center", func(l *Label) { l.Align = TextAlignCenter }},
		{"right", func(l *Label) { l.Align = TextAlignRight }},
		{"title", func(l *Label) { l.Typography = theme.UITextStyleTitle }},
		{"overline", func(l *Label) { l.Typography = theme.UITextStyleOverline }},
		{"attr", func(l *Label) { l.TextAttr = &render.TextAttr{FontSize: 22, Proportional: true} }},
		{"attr-center", func(l *Label) {
			l.TextAttr = &render.TextAttr{FontSize: 14, Proportional: true}
			l.Align = TextAlignCenter
		}},
		{"attr-ellipsis", func(l *Label) {
			l.TextAttr = &render.TextAttr{FontSize: 14, Proportional: true}
			l.Truncate = TruncateEllipsis
		}},
	}
	var out []labelCase
	for _, tx := range texts {
		for _, ic := range icons {
			for _, m := range modes {
				tx, ic, m := tx, ic, m
				out = append(out, labelCase{
					name: fmt.Sprintf("%s/%s/%s", tx.name, ic.name, m.name),
					set: func(l *Label) {
						l.Text = tx.text
						ic.set(l)
						m.set(l)
					},
				})
			}
		}
	}
	return out
}

// newCase builds a fresh label for c with the matrix ink colour.
func newCase(c labelCase) *Label {
	l := NewLabel("m", "")
	l.SetTextColor(labelInk)
	c.set(l)
	return l
}

// --- invariants ------------------------------------------------------------

// matrixSizes spans the shapes a parent layout actually hands a label: nothing,
// a single pixel, tighter than any glyph, a typical row, and far more room than
// the content needs.
var matrixSizes = []struct {
	name string
	w, h int
}{
	{"zero", 0, 0},
	{"pixel", 1, 1},
	{"sliver", 3, 40},
	{"squashed", 200, 4},
	{"row", 200, 24},
	{"narrow", 40, 24},
	{"tall", 200, 120},
	{"huge", 2000, 400},
}

// TestLabel_MatrixDrawsAtEverySize sweeps the whole configuration matrix over
// every bounds shape a layout can impose. A widget owns its own degenerate
// cases: a parent that hands it 3px of width, or none at all, must not be able
// to panic it.
//
// The subtests run in parallel: each builds its own Label and surface. The
// global theme is installed by matrixTheme before they start and its Cleanup
// runs only after every parallel subtest has finished (and before the next
// top-level test starts), so the theme is never switched under them.
func TestLabel_MatrixDrawsAtEverySize(t *testing.T) {
	matrixTheme(t)
	for _, c := range contentCases() {
		for _, sz := range matrixSizes {
			c, sz := c, sz
			t.Run(c.name+"/"+sz.name, func(t *testing.T) {
				t.Parallel()
				l := newCase(c)
				l.Measure(render.Constraints{MaxW: sz.w, MaxH: sz.h})
				paint(l, sz.w, sz.h)
			})
		}
	}
}

// TestLabel_MeasureIsPureAndRepeatable: Measure is called several times per
// frame by a layout probing its children, so it must be a function of the
// label's state, not a step that mutates it. A Measure that memoises into the
// widget makes a second pass disagree with the first — the "the label is the
// right size only after two frames" class of bug.
func TestLabel_MeasureIsPureAndRepeatable(t *testing.T) {
	matrixTheme(t)
	for _, c := range contentCases() {
		c := c
		t.Run(c.name, func(t *testing.T) {
			l := newCase(c)
			before := fmt.Sprintf("%q|%v|%v|%v|%v|%v|%v|%v", l.Text, l.Typography, l.Align,
				l.Truncate, l.Wrap, l.IconName, l.EndIconName, l.IconAbove)

			cons := render.Constraints{MaxW: 160, MaxH: 200}
			first := l.Measure(cons)
			second := l.Measure(cons)
			if first != second {
				t.Errorf("Measure not repeatable: %+v then %+v", first, second)
			}
			after := fmt.Sprintf("%q|%v|%v|%v|%v|%v|%v|%v", l.Text, l.Typography, l.Align,
				l.Truncate, l.Wrap, l.IconName, l.EndIconName, l.IconAbove)
			if before != after {
				t.Errorf("Measure mutated the label:\n before %s\n after  %s", before, after)
			}
			// Measuring at a size must not change what an unconstrained measure
			// reports — a wrapping label that caches its wrap width would.
			free := l.Measure(render.Constraints{})
			l2 := newCase(c)
			if fresh := l2.Measure(render.Constraints{}); fresh != free {
				t.Errorf("an intermediate constrained Measure changed the free measure: %+v, fresh %+v", free, fresh)
			}
		})
	}
}

// leadingPinned reports whether every mark l paints is anchored to its leading
// edge, so widening the bounds cannot legitimately spread the ink. Centred and
// right-aligned text, a right-anchored end icon, a stacked (horizontally
// centred) icon, and the centred icon of a text-less label all move with the
// bounds — for those, a change in ink EXTENT says nothing about clipping.
func leadingPinned(l *Label) bool {
	switch {
	case l.Align != TextAlignLeft:
		return false
	case l.EndIcon != nil || l.EndIconName != "":
		return false
	case l.IconAbove:
		return false
	}
	iconW, _ := l.resolveLeadingIconSize()
	return !(iconW > 0 && l.displayText() == "")
}

// TestLabel_NaturalSizeFitsWhatItPaints is the contract between Measure and
// Draw: the size a label asks for must be enough to paint its content. A parent
// that honours the request exactly — a shrink-to-fit row, a Tree cell, a
// Container sized to its child — is then guaranteed not to clip it.
//
// The probe is differential: paint once at the natural size and once with 60px
// of slack, and compare the INK EXTENT. Height is compared for every case
// (nothing about extra height legitimately grows the mark). Width is compared
// only where the layout is leading-pinned, since centring and right-anchoring
// spread the ink on purpose.
func TestLabel_NaturalSizeFitsWhatItPaints(t *testing.T) {
	matrixTheme(t)
	cases := contentCases()
	if testing.Short() && len(cases) > 0 {
		kept := cases[:0]
		for i, c := range cases {
			if i%5 == 0 || i == len(cases)-1 {
				kept = append(kept, c)
			}
		}
		cases = kept
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			nat := newCase(c).Measure(render.Constraints{})
			if nat.H <= 0 {
				t.Fatalf("natural height must be positive, got %+v", nat)
			}
			tight := allInk(paint(newCase(c), nat.W, nat.H))
			withSlack := paint(newCase(c), nat.W+60, nat.H+60)
			slack := allInk(withSlack)
			if slack.IsEmpty() {
				return // nothing to paint (an empty label with no icon)
			}
			if tight.H < slack.H {
				t.Errorf("natural height %d clips the content: %dpx of ink with slack, %dpx at natural size",
					nat.H, slack.H, tight.H)
			}
			if leadingPinned(newCase(c)) && naturalWidthClips(withSlack, nat.W) {
				t.Errorf("natural width %d clips %.2f ink-pixels (%dpx of ink with slack, %dpx at natural size)",
					nat.W, clippedInkCoverage(withSlack, nat.W), slack.W, tight.W)
			}
		})
	}
}

// clippedInkLimit is how much ink, in fully-covered pixels, a natural width
// may leave in the columns it clips. Rounding an advance to a whole pixel can
// put a 6%-covered antialiased edge pixel (0.063 px of ink) beyond the natural
// width; that is invisible. BASE's lighter edge columns (a 249/255 pixel,
// 0.024 px) are below it too. A clipped letter stem puts a vertical run of
// solid ink in the cut column — several pixels, far above this limit — so the
// gate still fails when a natural width really cuts a glyph.
const clippedInkLimit = 0.5

// inkCoverage is the fraction of one pixel painted with labelInk over the
// opaque white ground: 0 for ground, 1 for solid ink. labelInk is (0xd0,0,0),
// so the green channel runs from 255 (ground) to 0 (ink) linearly with
// coverage.
func inkCoverage(c color.RGBA) float64 {
	cov := float64(255-int(c.G)) / 255
	if cov < 0 {
		return 0
	}
	if cov > 1 {
		return 1
	}
	return cov
}

// clippedInkCoverage sums the ink coverage, in fully-covered pixels, in every
// column from x0 to the right edge of img.
func clippedInkCoverage(img *image.RGBA, x0 int) float64 {
	b := img.Bounds()
	if x0 < b.Min.X {
		x0 = b.Min.X
	}
	total := 0.0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := x0; x < b.Max.X; x++ {
			total += inkCoverage(img.RGBAAt(x, y))
		}
	}
	return total
}

// naturalWidthClips reports whether the columns a natural width cuts hold
// more ink than clippedInkLimit allows.
func naturalWidthClips(slack *image.RGBA, natW int) bool {
	return clippedInkCoverage(slack, natW) > clippedInkLimit
}

// TestLabel_ClippedStemFailsTheNaturalWidthGate checks the natural-width gate
// against the pixel coverage it is meant to measure: a faint antialiased edge
// (the 6%-grey TARGET column, and BASE's lighter 249/255 edge) passes, while a
// clipped letter stem — solid ink in the cut column — fails.
func TestLabel_ClippedStemFailsTheNaturalWidthGate(t *testing.T) {
	const natW, h = 10, 16
	blank := func() *image.RGBA {
		img := image.NewRGBA(image.Rect(0, 0, natW+1, h))
		for y := 0; y < h; y++ {
			for x := 0; x <= natW; x++ {
				img.SetRGBA(x, y, color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
			}
		}
		return img
	}
	for _, tc := range []struct {
		name  string
		pixel color.RGBA
	}{
		{"target-6pct", color.RGBA{R: 252, G: 239, B: 239, A: 0xff}},
		{"base-edge-249", color.RGBA{R: 254, G: 249, B: 249, A: 0xff}},
	} {
		edge := blank()
		// The faint pixel lies in the column the natural width clips.
		edge.SetRGBA(natW, 5, tc.pixel)
		if naturalWidthClips(edge, natW) {
			t.Errorf("%s edge pixel coverage %.3f is rejected by the %.2f limit",
				tc.name, clippedInkCoverage(edge, natW), clippedInkLimit)
		}
	}
	stem := blank()
	for y := 2; y < 12; y++ {
		stem.SetRGBA(natW, y, labelInk)
	}
	if !naturalWidthClips(stem, natW) {
		t.Fatalf("clipped letter stem coverage %.2f is not over the %.2f limit",
			clippedInkCoverage(stem, natW), clippedInkLimit)
	}
}

// transparentIcon is a fully transparent square: it reserves an icon slot and
// paints nothing, so any ink found inside its rect came from something else.
func transparentIcon(size int) image.Image { return image.NewRGBA(image.Rect(0, 0, size, size)) }

// rectsOverlap reports whether two non-empty rects share any area.
func rectsOverlap(a, b render.Rect) bool {
	if a.IsEmpty() || b.IsEmpty() {
		return false
	}
	return a.X < b.Right() && b.X < a.Right() && a.Y < b.Bottom() && b.Y < a.Bottom()
}

// TestLabel_SlotRectsNeverCollide: IconRect, TextRect and EndIconRect are the
// hit-testing contract — a host routes a click to "the icon" or "the text" by
// asking which one contains the point. Overlapping slots make that question
// ambiguous, and a slot that leaves the bounds routes clicks the label never
// receives.
func TestLabel_SlotRectsNeverCollide(t *testing.T) {
	matrixTheme(t)
	for _, c := range contentCases() {
		// Sizes at or above the label's own request. Below it the label is being
		// asked to show more than it said it could, and the slots have nowhere
		// left to go — overlap there is the caller's squeeze, not a layout bug.
		nat := newCase(c).Measure(render.Constraints{})
		for _, sz := range []struct {
			name string
			w, h int
		}{{"natural", nat.W, nat.H}, {"row", 200, 24}, {"tall", 200, 90}} {
			c, sz := c, sz
			if sz.w < nat.W || sz.h < nat.H {
				continue
			}
			t.Run(c.name+"/"+sz.name, func(t *testing.T) {
				l := newCase(c)
				l.Layout(render.Rect{W: sz.w, H: sz.h})
				bounds := l.Bounds()
				icon, endIcon, text := l.IconRect(), l.EndIconRect(), l.TextRect()

				for name, r := range map[string]render.Rect{"IconRect": icon, "EndIconRect": endIcon, "TextRect": text} {
					if r.IsEmpty() {
						continue
					}
					if r.X < bounds.X || r.Y < bounds.Y || r.Right() > bounds.Right() || r.Bottom() > bounds.Bottom() {
						t.Errorf("%s %+v escapes the bounds %+v", name, r, bounds)
					}
				}
				if rectsOverlap(icon, endIcon) {
					t.Errorf("the two icon slots overlap: IconRect %+v, EndIconRect %+v", icon, endIcon)
				}
				if rectsOverlap(icon, text) {
					t.Errorf("IconRect %+v overlaps TextRect %+v", icon, text)
				}
				if rectsOverlap(endIcon, text) {
					t.Errorf("EndIconRect %+v overlaps TextRect %+v", endIcon, text)
				}
			})
		}
	}
}

// TestLabel_IconRectTracksThePaintedGlyph: IconRect is what a host hit-tests
// against, so it has to follow the glyph wherever Draw puts it — including the
// tight-container case where Draw erodes the padding to keep the icon visible.
// A rect derived from the UNERODED padding sits below the glyph exactly when
// the row is short, which is when icon rows are most common.
func TestLabel_IconRectTracksThePaintedGlyph(t *testing.T) {
	matrixTheme(t)
	for _, pad := range []int{0, 6} {
		for _, sz := range []struct {
			name string
			w, h int
		}{{"roomy", 80, 60}, {"row", 80, 28}, {"tight", 80, 20}, {"squeezed", 80, 14}} {
			pad, sz := pad, sz
			t.Run(fmt.Sprintf("pad%d/%s", pad, sz.name), func(t *testing.T) {
				l := NewLabel("i", "")
				l.SetTextColor(labelInk)
				l.IconName = "home"
				l.SetPaddingTop(float64(pad))
				l.SetPaddingBottom(float64(pad))
				img := paint(l, sz.w, sz.h)
				ink := allInk(img)
				if ink.IsEmpty() {
					t.Fatal("icon painted nothing")
				}
				r := l.IconRect()
				if ink.Y < r.Y || ink.Bottom() > r.Bottom() {
					t.Errorf("glyph ink rows [%d,%d) fall outside IconRect rows [%d,%d)",
						ink.Y, ink.Bottom(), r.Y, r.Bottom())
				}
				if ink.X < r.X || ink.Right() > r.Right() {
					t.Errorf("glyph ink cols [%d,%d) fall outside IconRect cols [%d,%d)",
						ink.X, ink.Right(), r.X, r.Right())
				}
			})
		}
	}
}

// TestLabel_TextStaysClearOfTheEndIcon: the trailing icon owns the right edge,
// so the text has to be fitted and aligned inside what is LEFT of it. The probe
// uses a transparent end icon — it reserves the slot and paints nothing, so any
// ink inside EndIconRect is text that ran under the glyph.
func TestLabel_TextStaysClearOfTheEndIcon(t *testing.T) {
	matrixTheme(t)
	const long = "A caption long enough to overflow a narrow label"
	for _, mode := range []labelCase{
		{"plain", func(*Label) {}},
		{"ellipsis", func(l *Label) { l.Truncate = TruncateEllipsis }},
		{"center", func(l *Label) { l.Align = TextAlignCenter }},
		{"right", func(l *Label) { l.Align = TextAlignRight }},
		{"short-right", func(l *Label) { l.Align = TextAlignRight; l.Text = "Hi" }},
		{"attr-ellipsis", func(l *Label) {
			l.TextAttr = &render.TextAttr{FontSize: 14, Proportional: true}
			l.Truncate = TruncateEllipsis
		}},
		{"attr-center", func(l *Label) {
			l.TextAttr = &render.TextAttr{FontSize: 14, Proportional: true}
			l.Align = TextAlignCenter
		}},
	} {
		mode := mode
		t.Run(mode.name, func(t *testing.T) {
			l := NewLabel("e", long)
			l.SetTextColor(labelInk)
			l.EndIcon = transparentIcon(24)
			mode.set(l)
			img := paint(l, 160, 24)
			slot := l.EndIconRect()
			if slot.IsEmpty() {
				t.Fatal("end icon reserved no slot")
			}
			if intruder := inkBox(img, slot.X, slot.Right()); !intruder.IsEmpty() {
				t.Errorf("text painted %+v inside the end-icon slot %+v", intruder, slot)
			}
		})
	}
}

// TestLabel_TextRectAgreesWithWhereTextIsDrawn: TextRect is derived
// independently of textLayout, the helper Draw actually positions glyphs with.
// Two derivations of one layout drift; when they do, a host that routes
// "click here to edit" through TextRect starts accepting clicks on empty gap
// and missing the first glyphs.
func TestLabel_TextRectAgreesWithWhereTextIsDrawn(t *testing.T) {
	matrixTheme(t)
	for _, c := range []labelCase{
		{"plain", func(*Label) {}},
		{"lead", func(l *Label) { l.IconName = "home" }},
		{"lead-small", func(l *Label) { l.IconName = "home"; l.IconSize = 12 }},
		{"lead-gap", func(l *Label) { l.IconName = "home"; l.IconGap = 2 }},
		{"end", func(l *Label) { l.EndIcon = transparentIcon(24) }},
		{"both", func(l *Label) { l.IconName = "home"; l.EndIcon = transparentIcon(24) }},
		{"center-lead", func(l *Label) { l.IconName = "home"; l.Align = TextAlignCenter }},
		{"center-both", func(l *Label) {
			l.IconName = "home"
			l.EndIcon = transparentIcon(24)
			l.Align = TextAlignCenter
		}},
		{"attr-center-lead", func(l *Label) {
			l.TextAttr = &render.TextAttr{FontSize: 14, Proportional: true}
			l.IconName = "home"
			l.Align = TextAlignCenter
		}},
	} {
		c := c
		t.Run(c.name, func(t *testing.T) {
			l := NewLabel("t", "Hi")
			l.SetTextColor(labelInk)
			c.set(l)
			l.Layout(render.Rect{W: 200, H: 24})
			_, drawnX := l.textLayout()
			if got := l.TextRect().X; got != l.Bounds().X+drawnX {
				t.Errorf("TextRect starts at x=%d, Draw starts the text at x=%d",
					got, l.Bounds().X+drawnX)
			}
		})
	}
}

// TestLabel_EndIconOnlyIsMeasured: a label whose only content is a trailing
// icon still has to ask for room to paint it. The "nothing to show" early exit
// in Measure looks at the text and the LEADING icon only, so a trailing-icon
// label reports a text-height box and gets its glyph cropped by any parent that
// honours the request.
func TestLabel_EndIconOnlyIsMeasured(t *testing.T) {
	matrixTheme(t)
	l := NewLabel("e", "")
	l.SetTextColor(labelInk)
	l.EndIconName = "arrow_forward"
	iconW, iconH := l.resolveEndIconSize()
	if iconW == 0 {
		t.Fatal("test setup: the end icon did not resolve")
	}
	got := l.Measure(render.Constraints{})
	if got.H < iconH {
		t.Errorf("natural height %d is shorter than the %dpx glyph it must paint", got.H, iconH)
	}
	if got.W < iconW {
		t.Errorf("natural width %d is narrower than the %dpx glyph it must paint", got.W, iconW)
	}
}

// TestLabel_IconOnlyCentringLeavesTheEndIconAlone: a text-less label centres its
// leading glyph, which is right for a bare icon button. Centring across the FULL
// width when a trailing icon owns the right edge stacks one glyph on the other —
// at the label's own natural size, where everything is supposed to fit.
func TestLabel_IconOnlyCentringLeavesTheEndIconAlone(t *testing.T) {
	matrixTheme(t)
	l := NewLabel("c", "")
	l.SetTextColor(labelInk)
	l.IconName = "home"
	l.EndIcon = transparentIcon(24)
	nat := l.Measure(render.Constraints{})
	l.Layout(render.Rect{W: nat.W, H: nat.H})
	if lead, end := l.IconRect(), l.EndIconRect(); rectsOverlap(lead, end) {
		t.Errorf("at its natural size %+v the icon slots overlap: leading %+v, trailing %+v", nat, lead, end)
	}
	img := paint(l, nat.W, nat.H)
	slot := l.EndIconRect()
	if intruder := inkBox(img, slot.X, slot.Right()); !intruder.IsEmpty() {
		t.Errorf("the leading glyph painted %+v inside the trailing slot %+v", intruder, slot)
	}
}

// TestLabel_StackedTextHonoursTheTypeFace: the stacked (IconAbove) layout is a
// second, parallel text painter. It has to render in the same face the inline
// path does, or a Title-typography nav destination silently drops to body size —
// while Measure, which DOES scale for the face, reserves room nothing uses.
func TestLabel_StackedTextHonoursTheTypeFace(t *testing.T) {
	matrixTheme(t)
	build := func(big bool) *Label {
		l := NewLabel("s", "Home")
		l.SetTextColor(labelInk)
		l.IconName = "home"
		l.IconAbove = true
		if big {
			l.TextAttr = &render.TextAttr{FontSize: 28, Proportional: true}
		}
		return l
	}
	small, large := build(false), build(true)
	if small.Measure(render.Constraints{}) == large.Measure(render.Constraints{}) {
		t.Fatal("test setup: Measure did not react to the larger face")
	}
	if identicalPixels(paint(small, 200, 120), paint(large, 200, 120)) {
		t.Error("a 28px face and the default face paint the stacked label identically — " +
			"the IconAbove path draws with the UI face and ignores TextAttr, while Measure scales for it")
	}
}

// identicalPixels reports whether two same-sized renders match exactly.
func identicalPixels(a, b *image.RGBA) bool {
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

// TestLabel_TruncateWrapWraps: TruncationMode's third value documents itself as
// "wrap to multiple lines; the row grows to fit". Every caller today has to
// notice that the field does nothing and set Wrap itself (Tree does, in two
// places) — a configuration that reads as supported and silently is not.
func TestLabel_TruncateWrapWraps(t *testing.T) {
	matrixTheme(t)
	const text = "A caption long enough to need more than one line"
	viaField := NewLabel("a", text)
	viaField.Truncate = TruncateWrap
	viaWrap := NewLabel("b", text)
	viaWrap.Wrap = true

	cons := render.Constraints{MaxW: 90, MaxH: 400}
	got, want := viaField.Measure(cons), viaWrap.Measure(cons)
	if got.H != want.H {
		t.Errorf("Truncate=TruncateWrap measured %dpx tall; Wrap=true measures %dpx", got.H, want.H)
	}
}

// TestLabel_EmptyLabelHasTheSameFootprintWrappedOrNot: an empty label is a
// placeholder — a data-bound caption before its first value, a designer's fresh
// drop. The non-wrapping path gives it a visible box; the wrapping path collapses
// it to nothing, so turning Wrap on makes the widget disappear.
func TestLabel_EmptyLabelHasTheSameFootprintWrappedOrNot(t *testing.T) {
	matrixTheme(t)
	plain := NewLabel("p", "").Measure(render.Constraints{})
	wrapped := NewLabel("w", "")
	wrapped.Wrap = true
	got := wrapped.Measure(render.Constraints{})
	if got.W != plain.W || got.H != plain.H {
		t.Errorf("empty label measures %+v with Wrap on, %+v with it off", got, plain)
	}
}
