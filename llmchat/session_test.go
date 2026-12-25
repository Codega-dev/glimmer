package llmchat

import (
	"context"
	"encoding/json"
	"fmt"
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
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		reqs++
		n := reqs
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
	if err := s.Respond(context.Background(), inputs.ChatRequest{Text: "go"}, collectRows(nil, &rows)); err != nil {
		t.Fatal(err)
	}
	if asked != 1 || !src.called["echo"] {
		t.Fatalf("asked=%d called=%v", asked, src.called)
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
	for _, r := range rows {
		if r.Role == inputs.ChatRoleTool && r.Meta["marker"] != "yes" {
			t.Fatalf("tool row %+v", r)
		}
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

func TestStepLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
