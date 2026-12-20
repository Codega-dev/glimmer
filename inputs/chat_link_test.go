package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

type fakeChatLinkView struct {
	*core.BaseWidget
	src string
	cb  func(core.LinkTarget)
}

func newFakeChatLinkView(id, markdown string) *fakeChatLinkView {
	v := &fakeChatLinkView{BaseWidget: core.NewBaseWidget(id)}
	v.SetSelf(v)
	v.src = markdown
	return v
}

func (v *fakeChatLinkView) SetSource(markdown string) { v.src = markdown }

func (v *fakeChatLinkView) SubscribeLinkActivated(fn func(core.LinkTarget)) func() {
	v.cb = fn
	return func() { v.cb = nil }
}

func TestChatPublishesLinkFromMessageView(t *testing.T) {
	prev := chatMessageViewFactory
	var last *fakeChatLinkView
	RegisterChatMessageView(func(id, markdown string) ChatMessageView {
		v := newFakeChatLinkView(id, markdown)
		last = v
		return v
	})
	t.Cleanup(func() { RegisterChatMessageView(prev) })

	c := NewChat("chat")
	c.AppendMessage(ChatRoleAssistant, "hi")
	if len(c.Messages()) != 1 {
		t.Fatalf("messages = %d, want 1", len(c.Messages()))
	}
	msgID := c.Messages()[0].ID

	target := core.LinkTarget{Href: "https://example.test/", Kind: core.LinkExternal}

	var gotID string
	var gotTarget core.LinkTarget
	n := 0
	unsub := c.SubscribeLinkActivated(func(id string, tg core.LinkTarget) {
		gotID = id
		gotTarget = tg
		n++
	})

	if last == nil || last.cb == nil {
		t.Fatal("view was not subscribed")
	}
	last.cb(target)

	if n != 1 {
		t.Fatalf("subscriber fired %d times, want 1", n)
	}
	if gotID != msgID {
		t.Errorf("messageID = %q, want %q", gotID, msgID)
	}
	if gotTarget != target {
		t.Errorf("target = %+v, want %+v", gotTarget, target)
	}

	unsub()
	last.cb(target)
	if n != 1 {
		t.Errorf("subscriber fired after unsubscribe: %d, want 1", n)
	}
}
