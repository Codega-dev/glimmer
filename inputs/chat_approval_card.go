package inputs

import (
	"strings"

	"github.com/ricochet2200/glimmer/core"
)

// chatApprovalCard is the card a ChatRoleApproval message renders as: the
// proposal summary with Approve / Deny buttons while pending, over the
// proposal's Detail when it carries one. The tree is declared in
// chat_approval_card.glimmer.go. The rule once decided: approval is silent
// (the whole card hides and takes no height; the tool chip that follows is
// the record) unless the row carries a Meta["outcome"] line, denial is
// recorded on the card as a "Denied:" verdict line with the buttons hidden,
// and errors belong to the tool row, not here. All fills come from the
// button and label defaults — theme tokens only, never literals.
//
// Two feeds drive it. AwaitApproval rows resolve through the Chat's
// approvals map; source-fed rows (a ChatRoleApproval message arriving
// through a bound source) publish clicks to SubscribeApprovalDecided
// subscribers and never decide locally — the host's source update, which
// sets Meta["decision"], is what flips the card, so the transcript stays the
// single record.
//
// **invariant:** a decided card offers no buttons: they are hidden, not
// removed, so the declared tree stays intact.
// **invariant:** a hidden (approved) card shows no accessory and takes no
// height, so the transcript adds no gap for it either.
// **invariant:** the Detail's message view is mounted the first time a
// non-empty Detail arrives, never in Build — each view holds an editor, and
// most approval rows never carry one.
// **invariant:** an approved card kept visible by Meta["outcome"] is the one
// decided card whose summary text still changes; its Detail is left as it is.
type chatApprovalCard struct {
	chatCardBase

	content    *core.BaseWidget
	summary    *Label
	approve    *Button
	deny       *Button
	detail     *core.BaseWidget
	detailView ChatMessageView
	decided    bool
	outcome    bool
}

func newChatApprovalCard(id string) *chatApprovalCard {
	c := &chatApprovalCard{chatCardBase: chatCardBase{BaseWidget: core.NewBaseWidget(id)}}
	c.SetSelf(c)
	c.Build()
	c.wire()
	return c
}

// wire resolves the declared parts and routes both buttons through the
// Chat's onApprovalClicked: pending AwaitApproval rows resolve, source-fed
// rows publish. A card with no Chat (a preview) has nothing to route to.
func (c *chatApprovalCard) wire() {
	c.bindSlot(c)
	c.content = core.FindByID(c, c.ID()+".approval").Base()
	c.summary = core.FindByID(c, c.ID()+".summary").(*Label)
	c.approve = core.FindByID(c, c.ID()+".approve").(*Button)
	c.deny = core.FindByID(c, c.ID()+".deny").(*Button)
	c.detail = core.FindByID(c, c.ID()+".detail").Base()
	c.approve.SubscribeClicked(func() { c.click(true) })
	c.deny.SubscribeClicked(func() { c.click(false) })
}

func (c *chatApprovalCard) click(allow bool) {
	if c.owner != nil {
		c.owner.onApprovalClicked(c.msgID, allow)
	}
}

// sync renders a source-fed card from its text and decision: empty decision
// keeps the pending buttons with the fresh summary; a set decision renders
// the verdict line. Decided cards keep their verdict — a verdict is history,
// not a live label — except an approved card kept visible by Meta["outcome"],
// whose label follows that text. AwaitApproval verdicts bypass the decision
// (they go through setDecided via decideApproval/cancelApprovalUI).
func (c *chatApprovalCard) sync(m ChatMessage) {
	c.syncDetail(m.Detail)
	c.syncDecision(m.Text, approvalDecisionOf(m.Meta), strings.TrimSpace(m.Meta["outcome"]))
	c.syncAccessory(m)
}

func (c *chatApprovalCard) syncDecision(text, decision, outcome string) {
	if c.decided {
		if c.outcome && outcome != "" {
			c.summary.SetText(outcome)
			c.Repaint()
		}
		return
	}
	if strings.TrimSpace(decision) == "" {
		c.summary.SetText(text)
		c.Repaint()
		return
	}
	if approvalAllows(decision) {
		if outcome == "" {
			c.hide()
			return
		}
		c.setOutcome(outcome)
		return
	}
	c.setDecided("Denied: " + strings.TrimSpace(text))
}

// syncDetail draws a pending row's Detail in the .detail host: the message
// view is mounted on the first non-empty Detail and re-sourced after, and an
// empty Detail hides the host again. A decided card keeps its Detail as it is:
// a denial hid it (setDecided), and an approved card kept visible by its
// outcome leaves it untouched, so a later sync never re-shows it.
func (c *chatApprovalCard) syncDetail(detail string) {
	if c.decided {
		return
	}
	if detail == "" {
		if c.detail.IsVisible() {
			c.detail.SetVisible(false)
		}
		return
	}
	if c.detailView == nil {
		c.detailView = newChatMessageView(c.ID()+".detail.view", detail)
		if v, ok := c.detailView.(ChatLinkView); ok {
			v.SubscribeLinkActivated(func(t core.LinkTarget) {
				if c.owner != nil {
					c.owner.linkActivated.Publish(chatLinkEvent{messageID: c.msgID, target: t})
				}
			})
		}
		c.detail.AddChild(c.detailView)
	} else {
		c.detailView.SetSource(detail)
	}
	c.detail.SetVisible(true)
}

// setText updates the pending summary. Decided cards keep their verdict.
func (c *chatApprovalCard) setText(s string) {
	if c.decided {
		return
	}
	c.summary.SetText(s)
	c.Repaint()
}

// setDecided renders the verdict and hides the buttons: a decided card
// offers no affordance to re-decide. The Detail host hides with them.
func (c *chatApprovalCard) setDecided(verdict string) {
	if c.decided {
		return
	}
	c.decided = true
	c.summary.SetText(verdict)
	c.approve.SetVisible(false)
	c.deny.SetVisible(false)
	if c.detail.IsVisible() {
		c.detail.SetVisible(false)
	}
	c.Repaint()
}

// setOutcome keeps an approved card visible with the host's outcome line: the
// buttons hide (no re-decide), the Detail stays as it is, and the summary
// becomes the outcome text. A later sync may replace that text; the card is
// still decided.
func (c *chatApprovalCard) setOutcome(outcome string) {
	if !c.decided {
		c.decided = true
		c.outcome = true
		c.approve.SetVisible(false)
		c.deny.SetVisible(false)
	}
	c.summary.SetText(outcome)
	c.Repaint()
}

// hide collapses an approved card: the content and the accessory slot hide
// with the card, so it measures zero high. Hiding is presentation only — the
// Chat keeps the verdict string in its message, so the transcript data stays
// the record.
func (c *chatApprovalCard) hide() {
	if c.decided {
		return
	}
	c.decided = true
	c.summary.SetVisible(false)
	c.approve.SetVisible(false)
	c.deny.SetVisible(false)
	c.content.SetVisible(false)
	c.noAccessory = true
	c.slot.SetVisible(false)
	c.SetVisible(false)
	c.Repaint()
}

// Preview fills an empty card with a pending proposal. Idempotent; never
// runs in the live app.
func (c *chatApprovalCard) Preview() {
	if c.synced {
		return
	}
	c.sync(ChatMessage{Role: ChatRoleApproval, Text: "file_edit: patch button.go"})
}
