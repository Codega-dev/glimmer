package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// Build lays out the approval card: a vertical stack, Space(1) apart, of the
// proposal row and the accessory slot. It declares structure only.
//
// The proposal row (.approval) lays its children out left to right, Space(1)
// apart, top-aligned: the summary label (wrapping, selectable, stretching
// horizontally to take what the buttons leave), the Approve button (small)
// and the Deny button (small, outlined). A decided card hides the buttons,
// and an approved one hides the whole card; a hidden child takes no space and
// no gap. The accessory slot (.accessory) is a plain layout host hidden while
// no host widget is mounted in it. The Chat's click routing is wired in
// wire() (chat_approval_card.go).
//
// This file controls the gap between the summary and the buttons, and the gap
// between the proposal row and the accessory.
func (chatApprovalCard *chatApprovalCard) Build() {
	chatApprovalCard.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	_approval := core.NewBaseWidget(chatApprovalCard.ID() + ".approval")
	_approval.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	_approval.SetLayoutCrossAlign(core.AlignStart)
	_summary := NewLabel(chatApprovalCard.ID()+".summary", "")
	_summary.SetSelectable(true)
	_summary.Wrap = true
	_summary.SetStretch(1, 0)
	_approval.AddChild(_summary)
	_approve := NewButton(chatApprovalCard.ID()+".approve", "Approve")
	catalog.ApplyVariant(_approve, "Button", "Filled")
	_approve.SetSize(theme.ButtonSizeSmall)
	_approval.AddChild(_approve)
	_deny := NewButton(chatApprovalCard.ID()+".deny", "Deny")
	catalog.ApplyVariant(_deny, "Button", "Outlined")
	_deny.SetSize(theme.ButtonSizeSmall)
	_approval.AddChild(_deny)
	chatApprovalCard.AddChild(_approval)
	_accessory := core.NewBaseWidget(chatApprovalCard.ID() + ".accessory")
	_accessory.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(0)))
	_accessory.SetVisible(false)
	chatApprovalCard.AddChild(_accessory)
}
