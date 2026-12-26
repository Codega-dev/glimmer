package catalog

import "github.com/ricochet2200/glimmer/core"

// Widget describes one host-facing widget entry. Registered from a
// widget package's init() via Register.
type Widget struct {
	// Name is the identifier (e.g. "Tree", "Button", "Dialog").
	// Unique across the registry.
	Name string

	// Summary is a one-line description, phrased without reference to any
	// specific downstream consumer.
	Summary string

	// Category groups entries for host palettes — a palette label, not a
	// package path ("inputs", "containers", "display", ...). It often matches
	// the widget's glimmer package directory, but widgets group by role, so a
	// few live elsewhere (DockArea under containers, Graph under display).
	Category string

	// Fields lists the widget's DATA properties: per-instance, per-row
	// values a binding can feed (Title, Text, IconName, Count...). A
	// variant never pins these; bindings own them.
	Fields []FieldSpec

	// Features lists capability toggles and behavioral selectors
	// (Expanded, Orientation, Selectable...). Pinnable by shape variants,
	// never bound.
	Features []FieldSpec

	// Style lists presentation slots (Fill, GapUnits...). Pinnable freely.
	Style []FieldSpec

	// Constructor is the Go function name that builds this widget
	// (e.g. "NewButton"). Tools that round-trip Go source to and from a
	// widget tree use this to map a parsed call expression back to a
	// Widget entry.
	Constructor string

	// Qualifier is the package selector used when this widget's
	// constructor is referenced from another package (e.g. "inputs" for
	// inputs.NewButton). Empty means the qualifier should be inferred
	// from import context — for glimmer-shipped widgets this is the
	// widget's subpackage directory name.
	Qualifier string

	// ImportPath is the Go import path of the package that declares this
	// widget's constructor. Empty means the glimmer module path plus "/"
	// plus Qualifier (github.com/ricochet2200/glimmer/inputs for
	// Qualifier "inputs"); set it only for entries outside that pattern,
	// e.g. GoEditor, whose qualifier "golang" lives at
	// github.com/ricochet2200/glimmer/editors/golang. Code generators
	// resolve a constructor's import through this field so one mapping
	// serves every emitter.
	ImportPath string

	// AcceptsChildren reports whether this widget is a container — that
	// is, whether other widgets can be nested inside it as children.
	// Tools that build trees of widgets use this to gate "add child"
	// operations on a parent type.
	AcceptsChildren bool

	// Overlay reports whether this is a portal/overlay widget (Menu,
	// MenuBar, Dialog, Tooltip): it renders in the top-most overlay layer
	// only while shown, so it cannot be laid out inline on a canvas.
	// Designer palettes omit overlay widgets (the default WidgetSet marks
	// them Hidden); they are configured instead through a placeable
	// trigger's properties (e.g. a button's menu items, a widget's tooltip
	// text), with the portal behaviour wired in code.
	Overlay bool

	// GoType is the qualified Go pointer type a value of this widget has
	// when referenced from another package (e.g. "*uml.Diagram"). Empty
	// means the default form "*<Qualifier>.<Name>" applies. Used by
	// codegen that emits typed accessors against a widget tree.
	GoType string

	// DisplayTypes lists the Go type strings this widget can render as a
	// cell display in a data-bound grid (e.g. ["string", "int",
	// "float64"]). A consumer that binds a struct field to a Tree column
	// filters the per-column Display picker by intersecting the field's
	// type with each widget's DisplayTypes. Empty means the widget isn't
	// offered as a cell display — explicit registration is the gate so
	// containers and chrome widgets don't leak into the picker.
	DisplayTypes []string

	// Signals lists the events this widget publishes through Publisher[T].
	// Empty means the widget publishes no observable signals.
	Signals []SignalEntry

	// Methods lists the public methods external code may invoke against
	// this widget — typically used as subscriber targets for another
	// widget's Signals. Empty means no methods are exposed.
	Methods []MethodEntry

	// Outputs lists the widget's readable values usable as a data-binding
	// filter operand — the values another query's filter can be driven by
	// (e.g. an Autocomplete's selected value, a Tree's selected row key).
	// Empty means the widget exposes no bindable output.
	Outputs []BindOutput

	// Inputs lists the widget's settable scalars a value-sink data binding
	// can write a query result into (e.g. a Label's text). Empty means the
	// widget is not a value-sink target.
	Inputs []BindInput

	// DataShape declares the shape of data this widget binds to, so a
	// host can route it to the right binding flow declaratively instead
	// of switching on the widget's name. DataShapeNone (the zero value) means
	// the widget is not data-bindable.
	DataShape DataShape

	// ChildRoles names the StyleRoles a widget tags its code-built
	// children with, for variant Descendants styling. A consumer whose
	// children are declared in a designed file leaves this empty (those
	// children are styled directly); a consumer that builds children in
	// code (RuleEditor rows) lists every role its builders tag, so a
	// host offers them in a picker instead of a free-text box — a
	// mistyped role matches nothing and styles nothing, silently.
	ChildRoles []ChildRole

	// ChildKinds declares virtual children: painted parts (Tree body
	// cells) that carry style but are not widgets. A DescendantRule
	// names the kind as its Base; the owning consumer maps the role to
	// itself and applies the kind's specs. Kinds never appear in All(),
	// never construct, and never match the instance walk — they exist
	// so cell-level chrome is addressable as descendant style without
	// widget-izing paint.
	ChildKinds []ChildKind

	// New constructs a fresh widget instance. Matches the NewXxx(id) shape
	// used throughout glimmer.
	New func(id string) core.Widget

	// Starter is the content every host gives a freshly created instance and
	// records as part of its document (a Stepper's first steps, a Checkbox's
	// first options). A document host applies it via ApplyStarter.
	Starter Starter

	// Example supplies content for a documentation picture only, for what a
	// document host must not record (a Timeline's events, a Kanban's cards,
	// a Menu's items). Only picture tools call it; it runs after Starter and
	// after the variant; it is idempotent (it does nothing when the widget
	// already holds content), because the tool calls it a second time after
	// a field combo; it starts no goroutine and reads no file or network.
	Example func(w core.Widget)
}

// Starter is the content a host gives a freshly created instance of a
// widget: field values set through the widget's own FieldSpec.Set, in
// order, and children built through the catalog and added with AddChild,
// in order.
type Starter struct {
	Fields   []FieldOverride
	Children []StarterChild
}

// StarterChild is one child a Starter builds: the catalog widget to
// construct, an optional variant applied to it, and fields set on it
// after its own Starter and variant.
type StarterChild struct {
	Widget  string
	Variant string
	Fields  []FieldOverride
}

// ChildKind is one virtual child of a widget: a named slot holding the
// FieldSpecs a variant's DescendantRule may target. The specs' Get/Set
// closures assert the PARENT widget type (a TreeCell spec reads a *Tree)
// — the kind is a lens over the owner's fields, not a second copy.
type ChildKind struct {
	// Name is the Base a DescendantRule names (e.g. "TreeCell").
	Name string
	// Summary is the one-line description for host surfaces.
	Summary string
	// Specs are the kind's style slots. Features or Style shape only —
	// never data (a kind styles paint, it carries no content).
	Specs []FieldSpec
}

// ChildRole is one styleable child role a widget tags: the Name a
// variant's DescendantRule matches, plus the Summary a host shows
// beside it. Pure data.
type ChildRole struct {
	// Name is the exact StyleRole string (e.g. "rule-field").
	Name string
	// Summary is the one-line description for host surfaces.
	Summary string
}

// AllFields returns every FieldSpec across Fields, Features, and Style in
// group order. Consumers that address properties by name (variant apply,
// allow-lists, screenshot sweeps) walk this, never one list. The returned
// slice and each spec's Options are fresh copies, so mutating them cannot
// write through to w or the registry.
func (w Widget) AllFields() []FieldSpec {
	out := make([]FieldSpec, 0, len(w.Fields)+len(w.Features)+len(w.Style))
	for _, list := range [][]FieldSpec{w.Fields, w.Features, w.Style} {
		for _, f := range list {
			out = append(out, cloneFieldSpec(f))
		}
	}
	return out
}

// LookupField resolves a property by FieldSpec.Name across all three
// lists. ok=false when no list declares it. The returned spec and its Options
// are fresh copies, so mutating them cannot write through to w or the
// registry.
func (w Widget) LookupField(name string) (FieldSpec, bool) {
	for _, f := range w.AllFields() {
		if f.Name == name {
			return f, true
		}
	}
	return FieldSpec{}, false
}

// IsDataField reports whether name is a data property (a Fields member):
// bindable, never variant-pinnable.
func (w Widget) IsDataField(name string) bool {
	for _, f := range w.Fields {
		if f.Name == name {
			return true
		}
	}
	return false
}

// Group names the list declaring the property: "Fields", "Features",
// "Style", or "" when undeclared.
func (w Widget) Group(name string) string {
	for _, f := range w.Fields {
		if f.Name == name {
			return "Fields"
		}
	}
	for _, f := range w.Features {
		if f.Name == name {
			return "Features"
		}
	}
	for _, f := range w.Style {
		if f.Name == name {
			return "Style"
		}
	}
	return ""
}

// TakesOptions reports whether the widget renders an option list (a
// pick-list of choices): the DataShapeOptions appetite. Option-list
// machinery (relation pickers, transition dropdowns) attaches to these
// widgets and no others.
func (w Widget) TakesOptions() bool {
	return w.DataShape == DataShapeOptions
}

// DataShape names the kind of data a widget consumes. It is the declarative
// answer to "which binding flow does this widget want", replacing the
// hardcoded type switches a consumer would otherwise accumulate — one per
// widget family — in its wizard routing.
//
// It describes the widget's own appetite, not any consumer's UI: a widget that
// wants rows says so, and it is the consumer's business what wizard step that
// implies.
type DataShape int

const (
	// DataShapeNone: not data-bindable.
	DataShapeNone DataShape = iota
	// DataShapeRows: a paged table of records — Trees, tables, bound
	// containers, and scatter plots, which read two numeric columns of the
	// same tables a Tree does.
	DataShapeRows
	// DataShapeBoard: a paged table of records grouped into lanes by a
	// key field — Kanban boards, which project each record onto fixed
	// card slots (title, badge, labels, assignees, lane key) instead of
	// caller-authored columns.
	DataShapeBoard
	// DataShapeOptions: a pick-list of choices for a selector.
	DataShapeOptions
	// DataShapeValue: a single scalar written into the widget (see Inputs).
	DataShapeValue
	// DataShapeSeries: bucketed time series — a range, a bucket, an
	// aggregate and optional grouping.
	DataShapeSeries
	// DataShapeDiagram: class/association records for a diagram canvas —
	// class rows plus typed edges between them.
	DataShapeDiagram
	// DataShapeSchema: a source's field list — each field's name, kind and
	// choice values — for a widget that builds comparisons against it (a
	// condition editor). Metadata only: no rows are read.
	DataShapeSchema
	// DataShapeNotifications: a paged table of notices addressed to the
	// caller; fixed row vocabulary mapped by field.
	DataShapeNotifications
)

// String returns the lowercase shape name used in serialized specs.
func (d DataShape) String() string {
	switch d {
	case DataShapeRows:
		return "rows"
	case DataShapeBoard:
		return "board"
	case DataShapeOptions:
		return "options"
	case DataShapeValue:
		return "value"
	case DataShapeSeries:
		return "series"
	case DataShapeDiagram:
		return "diagram"
	case DataShapeSchema:
		return "schema"
	case DataShapeNotifications:
		return "notifications"
	}
	return "none"
}

// ParseDataShape maps a serialized shape name back to its value.
func ParseDataShape(s string) DataShape {
	switch s {
	case "rows":
		return DataShapeRows
	case "board":
		return DataShapeBoard
	// "items" was a declared shape no widget ever used; it reads as
	// unbound so old saved docs still load.
	case "items":
		return DataShapeNone
	case "options":
		return DataShapeOptions
	case "value":
		return DataShapeValue
	case "series":
		return DataShapeSeries
	case "diagram":
		return DataShapeDiagram
	case "schema":
		return DataShapeSchema
	case "notifications":
		return DataShapeNotifications
	}
	return DataShapeNone
}

// SignalEntry describes one event a widget publishes through Publisher[T]
// (single-payload) or via a struct payload / Publisher of a tuple
// (multi-payload). Framework-neutral metadata describing the widget's own
// observable surface — tools that wire up event handlers (connectors,
// codegen) consume this to enumerate publish points without reflecting on
// the concrete widget value.
//
// For single-payload signals callers set ParamType; for multi-payload
// signals they set ParamTypes. Params returns the canonical list either
// way, so consumers should prefer it over reading the raw fields.
type SignalEntry struct {
	// Name is the signal label. The Subscribe method on the widget is
	// "Subscribe" + Name (e.g. "Clicked" -> SubscribeClicked).
	Name string

	// ParamType is the Go type the signal delivers when the signal has
	// exactly one payload. Empty means no payload. Leave ParamType empty
	// and set ParamTypes when the signal has zero or two-plus payloads —
	// they're mutually exclusive shorthands; setting both is a bug.
	ParamType string

	// ParamTypes is the ordered list of payload types for multi-payload
	// signals. Empty means "fall back to ParamType". When non-empty, it
	// supersedes ParamType.
	ParamTypes []string

	// Case, when non-nil, marks the signal's payload as a multiplexed bundle:
	// one publish point carrying events for several logical sources, told
	// apart by a discriminant field (a Tree's RowAction fires for every
	// action-column button; Col says which). A consumer that wires a handler
	// to ONE case guards on Case.Field and hands the handler Case.Param — the
	// inner event — so per-case handlers share a signature with the widget's
	// other row-level signals instead of each unpacking the bundle.
	Case *SignalCase

	// Fields lists the payload's projectable scalar fields: a consumer
	// building a wire may thread one of these into a handler argument in
	// place of the whole payload, so handler signatures stay scalar and
	// source-agnostic (ShowBug(id string), not ShowBug(RowActivated)).
	// Declared for single-payload struct signals only; nil offers no
	// projections.
	Fields []SignalField

	// Record is the dotted path from the payload value to the row's
	// field-keyed record map (map[string]any) — "Node.Record" for a Tree's
	// RowActivated. When non-empty, a consumer may project one record
	// column into a handler argument (v.Node.Record["state"], asserted to
	// the column's type). Empty means the payload carries no record.
	Record string
}

// SignalCase describes how a multiplexed signal payload splits into per-case
// handlers: Field is the discriminant on the payload struct, Param the payload
// field a case-scoped handler receives, ParamType its Go type.
type SignalCase struct {
	Field     string // discriminant field on the payload struct (e.g. "Col")
	Param     string // payload field handed to a case-scoped handler (e.g. "Row")
	ParamType string // Param's type (e.g. "RowActivated")
}

// SignalField describes one projectable scalar field of a struct signal
// payload: Name is the field on the payload struct, Type the scalar type the
// projection yields, and Cast, when non-empty, the Go conversion a code
// emitter wraps around the field access so the projection has Type (a
// data.Key field reaches a string parameter via Cast "string").
type SignalField struct {
	Name string
	Type string
	Cast string
}

// Params returns the canonical payload list for the signal, regardless
// of which shorthand the caller used. Empty slice for nullary signals.
func (s SignalEntry) Params() []string {
	if len(s.ParamTypes) > 0 {
		return s.ParamTypes
	}
	if s.ParamType == "" {
		return nil
	}
	return []string{s.ParamType}
}

// MethodEntry describes one public method a widget exposes for invocation
// by external connectors. Same neutrality bar as SignalEntry — it
// describes the widget's own callable surface, not any specific consumer's
// UI.
type MethodEntry struct {
	Name       string
	ParamTypes []string // nil/empty = no params

	// Doc is a one-line explanation for pickers and tooltips (mirrors
	// FieldSpec.Doc). Registrars author it for widget methods; scanners fill
	// it from the first sentence of a handler's doc comment. Optional.
	Doc string

	// File is the basename of the file declaring the callable. Scanners set
	// it so a picker can group package-level functions by file; registrar
	// entries leave it empty. Optional.
	File string
}

// BindOutput describes one readable value a data binding can use as a filter
// operand: the operand's name, its Go type, and the method names a consumer's
// emitter uses to read it and react to its changes. Same neutrality bar as
// SignalEntry — it names the widget's own bindable surface, not any specific
// consumer's UI. Consumers that wire one widget's value into another query's
// filter read this to emit reflection-free typed code.
type BindOutput struct {
	// Field is the operand name a binding references — both the host
	// label and the value stored in the binding spec (e.g. "value",
	// "selectedRow").
	Field string

	// Type is the Go type the accessor returns (e.g. "string"). It is the
	// type flowing into the query filter.
	Type string

	// Accessor is the zero-arg method that reads the current value, called
	// as <var>.<Accessor>() (e.g. "Value", "Text", "SelectedRowKey").
	Accessor string

	// Subscribe is the method that registers a change callback and returns
	// an unsubscribe handle (e.g. "SubscribeChanged",
	// "SubscribeSelectionChanged").
	Subscribe string

	// EventArg is the Go type of the Subscribe callback's single parameter
	// (e.g. "AutocompleteChangeEvent", "string"). Empty means the callback
	// is nullary (func()). Unqualified — a cross-package emitter prepends
	// the widget's Qualifier when the type lives in the widget's package.
	EventArg string
}

// BindInput describes one settable scalar a value-sink data binding writes a
// query result into (e.g. a Label's text from a `count` aggregate). Setter is
// the method invoked with the (consumer-converted) value: <var>.<Setter>(v).
// Same neutrality bar as BindOutput.
type BindInput struct {
	// Field is the operand name a binding references and the host label
	// (e.g. "text", "count").
	Field string

	// Type is the Go type the Setter takes (e.g. "string", "int"). The
	// consumer converts the query's scalar result into this type.
	Type string

	// Setter is the one-arg method that writes the value and repaints
	// (e.g. "SetText", "SetCount").
	Setter string

	// Property names the Fields-list property this input feeds, when it
	// feeds one (e.g. a "text" input feeding the "Text" property). It is
	// how record seeding and legacy display resolve a primary input to the
	// property address that supersedes it. Empty means the input feeds no
	// catalog property (inputs on types without bindable properties).
	Property string
}

// FieldType is the semantic hint for a FieldSpec — what kind of editor a
// host should offer for the field. Distinct from the field's Go type:
// FieldColor and a Go [4]uint8 carry the same bytes but mean different
// things to a host.
type FieldType int

const (
	FieldString FieldType = iota
	FieldBool
	FieldInt
	FieldFloat
	FieldColor // value is a theme.ColorValue (a token ref or a literal), not a bare color.RGBA
	FieldEnum
	FieldFunc
	FieldDim      // value is a theme.DimValue (a dimension token ref or a literal int)
	FieldIcon     // value is a semantic icon name resolved through theme.IconProvider
	FieldGradient // value is a theme.GradientValue
)

// FieldOption is one selectable choice of a FieldEnum field: the Go-typed
// enum value passed to FieldSpec.Set, paired with a display/slug label. Only
// FieldEnum fields populate FieldSpec.Options; other field types leave it nil.
type FieldOption struct {
	// Value is the concrete Go enum value (same dynamic type as the field's
	// Default) handed straight to FieldSpec.Set.
	Value any

	// Label is the short human-facing / slug name for the option — typically
	// the enum identifier with its type prefix stripped ("Filled", "Small").
	Label string
}

// FieldSpec describes one host-editable field on a widget instance.
// Get and Set are typed closures supplied at registration time; consumers
// read and write fields through them instead of reflecting on Name.
type FieldSpec struct {
	// Name is the Go name the field is saved under: the widget's type has an
	// exported Set<Name> method taking Default's type, or else an exported
	// (possibly promoted) field <Name>, and writing through it leaves Get
	// reading what Set leaves. A different display name goes in Label.
	Name string

	// Label is the human-facing label a host surface should show.
	// Empty means "use Name".
	Label string

	// Type is the semantic editor hint.
	Type FieldType

	// Options lists the selectable choices for a FieldEnum field, in
	// declaration order. Only FieldEnum fields populate it; every other field
	// type leaves it nil. Each entry's Value is a Go-typed enum value suitable
	// for Set, so a consumer can enumerate an enum field's choices without
	// reflecting on the concrete enum type — the screenshot tooling sweeps
	// these to render one shot per option, and a host can build the value
	// picker from them.
	Options []FieldOption

	// Default carries the field's zero-state default as a Go-typed value.
	// Its dynamic type conveys the underlying Go type for consumers that
	// need it (e.g. to allocate matching editor state).
	Default any

	// Doc is a one-line explanation for tooltips / inline help. Optional.
	Doc string

	// Get returns the field's current value on w. Required.
	Get func(w core.Widget) any

	// Set writes v to the field on w. Required. v is expected to be the
	// same Go type as Default; consumers are responsible for the type
	// match.
	Set func(w core.Widget, v any)

	// PerRow marks a field the widget evaluates once per row (a table's row
	// fill, text colour, visibility) rather than once for the whole widget.
	// Its conditions read the row's columns and state.* flags, are evaluated
	// by the widget at paint (see RowConditionalHost), and may live on a
	// variant; a widget-level field's conditions read page context and are
	// evaluated by the host on change.
	PerRow bool
}
