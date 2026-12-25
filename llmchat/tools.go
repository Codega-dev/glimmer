package llmchat

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/ricochet2200/glimmer/action"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
)

// Message is one conversation turn as sent to and received from the server.
type Message struct {
	Role       string // system, user, assistant, tool
	Content    string
	Images     []inputs.ChatAttachment
	ToolCalls  []ToolCall
	ToolCallID string
}

// ToolCall is one model-requested tool invocation.
type ToolCall struct {
	ID        string
	Name      string
	Arguments string // raw JSON
}

// Tool describes one callable tool offered to the model.
type Tool struct {
	Name          string
	Description   string
	Parameters    json.RawMessage // JSON schema
	NeedsApproval bool
}

// ToolResult is the outcome of one tool call.
type ToolResult struct {
	Text    string
	IsError bool
	Meta    map[string]string
}

// ToolSource provides the tools a Session may offer and run.
//
// **invariant:** Tools returns the tools in offer order; Call runs the tool
// named, with the model's raw JSON arguments.
type ToolSource interface {
	Tools(ctx context.Context) ([]Tool, error)
	Call(ctx context.Context, name string, arguments json.RawMessage) (ToolResult, error)
}

// Approver decides whether a tool call may run. *inputs.Chat satisfies it.
//
// **invariant:** AwaitApproval returns true only when the person approved.
type Approver interface {
	AwaitApproval(ctx context.Context, p inputs.ChatToolProposal) (bool, error)
}

// AttachmentEncoder turns an attachment into a URL the model can fetch.
// When none is set, image attachments are sent as data: URIs.
//
// **invariant:** EncodeAttachment returns a URL the model can fetch, or an
// error; it is called once per image attachment per request.
type AttachmentEncoder interface {
	EncodeAttachment(ctx context.Context, a inputs.ChatAttachment) (url string, err error)
}

// combinedSource is one ToolSource over several.
type combinedSource struct{ sources []ToolSource }

// Combine merges sources into one; on a name clash the earlier source keeps
// the name and the later tool is left out.
func Combine(sources ...ToolSource) ToolSource {
	return &combinedSource{sources: sources}
}

func (c *combinedSource) Tools(ctx context.Context) ([]Tool, error) {
	var out []Tool
	seen := map[string]bool{}
	for _, s := range c.sources {
		if s == nil {
			continue
		}
		ts, err := s.Tools(ctx)
		if err != nil {
			return nil, err
		}
		for _, t := range ts {
			if seen[t.Name] {
				continue
			}
			seen[t.Name] = true
			out = append(out, t)
		}
	}
	return out, nil
}

func (c *combinedSource) Call(ctx context.Context, name string, arguments json.RawMessage) (ToolResult, error) {
	for _, s := range c.sources {
		if s == nil {
			continue
		}
		ts, err := s.Tools(ctx)
		if err != nil {
			return ToolResult{}, err
		}
		for _, t := range ts {
			if t.Name == name {
				return s.Call(ctx, name, arguments)
			}
		}
	}
	return ToolResult{Text: fmt.Sprintf("unknown tool %s", name), IsError: true}, nil
}

// onlySource filters one source by name patterns.
type onlySource struct {
	src      ToolSource
	patterns []string
}

// Only restricts src to the given patterns: an exact tool name or a prefix
// ending in *. No patterns means no tools.
func Only(src ToolSource, patterns ...string) ToolSource {
	return &onlySource{src: src, patterns: patterns}
}

func (o *onlySource) matches(name string) bool {
	for _, p := range o.patterns {
		if strings.HasSuffix(p, "*") {
			if strings.HasPrefix(name, strings.TrimSuffix(p, "*")) {
				return true
			}
		} else if p == name {
			return true
		}
	}
	return false
}

func (o *onlySource) Tools(ctx context.Context) ([]Tool, error) {
	if o.src == nil || len(o.patterns) == 0 {
		return nil, nil
	}
	ts, err := o.src.Tools(ctx)
	if err != nil {
		return nil, err
	}
	var out []Tool
	for _, t := range ts {
		if o.matches(t.Name) {
			out = append(out, t)
		}
	}
	return out, nil
}

func (o *onlySource) Call(ctx context.Context, name string, arguments json.RawMessage) (ToolResult, error) {
	if o.src == nil || !o.matches(name) {
		return ToolResult{
			Text:    fmt.Sprintf("unknown tool %s: it is not in this session's tool list", name),
			IsError: true,
		}, nil
	}
	// A name matching a pattern but not offered by src still goes through the
	// underlying source only when it is actually listed.
	ts, err := o.src.Tools(ctx)
	if err != nil {
		return ToolResult{}, err
	}
	for _, t := range ts {
		if t.Name == name {
			return o.src.Call(ctx, name, arguments)
		}
	}
	return ToolResult{
		Text:    fmt.Sprintf("unknown tool %s: it is not in this session's tool list", name),
		IsError: true,
	}, nil
}

// actionSource exposes a registry's available actions as tools.
type actionSource struct {
	reg      *action.Registry
	from     core.Widget
	dispatch func(run func())
}

// NewActionSource returns a ToolSource over the actions available from
// widget from in reg. A call runs the action through dispatch, which the
// application implements to run run on the UI goroutine and wait.
func NewActionSource(reg *action.Registry, from core.Widget, dispatch func(run func())) ToolSource {
	return &actionSource{reg: reg, from: from, dispatch: dispatch}
}

func toolNameFor(id string) string { return strings.ReplaceAll(id, ".", "_") }

func (a *actionSource) Tools(ctx context.Context) ([]Tool, error) {
	var out []Tool
	for _, act := range a.reg.Available(a.from) {
		desc := act.Label
		if act.Doc != "" {
			if desc != "" {
				desc += "\n" + act.Doc
			} else {
				desc = act.Doc
			}
		}
		out = append(out, Tool{
			Name:          toolNameFor(act.ID),
			Description:   desc,
			Parameters:    actionParameters(act),
			NeedsApproval: true,
		})
	}
	return out, nil
}

func actionParameters(act action.Action) json.RawMessage {
	props := make(map[string]any, len(act.Params))
	var required []string
	for _, p := range act.Params {
		schema := map[string]any{"type": jsonTypeFor(p.Type)}
		if p.Doc != "" {
			schema["description"] = p.Doc
		}
		if p.Type == catalog.FieldEnum && p.Options != nil {
			var enum []string
			for _, o := range p.Options() {
				if s, ok := o.Value.(string); ok {
					enum = append(enum, s)
				} else {
					enum = append(enum, o.Label)
				}
			}
			if len(enum) > 0 {
				schema["enum"] = enum
			}
		}
		props[p.Name] = schema
		if p.Required {
			required = append(required, p.Name)
		}
	}
	schema := map[string]any{"type": "object", "properties": props}
	if len(required) > 0 {
		schema["required"] = required
	}
	b, err := json.Marshal(schema)
	if err != nil {
		return json.RawMessage(`{"type":"object"}`)
	}
	return b
}

func jsonTypeFor(t catalog.FieldType) string {
	switch t {
	case catalog.FieldBool:
		return "boolean"
	case catalog.FieldInt, catalog.FieldFloat:
		return "number"
	default:
		return "string"
	}
}

func (a *actionSource) Call(ctx context.Context, name string, arguments json.RawMessage) (ToolResult, error) {
	id := strings.ReplaceAll(name, "_", ".")
	// Find the declared action by tool name so args bind by name.
	var act action.Action
	found := false
	for _, av := range a.reg.Available(a.from) {
		if toolNameFor(av.ID) == name {
			act, found = av, true
			break
		}
	}
	if !found {
		return ToolResult{Text: fmt.Sprintf("unknown tool %s", name), IsError: true}, nil
	}
	var raw map[string]any
	if len(arguments) > 0 {
		if err := json.Unmarshal(arguments, &raw); err != nil {
			return ToolResult{Text: fmt.Sprintf("invalid arguments for %s: %v", name, err), IsError: true}, nil
		}
	}
	args, err := action.NewArgs(act, raw)
	if err != nil {
		return ToolResult{Text: err.Error(), IsError: true}, nil
	}
	var result action.Result
	var runErr error
	run := func() {
		result, runErr = a.reg.Run(ctx, a.from, id, args)
	}
	if a.dispatch != nil {
		a.dispatch(run)
	} else {
		run()
	}
	if runErr != nil {
		return ToolResult{Text: runErr.Error(), IsError: true}, nil
	}
	msg := result.Message
	if msg == "" {
		msg = "done"
	}
	return ToolResult{Text: msg}, nil
}
