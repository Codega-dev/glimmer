package inputs

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// fakeService is a scripted ChatService: it sinks chunks, then waits on
// release (when set) before returning err. started signals each Respond
// entry so tests can observe the turn without racing the goroutine.
type fakeService struct {
	chunks  []ChatChunk
	err     error
	release chan struct{}
	started chan struct{}

	mu    sync.Mutex // a stopped turn and the one after it may both be in Respond
	reqs  []ChatRequest
	calls atomic.Int32
}

func newFakeService(chunks []ChatChunk) *fakeService {
	return &fakeService{chunks: chunks, started: make(chan struct{}, 16)}
}

func (f *fakeService) Respond(_ context.Context, req ChatRequest, sink func(ChatChunk)) error {
	f.calls.Add(1)
	select {
	case f.started <- struct{}{}:
	default:
	}
	// The request slice is only read after the turn completes, which the
	// Update-drained finish closure orders after these writes.
	f.mu.Lock()
	f.reqs = append(f.reqs, req)
	f.mu.Unlock()
	for _, ch := range f.chunks {
		sink(ch)
	}
	if f.release != nil {
		<-f.release
	}
	return f.err
}

// pumpUntil runs Update until cond holds or the wait runs out — the
// headless stand-in for the per-frame tree walk that drains service and
// source queues in the live app.
func pumpUntil(t *testing.T, c *Chat, cond func() bool) {
	t.Helper()
	for i := 0; i < 500 && !cond(); i++ {
		c.Update()
		if !cond() {
			time.Sleep(10 * time.Millisecond)
			c.Update()
		}
	}
	if !cond() {
		t.Fatal("timed out waiting for serviced turn")
	}
}

func sendText(t *testing.T, c *Chat, text string) {
	t.Helper()
	c.input.SetText(text)
	pressEnter(t, c.input, 0)
}

func TestChat_ServiceStreamsTurnWithoutPublishingSend(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	svc := newFakeService([]ChatChunk{
		{Thinking: "considering"},
		{Thinking: "considering options"},
		{Text: "Hello"},
		{Text: "Hello there"},
	})
	c.SetService(svc)

	var sent []ChatSubmission
	c.SubscribeSend(func(sub ChatSubmission) { sent = append(sent, sub) })

	sendText(t, c, "hi")
	pumpUntil(t, c, func() bool { return !c.Busy() && len(c.Messages()) == 3 })

	msgs := c.Messages()
	if msgs[0].Role != ChatRoleUser || msgs[0].Text != "hi" {
		t.Errorf("message 0 = %+v, want echoed user turn", msgs[0])
	}
	if msgs[1].Role != ChatRoleThinking || msgs[1].Text != "considering options" {
		t.Errorf("message 1 = %+v, want streamed thinking", msgs[1])
	}
	if msgs[2].Role != ChatRoleAssistant || msgs[2].Text != "Hello there" {
		t.Errorf("message 2 = %+v, want streamed answer", msgs[2])
	}
	if len(sent) != 0 {
		t.Errorf("send published %d times in service mode, want 0 (exactly one backend path)", len(sent))
	}
	if n := svc.calls.Load(); n != 1 {
		t.Errorf("service Respond called %d times, want 1", n)
	}
}

func TestChat_ServiceErrorRecordsOneSystemLine(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	svc := newFakeService(nil)
	svc.err = errors.New("offline")
	c.SetService(svc)

	sendText(t, c, "hi")
	pumpUntil(t, c, func() bool { return !c.Busy() })

	msgs := c.Messages()
	if len(msgs) != 2 {
		t.Fatalf("Messages() = %+v, want user turn + one system line", msgs)
	}
	if msgs[1].Role != ChatRoleSystem || !strings.Contains(msgs[1].Text, "offline") {
		t.Errorf("message 1 = %+v, want system line carrying the failure", msgs[1])
	}
}

func TestChat_ClearCancelsInflightTurn(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	svc := newFakeService([]ChatChunk{{Text: "partial"}})
	svc.release = make(chan struct{})
	c.SetService(svc)

	sendText(t, c, "hi")
	<-svc.started
	pumpUntil(t, c, func() bool { return c.Busy() })

	c.Clear()
	close(svc.release)
	c.Update()
	time.Sleep(20 * time.Millisecond)
	c.Update()

	if c.Busy() {
		t.Error("chat still busy after Clear cancelled the turn")
	}
	if n := len(c.Messages()); n != 0 {
		t.Errorf("Messages() has %d entries after Clear — late chunks must be ignored", n)
	}
}

func TestChat_ServiceChunksLandOnlyViaUpdate(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	svc := newFakeService([]ChatChunk{{Text: "answer"}})
	svc.release = make(chan struct{})
	defer close(svc.release)
	c.SetService(svc)

	sendText(t, c, "hi")
	<-svc.started
	// The chunk is queued but the transcript is untouched until Update drains.
	time.Sleep(20 * time.Millisecond)
	if n := len(c.Messages()); n != 1 {
		t.Fatalf("Messages() has %d entries before Update, want only the user echo", n)
	}
	c.Update()
	if n := len(c.Messages()); n != 2 {
		t.Fatalf("Messages() has %d entries after Update, want echo + answer", n)
	}
}

func TestChat_DetachFallsBackToSend(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")

	svc := newFakeService([]ChatChunk{{Text: "direct"}})
	c.SetService(svc)
	sendText(t, c, "hi")
	pumpUntil(t, c, func() bool { return !c.Busy() })

	if n := svc.calls.Load(); n != 1 {
		t.Errorf("explicit service called %d times, want 1", n)
	}
	if msgs := c.Messages(); len(msgs) != 2 || msgs[1].Text != "direct" {
		t.Errorf("Messages() = %+v", c.Messages())
	}

	// Detaching falls back to Send publication.
	c.SetService(nil)
	var sent int
	c.SubscribeSend(func(ChatSubmission) { sent++ })
	sendText(t, c, "plain")
	if sent != 1 {
		t.Errorf("send published %d times after detach, want 1", sent)
	}
}
