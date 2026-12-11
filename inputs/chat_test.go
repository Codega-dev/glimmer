package inputs

import (
	"image/color"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
)

// installChatTheme installs a minimal hand-built theme (the themes package
// imports inputs, so an internal test can't use themes.Light()) with the
// tokens and style tables Chat's composition reads.
func installChatTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	on := color.RGBA{R: 0xe6, G: 0xe0, B: 0xe9, A: 0xff}
	theme.SetTheme(&theme.Theme{
		Tokens: theme.Tokens{
			Primary:               color.RGBA{R: 0xd0, G: 0xbc, B: 0xff, A: 0xff},
			OnPrimary:             on,
			OnSurface:             on,
			OnSurfaceVariant:      on,
			Surface:               color.RGBA{R: 0x21, G: 0x1f, B: 0x26, A: 0xff},
			SurfaceDim:            color.RGBA{R: 0x14, G: 0x12, B: 0x18, A: 0xff},
			SurfaceHighest:        color.RGBA{R: 0x36, G: 0x34, B: 0x3b, A: 0xff},
			ChatBubbleMaxWidthPct: 80,
			ChatInputMaxRows:      4,
		},
	})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

func pressEnter(t *testing.T, in *TextInput, mods core.Modifiers) {
	t.Helper()
	in.Base().OnKeyDown(&core.KeyEvent{Key: core.KeyEnter, Modifiers: mods})
}

func TestChat_AppendAndSetMessageTextIndexStability(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")

	if got := c.AppendMessage(ChatRoleUser, "hi"); got != 0 {
		t.Fatalf("first index = %d, want 0", got)
	}
	if got := c.AppendMessage(ChatRoleAssistant, "hello"); got != 1 {
		t.Fatalf("second index = %d, want 1", got)
	}
	if got := c.AppendMessage(ChatRoleTool, "ran tests\ndetails"); got != 2 {
		t.Fatalf("third index = %d, want 2", got)
	}

	// Streaming-style replacement: growing prefixes at a stable index.
	c.SetMessageText(1, "hello there")
	c.SetMessageText(1, "hello there, world")

	msgs := c.Messages()
	if len(msgs) != 3 {
		t.Fatalf("len(Messages()) = %d, want 3", len(msgs))
	}
	if msgs[0].Text != "hi" || msgs[0].Role != ChatRoleUser {
		t.Errorf("message 0 mutated: %+v", msgs[0])
	}
	if msgs[1].Text != "hello there, world" {
		t.Errorf("message 1 = %q, want streamed replacement", msgs[1].Text)
	}
	if msgs[2].Text != "ran tests\ndetails" || msgs[2].Role != ChatRoleTool {
		t.Errorf("message 2 mutated: %+v", msgs[2])
	}

	// Out-of-range indices are ignored, not panics.
	c.SetMessageText(-1, "x")
	c.SetMessageText(3, "x")
}

func TestChat_Clear(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.AppendMessage(ChatRoleUser, "one")
	c.AppendMessage(ChatRoleSystem, "two")

	c.Clear()

	if n := len(c.Messages()); n != 0 {
		t.Fatalf("len(Messages()) after Clear = %d, want 0", n)
	}
	if n := len(c.cards); n != 0 {
		t.Fatalf("transcript rows after Clear = %d, want 0", n)
	}
	if n := len(c.transcript.Children()); n != 0 {
		t.Fatalf("transcript children after Clear = %d, want 0", n)
	}
	// Indices restart at 0 after Clear.
	if got := c.AppendMessage(ChatRoleUser, "again"); got != 0 {
		t.Fatalf("index after Clear = %d, want 0", got)
	}
}

func TestChat_SendPublishesTypedTextAndClearsInput(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")

	var got []string
	c.SubscribeSend(func(sub ChatSubmission) { got = append(got, sub.Text) })

	c.input.SetText("hello **world**")
	pressEnter(t, c.input, 0)

	if len(got) != 1 || got[0] != "hello **world**" {
		t.Fatalf("send events = %#v, want one %q", got, "hello **world**")
	}
	if txt := c.input.Text(); txt != "" {
		t.Errorf("input after send = %q, want cleared", txt)
	}

	// Whitespace-only input does not fire (nothing to send).
	c.input.SetText("   ")
	pressEnter(t, c.input, 0)
	if len(got) != 1 {
		t.Errorf("whitespace submit fired send: %#v", got)
	}
}

func TestChat_ShiftEnterInsertsNewlineInsteadOfSending(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")

	fired := 0
	c.SubscribeSend(func(ChatSubmission) { fired++ })

	c.input.SetText("line one")
	c.input.SetCaretPosition(len([]rune("line one")))
	pressEnter(t, c.input, core.ModShift)

	if fired != 0 {
		t.Fatalf("Shift+Enter fired send %d times, want 0", fired)
	}
	if txt := c.input.Text(); !strings.Contains(txt, "\n") {
		t.Errorf("Shift+Enter did not insert newline: %q", txt)
	}
}

func TestChat_SetBusyHidesSendAffordanceAndIgnoresEnter(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")

	if !c.sendBtn.Base().IsVisible() {
		t.Fatal("send button should be visible while idle")
	}
	if c.spinner.Base().IsVisible() {
		t.Fatal("spinner should be hidden while idle")
	}

	c.SetBusy(true)

	// No dead controls: the send affordance is hidden, never disabled.
	if c.sendBtn.Base().IsVisible() {
		t.Error("send button should be hidden while busy")
	}
	if !c.sendBtn.Enabled {
		t.Error("send button must stay enabled (hidden, not disabled)")
	}
	if !c.spinner.Base().IsVisible() {
		t.Error("spinner should be visible while busy")
	}
	if !c.Busy() {
		t.Error("Busy() = false after SetBusy(true)")
	}

	// Enter-to-send is ignored while busy; the draft is preserved.
	fired := 0
	c.SubscribeSend(func(ChatSubmission) { fired++ })
	c.input.SetText("queued")
	pressEnter(t, c.input, 0)
	if fired != 0 {
		t.Errorf("send fired %d times while busy, want 0", fired)
	}
	if txt := c.input.Text(); txt != "queued" {
		t.Errorf("busy submit cleared input: %q, want %q", txt, "queued")
	}

	c.SetBusy(false)
	if !c.sendBtn.Base().IsVisible() {
		t.Error("send button should be visible again after SetBusy(false)")
	}
	if c.spinner.Base().IsVisible() {
		t.Error("spinner should be hidden again after SetBusy(false)")
	}
}

func TestChat_SubscribeSendUnsubscribeStopsDelivery(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")

	fired := 0
	unsub := c.SubscribeSend(func(ChatSubmission) { fired++ })

	c.input.SetText("first")
	pressEnter(t, c.input, 0)
	unsub()
	c.input.SetText("second")
	pressEnter(t, c.input, 0)

	if fired != 1 {
		t.Fatalf("send fired %d times, want 1 (unsubscribed before second)", fired)
	}
}

func TestChat_LayoutBoundsContainment(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.AppendMessage(ChatRoleUser, "short question")
	c.AppendMessage(ChatRoleAssistant, "an answer")
	c.AppendMessage(ChatRoleTool, "ran a tool")
	c.AppendMessage(ChatRoleSystem, "session started")

	root := testutil.NewFakeContainer("root", c)
	root.Layout(render.Rect{X: 0, Y: 0, W: 480, H: 400})

	testutil.AssertBoundsContainment(t, root)

	// The four roles produced four rows inside the transcript.
	if n := len(c.cards); n != 4 {
		t.Fatalf("transcript rows = %d, want 4", n)
	}
}

func TestChat_TranscriptPinsToBottomAndUnpinsOnWheelUp(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	for i := 0; i < 40; i++ {
		c.AppendMessage(ChatRoleAssistant, "message body that occupies a row")
	}
	c.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 300})

	tr := c.transcript
	if transcriptContentH(c) <= tr.Bounds().H {
		t.Skip("content does not overflow at this size; pin behaviour untestable")
	}
	if transcriptScrollY(c) != transcriptMaxScroll(c) {
		t.Fatalf("pinned transcript scrollY = %d, want max %d", transcriptScrollY(c), transcriptMaxScroll(c))
	}

	// Wheel up: unpin and hold position across new content.
	tr.OnWheel(&core.WheelEvent{DY: 3})
	if transcriptPinned(c) {
		t.Fatal("wheel-up should unpin the transcript")
	}
	held := transcriptScrollY(c)
	c.AppendMessage(ChatRoleAssistant, "new message while scrolled up")
	if transcriptScrollY(c) != held {
		t.Fatalf("append yanked scroll from %d to %d while unpinned", held, transcriptScrollY(c))
	}

	// Wheel back to the bottom: re-pin, and appends follow again.
	for i := 0; i < 1000 && !transcriptPinned(c); i++ {
		tr.OnWheel(&core.WheelEvent{DY: -3})
	}
	if !transcriptPinned(c) {
		t.Fatal("scrolling to the bottom should re-pin the transcript")
	}
	c.AppendMessage(ChatRoleAssistant, "newest")
	if transcriptScrollY(c) != transcriptMaxScroll(c) {
		t.Fatalf("pinned append: scrollY = %d, want max %d", transcriptScrollY(c), transcriptMaxScroll(c))
	}
}

// The Stop button takes Send's place only while busy with a stop handler (a
// subscriber or an in-flight service turn); busy with nothing to stop shows
// the spinner instead — never a dead control reaching nobody.
func TestChat_StopButtonOnlyWithHandlerWhileBusy(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	stopVisible := func() bool { return c.stopBtn.Base().IsVisible() }

	if stopVisible() {
		t.Fatal("stop button visible while idle; want hidden")
	}
	// Busy with nothing to stop: spinner only, no dead button.
	c.SetBusy(true)
	if stopVisible() {
		t.Fatal("stop button visible while busy with no handler; want hidden (no dead controls)")
	}
	if !c.spinner.Base().IsVisible() {
		t.Fatal("spinner should be visible while busy")
	}

	unsub := c.SubscribeStop(func() {})
	if !stopVisible() {
		t.Fatal("stop button hidden while busy with a subscriber; want visible in Send's slot")
	}
	if c.spinner.Base().IsVisible() || c.sendBtn.Base().IsVisible() {
		t.Fatal("spinner or send visible beside Stop; want Stop alone in the slot")
	}
	unsub()
	if stopVisible() {
		t.Fatal("stop button still visible after the last subscriber left; want hidden")
	}
	if !c.spinner.Base().IsVisible() {
		t.Fatal("spinner hidden after the last stop subscriber left while busy; want it back")
	}

	c.SetBusy(false)
	if stopVisible() {
		t.Fatal("stop button visible while idle; want hidden")
	}
}

// Clicking the Stop button routes through Stop: subscribers are published
// to (what a source-driven host's cancel hangs off) without touching the
// transcript.
func TestChat_StopButtonClickPublishesToSubscribers(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")

	fired := 0
	unsub := c.SubscribeStop(func() { fired++ })
	defer unsub()
	c.SetBusy(true)

	c.stopBtn.TriggerClick()
	if fired != 1 {
		t.Fatalf("stop clicks delivered %d times, want 1", fired)
	}
	if len(c.Messages()) != 0 {
		t.Errorf("stop publish recorded %d messages, want 0 (no turn to cancel)", len(c.Messages()))
	}

	// Direct Stop publishes too, and unsubscribing stops delivery.
	c.Stop()
	unsub()
	c.Stop()
	if fired != 2 {
		t.Fatalf("stop delivered %d times, want 2 (third call unsubscribed)", fired)
	}
}

// A serviced turn shows the Stop button with no subscribers (the built-in
// turn cancel is its handler); stopping hides it again once the closer
// drains and busy clears.
func TestChat_StopButtonShowsForServiceTurn(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	svc := newFakeService(nil)
	svc.release = make(chan struct{})
	c.SetService(svc)

	sendText(t, c, "run long task")
	pumpUntil(t, c, func() bool { return c.Busy() && len(c.Messages()) == 1 })
	if !c.stopBtn.Base().IsVisible() {
		t.Fatal("stop button hidden during a service turn with no subscribers; want visible (turn cancel handles it)")
	}
	if c.spinner.Base().IsVisible() || c.sendBtn.Base().IsVisible() {
		t.Fatal("spinner or send visible during a stoppable service turn; want Stop alone")
	}

	c.stopBtn.TriggerClick()
	pumpUntil(t, c, func() bool { return !c.Busy() })
	if c.stopBtn.Base().IsVisible() {
		t.Fatal("stop button still visible after the turn stopped and busy cleared")
	}
	if !c.sendBtn.Base().IsVisible() {
		t.Fatal("send hidden after the turn ended; want it back in the slot")
	}
	msgs := c.Messages()
	if len(msgs) != 2 || msgs[1].Text != "Stopped." {
		t.Fatalf("messages after stop-button click = %+v, want echo + Stopped.", msgs)
	}
	close(svc.release)
}
