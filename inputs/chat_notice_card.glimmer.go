package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// Build lays out the notice card: a vertical stack, Space(1) apart, of the
// notice label and the accessory slot. It declares structure only.
//
// The label wraps, centres its text and selects; its subdued tone comes from
// a token at run time and is set by wire() (chat_notice_card.go). The
// accessory slot (.accessory) is a plain layout host hidden while no host
// widget is mounted in it, so an empty slot takes neither space nor the gap
// above it.
//
// This file controls the gap between the notice and the accessory.
func (chatNoticeCard *chatNoticeCard) Build() {
	chatNoticeCard.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	_notice := NewLabel(chatNoticeCard.ID()+".notice", "")
	_notice.SetSelectable(true)
	_notice.Wrap = true
	_notice.Align = TextAlignCenter
	chatNoticeCard.AddChild(_notice)
	_accessory := core.NewBaseWidget(chatNoticeCard.ID() + ".accessory")
	_accessory.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(0)))
	_accessory.SetVisible(false)
	chatNoticeCard.AddChild(_accessory)
}
