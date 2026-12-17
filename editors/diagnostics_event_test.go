package editors

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
)

// pump runs Update until cond holds or the deadline passes.
func pump(t *testing.T, e *Editor, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for the validators")
		}
		e.Update()
		time.Sleep(time.Millisecond)
	}
}

func wholeFileValidator(context.Context, Node) []Diagnostic {
	return []Diagnostic{{Severity: SeverityError, Message: "front matter is broken", WholeFile: true}}
}

func TestDiagnosticsChanged_ValidateNowFiresOnce(t *testing.T) {
	e := NewEditorFromSource("e", "hello \nworld", PlainTextFlavor{})
	defer e.Close()
	e.AddValidator(trailingWhitespaceValidator)
	var got [][]Diagnostic
	unsub := e.SubscribeDiagnosticsChanged(func(d []Diagnostic) { got = append(got, d) })
	e.ValidateNow()
	if len(got) != 1 || len(got[0]) != 1 {
		t.Fatalf("events %v, want one with one diagnostic", got)
	}
	unsub()
	e.ValidateNow()
	if len(got) != 1 {
		t.Fatal("an unsubscribed handler still fired")
	}
}

func TestDiagnosticsChanged_WholeFileAndMetaKeyAreIncluded(t *testing.T) {
	e := NewEditorFromSource("e", "hello", PlainTextFlavor{})
	defer e.Close()
	e.AddValidator(wholeFileValidator)
	e.AddValidator(func(context.Context, Node) []Diagnostic {
		return []Diagnostic{{Severity: SeverityWarning, Message: "Title: missing", MetaKey: "title"}}
	})
	var got []Diagnostic
	e.SubscribeDiagnosticsChanged(func(d []Diagnostic) { got = d })
	e.ValidateNow()
	if len(got) != 2 || !got[0].WholeFile || got[1].MetaKey != "title" {
		t.Fatalf("event carried %+v, want the whole-file and the MetaKey diagnostic", got)
	}
	for _, d := range got {
		if d.InBody() {
			t.Errorf("%q is not a body diagnostic", d.Message)
		}
	}
	if n := len(e.DiagnosticsAt(Position{NodeID: LeavesInOrder(e.Doc)[0].NodeID()})); n != 0 {
		t.Errorf("DiagnosticsAt found %d positionless diagnostics", n)
	}
}

func TestDiagnosticsChanged_AsyncOncePerResultNotForCancelledRuns(t *testing.T) {
	e := NewEditorFromSource("e", "hello", PlainTextFlavor{})
	defer e.Close()
	release := make(chan struct{})
	var runs, cancelled atomic.Int32
	e.AddValidator(func(ctx context.Context, root Node) []Diagnostic {
		n := runs.Add(1)
		if n == 1 { // the first run is slow and gets superseded
			select {
			case <-ctx.Done():
				cancelled.Add(1)
				return nil
			case <-release:
			}
		}
		return []Diagnostic{{Severity: SeverityError, Message: "async", WholeFile: true}}
	})
	var events atomic.Int32
	var last []Diagnostic
	e.SubscribeDiagnosticsChanged(func(d []Diagnostic) { events.Add(1); last = d })

	typeAtEnd(e, "a")
	for i := 0; i < debounceFrames+1; i++ {
		e.Update()
	}
	pump(t, e, func() bool { return runs.Load() >= 1 })
	// A newer edit cancels the slow run before it reports.
	typeAtEnd(e, "b")
	pump(t, e, func() bool { return cancelled.Load() == 1 })
	for i := 0; i < debounceFrames+1; i++ {
		e.Update()
	}
	pump(t, e, func() bool { return events.Load() >= 1 })
	// Let any straggler arrive; there must still be exactly one event.
	for i := 0; i < 50; i++ {
		e.Update()
		time.Sleep(time.Millisecond)
	}
	if events.Load() != 1 {
		t.Fatalf("%d events, want exactly 1 (cancelled run is silent)", events.Load())
	}
	if len(last) != 1 || last[0].Message != "async" || !last[0].WholeFile {
		t.Fatalf("event carried %+v", last)
	}
	if len(e.Diagnostics) != 1 {
		t.Fatalf("Diagnostics %+v", e.Diagnostics)
	}
}

func TestActivateDiagnostic_BodyMovesTheCaret(t *testing.T) {
	e := NewEditorFromSource("e", "abc \nxyz", PlainTextFlavor{})
	defer e.Close()
	e.AddValidator(trailingWhitespaceValidator)
	e.ValidateNow()
	if !e.ActivateDiagnostic(e.Diagnostics[0]) {
		t.Fatal("body diagnostic not activated")
	}
	if got := e.Selection.Focus; got != e.Diagnostics[0].Range.Start(e.Doc) {
		t.Errorf("caret at %+v, want the diagnostic start", got)
	}
	if e.ActivateDiagnostic(Diagnostic{WholeFile: true}) {
		t.Error("a whole-file diagnostic has nowhere to go")
	}
}

func TestActivateDiagnostic_MetaKeyOpensThePanelAndFocusesTheField(t *testing.T) {
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	defer dispatch.SetActiveDispatcher(prev)
	p, ed := newForm(t, "---\ntitle: One\n---\nBody")
	p.SetExpanded(false)
	if p.Expanded() {
		t.Fatal("panel should start collapsed")
	}
	if !ed.ActivateDiagnostic(Diagnostic{MetaKey: "owner", Severity: SeverityError, Message: "Owner: bad"}) {
		t.Fatal("MetaKey diagnostic not activated")
	}
	if !p.Expanded() {
		t.Error("panel did not open")
	}
	owner := p.FieldWidget("owner").(*inputs.TextInput)
	if d.Focused() != owner {
		t.Errorf("focus on %T, want the owner field", d.Focused())
	}
	// A second key moves focus.
	ed.ActivateDiagnostic(Diagnostic{MetaKey: "title"})
	if d.Focused() != p.FieldWidget("title") {
		t.Errorf("focus on %T, want the title field", d.Focused())
	}
}

func TestActivateDiagnostic_YAMLViewFocusesTheText(t *testing.T) {
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	defer dispatch.SetActiveDispatcher(prev)
	p, ed := newForm(t, "---\ntitle: One\n---\nBody")
	p.SetYAMLView(true)
	ed.ActivateDiagnostic(Diagnostic{MetaKey: "title"})
	if d.Focused() != p.yaml {
		t.Errorf("focus on %T, want the YAML text", d.Focused())
	}
}

func TestActivateDiagnostic_UnknownKeyAndRebindStopsListening(t *testing.T) {
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	defer dispatch.SetActiveDispatcher(prev)
	p, ed := newForm(t, "---\ntitle: One\n---\nBody")
	if p.FocusField("nope") {
		t.Error("an unknown key has no field to focus")
	}
	p.Bind(nil)
	p.SetExpanded(false)
	ed.ActivateDiagnostic(Diagnostic{MetaKey: "title"})
	if p.Expanded() {
		t.Error("an unbound panel must ignore the editor's diagnostics")
	}
}
