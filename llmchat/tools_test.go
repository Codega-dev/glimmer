package llmchat

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/ricochet2200/glimmer/action"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

type fakeSource struct {
	tools  []Tool
	called map[string]bool
}

func (f *fakeSource) Tools(ctx context.Context) ([]Tool, error) { return f.tools, nil }
func (f *fakeSource) Call(ctx context.Context, name string, arguments json.RawMessage) (ToolResult, error) {
	if f.called == nil {
		f.called = map[string]bool{}
	}
	f.called[name] = true
	return ToolResult{Text: "ok " + name}, nil
}

func TestCombineFirstWins(t *testing.T) {
	a := &fakeSource{tools: []Tool{{Name: "x"}, {Name: "a"}}}
	b := &fakeSource{tools: []Tool{{Name: "x"}, {Name: "b"}}}
	c := Combine(a, b)
	ts, err := c.Tools(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(ts) != 3 {
		t.Fatalf("tools %v", ts)
	}
	// Call x must reach a, not b.
	if _, err := c.Call(context.Background(), "x", nil); err != nil {
		t.Fatal(err)
	}
	if !a.called["x"] || b.called["x"] {
		t.Errorf("a.called=%v b.called=%v", a.called, b.called)
	}
}

func TestOnlyHidden(t *testing.T) {
	src := &fakeSource{tools: []Tool{{Name: "file_read"}, {Name: "file_write"}, {Name: "shell"}}}
	o := Only(src, "file_*")
	ts, _ := o.Tools(context.Background())
	if len(ts) != 2 {
		t.Fatalf("tools %v", ts)
	}
	res, err := o.Call(context.Background(), "shell", nil)
	if err != nil || !res.IsError {
		t.Fatalf("res %+v err %v", res, err)
	}
	if res.Text != "unknown tool shell: it is not in this session's tool list" {
		t.Errorf("text %q", res.Text)
	}
	if src.called["shell"] {
		t.Error("reached underlying source")
	}
}

func TestOnlyNoPatterns(t *testing.T) {
	o := Only(&fakeSource{tools: []Tool{{Name: "x"}}})
	ts, _ := o.Tools(context.Background())
	if len(ts) != 0 {
		t.Fatalf("tools %v", ts)
	}
}

func TestActionSource(t *testing.T) {
	reg := action.New()
	_ = reg.Declare(action.Action{
		ID: "file.save", Label: "Save file", Doc: "Save the current file",
		Params: []action.Param{{Name: "path", Label: "Path", Type: catalog.FieldString, Required: true}},
	})
	_, _ = reg.Handle(nil, "file.save", action.Handler{Run: func(ctx context.Context, args action.Args) (action.Result, error) {
		v, _ := args.String("path")
		return action.Result{Message: "saved " + v}, nil
	}})
	ran := false
	src := NewActionSource(reg, core.NewBaseWidget("root"), func(run func()) {
		ran = true
		run()
	})
	ts, err := src.Tools(context.Background())
	if err != nil || len(ts) != 1 {
		t.Fatalf("tools %v err %v", ts, err)
	}
	if ts[0].Name != "file_save" || !ts[0].NeedsApproval {
		t.Errorf("tool %+v", ts[0])
	}
	if ts[0].Description != "Save file\nSave the current file" {
		t.Errorf("desc %q", ts[0].Description)
	}
	res, err := src.Call(context.Background(), "file_save", json.RawMessage(`{"path":"a.txt"}`))
	if err != nil || !ran || res.Text != "saved a.txt" {
		t.Fatalf("res %+v ran=%v err=%v", res, ran, err)
	}
}

func TestActionSourceUnderscoreID(t *testing.T) {
	reg := action.New()
	_ = reg.Declare(action.Action{ID: "file_save", Label: "Save", Doc: "Save"})
	_, _ = reg.Handle(nil, "file_save", action.Handler{Run: func(ctx context.Context, args action.Args) (action.Result, error) {
		return action.Result{Message: "saved"}, nil
	}})
	src := NewActionSource(reg, core.NewBaseWidget("root"), func(run func()) { run() })
	res, err := src.Call(context.Background(), "file_save", json.RawMessage(`{}`))
	if err != nil || res.IsError || res.Text != "saved" {
		t.Fatalf("res %+v err %v", res, err)
	}
}
