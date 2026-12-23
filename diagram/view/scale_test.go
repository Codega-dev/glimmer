package view

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/internal/typesetting"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// stateScaleSource is the state diagram of scaleSources. At go-text/typesetting
// v0.3.5 the Working box's self-loop leaves the top-left corner at scale 1 and 2
// but the bottom-right at scale 3 (the corner at its left is not clear there by a
// pixel of the boxes' rounding, so the router takes the next one): the two routes
// are equally good and the test's tolerance, a few pixels, cannot span them. The
// v0.3.5 source names the stop transition "stop change", which moves the boxes so
// that every scale takes one corner. v0.3.0 keeps the original source, which has
// always taken one corner at every scale (internal/typesetting). The router is
// left as it is: docs/kb/ebiten-upgrade.md records why.
func stateScaleSource() string {
	stop := typesetting.Pick(map[string]string{"v0.3.0": "stop", "v0.3.5": "stop change"})
	return `stateDiagram-v2
  [*] --> Idle
  Idle --> Working : start
  Working --> Idle : ` + stop + `
  Working --> Working : tick
  Working --> [*]
`
}

// scaleSources is one diagram of each kind that has lines, markers or labels
// of its own to place, written to use them: arrowheads of several kinds, a
// label on a line, a label at an end, a loop, a group.
var scaleSources = map[string]string{
	"flowchart": `flowchart LR
  A[Start] -->|go| B{Choice}
  B -->|yes| C(Done)
  B -.->|no| D[Retry]
  D --> A
  C --> E[End]
  D --o E
  E --x A
  A --- A
  subgraph G [Group]
    F[Inside] --> H[Also]
  end
  C ==> F
`,
	"state": stateScaleSource(),
	"class": `classDiagram
  class Animal {
    +name string
    +eat() void
  }
  class Dog
  class Cat
  Animal <|-- Dog
  Animal <|-- Cat
  Dog "1" *-- "many" Bone : owns
  Cat o-- Toy
  Dog --> Cat : chases
`,
	"er": `erDiagram
  CUSTOMER ||--o{ ORDER : places
  ORDER ||--|{ LINE : contains
  PRODUCT ||--o{ LINE : "ordered in"
  CUSTOMER }o--o| ADDRESS : "lives at"
`,
	"c4": `C4Container
  Person(u, "Customer", "Buys things")
  System_Ext(m, "Mail", "Sends mail")
  Boundary(b, "Shop", "system") {
    Container(web, "Web", "Go", "Shows the shop")
    ContainerDb(db, "Store", "SQL")
  }
  Rel(u, web, "Uses", "HTTPS")
  Rel(web, db, "Reads")
  Rel(web, m, "Mails")
`,
	"block": `block-beta
  columns 3
  A["a"]:2 B
  space C
  block:g["G"]:2
    D E
  end
  A --> B
  B --> C
  C --> g
  D --> E
`,
	"architecture": `architecture-beta
  group api(cloud)[API]
  service db(database)[Database] in api
  service server(server)[Server] in api
  service disk(disk)[Storage]
  db:L -- R:server
  disk:T -- B:server
  server:T --> B:db
`,
	"sequence": `sequenceDiagram
  participant A as Alice
  participant B as Bob
  A->>B: Hello
  B-->>A: Hi
  A-)B: Async
  B-xA: Lost
  B->>B: Think
  Note over A,B: A note
  loop Every day
    A->>B: Again
  end
`,
	"mindmap": `mindmap
  root((Root))
    Alpha
      One
      Two
    Beta
      Three
    Gamma
`,
}

// scaleFigure builds the diagram src at UI scale s, the theme rebuilt for it,
// and lays it out unzoomed. It restores the scale and theme when t ends.
func scaleFigure(t *testing.T, src string, s float64) any {
	t.Helper()
	prev, prevTheme := render.UIScale(), theme.Active()
	t.Cleanup(func() {
		render.SetUIScale(prev)
		theme.SetTheme(prevTheme)
	})
	render.SetUIScale(s)
	theme.SetTheme(lightTheme())
	d := mermaid.Parse(src)
	if len(d.Raw) > 0 {
		t.Fatalf("not read whole: %v", d.Raw)
	}
	w := Build(d, nil)
	if w.ID() == "diagram" {
		for _, k := range w.Children() {
			if _, ok := k.(*graphFigure); ok {
				w = k
			}
			if f, ok := k.(*seqFigure); ok {
				w = f
			}
			if f, ok := k.(*mindFigure); ok {
				w = f
			}
		}
	}
	sz := w.Measure(render.Constraints{MaxW: int(4000 * s)})
	w.Layout(render.Rect{W: sz.W, H: sz.H})
	return w
}

// scaleSample is what a figure puts on the page that the scale must carry along:
// every number in it is a length in pixels, named so a difference says where it
// lies.
type scaleSample map[string]float64

func (m scaleSample) put(k string, v float64) { m[k] = v }

// sampleOf reads figure w.
func sampleOf(w any) scaleSample {
	out := scaleSample{}
	switch f := w.(type) {
	case *graphFigure:
		g := f.graph
		for _, n := range g.Nodes() {
			if n.Hidden {
				continue
			}
			w, h := sizeOfNode(n)
			out.put("node "+n.NodeID+" x", float64(n.X))
			out.put("node "+n.NodeID+" y", float64(n.Y))
			out.put("node "+n.NodeID+" w", float64(w))
			out.put("node "+n.NodeID+" h", float64(h))
		}
		for i, e := range g.Edges() {
			key := fmt.Sprintf("edge %d %s>%s", i, e.FromID, e.ToID)
			for j, p := range e.Route {
				out.put(fmt.Sprintf("%s route %d x", key, j), float64(p.X))
				out.put(fmt.Sprintf("%s route %d y", key, j), float64(p.Y))
			}
			if e.LabelAt != nil {
				out.put(key+" label x", float64(e.LabelAt.X))
				out.put(key+" label y", float64(e.LabelAt.Y))
			}
			for end, m := range [2]graphs.EdgeMarker{e.SourceMarker, e.TargetMarker} {
				inset, half := graphs.MarkerExtent(m, e.Width)
				out.put(fmt.Sprintf("%s marker %d reach", key, end), inset)
				out.put(fmt.Sprintf("%s marker %d half", key, end), half)
			}
		}
	case *seqFigure:
		l := f.lay
		out.put("size w", float64(l.Size.W))
		out.put("size h", float64(l.Size.H))
		for i, m := range l.Messages {
			key := fmt.Sprintf("message %d", i)
			out.put(key+" from x", float64(m.From.X))
			out.put(key+" from y", float64(m.From.Y))
			out.put(key+" to x", float64(m.To.X))
			out.put(key+" to y", float64(m.To.Y))
			out.put(key+" text x", float64(m.Text.Rect.X))
			out.put(key+" text y", float64(m.Text.Rect.Y))
		}
		out.put("head half", float64(theme.Active().Tokens.Space(1)))
	case *mindFigure:
		l := f.lay
		out.put("size w", float64(l.Size.W))
		out.put("size h", float64(l.Size.H))
		for i, n := range l.Nodes {
			out.put(fmt.Sprintf("node %d x", i), float64(n.Rect.X))
			out.put(fmt.Sprintf("node %d y", i), float64(n.Rect.Y))
			out.put(fmt.Sprintf("node %d w", i), float64(n.Rect.W))
		}
		for i, b := range l.Branches {
			out.put(fmt.Sprintf("branch %d x", i), b.P1[0])
			out.put(fmt.Sprintf("branch %d y", i), b.P1[1])
			out.put(fmt.Sprintf("branch %d width", i), branchWidth(l.Nodes[b.To].Depth))
		}
	}
	return out
}

// Tolerances of TestScale_FollowsTheUIScale, in pixels at scale 1 (a number at
// scale s may differ from s times the scale 1 number by s times these).
//
// A marker is the same arithmetic at every scale, so it must agree to float
// rounding. A box's size comes from measured text, and the font's metrics do
// not scale exactly: the body line is 16 px at scale 1, 32 at 2 and 47 at 3, a
// word's width is rounded to a pixel, and the box is made even, so a box is a
// third of a scale 1 pixel off for each line of text it holds, and the class
// card of the test has six (2.3 px). Everything else (where a box stands, a route's
// turns, a label's place) adds up the boxes before it along the flow, and a
// route stands on tracks that a box edge decides, so it drifts by a few boxes'
// worth: the worst of the nine kinds at scales 2 and 3 is 6 scale 1 pixels, in a
// state diagram of four layers. 7 leaves a pixel of room, and is well below the
// 16 px a track is wide, a fixed length that did not follow the scale would
// move a route by its whole difference.
const (
	scaleMarkerTol = 1e-6
	scaleSizeTol   = 3.0 // a class card of six lines is 2.3 off
	scalePlaceTol  = 7.0
)

// scaleTol is the tolerance for the number named key, at scale 1.
func scaleTol(key string) float64 {
	switch {
	case strings.Contains(key, "marker") || strings.HasSuffix(key, "head half") || strings.HasSuffix(key, " width"):
		return scaleMarkerTol
	case strings.HasSuffix(key, " w") || strings.HasSuffix(key, " h"):
		if strings.HasPrefix(key, "node ") {
			return scaleSizeTol
		}
	}
	return scalePlaceTol
}

// TestScale_FollowsTheUIScale: a diagram of each kind that has lines, laid out
// and drawn at UI scale 2 and at 3, is the diagram at scale 1 enlarged: its
// routes, the places of its labels, and the reach and width of its markers are
// those at scale 1 times the scale, within the tolerances above.
//
// Two routes that cost the same can swap on a pixel of rounding (a flowchart
// whose only way into a box is a line that may go in at the side or over the
// top does), so the sources here are written without such a choice.
func TestScale_FollowsTheUIScale(t *testing.T) {
	kinds := make([]string, 0, len(scaleSources))
	for k := range scaleSources {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	for _, kind := range kinds {
		one := sampleOf(scaleFigure(t, scaleSources[kind], 1))
		if len(one) < 10 {
			t.Fatalf("%s: only %d numbers at scale 1", kind, len(one))
		}
		for _, s := range []float64{2, 3} {
			t.Run(fmt.Sprintf("%s x%v", kind, s), func(t *testing.T) {
				big := sampleOf(scaleFigure(t, scaleSources[kind], s))
				if len(big) != len(one) {
					t.Fatalf("%d numbers at scale %v, %d at scale 1: a route changed its turns", len(big), s, len(one))
				}
				keys := make([]string, 0, len(one))
				for k := range one {
					keys = append(keys, k)
				}
				sort.Strings(keys)
				bad := 0
				for _, k := range keys {
					b, ok := big[k]
					if !ok {
						t.Errorf("%s: no number at scale %v", k, s)
						continue
					}
					if d := math.Abs(b/s - one[k]); d > scaleTol(k) {
						if bad++; bad <= 8 {
							t.Errorf("%s: %.2f at scale %v, want %.2f (scale 1: %.2f), %.2f px off at scale 1", k, b, s, s*one[k], one[k], d)
						}
					}
				}
			})
		}
	}
}
