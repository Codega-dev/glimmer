package inputs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// A thinking row is a collapsible section, and folding it has to shorten
// the transcript: the Accordion only repaints itself, so without the
// transcript's toggled subscription the rows below would keep the offsets
// they had while the reasoning was open.
func TestChat_ThinkingSectionCollapseReflowsTranscript(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.AppendMessage(ChatRoleUser, "How do I center a container's children?")
	c.AppendMessage(ChatRoleThinking, strings.Repeat("reasoning that wraps over several lines. ", 8))
	c.AppendMessage(ChatRoleAssistant, "Set the layout's cross-axis alignment to center.")
	// Tall enough that the transcript never scrolls, so any movement below
	// is reflow and not the pin-to-bottom behaviour.
	c.Layout(render.Rect{X: 0, Y: 0, W: 480, H: 2000})

	acc := thinkingCardAt(c, 1).thinking
	if acc == nil {
		t.Fatal("thinking row has no Accordion section")
	}
	if !acc.Expanded {
		t.Fatal("thinking section should start expanded so reasoning is visible as it streams")
	}
	expandedH := transcriptContentH(c)
	answerY := c.cards[2].Bounds().Y

	acc.SetExpanded(false)

	if transcriptContentH(c) >= expandedH {
		t.Fatalf("collapsing thinking left contentH at %d (was %d); transcript did not reflow", transcriptContentH(c), expandedH)
	}
	if got := c.cards[2].Bounds().Y; got >= answerY {
		t.Fatalf("answer row stayed at y=%d (was %d) after collapse; rows below did not move up", got, answerY)
	}
}

// The two speakers separate by elevation, and both have to clear the
// SurfaceDim a host backgrounds the transcript with — a bubble the
// same colour as the page behind it is invisible.
func TestChat_UserAndAssistantBubblesUseDistinctSurfaceLevels(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.AppendMessage(ChatRoleUser, "question")
	c.AppendMessage(ChatRoleAssistant, "answer")

	user := msgCard(c, 0).bubble
	assistant := msgCard(c, 1).bubble
	if user == nil || assistant == nil {
		t.Fatal("both user and assistant rows must render a bubble")
	}
	page := theme.Active().Tokens.SurfaceDim
	if user.EffectiveFill() == assistant.EffectiveFill() {
		t.Fatalf("user and assistant bubbles share fill %v; speakers do not read apart", user.EffectiveFill())
	}
	if user.EffectiveFill() == page {
		t.Fatalf("user bubble fill %v matches the page surface; bubble is invisible", user.EffectiveFill())
	}
	if assistant.EffectiveFill() == page {
		t.Fatalf("assistant bubble fill %v matches the page surface; bubble is invisible", assistant.EffectiveFill())
	}
}

// Assistant bubbles hug the left edge and the user's own hug the right —
// the alignment is what tells the reader who spoke before they read a word.
func TestChat_AssistantBubbleHugsLeftUserBubbleHugsRight(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.AppendMessage(ChatRoleUser, "hi")
	c.AppendMessage(ChatRoleAssistant, "hello")
	c.Layout(render.Rect{X: 0, Y: 0, W: 480, H: 2000})

	userRow, assistantRow := msgCard(c, 0), msgCard(c, 1)
	ub, ab := userRow.bubble.Bounds(), assistantRow.bubble.Bounds()

	if ab.X != assistantRow.Bounds().X {
		t.Fatalf("assistant bubble x=%d, want flush with row left edge %d", ab.X, assistantRow.Bounds().X)
	}
	wantRight := userRow.Bounds().X + userRow.Bounds().W
	if got := ub.X + ub.W; got != wantRight {
		t.Fatalf("user bubble right edge = %d, want flush with row right edge %d", got, wantRight)
	}
	// Neither bubble may exceed the configured share of the row.
	maxW := bubbleMaxW(userRow.Bounds().W)
	if ub.W > maxW || ab.W > maxW {
		t.Fatalf("bubble widths (user %d, assistant %d) exceed max %d", ub.W, ab.W, maxW)
	}
}

// Reasoning streams in exactly like an assistant message: repeated
// SetMessageText on the thinking row's index replaces its body.
func TestChat_SetMessageTextStreamsIntoThinkingRow(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	idx := c.AppendMessage(ChatRoleThinking, "The user")
	c.Layout(render.Rect{X: 0, Y: 0, W: 480, H: 400})

	c.SetMessageText(idx, "The user wants cross-axis centering")

	if got := c.Messages()[idx].Text; got != "The user wants cross-axis centering" {
		t.Fatalf("thinking text = %q, want the streamed value", got)
	}
	if got := c.Messages()[idx].Role; got != ChatRoleThinking {
		t.Fatalf("streaming changed the row role to %v", got)
	}
}
