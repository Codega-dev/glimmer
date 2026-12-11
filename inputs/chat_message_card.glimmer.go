package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Build lays out the message card: a vertical stack, Space(1) apart, of the
// bubble row and the accessory slot. It declares structure only.
//
// The bubble row (.row) hugs its bubble and places it at the role's edge
// (chat_card.go); the bubble itself is a plain Container with the Soft shape,
// Space(1) of padding on every side and a vertical layout, Space(1) apart,
// of the attachment strip and the message view. The strip is hidden until
// the message carries attachments, and a hidden child takes no space and no
// gap. The bubble's fill follows the Chat's fill slots and variant, so wire()
// and sync set it. The accessory slot (.accessory) is a plain layout host
// hidden while no host widget is mounted in it (setAccessory); the gap above
// it is the stack's Space(1).
//
// This file controls the padding inside the bubble, the gap between strip and
// text, and the gap between bubble and accessory; the width rule is Go.
func (chatMessageCard *chatMessageCard) Build() {
	chatMessageCard.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	row := newChatBubbleRow(chatMessageCard.ID() + ".row")
	_bubble := NewContainer(chatMessageCard.ID() + ".bubble")
	catalog.ApplyVariant(_bubble, "Container", "Plain")
	_bubble.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	_bubble.SetShape(render.Soft)
	_bubble.SetStyle(&render.Style{Padding: render.Box{Left: theme.Active().Tokens.Space(1), Top: theme.Active().Tokens.Space(1), Right: theme.Active().Tokens.Space(1), Bottom: theme.Active().Tokens.Space(1)}})
	attachments := newChatAttachmentStrip(chatMessageCard.ID() + ".bubble.attachments")
	attachments.SetVisible(false)
	_bubble.AddChild(attachments)
	view := newChatMessageView(chatMessageCard.ID()+".view", "")
	_bubble.AddChild(view)
	row.AddChild(_bubble)
	chatMessageCard.AddChild(row)
	_accessory := core.NewBaseWidget(chatMessageCard.ID() + ".accessory")
	_accessory.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(0)))
	_accessory.SetVisible(false)
	chatMessageCard.AddChild(_accessory)
}
