package diagramshots

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/diagram/view"
	"github.com/ricochet2200/glimmer/scenes"
)

// mindmapShot is one mindmap scene: a Mermaid source drawn by view.Build, with
// the styles a document built in code would add (the text has no way to say them).
type mindmapShot struct {
	Name, Desc, Source string
	W, H               int
	// Classes are named styles added to the document after it is read.
	Classes map[string]string
}

// The mindmap sources are invented. Between them they cover each element the
// view draws.
const (
	// srcMindmapBasic: a root, three branches of different depth, every node
	// with no shape.
	srcMindmapBasic = `mindmap
  root((Garden))
    Plants
      Vegetables
        Tomato
        Carrot
        Beans
      Herbs
        Basil
        Mint
    Tools
      Spade
      Rake
      Watering can
    Seasons
      Spring
      Summer
      Autumn
      Winter
`
	// srcMindmapShapes: every shape the grammar has, each with a child, and
	// the three forms of the same shape (with an id, with none, with a long text).
	srcMindmapShapes = `mindmap
  root((Shapes))
    sq[Square]
      Child of a square
    rd(Rounded)
      Child of a rounded node
    ci((Circle))
      Child of a circle
    bg))Bang((
      Child of a bang
    cl)Cloud(
      Child of a cloud
    hx{{Hexagon}}
      Child of a hexagon
    Default shape
      Child of a default node
`
	// srcMindmapDeep: seven levels down one branch and shorter ones beside it,
	// to show the colours fading and the branches thinning with depth.
	srcMindmapDeep = `mindmap
  root((Depth))
    One
      Two
        Three
          Four
            Five
              Six
                Seven
      Two, again
        Three, again
    Another branch
      Level two
        Level three
          Level four
    A third branch
`
	// srcMindmapWide: fourteen branches off the root, which the layout deals
	// out to the two sides by height, the first ones down the right and the
	// rest up the left; two have children.
	srcMindmapWide = `mindmap
  root((Wide))
    Alpha
    Bravo
      Bravo one
      Bravo two
      Bravo three
    Charlie
    Delta
    Echo
    Foxtrot
    Golf
      Golf one
    Hotel
    India
    Juliet
    Kilo
    Lima
    Mike
    November
`
	// srcMindmapMarkdown: markdown labels with bold and italic, a line break,
	// a text long enough to wrap, a plain label with <br>, and the same long
	// text as a plain label, which wraps as well.
	srcMindmapMarkdown = `mindmap
  root["` + "`" + `**Markdown** labels` + "`" + `"]
    a["` + "`" + `A *very* long text in **markdown**, long enough to wrap onto several lines at the width a node has` + "`" + `"]
    b["` + "`" + `First line
second line
third line` + "`" + `"]
    Plain<br/>with a break
    A plain label, just as long as the markdown one above it, which wraps at the same width as well
`
	// srcMindmapStyled: colours by depth rather than branch, a narrower wrap
	// and more padding from the options, icons and classes in the text (the
	// icons are kept and not drawn), and two classes the document gives a
	// colour, as a document built in code can.
	srcMindmapStyled = `---
config:
  mindmap:
    colorBy: depth
    maxNodeWidth: 120
    padding: 14
---
mindmap
  root((Release))
    Plan
    ::icon(fa fa-book)
      Scope
      Dates
    Build
    :::hot
      Backend
      Frontend
        Layout
        Styling
    Ship
      Test
      :::cool
      Announce
`
	// srcMindmapNarrow: the basic mindmap in a room narrower than it needs: it
	// shrinks to fit, never below half, and pans for the rest.
	srcMindmapNarrow = srcMindmapBasic
)

func mindmapShots() []mindmapShot {
	return []mindmapShot{
		{Name: "mindmap-basic", Desc: "A root and three branches, each with its own colour and its own depth; text runs clockwise from the top right.", Source: srcMindmapBasic, W: 760, H: 420},
		{Name: "mindmap-shapes", Desc: "Every node shape: square, rounded, circle, bang, cloud, hexagon and none, each with a child.", Source: srcMindmapShapes, W: 800, H: 520},
		{Name: "mindmap-deep", Desc: "Seven levels down one branch: the colours fade and the branches thin with depth.", Source: srcMindmapDeep, W: 900, H: 240},
		{Name: "mindmap-wide", Desc: "Fourteen branches off the root, dealt to the two sides by height.", Source: srcMindmapWide, W: 700, H: 620},
		{Name: "mindmap-markdown", Desc: "Markdown labels with bold, italic and line breaks, and long labels wrapped at the node width.", Source: srcMindmapMarkdown, W: 760, H: 420},
		{Name: "mindmap-styled", Desc: "Colour by depth, a narrower wrap and more padding, icons kept and not drawn, and two classes a document gives colours to.", Source: srcMindmapStyled, W: 760, H: 460,
			Classes: map[string]string{"hot": "fill:#b3261e,color:#ffffff,stroke:#7a1914", "cool": "fill:#cfe8ff,stroke:#2b6cb0"}},
		{Name: "mindmap-narrow", Desc: "The basic mindmap given less width than it needs: it scales down to fit, text and lines together, never below half.", Source: srcMindmapNarrow, W: 420, H: 300},
	}
}

// mindmapDoc reads a shot's source and adds the classes it names.
func mindmapDoc(s mindmapShot) *diagram.Doc {
	d := mermaid.Parse(s.Source)
	for name, style := range s.Classes {
		if d.Classes == nil {
			d.Classes = map[string]*diagram.ClassDef{}
		}
		d.Classes[name] = &diagram.ClassDef{Name: name, Style: diagram.ParseStyle(style)}
		d.ClassOrder = append(d.ClassOrder, name)
	}
	return d
}

func init() {
	for _, s := range mindmapShots() {
		s := s
		scenes.Register(s.Name, s.W, s.H, func() core.Widget {
			return view.Build(mindmapDoc(s), nil)
		})
	}
}
