package diagramshots

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/diagram/view"
	"github.com/ricochet2200/glimmer/scenes"
)

// blockShot is one block diagram scene: a Mermaid source drawn by view.Build.
type blockShot struct {
	Name, Desc, Source string
	W, H               int
}

// The block sources are invented. Between them they cover each element the view
// draws.
const (
	// srcBlockBasic: three columns, seven blocks, so the last row is unfinished.
	srcBlockBasic = `block-beta
  columns 3
  Front["Front end"] Api["API"] Store[("Storage")]
  Cache Queue Worker
  Mail
`
	// srcBlockSpans: spans across the columns, a space, and a block that takes
	// the rest of a row.
	srcBlockSpans = `block-beta
  columns 4
  Header["Header"]:4
  Menu["Menu"] Body["Body"]:2 Aside["Aside"]
  space:2 Footer["Footer"]:2
`
	// srcBlockNested: nested blocks with their own columns, one with a title.
	srcBlockNested = `block-beta
  columns 3
  Top["Request"]:3
  block:services["Services"]:2
    columns 2
    Auth Users
    Orders
    block
      Audit Log
    end
  end
  Db[("Database")]
`
	// srcBlockShapes: every shape the grammar has.
	srcBlockShapes = `block-beta
  columns 4
  A["Square"] B("Round") C(["Stadium"]) D[["Subroutine"]]
  E[("Cylinder")] F(("Circle")) G((("Double"))) H>"Odd"]
  I{"Diamond"} J{{"Hexagon"}} K[/"Lean right"/] L[\"Lean left"\]
  M[/"Trapezoid"\] N[\"Inverted"/] O["Square again"] P("Round again")
`
	// srcBlockArrows: block arrows in each direction and in pairs.
	srcBlockArrows = `block-beta
  columns 3
  space Up<["Up"]>(up) space
  Left<["Left"]>(left) Hub["Hub"] Right<["Right"]>(right)
  space Down<["Down"]>(down) space
  Both<["Both ways"]>(x) Vert<["Vertical"]>(y) Mixed<["Mixed"]>(x, down)
`
	// srcBlockEdges: every arrow end, a label, a dotted and a thick line, lines
	// that go round the blocks between their ends, and one to a nested block.
	srcBlockEdges = `block-beta
  columns 3
  A["Source"] B["Filter"] C["Target"]
  space D["Cache"] block:grp["Archive"]
    X Y
  end
  A --> C
  B -.-> D
  D -- "keeps" --> X
  C ==> grp
  D --o A
`
	// srcBlockStyled: classes and styles drawn as written, over the theme's.
	srcBlockStyled = `block-beta
  columns 3
  Start(("Start")) Work["Work"] Done["Done"]
  Review{{"Review"}} Ship(["Ship"]) Plain["Plain"]
  classDef warm fill:#fde68a,stroke:#b45309,color:#451a03
  classDef cool fill:#bfdbfe,stroke:#1d4ed8
  class Start warm
  class Work,Done cool
  style Review fill:#fecaca,stroke:#b91c1c,stroke-width:3px,stroke-dasharray: 5 5
`
	// srcBlockNarrow: a wide row in a narrow room: it scales down to fit, never
	// below half, and pans for the rest.
	srcBlockNarrow = `block-beta
  columns 5
  First["First block"] Second["Second block"] Third["Third block"] Fourth["Fourth block"] Fifth["Fifth block"]
  Wide["A block that takes three columns"]:3 Last["Last"]:2
`
)

func blockShots() []blockShot {
	return []blockShot{
		{Name: "block-basic", Desc: "Three columns of blocks in the order of the text; the unfinished last row is not stretched.", Source: srcBlockBasic, W: 520, H: 260},
		{Name: "block-spans", Desc: "A block that spans columns, a space of two, and the columns that stay the same width.", Source: srcBlockSpans, W: 560, H: 280},
		{Name: "block-nested", Desc: "Nested blocks with their own columns, a title, and a nested block with no id inside another.", Source: srcBlockNested, W: 600, H: 420},
		{Name: "block-shapes", Desc: "Every block shape: square, round, stadium, subroutine, cylinder, circle, double circle, odd, diamond, hexagon, lean and trapezoid.", Source: srcBlockShapes, W: 760, H: 380},
		{Name: "block-arrows", Desc: "Block arrows pointing up, down, left and right, both ways, and two ways at once.", Source: srcBlockArrows, W: 640, H: 420},
		{Name: "block-edges", Desc: "Edges with each arrow end, a label, a dotted and a thick line, routed round the blocks between them, and one to a nested block.", Source: srcBlockEdges, W: 760, H: 420},
		{Name: "block-styled", Desc: "Classes and styles drawn as written: fills, strokes, a thick dashed outline and text that reads on each fill.", Source: srcBlockStyled, W: 640, H: 280},
		{Name: "block-narrow", Desc: "A wide row of blocks given less width than it needs: it scales down to fit, never below half.", Source: srcBlockNarrow, W: 380, H: 220},
	}
}

func init() {
	for _, s := range blockShots() {
		s := s
		scenes.Register(s.Name, s.W, s.H, func() core.Widget {
			return view.Build(mermaid.Parse(s.Source), nil)
		})
	}
}
