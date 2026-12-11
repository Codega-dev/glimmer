package inputs_test

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// Descender-free text, so a bubble's lowest ink is the last line's baseline
// and its highest is the first line's cap or ascender top: the two edges a
// reader sees the padding against.
const (
	inkOneLine = "How do I center a container"
	inkTwoLine = "The cat sat on the mat and then it walked to the den where all the other cats slid down the old stairs to the hall"
)

// bubbleInkGaps renders a Chat holding one message of role at width w and
// returns, for its bubble, the rows from the bubble's top edge to the first
// ink row and from the last ink row to the bubble's bottom edge, plus the
// number of text lines (ink runs) seen.
func bubbleInkGaps(t *testing.T, role inputs.ChatRole, text string, w int) (top, bottom, lines int) {
	t.Helper()
	c := inputs.NewChat("chat")
	c.AppendMessage(role, text)
	const h = 400
	surf := canvas.NewCPUSurface(w, h)
	surf.FillRect(image.Rect(0, 0, w, h), theme.Active().Tokens.Surface)
	c.Layout(render.Rect{W: w, H: h})
	c.Draw(surf)
	img := surf.Image()

	var bubble render.Rect
	var walk func(core.Widget)
	walk = func(wd core.Widget) {
		if strings.HasSuffix(wd.ID(), ".bubble") {
			bubble = wd.Bounds()
		}
		for _, ch := range wd.Children() {
			walk(ch)
		}
	}
	walk(c)
	if bubble.H == 0 {
		t.Fatal("no bubble laid out")
	}
	// The bubble's fill, sampled on its left edge halfway down (clear of the
	// rounded corners and of the text, which is inset).
	fill := img.RGBAAt(bubble.X+1, bubble.Y+bubble.H/2)
	far := func(p color.RGBA) bool {
		d := func(x, y uint8) int {
			if x > y {
				return int(x - y)
			}
			return int(y - x)
		}
		return d(p.R, fill.R)+d(p.G, fill.G)+d(p.B, fill.B) > 90
	}
	first, last := -1, -1
	prevInk := false
	for y := bubble.Y; y < bubble.Y+bubble.H; y++ {
		ink := false
		for x := bubble.X + 2; x < bubble.X+bubble.W-2; x++ {
			if far(img.RGBAAt(x, y)) {
				ink = true
				break
			}
		}
		if ink {
			if first < 0 {
				first = y
			}
			last = y
			if !prevInk {
				lines++
			}
		}
		prevInk = ink
	}
	if first < 0 {
		t.Fatal("bubble has no ink")
	}
	return first - bubble.Y, bubble.Y + bubble.H - 1 - last, lines
}

// TestChatBubble_TextSitsCentredInTheBubble is the owner's "make the bottom
// match the top": in a user or assistant bubble the space from the bubble's
// top edge to the text's ink and from the ink (the last baseline) to the
// bottom edge differ by at most one pixel, for one-line and two-line
// messages, with the plain fallback view and with the registered markdown
// editor view every real chat uses.
func TestChatBubble_TextSitsCentredInTheBubble(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() {
		theme.SetTheme(prev)
		inputs.RegisterChatMessageView(nil)
	})
	views := []struct {
		name     string
		register func()
	}{
		{"plain", func() { inputs.RegisterChatMessageView(nil) }},
		{"editor", func() {
			inputs.RegisterChatMessageView(func(id, md string) inputs.ChatMessageView {
				e := editors.NewEditorFromSource(id, md, editors.MarkdownFlavor{})
				e.SetEditable(false)
				e.SetVariant(theme.EditorPage)
				tk := theme.Active().Tokens
				e.SetStyle(&render.Style{Padding: render.Box{Left: tk.Space(1), Top: tk.Space(1), Right: tk.Space(1), Bottom: tk.Space(1)}})
				return e
			})
		}},
	}
	cases := []struct {
		name  string
		role  inputs.ChatRole
		text  string
		lines int
	}{
		{"user-one-line", inputs.ChatRoleUser, inkOneLine, 1},
		{"user-two-lines", inputs.ChatRoleUser, inkTwoLine, 2}, // two or more

		{"assistant-one-line", inputs.ChatRoleAssistant, inkOneLine, 1},
		{"assistant-two-lines", inputs.ChatRoleAssistant, inkTwoLine, 2}, // two or more
	}
	for _, v := range views {
		t.Run(v.name, func(t *testing.T) {
			v.register()
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					top, bottom, lines := bubbleInkGaps(t, tc.role, tc.text, 480)
					if lines < tc.lines || (tc.lines == 1 && lines != 1) {
						t.Fatalf("rendered %d text lines, want %d (fixture no longer exercises the case)", lines, tc.lines)
					}
					if d := top - bottom; d > 1 || d < -1 {
						t.Errorf("ink gaps top %d, bottom %d: they must match within 1px", top, bottom)
					}
				})
			}
		})
	}
}
