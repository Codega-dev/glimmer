package inputs

import (
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

// AppendMessage adds a message to the transcript and returns its index.
// The index is stable for the life of the transcript in static mode (until
// Clear); in Source mode positions may shift and the returned ID in
// Messages() is the durable handle. Attachments are optional and render as
// chips above the message body.
func (c *Chat) AppendMessage(role ChatRole, markdown string, attachments ...ChatAttachment) int {
	c.rowSeq++
	return c.insertMessage(len(c.messages), ChatMessage{
		ID:          c.ID() + ".msg." + strconv.Itoa(c.rowSeq),
		Role:        role,
		Text:        markdown,
		Attachments: attachments,
	})
}

// insertMessage installs msg at index (clamped to [0, len]) and returns the
// index it landed at. Both the imperative path and source-driven inserts
// funnel through here so rows and Messages stay in step.
func (c *Chat) insertMessage(index int, msg ChatMessage) int {
	if index < 0 {
		index = 0
	}
	if index > len(c.messages) {
		index = len(c.messages)
	}
	if msg.ID == "" {
		c.rowSeq++
		msg.ID = c.ID() + ".msg." + strconv.Itoa(c.rowSeq)
	}
	msg.Meta = cloneChatMeta(msg.Meta)
	c.messages = append(c.messages, ChatMessage{})
	copy(c.messages[index+1:], c.messages[index:])
	c.messages[index] = msg
	c.rowSeq++
	c.insertCard(index, newChatCard(c, c.ID()+".row."+strconv.Itoa(c.rowSeq), msg))
	return index
}

// insertCard installs card at index (clamped to [0, len]) as a child of the
// transcript container, in step with Chat.messages. The container lays the
// cards out and keeps the view on the newest one (follow-end); a card with a
// collapsible section reflows the cards below it when it folds, because the
// container does not re-lay itself when a child's size changes.
func (c *Chat) insertCard(index int, card chatCard) {
	index = min(max(index, 0), len(c.cards))
	c.cards = append(c.cards, nil)
	copy(c.cards[index+1:], c.cards[index:])
	c.cards[index] = card
	c.transcript.InsertChild(card, index)
	card.subscribeFold(c.relayoutTranscript)
	c.relayoutTranscript()
}

// clearCards unmounts every card with RemoveChild (never ClearChildren) so
// each releases what its message view holds (e.g. an editor's worker), then
// returns the view to the end with follow-end engaged.
func (c *Chat) clearCards() {
	for _, card := range c.cards {
		c.transcript.RemoveChild(card)
	}
	c.cards = nil
	c.transcript.SetFollowEnd(true)
	c.relayoutTranscript()
}

// relayoutTranscript re-lays the transcript at its current bounds (a no-op
// before the first layout pass) so a card whose size changed moves the cards
// below it, and a view riding the end snaps to the new end, in the same pass
// rather than one frame late.
func (c *Chat) relayoutTranscript() {
	if b := c.transcript.Bounds(); b.W > 0 && b.H > 0 {
		c.transcript.Layout(b)
	}
	c.transcript.Repaint()
}

// indexOfID returns the position of the message with id, or -1.
func (c *Chat) indexOfID(id string) int {
	for i, m := range c.messages {
		if m.ID == id {
			return i
		}
	}
	return -1
}

// fillSlot resolves which of the bubble style slots a role paints with —
// nil derives from tokens (no override installed).
func (c *Chat) fillSlot(role ChatRole) *theme.ColorValue {
	if role == ChatRoleAssistant {
		return &c.FillIncoming
	}
	if role == ChatRoleUser {
		return &c.FillOutgoing
	}
	return nil
}

// cloneChatMeta copies a message meta map so later caller mutations never
// leak into the transcript (and vice versa). nil stays nil.
func cloneChatMeta(m map[string]string) map[string]string {
	if m == nil {
		return nil
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// SetMessageText replaces the text of the message at index. Streaming
// consumers call this with the accumulated text per token batch; the
// update is a single view refresh, cheap enough for that cadence.
// Detail and Meta are preserved — use SetMessage to replace those.
// Out-of-range indices are ignored.
func (c *Chat) SetMessageText(index int, markdown string) {
	if index < 0 || index >= len(c.messages) {
		return
	}
	c.messages[index].Text = markdown
	c.cards[index].sync(c.messages[index])
	c.relayoutTranscript()
}

// SetMessage replaces the text, detail and meta of the message at index
// together — what a source-driven ChangeUpdate of a tool row needs, where
// the output, status and proposal arrive as one item. The row re-renders
// from the replacement (chip label, detail body, approval verdict) without
// reordering, inserting or removing entries. ID and Role are preserved;
// Attachments are preserved. Out-of-range indices are ignored.
func (c *Chat) SetMessage(index int, m ChatMessage) {
	if index < 0 || index >= len(c.messages) {
		return
	}
	cur := &c.messages[index]
	cur.Text = m.Text
	cur.Detail = m.Detail
	cur.Meta = cloneChatMeta(m.Meta)
	c.cards[index].sync(*cur)
	c.relayoutTranscript()
}

// Messages returns a copy of the transcript entries. Meta maps are cloned
// so callers cannot mutate the transcript through the snapshot.
func (c *Chat) Messages() []ChatMessage {
	out := append([]ChatMessage(nil), c.messages...)
	for i := range out {
		out[i].Meta = cloneChatMeta(out[i].Meta)
	}
	return out
}

// Clear empties the transcript. Message rows are unmounted (their views
// release any resources); the next AppendMessage starts again at index 0.
// An in-flight service turn is cancelled with it — its rows are gone, so
// late chunks have nothing valid to address — and busy clears. Pending
// tool approvals resolve denied (their rows are gone too) and retry
// history resets.
func (c *Chat) Clear() {
	c.hideCompleters()
	if c.turn != nil {
		c.turn.cancel()
		c.turn = nil
	}
	// Unconditional: a Stop stranded between its synchronous detach and
	// its Update-drained closer leaves busy true with no turn — Clear is
	// the reset for that window too (SetBusy is a no-op when already
	// false, and the stranded closer stands down on the shrink).
	c.SetBusy(false)
	c.resolveAllApprovals()
	c.messages = nil
	c.clearCards()
	c.sent = nil
	c.sentIdx = -1
	c.lastSub = nil
	c.refreshTrailing()
}

// hideCompleters closes the slash popup and every added one.
func (c *Chat) hideCompleters() {
	c.completer.Hide()
	for _, added := range c.completers {
		added.Hide()
	}
}

// SetBusy toggles the busy state: while busy submissions are ignored and the
// composer's trailing slot swaps Send for Stop when something can stop the
// turn (a Stop subscriber or an in-flight service turn), or for an
// indeterminate spinner when nothing can. The hidden controls are hidden,
// not disabled — never a dead control (see refreshTrailing).
func (c *Chat) SetBusy(busy bool) {
	if c.busy == busy {
		return
	}
	c.busy = busy
	c.refreshTrailing()
	c.refreshCompactVisibility()
}

// refreshCompactVisibility shows the composer's Compact button exactly
// while it does something: idle with at least one compact subscriber.
// While busy the turn owns the transcript, so the button hides for the
// turn's duration and returns after — never a dead control.
func (c *Chat) refreshCompactVisibility() {
	if c.compactBtn == nil {
		return
	}
	want := !c.busy && c.compactSubs > 0
	if c.compactBtn.Base().IsVisible() == want {
		return
	}
	c.compactBtn.SetVisible(want)
	if b := c.Bounds(); b.W > 0 && b.H > 0 {
		c.Layout(b)
	}
	c.composerBox.Repaint()
}

// Busy reports whether the chat is in the busy state.
func (c *Chat) Busy() bool { return c.busy }

// SubscribeSend registers fn to be called with the trimmed input text and
// any staged attachments when the user submits (send button, or Enter in
// the input; Shift+Enter inserts a newline instead). The input and the
// attachment strip both clear on send. Returns an unsubscribe handle.
func (c *Chat) SubscribeSend(fn func(sub ChatSubmission)) func() {
	return c.send.Subscribe(fn)
}

// SubscribeKeyDown registers fn to be called with each key event the
// composer input receives, before the input's own handling runs. Observers
// share the event pointer, so setting Handled there still diverts the
// input. Returns an unsubscribe handle.
func (c *Chat) SubscribeKeyDown(fn func(ev *core.KeyEvent)) func() {
	return c.keyDown.Subscribe(fn)
}

// effFillIncoming reports the assistant bubble slot's effective authored
// value: the override when set, else the derived token recovered where one
// matches — what the catalog Get closures report so the host shows a
// concrete token-bound value even while the field is unset.
func (c *Chat) effFillIncoming() theme.ColorValue {
	if !c.FillIncoming.IsZero() {
		return c.FillIncoming
	}
	return theme.ColorValueForColor(chatBubbleFill(theme.Active().Tokens, c.variant, true))
}

// effFillOutgoing reports the user bubble slot's effective authored value,
// mirroring effFillIncoming for the outgoing side.
func (c *Chat) effFillOutgoing() theme.ColorValue {
	if !c.FillOutgoing.IsZero() {
		return c.FillOutgoing
	}
	return theme.ColorValueForColor(chatBubbleFill(theme.Active().Tokens, c.variant, false))
}

// Placeholder returns the composer input's placeholder text.
func (c *Chat) Placeholder() string { return c.input.Placeholder() }

// SetPlaceholder sets the composer input's placeholder text.
func (c *Chat) SetPlaceholder(s string) { c.input.SetPlaceholder(s) }

// sentHistoryCap bounds the Up/Down recall stack; older sends fall off so
// a long session cannot grow the composer without bound.
const sentHistoryCap = 50

// recallHistory implements Up/Down sent-recall on the composer input: Up on
// an empty composer (or while navigating) steps to the previous send,
// newest first; Down steps back toward the present, clearing past the
// newest. A draft in progress keeps caret behavior, Shift always keeps
// caret behavior, and any manual edit since the recall landed exits
// navigation. Reports whether the key was consumed (the input's own
// handling must not also run — it would move the caret after the recall).
func (c *Chat) recallHistory(ev *core.KeyEvent) bool {
	if ev.Modifiers != 0 || len(c.sent) == 0 {
		return false
	}
	input := c.input
	navigating := c.sentIdx >= 0 && c.sentIdx < len(c.sent)
	if navigating && strings.TrimSpace(input.Text()) != strings.TrimSpace(c.sent[c.sentIdx]) {
		c.sentIdx = -1
		navigating = false
	}
	switch ev.Key {
	case core.KeyArrowUp:
		if !navigating && strings.TrimSpace(input.Text()) != "" {
			return false
		}
		if c.sentIdx < 0 {
			c.sentIdx = len(c.sent) - 1
		} else if c.sentIdx > 0 {
			c.sentIdx--
		}
	case core.KeyArrowDown:
		if !navigating {
			return false
		}
		c.sentIdx++
		if c.sentIdx >= len(c.sent) {
			c.sentIdx = -1
			input.SetText("")
			ev.Handled = true
			return true
		}
	default:
		return false
	}
	text := c.sent[c.sentIdx]
	input.SetText(text)
	n := len([]rune(text))
	input.SetSelection(n, n)
	ev.Handled = true
	return true
}

// trySend routes the composer text and its staged attachments to exactly
// one backend: a locally handled action when the trimmed text names an
// available action, else the explicit service when bound, else a Send
// publication. No-ops while busy, or when there is nothing to send
// at all — a pasted image with no words is still a message, so attachments
// alone submit. Service mode echoes the user turn itself before running;
// Send-publish mode clears the input and leaves the echo to the subscriber
// so it sees a consistent composer. A locally handled line echoes itself,
// never sets the busy state, and never calls the service.
func (c *Chat) trySend() {
	if c.busy {
		return
	}
	text := strings.TrimSpace(c.input.Text())
	atts := c.Attachments()
	if text == "" && len(atts) == 0 {
		return
	}
	if text != "" && c.isLocalChatAction(text) {
		// Local action path: record for Up/Down recall like any text
		// send, clear the composer, then echo and run without touching
		// the service, Send, busy, or retry history.
		c.sent = append(c.sent, text)
		if len(c.sent) > sentHistoryCap {
			c.sent = append([]string(nil), c.sent[len(c.sent)-sentHistoryCap:]...)
		}
		c.sentIdx = -1
		c.hideCompleters()
		c.input.SetText("")
		c.ClearAttachments()
		c.runChatActionLocally(text, atts)
		return
	}
	if c.resolveService() == nil && !c.send.HasSubscribers() {
		// Not connected: no service and no Send subscriber. Keep the typed
		// text and staged attachments, record nothing for Up/Down recall,
		// and say so once — a second press while the notice is already the
		// last message adds nothing.
		if len(c.messages) == 0 || c.messages[len(c.messages)-1].Role != ChatRoleSystem ||
			c.messages[len(c.messages)-1].Text != "No AI is connected." {
			c.AppendMessage(ChatRoleSystem, "No AI is connected.")
		}
		return
	}
	// Record the send for Up/Down recall and exit any navigation: the
	// composer is empty again either way. Attachments-only sends record
	// nothing recallable.
	if text != "" {
		c.sent = append(c.sent, text)
		if len(c.sent) > sentHistoryCap {
			c.sent = append([]string(nil), c.sent[len(c.sent)-sentHistoryCap:]...)
		}
	}
	c.sentIdx = -1
	c.hideCompleters()
	c.input.SetText("")
	c.ClearAttachments()
	sub := ChatSubmission{Text: text, Attachments: atts, Context: c.snapshotContext()}
	// Retain for RetryLast before routing: both paths consume sub, and a
	// retry replays exactly this (echo included — a retried service turn
	// restarts the turn, it does not resume it).
	cp := sub
	c.lastSub = &cp
	if svc := c.resolveService(); svc != nil {
		c.runService(svc, sub)
		return
	}
	c.send.Publish(sub)
}
