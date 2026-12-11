package uml

// Visibility maps to the leading-symbol convention used in UML class
// diagrams: + public, - private, # protected, ~ package-private.
type Visibility int

const (
	VisPublic Visibility = iota
	VisPrivate
	VisProtected
	VisPackage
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
type Method struct {
	Visibility Visibility
	Name       string
	Params     []Field
	ReturnType string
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
type ClassNode struct {
	NodeID     string
	Name       string
	Stereotype string
	Fields     []Field
	Methods    []Method
	TenantID   string
}

// Package is the UML "package" notation — a labeled rectangle containing
// other classes. Membership is derived from any ClassNode whose TenantID
// equals this package's NodeID, so callers manage one source of truth (the
// class's TenantID), not two.
type Package struct {
	NodeID string
	Name   string
}
