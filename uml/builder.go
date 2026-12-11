package uml

import (
	"fmt"
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
)

// classNodeWidget composes a ClassNode into a glimmer widget tree by
// assembling a Card. Field rows are read-only Labels; methods live in a
// collapsed section so they hide by default.
func classNodeWidget(c ClassNode) core.Widget {
	header := c.Name
	if c.Stereotype != "" {
		header = c.Stereotype + "\n" + c.Name
	}
	fieldRows := make([]core.Widget, len(c.Fields))
	for i, f := range c.Fields {
		fieldRows[i] = inputs.NewLabel(
			fmt.Sprintf("uml_%s_field_%d", c.NodeID, i),
			FormatField(f),
		)
	}
	methodRows := make([]core.Widget, len(c.Methods))
	for i, m := range c.Methods {
		methodRows[i] = inputs.NewLabel(
			fmt.Sprintf("uml_%s_method_%d", c.NodeID, i),
			FormatMethod(m),
		)
	}
	return Card{
		NodeID: c.NodeID,
		Header: header,
		Sections: []Section{
			{Rows: fieldRows},
			{Title: "methods", Rows: methodRows, Collapsed: true},
		},
	}.Build()
}

// PackageWidget builds the header strip for a Package node. The Graph's
// containment chrome (auto-expanded background rect) does the heavy lifting;
// this widget just labels the package. Exported so consumers (e.g. the host's
// "Tenant" palette entry) can reuse the same visual for their own
// containment-shaped nodes.
func PackageWidget(p Package) core.Widget {
	box := inputs.NewContainer("uml_pkg_" + p.NodeID)
	box.SetLayout(layout.NewVerticalLayout(0))
	box.AddChild(inputs.NewLabel("uml_pkg_"+p.NodeID+"_name", p.Name))
	return box
}

// FormatField returns the canonical UML rendering of a field row, e.g.
// "+ email: string [required,email]". Exposed so callers can preview a
// field's display string outside the widget tree.
func FormatField(f Field) string {
	var b strings.Builder
	b.WriteString(visibilityRune(f.Visibility))
	b.WriteByte(' ')
	b.WriteString(f.Name)
	if f.Type != "" {
		b.WriteString(": ")
		b.WriteString(f.Type)
	}
	if f.Validators != "" {
		b.WriteString(" [")
		b.WriteString(f.Validators)
		b.WriteByte(']')
	}
	return b.String()
}

// FormatMethod returns the canonical UML rendering of a method signature,
// e.g. "+ feed(food: Food) -> error".
func FormatMethod(m Method) string {
	var b strings.Builder
	b.WriteString(visibilityRune(m.Visibility))
	b.WriteByte(' ')
	b.WriteString(m.Name)
	b.WriteByte('(')
	for i, p := range m.Params {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(p.Name)
		if p.Type != "" {
			b.WriteString(": ")
			b.WriteString(p.Type)
		}
	}
	b.WriteByte(')')
	if m.ReturnType != "" {
		b.WriteString(" -> ")
		b.WriteString(m.ReturnType)
	}
	return b.String()
}

func visibilityRune(v Visibility) string {
	switch v {
	case VisPrivate:
		return "-"
	case VisProtected:
		return "#"
	case VisPackage:
		return "~"
	default:
		return "+"
	}
}
