package inputs

import (
	"testing"
	"time"
)

func TestChat_StopKeepsTranscriptAndClearsBusy(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	svc := newFakeService(nil)
	svc.release = make(chan struct{})
	c.SetService(svc)

	sendText(t, c, "run long task")
	pumpUntil(t, c, func() bool { return c.Busy() && len(c.Messages()) == 1 })

	c.Stop()
	pumpUntil(t, c, func() bool { return !c.Busy() })

	msgs := c.Messages()
	if len(msgs) != 2 {
		t.Fatalf("messages after Stop = %d, want user echo + Stopped line", len(msgs))
	}
	if msgs[0].Role != ChatRoleUser || msgs[0].Text != "run long task" {
		t.Errorf("echo lost: %+v", msgs[0])
	}
	if msgs[1].Role != ChatRoleSystem || msgs[1].Text != "Stopped." {
		t.Errorf("stop line = %+v, want one Stopped. system line", msgs[1])
	}

	// The late Respond return lands on a detached turn: nothing further.
	close(svc.release)
	time.Sleep(50 * time.Millisecond)
	for range 3 {
		c.Update()
	}
	if msgs := c.Messages(); len(msgs) != 2 {
		t.Errorf("late turn recorded %d messages, want still 2", len(msgs))
	}
	if c.Busy() {
		t.Error("busy after stale finish, want false")
	}
}

func TestChat_StopWithoutTurnIsNoop(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.Stop()
	if len(c.Messages()) != 0 {
		t.Errorf("Stop with no turn recorded %d messages, want 0", len(c.Messages()))
	}
	if c.Busy() {
		t.Error("Stop with no turn set busy")
	}
}

func TestChat_RetryLastRepublishesSend(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	var got []ChatSubmission
	c.SubscribeSend(func(sub ChatSubmission) { got = append(got, sub) })

	c.input.SetText("hello")
	pressEnter(t, c.input, 0)
	c.RetryLast()

	if len(got) != 2 || got[0].Text != "hello" || got[1].Text != "hello" {
		t.Fatalf("sends = %#v, want two %q replays", got, "hello")
	}
}

func TestChat_RetryLastWithoutHistoryIsNoop(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	var n int
	c.SubscribeSend(func(ChatSubmission) { n++ })
	c.RetryLast()
	if n != 0 {
		t.Errorf("history-less retry published %d sends, want 0", n)
	}
}

func TestChat_RetryLastBusyIsNoop(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	svc := newFakeService(nil)
	svc.release = make(chan struct{})
	c.SetService(svc)

	sendText(t, c, "first")
	pumpUntil(t, c, func() bool { return c.Busy() && svc.calls.Load() == 1 })
	c.RetryLast()
	if n := svc.calls.Load(); n != 1 {
		t.Fatalf("busy retry started a turn: calls = %d, want 1", n)
	}
	close(svc.release)
	pumpUntil(t, c, func() bool { return !c.Busy() })

	// After the turn ends the same submission replays as a new turn.
	c.RetryLast()
	pumpUntil(t, c, func() bool { return svc.calls.Load() == 2 && !c.Busy() })
	if len(svc.reqs) != 2 || svc.reqs[1].Text != "first" {
		t.Errorf("retry reqs = %+v, want two %q turns", svc.reqs, "first")
	}
}

func TestChat_ClearResetsRetryHistory(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	var n int
	c.SubscribeSend(func(ChatSubmission) { n++ })

	c.input.SetText("hello")
	pressEnter(t, c.input, 0)
	c.Clear()
	c.RetryLast()

	if n != 1 {
		t.Errorf("sends after Clear+retry = %d, want 1 (retry history resets)", n)
	}
}

// TestChat_StopThenClearLeavesNoGhostLine: a Stop stranded between its
// detach and its Update-drained closer must not write "Stopped." onto the
// cleared transcript — and busy must still clear (Clear owns that reset
// for the stranded window too).
func TestChat_StopThenClearLeavesNoGhostLine(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	svc := newFakeService(nil)
	svc.release = make(chan struct{})
	c.SetService(svc)

	sendText(t, c, "run long task")
	pumpUntil(t, c, func() bool { return c.Busy() && len(c.Messages()) == 1 })

	c.Stop()
	c.Clear()

	// Clear resets synchronously now (it owns the stranded Stop window):
	// no pump needed for busy to clear, and the stranded closer must
	// stand down on the shrink instead of ghost-writing Stopped.
	if c.Busy() {
		t.Fatal("busy after Stop+Clear, want false (Clear owns the stranded reset)")
	}
	close(svc.release)
	for range 5 {
		c.Update()
	}

	if len(c.Messages()) != 0 {
		t.Errorf("messages after Stop+Clear = %d, want 0 (no ghost Stopped. line)", len(c.Messages()))
	}
}

// TestChat_SendAgainAfterStopRestartsCleanly: stopping, draining, and
// sending again runs exactly one new turn with no leftover state.
func TestChat_SendAgainAfterStopRestartsCleanly(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	svc := newFakeService([]ChatChunk{{Text: "answer"}})
	svc.release = make(chan struct{})
	c.SetService(svc)

	sendText(t, c, "first")
	pumpUntil(t, c, func() bool { return c.Busy() })
	c.Stop()
	pumpUntil(t, c, func() bool { return !c.Busy() })
	close(svc.release)

	sendText(t, c, "second")
	pumpUntil(t, c, func() bool { return !c.Busy() && svc.calls.Load() == 2 })

	var users []string
	for _, m := range c.Messages() {
		if m.Role == ChatRoleUser {
			users = append(users, m.Text)
		}
	}
	if len(users) != 2 || users[0] != "first" || users[1] != "second" {
		t.Errorf("user turns = %q, want [first second]", users)
	}
	stops := 0
	for _, m := range c.Messages() {
		if m.Role == ChatRoleSystem && m.Text == "Stopped." {
			stops++
		}
	}
	if stops != 1 {
		t.Errorf("Stopped. lines = %d, want exactly 1", stops)
	}
}
