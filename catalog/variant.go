package catalog

import (
	"fmt"
	"slices"
	"sort"
	"sync"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

// A Variant is a unified, additive descriptor of a named configuration of a
// base widget. It composes three independent sections, each of which may be
// empty, plus an optional conditional-formatting section:
//
//   - STRUCTURAL half (FieldOverrides) — field values applied to a fresh
//     instance through the base widget's registered FieldSpec.Set closures.
//     A field is overridable only if it is a registered FieldSpec (this package
//     is reflection-free; there is no other write path). Style is expressed here
//     too: a widget's colour/dimension style fields (theme.ColorValue /
//     theme.DimValue) are ordinary FieldSpecs, so a variant restyles purely by
//     overriding them — there is no separate style half.
//   - DESCENDANT half (Descendants) — style for the widget's children, for
//     consumers whose children are built in code rather than declared in a
//     designed file. Each rule names a child role the consumer tags and a
//     child base whose FieldSpecs apply the overrides. Applied by ApplyVariant
//     through the consumer's DescendantStyler hook; consumers that rebuild
//     children (RuleEditor.refresh) re-apply the retained rules on rebuild.
//   - INSPECTOR half (InspectorFields) — the subset of the base's field names a
//     host should surface for instances using this variant.
//   - CHILD RULES (ChildRules) — declarative per-child conditional formatting,
//     applied by consumers that support it (Tree.ApplyVariantRules), never by
//     this package: applying needs the consumer type.
//
// Variant coexists with the typed Variant enums and the in-widget SetVariant
// logic; it removes neither. A widget's typed SetVariant may carry richer
// structural reshaping (e.g. Tree reconfiguring its columns); catalog.Variant
// is the declarative form — a named modifier attached to a base widget and
// applied through FieldSpec.Set.
//
// All fields are exported data — a Variant round-trips through a consumer's
// persistence layer (e.g. the host's Document) as a plain value.
type Variant struct {
	// Base is the catalog Widget.Name this variant configures. It is resolved
	// through Get and normalised to Name at registration.
	Base string

	// Name is the variant's identifier, unique per Base. It is the string a
	// widget's VariantName field is set to, and the key InspectorFields /
	// LookupVariant are queried by.
	Name string

	// Summary is an optional one-line description for host surfaces.
	Summary string

	// FieldOverrides are applied in order by ApplyVariant; a later entry wins
	// over an earlier one that targets the same field. Overrides pin
	// features and style only — naming a data (Fields) property is refused
	// at registration, since per-row content is owned by bindings, never
	// by a look.
	FieldOverrides []FieldOverride

	// InspectorFields, when non-empty, is the allow-list of FieldSpec.Name the
	// property panel shows for instances using this variant. Empty means "no
	// per-variant filter — show the base's full Fields set".
	InspectorFields []string

	// Descendants styles the widget's children by role. Each rule matches
	// descendants whose StyleRole equals Role (exact, case-sensitive) and
	// applies Overrides through the named child Base's FieldSpecs — the
	// same write path as FieldOverrides, one level down. Rules apply in
	// order; a later rule wins over an earlier one targeting the same
	// child field. A role that matches nothing is skipped silently (roles
	// are consumer-conditional: a "message" rule matches nothing where
	// denial messages are not a concept). Role strings are consumer-scoped
	// ("rule-field", not "field") so two consumers never collide.
	Descendants []DescendantRule

	// ChildRules is the optional conditional-formatting section: declarative
	// per-child looks evaluated in order with first match winning. Untagged
	// rules auto-apply on consumers that support them (Tree.ApplyVariantRules
	// — catalog itself never applies them: applying needs the consumer type,
	// which would import-cycle back here); tagged rules are palette entries
	// the host reads by tag. Empty means no declarative formatting — hooks
	// alone decide, as before.
	//
	// Deprecated: prefer FieldConditionals per field. Decoded by legacy
	// readers into state-leaf predicates.
	ChildRules []CondRule

	// FieldConditionals holds per-field ordered condition → value lists.
	// First match wins; the base FieldOverrides value is otherwise (pinned
	// last, undeletable). Cell fields evaluate at paint per cell; widget
	// fields evaluate once on change via FieldSpec.Set.
	FieldConditionals map[string][]Conditional

	// BuiltIn marks a canonical theme built-in variant registered as data via
	// RegisterBuiltinVariant. Its style is resolved by name at draw time
	// (the widget derives it from tokens) rather than through a custom theme
	// registration. It is a read-only display hint: it never gates editability
	// (a consumer decides that from its own ownership model) and is never
	// persisted (a project file holds only the consumer's own variants).
	BuiltIn bool

	// Owner names the file owner that ships this variant: the library,
	// plugin, or project whose .glimmer.go (or registration file) declares
	// it — e.g. "glimmer", "mci", or "project:<dir>". Empty means
	// unowned legacy (pre-owner registrations and glimmer built-ins share
	// this zero value; glimmer-owned file-level variants should set it
	// explicitly). An Owner mismatch between a variant and its base's
	// defining owner is what makes the variant an extension of a foreign
	// base rather than a same-file look. Owner travels with the Variant
	// value so persistence round-trips it, and per-owner lifecycle
	// (UnregisterOwner) removes exactly one owner's set without touching
	// the rest.
	Owner string
}

// FieldOverride is one field-name → value patch a variant applies to a fresh
// instance. Value's dynamic Go type must match the target FieldSpec.Default's
// dynamic type — ApplyVariant routes Value straight into FieldSpec.Set with no
// conversion, the same contract FieldSpec.Set already carries.
type FieldOverride struct {
	Field string // FieldSpec.Name on the base widget, matched case-sensitively
	Value any    // same dynamic type as the target field's Default
}

// DescendantRule is one role → field-patch list styling a consumer's
// children. The consumer tags each generated child with a StyleRole
// (core.BaseWidget.StyleRole); the rule's Base names the catalog widget
// whose FieldSpecs apply, so validation and application both run through
// registered specs — never reflection, never concrete-type switches.
// Registration checks shape (non-empty Role/Base, non-empty Overrides);
// full resolution runs in CI over the settled registry
// (ResolveDescendantRule) and at every ApplyVariant. Unmatched roles
// skip silently at apply time.
type DescendantRule struct {
	// Role matches a descendant's StyleRole exactly (case-sensitive).
	Role string
	// Base is the catalog Widget.Name whose FieldSpecs apply the
	// Overrides to each matching descendant.
	Base string
	// Overrides are applied in order through Base's FieldSpecs; a later
	// entry wins over an earlier one targeting the same field. Same
	// contract as Variant.FieldOverrides: values pin features and style,
	// never data.
	Overrides []FieldOverride
}

// CondRule is one declarative conditional-format rule on a Variant's
// optional ChildRules section: when the predicate matches a child's value,
// the child wears the style. It is the data form of what per-cell code
// hooks (Tree CellStyleFor) do imperatively — same idea (a field compared
// against a value), one-third the consumers of the shared predicate
// vocabulary.
//
// The operator is the canonical FilterOp word (inputs.FilterOp.String:
// "equals", "not_equals", "contains", "starts_with", "greater_than",
// "less_than", "is_one_of", "is_not_one_of"); inputs.ParseFilterOp reads
// it back. Operands follow the funnel's contract: set operators read
// Values, every other operator reads Value; an empty operand is not a
// rule. Fills stay token-bound (theme.ColorValue, never literals) with an
// optional Opacity wash factor so band fills keep cascading with theme
// edits — Opacity 0 means as-is.
//
// Tag makes the rule a palette entry instead of an auto-evaluated rule:
// tagged rules are skipped by automatic application and read by host code
// that decides matches dynamically (control-driven thresholds, baked cell
// text) — the Strata band washes ("under"/"over") are the exemplar. An
// untagged rule with an empty operand is dropped, never painted
// half-built. Order is significant: first match wins.
//
// States lists child-state requirements evaluated alongside the predicate —
// every listed state must hold for the rule to match. This is how selected
// / hovered / disabled looks become data instead of hook branches.
type CondRule struct {
	// Column is the body-column index the rule reads, resolved against the
	// consumer's column slice like filters (instance-dependent, so
	// registration cannot bounds-check it).
	Column int
	// Ref names the field or column the rule reads, travelling with the
	// rule across boundaries (query pushdown, future). Consumers that
	// already know their column ignore it.
	Ref string
	// Op is the canonical comparison word (see above).
	Op string
	// Value is the single operand; Values the set operand for is_one_of /
	// is_not_one_of.
	Value  string
	Values []string
	// Fill / Border are the token-bound chrome a matching cell wears.
	Fill   theme.ColorValue
	Border theme.ColorValue
	// Opacity is an optional wash factor over Fill (band fills); 0 = as-is.
	Opacity float64
	// NoBorder skips the cell's border ring while leaving the fill.
	NoBorder bool
	// States lists child-state requirements ("selected", "hovered",
	// "disabled"): every listed state must hold for the rule to match,
	// ANDed with the predicate. At conversion they fold into state.*
	// leaves of the predicate tree. Empty means no state requirement,
	// so a states-only rule (no text predicate) matches
	// whenever its states hold. Only states a consumer can observe apply —
	// Tree resolves per-cell selected/hovered/disabled at paint; pressed
	// (transient gesture) and focused (cell-less) are not words. Unknown
	// words drop the rule at conversion, reported like an unknown
	// operator. Tagged palette entries ignore States (hosts decide).
	States []string
	// Tag marks a palette entry (see above); empty means auto-evaluated.
	Tag string
}

// Conditional is one condition → value row on a field. When holds
// canonical predicate text (never empty); Value is the field value in
// its own encoding. Ordered; first match wins; otherwise lives in
// FieldOverrides.
type Conditional struct {
	When  string
	Value string
}

// ── Variant registry ─────────────────────────────────────────────────────────
//
// Separate from the widget registry (entries): variants never appear in All()
// and so never touch the catalog snapshot's {Name, Category, Summary} mirror.
// Keyed by base Name → variant Name; each value carries its file
// Owner, and per-owner lifecycle (UnregisterOwner / OwnerVariants) scopes
// clears and persistence to one owner's set.

var (
	variantMu  sync.RWMutex
	variantReg = map[string]map[string]Variant{}
)

// RegisterVariant records v in this package's variant registry (its structural +
// property panel halves). There is no separate style half — style is expressed as
// FieldOverrides on the widget's own colour/dimension style fields.
//
// Intended for a base widget's own package init() (after its Register) or for
// main(); registering from a third package's init() risks racing the base's
// registration, since Go only orders init() by import dependency.
//
// Panics on a mistake an author should catch at startup: empty Base or Name, an
// unknown Base, or a FieldOverride / InspectorField the base does not declare as
// a FieldSpec. A duplicate (Base, Name) replaces the prior entry —
// last-writer-wins.
func RegisterVariant(v Variant) {
	base := validateVariant("RegisterVariant", v)
	storeVariant(base.Name, v)
}

// RegisterBuiltinVariant records a canonical theme built-in as first-class
// Variant data, so built-in and custom variants form one list per base. Unlike
// RegisterVariant it does NOT check the built-in-name collision (the Name IS a
// built-in name), and it carries no style of its own: a built-in's style is
// what the widget derives for that variant from live tokens.
// It marks the stored Variant BuiltIn. It still validates Base/Name/overrides
// against the base's FieldSpecs, so a malformed built-in fails loudly at startup.
// Intended for a base widget's package init (via registerBuiltinVariants).
func RegisterBuiltinVariant(v Variant) {
	base := validateVariant("RegisterBuiltinVariant", v)
	v.BuiltIn = true
	storeVariant(base.Name, v)
}

// RegisterVariantAlias registers alias as a built-in variant of base whose
// definition starts as a copy of target's — the "kept for old documents"
// case, where a shipped name is retired in favour of another but a saved
// document or property panel selection naming the old one must keep resolving.
// Each patch runs on the clone in order, which is how an alias differs from
// a plain copy: a patch can rename Summary, narrow InspectorFields, or widen
// FieldOverrides to pin a field the target leaves open (an "alias with
// overrides"). Panics if target is not already registered on base —
// register the target first, typically earlier in the same init.
func RegisterVariantAlias(base, alias, target string, patch ...func(*Variant)) {
	v, ok := LookupVariant(base, target)
	if !ok {
		panic(fmt.Sprintf("catalog.RegisterVariantAlias %q/%q: target %q not registered", base, alias, target))
	}
	v = cloneVariant(v)
	v.Name = alias
	for _, p := range patch {
		p(&v)
	}
	bw := validateVariant("RegisterVariantAlias", v)
	v.BuiltIn = true
	storeVariant(bw.Name, v)
}

// EnumVariant is one entry for RegisterEnumVariants: a variant Name (the enum
// const's CamelCase suffix — ChipFilled → "Filled", RadioRing → "Ring") paired
// with the typed enum Value the variant's FieldOverride sets, plus an optional
// Summary.
type EnumVariant struct {
	Name    string
	Value   any
	Summary string
}

// RegisterEnumVariants lifts a widget's typed Variant enum into named catalog
// built-in variants: for each pair it registers a structural BuiltIn whose sole
// FieldOverride sets base's `field` FieldSpec (normally "Variant") to the pair's
// typed enum Value. ApplyVariant then routes the selection through
// FieldSpec.Set → the widget's SetVariant, so the enum stays the mechanism while
// the catalog carries the named face the property panel picker and Variants tab show.
//
// Naming the variant as the enum const's suffix lets a legacy source that set
// the enum directly converge onto the variant name (see the consumer's
// enum→variant convergence). Call it from the base widget's package init,
// after the Register of that same base in the same init: base and variants are
// registered together, so the order never depends on file-name order.
func RegisterEnumVariants(base, field string, pairs []EnumVariant) {
	for _, p := range pairs {
		RegisterBuiltinVariant(Variant{
			Base:           base,
			Name:           p.Name,
			Summary:        p.Summary,
			FieldOverrides: []FieldOverride{{Field: field, Value: p.Value}},
		})
	}
}

// validateVariant checks the invariants shared by RegisterVariant and
// RegisterBuiltinVariant, returning the resolved (canonical) base Widget.
// Panics on any violation an author should catch at startup: empty Base /
// Name, unknown Base, an override or property panel entry naming no declared
// field — or an override targeting a DATA field. Data is per-instance and
// per-row (bindings own it); a variant that pins it would bake one row's
// content into every instance wearing the look. Pin features or style.
func validateVariant(fn string, v Variant) Widget {
	if v.Base == "" {
		panic(fmt.Sprintf("catalog.%s: empty Base", fn))
	}
	if v.Name == "" {
		panic(fmt.Sprintf("catalog.%s %q: empty Name", fn, v.Base))
	}
	base, ok := Get(v.Base)
	if !ok {
		panic(fmt.Sprintf("catalog.%s %q/%q: base not registered", fn, v.Base, v.Name))
	}
	names := fieldNameSet(base)
	for _, ov := range v.FieldOverrides {
		if _, ok := names[ov.Field]; !ok {
			panic(fmt.Sprintf("catalog.%s %q/%q: base has no field %q", fn, base.Name, v.Name, ov.Field))
		}
		if base.IsDataField(ov.Field) {
			panic(fmt.Sprintf("catalog.%s %q/%q: field %q is data (Fields) — variants pin features and style, never data", fn, base.Name, v.Name, ov.Field))
		}
	}
	for _, f := range v.InspectorFields {
		if _, ok := names[f]; !ok {
			panic(fmt.Sprintf("catalog.%s %q/%q: inspector field %q not on base", fn, base.Name, v.Name, f))
		}
	}
	for _, d := range v.Descendants {
		// Shape only: child bases register across many packages (and
		// files), so init order cannot guarantee resolvability here —
		// a ruleeditor variant would panic on a textinput base that
		// simply registers later. Full resolution (base registered,
		// fields declared, non-data) runs in CI over the settled
		// registry (TestRegisteredDescendantRulesResolve) and again
		// at every ApplyVariant, whose error degrades gracefully.
		if d.Role == "" {
			panic(fmt.Sprintf("catalog.%s %q/%q: descendant rule with empty Role", fn, base.Name, v.Name))
		}
		if d.Base == "" {
			panic(fmt.Sprintf("catalog.%s %q/%q: descendant rule %q with empty Base", fn, base.Name, v.Name, d.Role))
		}
		if len(d.Overrides) == 0 {
			panic(fmt.Sprintf("catalog.%s %q/%q: descendant rule %q carries no overrides", fn, base.Name, v.Name, d.Role))
		}
		for _, ov := range d.Overrides {
			if ov.Field == "" {
				panic(fmt.Sprintf("catalog.%s %q/%q: descendant rule %q names an empty field", fn, base.Name, v.Name, d.Role))
			}
		}
	}
	return base
}

// ResolveDescendantRule checks one rule against the settled registry:
// the child Base registered (or a declared virtual child kind), every
// override naming one of its non-data fields. Registration cannot run
// this (init order); CI does, over every registered variant, and
// ApplyVariant re-checks at every application.
func ResolveDescendantRule(base, variant string, d DescendantRule) error {
	if _, kind, ok := childKindOf(d.Base); ok {
		byName := make(map[string]FieldSpec, len(kind.Specs))
		for _, f := range kind.Specs {
			byName[f.Name] = f
		}
		for _, ov := range d.Overrides {
			if _, ok := byName[ov.Field]; !ok {
				return fmt.Errorf("catalog: %q/%q descendant rule %q: %q has no field %q", base, variant, d.Role, d.Base, ov.Field)
			}
		}
		return nil
	}
	child, ok := Get(d.Base)
	if !ok {
		return fmt.Errorf("catalog: %q/%q descendant rule %q names unregistered base %q", base, variant, d.Role, d.Base)
	}
	cnames := fieldNameSet(child)
	for _, ov := range d.Overrides {
		if _, ok := cnames[ov.Field]; !ok {
			return fmt.Errorf("catalog: %q/%q descendant rule %q: %q has no field %q", base, variant, d.Role, d.Base, ov.Field)
		}
		if child.IsDataField(ov.Field) {
			return fmt.Errorf("catalog: %q/%q descendant rule %q: field %q is data — variants pin features and style, never data", base, variant, d.Role, ov.Field)
		}
	}
	return nil
}

// storeVariant records v under the base name (last-writer-wins).
func storeVariant(canonicalBase string, v Variant) {
	stored := v
	stored.Base = canonicalBase
	variantMu.Lock()
	defer variantMu.Unlock()
	m := variantReg[canonicalBase]
	if m == nil {
		m = map[string]Variant{}
		variantReg[canonicalBase] = m
	}
	m[v.Name] = stored
}

// TryRegisterBuiltinVariant is RegisterBuiltinVariant for editors: it recovers
// the panic that RegisterBuiltinVariant raises on an invalid definition and
// returns it as an error instead. A dev-mode editor that re-registers a built-in
// variant in place (keeping its BuiltIn flag) uses this so a malformed edit
// surfaces as an error rather than crashing the host.
func TryRegisterBuiltinVariant(v Variant) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	RegisterBuiltinVariant(v)
	return nil
}

// TryRegisterVariant is RegisterVariant for loaders: it recovers the panic that
// RegisterVariant raises on an invalid definition and returns it as an error
// instead. Use it when registering variants read from persisted project data,
// where a stale or malformed entry must not crash the load. Authoring code
// should call RegisterVariant so mistakes surface loudly at startup.
func TryRegisterVariant(v Variant) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	RegisterVariant(v)
	return nil
}

// RegisterOwnedVariant records v as shipped by owner (a library, plugin, or
// project file, e.g. "mci" or "project:<dir>"): the file-level variant model,
// where every variant lives in the .glimmer.go (or registration file) that
// declares it. An Owner mismatch with the base's defining owner is what makes
// the variant an extension of a foreign base. Same validation and
// last-writer-wins semantics as RegisterVariant; v.Owner must be non-empty.
func RegisterOwnedVariant(owner string, v Variant) {
	if owner == "" {
		panic("catalog.RegisterOwnedVariant: empty owner")
	}
	v.Owner = owner
	base := validateVariant("RegisterOwnedVariant", v)
	storeVariant(base.Name, v)
}

// TryRegisterOwnedVariant is RegisterOwnedVariant for loaders: it recovers the
// panic into an error instead. Use it when registering file-level variant
// blocks parsed (not executed) from .glimmer.go sources — served plugin panel
// bytes, project files — where a stale entry must degrade, not crash.
func TryRegisterOwnedVariant(owner string, v Variant) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	RegisterOwnedVariant(owner, v)
	return nil
}

// UnregisterOwner removes every variant shipped by owner, leaving all other
// owners' sets untouched. A plugin unload or file close calls this with its
// owner tag; a project switch calls it with the previous project's tag.
func UnregisterOwner(owner string) {
	if owner == "" {
		return
	}
	variantMu.Lock()
	defer variantMu.Unlock()
	for base, m := range variantReg {
		for name, v := range m {
			if v.Owner == owner {
				delete(m, name)
			}
		}
		if len(m) == 0 {
			delete(variantReg, base)
		}
	}
}

// OwnerVariants returns every registered variant shipped by owner, sorted by
// (Base, Name). It is the authoritative set a single owner persists — a
// project file holds only its own owner's variants, never another owner's.
// Each element is a deep copy: no slice or map in a result shares storage with
// the registry.
func OwnerVariants(owner string) []Variant {
	variantMu.RLock()
	defer variantMu.RUnlock()
	var out []Variant
	for _, m := range variantReg {
		for _, v := range m {
			if v.Owner == owner {
				out = append(out, cloneVariant(v))
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Base != out[j].Base {
			return out[i].Base < out[j].Base
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// ApplyVariant configures an already-constructed widget w for the named variant
// of base widget `base`. It does not construct w — pass the output of the
// widget's New. Additive: it never calls the widget's typed SetVariant, only
// the registry-declared halves.
//
// Each FieldOverride is applied through the base's FieldSpec.Set. A field the
// base no longer declares is collected into the returned error rather than
// panicking, so a stored design that references a since-removed field or variant
// degrades gracefully.
//
// ApplyVariant does not revert fields a previously-applied different variant
// set; a consumer switching variants on a live instance should reset the base's
// FieldSpec defaults first.
func ApplyVariant(w core.Widget, base, name string) error {
	bw, ok := Get(base)
	if !ok {
		return fmt.Errorf("catalog.ApplyVariant: base %q not registered", base)
	}

	variantMu.RLock()
	v, ok := variantReg[bw.Name][name]
	variantMu.RUnlock()
	if !ok {
		return fmt.Errorf("catalog.ApplyVariant: no variant %q on %q", name, bw.Name)
	}

	byName := make(map[string]FieldSpec, len(bw.Fields)+len(bw.Features)+len(bw.Style))
	for _, f := range bw.AllFields() {
		byName[f.Name] = f
	}

	var failed []string
	for _, ov := range v.FieldOverrides {
		fs, ok := byName[ov.Field]
		if !ok {
			failed = append(failed, ov.Field)
			continue
		}
		// setField recovers a type-assertion panic from FieldSpec.Set: a stale or
		// malformed persisted override (e.g. an int stored for a float64 field)
		// must degrade to a skipped field, not crash the host or a built app.
		if err := setField(fs, w, ov.Value); err != nil {
			failed = append(failed, ov.Field)
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("catalog.ApplyVariant %q/%q: could not apply field(s) %v", bw.Name, name, failed)
	}
	// Descendant rules apply now, through the walk, and travel onward
	// through the consumer hook: the immediate walk styles static
	// designed children, while a rebuilding consumer (RuleEditor rows)
	// retains the rules via SetDescendantRules and re-applies on every
	// rebuild — the walk alone cannot stick past the next one. Applying
	// twice is idempotent (same values through the same setters).
	if len(v.Descendants) > 0 {
		if err := ApplyDescendantStyles(w, v.Descendants); err != nil {
			return fmt.Errorf("catalog.ApplyVariant %q/%q: %w", bw.Name, name, err)
		}
		if ds, ok := w.(DescendantStyler); ok {
			ds.SetDescendantRules(v.Descendants)
		}
	}
	// Per-row fields' conditions travel to a widget that evaluates rows
	// itself. Every PerRow field is set — an empty list included — so moving
	// to a variant without conditions clears the previous variant's. A
	// variant's widget-level conditions are not applied here: they read page
	// context (other widgets, a bound record) that a variant cannot know.
	if host, ok := w.(RowConditionalHost); ok {
		for _, f := range bw.AllFields() {
			if f.PerRow {
				host.SetRowConditionals(f.Name, v.FieldConditionals[f.Name])
			}
		}
	}
	return nil
}

// DescendantStyler is the opt-in hook through which ApplyVariant delivers
// a variant's Descendants section. A consumer whose children are built in
// code (RuleEditor rows) implements it: it retains the rules and applies
// them to current children, then re-applies on every rebuild — variant
// application alone cannot stick, because the next rebuild replaces the
// styled children with fresh ones. Consumers with static designed children
// don't need it (their tree survives application).
//
// Consumers whose children materialise lazily (behind a Tree CellFor, a
// popup, a tab page) must apply at BUILD time — inside the cell/child
// factory, as RuleEditor.ruleCellFor does — not in a post-refresh walk,
// which runs before the children exist and styles nothing. The retained
// rules make this cheap: the factory already has them.
//
// **invariant:** after SetDescendantRules returns, current children
// matching a rule wear that rule's overrides (later rules winning).
type DescendantStyler interface {
	SetDescendantRules([]DescendantRule)
}

// ApplyDescendantStyles walks root's descendants (not root itself) and
// applies rules in order: every descendant whose StyleRole equals a
// rule's Role wears that rule's Overrides through the rule Base's
// FieldSpecs. Later rules win over earlier ones on the same child
// field. Roles matching nothing are skipped silently; a rule whose
// Overrides fit no matching child field is collected into the returned
// error (registration validation makes that unreachable for registered
// variants — this path guards hand-built rule lists).
func ApplyDescendantStyles(root core.Widget, rules []DescendantRule) error {
	var failed []string
	var walk func(w core.Widget)
	walk = func(w core.Widget) {
		for _, ch := range w.Children() {
			applyToChild(ch, rules, &failed)
			walk(ch)
		}
	}
	walk(root)
	if len(failed) > 0 {
		return fmt.Errorf("catalog.ApplyDescendantStyles: could not apply field(s) %v", failed)
	}
	return nil
}

// VirtualChildSpecs resolves a virtual child-kind Base (e.g. "TreeCell")
// to its owning parent base and specs. Virtual kinds declare no schema of
// their own: enum metadata, field pickers, and value editors all resolve
// through the parent. Consumers mapping a kind to themselves (TreeCell →
// the Tree) share this path with the tooling.
//
// VirtualChildSpecs is goroutine-safe. The returned specs are a deep copy: no
// slice or map in them shares storage with the registry.
func VirtualChildSpecs(kind string) (parent string, specs []FieldSpec, ok bool) {
	w, kk, ok := childKindOf(kind)
	if !ok {
		return "", nil, false
	}
	return w.Name, cloneFieldSpecs(kk.Specs), true
}

// childKindOf resolves a virtual child-kind Base to its owning widget
// and kind descriptor. Kind names share the global Base namespace (see
// Register), so at most one owner exists; the registry indexes them at
// Register time. Internal callers must treat the returned slices as
// read-only; exported readers clone them.
func childKindOf(kind string) (parent Widget, k ChildKind, ok bool) {
	mu.RLock()
	defer mu.RUnlock()
	owner, found := kindOwners[kind]
	if !found {
		return Widget{}, ChildKind{}, false
	}
	w, found := entries[owner]
	if !found {
		return Widget{}, ChildKind{}, false
	}
	for _, kk := range w.ChildKinds {
		if kk.Name == kind {
			return w, kk, true
		}
	}
	return Widget{}, ChildKind{}, false
}

// ChildKindSpecs returns the FieldSpecs for a virtual child kind of the
// named parent widget (e.g. parent "Tree", kind "TreeCell"). Consumers
// mapping a kind to themselves (TreeCell → the Tree) resolve the specs
// here and apply them to the owning instance.
//
// ChildKindSpecs is goroutine-safe. The returned specs are a deep copy: no
// slice or map in them shares storage with the registry.
func ChildKindSpecs(parent, kind string) ([]FieldSpec, bool) {
	mu.RLock()
	defer mu.RUnlock()
	w, ok := entries[parent]
	if !ok {
		return nil, false
	}
	for _, kk := range w.ChildKinds {
		if kk.Name == kind {
			return cloneFieldSpecs(kk.Specs), true
		}
	}
	return nil, false
}

// ApplyFields runs overrides through specs against target, collecting
// failures into the returned error (same graceful contract as
// ApplyVariant). It is the shared path for the descendant walk and for
// consumers applying virtual-kind rules to themselves.
func ApplyFields(target core.Widget, specs []FieldSpec, overrides []FieldOverride) error {
	byName := make(map[string]FieldSpec, len(specs))
	for _, f := range specs {
		byName[f.Name] = f
	}
	var failed []string
	for _, ov := range overrides {
		fs, ok := byName[ov.Field]
		if !ok {
			failed = append(failed, ov.Field)
			continue
		}
		if err := setField(fs, target, ov.Value); err != nil {
			failed = append(failed, ov.Field)
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("catalog.ApplyFields: could not apply field(s) %v", failed)
	}
	return nil
}

func applyToChild(ch core.Widget, rules []DescendantRule, failed *[]string) {
	role := ch.Base().StyleRole
	if role == "" {
		return
	}
	for _, r := range rules {
		if r.Role != role {
			continue
		}
		cb, ok := Get(r.Base)
		if !ok {
			// Virtual child kinds (TreeCell) have no instances to
			// match: the owning consumer maps them to itself in its
			// DescendantStyler hook. Skipping here is correct, not
			// lossy — an actually-unknown Base still errors below.
			if _, _, kok := childKindOf(r.Base); kok {
				continue
			}
			*failed = append(*failed, r.Base+"/*")
			continue
		}
		if err := ApplyFields(ch, cb.AllFields(), r.Overrides); err != nil {
			*failed = append(*failed, r.Base+" ("+err.Error()+")")
		}
	}
}

// setField calls fs.Set(w, val), recovering a type-mismatch panic into an error
// so one bad persisted override can't crash the caller.
func setField(fs FieldSpec, w core.Widget, val any) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	fs.Set(w, val)
	return nil
}

// UnregisterVariant removes the variant (base, name) from the catalog registry.
// No-op if absent. Used by an editor deleting a project variant so it stops
// resolving immediately, without waiting for a reload.
func UnregisterVariant(base, name string) {
	bw, ok := Get(base)
	if !ok {
		return
	}
	variantMu.Lock()
	if m := variantReg[bw.Name]; m != nil {
		delete(m, name)
	}
	variantMu.Unlock()
}

// Variants returns the variant names registered for base, sorted.
// An unknown base yields nil.
func Variants(base string) []string {
	bw, ok := Get(base)
	if !ok {
		return nil
	}
	variantMu.RLock()
	defer variantMu.RUnlock()
	m := variantReg[bw.Name]
	out := make([]string, 0, len(m))
	for n := range m {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// cloneVariant copies the slices and map a Variant carries — including the
// slices nested in its rules — so a caller that edits a returned value cannot
// write through to the registry.
func cloneVariant(v Variant) Variant {
	v.FieldOverrides = slices.Clone(v.FieldOverrides)
	v.InspectorFields = slices.Clone(v.InspectorFields)
	if v.Descendants != nil {
		ds := make([]DescendantRule, len(v.Descendants))
		for i, d := range v.Descendants {
			d.Overrides = slices.Clone(d.Overrides)
			ds[i] = d
		}
		v.Descendants = ds
	}
	if v.ChildRules != nil {
		rs := make([]CondRule, len(v.ChildRules))
		for i, r := range v.ChildRules {
			r.Values = slices.Clone(r.Values)
			rs[i] = r
		}
		v.ChildRules = rs
	}
	if v.FieldConditionals != nil {
		m := make(map[string][]Conditional, len(v.FieldConditionals))
		for k, c := range v.FieldConditionals {
			m[k] = slices.Clone(c)
		}
		v.FieldConditionals = m
	}
	return v
}

// AllVariants returns a copy of every registered variant (built-in and
// custom) across all bases, sorted by (Base, Name). Conformance tests walk it.
func AllVariants() []Variant {
	variantMu.RLock()
	defer variantMu.RUnlock()
	var out []Variant
	for _, m := range variantReg {
		for _, v := range m {
			out = append(out, cloneVariant(v))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Base != out[j].Base {
			return out[i].Base < out[j].Base
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// VariantsFor returns a copy of every variant registered for base, sorted by
// Name; unlike Variants it carries the full descriptors, not just names. An
// unknown base yields nil.
func VariantsFor(base string) []Variant {
	bw, ok := Get(base)
	if !ok {
		return nil
	}
	variantMu.RLock()
	defer variantMu.RUnlock()
	m := variantReg[bw.Name]
	out := make([]Variant, 0, len(m))
	for _, v := range m {
		out = append(out, cloneVariant(v))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// VariantInfo pairs a variant name with its built-in flag and file owner, for
// a host list that labels shipped built-ins distinctly from project- and
// plugin-owned variants.
type VariantInfo struct {
	Name    string
	BuiltIn bool
	// Owner is the variant's file owner ("mci", "project:<dir>", ...; empty
	// for unowned legacy and glimmer built-ins). Designers group and badge
	// by this, and lifecycle ops clear by it.
	Owner string
}

// VariantsInfo returns Variants(base) enriched with each variant's BuiltIn flag
// and Owner, in the same (name-sorted) order. BuiltIn is a display hint only —
// editability is the consumer's ownership model, not this flag.
func VariantsInfo(base string) []VariantInfo {
	bw, ok := Get(base)
	if !ok {
		return nil
	}
	variantMu.RLock()
	defer variantMu.RUnlock()
	m := variantReg[bw.Name]
	out := make([]VariantInfo, 0, len(m))
	for _, v := range m {
		out = append(out, VariantInfo{Name: v.Name, BuiltIn: v.BuiltIn, Owner: v.Owner})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// CustomVariants returns every registered non-built-in (project) variant across
// all bases, sorted by (Base, Name). It is the authoritative set a consumer
// persists — a project's own variants, excluding the shipped built-ins. Because
// all authoring mutations go through this registry, it stays consistent across
// a consumer's multiple views of the same project. Each element is a deep copy:
// no slice or map in a result shares storage with the registry.
func CustomVariants() []Variant {
	variantMu.RLock()
	defer variantMu.RUnlock()
	var out []Variant
	for _, m := range variantReg {
		for _, v := range m {
			if !v.BuiltIn {
				out = append(out, cloneVariant(v))
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Base != out[j].Base {
			return out[i].Base < out[j].Base
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// LookupVariant returns the stored Variant for (base, name). ok=false when the
// base or the variant is unknown.
//
// LookupVariant is goroutine-safe and returns a deep copy: no slice or map in
// the result shares storage with the registry.
func LookupVariant(base, name string) (Variant, bool) {
	bw, ok := Get(base)
	if !ok {
		return Variant{}, false
	}
	variantMu.RLock()
	defer variantMu.RUnlock()
	v, ok := variantReg[bw.Name][name]
	if !ok {
		return Variant{}, false
	}
	return cloneVariant(v), true
}

// InspectorFields returns the per-variant field allow-list for (base, name).
// ok=false when the variant is unknown. A known variant with no allow-list
// returns (nil, true), meaning "show the base's full Fields set". The returned
// slice is a fresh copy that shares no storage with the registry.
func InspectorFields(base, name string) ([]string, bool) {
	v, ok := LookupVariant(base, name)
	if !ok {
		return nil, false
	}
	return v.InspectorFields, true
}

// fieldNameSet returns the set of FieldSpec.Name declared on w, across
// Fields, Features, and Style.
func fieldNameSet(w Widget) map[string]struct{} {
	out := make(map[string]struct{}, len(w.Fields)+len(w.Features)+len(w.Style))
	for _, f := range w.AllFields() {
		out[f.Name] = struct{}{}
	}
	return out
}

// resetVariants clears the variant registry. Test-only, mirroring reset().
func resetVariants() {
	variantMu.Lock()
	defer variantMu.Unlock()
	variantReg = map[string]map[string]Variant{}
}
