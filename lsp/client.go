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
	"sync"
)

// Client speaks JSON-RPC 2.0 over the LSP `Content-Length:` framing. It
// dispatches server-pushed notifications (publishDiagnostics, log
// messages) to registered callbacks and matches request/response pairs
// by id.
//
// One Client per server connection. The reader goroutine starts
// implicitly on the first request; Close stops it. The Client is safe
// for concurrent calls.
//
// Locking: the Client uses two locks. `mu` protects the pending-request
// map plus the closeErr / nextID counters. `writeMu` serializes wire
// writes so frames don't interleave. The two are taken independently —
// never hold mu while doing I/O — so a slow write can't deadlock a
// concurrent Close.
//
// **invariant:** every request id is matched to exactly one response, and
// Close fails every still-pending request rather than leaving its caller
// blocked.
type Client struct {
	w io.Writer
	r *bufio.Reader

	mu       sync.Mutex
	nextID   int64
	pending  map[int64]chan rpcResponse
	closeErr error

	writeMu sync.Mutex

	notify notificationHandlers
	logErr func(error)

	startOnce sync.Once
	stopOnce  sync.Once
	stop      chan struct{}
}

// notificationHandlers holds callbacks for server → client notifications.
// Each callback is best-effort: panics are caught and reported to logErr.
type notificationHandlers struct {
	mu           sync.RWMutex
	publishDiags func(PublishDiagnosticsParams)
	logMessage   func(typ int, message string)
	showMessage  func(typ int, message string)
}

type rpcRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      *int64      `json:"id,omitempty"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *int64          `json:"id"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

// rpcError is a JSON-RPC 2.0 error object.
type rpcError struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitempty"`
}

func (e *rpcError) Error() string { return fmt.Sprintf("lsp error %d: %s", e.Code, e.Message) }

// NewClient wires a Client to an existing reader / writer pair. The
// caller owns the lifecycle of those streams. Typical usage from
// the host:
//
//	cmd := exec.Command("gopls")
//	stdout, _ := cmd.StdoutPipe()
//	stdin, _ := cmd.StdinPipe()
//	cmd.Start()
//	c := lsp.NewClient(stdout, stdin)
//	defer c.Close()
//	c.Initialize(ctx, lsp.InitializeParams{...})
//
// The Client begins reading on the first request or notification you
// send. Server-pushed notifications arriving before that point are
// buffered by the OS pipe — there is no message loss.
func NewClient(in io.Reader, out io.Writer) *Client {
	return &Client{
		w:       out,
		r:       bufio.NewReader(in),
		pending: map[int64]chan rpcResponse{},
		stop:    make(chan struct{}),
		logErr:  func(error) {},
	}
}

// SetErrorLogger installs a callback for transport-level errors (bad
// frames, JSON decode failures, write errors). Defaults to a no-op.
// Useful for surfacing protocol issues to a status bar or log file.
func (c *Client) SetErrorLogger(fn func(error)) {
	if fn == nil {
		fn = func(error) {}
	}
	c.logErr = fn
}

// OnPublishDiagnostics registers a callback for the server's
// textDocument/publishDiagnostics notifications. Pass nil to clear.
// The callback runs on the reader goroutine — keep it cheap; offload
// expensive work via a channel.
func (c *Client) OnPublishDiagnostics(fn func(PublishDiagnosticsParams)) {
	c.notify.mu.Lock()
	c.notify.publishDiags = fn
	c.notify.mu.Unlock()
}

// OnLogMessage registers a callback for window/logMessage notifications.
func (c *Client) OnLogMessage(fn func(typ int, message string)) {
	c.notify.mu.Lock()
	c.notify.logMessage = fn
	c.notify.mu.Unlock()
}

// OnShowMessage registers a callback for window/showMessage notifications.
func (c *Client) OnShowMessage(fn func(typ int, message string)) {
	c.notify.mu.Lock()
	c.notify.showMessage = fn
	c.notify.mu.Unlock()
}

// Close stops the reader goroutine. Subsequent calls return an error.
// Does not close the underlying io.Reader / io.Writer — the caller (who
// owns the subprocess) is responsible for that.
func (c *Client) Close() error {
	c.stopOnce.Do(func() {
		close(c.stop)
		c.mu.Lock()
		c.closeErr = errors.New("lsp client closed")
		// Wake up everyone waiting on a response.
		for id, ch := range c.pending {
			close(ch)
			delete(c.pending, id)
		}
		c.mu.Unlock()
	})
	return nil
}

// Call issues a JSON-RPC request and waits for the matching response.
// Pass nil for params when the method takes no arguments. The result
// is decoded into out; pass nil to discard.
func (c *Client) Call(ctx context.Context, method string, params, out interface{}) error {
	c.startReader()

	c.mu.Lock()
	if c.closeErr != nil {
		err := c.closeErr
		c.mu.Unlock()
		return err
	}
	c.nextID++
	id := c.nextID
	ch := make(chan rpcResponse, 1)
	c.pending[id] = ch
	c.mu.Unlock()

	req := rpcRequest{JSONRPC: "2.0", ID: &id, Method: method, Params: params}
	if err := c.write(req); err != nil {
		c.mu.Lock()
		delete(c.pending, id)
		c.mu.Unlock()
		return err
	}
	select {
	case resp, ok := <-ch:
		if !ok {
			return errors.New("lsp client closed before response")
		}
		if resp.Error != nil {
			return resp.Error
		}
		if out != nil && len(resp.Result) > 0 && string(resp.Result) != "null" {
			return json.Unmarshal(resp.Result, out)
		}
		return nil
	case <-ctx.Done():
		c.mu.Lock()
		delete(c.pending, id)
		c.mu.Unlock()
		return ctx.Err()
	}
}

// Notify issues a JSON-RPC notification (no response expected).
func (c *Client) Notify(ctx context.Context, method string, params interface{}) error {
	c.startReader()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	c.mu.Lock()
	if c.closeErr != nil {
		err := c.closeErr
		c.mu.Unlock()
		return err
	}
	c.mu.Unlock()
	return c.write(rpcRequest{JSONRPC: "2.0", Method: method, Params: params})
}

// write encodes one frame to the wire. Holds writeMu so frames don't
// interleave under concurrent Call/Notify; deliberately does NOT hold
// the main mu so a slow / blocking write can't deadlock Close.
func (c *Client) write(req rpcRequest) error {
	body, err := json.Marshal(req)
	if err != nil {
		return err
	}
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	c.mu.Lock()
	closed := c.closeErr
	c.mu.Unlock()
	if closed != nil {
		return closed
	}
	header := fmt.Sprintf("Content-Length: %d\r\n\r\n", len(body))
	if _, err := io.WriteString(c.w, header); err != nil {
		return err
	}
	if _, err := c.w.Write(body); err != nil {
		return err
	}
	return nil
}

// startReader launches the read loop on first use. Idempotent.
func (c *Client) startReader() {
	c.startOnce.Do(func() {
		go c.readLoop()
	})
}

// readLoop pulls frames off the wire and dispatches them to either
// the matching pending request channel (response with id) or to a
// notification handler (no id). Runs until Close or the stream EOFs.
func (c *Client) readLoop() {
	for {
		select {
		case <-c.stop:
			return
		default:
		}
		body, err := c.readFrame()
		if err != nil {
			if err != io.EOF {
				c.logErr(err)
			}
			c.Close()
			return
		}
		var msg rpcResponse
		if err := json.Unmarshal(body, &msg); err != nil {
			c.logErr(fmt.Errorf("lsp decode: %w", err))
			continue
		}
		if msg.ID != nil && msg.Method == "" {
			// Response to one of our requests.
			c.mu.Lock()
			ch, ok := c.pending[*msg.ID]
			if ok {
				delete(c.pending, *msg.ID)
			}
			c.mu.Unlock()
			if ok {
				ch <- msg
			}
			continue
		}
		// Notification (no id) or server-initiated request (id + method).
		// We only handle server → client notifications today; server-
		// initiated requests get a generic "method not found" reply so
		// the server doesn't hang waiting on us.
		if msg.ID != nil {
			c.replyMethodNotFound(*msg.ID)
			continue
		}
		c.dispatchNotification(msg.Method, msg.Params)
	}
}

// Frame and header limits. Language servers send whole-document
// results, so 64 MiB of body leaves ample room; anything above it is
// a hostile or broken peer announcing a size we refuse to allocate.
const (
	// maxFrameBytes is the largest Content-Length readFrame accepts.
	maxFrameBytes = 64 << 20 // 64 MiB
	// maxHeaderLineBytes is the longest single header line accepted.
	maxHeaderLineBytes = 8 << 10 // 8 KiB
	// maxHeaderLines is the most header lines accepted before the
	// blank line that ends the header block.
	maxHeaderLines = 32
)

// readFrame reads one Content-Length-framed JSON message. The header
// block is followed by exactly Content-Length bytes of body. The body
// is never allocated before the announced Content-Length has been
// checked against maxFrameBytes, so a server cannot force a huge
// allocation with a lying header.
func (c *Client) readFrame() ([]byte, error) {
	var contentLen int
	headerLines := 0
	for {
		line, err := c.readHeaderLine()
		if err != nil {
			return nil, err
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			break
		}
		if headerLines >= maxHeaderLines {
			return nil, fmt.Errorf("lsp header block exceeds %d lines", maxHeaderLines)
		}
		headerLines++
		if strings.HasPrefix(strings.ToLower(line), "content-length:") {
			n, err := strconv.Atoi(strings.TrimSpace(line[len("Content-Length:"):]))
			if err != nil {
				return nil, fmt.Errorf("lsp bad Content-Length: %w", err)
			}
			contentLen = n
		}
	}
	if contentLen <= 0 {
		return nil, errors.New("lsp frame missing Content-Length")
	}
	if contentLen > maxFrameBytes {
		return nil, fmt.Errorf("lsp Content-Length %d exceeds %d byte frame cap; refusing to allocate body", contentLen, maxFrameBytes)
	}
	body := make([]byte, contentLen)
	if _, err := io.ReadFull(c.r, body); err != nil {
		return nil, err
	}
	return body, nil
}

// readHeaderLine reads a single header line, failing if it exceeds
// maxHeaderLineBytes so a peer cannot force an unbounded allocation
// by sending a long line without a newline.
func (c *Client) readHeaderLine() (string, error) {
	b := make([]byte, 0, 64)
	for {
		ch, err := c.r.ReadByte()
		if err != nil {
			if len(b) > 0 {
				return string(b), err
			}
			return "", err
		}
		b = append(b, ch)
		if ch == '\n' {
			break
		}
		if len(b) > maxHeaderLineBytes {
			return "", fmt.Errorf("lsp header line exceeds %d bytes", maxHeaderLineBytes)
		}
	}
	if len(b) > maxHeaderLineBytes {
		return "", fmt.Errorf("lsp header line exceeds %d bytes", maxHeaderLineBytes)
	}
	return string(b), nil
}

// replyMethodNotFound responds to a server-originated request we don't
// implement. Code -32601 is JSON-RPC's standard "method not found".
func (c *Client) replyMethodNotFound(id int64) {
	resp := struct {
		JSONRPC string    `json:"jsonrpc"`
		ID      int64     `json:"id"`
		Error   *rpcError `json:"error"`
	}{
		JSONRPC: "2.0",
		ID:      id,
		Error:   &rpcError{Code: -32601, Message: "method not found"},
	}
	body, _ := json.Marshal(resp)
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	c.mu.Lock()
	closed := c.closeErr
	c.mu.Unlock()
	if closed != nil {
		return
	}
	header := fmt.Sprintf("Content-Length: %d\r\n\r\n", len(body))
	io.WriteString(c.w, header)
	c.w.Write(body)
}

// dispatchNotification routes a server notification to the right
// handler. Unknown methods are silently dropped (LSP spec allows that).
func (c *Client) dispatchNotification(method string, params json.RawMessage) {
	defer func() {
		if r := recover(); r != nil {
			c.logErr(fmt.Errorf("lsp notification handler panic: %v", r))
		}
	}()
	c.notify.mu.RLock()
	defer c.notify.mu.RUnlock()
	switch method {
	case "textDocument/publishDiagnostics":
		if c.notify.publishDiags == nil {
			return
		}
		var p PublishDiagnosticsParams
		if err := json.Unmarshal(params, &p); err == nil {
			c.notify.publishDiags(p)
		}
	case "window/logMessage":
		if c.notify.logMessage == nil {
			return
		}
		var p struct {
			Type    int    `json:"type"`
			Message string `json:"message"`
		}
		if err := json.Unmarshal(params, &p); err == nil {
			c.notify.logMessage(p.Type, p.Message)
		}
	case "window/showMessage":
		if c.notify.showMessage == nil {
			return
		}
		var p struct {
			Type    int    `json:"type"`
			Message string `json:"message"`
		}
		if err := json.Unmarshal(params, &p); err == nil {
			c.notify.showMessage(p.Type, p.Message)
		}
	}
}
