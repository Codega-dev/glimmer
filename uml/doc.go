// Package uml builds UML class diagrams on top of the glimmer Graph widget.
//
// The package provides a thin domain layer: data types for UML elements
// (ClassNode, Field, Method, Package), a widget-tree builder that turns a
// ClassNode into a glimmer Container/VerticalLayout/Label/Separator/Accordion
// composition, and a Diagram type that embeds *graphs.Graph and exposes
// ergonomic edge constructors for the seven standard UML relationships
// (association, directed association, aggregation, composition, inheritance,
// realization, dependency).
//
// Tenants are first-class. Setting a ClassNode's TenantID makes the class a
// child of the named Package in glimmer's hierarchical containment, so the
// UML "Package" notation isn't a separate concept — it's the same group
// primitive used by figma-style boards. Auto-reparent on drag keeps
// ClassNode.TenantID synchronised with the underlying graph state.
//
// A Diagram can also be a read-only figure (SetReadOnly, or the Figure
// variant): no editing controls, every method shown, sized to its content at
// the width it is given, with notes, lollipop interfaces and every relation end.
// A figure's classes follow their Href through SubscribeLinkFollowed.
//
// Card is the editable counterpart of the read-only classNodeWidget:
// it owns a slice of Field rows and broadcasts add/remove/reorder/change
// events via core.Publisher so consumers (notably a host) can mirror the
// edits into their own persisted document without holding pointers into
// the card's internal state.
//
// **invariant:** an effectively read-only Diagram (ReadOnly, or an ancestor
// at core.AccessRead) never changes its model in response to input: no
// gesture adds, moves, selects, resizes or removes anything in it.
// **invariant:** every event a Card publishes carries a copy of the
// affected field (or a stable index), never a pointer into the card's
// internal slice — subscribers can rely on the value living past the
// next mutation, and the card is free to grow / shrink its backing slice
// without invalidating anything held by a listener.
package uml
