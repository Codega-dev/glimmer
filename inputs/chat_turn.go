package inputs

// ── turn controls ───────────────────────────────────────────────────────────
//
// Stop and RetryLast close the two gaps every agent harness needs: ending a
// runaway turn without losing the transcript, and replaying the last
// submission after a failure. Both are safe no-ops when they apply to
// nothing (never phantom lines, never a send from an empty history).

// SubscribeStop registers fn to be called when the user presses the
// composer's Stop button. The button takes Send's place only while busy
// and only when a stop handler exists — at least one Stop
// subscriber or an in-flight service turn — so it is never a dead control.
// Hosts without a service (source-driven transcripts) subscribe and drive
// cancellation themselves (e.g. a server Stop call); serviced chats may
// rely on the built-in turn cancel alone. Returns an unsubscribe handle;
// unsubscribing the last subscriber while busy hides the button again and,
// with no service turn in flight, the spinner takes the slot.
func (c *Chat) SubscribeStop(fn func()) func() {
	c.stopSubs++
	unsub := c.stop.Subscribe(func(struct{}) { fn() })
	c.refreshTrailing()
	return func() {
		unsub()
		c.stopSubs--
		c.refreshTrailing()
	}
}

// SubscribeCompactRequest registers fn to be called when the user presses
// the composer's Compact button. The button appears trailing the input
// only while idle and only when a compact handler exists — at least one
// subscriber — so it is never a dead control. Returns an unsubscribe
// handle; unsubscribing the last subscriber hides the button again.
func (c *Chat) SubscribeCompactRequest(fn func()) func() {
	c.compactSubs++
	unsub := c.compact.Subscribe(func(struct{}) { fn() })
	c.refreshCompactVisibility()
	return func() {
		unsub()
		c.compactSubs--
		c.refreshCompactVisibility()
	}
}

// RequestCompact publishes a compact press to the compact subscribers.
// No subscribers: no-op beyond the publish reaching nobody.
func (c *Chat) RequestCompact() {
	c.compact.Publish(struct{}{})
}

// Stop cancels the in-flight service turn and keeps the transcript: the
// user echo and any streamed rows stay, exactly one system line records
// the stop, and busy clears. It also publishes to the stop subscribers so
// source-driven hosts (no service turn of their own) can cancel through
// the same call the Stop button makes. A late Respond return lands on a
// detached turn and is ignored (the stale-turn invariant in
// finishServiceTurn), so Stop neither double-records nor re-clears. A turn
// started after the Stop owns busy now — the enqueued closer stands down
// instead of clearing a turn it never stopped. No turn and no subscribers:
// no-op beyond the publish reaching nobody.
func (c *Chat) Stop() {
	c.stop.Publish(struct{}{})
	t := c.turn
	if t == nil {
		c.refreshTrailing()
		return
	}
	c.turn = nil
	t.cancel()
	// The turn is gone but busy clears later (the closer): refresh now so
	// a serviced chat with no stop subscribers hides the button at once
	// instead of offering a stop that reaches nobody.
	c.refreshTrailing()
	// n names the transcript length: a Clear before the next Update
	// shrinks it, and the closer stands down instead of writing a
	// "Stopped." line onto a fresh session (Clear always clears busy
	// itself, so nothing sticks).
	n := len(c.messages)
	c.enqueueService(func() {
		if c.turn != nil || len(c.messages) < n {
			return
		}
		c.AppendMessage(ChatRoleSystem, "Stopped.")
		c.SetBusy(false)
	})
}

// RetryLast replays the most recent submission through the backend path it
// would take if typed again: the bound service (which re-echoes the user
// turn — a retry restarts the turn, it never resumes one) or, unbound, a
// Send republication the host handles like a fresh send. No-ops while busy
// (the turn it would duplicate is still running) and with no history —
// Clear resets the history, so a fresh session has nothing to retry.
func (c *Chat) RetryLast() {
	if c.busy || c.lastSub == nil {
		return
	}
	sub := *c.lastSub
	if svc := c.resolveService(); svc != nil {
		c.runService(svc, sub)
		return
	}
	c.send.Publish(sub)
}
