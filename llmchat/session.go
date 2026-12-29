package llmchat

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"

	"github.com/ricochet2200/glimmer/inputs"
)

// DefaultMaxSteps is the number of model rounds a Session runs for one
// message. The last of them may call no tool, so that it answers.
const DefaultMaxSteps = 12

// Session is one conversation with one Client, implementing
// inputs.ChatService.
//
// **invariant:** messages holds the whole history in order, system text
// excluded (it is prepended on every request). Respond appends the user
// message and the replies it receives; a non-2xx response removes the user
// message it appended.
type Session struct {
	client   *Client
	system   string
	tools    ToolSource
	approver Approver
	encoder  AttachmentEncoder
	maxSteps int
	maxCalls int
	maxText  int
	defModel string
	headers  map[string]string
	messages []Message
}

// NewSession returns a session bound to c.
func NewSession(c *Client) *Session {
	return &Session{client: c, headers: map[string]string{}}
}

// SetSystem sets the system prompt sent first on every request.
func (s *Session) SetSystem(text string) { s.system = text }

// SetTools sets the tool source offered to the model.
func (s *Session) SetTools(src ToolSource) { s.tools = src }

// SetApprover sets the approver asked before NeedsApproval tool calls.
func (s *Session) SetApprover(a Approver) { s.approver = a }

// SetAttachmentEncoder sets the encoder for image attachments.
func (s *Session) SetAttachmentEncoder(e AttachmentEncoder) { s.encoder = e }

// SetMaxSteps sets the round limit; 0 means DefaultMaxSteps.
//
// In the last round the request says tool_choice "none": the model answers from what it
// has read, where it would otherwise be cut off in the middle of its work with nothing to
// show. A limit of 1 leaves the choice to the model, for it would otherwise have no tools.
func (s *Session) SetMaxSteps(n int) { s.maxSteps = n }

// SetMaxToolCalls sets how many tools may run for one message; 0 means no limit but the
// rounds'. A call over it does not run, and the model is told so.
func (s *Session) SetMaxToolCalls(n int) { s.maxCalls = n }

// SetMaxToolResult sets how many characters of a tool's result the model gets; 0 means
// all of it. What is cut is said at the end of it. The row on screen keeps the whole.
func (s *Session) SetMaxToolResult(n int) { s.maxText = n }

// SetDefaultModel sets the model used when a request carries none.
func (s *Session) SetDefaultModel(id string) { s.defModel = id }

// SetHeader sets an extra request header; an empty value removes it.
func (s *Session) SetHeader(name, value string) {
	if value == "" {
		delete(s.headers, name)
		return
	}
	s.headers[name] = value
}

// Messages returns a copy of the conversation history.
func (s *Session) Messages() []Message {
	out := make([]Message, len(s.messages))
	copy(out, s.messages)
	return out
}

// SetMessages replaces the conversation history.
func (s *Session) SetMessages(m []Message) {
	s.messages = append([]Message(nil), m...)
}

// Reset clears the conversation history.
func (s *Session) Reset() { s.messages = nil }

func (s *Session) max() int {
	if s.maxSteps <= 0 {
		return DefaultMaxSteps
	}
	return s.maxSteps
}

// Respond runs one turn: appends the user message, streams model rounds,
// runs tool calls, and sinks accumulated rows.
func (s *Session) Respond(ctx context.Context, req inputs.ChatRequest, sink func(inputs.ChatChunk)) error {
	model := req.Context.Get(inputs.ChatContextModel)
	if model == "" {
		model = s.defModel
	}
	if model == "" {
		return fmt.Errorf("llmchat: no model is chosen")
	}
	effort := req.Context.Get(inputs.ChatContextEffort)

	// Append the user message; only image attachments ride along.
	var images []inputs.ChatAttachment
	for _, a := range req.Attachments {
		if strings.HasPrefix(a.MIME, "image/") {
			images = append(images, a)
		}
	}
	userIdx := len(s.messages)
	s.messages = append(s.messages, Message{Role: "user", Content: req.Text, Images: images})

	// Offer tools.
	var tools []Tool
	if s.tools != nil {
		ts, err := s.tools.Tools(ctx)
		if err != nil {
			s.messages = s.messages[:userIdx]
			return err
		}
		tools = ts
	}
	byName := map[string]Tool{}
	for _, t := range tools {
		byName[t.Name] = t
	}

	turn := &turnState{sink: sink}
	for step := 1; ; step++ {
		last := step >= s.max()
		choice := ""
		if last && step > 1 && len(tools) > 0 {
			choice = "none"
		}
		round, err := s.doRound(ctx, model, effort, choice, tools, turn)
		if err != nil {
			if ctx.Err() != nil {
				// Cancellation: keep a partly received assistant text.
				if round != nil && round.assistant != "" {
					s.messages = append(s.messages, Message{Role: "assistant", Content: round.assistant})
				}
				return ctx.Err()
			}
			if isStatusErr(err) || isEncodeErr(err) || isStreamErr(err) {
				s.messages = s.messages[:userIdx]
			}
			return err
		}
		// Keep the assistant message for this round.
		if round.assistant != "" || len(round.calls) > 0 {
			s.messages = append(s.messages, Message{
				Role:      "assistant",
				Content:   round.assistant,
				ToolCalls: round.calls,
			})
		}
		if len(round.calls) == 0 {
			return nil
		}
		if choice != "" {
			// A server that does not know tool_choice may still let the model call one.
			for _, call := range round.calls {
				s.refuse(turn, call, "Not run: no more tools can be used for this message.")
			}
			turn.limit()
			return nil
		}
		for _, call := range round.calls {
			if turn.calls++; s.maxCalls > 0 && turn.calls > s.maxCalls {
				s.refuse(turn, call, fmt.Sprintf("Not run: %d tools have been used for this message, which is the most. Answer from what you have.", s.maxCalls))
				continue
			}
			if err := s.runTool(ctx, call, byName, turn); err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				return err
			}
		}
		if last {
			turn.limit()
			return nil
		}
	}
}

// refuse answers a call that is not run with why.
func (s *Session) refuse(turn *turnState, call ToolCall, why string) {
	turn.finish(turn.running(call.Name), "error", call.Arguments, ToolResult{Text: why})
	s.messages = append(s.messages, Message{Role: "tool", ToolCallID: call.ID, Content: why})
}

// forModel is a tool's result as the model gets it.
func (s *Session) forModel(text string) string {
	if s.maxText <= 0 || len(text) <= s.maxText { // no more characters than bytes
		return text
	}
	r := []rune(text)
	if len(r) <= s.maxText {
		return text
	}
	return fmt.Sprintf("%s\n\n[Cut here: %d more characters are not shown.]", string(r[:s.maxText]), len(r)-s.maxText)
}

// isStatusErr reports whether err came from a non-2xx response.
func isStatusErr(err error) bool {
	return err != nil && strings.HasPrefix(err.Error(), "llmchat: server returned status")
}

// streamError marks an error object carried in a streamed data: payload.
type streamError struct{ msg string }

func (e streamError) Error() string { return e.msg }

func isStreamErr(err error) bool {
	var e streamError
	return errors.As(err, &e)
}

// streamErrorMessage extracts the text of a top-level error payload: a
// plain string, or an object's message, else its code.
func streamErrorMessage(raw json.RawMessage) (string, bool) {
	if len(raw) == 0 || string(raw) == "null" {
		return "", false
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		if s == "" {
			return "the server reported an error", true
		}
		return s, true
	}
	var obj struct {
		Message string `json:"message"`
		Code    string `json:"code"`
	}
	if err := json.Unmarshal(raw, &obj); err == nil {
		if obj.Message != "" {
			return obj.Message, true
		}
		if obj.Code != "" {
			return obj.Code, true
		}
		return "the server reported an error", true
	}
	return "", false
}

type turnState struct {
	sink func(inputs.ChatChunk)
	rows []inputs.ChatMessage
	// calls counts the tools asked for.
	calls int
	// per-round row ids
	thinkID     string
	assistantID string
	toolIDs     map[string]string // call key -> row id
}

// rowSeq numbers the rows of every turn of every session: a Chat updates the row whose ID
// it knows, so a turn that began at 1 again would write over the answer before it.
var rowSeq atomic.Int64

func (t *turnState) nextID(kind string) string {
	return fmt.Sprintf("llmchat-%s-%d", kind, rowSeq.Add(1))
}

func (t *turnState) sinkRows() {
	if t.sink == nil {
		return
	}
	rows := make([]inputs.ChatMessage, len(t.rows))
	for i, r := range t.rows {
		rows[i] = r
		if r.Meta != nil {
			m := make(map[string]string, len(r.Meta))
			for k, v := range r.Meta {
				m[k] = v
			}
			rows[i].Meta = m
		}
	}
	t.sink(inputs.ChatChunk{Rows: rows})
}

func (t *turnState) setRow(id string, mutate func(*inputs.ChatMessage)) {
	for i := range t.rows {
		if t.rows[i].ID == id {
			mutate(&t.rows[i])
			return
		}
	}
}

// limit ends the turn with a line that says why it goes no further.
func (t *turnState) limit() {
	t.rows = append(t.rows, inputs.ChatMessage{
		ID:   t.nextID("system"),
		Role: inputs.ChatRoleSystem,
		Text: "Step limit reached.",
	})
	t.sinkRows()
}

// running is the row of the first call of the tool name that has not ended, "" for none.
func (t *turnState) running(name string) string {
	for _, r := range t.rows {
		if r.Role == inputs.ChatRoleTool && r.Text == name && r.Meta != nil && r.Meta["status"] == "running" {
			return r.ID
		}
	}
	return ""
}

// finish shows how the call in row id ended.
func (t *turnState) finish(id, status, arguments string, result ToolResult) {
	if id == "" {
		return
	}
	t.setRow(id, func(r *inputs.ChatMessage) {
		if r.Meta == nil {
			r.Meta = map[string]string{}
		}
		r.Meta["status"] = status
		for k, v := range result.Meta {
			r.Meta[k] = v
		}
		detail := arguments
		if result.Text != "" {
			if detail != "" {
				detail += "\n"
			}
			detail += result.Text
		}
		r.Detail = detail
	})
	t.sinkRows()
}

type roundResult struct {
	assistant string
	calls     []ToolCall
}

type wireMessage struct {
	Role       string          `json:"role"`
	Content    json.RawMessage `json:"content"`
	ToolCalls  []wireToolCall  `json:"tool_calls,omitempty"`
	ToolCallID string          `json:"tool_call_id,omitempty"`
}

type wireToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

type chatRequest struct {
	Model           string        `json:"model"`
	Messages        []wireMessage `json:"messages"`
	Stream          bool          `json:"stream"`
	Tools           []wireTool    `json:"tools,omitempty"`
	ToolChoice      string        `json:"tool_choice,omitempty"`
	ReasoningEffort string        `json:"reasoning_effort,omitempty"`
}

type wireTool struct {
	Type     string `json:"type"`
	Function struct {
		Name        string          `json:"name"`
		Description string          `json:"description"`
		Parameters  json.RawMessage `json:"parameters"`
	} `json:"function"`
}

// encodeError marks a failure of the AttachmentEncoder.
type encodeError struct{ err error }

func (e encodeError) Error() string { return e.err.Error() }
func (e encodeError) Unwrap() error { return e.err }

func isEncodeErr(err error) bool {
	var e encodeError
	return errors.As(err, &e)
}

// imageURL resolves one image attachment for this request.
func (s *Session) imageURL(ctx context.Context, img inputs.ChatAttachment) (string, error) {
	if s.encoder != nil {
		u, err := s.encoder.EncodeAttachment(ctx, img)
		if err != nil {
			return "", encodeError{err}
		}
		return u, nil
	}
	return "data:" + img.MIME + ";base64," + base64.StdEncoding.EncodeToString(img.Data), nil
}

func (s *Session) buildMessages(ctx context.Context) ([]wireMessage, error) {
	var out []wireMessage
	if s.system != "" {
		out = append(out, wireMessage{Role: "system", Content: json.RawMessage(strconvQuote(s.system))})
	}
	for _, m := range s.messages {
		switch m.Role {
		case "user":
			if len(m.Images) > 0 {
				var parts []any
				if m.Content != "" {
					parts = append(parts, map[string]any{"type": "text", "text": m.Content})
				}
				for _, img := range m.Images {
					u, err := s.imageURL(ctx, img)
					if err != nil {
						return nil, err
					}
					parts = append(parts, map[string]any{
						"type":      "image_url",
						"image_url": map[string]any{"url": u},
					})
				}
				b, _ := json.Marshal(parts)
				out = append(out, wireMessage{Role: "user", Content: b})
			} else {
				out = append(out, wireMessage{Role: "user", Content: json.RawMessage(strconvQuote(m.Content))})
			}
		case "assistant":
			wm := wireMessage{Role: "assistant", Content: json.RawMessage(strconvQuote(m.Content))}
			for _, tc := range m.ToolCalls {
				var wc wireToolCall
				wc.ID, wc.Type = tc.ID, "function"
				wc.Function.Name, wc.Function.Arguments = tc.Name, tc.Arguments
				wm.ToolCalls = append(wm.ToolCalls, wc)
			}
			out = append(out, wm)
		case "tool":
			out = append(out, wireMessage{Role: "tool", Content: json.RawMessage(strconvQuote(m.Content)), ToolCallID: m.ToolCallID})
		default:
			out = append(out, wireMessage{Role: m.Role, Content: json.RawMessage(strconvQuote(m.Content))})
		}
	}
	return out, nil
}

func strconvQuote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func (s *Session) doRound(ctx context.Context, model, effort, choice string, tools []Tool, turn *turnState) (*roundResult, error) {
	msgs, err := s.buildMessages(ctx)
	if err != nil {
		return nil, err
	}
	body := chatRequest{Model: model, Messages: msgs, Stream: true, ToolChoice: choice, ReasoningEffort: effort}
	for _, t := range tools {
		var wt wireTool
		wt.Type = "function"
		wt.Function.Name = t.Name
		wt.Function.Description = t.Description
		wt.Function.Parameters = t.Parameters
		if wt.Function.Parameters == nil {
			wt.Function.Parameters = json.RawMessage(`{"type":"object"}`)
		}
		body.Tools = append(body.Tools, wt)
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodPost, s.client.baseURL+"/chat/completions", bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range s.headers {
		req.Header.Set(k, v)
	}
	resp, err := s.client.do(ctx, req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, statusError(resp)
	}

	turn.thinkID, turn.assistantID = "", ""
	turn.toolIDs = map[string]string{}
	res := &roundResult{}
	var thinking string
	// Accumulate tool calls by index.
	type partial struct {
		id, name, args string
	}
	partials := map[int]*partial{}
	var order []int
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			break
		}
		var chunk struct {
			Error   json.RawMessage `json:"error"`
			Choices []struct {
				Delta struct {
					Content          string `json:"content"`
					ReasoningContent string `json:"reasoning_content"`
					Reasoning        string `json:"reasoning"`
					ToolCalls        []struct {
						Index    int    `json:"index"`
						ID       string `json:"id"`
						Function struct {
							Name      string `json:"name"`
							Arguments string `json:"arguments"`
						} `json:"function"`
					} `json:"tool_calls"`
				} `json:"delta"`
			} `json:"choices"`
		}
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			continue
		}
		if msg, ok := streamErrorMessage(chunk.Error); ok {
			return res, streamError{msg: msg}
		}
		for _, ch := range chunk.Choices {
			d := ch.Delta
			reasoning := d.ReasoningContent
			if reasoning == "" {
				reasoning = d.Reasoning
			}
			if reasoning != "" {
				thinking += reasoning
				if turn.thinkID == "" {
					turn.thinkID = turn.nextID("thinking")
					turn.rows = append(turn.rows, inputs.ChatMessage{ID: turn.thinkID, Role: inputs.ChatRoleThinking, Text: thinking})
				} else {
					turn.setRow(turn.thinkID, func(r *inputs.ChatMessage) { r.Text = thinking })
				}
			}
			if d.Content != "" {
				res.assistant += d.Content
				if turn.assistantID == "" {
					turn.assistantID = turn.nextID("assistant")
					turn.rows = append(turn.rows, inputs.ChatMessage{ID: turn.assistantID, Role: inputs.ChatRoleAssistant, Text: res.assistant})
				} else {
					turn.setRow(turn.assistantID, func(r *inputs.ChatMessage) { r.Text = res.assistant })
				}
			}
			for _, tc := range d.ToolCalls {
				p, ok := partials[tc.Index]
				if !ok {
					p = &partial{}
					partials[tc.Index] = p
					order = append(order, tc.Index)
				}
				if tc.ID != "" {
					p.id = tc.ID
				}
				p.name += tc.Function.Name
				p.args += tc.Function.Arguments
				key := fmt.Sprintf("%d", tc.Index)
				if _, ok := turn.toolIDs[key]; !ok {
					id := turn.nextID("tool")
					turn.toolIDs[key] = id
					turn.rows = append(turn.rows, inputs.ChatMessage{
						ID:     id,
						Role:   inputs.ChatRoleTool,
						Text:   p.name,
						Meta:   map[string]string{"status": "running"},
						Detail: p.args,
					})
				} else {
					turn.setRow(turn.toolIDs[key], func(r *inputs.ChatMessage) {
						r.Text = p.name
						r.Detail = p.args
					})
				}
			}
		}
		turn.sinkRows()
	}
	if err := sc.Err(); err != nil {
		if ctx.Err() != nil {
			return res, ctx.Err()
		}
		return res, err
	}
	for _, idx := range order {
		p := partials[idx]
		res.calls = append(res.calls, ToolCall{ID: p.id, Name: p.name, Arguments: p.args})
	}
	return res, nil
}

func (s *Session) runTool(ctx context.Context, call ToolCall, byName map[string]Tool, turn *turnState) error {
	rowID := turn.running(call.Name) // rows were keyed by index
	finish := func(status string, result ToolResult) { turn.finish(rowID, status, call.Arguments, result) }

	tool, ok := byName[call.Name]
	if !ok {
		finish("error", ToolResult{Text: fmt.Sprintf("unknown tool %s", call.Name), IsError: true})
		s.messages = append(s.messages, Message{Role: "tool", ToolCallID: call.ID, Content: fmt.Sprintf("unknown tool %s", call.Name)})
		return nil
	}
	if !json.Valid([]byte(call.Arguments)) {
		finish("error", ToolResult{Text: fmt.Sprintf("invalid arguments for %s: not valid JSON", call.Name), IsError: true})
		s.messages = append(s.messages, Message{Role: "tool", ToolCallID: call.ID, Content: fmt.Sprintf("invalid arguments for %s: not valid JSON", call.Name)})
		return nil
	}
	if tool.NeedsApproval {
		if s.approver == nil {
			finish("declined", ToolResult{Text: "The person declined this tool call.", IsError: true})
			s.messages = append(s.messages, Message{Role: "tool", ToolCallID: call.ID, Content: "The person declined this tool call."})
			return nil
		}
		approved, err := s.approver.AwaitApproval(ctx, inputs.ChatToolProposal{
			ID:      call.ID,
			Name:    call.Name,
			Summary: call.Arguments,
			Detail:  call.Arguments,
		})
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			finish("declined", ToolResult{Text: "The person declined this tool call.", IsError: true})
			s.messages = append(s.messages, Message{Role: "tool", ToolCallID: call.ID, Content: "The person declined this tool call."})
			return nil
		}
		if !approved {
			finish("declined", ToolResult{Text: "The person declined this tool call.", IsError: true})
			s.messages = append(s.messages, Message{Role: "tool", ToolCallID: call.ID, Content: "The person declined this tool call."})
			return nil
		}
	}
	result, err := s.tools.Call(ctx, call.Name, json.RawMessage(call.Arguments))
	if err != nil {
		finish("error", ToolResult{Text: err.Error(), IsError: true})
		s.messages = append(s.messages, Message{Role: "tool", ToolCallID: call.ID, Content: err.Error()})
		return nil
	}
	status := "done"
	if result.IsError {
		status = "error"
	}
	finish(status, result)
	s.messages = append(s.messages, Message{Role: "tool", ToolCallID: call.ID, Content: s.forModel(result.Text)})
	return nil
}
