package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// Build lays out the thinking card: a vertical stack, Space(1) apart, of the
// "Thinking" accordion and the accessory slot. It declares structure only.
//
// The accordion is the Bare variant: no outline or fill, a one-line header
// at the body text's size in the muted tone with the chevron just after the
// word, and a flush body. It stretches across the row and holds one plain,
// wrapping, selectable label as its body; it starts expanded so reasoning
// can be watched as it streams, and folds away once the answer lands. The
// accessory slot (.accessory) is a plain layout host hidden while no host
// widget is mounted in it, so an empty slot takes neither space nor the gap
// above it. The body's subdued tone comes from tokens at run time and is set
// by wire() (chat_thinking_card.go).
//
// This file controls the gap between the section and the accessory.
func (chatThinkingCard *chatThinkingCard) Build() {
	chatThinkingCard.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	_thinking := NewAccordion(chatThinkingCard.ID()+".thinking", "Thinking")
	catalog.ApplyVariant(_thinking, "Accordion", "Bare")
	_view := NewLabel(chatThinkingCard.ID()+".view", "")
	_view.SetSelectable(true)
	_view.Wrap = true
	_thinking.AddChild(_view)
	chatThinkingCard.AddChild(_thinking)
	_accessory := core.NewBaseWidget(chatThinkingCard.ID() + ".accessory")
	_accessory.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(0)))
	_accessory.SetVisible(false)
	chatThinkingCard.AddChild(_accessory)
}
