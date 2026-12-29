package editors

import (
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/datetime"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

// formSchema is an invented schema with every field type, an alias, an
// inverted switch, a default-on switch for folder pages only, a feature
// group and a read-only record.
func formSchema() MetaSchema {
	return MetaSchema{Fields: []MetaField{
		{Key: "title", Label: "Title", Type: MetaFieldText, Required: true, Summary: true},
		{Key: "summary", Label: "Summary", Type: MetaFieldLongText, Wide: true},
		{Key: "weight", Aliases: []string{"order"}, Label: "Position", Type: MetaFieldNumber, Summary: true},
		{Key: "owner", Label: "Owner", Type: MetaFieldPerson},
		{Key: "reviewed", Label: "Reviewed", Type: MetaFieldDate},
		{Key: "tags", Label: "Tags", Type: MetaFieldTags},
		{Key: "status", Label: "Status", Type: MetaFieldChoice, Choices: []MetaChoice{{Value: "draft", Label: "Draft"}, {Value: "final"}}},
		{Key: "hidden", Aliases: []string{"unlisted"}, Label: "Hide from menu", Help: "The page still exists at its link.", Type: MetaFieldSwitch},
		{Key: "hide_notes", Label: "Show notes", Type: MetaFieldSwitch, Invert: true},
		{Key: "open", Label: "Open by default", Type: MetaFieldSwitch, DefaultOn: true, AppliesTo: []string{"folder"},
			ContextHelp: map[string]string{"folder": "Readers see the folder open."}},
		{Key: "revision", Label: "Revision", Type: MetaFieldText, Group: "control"},
		{Key: "raw", Label: "Raw", Type: MetaFieldText, YAMLOnly: true},
		{Key: "locked", Label: "Locked by", Type: MetaFieldText, ReadOnly: true},
		{Key: "signed", Label: "Signed", Type: MetaFieldRecord, ReadOnly: true},
	}}
}

// newForm returns an expanded panel in the form view over source.
func newForm(t *testing.T, src string, contexts ...string) (*MetaPanel, *Editor) {
	t.Helper()
	ed := metaEditor(src)
	p := NewMetaPanel("mf")
	p.SetSchema(formSchema())
	p.SetContext(contexts...)
	p.Bind(ed)
	p.SetExpanded(true)
	p.Measure(render.Constraints{MaxW: 640, MaxH: 900})
	p.Layout(render.Rect{X: 0, Y: 0, W: 640, H: 900})
	return p, ed
}

func textOf(t *testing.T, p *MetaPanel, key string) *inputs.TextInput {
	t.Helper()
	ti, ok := p.FieldWidget(key).(*inputs.TextInput)
	if !ok {
		t.Fatalf("field %q is not a text input: %T", key, p.FieldWidget(key))
	}
	return ti
}

func block(ed *Editor) string { return MetaOf(ed.Doc).Block() }

func TestMetaForm_TextWritesOnlyItsOwnKey(t *testing.T) {
	src := "---\n# note\ntitle: One\nsigned:\n  - by: Ada\ncustom:   {a: 1}\nweight: 3\n---\nBody"
	p, ed := newForm(t, src)
	textOf(t, p, "title").SetText("Two words")
	want := "---\n# note\ntitle: \"Two words\"\nsigned:\n  - by: Ada\ncustom:   {a: 1}\nweight: 3\n---\n"
	if got := block(ed); got != want {
		t.Fatalf("block\n%q\nwant\n%q", got, want)
	}
	textOf(t, p, "title").SetText("")
	if strings.Contains(block(ed), "title") || !strings.Contains(block(ed), "custom:   {a: 1}") {
		t.Errorf("empty text removes only the key: %q", block(ed))
	}
	if !strings.HasSuffix(ed.Source(), "Body") {
		t.Errorf("body changed: %q", ed.Source())
	}
}

func TestMetaForm_LongTextAndValueShapes(t *testing.T) {
	p, ed := newForm(t, "---\ntitle: One\nsummary:\n  a: 1\n  b: [x]\n---\nBody")
	s := textOf(t, p, "summary")
	if !s.Multiline || !s.ReadOnly {
		t.Fatalf("multiline %v readOnly %v: a structured value is shown, not editable", s.Multiline, s.ReadOnly)
	}
	if !strings.HasPrefix(s.Text(), "summary:\n  a: 1") {
		t.Errorf("structured text %q", s.Text())
	}
	s.SetText("overwritten")
	if strings.Contains(ed.Source(), "overwritten") {
		t.Error("a read-only control must not write")
	}
	p2, ed2 := newForm(t, "---\ntitle: One\n---\nBody")
	textOf(t, p2, "summary").SetText("line one\nline two")
	if !strings.Contains(block(ed2), `summary: "line one\nline two"`) {
		t.Errorf("longtext: %q", block(ed2))
	}
}

func TestMetaForm_NumberAliasAndHalfTyped(t *testing.T) {
	p, ed := newForm(t, "---\ntitle: One\norder: 4\n---\nBody")
	n := textOf(t, p, "weight")
	if n.Text() != "4" {
		t.Fatalf("shows the alias's value, got %q", n.Text())
	}
	n.SetText("7.5")
	if got := block(ed); got != "---\ntitle: One\norder: 7.5\n---\n" {
		t.Fatalf("the alias in the file is the one edited: %q", got)
	}
	n.SetText("-")
	if n.Text() != "-" || !strings.Contains(block(ed), "order: 7.5") {
		t.Errorf("half a number stays in the field and is not written: text %q block %q", n.Text(), block(ed))
	}
	n.SetText("-2")
	if !strings.Contains(block(ed), "order: -2") {
		t.Errorf("block %q", block(ed))
	}
	n.SetText("")
	if strings.Contains(block(ed), "order") {
		t.Errorf("blank removes the key: %q", block(ed))
	}
	// A new key uses the schema's own key; zero shows blank.
	n.SetText("3")
	if !strings.Contains(block(ed), "weight: 3") {
		t.Errorf("no alias in the file, so the key: %q", block(ed))
	}
	p2, _ := newForm(t, "---\ntitle: One\nweight: 0\n---\nBody")
	if got := textOf(t, p2, "weight").Text(); got != "" {
		t.Errorf("zero shows blank, got %q", got)
	}
}

func switchOf(t *testing.T, p *MetaPanel, key string) *inputs.Checkbox {
	t.Helper()
	cb, ok := p.FieldWidget(key).(*inputs.Checkbox)
	if !ok {
		t.Fatalf("field %q is not a checkbox: %T", key, p.FieldWidget(key))
	}
	return cb
}

// tick clicks the box when it does not already show on, as a user would.
func tick(t *testing.T, p *MetaPanel, cb *inputs.Checkbox, on bool) {
	t.Helper()
	if cb.Checked() == on {
		return
	}
	p.Measure(render.Constraints{MaxW: 640, MaxH: 900})
	p.Layout(render.Rect{X: 0, Y: 0, W: 640, H: 900})
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	defer dispatch.SetActiveDispatcher(prev)
	b := cb.Base().Bounds()
	d.SimulateClick(p, core.MouseButtonLeft, render.ScreenPoint{X: b.X + 6, Y: b.Y + 6}, 0, time.Now())
	if cb.Checked() != on {
		t.Fatalf("click did not set the box to %v", on)
	}
}

// comboOf is the ComboBox behind a person or choice field.
func comboOf(t *testing.T, p *MetaPanel, key string) *inputs.ComboBox {
	t.Helper()
	for _, c := range p.controls {
		if c.field.Key == key {
			return c.root.(*inputs.ComboBox)
		}
	}
	t.Fatalf("no field %q", key)
	return nil
}

func TestMetaForm_SwitchRule(t *testing.T) {
	// on writes true; off removes the key.
	p, ed := newForm(t, "---\ntitle: One\n---\nBody")
	tick(t, p, switchOf(t, p, "hidden"), true)
	if !strings.Contains(block(ed), "hidden: true") {
		t.Fatalf("on writes true: %q", block(ed))
	}
	tick(t, p, switchOf(t, p, "hidden"), false)
	if strings.Contains(block(ed), "hidden") {
		t.Fatalf("off removes the key: %q", block(ed))
	}
	// Invert: the box shows the opposite of the value.
	tick(t, p, switchOf(t, p, "hide_notes"), true)
	if strings.Contains(block(ed), "hide_notes") {
		t.Errorf("a ticked inverted box is the default, so no key: %q", block(ed))
	}
	tick(t, p, switchOf(t, p, "hide_notes"), false)
	if !strings.Contains(block(ed), "hide_notes: true") {
		t.Errorf("an unticked inverted box writes true: %q", block(ed))
	}
	p2, _ := newForm(t, "---\ntitle: One\nhide_notes: true\n---\nBody")
	if switchOf(t, p2, "hide_notes").Checked() {
		t.Error("hide_notes: true shows the box unticked")
	}
	if !switchOf(t, newPanelOnly(t, "---\ntitle: One\n---\nBody"), "hide_notes").Checked() {
		t.Error("absent shows the inverted box ticked")
	}
	// DefaultOn writes false rather than removing.
	p3, ed3 := newForm(t, "---\ntitle: One\n---\nBody", "folder")
	open := switchOf(t, p3, "open")
	if !open.Checked() {
		t.Fatal("absent default-on shows on")
	}
	tick(t, p3, open, false)
	if !strings.Contains(block(ed3), "open: false") {
		t.Errorf("default-on off writes false: %q", block(ed3))
	}
	tick(t, p3, open, true)
	if !strings.Contains(block(ed3), "open: true") {
		t.Errorf("on writes true: %q", block(ed3))
	}
	// The spelling in the file is kept.
	p4, ed4 := newForm(t, "---\ntitle: One\nunlisted: true\n---\nBody")
	tick(t, p4, switchOf(t, p4, "hidden"), false)
	if strings.Contains(block(ed4), "unlisted") || strings.Contains(block(ed4), "hidden") {
		t.Errorf("off removes the alias: %q", block(ed4))
	}
}

func newPanelOnly(t *testing.T, src string) *MetaPanel {
	p, _ := newForm(t, src)
	return p
}

func TestMetaForm_TagsSplitAndWriteAList(t *testing.T) {
	p, ed := newForm(t, "---\ntitle: One\ntags: [soil, water]\n---\nBody")
	ci := p.FieldWidget("tags").(*inputs.ChipInput)
	if got := strings.Join(ci.Values(), ","); got != "soil,water" {
		t.Fatalf("loads the list: %q", got)
	}
	entry := core.FindByID(ci, ci.ID()+"-text").(*inputs.TextInput)
	entry.SetText("leaf mulch")
	entry.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if got := strings.Join(ci.Values(), ","); got != "soil,water,leaf,mulch" {
		t.Errorf("an entry splits on whitespace: %q", got)
	}
	want := "---\ntitle: One\ntags:\n  - \"soil\"\n  - \"water\"\n  - \"leaf\"\n  - \"mulch\"\n---\n"
	if block(ed) != want {
		t.Errorf("block %q", block(ed))
	}
}

func TestMetaForm_DatePersonChoice(t *testing.T) {
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	defer dispatch.SetActiveDispatcher(prev)
	p, ed := newForm(t, "---\ntitle: One\n---\nBody")

	df := p.FieldWidget("reviewed").(*datetime.DateField)
	d.SetFocus(df)
	for _, r := range "20260301" {
		df.OnTextInput(r)
	}
	if !strings.Contains(block(ed), "reviewed: 2026-03-01\n") {
		t.Errorf("a date writes bare: %q", block(ed))
	}
	df.Clear()
	if strings.Contains(block(ed), "reviewed") {
		t.Errorf("clear removes the key: %q", block(ed))
	}
	ed.Reload("---\ntitle: One\nreviewed: 2025-12-24\n---\nBody")
	if got := df.Value().Format("2006-01-02"); got != "2025-12-24" {
		t.Errorf("date after reload %q", got)
	}

	owner := p.FieldWidget("owner").(*inputs.TextInput)
	d.SetFocus(owner)
	for _, r := range "Ada Reed" {
		owner.OnTextInput(r)
	}
	d.SetFocus(df) // no suggestion matches, so no list is open to dismiss
	if !strings.Contains(block(ed), `owner: "Ada Reed"`) {
		t.Errorf("a person is free text: %q", block(ed))
	}

	st := comboOf(t, p, "status")
	d.SetFocus(st)
	st.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowDown})
	st.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowDown})
	st.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if !strings.Contains(block(ed), `status: "`) {
		t.Errorf("a choice writes its value: %q", block(ed))
	}
	ed.Reload("---\ntitle: One\nstatus: draft\n---\nBody")
	if got := st.Value(); got != "draft" {
		t.Errorf("choice after reload %q", got)
	}
}

func TestMetaForm_FieldsOnlyWhereTheyApply(t *testing.T) {
	p, _ := newForm(t, "---\ntitle: One\n---\nBody")
	if p.FieldWidget("open") != nil {
		t.Error("a folder-only field is absent on an ordinary page")
	}
	if p.FieldWidget("revision") != nil {
		t.Error("a group the host did not mark in use is absent")
	}
	if p.FieldWidget("raw") != nil {
		t.Error("a YAML-only field has no control")
	}
	if p.FieldWidget("signed") != nil {
		t.Error("a record is a row, not a control")
	}
	p.SetContext("folder")
	if p.FieldWidget("open") == nil {
		t.Error("the folder context shows the folder-only field")
	}
	if got := p.FieldWidget("open").(*inputs.Checkbox); got == nil {
		t.Error("the field is a switch")
	}
	p.SetGroupsInUse("control")
	if p.FieldWidget("revision") == nil {
		t.Error("a group in use shows its fields")
	}
	p.SetGroupsInUse()
	if p.FieldWidget("revision") != nil {
		t.Error("a group no longer in use is gone again")
	}
}

func TestMetaForm_ContextHelp(t *testing.T) {
	p, _ := newForm(t, "---\ntitle: One\n---\nBody", "folder")
	cb := p.FieldWidget("open").(*inputs.Checkbox)
	help := core.FindByID(p, cb.ID()+"-help").(*inputs.Label)
	if help.Text != "Readers see the folder open." {
		t.Errorf("context help %q", help.Text)
	}
	p2, _ := newForm(t, "---\ntitle: One\n---\nBody")
	if h := core.FindByID(p2, p2.FieldWidget("hidden").(*inputs.Checkbox).ID()+"-help").(*inputs.Label).Text; h != "The page still exists at its link." {
		t.Errorf("general help %q", h)
	}
}

func TestMetaForm_RequiredErrorShowsAfterBlur(t *testing.T) {
	p, ed := newForm(t, "---\ntitle: One\n---\nBody")
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	defer dispatch.SetActiveDispatcher(prev)
	title := textOf(t, p, "title")
	if !title.Required {
		t.Error("a required field is marked")
	}
	d.SetFocus(title)
	p.Update()
	title.SetText("")
	if title.Error() {
		t.Fatal("no error while focus is inside the panel")
	}
	if strings.Contains(block(ed), "title") {
		t.Fatalf("the empty title removed the key: %q", block(ed))
	}
	d.SetFocus(nil)
	p.Update()
	if !title.Error() || title.ErrorText() != "Title is required." {
		t.Fatalf("after blur: error %v %q", title.Error(), title.ErrorText())
	}
	d.SetFocus(title)
	p.Update()
	if title.Error() {
		t.Error("focus back inside holds the error again")
	}
	title.SetText("Fixed")
	d.SetFocus(nil)
	p.Update()
	if title.Error() {
		t.Error("a fixed field shows no error")
	}
}

func TestMetaForm_ValidateAllCoversThePanel(t *testing.T) {
	p, _ := newForm(t, "---\nweight: 1\n---\nBody")
	page := inputs.NewContainer("page")
	page.AddChild(p)
	if inputs.ValidateAll(page) {
		t.Fatal("a required empty title fails ValidateAll")
	}
	if !textOf(t, p, "title").Error() {
		t.Error("ValidateAll shows the error")
	}
	textOf(t, p, "title").SetText("Named")
	if !inputs.ValidateAll(page) || textOf(t, p, "title").Error() {
		t.Error("a filled title passes and clears")
	}
	// A collapsed panel opens to show what failed.
	c, _ := newForm(t, "---\nweight: 1\n---\nBody")
	c.SetExpanded(false)
	if c.Validate() || !c.Expanded() {
		t.Error("a failing Validate opens the panel")
	}
	// A wrongly typed value is reported with the field's name left off.
	w, _ := newForm(t, "---\ntitle: One\nowner: [a, b]\nweight: abc\n---\nBody")
	if w.Validate() {
		t.Error("a wrong type fails")
	}
	if got := textOf(t, w, "weight").ErrorText(); got != metaNumberMessage {
		t.Errorf("inline message %q", got)
	}
	// Half a number fails on its own.
	h, _ := newForm(t, "---\ntitle: One\n---\nBody")
	textOf(t, h, "weight").SetText("-")
	if h.Validate() || textOf(t, h, "weight").ErrorText() != metaNumberMessage {
		t.Errorf("half number: %q", textOf(t, h, "weight").ErrorText())
	}
	// A read-only editor is skipped.
	r, red := newForm(t, "---\nweight: 1\n---\nBody")
	red.SetEditable(false)
	r.Update()
	if !inputs.ValidateAll(r) {
		t.Error("a read-only panel is not validated")
	}
}

func TestMetaForm_TooltipNamesKeysWithoutAField(t *testing.T) {
	p, _ := newForm(t, "---\ntitle: One\nraw: x\nsigned: {by: Ada}\nlocked: me\nzeta: 1\nrevision: 2\nOrder: 3\n---\nBody")
	if got, want := p.toggle.Tooltip, "Also in this page's YAML: raw, zeta, revision, Order"; got != want {
		t.Errorf("tooltip %q, want %q", got, want)
	}
	p.SetGroupsInUse("control")
	if got, want := p.toggle.Tooltip, "Also in this page's YAML: raw, zeta, Order"; got != want {
		t.Errorf("a key with a field here is not named: %q, want %q", got, want)
	}
	p.SetYAMLView(true)
	if p.toggle.Tooltip != "" {
		t.Errorf("no tooltip in the YAML view: %q", p.toggle.Tooltip)
	}
	q, _ := newForm(t, "---\ntitle: One\n---\nBody")
	if q.toggle.Tooltip != "" {
		t.Errorf("nothing unknown, no tooltip: %q", q.toggle.Tooltip)
	}
}

func TestMetaForm_RecordRowAndReadOnlyField(t *testing.T) {
	src := "---\ntitle: One\nlocked: Ada\nsigned:\n  - by: Ada\n---\nBody"
	p, ed := newForm(t, src)
	if len(p.rows.Children()) != 2 {
		t.Fatalf("form and one record row, got %d", len(p.rows.Children()))
	}
	lock := textOf(t, p, "locked")
	if !lock.ReadOnly || lock.Text() != "Ada" {
		t.Errorf("read-only field: readOnly %v text %q", lock.ReadOnly, lock.Text())
	}
	lock.SetText("Bob")
	if strings.Contains(ed.Source(), "Bob") {
		t.Error("a read-only field never writes")
	}
	p.SetYAMLView(true)
	if strings.Contains(p.yaml.Text(), "locked") || strings.Contains(p.yaml.Text(), "signed") {
		t.Errorf("read-only keys are not in the YAML text: %q", p.yaml.Text())
	}
}

func TestMetaForm_UndoAndRemoteEditsRefreshTheControls(t *testing.T) {
	p, ed := newForm(t, "---\ntitle: One\n---\nBody")
	title := textOf(t, p, "title")
	title.SetText("Changed")
	if !ed.Undo() || title.Text() != "One" {
		t.Errorf("undo should restore the field, got %q", title.Text())
	}
	ed.Reload("---\ntitle: Remote\n---\nBody")
	if title.Text() != "Remote" {
		t.Errorf("a reload should refresh, got %q", title.Text())
	}
	// Typing is not interrupted by its own change event.
	title.SetCaretPosition(0)
	title.SetText("Remote plus")
	if title.Text() != "Remote plus" {
		t.Errorf("typing %q", title.Text())
	}
}

func TestMetaForm_ReadOnlyEditorLocksTheControls(t *testing.T) {
	p, ed := newForm(t, "---\ntitle: One\nhidden: true\n---\nBody")
	ed.SetEditable(false)
	p.Update()
	if !textOf(t, p, "title").ReadOnly {
		t.Error("text field should be read-only")
	}
	if switchOf(t, p, "hidden").Enabled {
		t.Error("switch should be disabled")
	}
	ed.SetEditable(true)
	p.Update()
	if textOf(t, p, "title").ReadOnly {
		t.Error("editable again")
	}
}

func TestMetaForm_InvalidYAMLShowsNoForm(t *testing.T) {
	p, _ := newForm(t, "---\ntitle: [unclosed\n---\nBody")
	if p.formHost != nil && p.formHost.Base().Parent() != nil && len(p.rows.Children()) > 0 {
		t.Error("the fallback replaces the form")
	}
}

func TestMetaForm_DateWithoutTheDateFieldFallsBackToText(t *testing.T) {
	p, ed := newForm(t, "---\ntitle: One\n---\nBody")
	f := MetaField{Key: "reviewed", Label: "Reviewed", Type: MetaFieldDate}
	c := p.dateTextControl("fallback", f)
	ti := c.input.(*inputs.TextInput)
	ti.SetText("2026-03")
	if c.local() == "" || strings.Contains(block(ed), "reviewed") {
		t.Errorf("half a date is an error and is not written: %q %q", c.local(), block(ed))
	}
	ti.SetText("2026-03-01")
	if c.local() != "" || !strings.Contains(block(ed), "reviewed: 2026-03-01\n") {
		t.Errorf("a date writes bare: %q", block(ed))
	}
	ti.SetText("")
	if strings.Contains(block(ed), "reviewed") {
		t.Errorf("blank removes: %q", block(ed))
	}
}
