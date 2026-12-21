package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

// chatToolCard is the card a ChatRoleTool message renders as. It declares
// both the small chip and the detail accordion (chat_tool_card.glimmer.go)
// and shows exactly one: the chip when the message has no Detail, the
// accordion when it does. The accordion's head is the tool line (name +
// status) and its body the Detail; it starts collapsed so a tool-heavy
// transcript stays scannable until a row is opened.
//
// **invariant:** the accordion keeps its expanded state across syncs while
// the message carries a Detail; a Detail that disappears collapses it, so a
// Detail that returns starts collapsed.
// **invariant:** the Detail's message view is mounted the first time a
// Detail arrives, never in Build — each view holds an editor, and most tool
// rows never carry one.
// **invariant:** the card stashes the latest Meta so text-only updates
// (setText, source ChangeUpdate) keep the head's status suffix.
type chatToolCard struct {
	chatCardBase

	meta map[string]string
	// chips is the row that keeps the chip at its natural width; it shows
	// and hides with the chip.
	chips  *core.BaseWidget
	chip   *Chip
	detail *Accordion
	// detailView is the Detail body, nil until the first Detail arrives.
	detailView ChatMessageView
}

func newChatToolCard(id string) *chatToolCard {
	c := &chatToolCard{chatCardBase: chatCardBase{BaseWidget: core.NewBaseWidget(id)}}
	c.SetSelf(c)
	c.Build()
	c.wire()
	return c
}

// wire resolves the declared parts and sets what Build cannot declare: the
// chip's icon, and the accordion's build icon, label typography (it keeps the
// thinking row's subordinate header) and compact band, collapsed to start.
func (c *chatToolCard) wire() {
	c.bindSlot(c)
	c.chips = core.FindByID(c, c.ID()+".chips").Base()
	c.chip = core.FindByID(c, c.ID()+".chip").(*Chip)
	c.detail = core.FindByID(c, c.ID()+".detail").(*Accordion)
	c.chip.Icon = theme.IconBuild
	c.detail.Header().Typography = theme.UITextStyleLabel
	c.detail.IconName = theme.IconBuild
	// SetCompact re-pads for the compact band on the label scale already set.
	c.detail.SetCompact(true)
	c.detail.SetExpanded(false)
}

func (c *chatToolCard) showChip(on bool) {
	c.chips.SetVisible(on)
	c.chip.SetVisible(on)
}

func (c *chatToolCard) sync(m ChatMessage) {
	c.meta = cloneChatMeta(m.Meta)
	label := toolChipLabel(m.Text, m.Meta)
	if m.Detail == "" {
		// Detail-less rows are chip-only.
		if c.detail.IsVisible() {
			c.detail.SetVisible(false)
			c.detail.SetExpanded(false)
		}
		c.showChip(true)
		c.chip.Text = label
		c.chip.Repaint()
	} else {
		// Detailed rows are accordion-only: the section whose head is the
		// tool line.
		c.showChip(false)
		if c.detailView == nil {
			c.detailView = newChatMessageView(c.ID()+".detail.view", m.Detail)
			if v, ok := c.detailView.(ChatLinkView); ok {
				v.SubscribeLinkActivated(func(t core.LinkTarget) {
					if c.owner != nil {
						c.owner.linkActivated.Publish(chatLinkEvent{messageID: c.msgID, target: t})
					}
				})
			}
			c.detail.AddChild(c.detailView)
		} else {
			c.detailView.SetSource(m.Detail)
		}
		c.detail.SetTitle(label)
		c.detail.SetVisible(true)
	}
	c.syncAccessory(m)
}

func (c *chatToolCard) setText(s string) {
	label := toolChipLabel(s, c.meta)
	c.chip.Text = label
	c.chip.Repaint()
	c.detail.SetTitle(label)
	c.Repaint()
}

func (c *chatToolCard) subscribeFold(fn func()) {
	c.detail.SubscribeToggled(func(bool) { fn() })
}

// Preview fills an empty card with a tool line carrying a status.
// Idempotent; never runs in the live app.
func (c *chatToolCard) Preview() {
	if c.synced {
		return
	}
	c.sync(ChatMessage{Role: ChatRoleTool, Text: "ran tests", Meta: map[string]string{"status": "done"}})
}
