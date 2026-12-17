package view

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// Specimens names the sheets Specimen draws.
func Specimens() []string { return []string{"shapes", "labels", "colours"} }

// Specimen returns a sheet of nodes for the shot gallery: "shapes" draws every
// shape, "labels" the label forms, "colours" the theme defaults beside raw
// style colours. It exists so the gallery can show the unexported node widget;
// it is not a way to build a diagram.
//
// **Ensures:** each call builds a fresh widget; an unknown name reports false.
func Specimen(name string) (core.Widget, bool) {
	switch name {
	case "shapes":
		return shapesSheet(), true
	case "labels":
		return labelsSheet(), true
	case "colours":
		return coloursSheet(), true
	}
	return nil, false
}

// specNode builds one node for a sheet.
func specNode(id, label string, shape diagram.Shape, style string) *shapeNode {
	n := &diagram.Node{ID: id, Label: diagram.Text{Raw: label}, Shape: shape, Style: diagram.ParseStyle(style)}
	return newShapeNode("spec."+id, n, n.Style, nil, nodeOpts{})
}

// sheet lays nodes out in rows of cols, each node at its natural size.
func sheet(id string, cols int, nodes []core.Widget) core.Widget {
	tk := theme.Active().Tokens
	gap := tk.Space(theme.GapUnitLoose)
	root := core.NewBaseWidget(id)
	vl := layout.NewVerticalLayout(gap)
	vl.SetCrossAlign(core.AlignStart)
	root.SetLayout(vl)
	for i := 0; i < len(nodes); i += cols {
		row := core.NewBaseWidget(id + ".row" + itoa(i/cols))
		hl := layout.NewHorizontalLayout(gap)
		hl.SetCrossAlign(core.AlignCenter)
		row.SetLayout(hl)
		for _, n := range nodes[i:min(i+cols, len(nodes))] {
			row.AddChild(n)
		}
		root.AddChild(row)
	}
	return root
}

func shapesSheet() core.Widget {
	var nodes []core.Widget
	for _, sh := range knownShapes() {
		nodes = append(nodes, specNode(string(sh), string(sh), sh, ""))
	}
	return sheet("shapes", 6, nodes)
}

func labelsSheet() core.Widget {
	labels := []struct{ id, raw string }{
		{"plain", "A plain label"},
		{"breaks", "First line<br>second line<br/>third"},
		{"style", "<b>bold</b> <i>italic</i> <b><i>both</i></b>"},
		{"scripts", "H<sub>2</sub>O and x<sup>2</sup>"},
		{"link", `see <a href="#frag">the docs</a> here`},
		{"entities", "R&amp;D #35;1 #quot;quoted#quot;"},
	}
	var nodes []core.Widget
	for _, l := range labels {
		nodes = append(nodes, specNode(l.id, l.raw, diagram.ShapeRound, ""))
	}
	md := &diagram.Node{
		ID: "markdown", Shape: diagram.ShapeRect,
		Label: diagram.Text{Raw: "A **markdown** label with *italic* words that wraps when it runs past the wrapping width", Markdown: true},
	}
	nodes = append(nodes, newShapeNode("spec.markdown", md, md.Style, nil, nodeOpts{}))
	return sheet("labels", 3, nodes)
}

func coloursSheet() core.Widget {
	styled := []struct{ id, label, style string }{
		{"theme", "theme defaults", ""},
		{"dark", "dark fill", "fill:#1b3a5c,stroke:#0b1f33"},
		{"light", "light fill", "fill:#ffe9a8,stroke:#b38600"},
		{"mid", "mid fill", "fill:#e05a47"},
		{"colour", "explicit colour", "fill:#ffe9a8,color:#7a1f1f"},
		{"dash", "dashed, thick", "fill:#e8f4ea,stroke:#2d7a3e,stroke-width:3px,stroke-dasharray:6 4"},
		{"bold", "bold italic", "font-weight:bold,font-style:italic"},
		{"clear", "transparent fill", "fill:transparent,stroke:#7a5ec2"},
	}
	var nodes []core.Widget
	for _, s := range styled {
		nodes = append(nodes, specNode(s.id, s.label, diagram.ShapeRound, s.style))
	}
	link := &diagram.Node{
		ID: "link", Shape: diagram.ShapeRound, Label: diagram.Text{Raw: "linked, hovered"},
		Link: &diagram.NodeLink{Href: ".#section"},
	}
	hot := newShapeNode("spec.link", link, link.Style, nil, nodeOpts{})
	hot.hovered = true
	nodes = append(nodes, hot)
	return sheet("colours", 3, nodes)
}
