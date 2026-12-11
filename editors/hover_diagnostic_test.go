package editors

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TestComposeHoverText covers the four ways diagnostics and provider docs
// combine in the hover popup: each alone, both stacked (blank-line separated),
// and both empty.
func TestComposeHoverText(t *testing.T) {
	cases := []struct {
		name, diag, provider, want string
	}{
		{"both empty", "", "", ""},
		{"diag only", "Error: oops", "", "Error: oops"},
		{"provider only", "", "func F()", "func F()"},
		{"both", "Error: oops", "func F()", "Error: oops\n\nfunc F()"},
	}
	for _, c := range cases {
		if got := composeHoverText(c.diag, c.provider); got != c.want {
			t.Errorf("%s: composeHoverText(%q,%q) = %q, want %q",
				c.name, c.diag, c.provider, got, c.want)
		}
	}
}

// TestDiagnosticHoverText_SurfacesMessageAtPosition is the core of the fix:
// the message of a diagnostic covering the hovered position is returned (with
// a severity prefix), and positions outside any diagnostic return "". This is
// the data the popup shows on hover, independent of any HoverProvider.
func TestDiagnosticHoverText_SurfacesMessageAtPosition(t *testing.T) {
	// "abc " — the trailing-space validator flags offsets 3..4.
	e := NewEditorFromSource("e", "abc ", PlainTextFlavor{})
	defer e.Close()
	e.AddValidator(trailingWhitespaceValidator)
	e.ValidateNow()
	leaf := LeavesInOrder(e.Doc)[0]

	over := Position{NodeID: leaf.NodeID(), Offset: 3} // inside the flagged span
	got := e.diagnosticHoverText(over)
	if !strings.Contains(got, "trailing whitespace") {
		t.Errorf("hover over diagnostic: %q does not contain the message", got)
	}
	if !strings.HasPrefix(got, "Info: ") {
		t.Errorf("hover text should carry the severity prefix, got %q", got)
	}

	off := Position{NodeID: leaf.NodeID(), Offset: 0} // before the flagged span
	if got := e.diagnosticHoverText(off); got != "" {
		t.Errorf("hover off the diagnostic should be empty, got %q", got)
	}
}

// A popup showing when the user scrolls, edits, or leaves would float
// over the wrong text: scrolling, mutating, and focus loss all dismiss it,
// matching dismissHover's contract.
func TestHoverPopupDismissesOnScrollMutationFocusLoss(t *testing.T) {
	e := NewEditorFromSource("e", "abc", PlainTextFlavor{})
	defer e.Close()
	e.installHoverState("Warning: unmatched emphasis marker")
	if e.hoverState == nil {
		t.Fatal("setup: hover popup did not install")
	}

	e.scrollByWheelDelta(1)
	if e.hoverState != nil {
		t.Error("scrolling left a hover popup up over moved content")
	}

	e.installHoverState("Warning: unmatched emphasis marker")
	e.refreshAfterMutation()
	if e.hoverState != nil {
		t.Error("editing left a hover popup describing the pre-edit doc")
	}

	e.installHoverState("Warning: unmatched emphasis marker")
	e.OnFocus(&core.FocusEvent{Gained: false})
	if e.hoverState != nil {
		t.Error("focus loss left a hover popup up")
	}
}

// TestDiagnosticHoverText_MultipleStacked verifies that two diagnostics
// covering the same position both surface, newline-joined.
func TestDiagnosticHoverText_MultipleStacked(t *testing.T) {
	e := NewEditorFromSource("e", "abc", PlainTextFlavor{})
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[0]
	span := Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 0},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 3},
	}
	e.Diagnostics = []Diagnostic{
		{Range: span, Severity: SeverityError, Message: "first"},
		{Range: span, Severity: SeverityWarning, Message: "second"},
	}
	got := e.diagnosticHoverText(Position{NodeID: leaf.NodeID(), Offset: 1})
	want := "Error: first\nWarning: second"
	if got != want {
		t.Errorf("stacked diagnostics: got %q, want %q", got, want)
	}
}

// TestMaybeFireHover_NoProvider_ShowsDiagnostic drives the real per-frame hover
// path end to end with no HoverProvider installed: parking the cursor over a
// diagnostic and resting past the idle threshold must raise a popup carrying
// the message. This is the seam the fix opened — previously maybeFireHover
// returned immediately when HoverProvider was nil.
func TestMaybeFireHover_NoProvider_ShowsDiagnostic(t *testing.T) {
	e := NewEditorFromSource("e", "abcdef", PlainTextFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 120})
	leaf := LeavesInOrder(e.Doc)[0]
	e.Diagnostics = []Diagnostic{{
		Range: Range{
			Anchor: Position{NodeID: leaf.NodeID(), Offset: 0},
			Focus:  Position{NodeID: leaf.NodeID(), Offset: 6},
		},
		Severity: SeverityError,
		Message:  "bad token",
	}}
	// Park the cursor over the middle of the flagged text.
	mid := e.pointForPosition(Position{NodeID: leaf.NodeID(), Offset: 3})
	e.noteHoverCursor(mid)
	// Rest long enough to cross the idle threshold.
	for i := 0; i < hoverIdleThreshold+1; i++ {
		e.maybeFireHover()
	}
	if e.hoverState == nil {
		t.Fatal("no hover popup appeared over a diagnostic with no HoverProvider installed")
	}
	if joined := strings.Join(e.hoverState.Lines, "\n"); !strings.Contains(joined, "bad token") {
		t.Errorf("hover popup %q missing the diagnostic message", joined)
	}
}
