package diagramshots

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/diagram/view"
	"github.com/ricochet2200/glimmer/scenes"
)

// flowchartShot is one flowchart scene: a Mermaid source drawn by view.Build.
type flowchartShot struct {
	Name, Desc, Source string
	W, H               int
}

// srcEdges is an invented diagram that shows every line kind and the markers
// a flowchart link can end in.
const srcEdges = `flowchart LR
    start[Start] --> check{Check}
    check -->|plain| ok(Fine)
    check -.->|dotted| later([Later])
    check ==>|thick| fast[[Fast path]]
    check --o ring((Ring))
    check --x stop[/Stop/]
    fast <--> back[\Back\]
    later ~~~ ok
    linkStyle 0 stroke:#d1495b,stroke-width:3px,color:#d1495b
`

// srcUnread is an invented diagram with two lines the reader cannot take:
// Mermaid's own grammar rejects a trailing comment and a bare operator.
const srcUnread = `flowchart LR
    a[Intake] --> b[Review] %% a trailing comment is not Mermaid
    b --> c[Publish]
    c ??? d
`

// flowchartShots lists the scenes, in stable order.
func flowchartShots() []flowchartShot {
	return []flowchartShot{
		{"flowchart-pipeline", "A routing flowchart: decisions, labelled edges and rounded ends, top to bottom.", srcPipeline, 820, 520},
		{"flowchart-groups", "A subgraph with a quoted title around a cycle of steps, one dotted link.", srcGroups, 820, 460},
		{"flowchart-nested", "Subgraphs inside subgraphs, each with its own chrome, and the blue classDef on the nodes that carry a click link.", srcNested, 560, 1420},
		{"flowchart-links", "Three subgraphs with labelled and dotted edges between them, click links and the classDef that colours the linked nodes.", srcLinks, 700, 920},
		{"flowchart-edges", "Every line kind and marker, and a linkStyle that colours one edge and its label.", srcEdges, 820, 460},
		{"flowchart-unread", "Two lines the reader could not take: the diagram draws the rest and a muted note counts them.", srcUnread, 820, 240},
	}
}

func init() {
	for _, s := range flowchartShots() {
		s := s
		scenes.Register(s.Name, s.W, s.H, func() core.Widget {
			return view.Build(mermaid.Parse(s.Source), nil)
		})
	}
}
