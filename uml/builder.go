package uml

import (
	"fmt"
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// classNodeWidget composes a ClassNode into a glimmer widget tree by
// assembling a Card. Field rows are read-only Labels. In an editable diagram
// the methods live in a collapsed section so they hide by default; a read-only
// one (a figure, which has nobody to expand it) shows every row, leaves out a
// compartment with nothing in it, and draws a class that carries an Href as a
// link (a Tooltip alone shows the tooltip), publishing a click through follow.
func classNodeWidget(c ClassNode, readOnly bool, follow func(string)) core.Widget {
	fieldRows := make([]core.Widget, len(c.Fields))
	for i, f := range c.Fields {
		fieldRows[i] = memberLabel(fmt.Sprintf("uml_%s_field_%d", c.NodeID, i), FormatField(f), f.Classifier)
	}
	methodRows := make([]core.Widget, len(c.Methods))
	for i, m := range c.Methods {
		methodRows[i] = memberLabel(fmt.Sprintf("uml_%s_method_%d", c.NodeID, i), FormatMethod(m), m.Classifier)
	}
	card := Card{NodeID: c.NodeID, Header: c.Name, Stereotype: c.Stereotype, Flat: readOnly}
	if readOnly {
		if len(fieldRows) > 0 {
			card.Sections = append(card.Sections, Section{Rows: fieldRows})
		}
		if len(methodRows) > 0 {
			card.Sections = append(card.Sections, Section{Rows: methodRows})
		}
	} else {
		card.Sections = []Section{
			{Rows: fieldRows},
			{Title: "methods", Rows: methodRows, Collapsed: true},
		}
	}
	w := card.Build()
	if readOnly {
		applyLook(w, c.Look)
	}
	if readOnly && (c.Href != "" || c.Tooltip != "") {
		return newLinkedClass(c, w, follow)
	}
	return w
}

// applyLook lays a class's own colours over the card built for it: the box's
// fill and outline, and the ink of every label in it. A zero field changes
// nothing, so an unstyled class is the card as built.
func applyLook(card core.Widget, l ClassLook) {
	if box, ok := card.(*inputs.Container); ok {
		if !l.Fill.IsZero() {
			box.Fill = l.Fill
		}
		if !l.Outline.IsZero() {
			box.BorderColor = l.Outline
		}
		if l.OutlineWidth != nil {
			box.BorderWidth = *l.OutlineWidth
		}
	}
	if l.Ink.IsZero() {
		return
	}
	ink := l.Ink.Resolve(theme.Active().Tokens)
	var walk func(core.Widget)
	walk = func(w core.Widget) {
		if lbl, ok := w.(*inputs.Label); ok {
			lbl.SetTextColor(ink)
		}
		for _, ch := range w.Children() {
			walk(ch)
		}
	}
	walk(card)
}

// memberLabel is one member row: abstract members draw in italics and static
// ones underlined.
func memberLabel(id, text string, cl Classifier) core.Widget {
	lbl := inputs.NewLabel(id, text)
	switch cl {
	case ClassifierAbstract:
		lbl.TextAttr = italicAttr()
	case ClassifierStatic:
		lbl.SetUnderline(true)
	}
	return lbl
}

// italicAttr is the Body face in italics. Label carries no italic setter, so
// the attribute is built from the role a plain Label resolves to.
func italicAttr() *render.TextAttr {
	a := render.TextAttr{Proportional: true}
	if base := inputs.UITextAttr(theme.UITextStyleBody); base != nil {
		a = *base
	}
	a.Italic = true
	return &a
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

// figurePackageWidget is a package's title in a figure: plain text at the top
// left of the frame, as a flowchart or state group draws its title, with the
// Graph's frame as the only chrome. An editable package keeps PackageWidget's
// strip.
func figurePackageWidget(p Package) core.Widget {
	return inputs.NewLabel("uml_pkg_"+p.NodeID+"_name", p.Name)
}

// FormatField returns the canonical UML rendering of a field row, e.g.
// "+ email: string [required,email]". Exposed so callers can preview a
// field's display string outside the widget tree.
func FormatField(f Field) string {
	var b strings.Builder
	writeVisibility(&b, f.Visibility)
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
	writeVisibility(&b, m.Visibility)
	if m.Text != "" {
		b.WriteString(m.Text)
		return b.String()
	}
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

// writeVisibility writes the mark and the space after it; VisNone writes
// nothing, so the row starts at its text.
func writeVisibility(b *strings.Builder, v Visibility) {
	if v == VisNone {
		return
	}
	b.WriteString(visibilityRune(v))
	b.WriteByte(' ')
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
