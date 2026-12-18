package view

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// builder turns a document of one kind into its drawing, without the title.
type builder func(d *diagram.Doc, host Host) core.Widget

// builders is filled from each kind file's init, and read-only afterwards.
var builders = map[diagram.Kind]builder{}

// registerBuilder installs the drawing for a kind. It is called from init;
// a kind registers once.
func registerBuilder(k diagram.Kind, b builder) {
	if _, dup := builders[k]; dup {
		panic("view: kind registered twice: " + string(k))
	}
	builders[k] = b
}

// Build returns the read-only widget that draws d, with its title above it.
//
// **Requires:** d is non-nil; host may be nil, in which case a click on a link
// does nothing.
// **Ensures:** the result measures to its natural size under any width and
// draws without a window; a kind with no drawing yet shows its summary instead
// of failing.
// **On nil d:** returns an empty widget.
func Build(d *diagram.Doc, host Host) core.Widget {
	root := core.NewBaseWidget("diagram")
	if d == nil {
		return root
	}
	var body core.Widget
	if b := builders[d.Kind]; b != nil {
		body = b(d, host)
	} else {
		note := inputs.NewLabel("diagram.summary", Summary(d))
		note.Wrap = true
		body = note
	}
	var parts []core.Widget
	if d.Title != "" && titleShown(d) {
		title := inputs.NewLabel("diagram.title", d.Title)
		title.Typography = theme.UITextStyleTitle
		parts = append(parts, title)
	}
	parts = append(parts, body)
	if n := unreadLines(d); n > 0 && builders[d.Kind] != nil {
		parts = append(parts, unreadNote(n))
	}
	if len(parts) == 1 {
		return body
	}
	root.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	for _, p := range parts {
		root.AddChild(p)
	}
	return root
}

// titleShown reports whether the document's title is drawn: always, except for
// an XY chart whose `showTitle` setting is false.
func titleShown(d *diagram.Doc) bool {
	if d.XY != nil && d.XY.Settings.ShowTitle != nil {
		return *d.XY.Settings.ShowTitle
	}
	return true
}

// Draws reports whether the view has a drawing for kind. A document of any
// other kind is not drawn: a host shows its source instead.
func Draws(k diagram.Kind) bool { return builders[k] != nil }

// UnreadNote is the muted line a host shows under a diagram that has n lines
// the reader could not understand, or "" when n is zero. The lines are kept as
// written; the note says they are not drawn.
func UnreadNote(n int) string {
	switch {
	case n <= 0:
		return ""
	case n == 1:
		return "1 line of this diagram isn't drawn; it's kept as written."
	}
	return strconv.Itoa(n) + " lines of this diagram aren't drawn; they're kept as written."
}

// unreadNote is the muted one-line note under a diagram that has lines the
// reader could not understand.
func unreadNote(n int) core.Widget {
	l := inputs.NewLabel("diagram.unread", UnreadNote(n))
	l.Typography = theme.UITextStyleCaption
	l.TextColor = theme.TokenColor(theme.ColorOnSurfaceVariant)
	l.Wrap = true
	return l
}

// kindNames is how a kind reads in a summary.
var kindNames = map[diagram.Kind]string{
	diagram.KindFlowchart: "Flowchart", diagram.KindState: "State diagram",
	diagram.KindClass: "Class diagram", diagram.KindER: "Entity relationship diagram",
	diagram.KindSequence: "Sequence diagram", diagram.KindMindmap: "Mind map",
	diagram.KindC4: "C4 diagram", diagram.KindBlock: "Block diagram",
	diagram.KindArchitecture: "Architecture diagram", diagram.KindPie: "Pie chart",
	diagram.KindXYChart: "XY chart", diagram.KindSankey: "Sankey diagram",
	diagram.KindGantt: "Gantt chart", diagram.KindUnsupported: "Diagram",
}

// Summary reads a document in one string for an assistive surface: its title,
// accessible title and description when it has them, then its kind and, for a
// graph, how many nodes and edges it holds ("Flowchart, 16 nodes, 21 edges"), for
// a sequence diagram how many participants and messages, for a chart what it
// plots.
func Summary(d *diagram.Doc) string {
	if d == nil {
		return ""
	}
	var parts []string
	for _, s := range []string{d.Title, d.AccTitle, d.AccDescr} {
		if s = strings.TrimSpace(s); s != "" {
			parts = append(parts, s)
		}
	}
	name := kindNames[d.Kind]
	if name == "" {
		name = "Diagram"
	}
	desc := name
	switch {
	case d.Graph != nil && d.Kind == diagram.KindBlock:
		desc = fmt.Sprintf("%s, %s, %s", name, plural(blockCount(d.Graph), "block"), plural(len(d.Graph.Edges), "edge"))
	case d.Graph != nil:
		desc = fmt.Sprintf("%s, %s, %s", name, plural(len(d.Graph.Nodes), "node"), plural(len(d.Graph.Edges), "edge"))
	case d.Sequence != nil:
		desc = fmt.Sprintf("%s, %s, %s", name, plural(len(d.Sequence.Participants), "participant"), plural(d.Sequence.MessageCount(), "message"))
	case d.Pie != nil:
		desc = fmt.Sprintf("%s, %s", name, plural(len(d.Pie.Slices), "slice"))
	case d.XY != nil:
		desc = fmt.Sprintf("%s, %d series, %s", name, len(d.XY.Series), plural(longestSeries(d.XY), "point"))
	case d.Sankey != nil:
		desc = fmt.Sprintf("%s, %s, %s", name, plural(len(d.Sankey.Nodes()), "node"), plural(len(d.Sankey.Links), "link"))
	case d.Gantt != nil:
		sections := 0
		for _, sec := range d.Gantt.Sections {
			if !sec.Implicit {
				sections++
			}
		}
		desc = fmt.Sprintf("%s, %s, %s", name, plural(len(d.Gantt.Tasks()), "task"), plural(sections, "section"))
	}
	parts = append(parts, desc)
	return strings.Join(parts, ". ")
}

// blockCount is the number of blocks a block diagram shows: its nodes and nested
// blocks, but not its spaces.
func blockCount(g *diagram.GraphData) int {
	n := len(g.Groups)
	for _, b := range g.Nodes {
		if b.Block == nil || !b.Block.Space {
			n++
		}
	}
	return n
}

// longestSeries is the number of values of the longest series of a chart.
func longestSeries(x *diagram.XYChart) int {
	n := 0
	for _, s := range x.Series {
		n = max(n, len(s.Points))
	}
	return n
}

func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}
