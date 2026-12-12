package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

const transcriptBody = "message body that occupies a row"

// overflowingChat is a laid-out chat whose transcript overflows its viewport.
func overflowingChat(t *testing.T, n int) *Chat {
	t.Helper()
	installChatTheme(t)
	c := NewChat("chat")
	for i := 0; i < n; i++ {
		c.AppendMessage(ChatRoleAssistant, transcriptBody)
	}
	c.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 300})
	if transcriptMaxScroll(c) == 0 {
		t.Fatal("transcript does not overflow; fixture too small")
	}
	return c
}

func lastCardBottom(c *Chat) int { b := c.cards[len(c.cards)-1].Bounds(); return b.Y + b.H }

// TestChatTranscript_IsDeclaredScrollingContainer pins the declaration: a
// plain Container under .transcript, Space(1) apart, scrolling vertically
// with the gutter reserved, following the end, bound to no source.
func TestChatTranscript_IsDeclaredScrollingContainer(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	if c.transcript.ID() != "chat.transcript" {
		t.Errorf("transcript id = %q", c.transcript.ID())
	}
	if c.transcript.OverflowY != OverflowAuto || c.transcript.OverflowX != OverflowDefault {
		t.Errorf("overflow = x:%v y:%v, want default/auto", c.transcript.OverflowX, c.transcript.OverflowY)
	}
	if got := c.transcript.EffectiveOverflowX(); got != OverflowVisible {
		t.Errorf("effective overflow x = %v, want visible (the width is not fixed)", got)
	}
	if !c.transcript.FollowEnd() {
		t.Error("wire() must turn follow-end on")
	}
	if c.transcript.rows != nil {
		t.Error("the transcript must not be bound with SetSource")
	}
	c.AppendMessage(ChatRoleUser, "a")
	c.AppendMessage(ChatRoleAssistant, "b")
	c.Layout(render.Rect{W: 400, H: 600})
	a, b := c.cards[0].Bounds(), c.cards[1].Bounds()
	if got := b.Y - (a.Y + a.H); got != theme.Active().Tokens.Space(1) {
		t.Errorf("gap between cards = %d, want Space(1)", got)
	}
	// The gutter (bar plus its tight gap) is reserved whether or not the bar shows.
	tok := theme.Active().Tokens
	sb := tok.ScrollbarGutter(tok.Space(theme.ScrollbarUnits))
	if got, max := b.W, c.transcript.Bounds().W-sb; got > max {
		t.Errorf("card width %d overlaps the gutter (max %d)", got, max)
	}
}

// A new message while pinned is in view in the same pass — no second layout.
func TestChatTranscript_NewMessageWhilePinnedScrollsIntoView(t *testing.T) {
	c := overflowingChat(t, 40)
	c.AppendMessage(ChatRoleAssistant, "newest")
	if got, want := transcriptScrollY(c), transcriptMaxScroll(c); got != want {
		t.Fatalf("scrollY = %d, want the end %d", got, want)
	}
	vp := c.transcript.scroll.viewport
	if got := lastCardBottom(c); got != vp.Y+vp.H {
		t.Errorf("newest card bottom = %d, want the viewport bottom %d", got, vp.Y+vp.H)
	}
}

// A new message while scrolled up leaves the view where it is.
func TestChatTranscript_NewMessageWhileScrolledUpHoldsView(t *testing.T) {
	c := overflowingChat(t, 40)
	c.transcript.OnWheel(&core.WheelEvent{DY: 3})
	held := transcriptScrollY(c)
	c.AppendMessage(ChatRoleAssistant, "new while scrolled up")
	if got := transcriptScrollY(c); got != held {
		t.Fatalf("scrollY moved from %d to %d", held, got)
	}
}

// Streamed text growing the last message keeps the bottom visible while pinned.
func TestChatTranscript_StreamedUpdateWhilePinnedKeepsBottom(t *testing.T) {
	c := overflowingChat(t, 20)
	idx := c.AppendMessage(ChatRoleAssistant, "")
	acc := ""
	for i := 0; i < 30; i++ {
		acc += "streamed words that wrap onto further lines of the answer "
		c.SetMessageText(idx, acc)
		if got, want := transcriptScrollY(c), transcriptMaxScroll(c); got != want {
			t.Fatalf("step %d: scrollY = %d, want the end %d", i, got, want)
		}
	}
	vp := c.transcript.scroll.viewport
	if got := lastCardBottom(c); got != vp.Y+vp.H {
		t.Errorf("streaming card bottom = %d, want the viewport bottom %d", got, vp.Y+vp.H)
	}
}

// A wheel the transcript does not consume reaches an outer scroller: at the
// end scrolling down, and a transcript with nothing to scroll.
func TestChatTranscript_UnconsumedWheelReachesOuterScroller(t *testing.T) {
	c := overflowingChat(t, 40)
	ev := &core.WheelEvent{DY: -1} // down, but already at the end
	c.transcript.OnWheel(ev)
	if ev.Handled {
		t.Error("a wheel the transcript cannot scroll must stay unhandled so an outer scroller gets it")
	}
	up := &core.WheelEvent{DY: 1}
	c.transcript.OnWheel(up)
	if !up.Handled {
		t.Error("a wheel the transcript scrolls must be consumed")
	}

	installChatTheme(t)
	short := NewChat("short")
	short.AppendMessage(ChatRoleUser, "hi")
	short.Layout(render.Rect{W: 400, H: 300})
	ev = &core.WheelEvent{DY: 1}
	short.transcript.OnWheel(ev)
	if ev.Handled {
		t.Error("a transcript that fits must not consume the wheel")
	}
}

// Insert in the middle lands at that index in both the messages and the cards.
func TestChatTranscript_InsertInTheMiddle(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.AppendMessage(ChatRoleUser, "first")
	c.AppendMessage(ChatRoleUser, "third")
	c.insertMessage(1, ChatMessage{ID: "mid", Role: ChatRoleSystem, Text: "middle"})
	c.Layout(render.Rect{W: 400, H: 600})

	if len(c.cards) != 3 || c.Messages()[1].ID != "mid" {
		t.Fatalf("cards = %d, messages = %+v", len(c.cards), c.Messages())
	}
	kids := c.transcript.Children()
	if len(kids) != 3 || kids[1] != core.Widget(c.cards[1]) {
		t.Fatalf("container children out of step with the cards")
	}
	if _, ok := c.cards[1].(*chatNoticeCard); !ok {
		t.Errorf("middle card is a %T, want the notice card", c.cards[1])
	}
	for i := 1; i < 3; i++ {
		if c.cards[i].Bounds().Y <= c.cards[i-1].Bounds().Y {
			t.Errorf("card %d is not below card %d", i, i-1)
		}
	}
}

// Clear unmounts every card and returns the view to the end, engaged.
func TestChatTranscript_ClearReturnsToEndEngaged(t *testing.T) {
	c := overflowingChat(t, 40)
	c.transcript.OnWheel(&core.WheelEvent{DY: 3})
	if transcriptPinned(c) {
		t.Fatal("wheel up should release follow-end")
	}
	c.Clear()
	if len(c.cards) != 0 || len(c.transcript.Children()) != 0 {
		t.Fatalf("after Clear: %d cards, %d children", len(c.cards), len(c.transcript.Children()))
	}
	if !transcriptPinned(c) || transcriptScrollY(c) != 0 {
		t.Errorf("after Clear: pinned=%v scrollY=%d, want engaged at 0", transcriptPinned(c), transcriptScrollY(c))
	}
	for i := 0; i < 40; i++ {
		c.AppendMessage(ChatRoleAssistant, transcriptBody)
	}
	if got, want := transcriptScrollY(c), transcriptMaxScroll(c); got != want || want == 0 {
		t.Errorf("after refill scrollY = %d, want the end %d", got, want)
	}
}

// Reloading from a source replaces the cards and the view follows the end.
func TestChatTranscript_ReloadFromSource(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	src := NewChatSliceSource(ChatMessage{ID: "u1", Role: ChatRoleUser, Text: "hi"})
	c.SetSource(src)
	c.Layout(render.Rect{W: 400, H: 300})

	var items []ChatMessage
	for i := 0; i < 40; i++ {
		items = append(items, ChatMessage{Role: ChatRoleAssistant, Text: transcriptBody})
	}
	src.SetAll(items)
	if len(c.cards) != 40 || len(c.transcript.Children()) != 40 {
		t.Fatalf("after reload: %d cards, %d children, want 40", len(c.cards), len(c.transcript.Children()))
	}
	if got, want := transcriptScrollY(c), transcriptMaxScroll(c); got != want || want == 0 {
		t.Errorf("after reload scrollY = %d, want the end %d", got, want)
	}
}
