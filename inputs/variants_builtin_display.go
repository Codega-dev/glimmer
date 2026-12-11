package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
)

// registerDisplayBuiltinVariants lifts the display widgets' typed Variant enums (Badge,
// Avatar, Skeleton, Separator) into named catalog built-ins, so their
// shapes join the unified variant picker and Variants tab like every other
// widget's — the "one concept: the variant" convergence. The enum stays the
// drawing mechanism: each built-in's FieldOverride sets the widget's registered
// "Variant" FieldSpec, which catalog.ApplyVariant applies at selection time.
//
// Runs from this file's init(), after the per-widget <name>_catalog.go files
// have registered these bases (alphabetical init order). Separator's enum
// type is DividerVariant (const DividerFullWidth, …); the built-in names are
// the const's CamelCase suffix so a legacy source converges onto them.
func init() { registerDisplayBuiltinVariants() }

func registerDisplayBuiltinVariants() {
	catalog.RegisterEnumVariants("Badge", "Variant", []catalog.EnumVariant{})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Badge",
		Name:            "Dot",
		Summary:         "Small filled circle, no text.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: BadgeDot}},
		InspectorFields: []string{"Fill"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Badge",
		Name:            "Count",
		Summary:         "Pill with the count.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: BadgeCount}},
		InspectorFields: []string{"Fill", "TextColor"},
	})

	catalog.RegisterEnumVariants("Avatar", "Variant", []catalog.EnumVariant{
		{Name: "Circular", Value: AvatarCircular, Summary: "Circular frame."},
		{Name: "Rounded", Value: AvatarRounded, Summary: "Rounded-square frame."},
		{Name: "Square", Value: AvatarSquare, Summary: "Square frame."},
	})

	catalog.RegisterEnumVariants("Skeleton", "Variant", []catalog.EnumVariant{
		{Name: "Text", Value: SkeletonText, Summary: "Single-line text placeholder."},
		{Name: "Rectangular", Value: SkeletonRectangular, Summary: "Rectangular block."},
		{Name: "Rounded", Value: SkeletonRounded, Summary: "Rounded rectangle."},
		{Name: "Circular", Value: SkeletonCircular, Summary: "Circle (e.g. avatar)."},
	})

	catalog.RegisterEnumVariants("Separator", "Variant", []catalog.EnumVariant{
		{Name: "FullWidth", Value: DividerFullWidth, Summary: "Rule spans the full width."},
		{Name: "Middle", Value: DividerMiddle, Summary: "Inset from both ends."},
		{Name: "Inset", Value: DividerInset, Summary: "Inset from the leading edge."},
	})

	// Simple is Label's one built-in variant, and it is deliberately style-neutral.
	// Label has no styling-variant axis: its typography role is a Typography
	// PROPERTY, not a variant (see the Label catalog entry's Variant→Typography
	// rename), so a variant here must NOT hint at a text role the way "Paragraph"
	// or any Typography name would — the same reason Button has no "Save"/"Accept"
	// variant. Simple names the plain-text label whose one effect is behavioral:
	// Wrap flows the text to multiple lines instead of clipping a single line. The
	// text scale stays whatever the Typography property (inherited by default)
	// selects, so the variant and that dropdown are orthogonal — the variant owns
	// wrap behavior, the property owns the role.
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Label",
		Name:    "Simple",
		Summary: "Plain text label that flows to multiple lines (inherits the ambient text scale).",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "Wrap", Value: true},
		},
	})
}
