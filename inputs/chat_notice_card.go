package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

// chatNoticeCard is the card a ChatRoleSystem message renders as: a
// subdued, centred line, then the accessory slot. The tree is declared in
// chat_notice_card.glimmer.go.
//
// System notices carry the text a user most often needs verbatim — a
// settings path, an error string to paste into a search — so the label
// selects and copies like the message bodies around it.
type chatNoticeCard struct {
	chatCardBase

	notice *Label
}

func newChatNoticeCard(id string) *chatNoticeCard {
	c := &chatNoticeCard{chatCardBase: chatCardBase{BaseWidget: core.NewBaseWidget(id)}}
	c.SetSelf(c)
	c.Build()
	c.wire()
	return c
}

// wire resolves the declared parts; the subdued tone comes from a token at
// run time. An accessory is centred under the notice.
func (c *chatNoticeCard) wire() {
	c.bindSlot(c)
	c.notice = core.FindByID(c, c.ID()+".notice").(*Label)
	c.notice.SetTextColor(theme.Active().Tokens.OnSurfaceVariant)
	c.slot.SetLayoutCrossAlign(core.AlignCenter)
}

func (c *chatNoticeCard) sync(m ChatMessage) {
	c.notice.SetText(m.Text)
	c.syncAccessory(m)
}

func (c *chatNoticeCard) setText(s string) {
	c.notice.SetText(s)
	c.Repaint()
}

// Preview fills an empty card with a notice line. Idempotent; never runs in
// the live app.
func (c *chatNoticeCard) Preview() {
	if c.synced {
		return
	}
	c.sync(ChatMessage{Role: ChatRoleSystem, Text: "Conversation compacted — earlier turns were summarised."})
}
