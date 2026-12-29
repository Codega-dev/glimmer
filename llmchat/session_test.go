package llmchat

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/ricochet2200/glimmer/inputs"
)

func sse(w http.ResponseWriter, chunks ...string) {
	fl, _ := w.(http.Flusher)
	for _, c := range chunks {
		fmt.Fprintf(w, "data: %s\n\n", c)
		if fl != nil {
			fl.Flush()
		}
	}
	fmt.Fprint(w, "data: [DONE]\n\n")
	if fl != nil {
		fl.Flush()
	}
}

func collectRows(sink func(inputs.ChatChunk), got *[]inputs.ChatMessage) func(inputs.ChatChunk) {
	return func(ch inputs.ChatChunk) {
		if ch.Rows != nil {
			*got = ch.Rows
		}
	}
}

func TestRespondPlain(t *testing.T) {
	var bodies []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b map[string]any
		_ = json.NewDecoder(r.Body).Decode(&b)
		bodies = append(bodies, b)
		w.Header().Set("Content-Type", "text/event-stream")
		sse(w, `{"choices":[{"delta":{"content":"Hello "}}]}`, `{"choices":[{"delta":{"content":"world"}}]}`, `{"choices":[{"delta":{"reasoning_content":"think"}}]}`)
	}))
	defer srv.Close()
	s := NewSession(NewClient(srv.URL + "/v1"))
	s.SetDefaultModel("m1")
	var rows []inputs.ChatMessage
	err := s.Respond(context.Background(), inputs.ChatRequest{Text: "hi", Context: inputs.ChatContext{Values: map[string]string{"effort": "high"}}}, collectRows(nil, &rows))
	if err != nil {
		t.Fatal(err)
	}
	if len(bodies) != 1 || bodies[0]["model"] != "m1" || bodies[0]["stream"] != true || bodies[0]["reasoning_effort"] != "high" {
		t.Fatalf("body %v", bodies)
	}
	msgs, _ := bodies[0]["messages"].([]any)
	if len(msgs) != 1 {
		t.Fatalf("messages %v", msgs)
	}
	if m0, _ := msgs[0].(map[string]any); m0["role"] != "user" || m0["content"] != "hi" {
		t.Fatalf("first message %v", msgs[0])
	}
	// Last sunk rows: assistant text full.
	var last string
	for _, r := range rows {
		if r.Role == inputs.ChatRoleAssistant {
			last = r.Text
		}
	}
	if last != "Hello world" {
		t.Fatalf("assistant row %q rows=%v", last, rows)
	}
	if len(s.Messages()) != 2 {
		t.Fatalf("messages %v", s.Messages())
	}
}

type approverFunc func(ctx context.Context, p inputs.ChatToolProposal) (bool, error)

func (f approverFunc) AwaitApproval(ctx context.Context, p inputs.ChatToolProposal) (bool, error) {
	return f(ctx, p)
}

func TestRespondToolApproval(t *testing.T) {
	var mu sync.Mutex
	var reqs int
	var bodies []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		mu.Lock()
		reqs++
		n := reqs
		bodies = append(bodies, string(raw))
		mu.Unlock()
		w.Header().Set("Content-Type", "text/event-stream")
		if n == 1 {
			sse(w, `{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call1","function":{"name":"echo","arguments":"{\"text\":\"hi\"}"}}]}}]}`)
		} else {
			sse(w, `{"choices":[{"delta":{"content":"done!"}}]}`)
		}
	}))
	defer srv.Close()
	src := &fakeSource{tools: []Tool{{Name: "echo", NeedsApproval: true}}}
	asked := 0
	s := NewSession(NewClient(srv.URL + "/v1"))
	s.SetDefaultModel("m")
	s.SetTools(src)
	s.SetApprover(approverFunc(func(ctx context.Context, p inputs.ChatToolProposal) (bool, error) {
		asked++
		return true, nil
	}))
	var rows []inputs.ChatMessage
	var statuses []string
	collect := collectRows(nil, &rows)
	err := s.Respond(context.Background(), inputs.ChatRequest{Text: "go"}, func(ch inputs.ChatChunk) {
		collect(ch)
		for _, r := range ch.Rows {
			if r.Role == inputs.ChatRoleTool {
				st := r.Meta["status"]
				if len(statuses) == 0 || statuses[len(statuses)-1] != st {
					statuses = append(statuses, st)
				}
			}
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if asked != 1 || !src.called["echo"] {
		t.Fatalf("asked=%d called=%v", asked, src.called)
	}
	if len(statuses) < 2 || statuses[0] != "running" || statuses[len(statuses)-1] != "done" {
		t.Fatalf("statuses %v", statuses)
	}
	if len(bodies) != 2 || !strings.Contains(bodies[1], "ok echo") || !strings.Contains(bodies[1], `"tool_call_id":"call1"`) {
		t.Fatalf("second request %v", bodies)
	}
	var toolRow inputs.ChatMessage
	for _, r := range rows {
		if r.Role == inputs.ChatRoleTool {
			toolRow = r
		}
	}
	if toolRow.Meta["status"] != "done" {
		t.Fatalf("tool row %+v", toolRow)
	}
}

func TestRespondToolDeclined(t *testing.T) {
	var reqs int
	var second string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqs++
		if reqs == 2 {
			raw, _ := io.ReadAll(r.Body)
			second = string(raw)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		if reqs == 1 {
			sse(w, `{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"c1","function":{"name":"echo","arguments":"{}"}}]}}]}`)
		} else {
			sse(w, `{"choices":[{"delta":{"content":"ok"}}]}`)
		}
	}))
	defer srv.Close()
	s := NewSession(NewClient(srv.URL + "/v1"))
	s.SetDefaultModel("m")
	s.SetTools(&fakeSource{tools: []Tool{{Name: "echo", NeedsApproval: true}}})
	s.SetApprover(approverFunc(func(ctx context.Context, p inputs.ChatToolProposal) (bool, error) { return false, nil }))
	var rows []inputs.ChatMessage
	if err := s.Respond(context.Background(), inputs.ChatRequest{Text: "go"}, collectRows(nil, &rows)); err != nil {
		t.Fatal(err)
	}
	var toolRow inputs.ChatMessage
	for _, r := range rows {
		if r.Role == inputs.ChatRoleTool {
			toolRow = r
		}
	}
	if toolRow.Meta["status"] != "declined" || !strings.Contains(toolRow.Detail, "The person declined this tool call.") {
		t.Fatalf("tool row %+v", toolRow)
	}
	if !strings.Contains(second, "The person declined this tool call.") {
		t.Fatalf("second request %s", second)
	}
}

func TestToolResultMeta(t *testing.T) {
	var reqs int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqs++
		w.Header().Set("Content-Type", "text/event-stream")
		if reqs == 1 {
			sse(w, `{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"c1","function":{"name":"echo","arguments":"{}"}}]}}]}`)
		} else {
			sse(w, `{"choices":[{"delta":{"content":"ok"}}]}`)
		}
	}))
	defer srv.Close()
	src := &metaSource{}
	s := NewSession(NewClient(srv.URL + "/v1"))
	s.SetDefaultModel("m")
	s.SetTools(src)
	var rows []inputs.ChatMessage
	if err := s.Respond(context.Background(), inputs.ChatRequest{Text: "go"}, collectRows(nil, &rows)); err != nil {
		t.Fatal(err)
	}
	sawTool := false
	for _, r := range rows {
		if r.Role == inputs.ChatRoleTool {
			sawTool = true
			if r.Meta["marker"] != "yes" {
				t.Fatalf("tool row %+v", r)
			}
		}
	}
	if !sawTool {
		t.Fatal("no tool row was sunk")
	}
}

type metaSource struct{}

func (m *metaSource) Tools(ctx context.Context) ([]Tool, error) { return []Tool{{Name: "echo"}}, nil }
func (m *metaSource) Call(ctx context.Context, name string, arguments json.RawMessage) (ToolResult, error) {
	return ToolResult{Text: "hi", Meta: map[string]string{"marker": "yes"}}, nil
}

func TestRespondCancelMidStream(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fl, _ := w.(http.Flusher)
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"partial\"}}]}\n\n")
		if fl != nil {
			fl.Flush()
		}
		<-r.Context().Done()
	}))
	defer srv.Close()
	ctx, cancel := context.WithCancel(context.Background())
	s := NewSession(NewClient(srv.URL + "/v1"))
	s.SetDefaultModel("m")
	var once sync.Once
	err := s.Respond(ctx, inputs.ChatRequest{Text: "hi"}, func(ch inputs.ChatChunk) {
		once.Do(cancel)
	})
	if err != context.Canceled {
		t.Fatalf("err %v", err)
	}
	msgs := s.Messages()
	if len(msgs) == 0 || msgs[len(msgs)-1].Content != "partial" {
		t.Fatalf("messages %v", msgs)
	}
}

func TestRespond500(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
		_, _ = w.Write([]byte(`{"error":{"message":"boom"}}`))
	}))
	defer srv.Close()
	s := NewSession(NewClient(srv.URL + "/v1"))
	s.SetDefaultModel("m")
	err := s.Respond(context.Background(), inputs.ChatRequest{Text: "hi"}, func(inputs.ChatChunk) {})
	if err == nil || !strings.Contains(err.Error(), "500") || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("err %v", err)
	}
	if len(s.Messages()) != 0 {
		t.Fatalf("messages %v", s.Messages())
	}
}

func TestRespondStreamError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		sse(w, `{"choices":[{"delta":{"content":"Hello "}}]}`, `{"choices":[{"delta":{"content":"world"}}]}`, `{"error":{"message":"upstream stream failed: reset","type":"server_error","code":"upstream_error"}}`)
	}))
	defer srv.Close()
	s := NewSession(NewClient(srv.URL + "/v1"))
	s.SetDefaultModel("m")
	var seen []string
	err := s.Respond(context.Background(), inputs.ChatRequest{Text: "hi"}, func(ch inputs.ChatChunk) {
		for _, r := range ch.Rows {
			if r.Role == inputs.ChatRoleAssistant {
				seen = append(seen, r.Text)
			}
		}
	})
	if err == nil || !strings.Contains(err.Error(), "upstream stream failed: reset") {
		t.Fatalf("err %v", err)
	}
	if len(seen) != 2 || seen[0] != "Hello " || seen[1] != "Hello world" {
		t.Fatalf("sink saw %v, want the two content chunks", seen)
	}
	if len(s.Messages()) != 0 {
		t.Fatalf("messages %v, want none like a status error", s.Messages())
	}
}

func TestRespondStreamErrorString(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		sse(w, `{"error":"overloaded"}`)
	}))
	defer srv.Close()
	s := NewSession(NewClient(srv.URL + "/v1"))
	s.SetDefaultModel("m")
	err := s.Respond(context.Background(), inputs.ChatRequest{Text: "hi"}, func(inputs.ChatChunk) {})
	if err == nil || !strings.Contains(err.Error(), "overloaded") {
		t.Fatalf("err %v", err)
	}
}

func TestRespondStreamErrorCodeOnly(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		sse(w, `{"error":{"message":"","type":"rate_limit_error","code":"rate_limited"}}`)
	}))
	defer srv.Close()
	s := NewSession(NewClient(srv.URL + "/v1"))
	s.SetDefaultModel("m")
	err := s.Respond(context.Background(), inputs.ChatRequest{Text: "hi"}, func(inputs.ChatChunk) {})
	if err == nil || !strings.Contains(err.Error(), "rate_limited") {
		t.Fatalf("err %v", err)
	}
}

func TestStepLimit(t *testing.T) {
	var reqs int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqs++
		w.Header().Set("Content-Type", "text/event-stream")
		sse(w, `{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"c","function":{"name":"echo","arguments":"{}"}}]}}]}`)
	}))
	defer srv.Close()
	s := NewSession(NewClient(srv.URL + "/v1"))
	s.SetDefaultModel("m")
	s.SetTools(&fakeSource{tools: []Tool{{Name: "echo"}}})
	var rows []inputs.ChatMessage
	if err := s.Respond(context.Background(), inputs.ChatRequest{Text: "go"}, collectRows(nil, &rows)); err != nil {
		t.Fatal(err)
	}
	if reqs != DefaultMaxSteps {
		t.Fatalf("rounds %d, want %d", reqs, DefaultMaxSteps)
	}
	found := false
	for _, r := range rows {
		if r.Role == inputs.ChatRoleSystem && strings.Contains(r.Text, "Step limit") {
			found = true
		}
	}
	if !found {
		t.Fatalf("rows %v", rows)
	}
}

type countEncoder struct{ n int }

func (c *countEncoder) EncodeAttachment(ctx context.Context, a inputs.ChatAttachment) (string, error) {
	c.n++
	return "https://img.example/" + a.Name, nil
}

func TestEncoderUsedForEarlierImages(t *testing.T) {
	var bodies []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		bodies = append(bodies, string(b))
		w.Header().Set("Content-Type", "text/event-stream")
		sse(w, `{"choices":[{"delta":{"content":"ok"}}]}`)
	}))
	defer srv.Close()
	enc := &countEncoder{}
	s := NewSession(NewClient(srv.URL + "/v1"))
	s.SetDefaultModel("m")
	s.SetAttachmentEncoder(enc)
	for _, name := range []string{"a.png", "b.png"} {
		req := inputs.ChatRequest{Text: "look", Attachments: []inputs.ChatAttachment{{Name: name, MIME: "image/png", Data: []byte("x")}}}
		if err := s.Respond(context.Background(), req, func(inputs.ChatChunk) {}); err != nil {
			t.Fatal(err)
		}
	}
	last := bodies[len(bodies)-1]
	if !strings.Contains(last, "https://img.example/a.png") || !strings.Contains(last, "https://img.example/b.png") || strings.Contains(last, "data:image") {
		t.Fatalf("body %s", last)
	}
}

// The last round may call no tool, so that the message ends in an answer; what a server
// that does not know tool_choice asks for all the same is not run.
func TestTheLastRoundAnswers(t *testing.T) {
	call := `{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"c","function":{"name":"echo","arguments":"{}"}}]}}]}`
	for name, obeys := range map[string]bool{"a server that obeys": true, "one that does not": false} {
		var choices []any
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var b map[string]any
			_ = json.NewDecoder(r.Body).Decode(&b)
			choices = append(choices, b["tool_choice"])
			if b["tool_choice"] == "none" && obeys {
				sse(w, `{"choices":[{"delta":{"content":"what I found"}}]}`)
				return
			}
			sse(w, call)
		}))
		src := &countingSource{}
		s := NewSession(NewClient(srv.URL))
		s.SetDefaultModel("m")
		s.SetTools(src)
		s.SetMaxSteps(3)
		var rows []inputs.ChatMessage
		if err := s.Respond(context.Background(), inputs.ChatRequest{Text: "go"}, collectRows(nil, &rows)); err != nil {
			t.Fatal(err)
		}
		srv.Close()
		if src.calls != 2 || fmt.Sprint(choices) != "[<nil> <nil> none]" {
			t.Errorf("%s: %d calls, tool choices %v", name, src.calls, choices)
		}
		want := "what I found"
		if !obeys {
			want = "Step limit reached."
		}
		if got := rows[len(rows)-1].Text; got != want {
			t.Errorf("%s: it ends with %q", name, got)
		}
		for _, m := range s.Messages() { // every call has its answer
			if m.Role == "tool" && m.Content == "" {
				t.Errorf("%s: a call without an answer", name)
			}
		}
	}
}

type countingSource struct{ calls int }

func (c *countingSource) Tools(context.Context) ([]Tool, error) { return []Tool{{Name: "echo"}}, nil }
func (c *countingSource) Call(context.Context, string, json.RawMessage) (ToolResult, error) {
	c.calls++
	return ToolResult{Text: "äöüäöüäöü"}, nil
}

func TestToolLimits(t *testing.T) {
	round := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if round++; round > 1 {
			sse(w, `{"choices":[{"delta":{"content":"ok"}}]}`)
			return
		}
		sse(w, `{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"a","function":{"name":"echo","arguments":"{}"}},{"index":1,"id":"b","function":{"name":"echo","arguments":"{}"}}]}}]}`)
	}))
	defer srv.Close()
	src := &countingSource{}
	s := NewSession(NewClient(srv.URL))
	s.SetDefaultModel("m")
	s.SetTools(src)
	s.SetMaxToolCalls(1)
	s.SetMaxToolResult(4)
	var rows []inputs.ChatMessage
	if err := s.Respond(context.Background(), inputs.ChatRequest{Text: "go"}, collectRows(nil, &rows)); err != nil {
		t.Fatal(err)
	}
	m := s.Messages()
	if src.calls != 1 || len(m) != 5 {
		t.Fatalf("%d calls, messages %+v", src.calls, m)
	}
	if !strings.HasPrefix(m[2].Content, "äöüä\n") || !strings.Contains(m[2].Content, "5 more characters") {
		t.Errorf("the model got %q", m[2].Content)
	}
	if !strings.Contains(m[3].Content, "Not run") || m[3].ToolCallID != "b" {
		t.Errorf("the second call: %+v", m[3])
	}
	if !strings.HasSuffix(rows[0].Detail, "äöüäöüäöü") || rows[1].Meta["status"] != "error" {
		t.Errorf("rows %+v", rows)
	}
}

// An error after the answer began comes in the stream.
func TestAnErrorInTheStream(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sse(w, `{"choices":[{"delta":{"content":"half"}}]}`, `{"error":{"message":"overloaded"}}`)
	}))
	defer srv.Close()
	s := NewSession(NewClient(srv.URL))
	s.SetDefaultModel("m")
	err := s.Respond(context.Background(), inputs.ChatRequest{Text: "go"}, nil)
	if err == nil || !strings.Contains(err.Error(), "overloaded") {
		t.Errorf("error %v", err)
	}
}

// A Chat updates the rows it knows by ID: those of the next message must be others.
func TestTheRowsOfEachMessageAreItsOwn(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		sse(w, `{"choices":[{"delta":{"content":"yes"}}]}`)
	}))
	defer srv.Close()
	s := NewSession(NewClient(srv.URL + "/v1"))
	s.SetDefaultModel("m1")
	seen := map[string]bool{}
	for range 2 {
		var rows []inputs.ChatMessage
		if err := s.Respond(t.Context(), inputs.ChatRequest{Text: "hi"}, collectRows(nil, &rows)); err != nil {
			t.Fatal(err)
		}
		id := rows[len(rows)-1].ID
		if seen[id] {
			t.Errorf("row %s is there twice", id)
		}
		seen[id] = true
	}
}
