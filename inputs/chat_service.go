package inputs

import (
	"context"
	"errors"
	"github.com/ricochet2200/glimmer/clock"
	"sync/atomic"
	"time"
)

// serviceTurnTimeout is the idle cap on a service turn, mirroring the
// session timeout the server-side agent loops use: the turn's context is
// cancelled when no chunk has arrived for this long. The clock does not
// run while an approval requested through AwaitApproval is waiting for the
// person. Clearing the transcript cancels the turn early. It is a var so
// tests can shrink the wait.
var serviceTurnTimeout = 5 * time.Minute

// serviceIdlePollInterval paces the watchdog that enforces the idle cap.
// It scales down for short test timeouts (see watchServiceIdle).
var serviceIdlePollInterval = 100 * time.Millisecond

// ChatRequest is one outbound turn handed to a ChatService: the user's
// trimmed text, any staged attachments, and the composer's option snapshot
// (the dropdown values at send time — empty when the chat has no
// dropdowns), so a loop running in the client sees what the composer saw.
type ChatRequest struct {
	Text        string
	Attachments []ChatAttachment
	Context     ChatContext
}

// ChatChunk is one incremental service result. Text and Thinking carry the
// ACCUMULATED answer and reasoning so far (growing prefixes, the same
// shape SetMessageText takes), so a service that only ever sinks once
// behaves identically to one that streams per token.
//
// A service whose loop also calls tools sinks Rows instead: the whole turn
// so far, in order — assistant text, thinking, tool and system rows, each
// with a stable ID the service chose. A chunk carrying Rows ignores Text
// and Thinking; a chunk without Rows follows the legacy text path, so a
// service that sinks only Text and Thinking behaves exactly as before.
type ChatChunk struct {
	Text     string
	Thinking string
	Rows     []ChatMessage
}

// ChatService fulfills one chat turn. Respond answers req, sinking
// accumulated chunks as generation proceeds; its return value ends the
// turn (nil = answered, non-nil = failed). Sink may be called from any
// goroutine — the Chat marshals every chunk to the UI goroutine before
// touching the transcript.
//
// A service that has nothing incremental to report sinks once with the
// full answer and returns nil; the widget cannot tell it apart from a
// token streamer.
//
// **invariant:** chunks carry accumulated prefixes, never deltas —
// sinking the same full text twice is a repaint, not a duplication.
// **invariant:** Respond's return ends the turn exactly once: nil clears
// the busy state, non-nil clears it and records a system line. Calls made
// after return (a late goroutine still holding sink) are ignored.
// **invariant:** the context is cancelled on stop, on Clear, and when no
// chunk arrives for the idle cap — services that watch it and return
// context.Canceled end the turn silently (no failure line).
type ChatService interface {
	Respond(ctx context.Context, req ChatRequest, sink func(ChatChunk)) error
}

// SetService binds an explicit backend — a local function, an agent loop.
// Pass nil to detach back to Send-publish routing.
func (c *Chat) SetService(s ChatService) {
	c.service = s
}

// Service returns the explicitly bound backend, or nil.
func (c *Chat) Service() ChatService { return c.service }

// resolveService picks the backend for a submission: the explicit service
// when bound, else nil (plain Send-publish mode).
func (c *Chat) resolveService() ChatService {
	if c.service != nil {
		return c.service
	}
	return nil
}

// serviceTurn tracks one in-flight service turn: the row IDs its chunks
// address (IDs, not indices, so source-driven inserts can't desync them),
// the context Clear cancels, and the last chunk arrival the idle watchdog
// watches (touch on every sink, so sinking the same chunk twice still
// counts as activity).
type serviceTurn struct {
	ctx        context.Context
	cancel     context.CancelFunc
	thinkingID string
	answerID   string
	lastChunk  atomic.Int64 // UnixNano of the last sink (or turn start)
}

// touch records chunk activity now. Safe for the service goroutine: the
// sink wrapper calls it off the UI goroutine.
func (t *serviceTurn) touch() { t.lastChunk.Store(clock.Now().UnixNano()) }

// idleSince reports how long the turn has gone without a chunk.
func (t *serviceTurn) idleSince() time.Duration {
	return clock.Now().Sub(time.Unix(0, t.lastChunk.Load()))
}

// runService drives one submission through svc: it echoes the user turn
// itself (unlike Send-publish mode, where the subscriber owns the echo),
// opens thinking/answer rows as chunks arrive, and clears the busy state
// when Respond returns. Chunks arrive on the service's goroutine and land
// on the transcript through the Update-drained queue.
func (c *Chat) runService(svc ChatService, sub ChatSubmission) {
	ctx, cancel := context.WithCancel(context.Background())
	t := &serviceTurn{ctx: ctx, cancel: cancel}
	t.touch()
	c.turn = t
	c.AppendMessage(ChatRoleUser, sub.Text, sub.Attachments...)
	c.SetBusy(true)
	go c.watchServiceIdle(t, serviceTurnTimeout)
	go func() {
		err := svc.Respond(ctx, ChatRequest{Text: sub.Text, Attachments: sub.Attachments, Context: sub.Context.Clone()}, func(ch ChatChunk) {
			t.touch()
			c.enqueueService(func() { c.applyServiceChunk(t, ch) })
		})
		c.enqueueService(func() { c.finishServiceTurn(t, err) })
	}()
}

// watchServiceIdle enforces the idle cap: when no chunk has arrived for
// timeout the turn's context is cancelled, ending the turn the
// same way a stop does (Respond's return closes it out on the UI
// goroutine). The idle clock does not run while an approval requested
// through AwaitApproval is waiting for the person — each poll with a
// pending approval counts as activity. The watchdog exits on the turn's
// own Done (finished, stopped, or cleared turns need nothing) and touches
// nothing on the transcript itself, so it never races the UI goroutine's
// ownership of c.turn.
func (c *Chat) watchServiceIdle(t *serviceTurn, timeout time.Duration) {
	poll := serviceIdlePollInterval
	if poll <= 0 || poll*2 > timeout {
		poll = timeout / 2
	}
	if poll < 5*time.Millisecond {
		poll = 5 * time.Millisecond
	}
	ticker := time.NewTicker(poll)
	defer ticker.Stop()
	for {
		select {
		case <-t.ctx.Done():
			return
		case <-ticker.C:
			if t.ctx.Err() != nil {
				return
			}
			if c.hasPendingApprovals() {
				t.touch()
				continue
			}
			if t.idleSince() >= timeout {
				t.cancel()
				return
			}
		}
	}
}

// hasPendingApprovals reports whether an AwaitApproval proposal is waiting
// for the person. Source-fed approval rows never enter the approvals map,
// so they correctly do not pause the clock.
func (c *Chat) hasPendingApprovals() bool {
	c.approvalMu.Lock()
	defer c.approvalMu.Unlock()
	return len(c.approvals) > 0
}

// applyServiceChunk renders one accumulated chunk into its rows, opening
// them on first use. A chunk carrying Rows syncs the turn's rows (see
// applyServiceRows) and ignores Text and Thinking; any other chunk follows
// the legacy text path. Stale turns (cleared mid-flight) are ignored.
func (c *Chat) applyServiceChunk(t *serviceTurn, ch ChatChunk) {
	if t != c.turn {
		return
	}
	if ch.Rows != nil {
		c.applyServiceRows(ch.Rows)
		return
	}
	if ch.Thinking != "" {
		if t.thinkingID == "" {
			// Index first: in c.Messages()[c.AppendMessage(...)] the
			// snapshot would evaluate before the append lands.
			idx := c.AppendMessage(ChatRoleThinking, ch.Thinking)
			t.thinkingID = c.Messages()[idx].ID
		} else if i := c.indexOfID(t.thinkingID); i >= 0 {
			c.SetMessageText(i, ch.Thinking)
		}
	}
	if ch.Text != "" {
		if t.answerID == "" {
			idx := c.AppendMessage(ChatRoleAssistant, ch.Text)
			t.answerID = c.Messages()[idx].ID
		} else if i := c.indexOfID(t.answerID); i >= 0 {
			c.SetMessageText(i, ch.Text)
		}
	}
}

// applyServiceRows keeps the turn's transcript rows in step with the
// service's accumulated Rows: a row with a new ID is appended after the
// turn's previous rows, a known ID is updated in place (Text, Detail,
// Meta — ID and Role are preserved, so the row keeps its card), and a row
// the service no longer lists is left as it is. Order within the turn
// follows Rows. Chunks carry accumulated state, so sinking the same chunk
// twice changes nothing: known IDs only repaint with identical content.
func (c *Chat) applyServiceRows(rows []ChatMessage) {
	for _, r := range rows {
		if r.ID == "" {
			c.insertMessage(len(c.messages), r)
			continue
		}
		if i := c.indexOfID(r.ID); i >= 0 {
			cur := &c.messages[i]
			cur.Text = r.Text
			cur.Detail = r.Detail
			cur.Meta = cloneChatMeta(r.Meta)
			c.cards[i].sync(*cur)
		} else {
			c.insertMessage(len(c.messages), r)
		}
	}
	c.orderServiceRows(rows)
	c.relayoutTranscript()
}

// orderServiceRows reorders the listed rows to match Rows order, leaving
// unlisted rows (and their content) alone. Already-ordered turns are a
// no-op, which is what makes a repeated chunk change nothing.
func (c *Chat) orderServiceRows(rows []ChatMessage) {
	anchor := -1
	for _, r := range rows {
		if r.ID == "" {
			continue
		}
		if i := c.indexOfID(r.ID); i >= 0 {
			anchor = i
			break
		}
	}
	if anchor < 0 {
		return
	}
	for _, r := range rows {
		if r.ID == "" {
			continue
		}
		i := c.indexOfID(r.ID)
		if i < 0 {
			continue
		}
		if i != anchor {
			c.moveMessage(i, anchor)
		}
		anchor++
	}
}

// moveMessage moves the transcript entry at from to index to, carrying its
// card (and the transcript container's child) with it so messages, cards
// and laid-out children stay in step.
func (c *Chat) moveMessage(from, to int) {
	if from == to || from < 0 || from >= len(c.messages) {
		return
	}
	msg := c.messages[from]
	card := c.cards[from]
	c.messages = append(c.messages[:from], c.messages[from+1:]...)
	c.cards = append(c.cards[:from], c.cards[from+1:]...)
	c.transcript.DetachChild(card)
	if to < 0 {
		to = 0
	}
	if to > len(c.messages) {
		to = len(c.messages)
	}
	c.messages = append(c.messages, ChatMessage{})
	copy(c.messages[to+1:], c.messages[to:])
	c.messages[to] = msg
	c.cards = append(c.cards, nil)
	copy(c.cards[to+1:], c.cards[to:])
	c.cards[to] = card
	c.transcript.InsertChild(card, to)
}

// finishServiceTurn ends a turn: a failure records one system line (the
// transcript stays the single record — hosts with banners wrap the
// service when they want richer surfacing), then the busy state clears.
// A service that returns context.Canceled after a stop ends the turn
// without the "Request failed" line — the "Stopped." line Stop recorded is
// the record. Stale turns are ignored.
func (c *Chat) finishServiceTurn(t *serviceTurn, err error) {
	if t != c.turn {
		return
	}
	c.turn = nil
	t.cancel()
	if err != nil && !errors.Is(err, context.Canceled) {
		c.AppendMessage(ChatRoleSystem, "Request failed: "+err.Error())
	}
	c.SetBusy(false)
}

// enqueueService queues background service work for the UI goroutine.
// Chat.Update drains the queue every frame; a service callback never
// touches the transcript directly.
func (c *Chat) enqueueService(fn func()) {
	c.serviceMu.Lock()
	c.serviceQ = append(c.serviceQ, fn)
	c.serviceMu.Unlock()
}

// drainService runs every queued service callback. Called from Update on
// the UI goroutine.
func (c *Chat) drainService() {
	c.serviceMu.Lock()
	q := c.serviceQ
	c.serviceQ = nil
	c.serviceMu.Unlock()
	for _, fn := range q {
		fn()
	}
}
