// Package catalog declares glimmer's framework-neutral widget descriptors:
// per-widget host-editable field metadata and factories for
// runtime construction. Widget packages register their entries from init();
// downstream tooling reads the registry to drive host palettes and field
// editors without binding to any specific consumer.
//
// The catalog avoids runtime reflect: each FieldSpec carries Get / Set closures
// supplied at registration time, and construction goes through a typed New
// closure. This keeps the package usable under TinyGo / wasm where reflection is
// stripped.
//
// **invariant:** every registered Widget has a non-empty Name and a non-nil
// New. Names share a single namespace; collisions panic at
// Register time.
// **invariant:** every registered Variant has a Base that names a registered
// widget; its FieldOverrides and InspectorFields name only FieldSpecs the base
// declares; its DescendantRules carry a non-empty Role and Base plus at least
// one override; and its Name never collides with a built-in style variant of the
// base's theme kind. Violations panic at RegisterVariant time. Variants live in
// a registry separate from Widgets and never appear in All(), so they do not
// affect the catalog snapshot.
// **invariant:** every ChildKind names a Base-unique slot with at least one
// spec, and no kind spec shadows one of its owner's field names. Violations
// panic at Register time.
package catalog
