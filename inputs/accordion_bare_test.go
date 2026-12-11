package inputs

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestAccordionBareIsARegisteredVariant pins the Bare variant as a built-in
// catalog variant that configures the widget through its Variant field, and
// whose inspector leaves out the chrome slots Bare decides away.
func TestAccordionBareIsARegisteredVariant(t *testing.T) {
	applyDefaultTheme(t)
	v, ok := catalog.LookupVariant("Accordion", "Bare")
	if !ok {
		t.Fatalf("no Bare variant (registered: %v)", catalog.Variants("Accordion"))
	}
	a := NewAccordion("a", "Thinking")
	if err := catalog.ApplyVariant(a, "Accordion", "Bare"); err != nil {
		t.Fatalf("ApplyVariant Bare: %v", err)
	}
	if a.Variant() != AccordionBare {
		t.Errorf("Variant = %v, want AccordionBare", a.Variant())
	}
	shown := map[string]bool{}
	for _, f := range v.InspectorFields {
		shown[f] = true
	}
	for _, f := range []string{"Fill", "BorderColor", "BorderWidth", "Variant"} {
		if shown[f] {
			t.Errorf("Bare surfaces %s, which the variant decides", f)
		}
	}
	if !shown["TextColor"] || !shown["Title"] {
		t.Errorf("Bare inspector %v should keep Title and TextColor", v.InspectorFields)
	}
}

// TestAccordionBareHeaderIsOneUnpaddedTextLine pins the geometry the owner
// asked for: the header row is exactly one line of its text (the inherited
// body-text face), with no padding before or above the text, and the default
// body is flush apart from Space(1) under the header.
func TestAccordionBareHeaderIsOneUnpaddedTextLine(t *testing.T) {
	applyDefaultTheme(t)
	a := NewAccordion("a", "Thinking")
	a.SetVariant(AccordionBare)
	if a.Header().Typography != theme.UITextStyleInherit {
		t.Errorf("Bare header typography = %v, want Inherit (body-text size)", a.Header().Typography)
	}
	a.Layout(render.Rect{X: 10, Y: 20, W: 300, H: 200})
	hb := a.Header().Bounds()
	if hb.H != render.UITextHeight {
		t.Errorf("header H = %d, want one text line %d", hb.H, render.UITextHeight)
	}
	if hb.X != 10 || hb.Y != 20 {
		t.Errorf("header at %d,%d, want the section's corner 10,20", hb.X, hb.Y)
	}
	pad := a.Header().Style().Padding
	if pad.Left != 0 || pad.Top != 0 || pad.Bottom != 0 {
		t.Errorf("header padding %+v: Bare pads nothing but the chevron reserve", pad)
	}
	if got := a.autoBody.EffectivePadding(); got != (render.Box{}) || a.bodyGap() != theme.Active().Tokens.Space(1) {
		t.Errorf("body padding %+v, gap %d: want a flush body Space(1) under the header", got, a.bodyGap())
	}
	// Leaving Bare restores the framed header.
	a.SetVariant(AccordionRounded)
	if a.Header().Typography != theme.UITextStyleTitle {
		t.Errorf("Rounded header typography = %v, want Title back", a.Header().Typography)
	}
	if got := a.headerHeight(); got != accordionHeaderHeight() {
		t.Errorf("Rounded header H = %d, want %d", got, accordionHeaderHeight())
	}
}

// TestAccordionBarePaintsNoChromeAndChevronBesideTitle renders a collapsed
// Bare section on a plain surface: nothing but the title and its chevron may
// paint (no band, outline or divider), and the chevron's ink starts within
// the gap plus a line of the title's ink rather than at the far edge.
func TestAccordionBarePaintsNoChromeAndChevronBesideTitle(t *testing.T) {
	applyDefaultTheme(t)
	withIcons := *theme.Active()
	withIcons.Icons = material.Set
	theme.SetTheme(&withIcons)
	a := NewAccordion("a", "Thinking")
	a.SetVariant(AccordionBare)
	a.SetExpanded(false)
	for i := 0; i < 30; i++ {
		a.Update()
	}
	const w, h = 300, 40
	bg := theme.Active().Tokens.Surface
	surf := canvas.NewCPUSurface(w, h)
	surf.FillRect(image.Rect(0, 0, w, h), bg)
	sz := a.Measure(render.Constraints{MaxW: w, MaxH: h})
	if sz.H != render.UITextHeight {
		t.Fatalf("collapsed Bare H = %d, want one text line %d", sz.H, render.UITextHeight)
	}
	a.Layout(render.Rect{W: w, H: sz.H})
	a.Draw(surf)
	img := surf.Image()
	far := func(p, q color.RGBA) bool {
		d := func(x, y uint8) int {
			if x > y {
				return int(x - y)
			}
			return int(y - x)
		}
		return d(p.R, q.R)+d(p.G, q.G)+d(p.B, q.B) > 60
	}
	// Ink columns, left to right.
	var cols []int
	for x := 0; x < w; x++ {
		for y := 0; y < h; y++ {
			if far(img.RGBAAt(x, y), bg) {
				cols = append(cols, x)
				break
			}
		}
	}
	if len(cols) == 0 {
		t.Fatal("nothing painted")
	}
	for y := sz.H; y < h; y++ {
		for x := 0; x < w; x++ {
			if far(img.RGBAAt(x, y), bg) {
				t.Fatalf("ink at %d,%d below the one-line header: Bare paints no frame", x, y)
			}
		}
	}
	last := cols[len(cols)-1]
	textW := render.MeasureUITextWidth("Thinking")
	if max := textW + accordionBareChevronGap() + render.UITextHeight; last > max {
		t.Errorf("last ink column %d, want the chevron within %d of the left edge (beside the title, not at the far edge %d)", last, max, w)
	}
	if last < textW {
		t.Errorf("last ink column %d is inside the title (width %d): no chevron painted", last, textW)
	}
}

// TestChatThinkingUsesBareAccordion pins the chat's reasoning disclosure to
// the Bare variant.
func TestChatThinkingUsesBareAccordion(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.AppendMessage(ChatRoleThinking, "reasoning")
	card, ok := c.cards[0].(*chatThinkingCard)
	if !ok {
		t.Fatalf("card 0 is %T, want the thinking card", c.cards[0])
	}
	acc := card.thinking
	if acc.Variant() != AccordionBare {
		t.Errorf("thinking accordion variant = %v, want Bare", acc.Variant())
	}
	if got := acc.headerHeight(); got != render.UITextHeight {
		t.Errorf("thinking header H = %d, want one text line %d", got, render.UITextHeight)
	}
}
