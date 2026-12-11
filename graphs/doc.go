// Package graphs provides a 2D graph-canvas widget. Graph hosts arbitrary
// glimmer widgets as nodes connected by directed edges, supporting pan,
// zoom, selection, drag-to-reorder, and hierarchical (tenant) containment.
// It is the foundation for UML, flow, and diagram views.
//
// **invariant:** nodeIdx maps every GraphNode's NodeID to its pointer and
// stays in sync with the nodes slice; childrenOf maps parent NodeID to an
// ordered slice of child NodeIDs for all nodes whose ParentID is set.
package graphs
