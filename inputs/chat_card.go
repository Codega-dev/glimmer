package inputs

import (
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// chatCard is one transcript row: the card a message kind renders as. Each
// kind is its own private widget that declares its tree in a
// chat_<kind>_card.glimmer.go Build(); Go keeps only what the data drives —
// which card a message gets (newChatCard) and syncing the message into it.
//
// **invariant:** sync re-renders the card from the message without
// reordering, inserting or removing transcript entries; setText is the
// streamed-text-only update and leaves Meta, Detail and verdicts alone.
type chatCard interface {
	core.Widget
	// attach hands the card the Chat it belongs to and the message it shows.
	attach(owner *Chat, msgID string)
	sync(m ChatMessage)
	setText(s string)
	setAccessory(w core.Widget)
	// subscribeFold registers fn for every fold or unfold of a collapsible
	// section the card holds, so the transcript can reflow the rows below it.
	// Cards without a collapsible section never call it.
	subscribeFold(fn func())
}

// newChatCard builds the card a message renders as and syncs the message
// into it.
//
// **invariant:** this switch is the only place a message role chooses card
// structure; everything a card does afterwards is declared in its glimmer
// file or driven by sync.
func newChatCard(owner *Chat, id string, m ChatMessage) chatCard {
	var card chatCard
	switch m.Role {
	case ChatRoleUser, ChatRoleAssistant:
		card = newChatMessageCard(id)
	case ChatRoleThinking:
		card = newChatThinkingCard(id)
	case ChatRoleTool:
		card = newChatToolCard(id)
	case ChatRoleApproval:
		card = newChatApprovalCard(id)
	default: // ChatRoleSystem
		card = newChatNoticeCard(id)
	}
	card.attach(owner, m.ID)
	card.sync(m)
	return card
}

// chatCardBase is what every card shares: the Chat it belongs to, the id of
// the message it shows, and the accessory slot declared as the card's last
// child (.accessory).
//
// **invariant:** the accessory slot is visible exactly while a visible host
// widget is mounted in it, so an empty slot takes neither space nor the gap
// above it. A host that toggles its widget's visibility calls
// RefreshRowAccessories, which lands here.
// **invariant:** the gap between a card's content and its accessory is the
// Space(1) its Build declares.
type chatCardBase struct {
	*core.BaseWidget

	// owner is the Chat the card belongs to (nil in isolated previews); it
	// supplies the row accessory and the bubble fills.
	owner *Chat
	msgID string
	// synced reports that a message has been rendered into the card; Preview
	// only fills a card that holds none.
	synced bool

	slot *core.BaseWidget
	// accessory is the host widget beneath the card's content, nil for none.
	accessory core.Widget
	// noAccessory keeps the slot hidden whatever the host supplies: a hidden
	// approval card shows no accessory either.
	noAccessory bool
}

// bindSlot resolves the declared accessory slot of self.
func (b *chatCardBase) bindSlot(self core.Widget) {
	b.slot = core.FindByID(self, self.Base().ID()+".accessory").Base()
}

func (b *chatCardBase) attach(owner *Chat, msgID string) {
	b.owner = owner
	b.msgID = msgID
}

// setAccessory mounts the host widget in the slot beneath the content, so it
// draws and takes input with the card. The same widget again keeps it.
func (b *chatCardBase) setAccessory(w core.Widget) {
	if b.accessory != w {
		if b.accessory != nil {
			b.slot.RemoveChild(b.accessory)
		}
		b.accessory = w
		if w != nil {
			b.slot.AddChild(w)
		}
	}
	b.slot.SetVisible(!b.noAccessory && w != nil && w.Base().IsVisible())
	b.Repaint()
}

// syncAccessory asks the Chat's provider about m and mounts the answer.
func (b *chatCardBase) syncAccessory(m ChatMessage) {
	b.msgID = m.ID
	b.synced = true
	b.setAccessory(b.owner.accessoryFor(m))
}

func (b *chatCardBase) subscribeFold(func()) {}

// toolChipLabel renders a tool row's chip: the first line of the summary,
// with the host-supplied `status` suffix when present (e.g. "ran tests
// (done)"). The suffix is what lets a streaming tool row report progress
// without opening its detail body.
func toolChipLabel(text string, meta map[string]string) string {
	head := firstLine(text)
	if status := strings.TrimSpace(meta["status"]); status != "" {
		if head == "" {
			return "(" + status + ")"
		}
		return head + " (" + status + ")"
	}
	return head
}

// bubbleMaxW is the widest a user bubble may grow within a row of width w.
// **invariant:** the cap applies to the user's own bubbles only; assistant
// and thinking rows take the full row width.
func bubbleMaxW(w int) int {
	pct := theme.Active().Tokens.ChatBubbleMaxWidthPct
	if pct <= 0 || pct > 100 {
		pct = 80
	}
	return w * pct / 100
}

// chatBubbleRow holds a message card's bubble and applies the one rule the
// declared layouts cannot express: the bubble hugs its text. A user bubble
// is capped at ChatBubbleMaxWidthPct of the row and sits at the right edge;
// an assistant bubble may take the whole row and sits at the left. It is
// the only hand-written Measure/Layout in the cards.
type chatBubbleRow struct {
	*core.BaseWidget
	// user selects the capped, right-aligned treatment.
	user bool
	// strip is the bubble's attachment strip (set by the message card's
	// wire); bubbleSize caps its chips at the bubble's inner width.
	strip *chatAttachmentStrip
}

func newChatBubbleRow(id string) *chatBubbleRow {
	r := &chatBubbleRow{BaseWidget: core.NewBaseWidget(id)}
	r.SetSelf(r)
	return r
}

// bubbleSize is the size the bubble takes in a row of width rowW, and the
// single source of truth for both Measure and Layout.
//
// **invariant:** the height is measured at the width the bubble is laid out
// at. A hugging bubble first measures at the offered width, then shrinks to
// the widest wrapped line; the view wraps to the width it is laid out at, so
// the height is re-measured at that final width. Trusting the first pass is
// the root cause of answers scrolling inside their bubble: the editor was
// laid out narrower than it was measured, re-wrapped taller than its bubble,
// and its scrollbar appeared.
func (r *chatBubbleRow) bubbleSize(rowW int) render.Size {
	bubble := r.Children()[0]
	maxW := rowW // assistant answers may take the whole row
	if r.user {
		maxW = bubbleMaxW(rowW)
	}
	if b, ok := bubble.(*Container); ok && r.strip != nil && maxW > 0 {
		pad := b.EffectivePadding()
		r.strip.fitChips(maxW - pad.Left - pad.Right)
	}
	w := min(bubble.Measure(render.Constraints{MaxW: maxW}).W, rowW)
	sz := bubble.Measure(render.Constraints{MaxW: w})
	// Lay out at w, not at the re-measured width: that one is again the
	// widest wrapped line and would drift narrower than the height was
	// measured for. w is the fixed point.
	sz.W = w
	return sz
}

func (r *chatBubbleRow) Measure(c render.Constraints) render.Size {
	w := c.MaxW
	sz := r.bubbleSize(w)
	if w <= 0 {
		w = sz.W
	}
	return r.ClampToHints(render.Size{W: w, H: sz.H}, c)
}

func (r *chatBubbleRow) Layout(rect render.Rect) {
	r.SetBounds(rect)
	sz := r.bubbleSize(rect.W)
	x := rect.X // assistant hugs the left edge, the user's own bubble the right
	if r.user {
		x = rect.X + rect.W - sz.W
	}
	// The bubble takes its measured height, never min(sz.H, rect.H): the
	// transcript allotted that height, and clamping would hide a transcript
	// bug as a silently clipped (scrolling) answer.
	r.Children()[0].Layout(render.Rect{X: x, Y: rect.Y, W: sz.W, H: sz.H})
}
