package uml

import "github.com/ricochet2200/glimmer/graphs"

// NodeKind describes one entry in the diagram's speed dial.
//
// Mime is a MIME-style identifier used by the drop target so external drag
// sources can still place nodes. Convention:
// "application/x-<consumer>-<kind>".
//
// Label is the display string shown as the speed-dial tooltip.
//
// IconName is the semantic icon name (e.g., theme.IconTable) resolved at
// registration time from theme.Active().Icons. Fallback to kindGlyph text
// if IconName is empty.
//
// Factory builds the GraphNode when the action is triggered (either via the
// speed dial or a drop). The diagram fills in X/Y and ParentID before calling
// AddNode, so factories can return a node with those fields zero. NodeID will
// be set by the diagram with a uniqueness-tracked id derived from the Mime —
// the factory still receives it as the argument so it can store the same id
// in the returned node's UserData if it cares.
type NodeKind struct {
	Mime     string
	Label    string
	IconName string
	Factory  func(nodeID string) *graphs.GraphNode
}
