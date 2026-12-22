package editors

import (
	"context"
	"strconv"
	"strings"
	"unicode"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

const metaYAMLOnlyTip = "Also in this page's YAML: "

// SetGroupsInUse names the feature groups the host has in use. A schema
// field with a Group is on the form only while its group is named here, so a
// page that does not use document control (say) never shows its fields. A
// field with no Group is always on the form.
func (p *MetaPanel) SetGroupsInUse(groups ...string) {
	p.groups = map[string]bool{}
	for _, g := range groups {
		p.groups[g] = true
	}
	p.formDirty = true
	p.sync(true)
}

// SetPeople gives person fields a source of names to suggest as the user
// types. Fields accept any text whether or not a source is set.
func (p *MetaPanel) SetPeople(src data.QuerySource[string]) {
	p.people = src
	p.formDirty = true
	p.sync(true)
}

// FieldWidget returns the input widget of the form field with the given key,
// or nil when the form has none (the key is unknown, YAML only, not in this
// context or group, or the form is not built yet).
func (p *MetaPanel) FieldWidget(key string) core.Widget {
	for _, c := range p.controls {
		if c.field.Key == key {
			return c.input
		}
	}
	return nil
}

// FocusField opens the panel if it is closed and moves focus to the input of
// the field with the given key (a schema key, not a spelling in the file). It
// is what a diagnostic with that MetaKey activates. In the YAML view there is
// no field to focus, so the YAML text takes focus; in the form a key with no
// control (unknown, YAML only, not in this context or group) leaves focus
// where it was. Reports whether focus moved.
func (p *MetaPanel) FocusField(key string) bool {
	d := dispatch.ActiveDispatcher()
	if p.ed == nil || d == nil {
		return false
	}
	p.SetExpanded(true)
	if !p.expanded {
		return false // no block to open
	}
	var w core.Widget = p.yaml
	if p.yaml == nil || !p.yaml.IsVisible() {
		if w = p.FieldWidget(key); w == nil {
			return false
		}
	}
	d.SetFocus(w)
	return true
}

// ReadOnly reports whether the panel cannot edit: the editor is read-only,
// or its flavor reads no front matter. inputs.ValidateAll skips such a panel.
func (p *MetaPanel) ReadOnly() bool { return !p.editable }

// Validate checks the bound document's settings against the schema and
// reports whether they pass, so inputs.ValidateAll(page) covers the panel. On
// failure every field's error shows at once, whatever the focus, and a
// collapsed panel opens so the user sees them. An error clears on the next
// edit that fixes it.
func (p *MetaPanel) Validate() bool {
	if p.ed == nil || !p.ed.metaEditable() {
		return true
	}
	m := MetaOf(p.ed.Doc)
	ok := true
	if m != nil && !m.Valid() && m.Syntax() == MetaYAML {
		ok = false
	}
	if len(p.problems()) > 0 {
		ok = false
	}
	for _, c := range p.controls {
		if c.local() != "" {
			ok = false
		}
	}
	if ok {
		return true
	}
	p.forced = true
	if m != nil {
		p.expanded = true
	}
	p.sync(false)
	return false
}

// problems returns the schema's errors for the document by field key, the
// first message of each.
func (p *MetaPanel) problems() map[string]string {
	out := map[string]string{}
	if p.ed == nil || p.ed.Doc == nil {
		return out
	}
	for _, d := range MetaValidator(p.schema, p.contexts...)(context.Background(), p.ed.Doc) {
		if d.Severity != SeverityError || d.MetaKey == "" || out[d.MetaKey] != "" {
			continue
		}
		out[d.MetaKey] = d.Message
	}
	return out
}

// inlineMessage is a diagnostic's text as the field under its label shows
// it: the label is already above it, so a leading "Label: " goes.
func inlineMessage(f MetaField, msg string) string {
	if rest, ok := strings.CutPrefix(msg, f.Label+": "); ok && rest != "" {
		r := []rune(rest)
		r[0] = unicode.ToUpper(r[0])
		return string(r)
	}
	return msg
}

// refreshErrors shows each field's error, or clears it. Errors are held back
// while focus is inside the panel (a half-typed value is not a mistake yet)
// and show once it leaves, or when Validate asked for them.
func (p *MetaPanel) refreshErrors() {
	reveal := !p.inside || p.forced
	var found map[string]string
	if reveal {
		found = p.problems()
	}
	for _, c := range p.controls {
		msg := ""
		if reveal {
			if msg = c.local(); msg == "" {
				msg = inlineMessage(c.field, found[c.field.Key])
			}
		}
		c.show(msg)
	}
}

// focusInside reports whether the focused widget is the panel or inside it.
func (p *MetaPanel) focusInside() bool {
	d := dispatch.ActiveDispatcher()
	if d == nil {
		return false
	}
	for w := d.Focused(); w != nil; w = w.Parent() {
		if w.Base() == p.Base() {
			return true
		}
	}
	return false
}

// onForm reports whether f has a control on the form here: it applies in the
// panel's contexts, its feature group is in use, and it is not YAML-only or a
// record (records are rows).
func (p *MetaPanel) onForm(f MetaField) bool {
	if f.YAMLOnly || f.Type == MetaFieldRecord || !f.AppliesIn(p.contexts...) {
		return false
	}
	return f.Group == "" || p.groups[f.Group]
}

// ensureForm builds the controls and the grid that holds them when the
// schema, context, groups or people changed since they were last built.
func (p *MetaPanel) ensureForm() {
	if p.formHost != nil && !p.formDirty {
		return
	}
	p.formDirty = false
	tok := theme.Active().Tokens
	gap := tok.Space(theme.GapUnitDefault)
	host := inputs.NewContainer(p.ID() + "-form")
	host.SetVariant(theme.ContainerPlain)
	host.SetStretch(1, 0)
	host.SetLayout(layout.NewAutoGridLayout(tok.Space(metaFormColumnUnits), gap, gap))
	p.controls = p.controls[:0]
	for _, f := range p.schema.Fields {
		if !p.onForm(f) {
			continue
		}
		c := p.newControl(f)
		p.controls = append(p.controls, c)
		host.AddChild(c.root)
	}
	p.formHost = host
}

// rebuildRows is the form area: the schema-driven form in the form view, and
// under it (or alone, in the YAML view) the read-only records as label and
// value rows. reload says the controls may be overwritten from the document:
// false while the change is the panel's own edit, so typing is not
// interrupted.
func (p *MetaPanel) rebuildRows(m *Meta, show, reload bool) {
	for _, c := range append([]core.Widget(nil), p.rows.Children()...) {
		if p.formHost != nil && c == p.formHost {
			// The form host is owned across rebuilds and re-added below; it
			// must survive, not be torn down.
			p.rows.DetachChild(c)
			continue
		}
		p.rows.RemoveChild(c)
	}
	showForm := show && !p.yamlView
	if showForm {
		fresh := p.formHost == nil || p.formDirty
		p.ensureForm()
		p.rows.AddChild(p.formHost)
		for _, c := range p.controls {
			c.lock(!p.editable)
			if reload || fresh {
				p.loading(func() { c.load(m) })
			}
		}
		p.refreshErrors()
	}
	var keys []string
	switch {
	case !show:
	case p.yamlView:
		keys = p.readOnlyKeys(m)
	default:
		keys = p.recordKeys(m)
	}
	p.addRecordRows(m, keys)
	p.rows.SetVisible(showForm || len(keys) > 0)
	p.toggle.SetTooltip(p.yamlOnlyTip(m, show && !p.yamlView))
}

// recordKeys lists the keys of m that belong to record fields shown here.
func (p *MetaPanel) recordKeys(m *Meta) []string {
	var keys []string
	for _, k := range m.Keys() {
		f, ok := p.schema.Field(k)
		if ok && f.Type == MetaFieldRecord && f.AppliesIn(p.contexts...) && (f.Group == "" || p.groups[f.Group]) {
			keys = append(keys, k)
		}
	}
	return keys
}

// yamlOnlyTip names the keys the form has no field for, which only the YAML
// view shows, for the toggle's tooltip. Keys of read-only fields are left
// out: they are in no YAML text either.
func (p *MetaPanel) yamlOnlyTip(m *Meta, on bool) string {
	if !on {
		return ""
	}
	skip := map[string]bool{}
	for _, k := range p.readOnlyKeys(m) {
		skip[k] = true
	}
	var keys []string
	for _, k := range m.Keys() {
		if skip[k] {
			continue
		}
		if f, ok := p.schema.Field(k); ok && p.onForm(f) {
			continue
		}
		keys = append(keys, k)
	}
	if len(keys) == 0 {
		return ""
	}
	return metaYAMLOnlyTip + strings.Join(keys, ", ")
}

// addRecordRows adds a label and value row under the form for each key.
func (p *MetaPanel) addRecordRows(m *Meta, keys []string) {
	gap := theme.Active().Tokens.Space(theme.GapUnitDefault)
	for i, k := range keys {
		label := k
		if f, ok := p.schema.Field(k); ok && f.Label != "" {
			label = f.Label
		}
		v, _ := m.Get(k)
		row := inputs.NewContainer(p.ID() + "-row-" + strconv.Itoa(i))
		row.SetVariant(theme.ContainerPlain)
		row.SetStretch(1, 0)
		row.SetLayout(layout.NewHorizontalLayout(gap))
		name := inputs.NewLabel(row.ID()+"-name", label)
		name.Typography = theme.UITextStyleLabel
		name.TextColor = theme.ColorValue{Token: "OnSurfaceVariant"}
		name.SetMinSize(theme.Active().Tokens.Space(metaRecordLabelUnits), 0)
		val := inputs.NewLabel(row.ID()+"-value", metaDisplay(v))
		val.Typography = theme.UITextStyleBody
		val.TextColor = theme.ColorValue{Token: "OnSurface"}
		val.Truncate = inputs.TruncateEllipsis
		val.Align = inputs.TextAlignLeft
		val.SetStretch(1, 0)
		val.SetMinSize(0, 0)
		row.AddChild(name)
		row.AddChild(val)
		p.rows.AddChild(row)
	}
}
