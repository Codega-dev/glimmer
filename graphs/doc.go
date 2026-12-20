// Package graphs provides a 2D graph-canvas widget. Graph hosts arbitrary
// glimmer widgets as nodes connected by directed edges, supporting pan,
// zoom, selection, drag-to-reorder, and hierarchical (tenant) containment.
// It is the foundation for UML, flow, and diagram views.
//
// **invariant:** nodeIdx maps every GraphNode's NodeID to its pointer and
// stays in sync with the nodes slice; childrenOf maps parent NodeID to an
// ordered slice of child NodeIDs for all nodes whose ParentID is set.
//
// **invariant:** a pixel length in this package (an arrowhead, a stroke, a dash,
// a margin, a distance a route keeps, a pointer's reach) is written for UI scale
// 1 and used through uiPx or uiInt, so a graph laid out and drawn at scale S is
// the graph at scale 1 enlarged by S.
//
// Edge labels, arrowheads and line widths are drawn at the UI scale times the
// zoom, down to a floor (see Graph.AuditRoutes for how clean a drawn graph is). Mid labels are
// placed together, off nodes, other edges and each other; two routed edges
// never share a stretch of line unless no lane can move.
package graphs
