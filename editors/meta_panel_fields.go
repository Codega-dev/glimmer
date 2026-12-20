package editors

import (
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// Geometry of the form, all multiples of the grid unit.
const (
	metaFormColumnUnits = 60 // narrowest a form column gets before the grid drops to one
	metaHelpIndentUnits = 7  // a switch's help text lines up under its title
	metaLongTextRows    = 3
	metaLongTextMaxRows = 8
)

// metaNumberText is the text a number field accepts: whole or decimal,
// optionally negative.
var metaNumberText = regexp.MustCompile(`^-?\d+(\.\d+)?$`)

const metaNumberMessage = "Use a whole or decimal number, like 3 or -1."

// metaControl is one field's control in the form: the widget tree the grid
// holds, and the few things the panel does with it.
type metaControl struct {
	field MetaField
	root  core.Widget // what the grid holds
	input core.Widget // the widget a user types in (or toggles)

	// load shows the document's value; it never writes. It is called under
	// the panel's pushing guard.
	load func(m *Meta)
	// lock sets the control read-only, or editable again.
	lock func(readOnly bool)
	// show displays msg as the field's error, or clears it when "".
	show func(msg string)
	// local is a problem only the control can see (text that is not a
	// number yet), or "".
	local func() string
}

// errorSurface is the error API every text-like input shares.
type errorSurface interface {
	SetError(bool)
	SetErrorText(string)
}

// showOn returns a show func for an input with the shared error API.
func showOn(w errorSurface) func(string) {
	return func(msg string) {
		w.SetError(msg != "")
		w.SetErrorText(msg)
	}
}

// helpFor is the help text of f in the panel's contexts: the first context
// with its own text wins over the field's general help.
func (p *MetaPanel) helpFor(f MetaField) string {
	for _, c := range p.contexts {
		if h := f.ContextHelp[c]; h != "" {
			return h
		}
	}
	return f.Help
}

// newControl builds the control for f, wired to write through the panel.
// Record fields have none: they are rows.
func (p *MetaPanel) newControl(f MetaField) *metaControl {
	id := p.ID() + "-f-" + f.Key
	var c *metaControl
	switch f.Type {
	case MetaFieldLongText:
		c = p.textControl(id, f, true)
	case MetaFieldNumber:
		c = p.numberControl(id, f)
	case MetaFieldSwitch:
		c = p.switchControl(id, f)
	case MetaFieldDate:
		c = p.dateControl(id, f)
	case MetaFieldPerson:
		c = p.personControl(id, f)
	case MetaFieldTags:
		c = p.tagsControl(id, f)
	case MetaFieldChoice:
		c = p.choiceControl(id, f)
	default:
		c = p.textControl(id, f, false)
	}
	c.field = f
	b := c.root.Base()
	if f.Wide {
		b.SetGridSpan(core.SpanFull)
	}
	b.SetStretch(1, 0)
	if c.input != nil {
		p.RouteUndoKeys(c.input)
	}
	return c
}

// valueOf is the document's value for f under whichever spelling the file
// uses.
func (p *MetaPanel) valueOf(f MetaField, m *Meta) (MetaValue, bool) {
	if m == nil {
		return MetaValue{}, false
	}
	return m.Get(p.keyOf(f, m))
}

// keyOf is the spelling of f the file already uses (the key first, then the
// aliases in order), or the key when it has none, so the form never adds a
// second, competing spelling.
func (p *MetaPanel) keyOf(f MetaField, m *Meta) string {
	if m != nil {
		for _, k := range append([]string{f.Key}, f.Aliases...) {
			if _, ok := m.Get(k); ok {
				return k
			}
		}
	}
	return f.Key
}

// put writes v as f's value as one metadata op. It does nothing while the
// panel is loading a value into the control, and for a read-only field or
// editor.
func (p *MetaPanel) put(f MetaField, v MetaValue) {
	if !p.canWrite(f) {
		return
	}
	p.committing = true
	defer func() { p.committing = false }()
	p.ed.SetMetaValue(p.keyOf(f, MetaOf(p.ed.Doc)), v)
	p.settled()
}

// drop removes f's key (under the spelling the file uses).
func (p *MetaPanel) drop(f MetaField) {
	if !p.canWrite(f) {
		return
	}
	p.committing = true
	defer func() { p.committing = false }()
	p.ed.RemoveMetaKey(p.keyOf(f, MetaOf(p.ed.Doc)))
	p.settled()
}

// canWrite reports whether an edit of f should reach the document now.
func (p *MetaPanel) canWrite(f MetaField) bool {
	if p.pushing || p.ed == nil || f.ReadOnly || !p.ed.metaEditable() {
		return false
	}
	m := MetaOf(p.ed.Doc)
	return m == nil || m.Valid()
}

// settled follows an edit of the panel's own: a forced error display ends,
// and the errors are re-read from the document.
func (p *MetaPanel) settled() {
	p.forced = false
	p.refreshErrors()
}

// loading runs fn with the panel's pushing guard up, so the control's own
// change event is not taken for an edit.
func (p *MetaPanel) loading(fn func()) {
	was := p.pushing
	p.pushing = true
	defer func() { p.pushing = was }()
	fn()
}

// putText writes s as f's value, or removes the key when s is empty.
func (p *MetaPanel) putText(f MetaField, s string) {
	if s == "" {
		p.drop(f)
		return
	}
	p.put(f, MetaValue{Kind: MetaString, Str: s})
}

// textControl is a TextInput; longText makes it multi-line. A value that is
// a list or a map is shown as read-only text, so a form edit cannot flatten
// it.
func (p *MetaPanel) textControl(id string, f MetaField, longText bool) *metaControl {
	ti := inputs.NewTextInput(id)
	ti.SetLabel(f.Label)
	ti.SetPlaceholder(f.Placeholder)
	ti.SetRequired(f.Required)
	if longText {
		ti.Multiline = true
		ti.MinRows = metaLongTextRows
		ti.MaxRows = metaLongTextMaxRows
	}
	structured := false
	readOnly := false
	apply := func() { ti.SetReadOnly(readOnly || structured || f.ReadOnly) }
	ti.SubscribeChanged(func(s string) {
		if !structured {
			p.putText(f, s)
		}
	})
	return &metaControl{
		root: ti, input: ti,
		load: func(m *Meta) {
			v, ok := p.valueOf(f, m)
			structured = ok && (v.Kind == MetaList || v.Kind == MetaMap)
			text := ""
			switch {
			case structured:
				text = strings.TrimRight(renderMetaPair(p.keyOf(f, m), v, "\n"), "\n")
			case ok && v.Kind != MetaNull:
				text, _ = metaScalar(v)
				if lex, has := m.Lexeme(p.keyOf(f, m)); has && v.Kind != MetaString {
					text = lex
				}
			}
			if ti.Text() != text {
				ti.SetText(text)
			}
			ti.SetHelperText(p.helpFor(f))
			apply()
		},
		lock:  func(ro bool) { readOnly = ro; apply() },
		show:  showOn(ti),
		local: func() string { return "" },
	}
}

// numberControl is a TextInput that writes only text that is a number, and
// keeps half-typed text ("-") locally without writing it. Zero shows blank,
// as a missing value does.
func (p *MetaPanel) numberControl(id string, f MetaField) *metaControl {
	ti := inputs.NewTextInput(id)
	ti.SetLabel(f.Label)
	ti.SetPlaceholder(f.Placeholder)
	ti.SetRequired(f.Required)
	ti.SubscribeChanged(func(s string) {
		t := strings.TrimSpace(s)
		switch {
		case t == "":
			p.drop(f)
		case metaNumberText.MatchString(t):
			n, err := strconv.ParseFloat(t, 64)
			if err == nil {
				p.put(f, MetaValue{Kind: MetaNumber, Num: n})
			}
		}
	})
	return &metaControl{
		root: ti, input: ti,
		load: func(m *Meta) {
			text := ""
			if v, ok := p.valueOf(f, m); ok && v.Kind != MetaNull {
				switch {
				case v.Kind == MetaNumber && v.Num == 0:
				case v.Kind == MetaNumber:
					text = strconv.FormatFloat(v.Num, 'f', -1, 64)
				default:
					text = metaDisplay(v)
				}
			}
			if ti.Text() != text {
				ti.SetText(text)
			}
			ti.SetHelperText(p.helpFor(f))
		},
		lock: func(ro bool) { ti.SetReadOnly(ro || f.ReadOnly) },
		show: showOn(ti),
		local: func() string {
			t := strings.TrimSpace(ti.Text())
			if t == "" || metaNumberText.MatchString(t) {
				return ""
			}
			return metaNumberMessage
		},
	}
}

// switchControl is a Checkbox with a title and, under it, the help text or
// the error. The rule is one: the value on writes true; off removes the key,
// or writes false when the field is on by default. Invert shows the opposite
// of the value.
func (p *MetaPanel) switchControl(id string, f MetaField) *metaControl {
	cb := inputs.NewCheckbox(id, []string{f.Label})
	help := inputs.NewLabel(id+"-help", "")
	help.Typography = theme.UITextStyleBody
	help.TextColor = theme.ColorValue{Token: "OnSurfaceVariant"}
	help.Wrap = true
	help.SetStretch(1, 0)
	help.SetMinSize(0, 0)
	pad := inputs.NewContainer(id + "-indent")
	pad.SetVariant(theme.ContainerPlain)
	pad.SetMinSize(theme.Active().Tokens.Space(metaHelpIndentUnits), 0)

	under := inputs.NewContainer(id + "-under")
	under.SetVariant(theme.ContainerPlain)
	under.SetStretch(1, 0)
	under.SetLayout(layout.NewHorizontalLayout(0))
	under.AddChild(pad)
	under.AddChild(help)

	root := inputs.NewContainer(id + "-root")
	root.SetVariant(theme.ContainerPlain)
	root.SetStretch(1, 0)
	root.SetLayout(layout.NewVerticalLayout(0))
	root.AddChild(cb)
	root.AddChild(under)

	errMsg := ""
	paintHelp := func() {
		text := p.helpFor(f)
		color := "OnSurfaceVariant"
		if errMsg != "" {
			text, color = errMsg, "Error"
		}
		help.SetText(text)
		help.TextColor = theme.ColorValue{Token: theme.ColorToken(color)}
		under.SetVisible(text != "")
	}
	cb.SubscribeChanged(func([]int) {
		if p.pushing {
			return
		}
		value := cb.Checked() != f.Invert
		switch {
		case value:
			p.put(f, MetaValue{Kind: MetaBool, Bool: true})
		case f.DefaultOn:
			p.put(f, MetaValue{Kind: MetaBool, Bool: false})
		default:
			p.drop(f)
		}
	})
	return &metaControl{
		root: root, input: cb,
		load: func(m *Meta) {
			value := f.DefaultOn
			if v, ok := p.valueOf(f, m); ok && v.Kind == MetaBool {
				value = v.Bool
			}
			cb.SetChecked(value != f.Invert)
			paintHelp()
		},
		lock:  func(ro bool) { cb.SetEnabled(!ro && !f.ReadOnly) },
		show:  func(msg string) { errMsg = msg; paintHelp() },
		local: func() string { return "" },
	}
}

// metaDateLayout is the layout of a bare YAML date.
const metaDateLayout = "2006-01-02"

// dateField is what the form needs of datetime.DateField. editors cannot
// import datetime (its tests import every widget package, editors among
// them), so the field is made through the catalog and used through this.
type dateField interface {
	core.Widget
	SetLabel(string)
	SetRequired(bool)
	SetHelperText(string)
	SetReadOnly(bool)
	SetError(bool)
	SetErrorText(string)
	SetFormat(string)
	SetLocation(*time.Location)
	Value() time.Time
	SetValue(time.Time)
	Clear()
	SubscribeChanged(func(time.Time)) func()
}

// dateControl is a DateField in year-month-day order when the host links the
// datetime package, else a text input taking the same text. A complete date
// writes a bare date, and a cleared one removes the key.
func (p *MetaPanel) dateControl(id string, f MetaField) *metaControl {
	if e, ok := catalog.Get("DateField"); ok && e.New != nil {
		if df, ok := e.New(id).(dateField); ok {
			return p.dateFieldControl(df, f)
		}
	}
	return p.dateTextControl(id, f)
}

// dateFieldControl wires the segmented date field.
func (p *MetaPanel) dateFieldControl(df dateField, f MetaField) *metaControl {
	df.SetFormat(metaDateLayout)
	df.SetLocation(time.UTC)
	df.SetLabel(f.Label)
	df.SetRequired(f.Required)
	df.SubscribeChanged(func(t time.Time) {
		if p.pushing {
			return
		}
		if t.IsZero() {
			p.drop(f)
			return
		}
		p.put(f, MetaValue{Kind: MetaDate, Str: t.Format(metaDateLayout)})
	})
	return &metaControl{
		root: df, input: df,
		load: func(m *Meta) {
			var t time.Time
			if v, ok := p.valueOf(f, m); ok && (v.Kind == MetaDate || v.Kind == MetaString) {
				t, _ = time.ParseInLocation(metaDateLayout, v.Str, time.UTC)
			}
			if !df.Value().Equal(t) {
				if t.IsZero() {
					df.Clear()
				} else {
					df.SetValue(t)
				}
			}
			df.SetHelperText(p.helpFor(f))
		},
		lock:  func(ro bool) { df.SetReadOnly(ro || f.ReadOnly) },
		show:  showOn(df),
		local: func() string { return "" },
	}
}

// dateTextControl is the date as text, for a host without the date field.
func (p *MetaPanel) dateTextControl(id string, f MetaField) *metaControl {
	ti := inputs.NewTextInput(id)
	ti.SetLabel(f.Label)
	ti.SetPlaceholder("YYYY-MM-DD")
	ti.SetRequired(f.Required)
	validDate := func(s string) bool {
		_, err := time.Parse(metaDateLayout, s)
		return err == nil
	}
	ti.SubscribeChanged(func(s string) {
		switch t := strings.TrimSpace(s); {
		case t == "":
			p.drop(f)
		case validDate(t):
			p.put(f, MetaValue{Kind: MetaDate, Str: t})
		}
	})
	return &metaControl{
		root: ti, input: ti,
		load: func(m *Meta) {
			text := ""
			if v, ok := p.valueOf(f, m); ok {
				text, _ = metaScalar(v)
			}
			if ti.Text() != text {
				ti.SetText(text)
			}
			ti.SetHelperText(p.helpFor(f))
		},
		lock: func(ro bool) { ti.SetReadOnly(ro || f.ReadOnly) },
		show: showOn(ti),
		local: func() string {
			if t := strings.TrimSpace(ti.Text()); t != "" && !validDate(t) {
				return "Use a date like 2026-03-01."
			}
			return ""
		},
	}
}

// personControl is a free-entry ComboBox; the host's People source, when
// there is one, suggests names as the user types.
func (p *MetaPanel) personControl(id string, f MetaField) *metaControl {
	cb := inputs.NewComboBox(id, nil)
	cb.SetComboVariant(inputs.ComboFreeSolo)
	cb.SetLabel(f.Label)
	cb.SetPlaceholder(f.Placeholder)
	cb.SetRequired(f.Required)
	if p.people != nil {
		cb.SetQuerySource(p.people)
	}
	cb.SubscribeChanged(func(ev inputs.ComboChangeEvent) {
		if !p.pushing {
			p.putText(f, strings.TrimSpace(ev.Value))
		}
	})
	return &metaControl{
		root: cb, input: cb.Trigger(),
		load: func(m *Meta) {
			text := ""
			if v, ok := p.valueOf(f, m); ok {
				text, _ = metaScalar(v)
			}
			if cb.Value() != text {
				cb.SetValue(text)
			}
			cb.SetHelperText(p.helpFor(f))
		},
		lock:  func(ro bool) { cb.SetReadOnly(ro || f.ReadOnly) },
		show:  showOn(cb),
		local: func() string { return "" },
	}
}

// splitTags splits each entry on commas, semicolons and whitespace, drops
// repeats and keeps the first spelling.
func splitTags(in []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, s := range in {
		for _, w := range strings.FieldsFunc(s, func(r rune) bool {
			return r == ',' || r == ';' || unicode.IsSpace(r)
		}) {
			if !seen[w] {
				seen[w] = true
				out = append(out, w)
			}
		}
	}
	return out
}

// tagsControl is a ChipInput; the value is a block list, and empty removes
// the key.
func (p *MetaPanel) tagsControl(id string, f MetaField) *metaControl {
	ci := inputs.NewChipInput(id)
	ci.SetLabel(f.Label)
	ci.SetPlaceholder(f.Placeholder)
	ci.SetRequired(f.Required)
	ci.SubscribeChanged(func(vals []string) {
		if p.pushing {
			return
		}
		tags := splitTags(vals)
		if len(tags) != len(vals) || strings.Join(tags, "\x00") != strings.Join(vals, "\x00") {
			p.loading(func() { ci.SetValues(tags) })
		}
		if len(tags) == 0 {
			p.drop(f)
			return
		}
		list := MetaValue{Kind: MetaList}
		for _, t := range tags {
			list.Items = append(list.Items, MetaValue{Kind: MetaString, Str: t})
		}
		p.put(f, list)
	})
	return &metaControl{
		root: ci, input: ci,
		load: func(m *Meta) {
			var vals []string
			if v, ok := p.valueOf(f, m); ok {
				if v.Kind == MetaList {
					for _, it := range v.Items {
						if s, ok := metaScalar(it); ok {
							vals = append(vals, s)
						}
					}
				} else if s, ok := metaScalar(v); ok {
					vals = []string{s}
				}
			}
			vals = splitTags(vals)
			if strings.Join(ci.Values(), "\x00") != strings.Join(vals, "\x00") {
				ci.SetValues(vals)
			}
			ci.SetHelperText(p.helpFor(f))
		},
		lock:  func(ro bool) { ci.SetReadOnly(ro || f.ReadOnly) },
		show:  showOn(ci),
		local: func() string { return "" },
	}
}

// choiceControl is a select ComboBox over the field's choices; clearing it
// (allowed unless the field is required) removes the key.
func (p *MetaPanel) choiceControl(id string, f MetaField) *metaControl {
	cb := inputs.NewComboBox(id, nil)
	pairs := make([]inputs.ComboOption, len(f.Choices))
	for i, ch := range f.Choices {
		label := ch.Label
		if label == "" {
			label = ch.Value
		}
		pairs[i] = inputs.ComboOption{Value: ch.Value, Label: label}
	}
	cb.SetOptionPairs(pairs)
	cb.SetLabel(f.Label)
	cb.SetPlaceholder(f.Placeholder)
	cb.SetRequired(f.Required)
	cb.Clearable = !f.Required
	cb.SubscribeChanged(func(ev inputs.ComboChangeEvent) {
		if !p.pushing {
			p.putText(f, ev.Value)
		}
	})
	return &metaControl{
		root: cb, input: cb.Trigger(),
		load: func(m *Meta) {
			text := ""
			if v, ok := p.valueOf(f, m); ok {
				text, _ = metaScalar(v)
			}
			if cb.Value() != text {
				cb.SetValue(text)
			}
			cb.SetHelperText(p.helpFor(f))
		},
		lock:  func(ro bool) { cb.SetReadOnly(ro || f.ReadOnly) },
		show:  showOn(cb),
		local: func() string { return "" },
	}
}
