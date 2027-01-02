package inputs

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Condition edits one comparison of a predicate — field, operator, value — as
// a chip sentence: up to three segments in one SegmentedRow shell. It is the
// leaf the rule surfaces (rule editor, column funnel, property panel conditionals)
// are assembled from.
//
// What each segment is comes from the host's predicate.Schema, never from the
// condition: the stored node carries only {op, ref, val, val_ref}, and the
// field's Kind is looked up again on every rebuild, so a schema that changed
// under a stored condition surfaces as an invalid segment rather than a
// silent reinterpretation.
//
//   - Field: ComboAutocomplete over Schema.Fields(), led by the kind glyph;
//     once picked its clear ✕ returns the condition to unpicked. Hidden when the schema offers exactly one field (a one-option picker is a
//     dead control); that field is adopted automatically. A nil schema accepts
//     any ref: the field is a typed text segment and the kind is Text.
//   - Operator: ComboSelect over predicate.OpsFor(kind), worded by OpLabel. A
//     Flag folds its value into the operator — "is on" (eq true) and "is off"
//     (ne true, so an absent flag counts as off). Hidden when only one choice.
//   - Value: chosen by kind × operator arity × whether the field lists Options.
//     None for is set / is not set and for flags; a numeric TextInput for Number;
//     ComboAutocomplete (closed to Options) for Choice; a free-solo ComboBox for
//     Text that lists suggestions, else a TextInput; a Multiple ComboBox for is
//     any of / is none of (closed for Choice, free-solo chips for Text); the
//     registered date editor for Date (see RegisterConditionDateEditor); a
//     TextInput for matches. A one-value operator also offers the schema's
//     other fields of the same kind as the value (field comparison, ValRef):
//     the pick stores ValRef and clears Val; typing a fixed value clears
//     ValRef. Number and Date use a free-solo combo when fields are offered
//     (the typed editor only when none are); Text and Choice carry the picks
//     beside their fixed options and value sources. A Choice with no Options
//     of its own (and no value sources or as-values) uses a free-solo combo
//     when only fields are offered, so a typed value commits as Val.
//
// Free solo appears only where the value domain is open — Text values, and
// a Choice with no fixed options of its own. Choice Options are the whole
// domain when listed; a Text field's Options are suggestions (a funnel's
// values come from the rows loaded so far, not from every row).
//
// Until a field is picked the shell is dashed and shows only the field segment:
// an operator and value mean nothing yet.
//
// Changing an earlier segment carries the later ones: a new field keeps the
// operator when its kind offers it (else the kind's first) and keeps the value
// only when it still fits; switching between one value and a list wraps the
// value or keeps the first; switching to is set parks the value, and switching
// back restores it.
//
// The value is the canonical predicate text the rest of the system stores
// (guards, conditional rules): Value / SetValue read and write it, and Changed
// publishes it with every edit, so a stored rule binds straight in and an edit
// can be saved as-is. Node / SetNode are the typed form of the same leaf.
//
// Variants (Material 3/MUI chip vocabulary): Outlined — the default, an outline on the
// raised surface — and Filled, a tonal fill with no outline, each with a Small
// form (shorter shell, tighter segments) for dense hosts such as table cells.
// The look is ConditionVariant; the sizes are the HeightMult / PadMult
// multiples, which the named variants set together.
//
// The schema is the host's to supply — SetSchema in code, or a host's data
// binding (catalog DataShapeSchema) emitting it from a source's columns. The
// grip, remove button and drag are the host's too. Msg passes through untouched.
//
// **invariant:** Node() is always a comparison leaf, never a combinator.
// **invariant:** the visible segments match the model: an arity-0 operator
// (is set / is not set, or any flag state) shows no value segment, and an
// unpicked field shows no operator or value segment.
// **invariant:** Problem() names the first segment, left to right, whose stored
// value the schema rejects; that segment is drawn in its error state, the
// outline turns Error, and the caption below states the problem.
type Condition struct {
	*core.BaseWidget

	schema predicate.Schema
	node   predicate.Node
	// parked holds the value while an arity-0 operator hides the value
	// segment, so a detour through "is set" loses nothing.
	parked any
	// parkedValRef holds the field pick while an arity-0 operator hides the
	// value segment, alongside parked.
	parkedValRef string

	shell    *SegmentedRow
	caption  *Label
	valueErr func(bool)
	seq      int
	// lastAccessInit / lastAccessRead track the effective access the
	// segments were last built at, so Layout rebuilds on a change.
	lastAccessInit bool
	lastAccessRead bool
	// freeField is the typed field segment a nil schema uses. It survives
	// rebuilds so the caret stays put when the first keystroke turns an
	// unpicked condition into a picked one (adding the other segments).
	freeField *TextInput
	// syncing is set while the model is pushed into freeField, whose SetText
	// publishes; the echo must not read as an edit.
	syncing bool

	// optSrc is the live value list behind the schema's refs, or nil. The
	// schema stays the vocabulary (refs, kinds, static options); the source
	// only overlays fresher Options for refs it reports Ready. Arrival never
	// rewrites the leaf - SyncOptions rebuilds the value segment around the
	// stored value instead.
	optSrc predicate.OptionSource
	// valSrcs are the live widget outputs offered as the value, or nil. A
	// picked one stores {"widget","field"} as the leaf value; the host
	// resolves it at query time.
	valSrcs []ValueSource
	// builtOptions is the option list the current value segment was built
	// with, so SyncOptions can tell arrival apart from nothing changing.
	builtOptions []predicate.Option

	changed core.Publisher[ConditionChangeEvent]

	// Variant selects the shell's look; see ConditionVariant.
	variant ConditionVariant

	Fill         theme.ColorValue
	BorderColor  theme.ColorValue
	DividerColor theme.ColorValue

	// HeightMult and PadMult size the shell (row height, per-segment inset) in
	// Space units; they forward to the SegmentedRow. GlyphMult sizes the kind
	// glyph that leads the field segment.
	HeightMult float64
	PadMult    float64
	GlyphMult  float64

	// SegmentRoles names StyleRoles stamped on the field/operator/value
	// segments, so a host composing conditions (a rule editor) can address
	// its leaves through its own variant Descendants. Empty disables.
	// Set through SetSegmentRoles, which rebuilds so the tags land on the
	// current segments too.
	SegmentRoles ConditionSegmentRoles
}

// ConditionSegmentRoles names the StyleRole each Condition segment carries
// for a composing host. The names are the host's vocabulary, not the
// condition's — a rule editor passes its rule-field/rule-operator/
// rule-value roles, and its Full variant keeps working unchanged.
type ConditionSegmentRoles struct {
	Field    string
	Operator string
	Value    string
}

// SetSegmentRoles stores roles and rebuilds so they land on the current
// segments too, not just the next structural edit.
func (c *Condition) SetSegmentRoles(roles ConditionSegmentRoles) {
	c.SegmentRoles = roles
	c.rebuild()
}

// ConditionVariant selects a Condition's shell look (Material 3 / MUI chip variants).
type ConditionVariant int

const (
	// ConditionOutlined is a hairline outline on the raised surface — the
	// default, and the one that reads on any container.
	ConditionOutlined ConditionVariant = iota
	// ConditionFilled is a tonal fill with no outline, for hosts where an
	// outline would add noise (a dense list of conditions).
	ConditionFilled
)

// ConditionChangeEvent is what Changed publishes: the edited leaf in both
// forms, and whether it is ready to evaluate.
type ConditionChangeEvent struct {
	// Value is the canonical predicate text (Condition.Value).
	Value string
	// Node is the typed leaf (Condition.Node).
	Node predicate.Node
	// Complete reports Condition.Complete at the moment of the edit.
	Complete bool
}

// ConditionProblem names which segment of a Condition the schema rejects.
type ConditionProblem int

const (
	ConditionOK ConditionProblem = iota
	// ConditionUnknownField: the ref is not in the schema.
	ConditionUnknownField
	// ConditionBadOperator: the field's kind does not offer the operator.
	ConditionBadOperator
	// ConditionBadValue: the value does not parse as the field's kind.
	ConditionBadValue
	// ConditionNotAnOption: a Choice value is not one of the field's Options.
	ConditionNotAnOption
)

// Message is the caption shown under an invalid condition.
func (p ConditionProblem) Message() string {
	switch p {
	case ConditionUnknownField:
		return "no such field in this context"
	case ConditionBadOperator:
		return "this field doesn't support that comparison"
	case ConditionBadValue:
		return "value doesn't fit this field"
	case ConditionNotAnOption:
		return "not one of this field's values"
	}
	return ""
}

// ConditionDateEditor builds a Date value segment: a bare editor seeded with
// iso ("2006-01-02", "" for none), drawn in its error state when invalid, that
// calls commit with each new ISO date ("" when cleared).
type ConditionDateEditor func(id, iso string, invalid bool, commit func(iso string)) core.Widget

var conditionDateEditor ConditionDateEditor

// RegisterConditionDateEditor installs the Date value segment. datetime
// registers its DateField at init: inputs cannot import datetime (datetime
// imports inputs), so the dependency points the other way. A binary that never
// links datetime gets a TextInput that accepts an ISO date.
func RegisterConditionDateEditor(fn ConditionDateEditor) { conditionDateEditor = fn }

const (
	conditionPlaceholderField = "pick a field"
	conditionPlaceholderValue = "value"
	conditionDateLayout       = "2006-01-02"
	conditionTrue             = "true"
)

// accessRead reports whether the Condition's effective access is
// AccessRead. Read live on every build and input path, so a parent
// returning to write restores editing with no registry to clear.
func (c *Condition) accessRead() bool {
	return core.EffectiveAccess(c) == core.AccessRead
}

// Layout rebuilds the segments when effective access changed since the
// last layout, so a parent's SetAccess reaches the Condition through its
// normal frame without the host touching internals.
func (c *Condition) Layout(r render.Rect) {
	read := c.accessRead()
	if c.lastAccessInit && read != c.lastAccessRead {
		c.rebuild()
	}
	c.lastAccessInit, c.lastAccessRead = true, read
	c.BaseWidget.Layout(r)
}

// NewCondition builds a condition over init, edited against schema (nil
// accepts any ref). An init with no Op starts as "is". At AccessRead it
// still shows the sentence, but no segment opens an editor.
func NewCondition(id string, schema predicate.Schema, init predicate.Node) *Condition {
	c := &Condition{
		BaseWidget: core.NewBaseWidget(id),
		schema:     schema,
		node:       conditionCopy(init),
		HeightMult: conditionRegular.height,
		PadMult:    conditionRegular.pad,
		GlyphMult:  3,
	}
	if c.node.Op == "" {
		c.node.Op = predicate.OpEq
	}
	if op, ok := predicate.Canonicalize(c.node.Op); ok {
		c.node.Op = op
	}
	c.adoptSoleField()
	c.Build()
	c.rebuild()
	c.lastAccessInit, c.lastAccessRead = true, c.accessRead()
	return c
}

// Build creates the static shell: the segment row above the problem caption.
func (c *Condition) Build() {
	tk := theme.Active().Tokens
	c.SetLayout(layout.NewVerticalLayout(tk.Space(1)))
	c.SetLayoutCrossAlign(core.AlignStart)
	c.shell = NewSegmentedRow(c.ID() + "-shell")
	c.caption = NewLabel(c.ID()+"-caption", "")
	c.caption.Typography = theme.UITextStyleCaption
	c.caption.TextColor = theme.TokenColor(theme.ColorError)
	c.AddChild(c.shell)
	c.AddChild(c.caption)
}

// Measure floors the condition at its natural size: a chip sentence crushed
// below its segments (or its caption) is illegible, so a shrinking parent must
// stop there. Assigned each pass so the floor follows the segments; an axis a
// host pins with Max is left alone.
func (c *Condition) Measure(cs render.Constraints) render.Size {
	nat := c.BaseWidget.Measure(render.Constraints{})
	if c.Hints.Max.W == 0 {
		c.Hints.Min.W = nat.W
	}
	if c.Hints.Max.H == 0 {
		c.Hints.Min.H = nat.H
	}
	return c.BaseWidget.Measure(cs)
}

// Node returns a copy of the edited leaf.
func (c *Condition) Node() predicate.Node { return conditionCopy(c.node) }

// SetNode replaces the edited leaf without publishing.
func (c *Condition) SetNode(n predicate.Node) {
	c.node = conditionCopy(n)
	if c.node.Op == "" {
		c.node.Op = predicate.OpEq
	}
	if op, ok := predicate.Canonicalize(c.node.Op); ok {
		c.node.Op = op
	}
	c.parked = nil
	c.parkedValRef = ""
	c.adoptSoleField()
	c.revalidateValRef()
	c.rebuild()
}

// Schema returns the schema the condition edits against (nil: any ref).
func (c *Condition) Schema() predicate.Schema { return c.schema }

// SetSchema swaps the schema the condition is checked and edited against; the
// stored leaf is kept and re-checked, never rewritten.
func (c *Condition) SetSchema(s predicate.Schema) {
	c.schema = s
	c.adoptSoleField()
	c.revalidateValRef()
	c.rebuild()
}

// revalidateValRef drops a stored ValRef (or a parked one) that the current
// schema no longer offers — a schema swap, a field or operator change.
func (c *Condition) revalidateValRef() {
	if c.node.ValRef != "" && !c.valRefOffered(c.node.ValRef) {
		c.node.ValRef = ""
		c.node.Val = nil
	}
	if c.parkedValRef != "" && !c.valRefOffered(c.parkedValRef) {
		c.parkedValRef = ""
	}
}

// valRefOffered reports whether ref is currently pickable as this leaf's
// value: a same-kind schema field other than the row's own field, for an
// arity-one operator.
func (c *Condition) valRefOffered(ref string) bool {
	if ref == "" {
		return false
	}
	for _, f := range c.offeredFields() {
		if f.Ref == ref {
			return true
		}
	}
	return false
}

// SetOptionSource attaches the live value list behind the schema's refs. The
// schema stays the vocabulary (refs, kinds, static options); a ref the source
// reports Ready edits against the source's list instead. The stored leaf is
// kept and re-checked, never rewritten.
func (c *Condition) SetOptionSource(src predicate.OptionSource) {
	c.optSrc = src
	c.rebuild()
}

// SetValueSources offers live widget outputs as the value beside const
// values. A picked one stores {"widget","field"} as the leaf value; the
// host resolves it at query time. Offered only for text/choice scalar
// comparisons - set operators keep their const lists.
func (c *Condition) SetValueSources(srcs []ValueSource) {
	c.valSrcs = append([]ValueSource(nil), srcs...)
	c.rebuild()
}

// SyncOptions re-reads the option source for the current ref, rebuilding only
// the value segment when the list changed since it was built. The field and
// operator segments (and their focus) are untouched; typed text carries into
// the new control, and the stored leaf is unchanged. Reports whether anything
// was rebuilt. Hosts call it after the source's Poll names changed refs.
func (c *Condition) SyncOptions() bool {
	if c.accessRead() {
		return false
	}
	if c.optSrc == nil {
		return false
	}
	cur := c.currentOptions()
	if equalPredicateOptions(cur, c.builtOptions) {
		return false
	}
	if conditionArity(c.kind(), c.node.Op) == arityNone {
		c.builtOptions = cur
		return false
	}
	kids := c.shell.Children()
	seg := c.valueSegment(false)
	if len(kids) == 0 || seg == nil {
		c.rebuild()
		return true
	}
	c.shell.RemoveChild(kids[len(kids)-1])
	c.shell.AddChild(seg)
	c.builtOptions = cur
	c.valueEdited()
	c.Repaint()
	return true
}

// sourceOverlaySchema is the effective schema while a ref's live list is
// Ready: the static schema with that one ref's Options replaced. Kinds,
// operators and every other ref read through untouched, so arrival can
// never change what a leaf means - only what its value picker offers.
type sourceOverlaySchema struct {
	inner predicate.Schema
	ref   string
	opts  []predicate.Option
}

func (s sourceOverlaySchema) Fields() []predicate.Field {
	if s.inner == nil {
		return []predicate.Field{{Ref: s.ref, Kind: predicate.KindText, Options: s.opts}}
	}
	out := append([]predicate.Field(nil), s.inner.Fields()...)
	for i := range out {
		if out[i].Ref == s.ref {
			out[i].Options = s.opts
		}
	}
	return out
}

func (s sourceOverlaySchema) Field(ref string) (predicate.Field, bool) {
	if ref == s.ref {
		if s.inner != nil {
			if f, ok := s.inner.Field(ref); ok {
				f.Options = s.opts
				return f, true
			}
		}
		return predicate.Field{Ref: ref, Kind: predicate.KindText, Options: s.opts}, true
	}
	if s.inner == nil {
		return predicate.Field{}, false
	}
	return s.inner.Field(ref)
}

// effSchema is the schema the leaf edits against right now: the static one,
// overlaid with the source's list while the current ref is Ready.
func (c *Condition) effSchema() predicate.Schema {
	if c.optSrc == nil || strings.TrimSpace(c.node.Ref) == "" {
		return c.schema
	}
	if opts, st := c.optSrc.Options(c.node.Ref); st == predicate.OptionReady {
		return sourceOverlaySchema{inner: c.schema, ref: c.node.Ref, opts: opts}
	}
	return c.schema
}

// currentOptions is the option list the value segment should offer now.
func (c *Condition) currentOptions() []predicate.Option {
	if es := c.effSchema(); es != nil {
		if f, ok := es.Field(c.node.Ref); ok {
			return f.Options
		}
	}
	return nil
}

// equalPredicateOptions reports whether two option lists offer the same
// values in the same order. Nil and empty read the same: neither offers.
func equalPredicateOptions(a, b []predicate.Option) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Value != b[i].Value || a[i].Label != b[i].Label {
			return false
		}
	}
	return true
}

// CommitPendingText settles every segment combo (free-solo commits pending
// trigger text, closed combos revert to their committed display), so a
// commit button pressed with typed text reads what the user sees. Called
// by composing hosts before reading Node.
func (c *Condition) CommitPendingText() {
	if c.accessRead() {
		return
	}
	var walk func(w core.Widget)
	walk = func(w core.Widget) {
		if cb, ok := w.(*ComboBox); ok {
			cb.settleTriggerText()
		}
		for _, ch := range w.Children() {
			walk(ch)
		}
	}
	walk(c.shell)
}

// Value returns the leaf as canonical predicate text, or "" while no field is
// picked (there is no condition yet).
func (c *Condition) Value() string {
	if strings.TrimSpace(c.node.Ref) == "" {
		return ""
	}
	return c.node.Canonical()
}

// SetValue loads canonical predicate text without publishing. "" clears the
// condition. Text that does not decode, or that holds a group rather than a
// single comparison, also clears it — a Condition shows one leaf, and a group
// belongs to a rule editor.
func (c *Condition) SetValue(text string) {
	if strings.TrimSpace(text) == "" {
		c.SetNode(predicate.Node{})
		return
	}
	n, err := predicate.Decode(text)
	if err != nil || n.Op == predicate.OpAnd || n.Op == predicate.OpOr || n.Op == predicate.OpNot {
		c.SetNode(predicate.Node{})
		return
	}
	c.SetNode(n)
}

// Variant reports the shell's look; see ConditionVariant.
func (c *Condition) Variant() ConditionVariant { return c.variant }

// SetVariant switches the shell's look.
func (c *Condition) SetVariant(v ConditionVariant) {
	c.variant = v
	c.restyle()
}

// SubscribeChanged registers fn for every edit.
func (c *Condition) SubscribeChanged(fn func(ConditionChangeEvent)) func() {
	return c.changed.Subscribe(fn)
}

// AcceptsChildren reports false: the segments mirror the model, so a host
// may not add children of its own.
func (c *Condition) AcceptsChildren() bool { return false }

// Problem reports the first segment the effective schema rejects, or ConditionOK.
func (c *Condition) Problem() ConditionProblem {
	return conditionProblem(c.effSchema(), c.node)
}

// Complete reports whether the leaf is ready to evaluate: a field is picked,
// nothing is invalid, and an operator that takes a value has one.
func (c *Condition) Complete() bool {
	if strings.TrimSpace(c.node.Ref) == "" || c.Problem() != ConditionOK {
		return false
	}
	if conditionArity(c.kind(), c.node.Op) == 0 {
		return true
	}
	if c.node.ValRef != "" {
		return true
	}
	switch v := c.node.Val.(type) {
	case nil:
		return false
	case string:
		return strings.TrimSpace(v) != ""
	case []string:
		return len(v) > 0
	case []any:
		return len(v) > 0
	}
	return true
}

func (c *Condition) fire() {
	if c.accessRead() {
		return
	}
	c.changed.Publish(ConditionChangeEvent{Value: c.Value(), Node: c.Node(), Complete: c.Complete()})
}

func (c *Condition) nextID(part string) string {
	c.seq++
	return c.ID() + "-" + part + "-" + strconv.Itoa(c.seq)
}

// adoptSoleField picks the only field a one-field schema offers, so hiding
// that field's picker never leaves the condition unpicked.
func (c *Condition) adoptSoleField() {
	if c.schema == nil || strings.TrimSpace(c.node.Ref) != "" {
		return
	}
	if fs := c.schema.Fields(); len(fs) == 1 {
		c.node.Ref = fs[0].Ref
	}
}

func (c *Condition) field() (predicate.Field, bool) {
	if c.schema == nil && c.optSrc == nil {
		return predicate.Field{}, false
	}
	if es := c.effSchema(); es != nil {
		return es.Field(c.node.Ref)
	}
	return predicate.Field{}, false
}

func (c *Condition) kind() predicate.Kind {
	if f, ok := c.field(); ok {
		return f.Kind
	}
	return predicate.KindText
}

// ── Rebuild ─────────────────────────────────────────────────────────────

// rebuild regenerates the segments from the model. Structural edits (field,
// operator) call it; value edits do not, so focus survives typing.
func (c *Condition) rebuild() {
	if c.accessRead() {
		c.rebuildReadOnly()
		return
	}
	// Terminal for every rebuilt segment, except the cached free-form field
	// which is re-attached below and must stay mounted.
	for _, ch := range append([]core.Widget(nil), c.shell.Children()...) {
		if c.freeField != nil && ch == core.Widget(c.freeField) {
			c.shell.DetachChild(ch)
		} else {
			c.shell.RemoveChild(ch)
		}
	}
	c.valueErr = nil
	problem := c.Problem()

	unpicked := strings.TrimSpace(c.node.Ref) == ""
	if !c.soleField() {
		c.shell.AddChild(c.fieldSegment(problem == ConditionUnknownField))
	}
	if !unpicked {
		if seg := c.opSegment(problem == ConditionBadOperator); seg != nil {
			c.shell.AddChild(seg)
		}
		if seg := c.valueSegment(problem == ConditionBadValue || problem == ConditionNotAnOption); seg != nil {
			c.shell.AddChild(seg)
		}
	}
	c.shell.Dashed = unpicked
	c.builtOptions = c.currentOptions()
	c.applyProblem(problem)
}

// rebuildReadOnly builds the sentence as static text: no editor opens, no
// value changes. The caption and shell styling still follow Problem.
func (c *Condition) rebuildReadOnly() {
	for _, ch := range append([]core.Widget(nil), c.shell.Children()...) {
		if c.freeField != nil && ch == core.Widget(c.freeField) {
			c.shell.DetachChild(ch)
		} else {
			c.shell.RemoveChild(ch)
		}
	}
	c.valueErr = nil
	problem := c.Problem()
	unpicked := strings.TrimSpace(c.node.Ref) == ""
	if !c.soleField() {
		c.shell.AddChild(c.readOnlyFieldSegment(problem == ConditionUnknownField))
	}
	if !unpicked {
		if seg := c.readOnlyOpSegment(problem == ConditionBadOperator); seg != nil {
			c.shell.AddChild(seg)
		}
		if seg := c.readOnlyValueSegment(problem == ConditionBadValue || problem == ConditionNotAnOption); seg != nil {
			c.shell.AddChild(seg)
		}
	}
	c.shell.Dashed = unpicked
	c.builtOptions = c.currentOptions()
	c.applyProblem(problem)
}

func (c *Condition) readOnlyText(id string, text string) *Label {
	lbl := NewLabel(id, text)
	lbl.SetSelectable(true)
	return lbl
}

func (c *Condition) readOnlyFieldSegment(invalid bool) core.Widget {
	if c.schema == nil {
		return c.readOnlyText(c.nextID("field"), c.node.Ref)
	}
	if c.node.Ref == "" {
		return c.readOnlyText(c.nextID("field"), conditionPlaceholderField)
	}
	lbl := c.readOnlyText(c.nextID("field"), fieldLabelForRef(c.schema, c.node.Ref))
	if invalid {
		lbl.TextColor = theme.TokenColor(theme.ColorError)
	}
	return lbl
}

func (c *Condition) readOnlyOpSegment(invalid bool) core.Widget {
	kind := c.kind()
	choices := conditionOpChoices(kind)
	for _, ch := range choices {
		if ch.op == c.node.Op {
			lbl := c.readOnlyText(c.nextID("op"), ch.label)
			if invalid {
				lbl.TextColor = theme.TokenColor(theme.ColorError)
			}
			return lbl
		}
	}
	if len(choices) == 1 && !invalid {
		return nil
	}
	lbl := c.readOnlyText(c.nextID("op"), predicate.OpLabel(c.node.Op))
	if invalid {
		lbl.TextColor = theme.TokenColor(theme.ColorError)
	}
	return lbl
}

func (c *Condition) readOnlyValueSegment(invalid bool) core.Widget {
	kind := c.kind()
	if conditionArity(kind, c.node.Op) == arityNone {
		return nil
	}
	text := c.readOnlyValueText()
	if text == "" {
		text = conditionPlaceholderValue
	}
	lbl := c.readOnlyText(c.nextID("value"), text)
	if invalid {
		lbl.TextColor = theme.TokenColor(theme.ColorError)
	}
	return lbl
}

// readOnlyValueText renders the stored value as the read sentence's static
// value: a ValRef (a field comparison, or an AsValue pick stored as a ref
// value) shows the referenced field's label, and a widget value source
// shows its label; otherwise the plain stored value.
func (c *Condition) readOnlyValueText() string {
	if c.node.ValRef != "" {
		if c.schema != nil {
			return fieldLabelForRef(c.schema, c.node.ValRef)
		}
		return c.node.ValRef
	}
	if ref, ok := predicate.ValueRef(c.node.Val); ok {
		if c.schema != nil {
			return fieldLabelForRef(c.schema, ref)
		}
		return ref
	}
	if w, fl, col, ok := valueRefOf(c.node.Val); ok {
		if i := indexValueSource(c.valSrcs, w, fl, col); i >= 0 {
			return valueRefLabel(c.valSrcs[i])
		}
	}
	text := conditionStr(c.node.Val)
	if len(conditionVals(c.node.Val)) > 1 {
		text = strings.Join(conditionVals(c.node.Val), ", ")
	}
	return text
}

func fieldLabelForRef(schema predicate.Schema, ref string) string {
	if f, ok := schema.Field(ref); ok {
		return fieldLabel(f)
	}
	return ref
}

// applyProblem pushes the style fields into the shell and paints its outline
// and caption for problem; the offending segment's own error state is set
// where the segment is built (or through valueErr for an in-place value edit).
func (c *Condition) applyProblem(problem ConditionProblem) {
	c.shell.HeightMult = c.HeightMult
	c.shell.PadMult = c.PadMult
	c.shell.Fill = c.effFill()
	c.shell.DividerColor = c.effDividerColor()
	c.shell.Borderless = false
	switch {
	case problem != ConditionOK:
		c.shell.BorderColor = theme.TokenColor(theme.ColorError)
	case strings.TrimSpace(c.node.Ref) == "":
		// The unpicked shell is a prompt, so it is always outlined, in the
		// stronger Outline tone rather than the resting divider tone.
		c.shell.BorderColor = c.BorderColor
		if c.shell.BorderColor.IsZero() {
			c.shell.BorderColor = theme.TokenColor(theme.ColorOutline)
		}
	default:
		c.shell.BorderColor = c.effBorderColor()
		c.shell.Borderless = conditionChrome(c.variant).border == "" && c.BorderColor.IsZero()
	}
	c.caption.SetText(problem.Message())
	c.caption.SetVisible(problem != ConditionOK)
	c.Repaint()
}

// soleField reports whether the field picker would offer one option that is
// already chosen — a dead control, so the segment is hidden. A stored ref the
// one-field schema doesn't know keeps its (invalid) segment.
func (c *Condition) soleField() bool {
	if c.schema == nil {
		return false
	}
	fs := c.schema.Fields()
	return len(fs) == 1 && fs[0].Ref == c.node.Ref
}

// restyle re-applies the style fields after a catalog Set.
func (c *Condition) restyle() { c.applyProblem(c.Problem()) }

// conditionLook is a variant's resting chrome as token bindings, so a theme
// edit cascades without the condition re-deriving anything. An empty border
// means the variant draws no outline.
type conditionLook struct {
	fill, border, divider theme.ColorToken
}

// conditionChrome derives the resting look for v. Outlined is the Anatomy
// board's chip: the most raised surface with a hairline outline. Filled
// follows a neutral filled chip: the tonal SurfaceHigh with no outline.
func conditionChrome(v ConditionVariant) conditionLook {
	if v == ConditionFilled {
		return conditionLook{fill: theme.ColorSurfaceHigh, divider: theme.ColorOutlineVariant}
	}
	return conditionLook{fill: theme.ColorSurfaceHighest, border: theme.ColorOutlineVariant, divider: theme.ColorOutlineVariant}
}

func (c *Condition) effFill() theme.ColorValue {
	if !c.Fill.IsZero() {
		return c.Fill
	}
	return theme.TokenColor(conditionChrome(c.variant).fill)
}

// effBorderColor reports the outline colour; for a variant that draws none it
// reports the divider tone, which is what an outline added on top would use.
func (c *Condition) effBorderColor() theme.ColorValue {
	if !c.BorderColor.IsZero() {
		return c.BorderColor
	}
	ch := conditionChrome(c.variant)
	if ch.border == "" {
		return theme.TokenColor(ch.divider)
	}
	return theme.TokenColor(ch.border)
}

func (c *Condition) effDividerColor() theme.ColorValue {
	if !c.DividerColor.IsZero() {
		return c.DividerColor
	}
	return theme.TokenColor(conditionChrome(c.variant).divider)
}

// valueEdited re-checks the model after an in-place value edit: no rebuild,
// just the error state of the value segment, outline and caption.
func (c *Condition) valueEdited() {
	if c.accessRead() {
		return
	}
	problem := c.Problem()
	if c.valueErr != nil {
		c.valueErr(problem == ConditionBadValue || problem == ConditionNotAnOption)
	}
	c.applyProblem(problem)
	c.fire()
}

// markError returns a setter that tints a segment's text with the Error
// token while it is the one at fault, and with rest otherwise (zero keeps the
// field's derived tone). The shell outline and caption carry the rest of the
// error state; a bare field's own error ring would draw a second frame inside
// the shell.
func markError(text *theme.ColorValue, rest theme.ColorValue, repaint func()) func(bool) {
	return func(bad bool) {
		if bad {
			*text = theme.TokenColor(theme.ColorError)
		} else {
			*text = rest
		}
		repaint()
	}
}

// glyph is the small leading icon of the field segment: the field's kind, or
// a warning when the ref is unknown.
func (c *Condition) glyph(name string, tone theme.ColorToken) *Label {
	lbl := NewLabel(c.nextID("glyph"), "")
	lbl.Inert = true // a press on the glyph is a press on the field
	lbl.IconName = name
	lbl.IconSize = theme.Active().Tokens.Space(c.GlyphMult)
	lbl.TextColor = theme.TokenColor(tone)
	return lbl
}

func bareCombo(id string, variant ComboVariant) *ComboBox {
	cb := NewComboBox(id, nil)
	cb.SetComboVariant(variant)
	// No Clearable override: the variant default stands (filtering variants
	// clearable, Select not). Callers opt out where there is nothing to
	// clear (an unpicked field).
	cb.MinWidth = 0
	cb.SetVariant(theme.TextInputBare)
	cb.Trigger().SetSize(theme.TextInputSizeSmall)
	return cb
}

func bareText(id string) *TextInput {
	ed := NewTextInput(id)
	ed.SetVariant(theme.TextInputBare)
	ed.SetSize(theme.TextInputSizeSmall)
	return ed
}

// ── Field ───────────────────────────────────────────────────────────────

func (c *Condition) fieldSegment(invalid bool) core.Widget {
	if c.schema == nil {
		if c.freeField == nil {
			c.freeField = bareText(c.ID() + "-field")
			c.freeField.SetPlaceholder(conditionPlaceholderField)
			c.freeField.SubscribeChanged(func(s string) {
				if c.syncing {
					return
				}
				if c.accessRead() {
					return // read access: input never touches the node
				}
				wasUnpicked := strings.TrimSpace(c.node.Ref) == ""
				c.node.Ref = s
				if wasUnpicked != (strings.TrimSpace(s) == "") {
					c.rebuild()
				}
				c.fire()
			})
		}
		c.syncing = true
		c.freeField.SetText(c.node.Ref)
		c.syncing = false
		return c.freeField
	}
	fields := c.schema.Fields()
	pairs := make([]ComboOption, len(fields))
	for i, f := range fields {
		pairs[i] = ComboOption{Value: f.Ref, Label: fieldLabel(f)}
	}
	cb := bareCombo(c.nextID("field"), ComboAutocomplete)
	cb.SetOptionPairs(pairs)
	cb.SetPlaceholder(conditionPlaceholderField)
	if c.SegmentRoles.Field != "" {
		cb.StyleRole = c.SegmentRoles.Field
	}
	if c.node.Ref != "" {
		cb.SetValue(c.node.Ref)
		// Clearing the field returns the condition to unpicked (Value ""); the
		// host decides what an emptied condition means — the property panel drops it.
	}
	// An unpicked field has nothing to clear (no dead ✕, no reserved slot);
	// a picked one clears back to unpicked.
	cb.Clearable = c.node.Ref != ""
	switch {
	case invalid:
		cb.Trigger().setStartAdornment(c.glyph(theme.IconWarning, theme.ColorError))
		markError(&cb.Trigger().TextColor, theme.ColorValue{}, cb.Repaint)(true)
	case c.node.Ref != "":
		cb.Trigger().setStartAdornment(c.glyph(predicate.KindIconName(c.kind()), theme.ColorOnSurfaceVariant))
	}
	cb.SubscribeChanged(func(ev ComboChangeEvent) {
		if ev.Value == c.node.Ref {
			return
		}
		c.pickField(ev.Value)
	})
	return cb
}

func fieldLabel(f predicate.Field) string {
	if f.Label != "" {
		return f.Label
	}
	return f.Ref
}

// pickField moves the leaf to ref, carrying the operator and value across
// when the new field's kind still accepts them.
func (c *Condition) pickField(ref string) {
	if c.accessRead() {
		return
	}
	c.node.Ref = ref
	kind := c.kind()
	if !conditionOpOffered(kind, c.node.Op) {
		c.node.Op = predicate.OpsFor(kind)[0]
	}
	if kind == predicate.KindFlag {
		if c.node.Op == predicate.OpEq || c.node.Op == predicate.OpNe {
			if _, ok := flagState(c.node); !ok {
				c.node.Op, c.node.Val = predicate.OpEq, conditionTrue
			}
		}
	} else if f, ok := c.field(); ok && conditionValueProblem(f, c.node) != ConditionOK {
		c.node.Val = nil
	}
	c.parked = nil
	c.parkedValRef = ""
	c.revalidateValRef()
	c.rebuild()
	c.fire()
}

// ── Operator ────────────────────────────────────────────────────────────

// conditionOpChoice is one operator-segment entry. val is the value the
// choice writes along with op — set only for a flag, whose value is part of
// the wording ("is on").
type conditionOpChoice struct {
	op    string
	val   any
	label string
}

func conditionOpChoices(kind predicate.Kind) []conditionOpChoice {
	if kind == predicate.KindFlag {
		return []conditionOpChoice{
			{op: predicate.OpEq, val: conditionTrue, label: "is on"},
			{op: predicate.OpNe, val: conditionTrue, label: "is off"},
		}
	}
	ops := predicate.OpsFor(kind)
	out := make([]conditionOpChoice, len(ops))
	for i, op := range ops {
		out[i] = conditionOpChoice{op: op, label: predicate.OpLabel(op)}
	}
	return out
}

// flagState reads a flag leaf as on/off: eq true and ne false are on, ne true
// and eq false are off. ok is false for anything else.
func flagState(n predicate.Node) (on, ok bool) {
	v := strings.ToLower(strings.TrimSpace(conditionStr(n.Val)))
	if v != "true" && v != "false" {
		return false, false
	}
	switch n.Op {
	case predicate.OpEq:
		return v == "true", true
	case predicate.OpNe:
		return v == "false", true
	}
	return false, false
}

func (c *Condition) currentOpChoice(choices []conditionOpChoice) int {
	if c.kind() == predicate.KindFlag {
		if on, ok := flagState(c.node); ok {
			if on {
				return 0
			}
			return 1
		}
	}
	for i, ch := range choices {
		if ch.op == c.node.Op && ch.val == nil {
			return i
		}
	}
	return -1
}

func (c *Condition) opSegment(invalid bool) core.Widget {
	choices := conditionOpChoices(c.kind())
	sel := c.currentOpChoice(choices)
	if sel < 0 {
		// A stored operator the kind doesn't offer stays visible (and
		// flagged) rather than being silently swapped for another.
		choices = append([]conditionOpChoice{{op: c.node.Op, val: c.node.Val, label: predicate.OpLabel(c.node.Op)}}, choices...)
		sel = 0
	}
	if len(choices) == 1 && !invalid {
		return nil
	}
	labels := make([]string, len(choices))
	for i, ch := range choices {
		labels[i] = ch.label
	}
	cb := bareCombo(c.nextID("op"), ComboSelect)
	cb.SetOptions(labels)
	cb.Selected = sel
	if c.SegmentRoles.Operator != "" {
		cb.StyleRole = c.SegmentRoles.Operator
	}
	// The operator is the sentence's connective, so it rests in the muted
	// tone and lets the field and value carry the reading.
	markError(&cb.Trigger().TextColor, theme.TokenColor(theme.ColorOnSurfaceVariant), cb.Repaint)(invalid)
	cb.SubscribeChanged(func(ev ComboChangeEvent) {
		if ev.Index < 0 || ev.Index >= len(choices) || ev.Index == sel {
			return
		}
		c.pickOp(choices[ev.Index])
	})
	return cb
}

// pickOp switches the operator, carrying the value across arities.
func (c *Condition) pickOp(ch conditionOpChoice) {
	if c.accessRead() {
		return
	}
	kind := c.kind()
	from, to := conditionArity(kind, c.node.Op), conditionArity(kind, ch.op)
	c.node.Op = ch.op
	switch {
	case ch.val != nil:
		c.node.Val = ch.val
		c.node.ValRef = ""
	case to == 0:
		if from != 0 {
			c.parked = c.node.Val
			c.parkedValRef = c.node.ValRef
		}
		c.node.Val = nil
		c.node.ValRef = ""
	case from == 0:
		c.node.Val = c.parked
		c.node.ValRef = c.parkedValRef
		c.parked = nil
		c.parkedValRef = ""
		c.node.Val = conditionCoerce(c.node.Val, to)
		if c.node.ValRef != "" && !c.valRefOffered(c.node.ValRef) {
			c.node.ValRef = ""
		}
	default:
		c.node.Val = conditionCoerce(c.node.Val, to)
		c.revalidateValRef()
	}
	c.rebuild()
	c.fire()
}

const (
	arityNone = iota
	arityOne
	arityMany
)

// conditionArity is how many values op takes for kind: none for presence
// checks and for every flag comparison (the value is in the wording).
func conditionArity(kind predicate.Kind, op string) int {
	switch op {
	case predicate.OpEmpty, predicate.OpNotEmpty:
		return arityNone
	case predicate.OpIn, predicate.OpNotIn:
		return arityMany
	}
	if kind == predicate.KindFlag && (op == predicate.OpEq || op == predicate.OpNe) {
		return arityNone
	}
	return arityOne
}

// conditionCoerce reshapes v for an operator of arity to: one value becomes a
// one-item list, a list keeps its first item.
func conditionCoerce(v any, to int) any {
	switch to {
	case arityMany:
		if v == nil {
			return nil
		}
		vals := conditionVals(v)
		if len(vals) == 0 {
			return nil
		}
		return vals
	case arityOne:
		if vals, ok := conditionList(v); ok {
			if len(vals) == 0 {
				return nil
			}
			return vals[0]
		}
		return v
	}
	return nil
}

func conditionList(v any) ([]string, bool) {
	switch t := v.(type) {
	case []string:
		return t, true
	case []any:
		out := make([]string, 0, len(t))
		for _, x := range t {
			out = append(out, conditionStr(x))
		}
		return out, true
	}
	return nil, false
}

func conditionIsComparator(op string) bool {
	for _, o := range predicate.CompareOps() {
		if o == op {
			return true
		}
	}
	return false
}

func conditionOpOffered(kind predicate.Kind, op string) bool {
	for _, o := range predicate.OpsFor(kind) {
		if o == op {
			return true
		}
	}
	return false
}

// ── Value ───────────────────────────────────────────────────────────────

func (c *Condition) valueSegment(invalid bool) core.Widget {
	kind := c.kind()
	f, _ := c.field()
	switch conditionArity(kind, c.node.Op) {
	case arityNone:
		return nil
	case arityMany:
		return c.setValue(f, kind, invalid)
	}
	switch {
	case kind == predicate.KindNumber && len(c.offeredFields()) == 0:
		return c.numberValue(invalid)
	case kind == predicate.KindDate && len(c.offeredFields()) == 0:
		return c.dateValue(invalid)
	case kind == predicate.KindNumber || kind == predicate.KindDate:
		return c.fieldValue(kind, invalid)
	case kind == predicate.KindChoice && (len(f.Options) > 0 || len(c.offeredValueSources()) > 0 || len(c.offeredAsValues()) > 0):
		return c.comboValue(f, ComboAutocomplete, invalid)
	case (len(f.Options) > 0 || len(c.offeredValueSources()) > 0 || len(c.offeredAsValues()) > 0 || len(c.offeredFields()) > 0) && c.node.Op != predicate.OpRegex:
		return c.comboValue(f, ComboFreeSolo, invalid)
	}
	return c.textValue(invalid)
}

// offeredFields reports the schema fields pickable as this leaf's value for a
// one-value operator: same kind as the row's field, excluding the row's own
// field. Empty with a nil schema or no other field of that kind.
func (c *Condition) offeredFields() []predicate.Field {
	kind := c.kind()
	if kind == predicate.KindFlag {
		return nil
	}
	if conditionArity(kind, c.node.Op) != arityOne {
		return nil
	}
	s := c.effSchema()
	if s == nil {
		return nil
	}
	var out []predicate.Field
	for _, f := range s.Fields() {
		if f.Kind != kind || f.Ref == c.node.Ref {
			continue
		}
		out = append(out, f)
	}
	return out
}

// ValueSource names one live widget output offered as a condition value.
// Column pins one field of a row output ("Tree1 selectedRow name"); empty
// means the output itself (a combo value, a row key). The stored leaf holds
// {"widget","field"} plus "column" when pinned; the picker shows Label,
// defaulting to "widget field column".
type ValueSource struct {
	Widget string
	Field  string
	Column string
	Label  string
}

// valueRefSentinel prefixes the combo values naming a ValueSource. NUL-led
// so typed text can never collide with one.
const valueRefSentinel = "\x00ref:"

func valueRefSentinelFor(i int) string { return valueRefSentinel + strconv.Itoa(i) }

// valueRefOf reads a stored value as a driven ref (the shape SetValueSources
// picks write). Anything else is a const.
func valueRefOf(v any) (widget, field, column string, ok bool) {
	m, isMap := v.(map[string]any)
	if !isMap {
		return "", "", "", false
	}
	widget, _ = m["widget"].(string)
	field, _ = m["field"].(string)
	if strings.TrimSpace(widget) == "" || strings.TrimSpace(field) == "" {
		return "", "", "", false
	}
	column, _ = m["column"].(string)
	return widget, field, column, true
}

func valueRefLabel(s ValueSource) string {
	if strings.TrimSpace(s.Label) != "" {
		return s.Label
	}
	out := s.Widget + " " + s.Field
	if strings.TrimSpace(s.Column) != "" {
		out += " " + strings.TrimSpace(s.Column)
	}
	return out
}

func optionPairs(f predicate.Field) []ComboOption {
	pairs := make([]ComboOption, len(f.Options))
	for i, o := range f.Options {
		label := o.Label
		if label == "" {
			label = o.Value
		}
		pairs[i] = ComboOption{Value: o.Value, Label: label, Icon: o.Icon, Tone: ParseTone(o.Tone), Chip: o.Chip}
	}
	return pairs
}

// offeredAsValues reports the schema fields pickable as this leaf's
// value: the same text/choice scalar rule offeredValueSources applies,
// plus AsValue, the same Kind, and not the picked field itself.
func (c *Condition) offeredAsValues() []predicate.Field {
	kind := c.kind()
	if kind != predicate.KindText && kind != predicate.KindChoice {
		return nil
	}
	switch c.node.Op {
	case predicate.OpIn, predicate.OpNotIn, predicate.OpRegex:
		return nil
	}
	s := c.effSchema()
	if s == nil {
		return nil
	}
	var out []predicate.Field
	for _, f := range s.Fields() {
		if !f.AsValue || f.Kind != kind || f.Ref == c.node.Ref {
			continue
		}
		out = append(out, f)
	}
	return out
}

// fieldValue is the Number/Date value segment when other fields of the
// same kind are offered: a free-solo combo — type a fixed value, or pick
// another field of the same kind. Picking a field stores ValRef and clears
// Val; typing or picking a fixed value clears ValRef.
func (c *Condition) fieldValue(kind predicate.Kind, invalid bool) core.Widget {
	_ = kind
	return c.fieldPickValue(invalid)
}

// fieldPickValue builds the free-solo combo offering same-kind fields as
// the value. Used for Number and Date when fields are offered.
func (c *Condition) fieldPickValue(invalid bool) core.Widget {
	fields := c.offeredFields()
	pairs := make([]ComboOption, len(fields))
	for i, f := range fields {
		pairs[i] = ComboOption{Value: fieldSentinelFor(i), Label: fieldLabel(f)}
	}
	cb := bareCombo(c.nextID("value"), ComboFreeSolo)
	cb.SetOptionPairs(pairs)
	cb.keepChipOrder()
	cb.SetPlaceholder(conditionPlaceholderValue)
	if c.SegmentRoles.Value != "" {
		cb.StyleRole = c.SegmentRoles.Value
	}
	if c.node.ValRef != "" {
		for i := range fields {
			if fields[i].Ref == c.node.ValRef {
				cb.SetValue(fieldSentinelFor(i))
				break
			}
		}
	} else if v := conditionStr(c.node.Val); v != "" {
		cb.SetValue(v)
	}
	c.valueErr = markError(&cb.Trigger().TextColor, theme.ColorValue{}, cb.Repaint)
	c.valueErr(invalid)
	cb.SubscribeChanged(func(ev ComboChangeEvent) {
		if c.accessRead() {
			return // read access: input never touches the node
		}
		if i, ok := parseFieldSentinel(ev.Value); ok && i >= 0 && i < len(fields) {
			c.node.ValRef = fields[i].Ref
			c.node.Val = nil
		} else {
			c.node.ValRef = ""
			if strings.TrimSpace(ev.Value) == "" {
				c.node.Val = nil
			} else {
				c.node.Val = ev.Value
			}
		}
		c.valueEdited()
	})
	return cb
}

const fieldSentinel = "\x00field:"

func fieldSentinelFor(i int) string { return fieldSentinel + strconv.Itoa(i) }

func parseFieldSentinel(v string) (int, bool) {
	rest, ok := strings.CutPrefix(v, fieldSentinel)
	if !ok {
		return 0, false
	}
	i, err := strconv.Atoi(rest)
	if err != nil {
		return 0, false
	}
	return i, true
}

const asValueSentinel = "\x00asvalue:"

func asValueSentinelFor(i int) string { return asValueSentinel + strconv.Itoa(i) }

func (c *Condition) comboValue(f predicate.Field, variant ComboVariant, invalid bool) core.Widget {
	cb := bareCombo(c.nextID("value"), variant)
	refs := c.offeredValueSources()
	asVals := c.offeredAsValues()
	fields := c.offeredFields()
	pairs := optionPairs(f)
	for i := range refs {
		pairs = append(pairs, ComboOption{Value: valueRefSentinelFor(i), Label: valueRefLabel(refs[i])})
	}
	for i := range asVals {
		label := asVals[i].Label
		if strings.TrimSpace(label) == "" {
			label = asVals[i].Ref
		}
		pairs = append(pairs, ComboOption{Value: asValueSentinelFor(i), Label: label})
	}
	for i := range fields {
		pairs = append(pairs, ComboOption{Value: fieldSentinelFor(i), Label: fieldLabel(fields[i])})
	}
	cb.SetOptionPairs(pairs)
	cb.keepChipOrder()
	cb.SetPlaceholder(conditionPlaceholderValue)
	if c.SegmentRoles.Value != "" {
		cb.StyleRole = c.SegmentRoles.Value
	}
	if c.node.ValRef != "" {
		for i := range fields {
			if fields[i].Ref == c.node.ValRef {
				cb.SetValue(fieldSentinelFor(i))
				break
			}
		}
	} else if ref, ok := predicate.ValueRef(c.node.Val); ok {
		for i := range asVals {
			if asVals[i].Ref == ref {
				cb.SetValue(asValueSentinelFor(i))
				break
			}
		}
	} else if w, fl, col, ok := valueRefOf(c.node.Val); ok {
		if i := indexValueSource(refs, w, fl, col); i >= 0 {
			cb.SetValue(valueRefSentinelFor(i))
		}
	} else if v := conditionStr(c.node.Val); v != "" {
		cb.SetValue(v)
	}
	c.valueErr = markError(&cb.Trigger().TextColor, theme.ColorValue{}, cb.Repaint)
	c.valueErr(invalid)
	cb.SubscribeChanged(func(ev ComboChangeEvent) {
		if c.accessRead() {
			return // read access: input never touches the node
		}
		if i, ok := parseFieldSentinel(ev.Value); ok && i >= 0 && i < len(fields) {
			c.node.ValRef = fields[i].Ref
			c.node.Val = nil
		} else if i, ok := parseAsValueSentinel(ev.Value); ok && i >= 0 && i < len(asVals) {
			c.node.ValRef = ""
			c.node.Val = predicate.RefValue(asVals[i].Ref)
		} else if i, ok := parseValueRefSentinel(ev.Value); ok && i >= 0 && i < len(refs) {
			c.node.ValRef = ""
			val := map[string]any{"widget": refs[i].Widget, "field": refs[i].Field}
			if strings.TrimSpace(refs[i].Column) != "" {
				val["column"] = refs[i].Column
			}
			c.node.Val = val
		} else {
			c.node.ValRef = ""
			c.node.Val = ev.Value
		}
		c.valueEdited()
	})
	return cb
}

func parseAsValueSentinel(v string) (int, bool) {
	rest, ok := strings.CutPrefix(v, asValueSentinel)
	if !ok {
		return 0, false
	}
	i, err := strconv.Atoi(rest)
	if err != nil {
		return 0, false
	}
	return i, true
}

// offeredValueSources reports the widget outputs pickable as this leaf's
// value: only while sources are attached, the kind is text-like, and the
// operator takes one scalar. Set operators keep their const member lists
// (a live scalar is not a set), and regex has no server form to lower to.
func (c *Condition) offeredValueSources() []ValueSource {
	if len(c.valSrcs) == 0 {
		return nil
	}
	kind := c.kind()
	if kind != predicate.KindText && kind != predicate.KindChoice {
		return nil
	}
	switch c.node.Op {
	case predicate.OpIn, predicate.OpNotIn, predicate.OpRegex:
		return nil
	}
	return c.valSrcs
}

// indexValueSource locates the source naming widget.field.column, or -1.
func indexValueSource(srcs []ValueSource, widget, field, column string) int {
	for i, s := range srcs {
		if s.Widget == widget && s.Field == field && s.Column == column {
			return i
		}
	}
	return -1
}

// parseValueRefSentinel reads a combo value back as a source index.
func parseValueRefSentinel(v string) (int, bool) {
	rest, ok := strings.CutPrefix(v, valueRefSentinel)
	if !ok {
		return 0, false
	}
	i, err := strconv.Atoi(rest)
	if err != nil {
		return 0, false
	}
	return i, true
}

func (c *Condition) setValue(f predicate.Field, kind predicate.Kind, invalid bool) core.Widget {
	// A Choice's Options are its whole domain; anything else accepts typed
	// members (as chips), with any Options offered as suggestions.
	variant := ComboFreeSolo
	if kind == predicate.KindChoice && len(f.Options) > 0 {
		variant = ComboAutocomplete
	}
	cb := bareCombo(c.nextID("value"), variant)
	cb.Multiple = true
	cb.SetOptionPairs(optionPairs(f))
	cb.keepChipOrder()
	vals := conditionVals(c.node.Val)
	cb.SetValues(vals)
	if c.SegmentRoles.Value != "" {
		cb.StyleRole = c.SegmentRoles.Value
	}
	// The prompt is for an empty list; beside chips it only clips.
	placeholder := func(n int) {
		if n == 0 {
			cb.SetPlaceholder("values")
		} else {
			cb.SetPlaceholder("")
		}
	}
	placeholder(len(vals))
	c.valueErr = markError(&cb.Trigger().TextColor, theme.ColorValue{}, cb.Repaint)
	c.valueErr(invalid)
	cb.SubscribeMultiChanged(func(vs []string) {
		if c.accessRead() {
			return // read access: input never touches the node
		}
		placeholder(len(vs))
		c.node.ValRef = ""
		if len(vs) == 0 {
			c.node.Val = nil
		} else {
			c.node.Val = append([]string(nil), vs...)
		}
		c.valueEdited()
	})
	return cb
}

// numberValue is a numeric TextInput rather than a NumberInput: a NumberInput
// always holds a number (it shows 0 when empty), so a new condition would read
// "> 0" while storing nothing, and a stored non-number would display as 0. The
// numeric Type still filters keystrokes to digits, '.', and '-'.
func (c *Condition) numberValue(invalid bool) core.Widget {
	ed := bareText(c.nextID("value"))
	ed.Type = theme.TextInputTypeNumber
	ed.SetPlaceholder(conditionPlaceholderValue)
	if c.SegmentRoles.Value != "" {
		ed.StyleRole = c.SegmentRoles.Value
	}
	raw := strings.TrimSpace(conditionStr(c.node.Val))
	ed.SetText(raw)
	c.valueErr = markError(&ed.TextColor, theme.ColorValue{}, ed.Repaint)
	c.valueErr(invalid)
	ed.SubscribeChanged(func(s string) {
		if c.accessRead() {
			return // read access: input never touches the node
		}
		if s = strings.TrimSpace(s); s == "" {
			c.node.Val = nil
		} else {
			c.node.Val = s
		}
		c.node.ValRef = ""
		c.valueEdited()
	})
	return ed
}

func (c *Condition) dateValue(invalid bool) core.Widget {
	iso := strings.TrimSpace(conditionStr(c.node.Val))
	commit := func(s string) {
		if c.accessRead() {
			return // read access: input never touches the node
		}
		if s == "" {
			c.node.Val = nil
		} else {
			c.node.Val = s
		}
		c.node.ValRef = ""
		c.valueEdited()
	}
	if conditionDateEditor != nil {
		// The registered editor owns its own error drawing; a later value
		// edit can only be valid (it emits ISO dates), so no valueErr hook.
		return conditionDateEditor(c.nextID("value"), iso, invalid, commit)
	}
	ed := bareText(c.nextID("value"))
	ed.SetPlaceholder(conditionDateLayout)
	ed.SetText(iso)
	c.valueErr = markError(&ed.TextColor, theme.ColorValue{}, ed.Repaint)
	c.valueErr(invalid)
	ed.SubscribeChanged(func(s string) { commit(strings.TrimSpace(s)) })
	return ed
}

func (c *Condition) textValue(invalid bool) core.Widget {
	ed := bareText(c.nextID("value"))
	ed.SetPlaceholder(conditionPlaceholderValue)
	ed.SetText(conditionStr(c.node.Val))
	c.valueErr = markError(&ed.TextColor, theme.ColorValue{}, ed.Repaint)
	c.valueErr(invalid)
	ed.SubscribeChanged(func(s string) {
		if c.accessRead() {
			return // read access: input never touches the node
		}
		c.node.Val = s
		c.node.ValRef = ""
		c.valueEdited()
	})
	return ed
}

// ── Validation ──────────────────────────────────────────────────────────

// conditionProblem checks n against schema left to right: field, operator,
// value. A nil schema accepts any ref, so only the value can be wrong.
func conditionProblem(schema predicate.Schema, n predicate.Node) ConditionProblem {
	ref := strings.TrimSpace(n.Ref)
	if ref == "" {
		return ConditionOK
	}
	if schema == nil {
		// Nothing is known about the field, so any comparison is fair; only
		// a value that can't mean anything (a broken pattern) is wrong.
		if !conditionIsComparator(n.Op) {
			return ConditionBadOperator
		}
		if n.ValRef != "" {
			return ConditionUnknownField
		}
		return conditionValueProblem(predicate.Field{Ref: n.Ref, Kind: predicate.KindText}, n)
	}
	f, ok := schema.Field(n.Ref)
	if !ok {
		return ConditionUnknownField
	}
	if !conditionOpOffered(f.Kind, n.Op) {
		return ConditionBadOperator
	}
	if n.ValRef != "" {
		if conditionArity(f.Kind, n.Op) != arityOne || !conditionValRefOffered(f, n.ValRef, schema) {
			return ConditionUnknownField
		}
		if n.Val != nil {
			return ConditionBadValue
		}
		return ConditionOK
	}
	if ref, ok := predicate.ValueRef(n.Val); ok {
		if !conditionOpOffered(f.Kind, n.Op) {
			return ConditionBadOperator
		}
		if _, ok := schema.Field(ref); !ok {
			return ConditionBadValue
		}
		return ConditionOK
	}
	return conditionValueProblem(f, n)
}

// conditionValRefOffered reports whether ref may stand as the value of a
// leaf on f: a schema field of the same kind, other than f itself.
func conditionValRefOffered(f predicate.Field, ref string, schema predicate.Schema) bool {
	if ref == "" || ref == f.Ref {
		return false
	}
	other, ok := schema.Field(ref)
	return ok && other.Kind == f.Kind
}

// conditionValueProblem reports whether n's value fits field f. An absent
// value is unfilled, not invalid — Complete reports that.
func conditionValueProblem(f predicate.Field, n predicate.Node) ConditionProblem {
	// A driven value is the host's to resolve: the editor cannot judge it,
	// so it never faults the leaf. Existence is checked where the binding
	// is emitted, not where it is authored.
	if _, _, _, ok := valueRefOf(n.Val); ok {
		return ConditionOK
	}
	if _, ok := predicate.ValueRef(n.Val); ok {
		return ConditionOK
	}
	switch conditionArity(f.Kind, n.Op) {
	case arityNone:
		if f.Kind == predicate.KindFlag && n.Op != predicate.OpEmpty && n.Op != predicate.OpNotEmpty {
			if _, ok := flagState(n); !ok {
				return ConditionBadValue
			}
		}
		return ConditionOK
	case arityMany:
		for _, v := range conditionVals(n.Val) {
			if p := conditionScalarProblem(f, n.Op, v); p != ConditionOK {
				return p
			}
		}
		return ConditionOK
	}
	if _, isList := conditionList(n.Val); isList {
		return ConditionBadValue
	}
	return conditionScalarProblem(f, n.Op, conditionStr(n.Val))
}

func conditionScalarProblem(f predicate.Field, op, v string) ConditionProblem {
	v = strings.TrimSpace(v)
	if v == "" {
		return ConditionOK
	}
	switch f.Kind {
	case predicate.KindNumber:
		if _, ok := parseConditionNum(v); !ok {
			return ConditionBadValue
		}
	case predicate.KindDate:
		if _, err := time.Parse(conditionDateLayout, v); err != nil {
			if _, err := time.Parse(time.RFC3339, v); err != nil {
				return ConditionBadValue
			}
		}
	case predicate.KindChoice:
		if len(f.Options) > 0 && !hasOption(f.Options, v) {
			return ConditionNotAnOption
		}
	default:
		if op == predicate.OpRegex {
			if _, err := regexp.Compile(v); err != nil {
				return ConditionBadValue
			}
		}
	}
	return ConditionOK
}

func hasOption(opts []predicate.Option, v string) bool {
	for _, o := range opts {
		if o.Value == v {
			return true
		}
	}
	return false
}

// ── Value helpers ───────────────────────────────────────────────────────

// conditionCopy copies a leaf deeply enough that the caller can't reach the
// edited value list through it.
func conditionCopy(n predicate.Node) predicate.Node {
	out := n
	out.Args, out.Arg = nil, nil
	switch vs := n.Val.(type) {
	case []string:
		out.Val = append([]string(nil), vs...)
	case []any:
		out.Val = append([]any(nil), vs...)
	}
	return out
}

func conditionStr(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	default:
		return fmt.Sprint(v)
	}
}

// conditionVals reads a stored value as a member list; a lone scalar is a
// one-member list and an empty string none.
func conditionVals(v any) []string {
	switch t := v.(type) {
	case nil:
		return nil
	case []string:
		return append([]string(nil), t...)
	case []any:
		out := make([]string, len(t))
		for i, x := range t {
			out[i] = conditionStr(x)
		}
		return out
	case string:
		if t == "" {
			return nil
		}
		return []string{t}
	default:
		return []string{conditionStr(v)}
	}
}

func parseConditionNum(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	f, err := strconv.ParseFloat(s, 64)
	return f, err == nil
}
