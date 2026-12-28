package editors

import (
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
)

// panelSchema is an invented schema: a required title, a position with an
// alias, and a read-only record.
func panelSchema() MetaSchema {
	return MetaSchema{Fields: []MetaField{
		{Key: "title", Label: "Title", Type: MetaFieldText, Required: true, Summary: true},
		{Key: "weight", Aliases: []string{"order"}, Label: "Position", Type: MetaFieldNumber, Summary: true},
		{Key: "signed", Label: "Signed", Type: MetaFieldRecord, ReadOnly: true},
	}}
}

// newPanel returns a bound panel over source, laid out at a fixed size.
func newPanel(t *testing.T, src string) (*MetaPanel, *Editor) {
	t.Helper()
	ed := metaEditor(src)
	p := NewMetaPanel("mp")
	p.SetSchema(panelSchema())
	p.SetNewTemplate([]MetaPair{{Key: "title", Value: metaStr("")}})
	p.Bind(ed)
	p.Measure(render.Constraints{MaxW: 480, MaxH: 600})
	p.Layout(render.Rect{X: 0, Y: 0, W: 480, H: 300})
	return p, ed
}

// typeInto focuses the YAML field and types text one rune at a time, as the
// dispatcher would.
func typeInto(t *testing.T, p *MetaPanel, text string) {
	t.Helper()
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	d.SetFocus(p.yaml)
	p.yaml.SetSelection(len([]rune(p.yaml.Text())), len([]rune(p.yaml.Text())))
	for _, r := range text {
		if r == '\n' {
			p.yaml.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
			continue
		}
		p.yaml.OnTextInput(r)
	}
}

func centre(w core.Widget) render.ScreenPoint {
	b := w.Base().Bounds()
	return render.ScreenPoint{X: b.X + b.W/2, Y: b.Y + b.H/2}
}

func TestMetaPanel_ChipCreatesTheBlockAndOneUndoRemovesIt(t *testing.T) {
	p, ed := newPanel(t, "Body only.")
	if !p.add.IsVisible() || p.chevron.IsVisible() {
		t.Fatal("with no block the chip shows and the chevron does not")
	}
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	defer dispatch.SetActiveDispatcher(prev)
	d.SimulateClick(p, core.MouseButtonLeft, centre(p.add), 0, time.Now())

	if MetaOf(ed.Doc) == nil {
		t.Fatalf("chip did not create the block: %q", ed.Source())
	}
	if !strings.HasPrefix(ed.Source(), "---\ntitle: \"\"\n---\n") {
		t.Errorf("template not written: %q", ed.Source())
	}
	if !p.Expanded() || p.add.IsVisible() {
		t.Error("creating the block expands the panel and drops the chip")
	}
	if !ed.Undo() || ed.Source() != "Body only." {
		t.Fatalf("one undo should remove the block, got %q", ed.Source())
	}
	if !p.add.IsVisible() || p.chevron.IsVisible() {
		t.Error("the panel should follow the undo back to the empty state")
	}
}

func TestMetaPanel_SummaryAndCollapse(t *testing.T) {
	p, _ := newPanel(t, "---\ntitle: Garden notes\norder: 4\n---\nBody")
	if got, want := p.Summary(), "Title “Garden notes” · Position “4”"; got != want {
		t.Errorf("summary %q, want %q", got, want)
	}
	if p.Expanded() || !p.summaryLbl.IsVisible() || p.yaml.IsVisible() {
		t.Fatal("starts collapsed with the summary showing")
	}
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	defer dispatch.SetActiveDispatcher(prev)
	d.SimulateClick(p, core.MouseButtonLeft, centre(p.chevron), 0, time.Now())
	if !p.Expanded() || p.summaryLbl.IsVisible() || !p.toggle.IsVisible() {
		t.Error("the chevron expands: summary gives way to the toggle")
	}
	p.SetExpanded(false)
	if p.Expanded() || !p.summaryLbl.IsVisible() {
		t.Error("collapse restores the summary")
	}

	p2, _ := newPanel(t, "---\ndescription: x\n---\nBody")
	if got := p2.Summary(); got != "No title *" {
		t.Errorf("missing required title: %q", got)
	}
}

func TestMetaPanel_YAMLViewHidesRecordsAndKeepsThem(t *testing.T) {
	src := "---\ntitle: One\nsigned:\n  - by: Ada\n    on: 2026-01-02\nweight: 3\n---\nBody"
	p, ed := newPanel(t, src)
	var views []bool
	p.SubscribeViewChanged(func(v bool) { views = append(views, v) })
	p.SetExpanded(true)
	p.SetYAMLView(true)
	if len(views) != 1 || !views[0] {
		t.Fatalf("view events %v", views)
	}
	if got := p.yaml.Text(); strings.Contains(got, "signed") || !strings.Contains(got, "title: One") {
		t.Fatalf("YAML text should leave out the record: %q", got)
	}
	if !p.rows.IsVisible() || len(p.rows.Children()) != 1 {
		t.Fatalf("the record shows as one row, got %d", len(p.rows.Children()))
	}
	typeInto(t, p, "tags: x\n")
	got := ed.Source()
	rec := "signed:\n  - by: Ada\n    on: 2026-01-02\n"
	if !strings.Contains(got, rec) {
		t.Errorf("the record changed: %q", got)
	}
	if !strings.Contains(got, "tags: x") {
		t.Errorf("typed key missing: %q", got)
	}
	if p.yaml.Text() != "title: One\nweight: 3\ntags: x\n" {
		t.Errorf("typing must not rewrite the field, got %q", p.yaml.Text())
	}
	// A remote or undo edit refreshes the text.
	for ed.Undo() && strings.Contains(ed.Source(), "tags:") {
	}
	if strings.Contains(p.yaml.Text(), "tags") {
		t.Errorf("undo did not refresh the panel: %q", p.yaml.Text())
	}
}

func TestMetaPanel_EmptyingTheTextRemovesTheBlockUnlessRecordsRemain(t *testing.T) {
	p, ed := newPanel(t, "---\ntitle: One\n---\nBody")
	p.SetExpanded(true)
	p.SetYAMLView(true)
	p.yaml.SetSelection(0, len([]rune(p.yaml.Text())))
	p.yaml.SetText("")
	if MetaOf(ed.Doc) != nil {
		t.Errorf("emptied text should remove the block: %q", ed.Source())
	}

	p, ed = newPanel(t, "---\ntitle: One\nsigned: {by: Ada}\n---\nBody")
	p.SetExpanded(true)
	p.SetYAMLView(true)
	p.yaml.SetText("")
	if m := MetaOf(ed.Doc); m == nil || !strings.Contains(m.Block(), "signed: {by: Ada}") {
		t.Errorf("the record must outlive an emptied text: %q", ed.Source())
	}
}

func TestMetaPanel_BrokenYAMLFallsBackToText(t *testing.T) {
	p, ed := newPanel(t, "---\ntitle: [unclosed\n---\nBody")
	if got := p.Summary(); got != metaPanelInvalidHead {
		t.Errorf("summary %q", got)
	}
	p.SetExpanded(true)
	if !p.yaml.IsVisible() || !p.messageL.IsVisible() {
		t.Fatal("expanded invalid block shows the raw text and the message")
	}
	if !strings.HasPrefix(p.messageL.Text, "These settings aren't valid YAML, so they're shown as text: ") ||
		!strings.HasSuffix(p.messageL.Text, MetaOf(ed.Doc).Err()) {
		t.Errorf("message %q", p.messageL.Text)
	}
	if p.yaml.Text() != "title: [unclosed\n" {
		t.Errorf("raw text %q", p.yaml.Text())
	}
	if p.toggle.Enabled {
		t.Error("the toggle is disabled while the text does not parse")
	}
	p.yaml.SetText("title: fixed\n")
	if !p.toggle.Enabled || p.messageL.IsVisible() {
		t.Error("the fallback ends once the text parses")
	}
	if !strings.Contains(ed.Source(), "title: fixed") {
		t.Errorf("fix not written: %q", ed.Source())
	}

	p, _ = newPanel(t, "+++\ntitle = \"x\"\n+++\nBody")
	p.SetExpanded(true)
	if p.messageL.Text != metaPanelTOMLNote || p.toggle.Enabled {
		t.Errorf("TOML note %q, toggle enabled %v", p.messageL.Text, p.toggle.Enabled)
	}
}

func TestMetaPanel_HalfTypedYAMLKeepsRecords(t *testing.T) {
	p, ed := newPanel(t, "---\ntitle: One\nsigned: {by: Ada}\n---\nBody")
	p.SetExpanded(true)
	p.SetYAMLView(true)
	p.yaml.SetText("title: [half\n")
	if !strings.Contains(ed.Source(), "signed: {by: Ada}") {
		t.Errorf("record lost on invalid text: %q", ed.Source())
	}
}

func TestMetaPanel_UndoKeysRunTheEditorsHistory(t *testing.T) {
	p, ed := newPanel(t, "---\ntitle: One\n---\nBody")
	p.SetExpanded(true)
	p.SetYAMLView(true)
	typeInto(t, p, "x: 1\n")
	if !strings.Contains(ed.Source(), "x: 1") {
		t.Fatalf("typing not written: %q", ed.Source())
	}
	ev := &core.KeyEvent{Key: core.KeyZ, Modifiers: core.ModCtrl}
	p.yaml.OnKeyDown(ev)
	if !ev.Handled || strings.Contains(ed.Source(), "x: 1") {
		t.Errorf("Ctrl+Z should undo through the editor: handled %v, %q", ev.Handled, ed.Source())
	}
	if p.yaml.Text() != "title: One\n" {
		t.Errorf("text after undo %q", p.yaml.Text())
	}
	ev = &core.KeyEvent{Key: core.KeyZ, Modifiers: core.ModCtrl | core.ModShift}
	p.yaml.OnKeyDown(ev)
	if !strings.Contains(ed.Source(), "x: 1") {
		t.Errorf("Ctrl+Shift+Z should redo: %q", ed.Source())
	}
}

// On a Mac the text field undoes with Cmd+Z. Left to itself it would keep a history
// beside the editor's, and its undo would be one more edit there.
func TestMetaPanel_CmdZIsTheEditorsUndo(t *testing.T) {
	t.Cleanup(core.SetPlatformForTest(core.PlatformMac))
	p, ed := newPanel(t, "---\ntitle: One\n---\nBody")
	p.SetExpanded(true)
	p.SetYAMLView(true)
	typeInto(t, p, "x: 1\n")
	p.yaml.OnKeyDown(&core.KeyEvent{Key: core.KeyZ, Modifiers: core.ModMeta})
	if strings.Contains(ed.Source(), "x: 1") {
		t.Errorf("Cmd+Z did not undo: %q", ed.Source())
	}
	if !ed.Redo() {
		t.Error("the editor has nothing to redo: the undo was not its own")
	}
}

func TestMetaPanel_ReadOnlyEditorHasNoChipAndAReadOnlyText(t *testing.T) {
	p, ed := newPanel(t, "Body only.")
	ed.SetEditable(false)
	p.Update()
	if p.add.IsVisible() {
		t.Error("a read-only editor cannot create a block, so no chip")
	}
	p, ed = newPanel(t, "---\ntitle: One\n---\nBody")
	p.SetExpanded(true)
	p.SetYAMLView(true)
	ed.SetEditable(false)
	p.Update()
	if !p.yaml.ReadOnly {
		t.Error("text field should be read-only")
	}
	p.yaml.SetText("title: Two\n")
	if strings.Contains(ed.Source(), "Two") {
		t.Errorf("read-only editor was edited: %q", ed.Source())
	}
}

func TestMetaPanel_RebindsToTheNewDocument(t *testing.T) {
	p, ed := newPanel(t, "---\ntitle: One\n---\nBody")
	ed.Reload("---\ntitle: Other\n---\nBody")
	if got := p.Summary(); got != "Title “Other”" {
		t.Errorf("summary after Reload: %q", got)
	}
	p.Bind(nil)
	ed.Reload("---\ntitle: Third\n---\nBody")
	if p.chevron.IsVisible() {
		t.Error("an unbound panel shows no controls")
	}
}
