package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// Chat and its transcript report honest content height: composer plus rows,
// clamped to the offer — never the offer itself. A greedy natural poisons
// shrink distribution in scrollable parents: the New Page dialog measured
// 1956px of room, the chat claimed it all, and every sibling paid (a title
// label laid out at 9px against its 18px natural).
func TestChat_MeasureHonestNaturalHeight(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")

	const offerW, offerH = 788, 5000
	got := c.Measure(render.Constraints{MaxW: offerW, MaxH: offerH})
	if got.H >= offerH {
		t.Errorf("empty chat natural H = %d, want content-sized, not the %d offer", got.H, offerH)
	}
	if got.H < c.Hints.Min.H {
		t.Errorf("empty chat H = %d, want at least the %d floor", got.H, c.Hints.Min.H)
	}

	c.AppendMessage(ChatRoleUser, "first —— with enough words to wrap a line or two of transcript")
	c.AppendMessage(ChatRoleAssistant, "second")
	// Compact rows fit under the widget's height floor, so add enough that
	// content outgrows it.
	for i := 0; i < 6; i++ {
		c.AppendMessage(ChatRoleAssistant, "more")
	}
	withRows := c.Measure(render.Constraints{MaxW: offerW, MaxH: offerH})
	if withRows.H <= got.H {
		t.Errorf("chat with rows H = %d, want growth past empty %d", withRows.H, got.H)
	}
	if withRows.H >= offerH {
		t.Errorf("chat with rows H = %d, want below the %d offer", withRows.H, offerH)
	}
}

func TestChatTranscript_MeasureHonestNaturalHeight(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")

	if got := c.transcript.Measure(render.Constraints{MaxW: 788, MaxH: 5000}); got.H != 0 {
		t.Errorf("empty transcript H = %d, want 0", got.H)
	}
	c.AppendMessage(ChatRoleUser, "hello")
	c.AppendMessage(ChatRoleAssistant, "world")
	got := c.transcript.Measure(render.Constraints{MaxW: 788, MaxH: 5000})
	if got.H <= 0 {
		t.Errorf("transcript with rows H = %d, want content height", got.H)
	}
	if got.H >= 5000 {
		t.Errorf("transcript H = %d, want below the offer", got.H)
	}
}
