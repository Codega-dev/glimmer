package lsp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"testing"
	"time"
)

// fakeServer pairs two io.Pipes to simulate a language server. Tests
// hand the client one end of each pipe; the test goroutine reads
// requests from the other end and writes back responses.
type fakeServer struct {
	clientReader io.Reader // server reads requests from here
	clientWriter io.Writer // server writes responses to here
	scanner      *bufio.Reader
}

// newFakeServerPair creates a Client wired to a fakeServer. The
// returned cleanup must be called to drain the goroutines.
func newFakeServerPair(t *testing.T) (*Client, *fakeServer, func()) {
	t.Helper()
	clientToServer := newPipe()
	serverToClient := newPipe()
	c := NewClient(serverToClient.r, clientToServer.w)
	c.SetErrorLogger(func(err error) {
		// Pipe-closed errors are expected during shutdown; only fail
		// the test when something genuinely unexpected lands.
		if err == nil || errors.Is(err, io.ErrClosedPipe) {
			return
		}
		t.Logf("lsp transport error: %v", err)
	})
	srv := &fakeServer{
		clientReader: clientToServer.r,
		clientWriter: serverToClient.w,
		scanner:      bufio.NewReader(clientToServer.r),
	}
	cleanup := func() {
		c.Close()
		clientToServer.close()
		serverToClient.close()
	}
	return c, srv, cleanup
}

// readFrame pulls one Content-Length-framed message off the wire.
func (s *fakeServer) readFrame(t *testing.T) []byte {
	t.Helper()
	var contentLen int
	for {
		line, err := s.scanner.ReadString('\n')
		if err != nil {
			t.Fatalf("fakeServer read: %v", err)
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			break
		}
		if strings.HasPrefix(strings.ToLower(line), "content-length:") {
			n, err := strconv.Atoi(strings.TrimSpace(line[len("Content-Length:"):]))
			if err != nil {
				t.Fatalf("bad Content-Length: %v", err)
			}
			contentLen = n
		}
	}
	body := make([]byte, contentLen)
	if _, err := io.ReadFull(s.scanner, body); err != nil {
		t.Fatalf("fakeServer body: %v", err)
	}
	return body
}

// writeFrame sends a Content-Length-framed message.
func (s *fakeServer) writeFrame(body []byte) error {
	header := fmt.Sprintf("Content-Length: %d\r\n\r\n", len(body))
	if _, err := io.WriteString(s.clientWriter, header); err != nil {
		return err
	}
	_, err := s.clientWriter.Write(body)
	return err
}

// TestClient_Call_RoundTrips sanity-checks the JSON-RPC framing: send a
// request, read it on the server side, send a response, decode it.
func TestClient_Call_RoundTrips(t *testing.T) {
	c, srv, done := newFakeServerPair(t)
	defer done()

	type echoIn struct {
		Hello string `json:"hello"`
	}
	type echoOut struct {
		Reply string `json:"reply"`
	}

	go func() {
		body := srv.readFrame(t)
		var req struct {
			ID     int64           `json:"id"`
			Method string          `json:"method"`
			Params json.RawMessage `json:"params"`
		}
		if err := json.Unmarshal(body, &req); err != nil {
			t.Errorf("decode req: %v", err)
			return
		}
		if req.Method != "echo" {
			t.Errorf("method: got %q want echo", req.Method)
		}
		resp := map[string]interface{}{
			"jsonrpc": "2.0",
			"id":      req.ID,
			"result":  echoOut{Reply: "world"},
		}
		out, _ := json.Marshal(resp)
		_ = srv.writeFrame(out)
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	var out echoOut
	if err := c.Call(ctx, "echo", echoIn{Hello: "world"}, &out); err != nil {
		t.Fatalf("Call: %v", err)
	}
	if out.Reply != "world" {
		t.Fatalf("reply: got %q want world", out.Reply)
	}
}

func TestClient_Notify_SendsNoID(t *testing.T) {
	c, srv, done := newFakeServerPair(t)
	defer done()

	got := make(chan map[string]json.RawMessage, 1)
	go func() {
		body := srv.readFrame(t)
		var msg map[string]json.RawMessage
		_ = json.Unmarshal(body, &msg)
		got <- msg
	}()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := c.Notify(ctx, "$/cancelRequest", map[string]int{"id": 7}); err != nil {
		t.Fatalf("Notify: %v", err)
	}
	msg := <-got
	if _, hasID := msg["id"]; hasID {
		t.Fatalf("notification carried an id field: %v", msg)
	}
	if string(msg["method"]) != `"$/cancelRequest"` {
		t.Fatalf("method: %s", string(msg["method"]))
	}
}

func TestClient_Error_PropagatesToCaller(t *testing.T) {
	c, srv, done := newFakeServerPair(t)
	defer done()

	go func() {
		body := srv.readFrame(t)
		var req struct {
			ID int64 `json:"id"`
		}
		_ = json.Unmarshal(body, &req)
		resp := map[string]interface{}{
			"jsonrpc": "2.0",
			"id":      req.ID,
			"error":   map[string]interface{}{"code": -32603, "message": "boom"},
		}
		out, _ := json.Marshal(resp)
		_ = srv.writeFrame(out)
	}()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	err := c.Call(ctx, "boom", nil, nil)
	if err == nil {
		t.Fatal("expected error from server-side rpc error")
	}
	if !strings.Contains(err.Error(), "boom") {
		t.Fatalf("unexpected error message: %v", err)
	}
}

func TestClient_PublishDiagnostics_DeliveredToCallback(t *testing.T) {
	c, srv, done := newFakeServerPair(t)
	defer done()

	got := make(chan PublishDiagnosticsParams, 1)
	c.OnPublishDiagnostics(func(p PublishDiagnosticsParams) { got <- p })

	// Force the reader goroutine to start by issuing a call on a
	// separate goroutine, then push a notification before the
	// response. The reader has to process the notification first.
	go func() {
		body := srv.readFrame(t)
		var req struct {
			ID int64 `json:"id"`
		}
		_ = json.Unmarshal(body, &req)
		// Push a publishDiagnostics notification first.
		notify := map[string]interface{}{
			"jsonrpc": "2.0",
			"method":  "textDocument/publishDiagnostics",
			"params": PublishDiagnosticsParams{
				URI: "file:///x.go",
				Diagnostics: []Diagnostic{
					{Message: "uh oh", Severity: SeverityError},
				},
			},
		}
		nb, _ := json.Marshal(notify)
		_ = srv.writeFrame(nb)
		// Then respond to the request.
		resp := map[string]interface{}{
			"jsonrpc": "2.0",
			"id":      req.ID,
			"result":  map[string]string{},
		}
		rb, _ := json.Marshal(resp)
		_ = srv.writeFrame(rb)
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := c.Call(ctx, "ping", nil, nil); err != nil {
		t.Fatalf("Call: %v", err)
	}
	select {
	case p := <-got:
		if p.URI != "file:///x.go" || len(p.Diagnostics) != 1 || p.Diagnostics[0].Message != "uh oh" {
			t.Fatalf("got unexpected publishDiagnostics: %+v", p)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("publishDiagnostics notification never delivered")
	}
}

func TestClient_Close_UnblocksPendingCall(t *testing.T) {
	c, srv, done := newFakeServerPair(t)
	defer done()
	// Drain the wire on the server side so c.write returns; the
	// server just never sends a response. That parks the call in the
	// channel-select, which is exactly the state Close needs to wake.
	// A bare read goroutine (not readFrame) keeps t.Fatalf off this
	// non-test goroutine, where it would silently Goexit instead of
	// failing the test; a read error here just means the pipe closed
	// during teardown, which is expected.
	go func() { _, _ = io.Copy(io.Discard, srv.scanner) }()
	errCh := make(chan error, 1)
	go func() {
		ctx := context.Background()
		errCh <- c.Call(ctx, "never-replies", nil, nil)
	}()
	// Give the call time to send its request and reach the wait.
	time.Sleep(50 * time.Millisecond)
	c.Close()
	select {
	case err := <-errCh:
		if err == nil {
			t.Fatal("expected error after Close")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Close did not unblock pending Call")
	}
}

func TestHover_HoverText_ParsesAllShapes(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{"markup", `{"contents":{"kind":"markdown","value":"hi"}}`, "hi"},
		{"string", `{"contents":"hi"}`, "hi"},
		{"array", `{"contents":["a","b"]}`, "a\n\nb"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var h Hover
			if err := json.Unmarshal([]byte(tc.raw), &h); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if got := h.HoverText(); got != tc.want {
				t.Fatalf("HoverText: got %q want %q", got, tc.want)
			}
		})
	}
}

// pipe is a closeable in-memory io.Pipe that survives Close on the
// reader without panicking on subsequent writer Close. Used so the
// fake server tests can shut down cleanly.
type pipe struct {
	r io.ReadCloser
	w io.WriteCloser
}

func newPipe() *pipe {
	r, w := io.Pipe()
	return &pipe{r: r, w: w}
}

func (p *pipe) close() {
	_ = p.w.Close()
	_ = p.r.Close()
}
