package graphs

// ArrangeStrategy selects the node-placement algorithm AutoArrange and
// AutoArrangeVisible run. Edge routing (avoid, at draw time) and edge-label
// placement (arc-length midpoint) are shared by both strategies — only the
// (X, Y) assignment differs, so layouts can be compared apples-to-apples
// with LayoutScore.
//
// Variants shipped: Hola (stress majorization, direction-blind), Dagre
// (layered Sugiyama via ariadne/layered, direction-aware).
type ArrangeStrategy int

const (
	// ArrangeDagre places nodes in ranked layers following edge direction
	// (Sugiyama: cycle removal, longest-path rank, dummy insertion,
	// barycenter crossing reduction, centered coordinates). Fits directed
	// content — workflows, FK diagrams — where readability means edges
	// flowing one way with few crossings. This is the default: the
	// strategy corpus (strategy_score_test.go) shows it beats stress on
	// direction (100% vs ~25% downstream on directed flow), ink spread
	// (3–10x less bounding-box area), and crossings on every directed
	// fixture, while guaranteeing base-tables-on-top for ER.
	ArrangeDagre ArrangeStrategy = iota
	// ArrangeHola places nodes with stress majorization: every edge is a
	// spring, so highly-connected nodes cluster regardless of edge
	// direction. Opt in for undirected content; on directed diagrams it
	// scrambles flow and buys zero crossings with sprawl.
	ArrangeHola
)
