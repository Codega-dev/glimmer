package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// Build lays out the tool card: a vertical stack, Space(1) apart, of the chip
// row, the detail accordion and the accessory slot. It declares structure
// only.
//
// The card shows exactly one of the chip and the accordion (sync): the chip
// row holds the small chip at its natural width, the accordion stretches
// across the row and starts hidden. The accordion's body is empty here — the
// Detail's message view is mounted when the first Detail arrives, because each
// view holds an editor. The accessory slot (.accessory) is a plain layout
// host hidden while no host widget is mounted in it. A hidden child takes no
// space and no gap. The icons, the header's label typography and the compact
// collapsed state are set by wire() (chat_tool_card.go).
//
// This file controls the gap between the visible section and the accessory.
func (chatToolCard *chatToolCard) Build() {
	chatToolCard.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	_chips := core.NewBaseWidget(chatToolCard.ID() + ".chips")
	_chips.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(0)))
	_chip := NewChip(chatToolCard.ID()+".chip", "")
	_chip.SetChipSize(ChipSizeSmall)
	_chips.AddChild(_chip)
	chatToolCard.AddChild(_chips)
	_detail := NewAccordion(chatToolCard.ID()+".detail", "")
	_detail.SetVisible(false)
	chatToolCard.AddChild(_detail)
	_accessory := core.NewBaseWidget(chatToolCard.ID() + ".accessory")
	_accessory.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(0)))
	_accessory.SetVisible(false)
	chatToolCard.AddChild(_accessory)
}
