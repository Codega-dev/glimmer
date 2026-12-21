package diagram

// Kind names a diagram type. It is a first-class field of [Doc] so a reader
// can tell a state diagram from a flowchart without inspecting the graph.
type Kind string

// The diagram kinds. KindUnsupported marks a document whose header the codec
// did not recognise or has no renderer for: its whole body is one
// [RawStatement] and nothing else is parsed.
const (
	KindFlowchart    Kind = "flowchart"
	KindState        Kind = "state"
	KindClass        Kind = "class"
	KindER           Kind = "er"
	KindSequence     Kind = "sequence"
	KindMindmap      Kind = "mindmap"
	KindC4           Kind = "c4"
	KindBlock        Kind = "block"
	KindArchitecture Kind = "architecture"
	KindPie          Kind = "pie"
	KindXYChart      Kind = "xychart"
	KindSankey       Kind = "sankey"
	KindGantt        Kind = "gantt"
	KindUnsupported  Kind = "unsupported"
)

// IsGraph reports whether the kind keeps its content in [Doc.Graph].
func (k Kind) IsGraph() bool {
	switch k {
	case KindFlowchart, KindState, KindClass, KindER, KindMindmap, KindC4, KindBlock, KindArchitecture:
		return true
	}
	return false
}

// Direction is a layout direction. The zero value means the diagram did not say.
type Direction int

// Layout directions.
const (
	DirUnset Direction = iota
	DirTB
	DirBT
	DirLR
	DirRL
)

// Doc is one diagram. A Doc built in code has a nil Source; a parsed one keeps
// the codec's source map so it can be written back byte for byte.
type Doc struct {
	Kind Kind
	// Sub is a kind-level variant that changes meaning ("context",
	// "container", ... for C4); empty otherwise.
	Sub       string
	Title     string
	AccTitle  string
	AccDescr  string
	Direction Direction

	Graph    *GraphData
	Sequence *Sequence
	Pie      *Pie
	XY       *XYChart
	Sankey   *Sankey
	Gantt    *Gantt

	// Classes are named styles; ClassOrder keeps their declaration order,
	// which a map cannot.
	Classes    map[string]*ClassDef
	ClassOrder []string

	Extras Extras
	// Raw holds statements the reader did not understand, in source order.
	Raw    []RawStatement
	Source *Source
}

// RawStatement is the exact text of a statement the reader did not
// understand. The view never draws it; the editor flags it.
type RawStatement struct {
	Text string
	Line int
}

// GraphData is the content of every node-and-edge kind.
type GraphData struct {
	// Nodes are in declaration order (first mention).
	Nodes []*Node
	// Edges are in declaration order; format-level style lists that refer to
	// an edge by index depend on this order.
	Edges  []*Edge
	Groups []*Group
	// Mind holds the options of a mindmap's configuration; nil for every
	// other kind, and for a mindmap that sets none.
	Mind *MindSettings
	// Block holds the document-level facts of a block diagram (its top-level
	// columns and options); nil for every other kind, and for a block diagram
	// that sets none.
	Block *BlockSettings
	// Arch holds the options of an architecture diagram's configuration; nil
	// for every other kind, and for one that sets none.
	Arch *ArchSettings
	// Aligns are an architecture diagram's `align row` and `align column`
	// statements, in order.
	Aligns []ArchAlign
}

// Node is one box of a graph-shaped diagram.
type Node struct {
	ID    string
	Label Text
	// Shape's zero value draws as ShapeRect.
	Shape Shape
	// Group is the parent Group.ID; empty means top level.
	Group   string
	Classes []string
	Style   Style
	Link    *NodeLink
	Tooltip string
	// Pos is a manual position; nil means auto layout.
	Pos *Point

	// Kind-specific payloads. Each is declared empty here so a later step
	// adds fields in its own file without touching Node.
	Class  *ClassData
	Entity *EntityData
	C4     *C4Data
	Arch   *ArchData
	Mind   *MindData
	Block  *BlockData

	Extras Extras
}

// Edge joins two nodes or groups.
type Edge struct {
	// Key is the stable identity the parser assigns ("e0", "e1", ...); empty
	// for an edge added in code. Source refs name an edge by it.
	Key string
	// ID is an author-given edge id; empty when none.
	ID       string
	From, To string
	Label    Text
	// FromLabel and ToLabel are multiplicities or cardinalities.
	FromLabel, ToLabel   Text
	Line                 LineKind
	FromMarker, ToMarker Marker
	// MinLen is the link length: 1 for a short link, 2 for a longer one, ...
	// Zero means unset and reads as 1.
	MinLen int
	// FromSide and ToSide are architecture ports.
	FromSide, ToSide Side
	Classes          []string
	Style            Style
	Extras           Extras

	// FromGroup and ToGroup mark an architecture end that attaches to the edge of
	// the group its node is in, not to the node itself (`{group}`).
	FromGroup, ToGroup bool
}

// Group is a container of nodes: a subgraph, composite state, boundary, ...
type Group struct {
	ID     string
	Parent string
	Label  Text
	// Direction is the group's own direction; DirUnset inherits.
	Direction Direction
	Classes   []string
	Style     Style
	Role      GroupRole
	// Block is the payload of a nested block of a block diagram: its span, its
	// columns and its place; nil for every other group.
	Block  *BlockData
	Extras Extras

	// Arch is the payload of an architecture group: its icon; nil for every
	// other group.
	Arch *ArchData
}

// Shape names a node outline. It is a string so a codec can carry a named
// shape the view does not draw yet (it draws as a rectangle and the name stays
// in Extras). The zero value means ShapeRect.
type Shape string

// Shapes drawn by the view.
const (
	ShapeRect         Shape = "rect"
	ShapeRound        Shape = "round"
	ShapeStadium      Shape = "stadium"
	ShapeSubroutine   Shape = "subroutine"
	ShapeCylinder     Shape = "cylinder"
	ShapeCircle       Shape = "circle"
	ShapeDoubleCircle Shape = "double-circle"
	ShapeDiamond      Shape = "diamond"
	ShapeHexagon      Shape = "hexagon"
	ShapeLeanRight    Shape = "lean-right"
	ShapeLeanLeft     Shape = "lean-left"
	ShapeTrapezoid    Shape = "trapezoid"
	ShapeTrapezoidAlt Shape = "trapezoid-alt"
	ShapeAsymmetric   Shape = "asymmetric"
	ShapeEllipse      Shape = "ellipse"
	ShapeNote         Shape = "note"
	ShapeStateStart   Shape = "state-start"
	ShapeStateEnd     Shape = "state-end"
	ShapeFork         Shape = "fork"
	ShapeChoice       Shape = "choice"
	ShapeMindBang     Shape = "mind-bang"
	ShapeMindCloud    Shape = "mind-cloud"
	ShapeC4Person     Shape = "c4-person"
	ShapeQueue        Shape = "queue"
	ShapeBlockArrow   Shape = "block-arrow"
)

// LineKind is an edge's stroke.
type LineKind int

// Edge strokes.
const (
	LineSolid LineKind = iota
	LineDotted
	LineThick
	LineInvisible
)

// Marker is an edge endpoint decoration.
type Marker int

// Edge endpoints. The ER cardinalities are markers because they are drawn at
// the endpoint.
const (
	MarkerNone Marker = iota
	MarkerArrow
	MarkerOpenArrow
	MarkerCross
	MarkerCircle
	MarkerTriangleOpen
	MarkerTriangleFilled
	MarkerDiamondOpen
	MarkerDiamondFilled
	MarkerLollipop
	MarkerOne
	MarkerZeroOrOne
	MarkerOneOrMore
	MarkerZeroOrMore
	// MarkerMDParent is the ER cardinality Mermaid calls md_parent, written `u`:
	// the end of a relationship whose entity is the parent of a multi-dimensional
	// set. It is last in the list so no earlier value moves.
	MarkerMDParent
)

// Side is an architecture port.
type Side int

// Ports. SideNone means the edge attaches anywhere.
const (
	SideNone Side = iota
	SideLeft
	SideRight
	SideTop
	SideBottom
)

// GroupRole says what a [Group] stands for, which changes how it is drawn.
type GroupRole int

// Group roles.
const (
	GroupPlain GroupRole = iota
	GroupStateComposite
	GroupStateRegion
	GroupNamespace
	GroupC4Boundary
	GroupArchGroup
	GroupBlock
)

// NodeLink is a click target. A Callback is kept for writing back and is never run.
type NodeLink struct {
	// Href is as written (".#key").
	Href string
	// Target is a browsing-context name such as "_blank".
	Target   string
	Callback string
}

// Point is a world coordinate at zoom 1 in glimmer's layout space; for a node
// it is the top-left corner.
type Point struct{ X, Y int }

// ClassDef is a named style.
type ClassDef struct {
	Name  string
	Style Style
}

// EntityData is the ER payload of a node: its attributes, in the order the
// source lists them (an entity can have several attribute blocks; they run on).
// A nil EntityData and an empty one both mean an entity with no attributes.
type EntityData struct {
	Attributes []EntityAttribute
}

// EntityAttribute is one row of an entity: its type and name as written, its
// key markers (PK, FK, UK, in the case the source used) and its comment, with
// no quotes. Type keeps a trailing `?` an optional attribute has.
type EntityAttribute struct {
	Type, Name string
	Keys       []string
	Comment    string
}

// MindData is the mindmap payload of a node. A mindmap node has no key of its
// own: [Node.ID] is the identity the parser gave it ("m0", "m1", ...), because
// the id an author writes (`id[text]`) need not be unique. The tree is the
// graph's edges, from a parent to each child in order; a node's depth is its
// distance from the root along them, not stored here.
type MindData struct {
	// Ident is the id the author wrote before the shape (`root` in
	// `root((Root))`). A node written with no shape has the text as its id, so
	// Ident then equals the label's text as written.
	Ident string
	// Icon is the name inside `::icon(...)`, as written. It is kept and never
	// drawn.
	Icon string
}
