package inputs

import (
	"fmt"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// baselineTheme is matrixTheme plus the type-scale roles and button tones the
// baseline tests need. matrixTheme leaves UITextStyles empty (so Typography
// resolves to nil) and Primary transparent (so Text-variant buttons paint no
// ink); this fills both in on top of the same deterministic icon provider.
func baselineTheme(t *testing.T) {
	t.Helper()
	matrixTheme(t)
	th := theme.Active()
	th.Tokens.Primary = labelInk
	th.Tokens.OnPrimary = color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	th.Tokens.UITextStyles[theme.UITextStyleButton] = theme.TextStyle{FontSize: 14}
	th.Tokens.UITextStyles[theme.UITextStyleLabel] = theme.TextStyle{FontSize: 13}
	th.Tokens.UITextStyles[theme.UITextStyleTitle] = theme.TextStyle{FontSize: 18}
}

// TestLabel_IconAndPlainShareOneTextLine is the regression for the toolbar
// offset: a Label with an inline leading icon taller than the text drew its
// text line about 2px below an otherwise identical Label without one. Both
// labels share text style, padding and bounds; the vertical ink extent of the
// text region (icon columns excluded) must match exactly.
func TestLabel_IconAndPlainShareOneTextLine(t *testing.T) {
	baselineTheme(t)
	styles := []struct {
		name string
		set  func(*Label)
	}{
		{"default", func(*Label) {}},
		{"button", func(l *Label) { l.Typography = theme.UITextStyleButton }},
		{"label", func(l *Label) { l.Typography = theme.UITextStyleLabel }},
		{"title", func(l *Label) { l.Typography = theme.UITextStyleTitle }},
	}
	const (
		w, h = 240, 48
		text = "Share this document"
	)
	for _, st := range styles {
		for _, size := range []int{16, 20, 24} {
			st, size := st, size
			t.Run(fmt.Sprintf("%s/%dpx", st.name, size), func(t *testing.T) {
				plain := NewLabel("plain", text)
				plain.SetTextColor(labelInk)
				st.set(plain)
				plainImg := paint(plain, w, h)
				plainInk := inkBox(plainImg, 0, w)
				if plainInk.IsEmpty() {
					t.Fatalf("plain label painted no ink (style %s, icon size %d)", st.name, size)
				}

				iconed := NewLabel("iconed", text)
				iconed.SetTextColor(labelInk)
				st.set(iconed)
				iconed.IconName = "home"
				iconed.IconSize = size
				iconImg := paint(iconed, w, h)
				lead := iconed.IconRect()
				if lead.IsEmpty() {
					t.Fatalf("leading icon resolved to no rect (style %s, icon size %d)", st.name, size)
				}
				iconInk := inkBox(iconImg, lead.Right(), w)
				if iconInk.IsEmpty() {
					t.Fatalf("no text ink right of the leading icon (style %s, icon size %d)", st.name, size)
				}
				if iconInk.Y != plainInk.Y || iconInk.Bottom() != plainInk.Bottom() {
					t.Errorf("style %s icon %dpx: text rows [%d,%d) with icon, [%d,%d) without — one text line, not two heights",
						st.name, size, iconInk.Y, iconInk.Bottom(), plainInk.Y, plainInk.Bottom())
				}
			})
		}
	}
}

// TestLabel_EndIconAndPlainShareOneTextLine is the trailing-edge half of the
// invariant: a Label with an end icon taller than the text must draw its text
// on the same rows as an otherwise identical Label without one.
func TestLabel_EndIconAndPlainShareOneTextLine(t *testing.T) {
	baselineTheme(t)
	styles := []struct {
		name string
		set  func(*Label)
	}{
		{"default", func(*Label) {}},
		{"button", func(l *Label) { l.Typography = theme.UITextStyleButton }},
		{"label", func(l *Label) { l.Typography = theme.UITextStyleLabel }},
		{"title", func(l *Label) { l.Typography = theme.UITextStyleTitle }},
	}
	const (
		w, h = 240, 48
		text = "Share this document"
	)
	for _, st := range styles {
		for _, size := range []int{16, 20, 24} {
			st, size := st, size
			t.Run(fmt.Sprintf("%s/%dpx", st.name, size), func(t *testing.T) {
				plain := NewLabel("plain", text)
				plain.SetTextColor(labelInk)
				st.set(plain)
				plainInk := inkBox(paint(plain, w, h), 0, w)
				if plainInk.IsEmpty() {
					t.Fatalf("plain label painted no ink (style %s, icon size %d)", st.name, size)
				}

				iconed := NewLabel("iconed", text)
				iconed.SetTextColor(labelInk)
				st.set(iconed)
				iconed.EndIconName = "arrow_forward"
				iconed.IconSize = size
				endImg := paint(iconed, w, h)
				end := iconed.EndIconRect()
				if end.IsEmpty() {
					t.Fatalf("trailing icon resolved to no rect (style %s, icon size %d)", st.name, size)
				}
				iconInk := inkBox(endImg, 0, end.X)
				if iconInk.IsEmpty() {
					t.Fatalf("no text ink left of the trailing icon (style %s, icon size %d)", st.name, size)
				}
				if iconInk.Y != plainInk.Y || iconInk.Bottom() != plainInk.Bottom() {
					t.Errorf("style %s end-icon %dpx: text rows [%d,%d) with icon, [%d,%d) without",
						st.name, size, iconInk.Y, iconInk.Bottom(), plainInk.Y, plainInk.Bottom())
				}
			})
		}
	}
}

// paintBtn lays b out at w×h from the origin and draws it headlessly.
func paintBtn(b *Button, w, h int) *canvas.CPUSurface {
	b.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	s := canvas.NewCPUSurface(w, h)
	b.Draw(s)
	return s
}

// btnContentBoxIn returns the bounding box of pixels where full differs from
// empty inside columns [x0, x1), or the empty rect when they agree there.
func btnContentBoxIn(full, empty *canvas.CPUSurface, x0, x1 int) render.Rect {
	f, e := full.Image(), empty.Image()
	b := f.Bounds()
	if x0 < b.Min.X {
		x0 = b.Min.X
	}
	if x1 > b.Max.X {
		x1 = b.Max.X
	}
	minX, minY := 1<<30, 1<<30
	maxX, maxY := -1, -1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := x0; x < x1; x++ {
			if f.RGBAAt(x, y) != e.RGBAAt(x, y) {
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

func absDiff(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// TestButton_StartIconDoesNotMoveTheLabel: a Button with a start icon draws
// its label on the same rows as the same Button without one, and the icon's
// vertical centre sits within one pixel of the text line's centre.
func TestButton_StartIconDoesNotMoveTheLabel(t *testing.T) {
	baselineTheme(t)
	variants := []theme.ButtonVariant{theme.ButtonFilled, theme.ButtonOutlined, theme.ButtonText, theme.ButtonTab}
	sizes := []theme.ButtonSize{theme.ButtonSizeSmall, theme.ButtonSizeMedium, theme.ButtonSizeLarge}
	for _, v := range variants {
		for _, s := range sizes {
			v, s := v, s
			t.Run(fmt.Sprintf("variant%d/size%d", v, s), func(t *testing.T) {
				plain := NewButton("plain", "Share")
				plain.SetVariant(v)
				plain.SetSize(s)
				iconed := NewButton("iconed", "Share")
				iconed.SetVariant(v)
				iconed.SetSize(s)
				iconed.SetStartIcon("home")

				psz := plain.Measure(render.Constraints{})
				isz := iconed.Measure(render.Constraints{})
				w, h := psz.W, psz.H
				if isz.W > w {
					w = isz.W
				}
				if isz.H > h {
					h = isz.H
				}

				plain.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
				emptyPlain := NewButton("empty", "")
				emptyPlain.SetVariant(v)
				emptyPlain.SetSize(s)
				plainInk := btnContentBoxIn(paintBtn(plain, w, h), paintBtn(emptyPlain, w, h), 0, w)
				if plainInk.IsEmpty() {
					t.Fatalf("variant %v size %v: plain button painted no content ink", v, s)
				}

				iconed.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
				emptyIcon := NewButton("empty", "")
				emptyIcon.SetVariant(v)
				emptyIcon.SetSize(s)
				lead := iconed.Label.IconRect()
				if lead.IsEmpty() {
					t.Fatalf("variant %v size %v: start icon resolved to no rect", v, s)
				}
				textInk := btnContentBoxIn(paintBtn(iconed, w, h), paintBtn(emptyIcon, w, h), lead.Right(), w)
				if textInk.IsEmpty() {
					t.Fatalf("variant %v size %v: no text ink right of the start icon", v, s)
				}
				if textInk.Y != plainInk.Y || textInk.Bottom() != plainInk.Bottom() {
					t.Errorf("variant %v size %v: text rows [%d,%d) with icon, [%d,%d) without",
						v, s, textInk.Y, textInk.Bottom(), plainInk.Y, plainInk.Bottom())
				}
				if got := absDiff((lead.Y+lead.Bottom())/2 - (textInk.Y+textInk.Bottom())/2); got > 1 {
					t.Errorf("variant %v size %v: icon centre %d, text centre %d (want within 1px)",
						v, s, (lead.Y+lead.Bottom())/2, (textInk.Y+textInk.Bottom())/2)
				}
			})
		}
	}
}
