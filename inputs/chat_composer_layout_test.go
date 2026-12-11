package inputs

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// composerRects names the laid-out rectangles of the composer and its
// visible parts, for the recorded table below.
func composerRects(c *Chat) map[string]render.Rect {
	cp := c
	m := map[string]render.Rect{"composer": c.composerBox.Bounds()}
	for name, w := range map[string]core.Widget{
		"strip": cp.strip, "plus": cp.plusBtn, "input": cp.input,
		"compact": cp.compactBtn, "stop": cp.stopBtn, "spinner": cp.spinner,
		"send": cp.sendBtn, "options": cp.optBar, "bar": core.FindByID(c, c.ID()+".composer.bar"),
	} {
		if b := w.Base().Bounds(); w.Base().IsVisible() && b.W > 0 && b.H > 0 {
			m[name] = b
		}
	}
	return m
}

func dumpRects(m map[string]render.Rect) string {
	s := ""
	for _, k := range []string{"composer", "strip", "input", "bar", "plus", "options", "compact", "stop", "spinner", "send"} {
		if r, ok := m[k]; ok {
			s += fmt.Sprintf("%s=%d,%d,%d,%d ", k, r.X, r.Y, r.W, r.H)
		}
	}
	return s
}

// One recorded table of rectangles, at 600x400 under the chat test theme
// (Space(1) = 4, so Space(2) = 8), re-recorded for plan 459 after the
// structural tests above passed. The arithmetic:
//   - the composer is padding 8 + input 20 + gap 4 + bar 28 + padding 8 = 68
//     tall, so it starts at 400-68 = 332; its inner box is x 8..592, w 584;
//   - the input spans the inner width (8, 340, 584, 20); four lines are
//     20 + 3 x 16 = 68, so the composer is 68+48 = 116 tall at y 284 and the
//     input starts at 292;
//   - the bar is one gap under the input, 28 tall, at y 364 either way (it
//     sits on the bottom padding); plus at its left (x 8), Send at its right
//     (592-28 = 564);
//   - Stop and the spinner take Send's rectangle exactly;
//   - Compact sits one gap left of Send: 564-4-28 = 532;
//   - two staged chips (24 tall) share one row, adding 24 + one gap 4 = 28:
//     the composer is 96 tall at y 304, the strip at (8, 312, 584, 24);
//   - dropdowns sit in the bar after plus (x 40), centred on it, and add no
//     height.
func TestChatComposer_LayoutRectangles(t *testing.T) {
	installChatTheme(t)
	cases := []struct {
		name  string
		setup func(c *Chat)
		want  string
	}{
		{"idle one line", func(c *Chat) {}, "composer=0,332,600,68 input=8,340,584,20 bar=8,364,584,28 plus=8,364,28,28 send=564,364,28,28 "},
		{"idle four lines", func(c *Chat) { c.SetComposerText("a\nb\nc\nd") }, "composer=0,284,600,116 input=8,292,584,68 bar=8,364,584,28 plus=8,364,28,28 send=564,364,28,28 "},
		{"busy with stop", func(c *Chat) { c.SubscribeStop(func() {}); c.SetBusy(true) }, "composer=0,332,600,68 input=8,340,584,20 bar=8,364,584,28 plus=8,364,28,28 stop=564,364,28,28 "},
		{"busy, nothing to stop", func(c *Chat) { c.SetBusy(true) }, "composer=0,332,600,68 input=8,340,584,20 bar=8,364,584,28 plus=8,364,28,28 spinner=564,364,28,28 "},
		{"idle with compact", func(c *Chat) { c.SubscribeCompactRequest(func() {}) }, "composer=0,332,600,68 input=8,340,584,20 bar=8,364,584,28 plus=8,364,28,28 compact=532,364,28,28 send=564,364,28,28 "},
		{"staged attachments", func(c *Chat) {
			c.Attach(ChatAttachment{Name: "a.png", MIME: "image/png", Data: []byte{1}})
			c.Attach(ChatAttachment{Name: "b.png", MIME: "image/png", Data: []byte{1}})
		}, "composer=0,304,600,96 strip=8,312,584,24 input=8,340,584,20 bar=8,364,584,28 plus=8,364,28,28 send=564,364,28,28 "},
		{"dropdowns", func(c *Chat) {
			c.SetDropdowns([]ChatDropdown{{ID: "model", Options: []string{"a", "b"}}, {ID: "think", Options: []string{"x", "y"}}})
		}, "composer=0,332,600,68 input=8,340,584,20 bar=8,364,584,28 plus=8,364,28,28 options=40,368,74,20 send=564,364,28,28 "},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := NewChat("chat")
			c.Layout(render.Rect{W: 600, H: 400})
			tc.setup(c)
			c.Layout(render.Rect{W: 600, H: 400})
			got := dumpRects(composerRects(c))
			if got != tc.want {
				t.Errorf("rects\n got %s\nwant %s", got, tc.want)
			}
		})
	}
}

// Wrapped text grows the composer and the input gets the height it needs
// at the width it is given, up to MaxRows; clearing it shrinks the composer
// back.
func TestChatComposer_GrowsWithWrappedText(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	r := render.Rect{W: 240, H: 400}
	c.Layout(r)
	idle := c.composerBox.Bounds().H
	c.SetComposerText("alpha beta gamma delta epsilon zeta eta theta iota kappa lambda mu nu xi omicron pi rho sigma tau upsilon phi chi psi omega")
	in := c.input
	if rows := in.visibleRows(); rows < 2 {
		t.Fatalf("test text wraps to %d rows, want >= 2", rows)
	}
	if got := c.composerBox.Bounds().H; got <= idle {
		t.Errorf("composer H = %d after wrapping, want > idle %d", got, idle)
	}
	if ib, cb := in.Bounds(), c.composerBox.Bounds(); ib.H > cb.H || ib.Y < cb.Y {
		t.Errorf("input %v escapes composer %v", ib, cb)
	}
	want := in.Measure(render.Constraints{MaxW: in.Bounds().W}).H
	if got := in.Bounds().H; got != want {
		t.Errorf("input H = %d, want %d (its height at the width it was given)", got, want)
	}
	c.SetComposerText("")
	if got := c.composerBox.Bounds().H; got != idle {
		t.Errorf("composer H = %d after clearing, want idle %d", got, idle)
	}
}

// At its intrinsic minimum the Chat still gives the transcript at least one
// row height above the (taller, outlined) composer.
func TestChat_MinimumSizeKeepsATranscriptRow(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	m := c.Hints.Min
	c.Layout(render.Rect{W: m.W, H: m.H})
	rowH := theme.Active().Tokens.Space(theme.RowUnitDefault)
	if got := c.transcript.Bounds().H; got < rowH {
		t.Errorf("transcript H = %d at the minimum %v, want at least one row %d", got, m, rowH)
	}
}

// Narrow: at 240 wide with two long dropdowns the dropdowns give up width,
// every bar child stays inside the bar and Send stays inside the box.
func TestChatComposer_NarrowBarKeepsEverythingInside(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.SetDropdowns([]ChatDropdown{
		{ID: "a", Options: []string{"a very long option name for the first picker"}, Selected: 0},
		{ID: "b", Options: []string{"another long option name for the second"}, Selected: 0},
	})
	c.SubscribeCompactRequest(func() {})
	c.Layout(render.Rect{W: 240, H: 400})
	bar := core.FindByID(c, "chat.composer.bar")
	bb := bar.Base().Bounds()
	for _, ch := range bar.Children() {
		if !ch.Base().IsVisible() {
			continue
		}
		if b := ch.Base().Bounds(); b.X < bb.X || b.Right() > bb.Right() || b.Y < bb.Y || b.Bottom() > bb.Bottom() {
			t.Errorf("%s %v outside the bar %v", ch.Base().ID(), b, bb)
		}
	}
	sb, cb := c.sendBtn.Bounds(), c.composerBox.Bounds()
	if sb.X < cb.X || sb.Right() > cb.Right() || sb.Y < cb.Y || sb.Bottom() > cb.Bottom() {
		t.Errorf("send %v outside the box %v", sb, cb)
	}
	for _, b := range []*Button{c.plusBtn, c.compactBtn, c.sendBtn} {
		if got := b.Bounds(); got.W != got.H || got.W != b.Measure(render.Constraints{}).W {
			t.Errorf("%s %v shrank; the buttons keep their square", b.ID(), got)
		}
	}
}

// Wide: at 600 the dropdowns' row is the bar's one stretch child, but Layout
// caps its Max.W at its content width for the pass, so it keeps that width;
// the spacer takes the spare room and Send sits at the bar's end. The cap is
// released after the pass.
func TestChatComposer_WideBarKeepsOptionsAtContentWidth(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.SetDropdowns([]ChatDropdown{
		{ID: "a", Options: []string{"Model"}, Selected: 0},
		{ID: "b", Options: []string{"Effort"}, Selected: 0},
	})
	c.SubscribeCompactRequest(func() {})
	c.Layout(render.Rect{W: 600, H: 400})
	if c.optBar.Hints.StretchH == 0 {
		t.Fatal("precondition: the options row must stretch horizontally")
	}
	if c.optBar.Hints.Max.W != 0 {
		t.Errorf("options Max.W = %d after Layout, want the pin released (0)", c.optBar.Hints.Max.W)
	}
	want := c.optBar.Measure(render.Constraints{}).W
	if got := c.optBar.Bounds().W; got != want {
		t.Errorf("options W = %d, want its content width %d", got, want)
	}
	bar := core.FindByID(c, "chat.composer.bar").(*Container)
	end := bar.Bounds().Right() - bar.EffectivePadding().Right
	if got := c.sendBtn.Bounds().Right(); got != end {
		t.Errorf("send ends at %d, want the bar's end %d (%v)", got, end, dumpRects(composerRects(c)))
	}
}

// The four icon buttons are the same square and carry the icons owned by
// wireComposer.
func TestChatComposer_IconButtonsDeclaredAndSquare(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	want := c.sendBtn.Measure(render.Constraints{})
	if want.W != want.H || want.W == 0 {
		t.Fatalf("send = %v, want a square", want)
	}
	for b, icon := range map[*Button]string{c.plusBtn: "add", c.compactBtn: "compress", c.stopBtn: "stop", c.sendBtn: "arrow_upward"} {
		if b.Label.IconName != icon {
			t.Errorf("%s icon = %q, want %q", b.ID(), b.Label.IconName, icon)
		}
		if got := b.Measure(render.Constraints{}); got != want {
			t.Errorf("%s = %v, want the same square %v", b.ID(), got, want)
		}
	}
	for _, b := range []*Button{c.sendBtn, c.stopBtn} {
		if b.Fill != theme.TokenColor(theme.ColorPrimary) || b.TextColor != theme.TokenColor(theme.ColorOnPrimary) {
			t.Errorf("%s fill %+v text %+v, want Primary / OnPrimary", b.ID(), b.Fill, b.TextColor)
		}
	}
}

// stripAt caps the chips at w and lays s out at that width.
func stripAt(s *chatAttachmentStrip, w int) {
	s.fitChips(w)
	s.Layout(render.Rect{W: w, H: s.Measure(render.Constraints{MaxW: w}).H})
}

// The strip is a wrapping row: two short names share a row, a third wraps
// when the row is full, and a name far longer than the strip takes its own
// row without passing the strip's right edge.
func TestChatAttachmentStrip_Wraps(t *testing.T) {
	installChatTheme(t)
	s := newChatAttachmentStrip("s")
	s.setAttachments([]ChatAttachment{{Name: "a.png"}, {Name: "b.png"}, {Name: "c.png"}})
	gap := theme.Active().Tokens.Space(1)
	w0 := s.chips[0].Measure(render.Constraints{}).W
	w1 := s.chips[1].Measure(render.Constraints{}).W
	w2 := s.chips[2].Measure(render.Constraints{}).W
	w := w0 + gap + w1 + w2/2 // room for two, not three
	stripAt(s, w)
	c0, c1, c2 := s.chips[0].Bounds(), s.chips[1].Bounds(), s.chips[2].Bounds()
	if c0.Y != c1.Y || c1.X != c0.Right()+gap {
		t.Errorf("chips %v, %v: want the first two side by side, Space(1) apart", c0, c1)
	}
	if c2.X != 0 || c2.Y != c0.Bottom()+gap {
		t.Errorf("third chip %v: want it wrapped to a new row Space(1) below %v", c2, c0)
	}

	s.setAttachments([]ChatAttachment{{Name: "a.png"}, {Name: strings.Repeat("long", 60) + ".png"}, {Name: "c.png"}})
	stripAt(s, w)
	long := s.chips[1].Bounds()
	if long.Right() > w || long.Y == s.chips[0].Bounds().Y || long.Y == s.chips[2].Bounds().Y {
		t.Errorf("long chip %v: want its own row, inside the strip's right edge %d", long, w)
	}
	for i, ch := range s.chips {
		if ch.Text != []string{"a.png", strings.Repeat("long", 60) + ".png", "c.png"}[i] {
			t.Errorf("chip %d = %q, out of attachment order", i, ch.Text)
		}
	}
}

// Removing the middle chip removes that attachment, and the strip still
// holds one chip per attachment in order.
func TestChatAttachmentStrip_RemoveMiddle(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	for _, n := range []string{"a.png", "b.png", "c.png"} {
		c.Attach(ChatAttachment{Name: n, MIME: "image/png", Data: []byte{1}})
	}
	c.strip.onRemove(1)
	got := c.Attachments()
	if len(got) != 2 || got[0].Name != "a.png" || got[1].Name != "c.png" {
		t.Fatalf("attachments after removing the middle = %+v, want a.png, c.png", got)
	}
	if len(c.strip.chips) != 2 || c.strip.chips[0].Text != "a.png" || c.strip.chips[1].Text != "c.png" {
		t.Errorf("chips after removing the middle do not match the attachments")
	}
}

// A sent message's strip wraps the same way inside its bubble, and no chip
// leaves the bubble.
func TestChatAttachmentStrip_WrapsInSentBubble(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	var atts []ChatAttachment
	for i := 0; i < 6; i++ {
		atts = append(atts, ChatAttachment{Name: fmt.Sprintf("pasted-image-%d.png", i+1)})
	}
	atts = append(atts, ChatAttachment{Name: strings.Repeat("long", 60) + ".png"})
	c.AppendMessage(ChatRoleAssistant, "here", atts...)
	c.Layout(render.Rect{W: 320, H: 600})
	card := msgCard(c, 0)
	bb, sb := card.bubble.Bounds(), card.strip.Bounds()
	rows := map[int]int{}
	for _, ch := range card.strip.chips {
		b := ch.Bounds()
		rows[b.Y]++
		if b.X < bb.X || b.Right() > bb.Right() || b.Right() > sb.Right() {
			t.Errorf("chip %v escapes the bubble %v / strip %v", b, bb, sb)
		}
	}
	shared := false
	for _, n := range rows {
		shared = shared || n > 1
	}
	if len(rows) < 2 || !shared {
		t.Errorf("chip rows %v: want several rows, at least one holding two chips", rows)
	}
}

// Regression (plan 459): a Button style field written directly after the
// styles were resolved — what a generated Build() does after ApplyVariant —
// must reach the painted style. Send and Stop declare their Primary fill
// that way and painted unfilled before the cache keyed on the fields.
func TestButton_StyleFieldWrittenAfterResolveIsPainted(t *testing.T) {
	installChatTheme(t)
	b := NewButton("b", "")
	b.SetVariant(theme.ButtonIcon)
	b.Layout(render.Rect{W: 28, H: 28}) // resolves the styles once
	b.Fill = theme.TokenColor(theme.ColorPrimary)
	b.Layout(render.Rect{W: 28, H: 28})
	st := b.resolveVisualStyle()
	if st.BackgroundColor == nil || *st.BackgroundColor != theme.Active().Tokens.Primary {
		t.Errorf("fill after a direct Fill write = %v, want Primary %v", st.BackgroundColor, theme.Active().Tokens.Primary)
	}
	c := NewChat("chat")
	c.Layout(render.Rect{W: 480, H: 400})
	if st := c.sendBtn.resolveVisualStyle(); st.BackgroundColor == nil || *st.BackgroundColor != theme.Active().Tokens.Primary {
		t.Errorf("send fill = %v, want the declared Primary", st.BackgroundColor)
	}
}
