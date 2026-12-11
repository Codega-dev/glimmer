// Package inputs provides the interactive widget tier: form controls
// (buttons, button groups, checkboxes, radio groups, sliders, text/number
// inputs, combo boxes, color pickers, speed dials), the hierarchical /
// tabular row widgets (Tree, List, Table) with their pluggable DataSource
// seam, the composite container widgets that hold and arrange children
// (Container — the scroll viewport — TabView, StackedWidget, SplitterPane,
// the dock subsystem, accordions, drawers, steppers), and the presentation
// primitives (labels, images, progress indicators, separators, spacers,
// tooltips, badges, notification lists, skeletons, avatars, links, dropdown
// helpers), and DrawOverlay, which hosts any content child and paints
// numbered strokes over it. These families compose each other freely — Tree builds input
// widgets for its cells, TabView's strip is a ButtonGroup, Notice's close ✕
// is a Button — so they live in one package rather than fighting import
// cycles across artificial boundaries.
//
// **invariant:** none for the form controls / presentation widgets — see
// individual exported symbols.
// **invariant:** a DrawOverlay normalises stroke points 0…1 against its
// content child's Fit-contain rectangle (ContentRect), never against its own
// bounds, and its ReadOnly variant installs no pointer handlers.
// **invariant:** in Tree's static mode (Source == nil) Selected only
// contains *TreeNode pointers reachable from Root; pointers stay valid
// across expand/collapse since rows aren't re-allocated, and SetRoot
// clears the map.
// **invariant:** in Tree's Source mode the Source-mode adapter keeps one
// *TreeNode per RowKey across refetches so Selected, the cell cache, and
// expansion state survive paging; ChangeRemove (and SetSource) are the
// only sanctioned paths for a *TreeNode to leave the tree mid-life and
// Tree removes the departing node from Selected in the same step.
// **invariant:** for every DataSource implementation the (parent, key)
// → row mapping is stable across Children calls and every published
// Change refers to a key consistent with what Children has returned (or
// will return on the next page).
// **invariant:** a scrolling Container (OverflowX/OverflowY != Visible)
// translates its content's layout origin by -offset, so the content's
// Bounds extend beyond the viewport when scrolled. Hit-testers and any
// tree walker relying on "child bounds ⊆ parent bounds" must consult the
// container's own Bounds first.
// **invariant:** TabView synchronises its tab strip's selected button with
// its StackedWidget's active page via SubscribeChanged / SubscribePageChanged;
// Active() == Stack().ActivePage() after any public mutation returns.
// **invariant:** StackedWidget renders only the active page; non-active
// pages remain in the children slice (so FindByID resolves them) but
// receive no Draw calls.
// **invariant:** a NotificationList never counts or filters a partial set;
// every write goes through the source's NotificationWriter or stays local,
// never both.
package inputs
