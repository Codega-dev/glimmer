package catalog

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

// RowConditionalHost is a widget that evaluates per-row fields itself. A
// Conditional list for a PerRow field is handed to it whole — by ApplyVariant
// for a variant's FieldConditionals, or by a host for an instance's — and the
// widget evaluates it against each row at paint. An empty list clears the
// field's conditions.
//
// **invariant:** a host only receives lists for fields it declares PerRow.
type RowConditionalHost interface {
	SetRowConditionals(field string, rows []Conditional)
}

// SplitChildField splits a namespaced descendant field ("TreeCell.CellBorder")
// into kind base and field. Plain field names (no dot, or a dot-prefix that
// names no virtual kind) return isChild=false — field names are Go
// identifiers, so a dot always marks a descendant address.
func SplitChildField(name string) (base, field string, isChild bool) {
	base, field, ok := strings.Cut(name, ".")
	if !ok {
		return "", "", false
	}
	if _, _, kok := VirtualChildSpecs(base); !kok {
		return "", "", false
	}
	return base, field, true
}

// EncodeFieldValue renders v, a value of fs's Go type, in the string form a
// Conditional stores: bools as true/false, numbers in decimal, colours in
// their storage form (a token reference or #RRGGBBAA), gradients in theirs
// (an angle plus stops), dimensions as a token name or pixel count, enums by
// option label, strings as themselves. ok is false for a value the field type
// cannot carry.
func EncodeFieldValue(fs FieldSpec, v any) (string, bool) {
	switch fs.Type {
	case FieldBool:
		b, ok := v.(bool)
		return strconv.FormatBool(b), ok
	case FieldInt:
		switch n := v.(type) {
		case int:
			return strconv.Itoa(n), true
		case int64:
			return strconv.FormatInt(n, 10), true
		}
		return "", false
	case FieldFloat:
		f, ok := v.(float64)
		return strconv.FormatFloat(f, 'f', -1, 64), ok
	case FieldColor:
		c, ok := v.(theme.ColorValue)
		if !ok {
			return "", false
		}
		if c.IsZero() {
			return "", true
		}
		return c.String(), true
	case FieldDim:
		d, ok := v.(theme.DimValue)
		if !ok {
			return "", false
		}
		if d.Token != "" {
			return string(d.Token), true
		}
		return strconv.Itoa(d.Literal), true
	case FieldGradient:
		g, ok := v.(theme.GradientValue)
		if !ok {
			return "", false
		}
		return g.String(), true
	case FieldEnum:
		for _, o := range fs.Options {
			if o.Value == v {
				return o.Label, true
			}
		}
		return "", false
	case FieldFunc:
		return "", false
	}
	s, ok := v.(string)
	return s, ok
}

// DecodeFieldValue is EncodeFieldValue's inverse: it parses s into a value of
// fs's Go type, ready for fs.Set. An empty colour or gradient decodes to its
// zero value ("keep the derived default").
func DecodeFieldValue(fs FieldSpec, s string) (any, error) {
	switch fs.Type {
	case FieldBool:
		return strconv.ParseBool(strings.TrimSpace(s))
	case FieldInt:
		return strconv.Atoi(strings.TrimSpace(s))
	case FieldFloat:
		return strconv.ParseFloat(strings.TrimSpace(s), 64)
	case FieldColor:
		if strings.TrimSpace(s) == "" {
			return theme.ColorValue{}, nil
		}
		c, ok := theme.ParseColorValue(s)
		if !ok {
			return nil, fmt.Errorf("catalog: %q is not a colour", s)
		}
		return c, nil
	case FieldDim:
		t := strings.TrimSpace(s)
		if n, err := strconv.Atoi(t); err == nil {
			return theme.DimValue{Literal: n}, nil
		}
		if t == "" {
			return theme.DimValue{}, nil
		}
		return theme.DimValue{Token: theme.DimToken(t)}, nil
	case FieldGradient:
		g, ok := theme.ParseGradientValue(strings.TrimSpace(s))
		if !ok {
			return nil, fmt.Errorf("catalog: %q is not a gradient", s)
		}
		return g, nil
	case FieldEnum:
		for _, o := range fs.Options {
			if strings.EqualFold(o.Label, strings.TrimSpace(s)) {
				return o.Value, nil
			}
		}
		return nil, fmt.Errorf("catalog: %q is not an option of %s", s, fs.Name)
	case FieldFunc:
		return nil, fmt.Errorf("catalog: %s cannot carry a conditional value", fs.Name)
	case FieldString:
		switch fs.Default.(type) {
		case nil, string:
			return s, nil
		default:
			return nil, fmt.Errorf("catalog: %s takes a list, not one value", fs.Name)
		}
	}
	return s, nil
}

// Conditionable reports whether fs can carry conditions: every editable value
// type except a callback, which has no value to choose between.
func Conditionable(fs FieldSpec) bool {
	return fs.Type != FieldFunc && fs.Get != nil && fs.Set != nil
}

// FieldSpecFor finds base's field name across Fields, Features and Style,
// then the base's virtual child kinds, then across the CommonFields every
// widget carries. A virtual child kind (TreeCell) resolves through the
// owning parent's kind specs — the same fallback the variant Descendants
// machinery uses, so conditions.Bind, the property panel, and IsPerRowField
// all address kind fields without special cases. Kind names cannot shadow
// base fields (Register refuses), so a plain name resolves unambiguously.
// FieldSpecFor is goroutine-safe and returns a deep copy: no slice in the
// result shares storage with the registry.
func FieldSpecFor(base, name string) (FieldSpec, bool) {
	w, ok := Get(base)
	if !ok {
		if _, specs, kok := VirtualChildSpecs(base); kok {
			for _, f := range specs {
				if f.Name == name {
					return f, true
				}
			}
		}
		return FieldSpec{}, false
	}
	for _, f := range w.AllFields() {
		if f.Name == name {
			return f, true
		}
	}
	for _, kk := range w.ChildKinds {
		for _, f := range kk.Specs {
			if f.Name == name {
				return f, true
			}
		}
	}
	for _, f := range CommonFields() {
		if f.Name == name {
			return f, true
		}
	}
	return FieldSpec{}, false
}

// CommonFields are the fields every widget has by virtue of being one — they
// live on core.BaseWidget, so no widget's registration lists them. Visible is
// the one a host edits: it is how a page shows a control only when
// something holds (a condition) or hides it outright. StackAlignH and
// StackAlignV place a child of a stack layout; every other layout ignores
// them. A widget never given an alignment keeps the default (Stretch), so
// saving writes no alignment for it.
func CommonFields() []FieldSpec {
	return []FieldSpec{
		{
			Name: "Visible", Label: "Visible", Type: FieldBool, Default: true,
			Doc: "Show the widget. Give it conditions to show it only when something on the page holds.",
			Get: func(w core.Widget) any { return w.Base().OwnVisible() },
			Set: func(w core.Widget, v any) { w.Base().SetVisible(v.(bool)); w.Base().Repaint() },
		},
		{
			Name: "StackAlignH", Label: "Stack align H", Type: FieldEnum, Default: core.StackAlignStretch,
			Options: []FieldOption{
				{Value: core.StackAlignStretch, Label: "Stretch"},
				{Value: core.StackAlignStart, Label: "Start"},
				{Value: core.StackAlignCenter, Label: "Center"},
				{Value: core.StackAlignEnd, Label: "End"},
			},
			Doc: "Place a child of a stack layout on the horizontal axis; every other layout ignores it.",
			Get: func(w core.Widget) any { return w.Base().StackAlignH() },
			Set: func(w core.Widget, v any) { w.Base().SetStackAlignH(v.(core.StackAlign)); w.Base().Repaint() },
		},
		{
			Name: "StackAlignV", Label: "Stack align V", Type: FieldEnum, Default: core.StackAlignStretch,
			Options: []FieldOption{
				{Value: core.StackAlignStretch, Label: "Stretch"},
				{Value: core.StackAlignStart, Label: "Start"},
				{Value: core.StackAlignCenter, Label: "Center"},
				{Value: core.StackAlignEnd, Label: "End"},
			},
			Doc: "Place a child of a stack layout on the vertical axis; every other layout ignores it.",
			Get: func(w core.Widget) any { return w.Base().StackAlignV() },
			Set: func(w core.Widget, v any) { w.Base().SetStackAlignV(v.(core.StackAlign)); w.Base().Repaint() },
		},
	}
}
