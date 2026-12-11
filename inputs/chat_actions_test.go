package inputs

import (
	"context"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/action"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

func mustDeclareAction(t *testing.T, r *action.Registry, a action.Action) {
	t.Helper()
	if err := r.Declare(a); err != nil {
		t.Fatalf("Declare %q: %v", a.ID, err)
	}
}

func chatMenuLabels(c *Chat) []string {
	if c.completeMenu == nil {
		return nil
	}
	out := make([]string, 0, len(c.completeMenu.Items))
	for _, it := range c.completeMenu.Items {
		out = append(out, it.Label)
	}
	return out
}

// The popup lists an action with its usage, hides one with no enabled
// handler, and prefers the action over a same-named supplied item.
func TestChat_ActionsListWithUsageAndPreferOverSupplied(t *testing.T) {
	installChatTheme(t)
	installPopupLayer(t)
	c := NewChat("chat")
	r := action.New()
	mustDeclareAction(t, r, action.Action{
		ID:    "save",
		Label: "Save file",
		Params: []action.Param{
			{Name: "file", Required: true, Type: catalog.FieldString},
			{Name: "mode", Required: false, Type: catalog.FieldString},
		},
	})
	mustDeclareAction(t, r, action.Action{ID: "ghost", Label: "Ghost"})
	if _, err := r.Handle(nil, "save", action.Handler{
		Run: func(ctx context.Context, args action.Args) (action.Result, error) {
			return action.Result{}, nil
		},
	}); err != nil {
		t.Fatal(err)
	}
	c.SetActions(r)
	c.SetCompletionItems([]CompletionItem{
		{Name: "save", Usage: "/save supplied"},
		{Name: "extra", Usage: "/extra"},
	})

	c.input.SetText("/")
	if c.completeMenu == nil || !c.completeMenu.IsOpen() {
		t.Fatal("popup did not open for / with actions + supplied items")
	}
	labels := chatMenuLabels(c)
	if len(labels) != 2 {
		t.Fatalf("popup rows = %q, want 2 (save action + extra)", labels)
	}
	// Action row first, with usage built from parameters: required bare,
	// optional in square brackets.
	if labels[0] != "/save file [mode]" {
		t.Fatalf("action row = %q, want %q", labels[0], "/save file [mode]")
	}
	if labels[1] != "/extra" {
		t.Fatalf("supplied row = %q, want %q", labels[1], "/extra")
	}
	for _, l := range labels {
		if l == "/save supplied" {
			t.Fatal("supplied duplicate of action name listed; want action only")
		}
		if strings.Contains(l, "ghost") {
			t.Fatalf("unhandled action listed: %q", l)
		}
	}

	// Disabled handler hides the action too.
	r2 := action.New()
	mustDeclareAction(t, r2, action.Action{ID: "off", Label: "Off"})
	if _, err := r2.Handle(nil, "off", action.Handler{
		Run:     func(ctx context.Context, args action.Args) (action.Result, error) { return action.Result{}, nil },
		Enabled: func() bool { return false },
	}); err != nil {
		t.Fatal(err)
	}
	c2 := NewChat("chat2")
	c2.SetActions(r2)
	c2.input.SetText("/")
	if c2.completeMenu != nil && c2.completeMenu.IsOpen() {
		t.Fatalf("popup open for disabled-only action: %q", chatMenuLabels(c2))
	}
}

// The list follows registry changes without retyping.
func TestChat_ActionsRebuildOnRegistryChange(t *testing.T) {
	installChatTheme(t)
	installPopupLayer(t)
	c := NewChat("chat")
	r := action.New()
	mustDeclareAction(t, r, action.Action{ID: "one", Label: "One"})
	if _, err := r.Handle(nil, "one", action.Handler{
		Run: func(ctx context.Context, args action.Args) (action.Result, error) { return action.Result{}, nil },
	}); err != nil {
		t.Fatal(err)
	}
	c.SetActions(r)
	c.input.SetText("/")
	if n := c.completeMenu.MatchCount(); n != 1 {
		t.Fatalf("MatchCount = %d, want 1", n)
	}
	mustDeclareAction(t, r, action.Action{ID: "two", Label: "Two"})
	if _, err := r.Handle(nil, "two", action.Handler{
		Run: func(ctx context.Context, args action.Args) (action.Result, error) { return action.Result{}, nil },
	}); err != nil {
		t.Fatal(err)
	}
	if n := c.completeMenu.MatchCount(); n != 2 {
		t.Fatalf("MatchCount after declare+handle = %d, want 2", n)
	}
	labels := chatMenuLabels(c)
	if labels[0] != "/one" || labels[1] != "/two" {
		t.Fatalf("rows after change = %q, want [/one /two]", labels)
	}
}

// Sending "/id arg" runs the handler with the parsed argument and uses
// neither the service nor Send; busy is never set.
func TestChat_SendRunsLocalAction(t *testing.T) {
	installChatTheme(t)
	installPopupLayer(t)
	c := NewChat("chat")
	r := action.New()
	mustDeclareAction(t, r, action.Action{
		ID:    "greet",
		Label: "Greet",
		Params: []action.Param{
			{Name: "name", Required: true, Type: catalog.FieldString},
		},
	})
	var gotName string
	ran := 0
	if _, err := r.Handle(nil, "greet", action.Handler{
		Run: func(ctx context.Context, args action.Args) (action.Result, error) {
			ran++
			s, _ := args.String("name")
			gotName = s
			return action.Result{Message: "hi " + s}, nil
		},
	}); err != nil {
		t.Fatal(err)
	}
	c.SetActions(r)

	svc := newFakeService(nil)
	c.SetService(svc)
	var sent []ChatSubmission
	c.SubscribeSend(func(sub ChatSubmission) { sent = append(sent, sub) })

	sendText(t, c, "/greet bob")

	if ran != 1 || gotName != "bob" {
		t.Fatalf("handler ran %d times with name %q, want 1 with %q", ran, gotName, "bob")
	}
	if len(sent) != 0 {
		t.Fatalf("Send published %d times for local action, want 0", len(sent))
	}
	if n := svc.calls.Load(); n != 0 {
		t.Fatalf("service calls = %d, want 0", n)
	}
	if c.Busy() {
		t.Fatal("busy after local action, want false")
	}
	msgs := c.Messages()
	if len(msgs) != 2 {
		t.Fatalf("messages = %+v, want user echo + system result", msgs)
	}
	if msgs[0].Role != ChatRoleUser || msgs[0].Text != "/greet bob" {
		t.Errorf("echo = %+v, want user %q", msgs[0], "/greet bob")
	}
	if msgs[1].Role != ChatRoleSystem || msgs[1].Text != "hi bob" {
		t.Errorf("result = %+v, want system %q", msgs[1], "hi bob")
	}
	if len(c.sent) == 0 || c.sent[len(c.sent)-1] != "/greet bob" {
		t.Errorf("sent history = %q, want last %q", c.sent, "/greet bob")
	}
	if txt := c.input.Text(); txt != "" {
		t.Errorf("input after local send = %q, want cleared", txt)
	}
}

// A missing required argument shows the usage and runs nothing.
func TestChat_SendMissingRequiredShowsUsage(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	r := action.New()
	mustDeclareAction(t, r, action.Action{
		ID:    "greet",
		Label: "Greet",
		Params: []action.Param{
			{Name: "name", Required: true, Type: catalog.FieldString},
		},
	})
	ran := 0
	if _, err := r.Handle(nil, "greet", action.Handler{
		Run: func(ctx context.Context, args action.Args) (action.Result, error) {
			ran++
			return action.Result{Message: "hi"}, nil
		},
	}); err != nil {
		t.Fatal(err)
	}
	c.SetActions(r)
	var sent []ChatSubmission
	c.SubscribeSend(func(sub ChatSubmission) { sent = append(sent, sub) })

	// "/greet" with an open popup would commit on Enter; drive the send
	// directly to exercise the parse-error path.
	c.input.SetText("/greet")
	c.trySend()

	if ran != 0 {
		t.Fatalf("handler ran %d times on parse error, want 0", ran)
	}
	if len(sent) != 0 {
		t.Fatalf("Send published %d times on parse error, want 0", len(sent))
	}
	msgs := c.Messages()
	if len(msgs) != 2 {
		t.Fatalf("messages = %+v, want echo + usage error", msgs)
	}
	if msgs[0].Role != ChatRoleUser || msgs[0].Text != "/greet" {
		t.Errorf("echo = %+v, want user %q", msgs[0], "/greet")
	}
	if msgs[1].Role != ChatRoleSystem {
		t.Fatalf("second row = %+v, want system", msgs[1])
	}
	if !strings.Contains(msgs[1].Text, "/greet name") {
		t.Errorf("error row = %q, want usage %q", msgs[1].Text, "/greet name")
	}
}

// An unknown "/word" goes down the existing path untouched.
func TestChat_UnknownSlashFallsThrough(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	r := action.New()
	mustDeclareAction(t, r, action.Action{ID: "known", Label: "Known"})
	if _, err := r.Handle(nil, "known", action.Handler{
		Run: func(ctx context.Context, args action.Args) (action.Result, error) { return action.Result{}, nil },
	}); err != nil {
		t.Fatal(err)
	}
	c.SetActions(r)
	var sent []ChatSubmission
	c.SubscribeSend(func(sub ChatSubmission) { sent = append(sent, sub) })

	sendText(t, c, "/unknown foo")

	if len(sent) != 1 || sent[0].Text != "/unknown foo" {
		t.Fatalf("sent = %+v, want one %q", sent, "/unknown foo")
	}
	if len(c.Messages()) != 0 {
		t.Fatalf("messages = %+v, want none (Send path leaves echo to subscriber)", c.Messages())
	}
}

// A chat inside a sealed scope neither lists nor runs an
// application-wide action.
func TestChat_SealedScopeHidesAppAction(t *testing.T) {
	installChatTheme(t)
	installPopupLayer(t)
	c := NewChat("chat")
	scope := core.NewBaseWidget("scope")
	scope.AddChild(c)
	r := action.New()
	mustDeclareAction(t, r, action.Action{ID: "app", Label: "App"})
	if _, err := r.Handle(nil, "app", action.Handler{
		Run: func(ctx context.Context, args action.Args) (action.Result, error) {
			return action.Result{Message: "app ran"}, nil
		},
	}); err != nil {
		t.Fatal(err)
	}
	unseal := r.Seal(scope)
	defer unseal()
	c.SetActions(r)

	c.input.SetText("/")
	if c.completeMenu != nil && c.completeMenu.IsOpen() {
		t.Fatalf("sealed popup open: %q, want closed (no app action)", chatMenuLabels(c))
	}

	var sent []ChatSubmission
	c.SubscribeSend(func(sub ChatSubmission) { sent = append(sent, sub) })
	sendText(t, c, "/app")

	if len(sent) != 1 || sent[0].Text != "/app" {
		t.Fatalf("sealed send = %+v, want fall-through %q", sent, "/app")
	}
	for _, m := range c.Messages() {
		if m.Role == ChatRoleSystem && m.Text == "app ran" {
			t.Fatal("sealed chat ran app-wide action; want fall-through")
		}
	}
}

// The consumer supplier still runs once on the first "/" while action rows
// keep the popup non-empty.
func TestChat_ActionsAndSupplierOnce(t *testing.T) {
	installChatTheme(t)
	installPopupLayer(t)
	c := NewChat("chat")
	r := action.New()
	mustDeclareAction(t, r, action.Action{ID: "local", Label: "Local"})
	if _, err := r.Handle(nil, "local", action.Handler{
		Run: func(ctx context.Context, args action.Args) (action.Result, error) { return action.Result{}, nil },
	}); err != nil {
		t.Fatal(err)
	}
	c.SetActions(r)
	calls := 0
	c.SetCompletionSupplier(func() {
		calls++
		c.SetCompletionItems([]CompletionItem{{Name: "srv", Usage: "/srv"}})
	})

	c.input.SetText("/")
	if calls != 1 {
		t.Fatalf("supplier calls = %d, want 1 on first / with actions present", calls)
	}
	if !c.completeMenu.IsOpen() {
		t.Fatal("popup closed after supplier delivery")
	}
	labels := chatMenuLabels(c)
	if len(labels) != 2 || labels[0] != "/local" || labels[1] != "/srv" {
		t.Fatalf("rows = %q, want [/local /srv]", labels)
	}
	c.input.SetText("/s")
	if calls != 1 {
		t.Fatalf("supplier calls = %d, want no refetch while trigger active", calls)
	}
}
