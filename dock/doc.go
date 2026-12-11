// Package dock provides a docking-panel system: a DockArea hosts a tree
// of splitter-separated DockGroups, each holding tabbed DockPanels.
// Panels can be dragged between groups, split into new groups, or floated
// as overlay FloatingFrames.
//
// **invariant:** every DockPanel has exactly one host DockGroup at any
// time; DockArea.panels indexes every panel by ID and is kept in sync
// with all attach/detach operations.
package dock
