package view

import (
	"math"
	"strings"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/uml"
)

func init() { registerBuilder(diagram.KindClass, buildClass) }

// buildClass turns a class diagram into its figure: a read-only uml.Diagram.
//
// **Requires:** d.Kind is KindClass; d.Graph may be nil (an empty figure).
// **Ensures:** every class is a box (stereotype lines for its annotations, its
// label and generic, attributes then methods in source order), every namespace
// a package around its members (nested as written), every note and lollipop
// interface a node, every relation a line with the decoration of each end, its
// cardinalities and its label; the arrangement is the same on every call for
// the same document. A click on a class with a link calls host.FollowLink; a
// callback does nothing. Raw statements are not drawn and change nothing else.
func buildClass(d *diagram.Doc, host Host) core.Widget {
	return newDiagramFigure("diagram.class", classDiagram(d, host), Summary(d))
}

// newDiagramFigure is the figure of a uml diagram: the same widget a graph
// figure is, around the diagram, so a host measures and lays it out alike.
func newDiagramFigure(id string, ud *uml.Diagram, summary string) *graphFigure {
	f := &graphFigure{BaseWidget: core.NewBaseWidget(id), graph: ud.Graph(), body: ud, summary: summary}
	f.SetSelf(f)
	f.AddChild(ud)
	return f
}

// classDiagram is the Figure diagram of d, arranged.
func classDiagram(d *diagram.Doc, host Host) *uml.Diagram {
	ud := uml.NewDiagram("class")
	if err := catalog.ApplyVariant(ud, "Diagram", "Figure"); err != nil {
		// The variant is registered by the uml package's own init; its
		// absence is a build error, not a document one.
		panic(err)
	}
	ud.SubscribeLinkFollowed(func(href string) {
		if host != nil {
			host.FollowLink(href)
		}
	})
	data := d.Graph
	if data == nil {
		return ud
	}
	// A namespace is added after the one that holds it, whatever order the
	// reader lists them in.
	for _, gr := range parentFirst(data.Groups) {
		_ = ud.AddPackage(uml.Package{NodeID: gr.ID, Name: namespaceName(gr), TenantID: gr.Parent})
	}
	for _, n := range data.Nodes {
		switch {
		case n.Shape == diagram.ShapeNote:
			_ = ud.AddNote(uml.Note{NodeID: n.ID, Text: n.Label.Plain(), TenantID: n.Group})
		case n.Shape == diagram.ShapeInterface:
			_ = ud.Graph().AddNode(&graphs.GraphNode{NodeID: n.ID, ParentID: n.Group, Widget: newInterfaceLabel(n)})
		default:
			_ = ud.AddClass(classNode(d, n))
		}
	}
	for _, e := range data.Edges {
		addClassRelation(ud, e)
	}
	ud.ArrangeCompact(arrangeDirection(d.Direction))
	return ud
}

// namespaceName is what a package shows for a namespace: its label, which is
// the name as the text gave it even where the id had to change to stay unique
// (`namespace A { class A }` has the id "A-namespace").
func namespaceName(gr *diagram.Group) string {
	if name := gr.Label.Plain(); name != "" {
		return name
	}
	if real, ok := gr.Extras.Get("mermaid", "ns"); ok && real != "" {
		return real
	}
	return gr.ID
}

// classNode is the uml class of a model node: its label with the generic as
// `<T>`, its annotations as stereotype lines, and its attributes then methods,
// each as the text Mermaid shows.
func classNode(d *diagram.Doc, n *diagram.Node) uml.ClassNode {
	c := uml.ClassNode{NodeID: n.ID, Name: n.Label.Plain(), TenantID: n.Group}
	var anns []string
	if n.Class != nil {
		if n.Class.Generic != "" {
			c.Name += diagram.GenericText("~" + n.Class.Generic + "~")
		}
		for _, a := range n.Class.Annotations {
			anns = append(anns, "«"+a+"»")
		}
		for _, m := range n.Class.Members {
			text := diagram.DecodeEntities(m.Display())
			cl := memberClassifier(m.Classifier)
			if m.Method {
				c.Methods = append(c.Methods, uml.Method{Visibility: uml.VisNone, Text: text, Classifier: cl})
			} else {
				c.Fields = append(c.Fields, uml.Field{Visibility: uml.VisNone, Name: text, Classifier: cl})
			}
		}
	}
	c.Stereotype = strings.Join(anns, "\n")
	if href, ok := linkHref(n.Link); ok {
		c.Href = href
	}
	c.Tooltip = n.Tooltip
	c.Look = classLook(nodeStyle(d, n))
	return c
}

// memberClassifier maps a member's `$` and `*` marks to the uml classifier.
func memberClassifier(c string) uml.Classifier {
	switch c {
	case diagram.ClassifierStatic:
		return uml.ClassifierStatic
	case diagram.ClassifierAbstract:
		return uml.ClassifierAbstract
	}
	return uml.ClassifierNone
}

// classLook is the colours a class's style asks for, as a node of any other
// diagram has them: `fill` the box, `stroke` and `stroke-width` its outline,
// `color` the text; a fill and no `color` draws in the more readable of the
// theme's two inks. Whatever the style leaves unset follows the theme.
func classLook(st diagram.Style) uml.ClassLook {
	var l uml.ClassLook
	tk := theme.Active().Tokens
	if st.Fill != nil {
		l.Fill = *st.Fill
	}
	if st.Stroke != nil {
		l.Outline = *st.Stroke
	}
	if st.StrokeWidth != nil && *st.StrokeWidth >= 0 {
		w := theme.DimValue{Literal: int(math.Round(*st.StrokeWidth))}
		l.OutlineWidth = &w
	}
	switch {
	case st.Color != nil:
		l.Ink = *st.Color
	case st.Fill != nil:
		l.Ink = theme.ColorValueForColor(resolveLook(st, tk).text)
	}
	return l
}

// interfaceGapMult is the room between a lollipop's name and its ball, as a
// Space multiple.
const interfaceGapMult = 2

// newInterfaceLabel is the name of a lollipop's interface: plain text, with the
// ball drawn by the line that leaves it.
func newInterfaceLabel(n *diagram.Node) core.Widget {
	l := inputs.NewLabel("class.iface."+n.ID, n.Label.Plain())
	l.Inert = true
	l.SetSelectable(false)
	l.Focusable = false
	// The ball is drawn at the edge of the box, on whichever side the line
	// leaves: keep it clear of the text on every side.
	gap := float64(theme.Active().Tokens.Space(interfaceGapMult))
	l.SetPaddingLeft(gap)
	l.SetPaddingRight(gap)
	l.SetPaddingTop(gap / 2)
	l.SetPaddingBottom(gap / 2)
	return l
}

// classEnd maps an endpoint decoration to the uml end that draws it. A marker
// the class grammar has no form of draws as an arrow, so the direction reads.
func classEnd(m diagram.Marker) uml.End {
	switch m {
	case diagram.MarkerNone:
		return uml.EndNone
	case diagram.MarkerTriangleOpen:
		return uml.EndInheritance
	case diagram.MarkerDiamondFilled:
		return uml.EndComposition
	case diagram.MarkerDiamondOpen:
		return uml.EndAggregation
	case diagram.MarkerLollipop:
		return uml.EndLollipop
	}
	return uml.EndArrow
}

// addClassRelation draws model edge e: the line, a decoration at each end, the
// cardinalities and the label. A line to the same class is a loop, with its
// label above it so the label does not cover the loop.
func addClassRelation(ud *uml.Diagram, e *diagram.Edge) {
	err := ud.AddRelation(uml.Relation{
		From: e.From, To: e.To,
		FromEnd: classEnd(e.FromMarker), ToEnd: classEnd(e.ToMarker),
		Dashed:          e.Line == diagram.LineDotted,
		Label:           e.Label.Plain(),
		FromCardinality: e.FromLabel.Plain(),
		ToCardinality:   e.ToLabel.Plain(),
	})
	if err != nil || e.From != e.To {
		return
	}
	edges := ud.Graph().Edges()
	edges[len(edges)-1].LabelPlacement = graphs.LabelAbove
}
