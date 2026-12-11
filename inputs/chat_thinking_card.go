package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

// chatThinkingTitle labels the reasoning disclosure.
const chatThinkingTitle = "Thinking"

// chatThinkingCard is the card a ChatRoleThinking message renders as: the
// "Thinking" accordion holding the model's reasoning, then the accessory
// slot. The tree is declared in chat_thinking_card.glimmer.go.
//
// Reasoning arrives as raw, often half-formed prose that is rewritten on
// every streamed batch, so the body stays a plain subdued label — a markdown
// pass per batch would reflow text the reader is mid-sentence on.
//
// **invariant:** the section is the Accordion's Bare variant: no frame, a
// one-line header at the body text's size with the chevron beside the word,
// and the reasoning flush below it, so it reads as an aside to the answer
// rather than a panel competing with it. It takes the full row width so the
// reasoning wraps like the answer does.
type chatThinkingCard struct {
	chatCardBase

	thinking *Accordion
	view     *Label
}

func newChatThinkingCard(id string) *chatThinkingCard {
	c := &chatThinkingCard{chatCardBase: chatCardBase{BaseWidget: core.NewBaseWidget(id)}}
	c.SetSelf(c)
	c.Build()
	c.wire()
	return c
}

// wire resolves the declared parts and sets what Build cannot declare: the
// body's subdued tone, which matches the Bare header's muted title.
func (c *chatThinkingCard) wire() {
	c.bindSlot(c)
	c.thinking = core.FindByID(c, c.ID()+".thinking").(*Accordion)
	c.view = core.FindByID(c, c.ID()+".view").(*Label)
	c.view.SetTextColor(theme.Active().Tokens.OnSurfaceVariant)
}

func (c *chatThinkingCard) sync(m ChatMessage) {
	c.view.SetText(m.Text)
	c.syncAccessory(m)
}

func (c *chatThinkingCard) setText(s string) {
	c.view.SetText(s)
	c.Repaint()
}

func (c *chatThinkingCard) subscribeFold(fn func()) {
	c.thinking.SubscribeToggled(func(bool) { fn() })
}

// Preview fills an empty card with a reasoning line. Idempotent; never runs
// in the live app.
func (c *chatThinkingCard) Preview() {
	if c.synced {
		return
	}
	c.sync(ChatMessage{Role: ChatRoleThinking, Text: "The catalog needs an entry and a constructor; the schema is generated from it."})
}
