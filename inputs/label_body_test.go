package inputs_test

import (
	"bytes"
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// useBase installs the Light theme rebuilt at BaseFontSize base, restoring the
// previous theme (and its text-size binding) when the test ends.
func useBase(t *testing.T, base int) {
	t.Helper()
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	tk := themes.LightTokens()
	tk.BaseFontSize = base
	theme.SetTheme(themes.Build(tk))
}

// paintLabel lays l out at w×h over a white ground and returns the pixels.
func paintLabel(l *inputs.Label, w, h int) []byte {
	l.Layout(render.Rect{W: w, H: h})
	s := canvas.NewCPUSurface(w, h)
	s.FillRect(image.Rect(0, 0, w, h), color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
	l.Draw(s)
	return append([]byte(nil), s.Image().Pix...)
}

// TestUnstyledLabelIsBody: a Label left at Typography Inherit is a Body label —
// it measures and paints identically at the default base and off it, so
// BaseFontSize moves unstyled text with the rest of the type scale.
func TestUnstyledLabelIsBody(t *testing.T) {
	const text = "Hello Ag 0123"
	for _, base := range []int{18, 22} {
		useBase(t, base)
		plain := inputs.NewLabel("plain", text)
		body := inputs.NewLabel("body", text)
		body.Typography = theme.UITextStyleBody

		ps := plain.Measure(render.Constraints{})
		bs := body.Measure(render.Constraints{})
		if ps != bs {
			t.Errorf("base %d: Inherit label measures %v, Body label %v", base, ps, bs)
			continue
		}
		w, h := ps.W+8, ps.H+8
		if !bytes.Equal(paintLabel(plain, w, h), paintLabel(body, w, h)) {
			t.Errorf("base %d: Inherit and Body labels paint different pixels", base)
		}
	}
}

// TestEmptyFontSizeAttrIsBody: a TextAttr that sets no FontSize resolves to the
// Body role's size, not the fixed reference, so it follows BaseFontSize too.
func TestEmptyFontSizeAttrIsBody(t *testing.T) {
	useBase(t, 22)
	marked := inputs.NewLabel("marked", "Hello Ag 0123")
	marked.TextAttr = &render.TextAttr{Italic: true, Proportional: true}
	body := inputs.NewLabel("body", "Hello Ag 0123")
	body.Typography = theme.UITextStyleBody

	mh := marked.Measure(render.Constraints{}).H
	bh := body.Measure(render.Constraints{}).H
	if mh != bh {
		t.Errorf("base 22: FontSize-0 italic label is %dpx tall, Body label %dpx", mh, bh)
	}
	if got, want := render.EnsureAttrDefaults(*marked.TextAttr).FontSize, theme.Active().Tokens.UITextStyles[theme.UITextStyleBody].FontSize; got != want {
		t.Errorf("base 22: FontSize-0 attr resolves to FontSize %d, want Body's %d", got, want)
	}
}
