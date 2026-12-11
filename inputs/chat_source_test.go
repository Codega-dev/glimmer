package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/theme"
)

func TestChat_SetSourcePagesSeededItems(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	src := NewChatSliceSource(
		ChatMessage{ID: "u1", Role: ChatRoleUser, Text: "hi"},
		ChatMessage{ID: "a1", Role: ChatRoleAssistant, Text: "hello"},
	)
	c.SetSource(src)

	msgs := c.Messages()
	if len(msgs) != 2 {
		t.Fatalf("len(Messages()) = %d, want 2", len(msgs))
	}
	if msgs[0].ID != "u1" || msgs[1].ID != "a1" {
		t.Errorf("source IDs not preserved: %q, %q", msgs[0].ID, msgs[1].ID)
	}
	if n := len(c.cards); n != 2 {
		t.Fatalf("transcript rows = %d, want 2", n)
	}
}

func TestChat_SourceInsertStreamsNewRow(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	src := NewChatSliceSource(ChatMessage{ID: "u1", Role: ChatRoleUser, Text: "hi"})
	c.SetSource(src)

	src.Append(ChatMessage{Role: ChatRoleAssistant, Text: "answer"})

	msgs := c.Messages()
	if len(msgs) != 2 {
		t.Fatalf("len(Messages()) = %d, want 2", len(msgs))
	}
	if msgs[1].Text != "answer" || msgs[1].Role != ChatRoleAssistant {
		t.Errorf("inserted message = %+v, want the assistant answer", msgs[1])
	}
	if msgs[1].ID == "" {
		t.Error("inserted message has no minted ID")
	}
}

func TestChat_SourceUpdateStreamsThinkingTokens(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	src := NewChatSliceSource(ChatMessage{ID: "t1", Role: ChatRoleThinking, Text: "considering"})
	c.SetSource(src)

	// Thinking tokens arrive as repeated updates of one ID.
	src.SetText("t1", "considering the options")
	src.SetText("t1", "considering the options carefully")

	msgs := c.Messages()
	if len(msgs) != 1 {
		t.Fatalf("len(Messages()) = %d, want 1 (updates never insert)", len(msgs))
	}
	if msgs[0].Text != "considering the options carefully" {
		t.Errorf("message text = %q, want streamed replacement", msgs[0].Text)
	}

	// Unknown IDs are ignored, not panics.
	src.SetText("nope", "x")
	if len(c.Messages()) != 1 {
		t.Error("update of unknown ID changed the transcript")
	}
}

func TestChat_SourceReloadAndClear(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	src := NewChatSliceSource(ChatMessage{ID: "u1", Role: ChatRoleUser, Text: "hi"})
	c.SetSource(src)

	src.SetAll([]ChatMessage{
		{ID: "a1", Role: ChatRoleAssistant, Text: "fresh"},
		{ID: "a2", Role: ChatRoleAssistant, Text: "log"},
	})
	if msgs := c.Messages(); len(msgs) != 2 || msgs[0].ID != "a1" {
		t.Fatalf("after SetAll, Messages() = %+v, want fresh 2-item log", c.Messages())
	}

	src.Clear()
	if n := len(c.Messages()); n != 0 {
		t.Fatalf("after Clear, len(Messages()) = %d, want 0", n)
	}
	if n := len(c.cards); n != 0 {
		t.Fatalf("after Clear, transcript rows = %d, want 0", n)
	}
}

func TestChat_SourceRemoveIsIgnored(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	src := NewChatSliceSource(ChatMessage{ID: "u1", Role: ChatRoleUser, Text: "hi"})
	c.SetSource(src)

	// A foreign source publishing Remove must not disturb the transcript —
	// Clear / Reload is the removal path.
	src.Changes().Publish(data.Change[ChatMessage]{Kind: data.ChangeRemove, Key: "u1"})
	if msgs := c.Messages(); len(msgs) != 1 || msgs[0].ID != "u1" {
		t.Fatalf("Remove changed the transcript: %+v", c.Messages())
	}
}

func TestChat_SetSourceNilDetaches(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	src := NewChatSliceSource(ChatMessage{ID: "u1", Role: ChatRoleUser, Text: "hi"})
	c.SetSource(src)
	c.SetSource(nil)

	src.Append(ChatMessage{Role: ChatRoleAssistant, Text: "late"})
	if msgs := c.Messages(); len(msgs) != 1 {
		t.Fatalf("after detach, source append leaked in: %+v", c.Messages())
	}

	// Imperative writes still work while detached.
	c.AppendMessage(ChatRoleUser, "typed")
	if n := len(c.Messages()); n != 2 {
		t.Fatalf("len(Messages()) = %d, want 2", n)
	}
}

func TestChat_UpdateWithNilSourceIsSafe(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.Update() // must not panic without a bound source
	src := NewChatSliceSource()
	c.SetSource(src)
	c.Update() // synchronous source has no Poller; still safe
}

func TestChat_MenuDefaultsToSendOnly(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")

	if n := len(c.sendBtn.Menu); n != 0 {
		t.Fatalf("default send menu has %d items, want 0 (send-only)", n)
	}
	if n := len(c.plusBtn.Menu); n != 0 {
		t.Fatalf("default plus menu has %d items, want 0", n)
	}

	c.AppendPlusMenuItem(menus.MenuItem{Label: "Explain ticket"})
	c.SetPlusMenu([]menus.MenuItem{{Label: "Edit selection"}, {Label: "Summarize"}})

	got := c.plusBtn.Menu
	if len(got) != 2 || got[0].Label != "Edit selection" || got[1].Label != "Summarize" {
		t.Fatalf("plus menu = %+v, want SetPlusMenu to replace", got)
	}
	if n := len(c.sendBtn.Menu); n != 0 {
		t.Fatalf("send menu has %d items, want 0 (send stays send-only)", n)
	}
}

func TestChat_KeyPublishersObserveWithoutBreakingSubmit(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")

	var downs []core.Key
	c.SubscribeKeyDown(func(ev *core.KeyEvent) { downs = append(downs, ev.Key) })

	c.input.OnKeyDown(&core.KeyEvent{Key: core.KeyA})
	c.input.OnKeyUp(&core.KeyEvent{Key: core.KeyA})
	if len(downs) != 1 || downs[0] != core.KeyA {
		t.Errorf("keyDown events = %v, want one KeyA", downs)
	}

	// Submit handling is unchanged: Enter still sends through the same input.
	var sent []string
	c.SubscribeSend(func(sub ChatSubmission) { sent = append(sent, sub.Text) })
	c.input.SetText("hello")
	pressEnter(t, c.input, 0)
	if len(sent) != 1 || sent[0] != "hello" {
		t.Fatalf("send events = %#v, want one %q", sent, "hello")
	}
	if len(downs) != 2 || downs[1] != core.KeyEnter {
		t.Errorf("keyDown did not observe the Enter press: %v", downs)
	}
}

func TestChat_KeyUnsubscribeStopsDelivery(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")

	fired := 0
	unsub := c.SubscribeKeyDown(func(*core.KeyEvent) { fired++ })
	c.input.OnKeyDown(&core.KeyEvent{Key: core.KeyA})
	unsub()
	c.input.OnKeyDown(&core.KeyEvent{Key: core.KeyA})
	if fired != 1 {
		t.Fatalf("keyDown fired %d times, want 1 (unsubscribed before second)", fired)
	}
}

func TestChat_BubbleFillSlotsDefaultAndOverride(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	tk := theme.Active().Tokens

	if got := c.effFillIncoming().Resolve(tk); got != tk.SurfaceHighest {
		t.Errorf("effFillIncoming default resolves off-token")
	}
	if got := c.effFillOutgoing().Resolve(tk); got != tk.SurfaceHigh {
		t.Errorf("effFillOutgoing default resolves off-token")
	}

	custom := theme.LiteralColor(color.RGBA{R: 1, G: 2, B: 3, A: 255})
	c.FillIncoming = custom
	c.FillOutgoing = custom
	if got := c.effFillIncoming(); got != custom {
		t.Errorf("effFillIncoming = %v, want override", got)
	}
	if got := c.effFillOutgoing(); got != custom {
		t.Errorf("effFillOutgoing = %v, want override", got)
	}

	// Rows created after the override paint with it at draw time.
	c.AppendMessage(ChatRoleAssistant, "hi")
	row := msgCard(c, len(c.cards)-1)
	if row.bubble == nil {
		t.Fatal("assistant row has no bubble")
	}
	if got := row.bubble.EffectiveFill(); got != (color.RGBA{R: 1, G: 2, B: 3, A: 255}) {
		t.Errorf("bubble fill = %v, want literal override", got)
	}
}
