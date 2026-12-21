package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

// chatMessageCard is the card a user or assistant message renders as: a
// bubble holding the attachment strip and the message view, then the
// accessory slot. One type serves both roles; sync sets which it is. The
// tree is declared in chat_message_card.glimmer.go.
//
// **invariant:** the bubble is a real Container painted by Container itself:
// its fill is the Chat's incoming (assistant) or outgoing (user) fill slot,
// else the variant's derived token, and its shape is the Soft role.
// **invariant:** sync sets the attachment strip from the first message the
// card renders only — a sent message's attachments are a record; a source
// update replaces them through setAttachments.
type chatMessageCard struct {
	chatCardBase

	role   ChatRole
	row    *chatBubbleRow
	bubble *Container
	strip  *chatAttachmentStrip
	view   ChatMessageView
}

func newChatMessageCard(id string) *chatMessageCard {
	c := &chatMessageCard{chatCardBase: chatCardBase{BaseWidget: core.NewBaseWidget(id)}}
	c.SetSelf(c)
	c.Build()
	c.wire()
	return c
}

// wire resolves the declared parts into the struct's fields.
func (c *chatMessageCard) wire() {
	find := func(name string) core.Widget { return core.FindByID(c, c.ID()+"."+name) }
	c.bindSlot(c)
	c.row = find("row").(*chatBubbleRow)
	c.bubble = find("bubble").(*Container)
	c.strip = find("bubble.attachments").(*chatAttachmentStrip)
	c.row.strip = c.strip
	c.view = find("view").(ChatMessageView)
}

// refreshFill resolves the bubble's background: a set style slot wins,
// otherwise the side's derived fill under the owning Chat's variant applies
// (see chatBubbleFill). The two speakers separate by elevation rather than
// hue (Material 3's incoming/outgoing convention); the levels are picked so
// both bubbles clear whatever surface a chat normally sits on: SurfaceHigh
// clears Surface itself, and SurfaceHighest clears both.
func (c *chatMessageCard) refreshFill() {
	variant := ChatBubbles
	var slot *theme.ColorValue
	if c.owner != nil {
		variant = c.owner.variant
		slot = c.owner.fillSlot(c.role)
	}
	fill := chatBubbleFill(theme.Active().Tokens, variant, c.role == ChatRoleAssistant)
	if slot != nil {
		fill = slot.Or(fill)
	}
	if want := theme.LiteralColor(fill); c.bubble.Fill != want {
		c.bubble.Fill = want
		c.bubble.Repaint()
	}
}

// attach hands the card its Chat and message, and subscribes once to the
// message view's link signal (when the view has one), forwarding each
// followed target to the Chat's SubscribeLinkActivated subscribers tagged with
// this card's message ID.
func (c *chatMessageCard) attach(owner *Chat, msgID string) {
	c.chatCardBase.attach(owner, msgID)
	if owner == nil {
		return
	}
	if v, ok := c.view.(ChatLinkView); ok {
		v.SubscribeLinkActivated(func(t core.LinkTarget) {
			if c.owner != nil {
				c.owner.linkActivated.Publish(chatLinkEvent{messageID: c.msgID, target: t})
			}
		})
	}
}

// setAttachments installs the chips a sent message shows, hiding the strip
// while there are none. They carry no delete affordance — a sent attachment
// is a record, not something the reader can still take back.
func (c *chatMessageCard) setAttachments(atts []ChatAttachment) {
	c.strip.setAttachments(atts)
	c.strip.SetVisible(len(atts) > 0)
}

func (c *chatMessageCard) sync(m ChatMessage) {
	if !c.synced {
		c.setAttachments(m.Attachments)
	}
	c.role = m.Role
	c.row.user = m.Role == ChatRoleUser
	if c.row.user {
		c.slot.SetLayoutCrossAlign(core.AlignEnd)
	} else {
		c.slot.SetLayoutCrossAlign(core.AlignStart)
	}
	c.refreshFill()
	c.view.SetSource(m.Text)
	c.syncAccessory(m)
}

func (c *chatMessageCard) setText(s string) {
	c.view.SetSource(s)
	c.Repaint()
}

// Preview fills an empty card with a short answer so the designer shows a
// bubble instead of an empty box. Idempotent; never runs in the live app.
func (c *chatMessageCard) Preview() {
	if c.synced {
		return
	}
	c.sync(ChatMessage{Role: ChatRoleAssistant, Text: "Register it in the catalog, then regenerate the widget schema."})
}
