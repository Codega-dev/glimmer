package inputs

import (
	"context"
	"sync"
	"testing"
	"time"
)

// TestChat_ServiceRowsRenderInOrderWithInPlaceUpdate drives a turn through
// Rows: assistant text, a tool row running, the same tool row done, then
// trailing text. The transcript must hold the four rows in order with the
// tool row updated in place, Text/Thinking on a Rows chunk ignored, and
// the re-sunk final chunk adding nothing.
func TestChat_ServiceRowsRenderInOrderWithInPlaceUpdate(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	a := ChatMessage{ID: "a", Role: ChatRoleAssistant, Text: "working"}
	tRun := ChatMessage{ID: "t", Role: ChatRoleTool, Text: "run tests", Meta: map[string]string{"status": "running"}}
	tDone := ChatMessage{ID: "t", Role: ChatRoleTool, Text: "run tests", Detail: "all green", Meta: map[string]string{"status": "done"}}
	done := ChatMessage{ID: "c", Role: ChatRoleAssistant, Text: "done"}
	svc := newFakeService([]ChatChunk{
		{Rows: []ChatMessage{a}},
		{Rows: []ChatMessage{a, tRun}, Text: "IGNORED", Thinking: "IGNORED"},
		{Rows: []ChatMessage{a, tDone}},
		{Rows: []ChatMessage{a, tDone, done}},
		{Rows: []ChatMessage{a, tDone, done}},
	})
	c.SetService(svc)

	sendText(t, c, "hi")
	pumpUntil(t, c, func() bool { return !c.Busy() && len(c.Messages()) == 4 })

	msgs := c.Messages()
	if msgs[0].Role != ChatRoleUser || msgs[0].Text != "hi" {
		t.Errorf("message 0 = %+v, want echoed user turn", msgs[0])
	}
	if msgs[1].ID != "a" || msgs[1].Role != ChatRoleAssistant || msgs[1].Text != "working" {
		t.Errorf("message 1 = %+v, want assistant row a", msgs[1])
	}
	if msgs[2].ID != "t" || msgs[2].Role != ChatRoleTool || msgs[2].Text != "run tests" {
		t.Errorf("message 2 = %+v, want tool row t updated in place", msgs[2])
	}
	if msgs[2].Detail != "all green" || msgs[2].Meta["status"] != "done" {
		t.Errorf("tool row = %+v, want done detail and status", msgs[2])
	}
	if msgs[3].ID != "c" || msgs[3].Role != ChatRoleAssistant || msgs[3].Text != "done" {
		t.Errorf("message 3 = %+v, want trailing assistant row c", msgs[3])
	}
	for _, m := range msgs {
		if m.Role == ChatRoleThinking {
			t.Errorf("transcript holds a thinking row %+v from ignored Thinking payload", m)
		}
		if m.Text == "IGNORED" {
			t.Errorf("transcript holds ignored Text payload in %+v", m)
		}
	}
}

// TestChat_ServiceLegacyTextOnlyRendersOneAnswerRow pins the additive seam:
// a service that sinks only Text behaves exactly as before — one answer
// row behind the user echo.
func TestChat_ServiceLegacyTextOnlyRendersOneAnswerRow(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.SetService(newFakeService([]ChatChunk{{Text: "direct"}}))

	sendText(t, c, "hi")
	pumpUntil(t, c, func() bool { return !c.Busy() })

	msgs := c.Messages()
	if len(msgs) != 2 {
		t.Fatalf("Messages() = %+v, want user echo + one answer row", msgs)
	}
	if msgs[1].Role != ChatRoleAssistant || msgs[1].Text != "direct" {
		t.Errorf("message 1 = %+v, want the single answer row", msgs[1])
	}
}

// TestChat_ServiceRequestCarriesComposerContext pins step 2: the dropdown
// snapshot at send time reaches the service on ChatRequest.
func TestChat_ServiceRequestCarriesComposerContext(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.SetDropdowns([]ChatDropdown{
		{ID: "model", Options: []string{"a", "b"}, Selected: 1},
	})
	svc := newFakeService([]ChatChunk{{Text: "ok"}})
	c.SetService(svc)

	sendText(t, c, "hi")
	pumpUntil(t, c, func() bool { return !c.Busy() })

	if len(svc.reqs) != 1 {
		t.Fatalf("service calls = %d, want 1", len(svc.reqs))
	}
	if got := svc.reqs[0].Context.Get("model"); got != "b" {
		t.Errorf("request context model = %q, want %q", got, "b")
	}
}

// stopWatchService blocks until released, then returns the context error —
// the shape of a loop that watches its turn context.
type stopWatchService struct {
	started chan struct{}
	release chan struct{}
	mu      sync.Mutex
	ctx     context.Context
}

func (s *stopWatchService) Respond(ctx context.Context, _ ChatRequest, _ func(ChatChunk)) error {
	s.mu.Lock()
	s.ctx = ctx
	s.mu.Unlock()
	close(s.started)
	<-s.release
	return ctx.Err()
}

func (s *stopWatchService) context() context.Context {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ctx
}

// TestChat_StopCancelsServiceContextWithoutFailureLine pins step 3: Stop
// cancels the turn's context (in addition to publishing Stop) and the
// context.Canceled return ends the turn without a failure line.
func TestChat_StopCancelsServiceContextWithoutFailureLine(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	svc := &stopWatchService{started: make(chan struct{}), release: make(chan struct{})}
	c.SetService(svc)

	sendText(t, c, "run long task")
	<-svc.started
	pumpUntil(t, c, func() bool { return c.Busy() })

	c.Stop()

	deadline := time.After(5 * time.Second)
	for {
		ctx := svc.context()
		if ctx != nil {
			select {
			case <-ctx.Done():
				goto cancelled
			case <-deadline:
				t.Fatal("turn context not cancelled after Stop")
			case <-time.After(10 * time.Millisecond):
			}
		}
	}
cancelled:
	close(svc.release)
	pumpUntil(t, c, func() bool { return !c.Busy() })

	var stopped, failed int
	for _, m := range c.Messages() {
		if m.Role == ChatRoleSystem && m.Text == "Stopped." {
			stopped++
		}
		if m.Role == ChatRoleSystem && len(m.Text) >= 14 && m.Text[:14] == "Request failed" {
			failed++
		}
	}
	if stopped != 1 {
		t.Errorf("Stopped. lines = %d, want exactly 1", stopped)
	}
	if failed != 0 {
		t.Errorf("failure lines = %d, want 0 (Canceled ends a stopped turn silently)", failed)
	}
}

// idleWatchService sinks one chunk and then waits on its context — without
// an idle cap the turn would never end.
type idleWatchService struct {
	started chan struct{}
}

func (s *idleWatchService) Respond(ctx context.Context, _ ChatRequest, sink func(ChatChunk)) error {
	close(s.started)
	sink(ChatChunk{Text: "partial"})
	<-ctx.Done()
	return ctx.Err()
}

// TestChat_ServiceIdleCapCancelsQuietTurn pins step 4: a turn with no chunk
// past the cap is cancelled (here the service returns the resulting
// context.Canceled, which ends the turn without a failure line).
func TestChat_ServiceIdleCapCancelsQuietTurn(t *testing.T) {
	installChatTheme(t)
	old := serviceTurnTimeout
	serviceTurnTimeout = 150 * time.Millisecond
	defer func() { serviceTurnTimeout = old }()

	c := NewChat("chat")
	svc := &idleWatchService{started: make(chan struct{})}
	c.SetService(svc)

	sendText(t, c, "hi")
	<-svc.started
	// Without the watchdog this never completes: Respond blocks on ctx.
	pumpUntil(t, c, func() bool { return !c.Busy() && len(c.Messages()) == 2 })

	msgs := c.Messages()
	if msgs[1].Role != ChatRoleAssistant || msgs[1].Text != "partial" {
		t.Errorf("message 1 = %+v, want the partial answer kept", msgs[1])
	}
	for _, m := range msgs {
		if m.Role == ChatRoleSystem && len(m.Text) >= 14 && m.Text[:14] == "Request failed" {
			t.Errorf("failure line %q after idle cancel, want none", m.Text)
		}
	}
}

// approvalPauseService sinks a chunk and then waits on an approval — the
// idle clock must not run while the person is being asked.
type approvalPauseService struct {
	chat     *Chat
	started  chan struct{}
	mu       sync.Mutex
	ctx      context.Context
	approved bool
}

func (s *approvalPauseService) Respond(ctx context.Context, _ ChatRequest, sink func(ChatChunk)) error {
	s.mu.Lock()
	s.ctx = ctx
	s.mu.Unlock()
	close(s.started)
	sink(ChatChunk{Text: "starting"})
	ok, err := s.chat.AwaitApproval(ctx, ChatToolProposal{ID: "p1", Name: "run", Summary: "tests"})
	s.mu.Lock()
	s.approved = ok && err == nil
	s.mu.Unlock()
	return nil
}

// TestChat_ServiceIdlePausedWhileApprovalPending pins the approval pause:
// with a chunk idle past the cap but an approval waiting, the turn (and
// its context) survives until the person decides.
func TestChat_ServiceIdlePausedWhileApprovalPending(t *testing.T) {
	installChatTheme(t)
	old := serviceTurnTimeout
	serviceTurnTimeout = 50 * time.Millisecond
	defer func() { serviceTurnTimeout = old }()

	c := NewChat("chat")
	svc := &approvalPauseService{chat: c, started: make(chan struct{})}
	c.SetService(svc)

	sendText(t, c, "hi")
	<-svc.started
	row := findApprovalRow(t, c, "p1")

	// Sit past the cap with the approval pending: the turn must survive.
	cutoff := time.Now().Add(200 * time.Millisecond)
	for time.Now().Before(cutoff) {
		c.Update()
		if !c.Busy() {
			t.Fatal("turn ended while an approval was pending (idle clock ran)")
		}
		svc.mu.Lock()
		err := svc.ctx.Err()
		svc.mu.Unlock()
		if err != nil {
			t.Fatal("turn context cancelled while an approval was pending")
		}
		time.Sleep(5 * time.Millisecond)
	}

	row.approve.TriggerClick()
	pumpUntil(t, c, func() bool { return !c.Busy() })

	svc.mu.Lock()
	approved := svc.approved
	svc.mu.Unlock()
	if !approved {
		t.Error("approval verdict not delivered to the waiting service")
	}
	for _, m := range c.Messages() {
		if m.Role == ChatRoleSystem && len(m.Text) >= 14 && m.Text[:14] == "Request failed" {
			t.Errorf("failure line %q after approved turn, want none", m.Text)
		}
	}
}
