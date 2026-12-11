package inputs

import (
	"image"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// paintField lays ti out at w wide (its natural height) over a ground the
// field fill blends into, draws it, and returns the image plus the text
// content box the draw shared with the click hit-test.
func paintField(t *testing.T, ti *TextInput, w int) (*image.RGBA, int, int) {
	t.Helper()
	sz := ti.Measure(render.Constraints{MaxW: w})
	if sz.W < w {
		w = sz.W
	}
	ti.Layout(render.Rect{X: 0, Y: 0, W: w, H: sz.H})
	st := ti.themedStyle()
	ground := theme.Active().Tokens.Surface
	if st.BackgroundColor != nil {
		ground = *st.BackgroundColor
	}
	s := canvas.NewCPUSurface(w, sz.H)
	s.FillRect(image.Rect(0, 0, w, sz.H), ground)
	ti.Draw(s)
	textX, textRight := ti.textContentBounds(st)
	return s.Image(), textX, textRight
}

// brightBox returns the bounding box of bright (text-ink) pixels inside the
// row band [y0, y1) and inside ti's border — brightness separates the light
// value text from the dark field fill, the band excludes the Filled
// underline, and the column range excludes the Outlined default's left and
// right border strokes (Plan 690), which cross the text band and are chrome,
// not ink.
func brightBox(img *image.RGBA, ti *TextInput, y0, y1 int) render.Rect {
	b := img.Bounds()
	bw := ti.themedStyle().BorderWidth
	if ti.variant == theme.TextInputFilled {
		bw = 0 // the underline is bottom-only; no side strokes
	}
	minX, maxX := 1<<30, -1
	top, bottom := -1, -1
	for y := y0; y < y1 && y < b.Max.Y; y++ {
		if y < b.Min.Y {
			continue
		}
		for x := b.Min.X + bw; x < b.Max.X-bw; x++ {
			c := img.RGBAAt(x, y)
			if c.A == 0 {
				continue
			}
			if (int(c.R)+int(c.G)+int(c.B))/3 < 0x80 {
				continue
			}
			if x < minX {
				minX = x
			}
			if x > maxX {
				maxX = x
			}
			if top < 0 {
				top = y
			}
			bottom = y
		}
	}
	if maxX < 0 {
		return render.Rect{}
	}
	return render.Rect{X: minX, Y: top, W: maxX - minX + 1, H: bottom - top + 1}
}

func textBand(ti *TextInput) (int, int) {
	st := ti.themedStyle()
	top := st.Padding.Top // labelRow 0 (no label) + vo 0 (laid at natural height)
	return top, top + render.UITextHeight
}

const overflowFullText = "conformance finding needs its denial message shown in full"

// An unfocused overflowing field draws the ellipsis glyph (ink stops inside
// the content box) and reports the full text on hover.
func TestTextInput_RestingOverflowEllipsizesAndHovers(t *testing.T) {
	applyDefaultTheme(t)
	ti := NewTextInput("ti")
	ti.SetText(overflowFullText)
	img, _, textRight := paintField(t, ti, 120)
	if w := render.MeasureUITextWidth(overflowFullText); w <= textRight {
		t.Fatalf("precondition: text width %d should overflow the content box", w)
	}
	y0, y1 := textBand(ti)
	box := brightBox(img, ti, y0, y1)
	if box.W == 0 {
		t.Fatalf("no text ink painted")
	}
	if box.Right() > textRight {
		t.Errorf("resting ink reaches %d, past the content box %d — want an ellipsis stop", box.Right(), textRight)
	}
	if !ti.overflow.droppedNow() {
		t.Fatalf("resting overflow dropped nothing")
	}
	tip := ti.overflow.tip
	if tip == nil {
		t.Fatalf("dropped field created no tooltip")
	}
	if tip.Text != overflowFullText {
		t.Errorf("tooltip text = %q, want the full %q", tip.Text, overflowFullText)
	}
	tip.HoverDelay = 1
	ti.OnHover(&core.HoverEvent{Entered: true})
	tip.Update()
	if !tip.Visible() {
		t.Fatalf("tooltip should be visible after hover")
	}
	ti.OnHover(&core.HoverEvent{Entered: false})
	tip.Update()
	if tip.Visible() {
		t.Errorf("tooltip should hide on hover leave")
	}
}

// Focusing restores the raw text: ink paints past the content box again and
// the click hit-test maps onto the raw string, not the fitted one.
func TestTextInput_FocusRestoresRawText(t *testing.T) {
	applyDefaultTheme(t)
	ti := NewTextInput("ti")
	ti.SetText(overflowFullText)
	paintField(t, ti, 120)
	ti.OnFocus(&core.FocusEvent{Gained: true})
	img, _, textRight := paintField(t, ti, 120)
	y0, y1 := textBand(ti)
	box := brightBox(img, ti, y0, y1)
	if box.Right() <= textRight {
		t.Errorf("focused ink stops at %d, inside the content box %d — want the raw overflowing text", box.Right(), textRight)
	}
	// Caret geometry runs on the raw string: a click past the content box
	// lands on the raw column, not an ellipsis-clamped one.
	st := ti.themedStyle()
	left, right := ti.textContentBounds(st)
	absX := ti.Bounds().X + textRight + 10
	relX := absX - ti.Bounds().X - ti.lineStartX(left, right, overflowFullText)
	if got, want := ti.caretFromX(absX), render.UITextColumnAt(overflowFullText, relX); got != want {
		t.Errorf("caretFromX past the box = %d, want raw-text column %d", got, want)
	}
	if ti.overflow.full != overflowFullText {
		t.Errorf("seam tracks %q, want the raw %q", ti.overflow.full, overflowFullText)
	}
	if ti.Text() != overflowFullText {
		t.Errorf("Text() = %q, want the raw value untouched", ti.Text())
	}
}

// Typing flows around the seam, never through it: the stored value is
// exactly what was typed, and the tooltip follows without editing anything.
func TestTextInput_TypingNeverEditsValueThroughSeam(t *testing.T) {
	applyDefaultTheme(t)
	ti := NewTextInput("ti")
	ti.SetText("abc")
	paintField(t, ti, 60)
	ti.SetSelection(3, 3)
	ti.OnTextInput('d')
	if ti.Text() != "abcd" {
		t.Fatalf("Text() = %q, want %q — the seam must not touch the value", ti.Text(), "abcd")
	}
	paintField(t, ti, 60) // the seam retracks on the draw path, never on the edit path
	if ti.overflow.full != "abcd" {
		t.Errorf("seam tracks %q, want it following the typed value", ti.overflow.full)
	}
	if tip := ti.overflow.tip; tip != nil && tip.Text != "abcd" {
		t.Errorf("tooltip text = %q, want it tracking the typed value", tip.Text)
	}
}

// An overflowing placeholder ellipsizes at rest and hovers the whole hint.
func TestTextInput_PlaceholderOverflowHovers(t *testing.T) {
	applyDefaultTheme(t)
	ti := NewTextInput("ti")
	ti.SetPlaceholder("message when blocked by a conformance finding")
	img, _, textRight := paintField(t, ti, 120)
	if w := render.MeasureUITextWidth(ti.Placeholder()); w <= textRight {
		t.Fatalf("precondition: placeholder width %d should overflow", w)
	}
	y0, y1 := textBand(ti)
	box := brightBox(img, ti, y0, y1)
	if box.W == 0 {
		t.Fatalf("no placeholder ink painted")
	}
	if box.Right() > textRight {
		t.Errorf("placeholder ink reaches %d, past the content box %d", box.Right(), textRight)
	}
	if !ti.overflow.droppedNow() {
		t.Fatalf("placeholder overflow dropped nothing")
	}
	if tip := ti.overflow.tip; tip == nil || tip.Text != ti.Placeholder() {
		t.Errorf("tooltip should carry the full placeholder")
	}
}
