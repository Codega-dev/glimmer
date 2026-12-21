package view

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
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
	var rows [][]core.Widget
	for i := 0; i < len(nodes); i += cols {
		rows = append(rows, nodes[i:min(i+cols, len(nodes))])
	}
	return sheetRows(id, tk.Space(theme.GapUnitLoose), rows)
}

// sheetRows lays out the rows it is given, a gap apart.
func sheetRows(id string, gap int, rows [][]core.Widget) core.Widget {
	root := core.NewBaseWidget(id)
	vl := layout.NewVerticalLayout(gap)
	vl.SetCrossAlign(core.AlignStart)
	root.SetLayout(vl)
	for i, nodes := range rows {
		row := core.NewBaseWidget(id + ".row" + itoa(i))
		hl := layout.NewHorizontalLayout(gap)
		hl.SetCrossAlign(core.AlignCenter)
		row.SetLayout(hl)
		for _, n := range nodes {
			row.AddChild(n)
		}
		root.AddChild(row)
	}
	return root
}

// sheetWidth is the width a flowing sheet fills before it starts a row: the
// gallery's canvas, 820, less the room round its content.
const sheetWidth = 780

// flowSheet lays nodes out in rows as wide as sheetWidth allows, each node at its
// natural size, for a sheet whose nodes differ too much in width for a fixed number
// to a row (the shapes: twenty-five of them in the gallery's one canvas).
func flowSheet(id string, nodes []core.Widget) core.Widget {
	gap := theme.Active().Tokens.Space(theme.GapUnitDefault)
	var rows [][]core.Widget
	var row []core.Widget
	used := 0
	for _, n := range nodes {
		w := n.Measure(render.Constraints{}).W
		if len(row) > 0 && used+gap+w > sheetWidth {
			rows, row, used = append(rows, row), nil, 0
		}
		if len(row) > 0 {
			used += gap
		}
		row, used = append(row, n), used+w
	}
	if len(row) > 0 {
		rows = append(rows, row)
	}
	return sheetRows(id, gap, rows)
}

func shapesSheet() core.Widget {
	var nodes []core.Widget
	for _, sh := range knownShapes() {
		nodes = append(nodes, specNode(string(sh), string(sh), sh, ""))
	}
	return flowSheet("shapes", nodes)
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
