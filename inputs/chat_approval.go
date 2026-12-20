package inputs

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

// ── tool-call approval ──────────────────────────────────────────────────────
//
// A service that wants to act (write a file, run a command) instead of just
// answer proposes through AwaitApproval: the widget appends a ChatRoleApproval
// row carrying the proposal summary with Approve / Deny buttons, and the
// service goroutine blocks until the human clicks or the context dies. The
// verdict renders inline on the row, so the transcript stays the single
// record of what ran and who allowed it.
//
// Threading mirrors the service queue: AwaitApproval is called OFF the UI
// goroutine (from Respond) and only enqueues widget work; button clicks and
// Clear resolve on the UI goroutine. First decision wins — a click racing a
// cancel resolves exactly once, and the loser renders nothing.

// ChatToolProposal is one actionable step a service wants approved: the
// tool name, a one-line human-readable summary, and optional detail (a
// diff, the command line) the host may surface. ID disambiguates
// concurrent proposals and must be unique among pending ones.
type ChatToolProposal struct {
	ID      string
	Name    string
	Summary string
	Detail  string
}

// headline renders the proposal as one line: name plus summary, never blank.
func (p ChatToolProposal) headline() string {
	h := strings.TrimSpace(p.Name)
	if s := strings.TrimSpace(p.Summary); s != "" {
		if h != "" {
			h += ": "
		}
		h += s
	}
	if h == "" {
		h = "Tool call"
	}
	return h
}

// approvalDecision is one source-fed approval click: which transcript entry
// was decided and which way. Published to SubscribeApprovalDecided
// subscribers; the row itself never decides — the host's source update is
// what flips it, so the transcript stays the single record.
type approvalDecision struct {
	messageID string
	allow     bool
}

// SubscribeApprovalDecided registers fn to be called with the message ID and
// verdict when a source-fed approval row's Approve / Deny button is clicked.
// AwaitApproval rows never publish here — they resolve through the approvals
// map, so hosts that still use AwaitApproval are unaffected. Returns an
// unsubscribe handle.
func (c *Chat) SubscribeApprovalDecided(fn func(messageID string, allow bool)) func() {
	return c.approvalDecided.Subscribe(func(d approvalDecision) { fn(d.messageID, d.allow) })
}

// onApprovalClicked routes one approval button press: a row still pending in
// the approvals map (an AwaitApproval proposal) resolves through
// decideApproval; any other row is source-fed and publishes to the
// approvalDecided subscribers. The source-fed row renders no verdict
// itself — the host's source update flips it.
func (c *Chat) onApprovalClicked(messageID string, allow bool) {
	c.approvalMu.Lock()
	for id, req := range c.approvals {
		if req.rowID == messageID {
			c.approvalMu.Unlock()
			c.decideApproval(id, allow)
			return
		}
	}
	c.approvalMu.Unlock()
	c.approvalDecided.Publish(approvalDecision{messageID: messageID, allow: allow})
}

// approvalDecisionOf reads a source-fed approval row's verdict from its
// Meta: empty means pending (buttons stay up); any other value is decided.
// Allow-like values (`allow`, `approve`, `approved`, `true`, `yes`,
// case-insensitive) render Approved, every other non-empty value Denied.
func approvalDecisionOf(meta map[string]string) string {
	return strings.TrimSpace(meta["decision"])
}

// approvalAllows reports whether a non-empty decision value counts as an
// approval. Empty is never an approval (it is pending, handled before this
// is consulted).
func approvalAllows(decision string) bool {
	switch strings.ToLower(strings.TrimSpace(decision)) {
	case "allow", "approve", "approved", "true", "yes", "y", "1":
		return true
	default:
		return false
	}
}

// approvalReq tracks one pending proposal: the verdict channel (buffered,
// so resolution never blocks the UI goroutine) and the row holding its
// buttons. resolve fires exactly once — clicks racing a cancel cannot
// double-decide.
type approvalReq struct {
	proposal ChatToolProposal
	rowID    string
	ch       chan bool
	once     sync.Once
}

func (r *approvalReq) resolve(ok bool) { r.once.Do(func() { r.ch <- ok }) }

// AwaitApproval appends the proposal as a ChatRoleApproval row and blocks
// until it is approved, denied, or the context ends (Stop, Clear, turn
// timeout — all resolve denied). Call off the UI goroutine; row creation
// and verdict rendering ride the Update-drained service queue. A context
// that dies before the row is created skips it and reports the context
// error; a Clear that lands first unregisters the proposal, so creation
// stands down instead of leaving a ghost row with dead buttons.
func (c *Chat) AwaitApproval(ctx context.Context, p ChatToolProposal) (bool, error) {
	if strings.TrimSpace(p.ID) == "" {
		return false, fmt.Errorf("proposal ID is required")
	}
	req := &approvalReq{proposal: p, ch: make(chan bool, 1)}
	c.approvalMu.Lock()
	if c.approvals == nil {
		c.approvals = map[string]*approvalReq{}
	}
	if _, dup := c.approvals[p.ID]; dup {
		c.approvalMu.Unlock()
		return false, fmt.Errorf("approval %q is already pending", p.ID)
	}
	c.approvals[p.ID] = req
	c.approvalMu.Unlock()

	// created reports whether the row went live. Every path signals —
	// a path that skips the row resolves the verdict first, so the
	// not-live branch below always finds it.
	created := make(chan bool, 1)
	c.enqueueService(func() {
		select {
		case <-ctx.Done():
			req.resolve(false)
			created <- false
			return
		default:
		}
		// Only the live registration earns a row (identity, not ID — a
		// new proposal reusing the ID still creates its row). Every
		// unregistration resolves, so standing down here never strands
		// the caller.
		c.approvalMu.Lock()
		alive := c.approvals[p.ID] == req
		c.approvalMu.Unlock()
		if !alive {
			req.resolve(false)
			created <- false
			return
		}
		idx := c.AppendMessage(ChatRoleApproval, p.headline())
		req.rowID = c.messages[idx].ID
		// Button wiring comes from the approval card (its buttons route
		// through onApprovalClicked, which finds this pending req by its
		// rowID) — no extra subscription here. The proposal's Detail is
		// mounted right after the row exists, and the transcript is
		// re-laid out so the row grows to the detail's height in this
		// pass, not one frame late.
		if p.Detail != "" {
			if card, ok := c.cards[idx].(*chatApprovalCard); ok {
				card.syncDetail(p.Detail)
				c.relayoutTranscript()
			}
		}
		created <- true
	})

	select {
	case live := <-created:
		if !live {
			// The row never went live: either the context died first
			// (report it) or a Clear unregistered us (its denial is on
			// the verdict channel — resolveAllApprovals always resolves).
			select {
			case <-ctx.Done():
				c.enqueueService(func() { c.cancelApprovalUI(p.ID) })
				return false, ctx.Err()
			default:
				return <-req.ch, nil
			}
		}
	case <-ctx.Done():
		c.enqueueService(func() { c.cancelApprovalUI(p.ID) })
		return false, ctx.Err()
	}
	select {
	case ok := <-req.ch:
		return ok, nil
	case <-ctx.Done():
		c.enqueueService(func() { c.cancelApprovalUI(p.ID) })
		return false, ctx.Err()
	}
}

// decideApproval records a button verdict: resolve first (thread-safe),
// then render the verdict inline on the next UI pass. Unknown or already
// decided IDs are ignored — a click landing after a cancel is a no-op,
// never a resurrection.
func (c *Chat) decideApproval(id string, approved bool) {
	c.approvalMu.Lock()
	req, ok := c.approvals[id]
	if ok {
		delete(c.approvals, id)
	}
	c.approvalMu.Unlock()
	if !ok {
		return
	}
	req.resolve(approved)
	verdict := "Denied: " + req.proposal.headline()
	if approved {
		verdict = "Approved: " + req.proposal.headline()
	}
	c.enqueueService(func() {
		if i := c.indexOfID(req.rowID); i >= 0 {
			if card, ok := c.cards[i].(*chatApprovalCard); ok {
				c.messages[i].Text = verdict
				if approved {
					card.hide()
				} else {
					card.setDecided(verdict)
				}
				c.relayoutTranscript()
			}
		}
	})
}

// cancelApprovalUI resolves a still-pending proposal denied after its
// context died (Stop, Clear raced by Update, turn timeout) and marks the
// row so a pending affordance never lingers. Absent IDs — decided clicks,
// cleared transcripts — are ignored.
func (c *Chat) cancelApprovalUI(id string) {
	c.approvalMu.Lock()
	req, ok := c.approvals[id]
	if ok {
		delete(c.approvals, id)
	}
	c.approvalMu.Unlock()
	if !ok {
		return
	}
	req.resolve(false)
	if i := c.indexOfID(req.rowID); i >= 0 {
		if card, ok := c.cards[i].(*chatApprovalCard); ok {
			verdict := "Denied (cancelled): " + req.proposal.headline()
			c.messages[i].Text = verdict
			card.setDecided(verdict)
			c.relayoutTranscript()
		}
	}
}

// resolveAllApprovals denies every pending proposal without touching rows —
// the transcript is being cleared, so there is nothing to render onto. The
// waiting service goroutines unblock on their verdict channels; their
// contexts are cancelled by the same Clear.
func (c *Chat) resolveAllApprovals() {
	c.approvalMu.Lock()
	reqs := c.approvals
	c.approvals = nil
	c.approvalMu.Unlock()
	for _, req := range reqs {
		req.resolve(false)
	}
}
