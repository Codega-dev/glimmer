package editors

import (
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/theme"
)

// Default texts of a MetaPanel.
const (
	metaPanelDefaultTitle = "Properties"
	metaPanelDefaultAdd   = "Add page settings"
	metaPanelInvalidHead  = "These settings aren't valid YAML. Expand to fix."
	metaPanelTOMLNote     = "These settings are TOML. Edit them as text."
	metaPanelValueMaxLen  = 120
	metaRecordLabelUnits  = 24
)

// MetaPanel is the properties panel of a document's front matter: a header
// with a one-line summary, and below it, when expanded, the settings as a
// form or as YAML text. It reads the bound Editor's Meta and writes only
// through the editor's metadata ops, so every change undoes, syncs and diffs
// like any other edit, and Ctrl+Z / Ctrl+Shift+Z / Ctrl+Y inside the panel (on a
// Mac with Cmd as well) run the editor's Undo and Redo: there is one timeline and
// the panel keeps no history of its own.
//
// States:
//   - No block: the panel is collapsed and shows the title and an outlined
//     "Add page settings" chip (text settable). The chip creates the block
//     from the template (SetNewTemplate) and expands the panel. A read-only
//     editor has no chip: it could not act.
//   - Collapsed, with a block: the header summary line, built from the schema
//     fields marked Summary as `Label “value”` joined with " · ", with
//     "No <label> *" for a required one that is missing.
//   - Expanded: the form view by default, or the YAML view, a text field of
//     the block. The form has one control per schema field, by type (text,
//     longtext, number, switch, date, person, tags, choice), in a grid that
//     is two columns where the width allows and one where it does not; a
//     Wide field spans the row. Each control writes only its own key, through
//     one metadata op, so every other byte of the block stays as it was. A
//     key the file spells by an alias is edited under that alias. A field
//     that applies only in some contexts (AppliesTo, SetContext) or belongs
//     to a feature group (SetGroupsInUse) is on the form only there. A
//     YAMLOnly field, and any key the schema does not name, has no control;
//     the "Edit as YAML" button's tooltip lists them. Read-only fields show
//     their value in a read-only control, and record fields as rows of label
//     and value under the form. Keys of read-only fields never appear in the
//     YAML text, and survive every edit byte for byte. Emptying the text
//     removes the block unless such a key remains.
//   - Errors: each control shows the problem MetaValidator finds for its
//     key (a required field marked with an asterisk, a value of the wrong
//     type). They are held back while focus is inside the panel and show
//     when it leaves; Validate (so inputs.ValidateAll) shows them at once and
//     opens a collapsed panel. An error clears with the edit that fixes it.
//   - Invalid YAML, or a TOML block: the summary reads "These settings aren't
//     valid YAML. Expand to fix." in the Error colour; expanded, the YAML view
//     replaces the form and shows the whole raw text under the parser's
//     message (a TOML block gets "These settings are TOML. Edit them as
//     text."). The view toggle is disabled until the text parses.
//
// The YAML view is panel state a host may keep: YAMLView, SetYAMLView and
// SubscribeViewChanged.
//
// The panel goes read-only when the editor is not editable or its flavor does
// not read front matter: the text field is read-only and the create chip is
// hidden. A typed edit that is not valid YAML is written as raw text, never
// dropped; then the panel is in the fallback above until it parses again.
//
// **invariant:** the panel never edits the document except through the bound Editor's metadata methods.
// **invariant:** a form control writes only the key it shows (under the spelling the file uses), and only when the editor is editable and the block parses.
// **invariant:** a control is never overwritten from the document by the change its own edit caused, so half-typed text survives.
// **invariant:** a key of a read-only field is never part of the YAML text while the block parses, and survives every YAML edit unchanged.
// **invariant:** the YAML text is replaced from the document only when the change did not come from the panel's own edit, so typing is never interrupted.
// **invariant:** with no bound editor the panel shows the title and no controls beyond it.
type MetaPanel struct {
	*inputs.Container

	ed    *Editor
	unsub func()
	// unsubActivate drops the editor's MetaKey-diagnostic subscription.
	unsubActivate func()

	schema   MetaSchema
	contexts []string
	title    string
	addLabel string
	template []MetaPair

	expanded bool
	yamlView bool
	viewPub  core.Publisher[bool]

	// committing is set while the panel's own edit is applied, so the
	// resulting change event does not overwrite the text being typed.
	committing bool
	// held is the exact source of the read-only records while half-typed
	// text keeps the block from parsing: the text field never shows them, so
	// each write adds them back, and they return to the parsed block once the
	// text parses.
	held string
	// pushing is set while the panel writes the document's text into the
	// field, which publishes a change that is not an edit.
	pushing bool
	// editable is the editor state the panel was last synced with.
	editable bool

	// The form: its controls and the grid holding them, rebuilt when the
	// schema, context, feature groups or people change.
	controls  []*metaControl
	formHost  *inputs.Container
	formDirty bool
	groups    map[string]bool
	people    data.QuerySource[string]
	// inside is whether focus was in the panel at the last Update, and
	// forced that Validate asked for every error to show.
	inside, forced bool

	head, rows                     *inputs.Container
	chevron, toggle                *inputs.Button
	titleLbl, summaryLbl, messageL *inputs.Label
	add                            *inputs.Chip
	yaml                           *inputs.TextInput
}

// NewMetaPanel returns an unbound panel titled "Properties". Its Build
// declares the chrome; wire resolves it and attaches the behaviour. Bind it
// to an editor and give it a schema before it shows anything but the title.
// Under core.AccessRead every field is locked and the panel refuses writes,
// exactly as with a non-editable editor.
func NewMetaPanel(id string) *MetaPanel {
	p := &MetaPanel{
		Container: inputs.NewContainer(id),
		title:     metaPanelDefaultTitle,
		addLabel:  metaPanelDefaultAdd,
	}
	p.SetSelf(p)
	p.Build()
	p.wire()
	p.sync(true)
	return p
}

// wire resolves the parts Build declared by their fixed ids and attaches
// clicks, text edits and the undo keys.
func (p *MetaPanel) wire() {
	id := p.ID()
	p.head, _ = core.FindByID(p, id+"-head").(*inputs.Container)
	p.rows, _ = core.FindByID(p, id+"-rows").(*inputs.Container)
	p.chevron, _ = core.FindByID(p, id+"-chevron").(*inputs.Button)
	p.toggle, _ = core.FindByID(p, id+"-toggle").(*inputs.Button)
	p.titleLbl, _ = core.FindByID(p, id+"-title").(*inputs.Label)
	p.summaryLbl, _ = core.FindByID(p, id+"-summary").(*inputs.Label)
	p.messageL, _ = core.FindByID(p, id+"-message").(*inputs.Label)
	p.add, _ = core.FindByID(p, id+"-add").(*inputs.Chip)
	p.yaml, _ = core.FindByID(p, id+"-yaml").(*inputs.TextInput)

	p.chevron.SubscribeClicked(func() { p.SetExpanded(!p.expanded) })
	p.toggle.SubscribeClicked(func() { p.SetYAMLView(!p.yamlView) })
	p.add.SubscribeClicked(p.createBlock)
	p.yaml.SubscribeChanged(p.commitYAML)

	// The text field's own history would undo text without telling the
	// editor; route the keys to the one timeline before it sees them.
	p.RouteUndoKeys(p.yaml)
	p.OnKeyDown = func(ev *core.KeyEvent) { p.routeUndoKey(ev) }
}

// RouteUndoKeys makes w send Ctrl+Z, Ctrl+Shift+Z and Ctrl+Y, or Cmd, to the panel's
// editor, ahead of any history the widget keeps itself. The form fields use
// it so a field never holds a history of its own.
func (p *MetaPanel) RouteUndoKeys(w core.Widget) {
	b := w.Base()
	own := b.OnKeyDown
	b.OnKeyDown = func(ev *core.KeyEvent) {
		if p.routeUndoKey(ev) {
			return
		}
		if own != nil {
			own(ev)
		}
	}
}

// routeUndoKey runs the editor's Undo or Redo for an undo key and marks the
// event handled. It reports whether the key was one.
func (p *MetaPanel) routeUndoKey(ev *core.KeyEvent) bool {
	if p.ed == nil || !ev.Modifiers.Primary() && !ev.Modifiers.Has(core.ModCtrl) {
		return false
	}
	shift := ev.Modifiers.Has(core.ModShift)
	switch {
	case ev.Key == core.KeyZ && !shift:
		p.ed.Undo()
	case ev.Key == core.KeyZ && shift, ev.Key == core.KeyY:
		p.ed.Redo()
	default:
		return false
	}
	ev.Handled = true
	return true
}

// Bind attaches the panel to ed, or detaches it with nil. The panel follows
// every change to the editor's front matter, including Reload and SetSource,
// until it is bound again.
func (p *MetaPanel) Bind(ed *Editor) {
	if p.unsub != nil {
		p.unsub()
		p.unsub = nil
	}
	if p.unsubActivate != nil {
		p.unsubActivate()
		p.unsubActivate = nil
	}
	p.ed = ed
	if ed != nil {
		p.unsub = ed.SubscribeMetaChanged(func() { p.sync(!p.committing) })
		p.unsubActivate = ed.SubscribeMetaDiagnosticActivated(func(key string) { p.FocusField(key) })
	}
	p.sync(true)
}

// SetSchema sets the host's description of the keys it knows.
func (p *MetaPanel) SetSchema(s MetaSchema) {
	p.schema = cloneMetaSchema(s)
	p.formDirty = true
	p.sync(true)
}

// SetContext names the kind of page being edited (for example "folder"); a
// field that does not apply in any of them is ignored.
func (p *MetaPanel) SetContext(contexts ...string) {
	p.contexts = append([]string(nil), contexts...)
	p.formDirty = true
	p.sync(true)
}

// SetTitle sets the header text; the default is "Properties".
func (p *MetaPanel) SetTitle(s string) {
	p.title = s
	p.sync(false)
}

// SetAddLabel sets the text of the chip that creates the block; the default
// is "Add page settings".
func (p *MetaPanel) SetAddLabel(s string) {
	p.addLabel = s
	p.sync(false)
}

// SetNewTemplate sets the keys the chip creates the block with, in order. It
// is data, not a callback.
func (p *MetaPanel) SetNewTemplate(pairs []MetaPair) {
	p.template = append([]MetaPair(nil), pairs...)
}

// Expanded reports whether the panel body is open.
func (p *MetaPanel) Expanded() bool { return p.expanded }

// SetExpanded opens or closes the body. With no block there is nothing to
// open, so the panel stays collapsed.
func (p *MetaPanel) SetExpanded(on bool) {
	if p.expanded == on {
		return
	}
	p.expanded = on
	p.sync(true)
}

// YAMLView reports whether the YAML view is chosen over the form.
func (p *MetaPanel) YAMLView() bool { return p.yamlView }

// SetYAMLView chooses the YAML view or the form and publishes the change.
// While the block is invalid the YAML view is shown whatever is chosen, and a
// call here only changes what comes back once it parses.
func (p *MetaPanel) SetYAMLView(on bool) {
	if p.yamlView == on {
		return
	}
	p.yamlView = on
	p.sync(true)
	p.viewPub.Publish(on)
}

// SubscribeViewChanged registers fn to run each time the chosen view
// changes, so a host can remember it. Returns a handle that unsubscribes fn.
func (p *MetaPanel) SubscribeViewChanged(fn func(yamlView bool)) func() {
	return p.viewPub.Subscribe(fn)
}

// Summary is the header's one-line summary for the current document.
func (p *MetaPanel) Summary() string { return p.summaryLbl.Text }

// Update re-syncs when the wanted editable state or the access lock
// actually changes, which publishes no event of its own — never on
// every frame.
func (p *MetaPanel) Update() {
	p.Container.Update()
	if p.wantedEditable() != p.editable {
		p.sync(true)
	}
	if in := p.focusInside(); in != p.inside {
		p.inside = in
		p.refreshErrors()
	}
}

// createBlock is the chip's action: create the block from the template and
// open the panel.
func (p *MetaPanel) createBlock() {
	if p.ed == nil {
		return
	}
	p.committing = true
	p.ed.CreateMeta(p.template)
	p.committing = false
	p.expanded = true
	p.sync(true)
}

// meta is the bound document's front matter, nil when there is none.
func (p *MetaPanel) meta() *Meta {
	if p.ed == nil {
		return nil
	}
	return MetaOf(p.ed.Doc)
}

// readOnlyKeys lists the keys of m that belong to read-only schema fields
// applying here, under any of their spellings.
func (p *MetaPanel) readOnlyKeys(m *Meta) []string {
	var keys []string
	for _, k := range m.Keys() {
		if f, ok := p.schema.Field(k); ok && (f.ReadOnly || f.Type == MetaFieldRecord) && f.AppliesIn(p.contexts...) {
			keys = append(keys, k)
		}
	}
	return keys
}

// keptRaw is the exact source of the listed keys, in file order.
func keptRaw(m *Meta, keys []string) string {
	var b strings.Builder
	for _, s := range m.segs {
		for _, k := range keys {
			if s.key == k {
				b.WriteString(s.raw)
			}
		}
	}
	return b.String()
}

// commitYAML turns an edit of the text field into one metadata op.
func (p *MetaPanel) commitYAML(text string) {
	if p.pushing || !p.wantedEditable() {
		return
	}
	p.committing = true
	defer func() { p.committing = false }()
	blank := strings.TrimSpace(text) == ""
	m := MetaOf(p.ed.Doc)
	if m == nil {
		if !blank {
			p.ed.SetMetaText(text)
		}
		return
	}
	if !m.Valid() {
		p.writeRaw(text)
		return
	}
	keep := p.readOnlyKeys(m)
	c := m.Clone()
	if err := c.SpliceText(text, keep); err != nil {
		// Half-typed text is kept raw, with the records written back after
		// it so none is lost while the block does not parse.
		p.held = keptRaw(m, keep)
		p.writeRaw(text)
		return
	}
	if blank && len(keep) == 0 {
		p.ed.RemoveMeta()
		return
	}
	p.ed.SetMetaText(c.Text())
}

// writeRaw writes text and any held records as the block's raw text, or
// removes the block when both are empty.
func (p *MetaPanel) writeRaw(text string) {
	if strings.TrimSpace(text) != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	if strings.TrimSpace(text) == "" {
		text = ""
	}
	if text+p.held == "" {
		p.ed.RemoveMeta()
		return
	}
	p.ed.SetMetaText(text + p.held)
	if m := MetaOf(p.ed.Doc); m.Valid() {
		p.held = ""
	}
}

// wantedEditable is the state the panel should show: the bound editor
// is editable (setter and access) and its flavor reads front matter,
// and the panel itself is not under AccessRead. p.editable records
// what the panel was last synced with.
func (p *MetaPanel) wantedEditable() bool {
	if p.ed == nil || !p.ed.metaEditable() {
		return false
	}
	return core.EffectiveAccess(p) != core.AccessRead
}

// sync reconciles the children with the editor's front matter and the panel
// state. resetText says the text field may be overwritten from the document:
// false while the change is the panel's own edit.
func (p *MetaPanel) sync(resetText bool) {
	if p.head == nil {
		return
	}
	m := p.meta()
	p.editable = p.wantedEditable()
	none := m == nil
	invalid := !none && !m.Valid()
	open := !none && p.expanded
	showYAML := open && (p.yamlView || invalid)

	p.titleLbl.SetText(p.title)
	p.add.SetText(p.addLabel)
	p.add.SetVisible(none && p.editable)
	p.chevron.SetVisible(!none)
	if p.expanded {
		p.chevron.SetIconName(theme.IconExpandMore)
		p.chevron.SetTooltip("Collapse")
	} else {
		p.chevron.SetIconName(theme.IconChevronRight)
		p.chevron.SetTooltip("Expand")
	}

	p.summaryLbl.SetVisible(!none && !open)
	if invalid {
		p.summaryLbl.SetText(metaPanelInvalidHead)
		p.summaryLbl.TextColor = theme.ColorValue{Token: "Error"}
	} else {
		p.summaryLbl.SetText(p.summaryOf(m))
		p.summaryLbl.TextColor = theme.ColorValue{Token: "OnSurfaceVariant"}
	}

	p.toggle.SetVisible(open)
	p.toggle.SetEnabled(!invalid)
	if p.yamlView && !invalid {
		p.toggle.SetText("Back to the form")
	} else {
		p.toggle.SetText("Edit as YAML")
	}

	p.messageL.SetVisible(open && invalid)
	if open && invalid {
		if m.Syntax() == MetaTOML {
			p.messageL.SetText(metaPanelTOMLNote)
		} else {
			p.messageL.SetText("These settings aren't valid YAML, so they're shown as text: " + m.Err())
		}
	}

	p.yaml.SetVisible(showYAML)
	p.yaml.SetReadOnly(!p.editable)
	if showYAML && resetText {
		if want := m.TextExcept(p.readOnlyKeys(m)); p.yaml.Text() != want {
			p.held = ""
			p.pushing = true
			p.yaml.SetText(want)
			p.pushing = false
		}
	}

	p.rebuildRows(m, open && !invalid, resetText)
	p.Repaint()
}

// summaryOf builds the collapsed header line from the Summary fields.
func (p *MetaPanel) summaryOf(m *Meta) string {
	var parts []string
	for _, f := range p.schema.Fields {
		if !f.Summary || !f.AppliesIn(p.contexts...) {
			continue
		}
		text := ""
		for _, k := range append([]string{f.Key}, f.Aliases...) {
			if v, ok := m.Get(k); ok {
				if text = metaDisplay(v); text != "" {
					break
				}
			}
		}
		switch {
		case text != "":
			parts = append(parts, f.Label+" “"+text+"”")
		case f.Required:
			parts = append(parts, "No "+strings.ToLower(f.Label)+" *")
		}
	}
	return strings.Join(parts, " · ")
}

// metaDisplay is a value as one short line of text.
func metaDisplay(v MetaValue) string {
	var s string
	switch v.Kind {
	case MetaString, MetaDate:
		s = v.Str
	case MetaNumber:
		s = strconv.FormatFloat(v.Num, 'f', -1, 64)
	case MetaBool:
		s = strconv.FormatBool(v.Bool)
	case MetaList:
		items := make([]string, len(v.Items))
		for i, it := range v.Items {
			items[i] = metaDisplay(it)
		}
		s = strings.Join(items, ", ")
	case MetaMap:
		items := make([]string, len(v.Pairs))
		for i, pr := range v.Pairs {
			items[i] = pr.Key + ": " + metaDisplay(pr.Value)
		}
		s = strings.Join(items, ", ")
	}
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > metaPanelValueMaxLen {
		s = string(r[:metaPanelValueMaxLen]) + "…"
	}
	return s
}
