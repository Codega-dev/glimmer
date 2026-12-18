package uml

import "github.com/ricochet2200/glimmer/theme"

// Visibility maps to the leading-symbol convention used in UML class
// diagrams: + public, - private, # protected, ~ package-private.
type Visibility int

const (
	VisPublic Visibility = iota
	VisPrivate
	VisProtected
	VisPackage
	// VisNone draws no visibility mark. A member read from text that gave none
	// (Mermaid's "int age") shows as written, not with an invented "+". It
	// appends to the enum so every existing value keeps its number.
	VisNone
)

// Classifier marks a member abstract or static, the two UML member modifiers.
// The zero value is a plain member. An abstract member draws in italics and a
// static one underlined, which is how class diagrams show them.
type Classifier int

const (
	ClassifierNone Classifier = iota
	ClassifierAbstract
	ClassifierStatic
)

// Field models a single struct field on a UML class.
//
// Validators is stored verbatim as a go-playground/validator/v10 string
// (e.g. "required,email,min=3"); the renderer suffixes it onto the field
// label as "[required,email,min=3]". The package does not parse or
// validate the validator string itself — that's a runtime concern handled
// where the data flows, not a UI concern.
//
// Nullable / Unique / Filter / Sort / Hidden and Default / Reference are
// schema attributes a data-table field carries; the table-card editor
// surfaces them as grid columns and downstream consumers map them onto
// their schema DSL.
type Field struct {
	Visibility Visibility
	Classifier Classifier
	Name       string
	Type       string
	Validators string
	Nullable   bool
	Unique     bool
	Filter     bool
	Sort       bool
	Hidden     bool
	Default    string
	Reference  string
}

// Method models a single method on a UML class. Params reuses the Field
// type because each parameter has a name and a type; Validators on a
// parameter is unusual but tolerated (renders the same way).
//
// Text, when non-empty, is the row's signature exactly as written, shown after
// the visibility mark in place of Name, Params and ReturnType. It is for a
// signature that arrives as text in someone else's notation, which this
// package would otherwise have to re-parse to lay out its own way.
type Method struct {
	Visibility Visibility
	Classifier Classifier
	Name       string
	Params     []Field
	ReturnType string
	Text       string
}

// ClassNode is the source-of-truth data model for one box on a UML class
// diagram. It is *not* a glimmer widget — call Diagram.AddClass to register
// it; the diagram builds the wrapped widget tree from this data.
//
// Stereotype is an optional UML annotation rendered above the class name in
// guillemets style (e.g. "<<interface>>", "<<enum>>", "<<abstract>>").
//
// TenantID names the Package this class belongs to; empty means top-level.
// Auto-reparent on drag keeps this field in sync with the underlying
// graphs.GraphNode.ParentID.
//
// Href makes the class a link in a read-only Diagram: the pointer cursor shows
// over it, Tooltip (when set) appears, and a click is published to
// SubscribeLinkFollowed with Href as written. The diagram does not interpret
// the address. A Tooltip with no Href appears too, with no pointer and no click.
// An editable Diagram ignores both fields, because a click there selects.
type ClassNode struct {
	NodeID     string
	Name       string
	Stereotype string
	Fields     []Field
	Methods    []Method
	TenantID   string
	Href       string
	Tooltip    string
	// Look overrides the class box's colours in a read-only Diagram; the zero
	// value draws the theme's. An editable Diagram ignores it.
	Look ClassLook
}

// ClassLook colours one class of a read-only Diagram. A zero field leaves the
// theme's colour in place, so a class with the zero Look draws as it always has.
// The values are the author's own (a document's style), not tokens the widget
// derives.
type ClassLook struct {
	// Fill is the box's fill, Outline its outline and Ink the text of every row.
	Fill, Outline, Ink theme.ColorValue
	// OutlineWidth, when non-nil, is the outline's width in pixels; zero draws
	// no outline.
	OutlineWidth *theme.DimValue
}

// Note is a UML note: a box with a folded corner holding free text. Lines
// separated by "\n" stack. Attach it to a class with AddNoteLink, or leave it
// floating.
type Note struct {
	NodeID string
	Text   string
	// TenantID names the Package the note sits in; empty means top-level.
	TenantID string
}

// End is the decoration at one end of a Relation.
type End int

const (
	// EndNone is a bare line end.
	EndNone End = iota
	// EndArrow is the open arrowhead of an association or a dependency.
	EndArrow
	// EndInheritance is the hollow triangle of generalization and realization.
	EndInheritance
	// EndComposition is the filled diamond.
	EndComposition
	// EndAggregation is the hollow diamond.
	EndAggregation
	// EndLollipop is the ball on a stem that shows the class at that end as a
	// provided interface.
	EndLollipop
)

// Relation is one line between two classes, with a decoration, a cardinality
// and a name at each end. It covers every relationship a class diagram draws,
// which AddRelation turns into one edge.
type Relation struct {
	From, To string
	// FromEnd and ToEnd decorate the line where it meets From and To.
	FromEnd, ToEnd End
	// Dashed draws a dashed line: dependency and realization.
	Dashed bool
	// Label names the relation, centred on the line.
	Label string
	// FromCardinality and ToCardinality sit near their ends ("1", "0..*").
	FromCardinality, ToCardinality string
}

// Package is the UML "package" notation — a labeled rectangle containing
// other classes. Membership is derived from any ClassNode whose TenantID
// equals this package's NodeID, so callers manage one source of truth (the
// class's TenantID), not two.
type Package struct {
	NodeID string
	Name   string
	// TenantID names the Package this one sits in; empty means top-level. The
	// named package must already be added.
	TenantID string
}
