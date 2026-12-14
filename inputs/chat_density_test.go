package inputs

import (
	"github.com/ricochet2200/glimmer/icons/material"
	"image/color"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

const densityLongText = "alpha beta gamma delta epsilon zeta eta theta iota kappa lambda mu nu xi omicron pi rho sigma tau upsilon phi chi psi omega alpha beta gamma delta epsilon zeta eta theta iota kappa lambda"

func TestChatDensity_RowGapIsSpaceOne(t *testing.T) {
	installChatTheme(t)
	if got, want := transcriptGap(), theme.Active().Tokens.Space(1); got != want {
		t.Fatalf("chatRowGap = %d, want Space(1) = %d", got, want)
	}
	c := NewChat("chat")
	c.AppendMessage(ChatRoleUser, "a")
	c.AppendMessage(ChatRoleAssistant, "b")
	const w = 600
	rows := c.cards
	tok := theme.Active().Tokens
	contentW := w - tok.ScrollbarGutter(tok.Space(theme.ScrollbarUnits))
	sum := rows[0].Measure(render.Constraints{MaxW: contentW}).H +
		rows[1].Measure(render.Constraints{MaxW: contentW}).H + transcriptGap()
	if got := transcriptContentHeight(c, w); got != sum {
		t.Errorf("contentHeight = %d, want rows + one Space(1) gap = %d", got, sum)
	}
}

func TestChatDensity_AssistantRowFullWidth(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.AppendMessage(ChatRoleAssistant, densityLongText)
	row := msgCard(c, 0)
	const w = 500
	row.Layout(render.Rect{W: w, H: 2000})
	// The fallback plain view hugs its widest wrapped line (the registered
	// editor view fills the offered width), so the full-width offer shows as
	// the bubble outgrowing the user cap while staying inside the row.
	if got := row.bubble.Bounds().W; got <= bubbleMaxW(w) || got > w {
		t.Errorf("assistant bubble W = %d, want in (%d, %d]: only the cap is lifted", got, bubbleMaxW(w), w)
	}
	if got := row.Measure(render.Constraints{MaxW: w}).W; got != w {
		t.Errorf("assistant row W = %d, want %d", got, w)
	}
}

func TestChatDensity_UserRowStillCapped(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.AppendMessage(ChatRoleUser, densityLongText)
	row := msgCard(c, 0)
	const w = 500
	row.Layout(render.Rect{W: w, H: 2000})
	b := row.bubble.Bounds()
	if b.W > bubbleMaxW(w) {
		t.Errorf("user bubble W = %d, want <= cap %d", b.W, bubbleMaxW(w))
	}
	if b.X+b.W != w {
		t.Errorf("user bubble right edge = %d, want right-aligned at %d", b.X+b.W, w)
	}
}

func TestChatDensity_ThinkingSectionFullWidth(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.AppendMessage(ChatRoleThinking, strings.Repeat("hmm ", 3))
	row := thinkingCardAt(c, 0)
	const w = 500
	row.Layout(render.Rect{W: w, H: 2000})
	if got := row.thinking.Bounds().W; got != w {
		t.Errorf("thinking W = %d, want full row width %d", got, w)
	}
}

// A detail-less tool chip row costs exactly one chip height; the transcript
// adds only the Space(1) row gap.
func TestChatDensity_ToolChipRowCost(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.AppendMessage(ChatRoleTool, "ran tests")
	row := toolCardAt(c, 0)
	chipH := row.chip.Measure(render.Constraints{MaxW: 500}).H
	if got := row.Measure(render.Constraints{MaxW: 500}).H; got != chipH {
		t.Errorf("chip row H = %d, want chip height %d", got, chipH)
	}
}

func composerFor(t *testing.T) (*Chat, *Container) {
	t.Helper()
	applyDefaultTheme(t)
	c := NewChat("chat")
	return c, c.composerBox
}

// The composer input is the Bare, Small field: one empty line is the
// line height alone (20), no chrome and no floating-label reserve.
func TestChatDensity_ComposerInputCompact(t *testing.T) {
	cp, _ := composerFor(t)
	one := cp.input.Measure(render.Constraints{MaxW: 400}).H
	if one != 20 {
		t.Errorf("one empty line input H = %d, want 20", one)
	}
	cp.input.SetText("a\nb\nc")
	if three := cp.input.Measure(render.Constraints{MaxW: 400}).H; three <= one {
		t.Errorf("three-line input H = %d, want > %d", three, one)
	}
}

func TestChatDensity_ComposerButtonsSquare28(t *testing.T) {
	cp, _ := composerFor(t)
	for name, b := range map[string]*Button{"plus": cp.plusBtn, "send": cp.sendBtn, "compact": cp.compactBtn, "stop": cp.stopBtn} {
		if sz := b.Measure(render.Constraints{}); sz.W != 28 || sz.H != 28 {
			t.Errorf("%s = %dx%d, want 28x28", name, sz.W, sz.H)
		}
	}
	other := NewButton("o", "")
	other.SetVariant(theme.ButtonIcon)
	other.SetStartIcon(theme.IconAdd)
	if sz := other.Measure(render.Constraints{}); sz.W != 36 || sz.H != 36 {
		t.Errorf("plain icon button = %dx%d, want 36x36", sz.W, sz.H)
	}
}

// Idle and busy (Stop in Send's slot) measure the same: Space(2) padding,
// the 20 input, one Space(1) gap, the 28 bar, Space(2) padding = 68.
func TestChatDensity_ComposerHeightIdleEqualsBusy(t *testing.T) {
	cp, box := composerFor(t)
	c := render.Constraints{MaxW: 500}
	idle := box.Measure(c).H
	cp.SubscribeStop(func() {})
	cp.SetBusy(true)
	busy := box.Measure(c).H
	if idle != busy || idle != 68 {
		t.Errorf("composer H idle=%d busy=%d, want both 68", idle, busy)
	}
}

func TestChatDensity_BubblePadIsSpaceOne(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.AppendMessage(ChatRoleUser, "a")
	want := theme.Active().Tokens.Space(1)
	if got := msgCard(c, 0).bubble.EffectivePadding(); got != (render.Box{Left: want, Top: want, Right: want, Bottom: want}) {
		t.Errorf("pad = %+v, want Space(1) = %d on every side", got, want)
	}
}

func TestChatDensity_ComposerGlyphCentred(t *testing.T) {
	prev := theme.Active()
	on := color.RGBA{R: 0xe6, G: 0xe0, B: 0xe9, A: 0xff}
	theme.SetTheme(&theme.Theme{
		Tokens: theme.Tokens{Primary: on, OnSurface: on, OnSurfaceVariant: on, ChatInputMaxRows: 4},
		Icons:  material.Set,
	})
	t.Cleanup(func() { theme.SetTheme(prev) })
	cp := NewChat("chat")
	cp.sendBtn.Layout(render.Rect{X: 4, Y: 4, W: 28, H: 28})
	s := canvas.NewCPUSurface(36, 36)
	cp.sendBtn.Draw(s)
	img := s.Image()
	bg := img.RGBAAt(0, 0)
	minX, minY, maxX, maxY := 99, 99, -1, -1
	for y := 4; y < 32; y++ {
		for x := 4; x < 32; x++ {
			// Skip the rounded corners of the (transparent at rest) container.
			if img.RGBAAt(x, y) != bg {
				minX, minY, maxX, maxY = min(minX, x), min(minY, y), max(maxX, x), max(maxY, y)
			}
		}
	}
	if maxX < 0 {
		t.Fatal("no glyph pixels painted")
	}
	l, r := minX-4, 31-maxX
	tp, bt := minY-4, 31-maxY
	if abs(l-r) > 2 || abs(tp-bt) > 2 {
		t.Errorf("glyph off-centre in 28 square: left %d right %d top %d bottom %d", l, r, tp, bt)
	}
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}
