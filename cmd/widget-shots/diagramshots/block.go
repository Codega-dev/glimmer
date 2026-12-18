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
	// srcBlockEdges: an order's way through a small system: every arrow end, labels,
	// a dotted and a thick line, lines between neighbours, across rows and round the
	// blocks between their ends, and some to a nested block and into it.
	srcBlockEdges = `block-beta
  columns 4
  Shop["Web shop"] Api["Order API"] Stock["Stock"] Pay["Payments"]
  Mail["Mail"] Worker["Worker"] block:store["Storage"]:2
    Orders[("Orders")] Files["Receipts"]
  end
  Audit["Audit log"] Queue["Queue"] Report["Reports"]:2
  Shop -- "orders" --> Api
  Api -- "reserves" --> Stock
  Api -- "charges" --> Pay
  Api -.-> Queue
  Queue ==> Worker
  Worker -- "writes" --> Orders
  Worker -- "confirms" --> Mail
  Worker --x Audit
  Pay -- "receipt" --> Files
  Report -- "reads" --> store
  Stock --o store
  Mail --> Shop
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

// blockShots are the block scenes. Each canvas is the figure and the inset round
// it, 16 px in all, at zoom 1; only block-narrow is narrower than its figure.
func blockShots() []blockShot {
	return []blockShot{
		{Name: "block-basic", Desc: "Three columns of blocks in the order of the text; the unfinished last row is not stretched.", Source: srcBlockBasic, W: 314, H: 179},
		{Name: "block-spans", Desc: "A block that spans columns, a space of two, and the columns that stay the same width.", Source: srcBlockSpans, W: 324, H: 155},
		{Name: "block-nested", Desc: "Nested blocks with their own columns, a title, and a nested block with no id inside another.", Source: srcBlockNested, W: 572, H: 231},
		{Name: "block-shapes", Desc: "Every block shape: square, round, stadium, subroutine, cylinder, circle, double circle, odd, diamond, hexagon, lean and trapezoid.", Source: srcBlockShapes, W: 528, H: 259},
		{Name: "block-arrows", Desc: "Block arrows pointing up, down, left and right, both ways, and two ways at once.", Source: srcBlockArrows, W: 398, H: 268},
		{Name: "block-edges", Desc: "A small system of nine blocks, one nested: edges with each arrow end and labels, between neighbours, across rows, round the blocks between their ends, to the nested block and into it.", Source: srcBlockEdges, W: 738, H: 393},
		{Name: "block-styled", Desc: "Classes and styles drawn as written: fills, strokes, a thick dashed outline and text that reads on each fill.", Source: srcBlockStyled, W: 329, H: 128},
		{Name: "block-narrow", Desc: "A wide row of blocks given less width than it needs: it scales down to fit, never below half.", Source: srcBlockNarrow, W: 380, H: 73},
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
