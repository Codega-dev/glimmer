package editors

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// pillSource has a front-matter block and two body paragraphs.
const pillSource = "---\ntitle: Garden\n---\nalpha\n\nbeta\n"

// pillEditor is an editor over pillSource whose only validator returns diags
// each run, with body diagnostics placed on the paragraphs named by their
// text: a diagnostic whose Message starts with "alpha" or "beta" gets that
// leaf as its range.
func pillEditor(t *testing.T, diags func() []Diagnostic) *Editor {
	t.Helper()
	ed := metaEditor(pillSource)
	t.Cleanup(ed.Close)
	ed.AddValidator(func(_ context.Context, root Node) []Diagnostic {
		out := diags()
		for i := range out {
			if !out[i].InBody() {
				continue
			}
			for _, leaf := range LeavesInOrder(root) {
				if strings.HasPrefix(out[i].Message, leaf.Text()) && leaf.Text() != "" {
					out[i].Range = Range{
						Anchor: Position{NodeID: leaf.NodeID()},
						Focus:  Position{NodeID: leaf.NodeID(), Offset: 1},
					}
				}
			}
		}
		return out
	})
	return ed
}

func errD(msg string) Diagnostic  { return Diagnostic{Severity: SeverityError, Message: msg} }
func warnD(msg string) Diagnostic { return Diagnostic{Severity: SeverityWarning, Message: msg} }

// pillDispatcher installs a dispatcher with a popup layer for the test.
func pillDispatcher(t *testing.T) *dispatch.Dispatcher {
	t.Helper()
	d := dispatch.NewDispatcher()
	d.AttachPopupLayer(popup.NewLayer())
	prev := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	return d
}

func layoutPill(p *DiagnosticsPill) {
	p.Measure(render.Constraints{MaxW: 480, MaxH: 200})
	p.Layout(render.Rect{X: 20, Y: 20, W: 300, H: 40})
}

func TestDiagnosticsPill_CountFollowsTheEditor(t *testing.T) {
	cur := []Diagnostic{}
	ed := pillEditor(t, func() []Diagnostic { return append([]Diagnostic(nil), cur...) })
	p := NewDiagnosticsPill("dp")
	p.Bind(ed)
	if p.IsVisible() || p.Text() != "" {
		t.Fatal("a pill with nothing to show must be hidden")
	}
	cur = []Diagnostic{errD("alpha is wrong"), errD("beta is wrong"), warnD("beta is odd")}
	ed.ValidateNow()
	if !p.IsVisible() || p.Text() != "2 errors, 1 warning" || p.Errors() != 2 || p.Warnings() != 1 {
		t.Fatalf("pill shows %q (%d, %d)", p.Text(), p.Errors(), p.Warnings())
	}
	cur = []Diagnostic{warnD("beta is odd"), warnD("alpha is odd")}
	ed.ValidateNow()
	if p.Text() != "2 warnings" {
		t.Fatalf("text %q, want 2 warnings", p.Text())
	}
	cur = []Diagnostic{errD("alpha is wrong")}
	ed.ValidateNow()
	if p.Text() != "1 error" {
		t.Fatalf("text %q, want 1 error", p.Text())
	}
	cur = nil
	ed.ValidateNow()
	if p.IsVisible() {
		t.Fatal("the pill must hide when the problems are gone")
	}
}

func TestDiagnosticsPill_ToneFollowsSeverity(t *testing.T) {
	cur := []Diagnostic{warnD("beta is odd")}
	ed := pillEditor(t, func() []Diagnostic { return cur })
	p := NewDiagnosticsPill("dp")
	p.Bind(ed)
	ed.ValidateNow()
	if p.count.Fill.Token != theme.ColorWarningContainer || p.count.TextColor.Token != theme.ColorOnWarningContainer {
		t.Fatalf("warnings only: fill %v text %v", p.count.Fill.Token, p.count.TextColor.Token)
	}
	cur = []Diagnostic{warnD("beta is odd"), errD("alpha is wrong")}
	ed.ValidateNow()
	if p.count.Fill.Token != theme.ColorErrorContainer || p.count.TextColor.Token != theme.ColorOnErrorContainer {
		t.Fatalf("with an error: fill %v text %v", p.count.Fill.Token, p.count.TextColor.Token)
	}
}

func TestDiagnosticsPill_InfoAndHintsAreNeitherCountedNorListed(t *testing.T) {
	cur := []Diagnostic{
		{Severity: SeverityInfo, Message: "alpha is fine"},
		{Severity: SeverityHint, Message: "beta is fine"},
		errD("alpha is wrong"),
	}
	ed := pillEditor(t, func() []Diagnostic { return cur })
	p := NewDiagnosticsPill("dp")
	p.Bind(ed)
	ed.ValidateNow()
	if p.Text() != "1 error" || len(p.Entries()) != 1 || len(p.menu.Items) != 1 {
		t.Fatalf("text %q, %d entries, %d rows", p.Text(), len(p.Entries()), len(p.menu.Items))
	}
}

func TestDiagnosticsPill_ListOrderAndWhere(t *testing.T) {
	cur := []Diagnostic{
		warnD("beta is odd"),
		errD("beta is wrong"),
		{Severity: SeverityError, Message: "Title is required.", MetaKey: "title"},
		{Severity: SeverityError, Message: "Front matter is broken.", WholeFile: true},
		{Severity: SeverityError, Message: "alpha is wrong", Source: "links"},
		{Severity: SeverityWarning, Message: "Unknown key.", MetaKey: "zzz"},
	}
	ed := pillEditor(t, func() []Diagnostic { return cur })
	p := NewDiagnosticsPill("dp")
	p.SetFieldLabels(map[string]string{"title": "Title"})
	p.Bind(ed)
	ed.ValidateNow()
	want := []struct{ label, detail string }{
		{"Front matter is broken.", "Whole file"},
		{"Title is required.", "Page settings · Title"},
		{"alpha is wrong", "links"},
		{"beta is wrong", "In the text"},
		{"Unknown key.", "Page settings · zzz"},
		{"beta is odd", "In the text"},
	}
	if len(p.menu.Items) != len(want) {
		t.Fatalf("%d rows, want %d", len(p.menu.Items), len(want))
	}
	for i, w := range want {
		it := p.menu.Items[i]
		if it.Label != w.label || it.Detail != w.detail {
			t.Errorf("row %d is %q / %q, want %q / %q", i, it.Label, it.Detail, w.label, w.detail)
		}
	}
	if p.Errors()+p.Warnings() != len(p.menu.Items) {
		t.Error("the count must equal the number of rows")
	}
}

func TestDiagnosticsPill_PickingARowGoesThere(t *testing.T) {
	d := pillDispatcher(t)
	cur := []Diagnostic{
		{Severity: SeverityError, Message: "Title is required.", MetaKey: "title"},
		{Severity: SeverityError, Message: "Front matter is broken.", WholeFile: true},
		errD("beta is wrong"),
	}
	ed := pillEditor(t, func() []Diagnostic { return cur })
	panel := NewMetaPanel("mp")
	panel.SetSchema(panelSchema())
	panel.Bind(ed)
	p := NewDiagnosticsPill("dp")
	p.Bind(ed)
	ed.ValidateNow()
	byLabel := func(l string) func() {
		for _, it := range p.menu.Items {
			if it.Label == l {
				return it.OnClick
			}
		}
		t.Fatalf("no row %q", l)
		return nil
	}

	byLabel("beta is wrong")()
	if got := ed.Selection.Focus.NodeID; got != ed.Diagnostics[2].Range.Anchor.NodeID {
		t.Errorf("the caret is in node %v, want the beta paragraph", got)
	}
	if dispatch.Focused() != core.Widget(ed) {
		t.Error("a body pick must put focus in the editor")
	}

	before := ed.Selection.Focus
	byLabel("Front matter is broken.")()
	if ed.Selection.Focus != before {
		t.Error("a whole-file row has nowhere to go and must not move the caret")
	}

	panel.Measure(render.Constraints{MaxW: 480, MaxH: 600})
	panel.Layout(render.Rect{W: 480, H: 600})
	byLabel("Title is required.")()
	if !panel.Expanded() {
		t.Error("a metadata pick must open the panel")
	}
	if d.Focused() != panel.FieldWidget("title") {
		t.Errorf("focus is on %T, want the Title field", d.Focused())
	}
}

func TestDiagnosticsPill_NextStepsAndWraps(t *testing.T) {
	pillDispatcher(t)
	cur := []Diagnostic{
		{Severity: SeverityError, Message: "Front matter is broken.", WholeFile: true},
		errD("alpha is wrong"),
		errD("beta is wrong"),
	}
	ed := pillEditor(t, func() []Diagnostic { return cur })
	p := NewDiagnosticsPill("dp")
	p.Bind(ed)
	ed.ValidateNow()
	node := func(i int) string { return ed.Diagnostics[i].Range.Anchor.NodeID }
	at := func() string { return ed.Selection.Focus.NodeID }
	p.Next()
	if at() != node(1) {
		t.Fatalf("first Next at %v, want alpha %v", at(), node(1))
	}
	p.Next()
	if at() != node(2) {
		t.Fatalf("second Next at %v, want beta %v", at(), node(2))
	}
	p.Next()
	if at() != node(1) {
		t.Fatalf("Next must wrap past the whole-file row to alpha, at %v", at())
	}
	ed.ValidateNow()
	p.Next()
	if at() != node(1) {
		t.Error("new diagnostics restart Next at the top")
	}
}

func TestDiagnosticsPill_NextHiddenWhenNothingToGoTo(t *testing.T) {
	cur := []Diagnostic{{Severity: SeverityError, Message: "Front matter is broken.", WholeFile: true}}
	ed := pillEditor(t, func() []Diagnostic { return cur })
	p := NewDiagnosticsPill("dp")
	p.Bind(ed)
	ed.ValidateNow()
	if !p.IsVisible() || p.next.IsVisible() {
		t.Fatalf("pill visible %v, next visible %v: want a lone count", p.IsVisible(), p.next.IsVisible())
	}
	before := ed.Selection.Focus
	p.Next()
	if ed.Selection.Focus != before {
		t.Error("Next with nowhere to go moved the caret")
	}
}

func TestDiagnosticsPill_KeyboardOpensTheListAndPicks(t *testing.T) {
	d := pillDispatcher(t)
	cur := []Diagnostic{errD("alpha is wrong"), errD("beta is wrong")}
	ed := pillEditor(t, func() []Diagnostic { return cur })
	p := NewDiagnosticsPill("dp")
	p.Bind(ed)
	ed.ValidateNow()
	layoutPill(p)

	d.SetFocus(p.count)
	d.SimulateKeyDown(p, core.KeyEnter, 0)
	if !p.ListOpen() {
		t.Fatal("Enter on the pill must open the list")
	}
	d.SimulateKeyDown(p, core.KeyEscape, 0)
	if p.ListOpen() {
		t.Fatal("Escape must close the list")
	}
	d.SetFocus(p.count)
	d.SimulateKeyDown(p, core.KeySpace, 0)
	if !p.ListOpen() {
		t.Fatal("Space on the pill must open the list")
	}
	rb := p.menu.RowBounds(1)
	d.SimulateClick(p, core.MouseButtonLeft, render.ScreenPoint{X: rb.X + rb.W/2, Y: rb.Y + rb.H/2}, 0, time.Now())
	if p.ListOpen() {
		t.Error("picking a row must close the list")
	}
	if ed.Selection.Focus.NodeID != ed.Diagnostics[1].Range.Anchor.NodeID {
		t.Error("picking the second row must move the caret to beta")
	}
}

func TestDiagnosticsPill_RebindDropsTheOldEditor(t *testing.T) {
	cur := []Diagnostic{errD("alpha is wrong")}
	a := pillEditor(t, func() []Diagnostic { return cur })
	b := pillEditor(t, func() []Diagnostic { return nil })
	p := NewDiagnosticsPill("dp")
	p.Bind(a)
	a.ValidateNow()
	p.Bind(b)
	if p.IsVisible() {
		t.Fatal("a pill bound to a clean editor must be hidden")
	}
	a.ValidateNow()
	if p.IsVisible() {
		t.Fatal("the old editor must no longer drive the pill")
	}
	p.Bind(nil)
	b.ValidateNow()
	if p.IsVisible() || len(p.Entries()) != 0 {
		t.Fatal("an unbound pill is hidden")
	}
}
