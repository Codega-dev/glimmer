package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/theme"
)

// registerContainerBuiltinVariants registers Container's built-in variants as
// first-class catalog.Variant data, so the host's property panel picker and
// Variants tab enumerate them alongside project variants. Container carries a
// typed Variant enum that selects its derived appearance (fill / border /
// elevation / padding); each built-in is lifted into a named catalog built-in
// whose FieldOverride sets the "Variant" FieldSpec, applied via ApplyVariant. The
// style half is gone — Container styles through per-widget ColorValue/DimValue
// fields now, so these are pure enum variants (like TabView / Drawer).
//
// Runs from this file's init(), after the per-widget <name>_catalog.go files
// have registered Container, TabView, Drawer, Stepper, and Accordion
// (alphabetical init order).
func init() { registerContainerBuiltinVariants() }

// registerStepperVariants names the Stepper's shapes, mirroring the demos MUI's
// Stepper page is built around (https://mui.com/material-ui/react-stepper/):
// Horizontal, Vertical, Alternative label, Non-linear. Each is field-driven —
// the Stepper draws from Orientation / AlternativeLabel / NonLinear — so the
// variant is those fields fixed to a named combination, with no style half.
//
// The InspectorFields allow-list is the point of naming them rather than leaving
// three loose checkboxes. It hides what the variant already decides, and on
// Vertical it also hides AlternativeLabel: that flag is documented Horizontal-only
// and is ignored when the rail runs down the side, so surfacing it would be a
func registerStepperVariants() {
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Stepper",
		Name:    "Horizontal",
		Summary: "Left-to-right rail of numbered nodes, labels beside the icons (MUI's default stepper).",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "Orientation", Value: StepperHorizontal},
			{Field: "AlternativeLabel", Value: false},
		},
		InspectorFields: []string{"NonLinear", "CompletedThrough"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Stepper",
		Name:    "Vertical",
		Summary: "Top-to-bottom rail down the left edge; content fills the right pane (TabView vertical split).",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "Orientation", Value: StepperVertical},
		},
		// AlternativeLabel is horizontal-only, so it is left out deliberately.
		InspectorFields: []string{"NonLinear", "RailWidth", "CompletedThrough"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Stepper",
		Name:    "AlternativeLabel",
		Summary: "Horizontal rail with each label centred beneath its icon (MUI alternativeLabel).",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "Orientation", Value: StepperHorizontal},
			{Field: "AlternativeLabel", Value: true},
		},
		InspectorFields: []string{"NonLinear", "CompletedThrough"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Stepper",
		Name:    "NonLinear",
		Summary: "Every step reachable in any order (MUI nonLinear) — orientation stays free.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "NonLinear", Value: true},
		},
		InspectorFields: []string{"Orientation", "AlternativeLabel", "CompletedThrough"},
	})
}

// registerAccordionVariants names the Accordion's outer chrome as built-ins:
// Rounded (soft corners, the default), Square (flush edges for stacked
// sections sharing borders, mirroring MUI's `square` prop) and Bare (no
// chrome: the inline disclosure chats use for reasoning). Each fixes the
// Variant enum and leaves the rest — title, icon, expansion, gutters, and the
// Fill / TextColor / BorderColor / BorderWidth style slots — to the instance,
// so the host's Fields/Features/Style come from the variant's allow-list
// instead of the unfiltered base set. The legacy Square bool is deliberately
// unlisted: the variant decides the chrome, so surfacing both would offer two
// controls for one shape.
func registerAccordionVariants() {
	accordionInspector := []string{"Title", "IconName", "IconPosition", "Expanded",
		"Fill", "TextColor", "BorderColor", "BorderWidth"}
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Accordion",
		Name:            "Rounded",
		Summary:         "Soft-cornered section (default).",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: AccordionRounded}},
		InspectorFields: accordionInspector,
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Accordion",
		Name:            "Square",
		Summary:         "Flush square edges for stacked sections sharing borders.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: AccordionSquare}},
		InspectorFields: append([]string{}, accordionInspector...),
	})
	// Bare decides the chrome away entirely (no fill, outline or divider),
	// so its inspector leaves out Fill and the two border slots and keeps
	// only the title tone.
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Accordion",
		Name:            "Bare",
		Summary:         "No outline or fill: a one-line, unpadded header with the chevron beside the title, and a flush body (chat Thinking).",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: AccordionBare}},
		InspectorFields: []string{"Title", "IconName", "IconPosition", "Expanded", "TextColor"},
	})
}

// registerCardVariants names the Card's shapes as enum pairs: Elevated (Material 3
// default: filled tone plus a shadow), Filled (flat, no shadow), Outlined
// (hairline, no shadow). Each fixes the CardVariant enum and leaves Headline,
// Supporting and the actions row to the instance.
func registerCardVariants() {
	catalog.RegisterEnumVariants("Card", "CardVariant", []catalog.EnumVariant{
		{Name: "Elevated", Value: CardElevated, Summary: "M3 default: filled tone plus a shadow."},
		{Name: "Filled", Value: CardFilled, Summary: "Flat filled surface, no shadow."},
		{Name: "Outlined", Value: CardOutlined, Summary: "Flat surface with a hairline, no shadow."},
	})
}

func registerContainerBuiltinVariants() {
	registerStepperVariants()
	registerAccordionVariants()
	registerCardVariants()
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Container",
		Name:            "Filled",
		Summary:         "Surface card; Elevation drives fill tone and shadow (flat at 0).",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: theme.ContainerFilled}},
		InspectorFields: []string{"Elevation", "Fill", "FillGradient", "Frost"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Container",
		Name:            "Outlined",
		Summary:         "Flat surface with a hairline outline, no elevation.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: theme.ContainerOutlined}},
		InspectorFields: []string{"BorderWidth", "BorderColor", "Fill", "FillGradient", "Elevation"},
	})
	// Plain carries no property panel fields, so it stays an enum-pair variant (the
	// chrome-free host needs nothing to configure).
	catalog.RegisterEnumVariants("Container", "Variant", []catalog.EnumVariant{
		{Name: "Plain", Value: theme.ContainerPlain, Summary: "Chrome-free layout host (no fill / border / padding)."},
	})

	registerDrawerVariants()
	registerTabViewBuiltinVariants()
}

// registerDrawerVariants names the Drawer's open/close behaviours as full
// built-ins, so the behaviour is picked by variant rather than a property panel
// enum and each surfaces only what it honours: Permanent is always shown,
// so it leaves Open out.
func registerDrawerVariants() {
	shown := []string{"Anchor", "Open", "ShowHandle", "Size", "Fill", "BorderColor"}
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Drawer",
		Name:            "Temporary",
		Summary:         "Overlays content; closes on outside-click.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: DrawerTemporary}},
		InspectorFields: append([]string(nil), shown...),
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Drawer",
		Name:            "Persistent",
		Summary:         "Pushes content; manual open/close.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: DrawerPersistent}},
		InspectorFields: append([]string(nil), shown...),
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Drawer",
		Name:            "Permanent",
		Summary:         "Always visible (sidebar pattern).",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: DrawerPermanent}},
		InspectorFields: []string{"Anchor", "ShowHandle", "Size", "Fill", "BorderColor"},
	})
}

// tabViewInspectorBase is the field allow-list every TabView variant
// surfaces: the strip's content fields plus the opted-in style slots.
// Vertical/IconOnly/NavRail/RailWidth are vertical-mode concerns but stay
// listed — they are the gateway to the rail shape, not dead weight.
// Centered is standard-only (ignored outside that branch) and joins the
// list on the Standard variant alone.
var tabViewInspectorBase = []string{
	"Vertical", "IconOnly", "NavRail", "RailWidth",
	"StripHeight", "Emphasis", "Closable", "ShowAddButton",
	"StripColor", "IndicatorColor", "SeparatorColor", "Fill", "BorderColor", "BorderWidth",
}

// registerTabViewBuiltinVariants names the TabView's strip shapes as full
// built-ins (not bare enum pairs) so each carries the property panel allow-list.
// Standard alone adds Centered — it is ignored outside the standard
// branch, where surfacing it would be a dead control. Overflow needs no
// variant: every shape pans with chevrons whenever its headers exceed the
// grant, so there is no Scrollable card.
func registerTabViewBuiltinVariants() {
	standard := append(append([]string{}, tabViewInspectorBase[:5]...),
		append([]string{"Centered"}, tabViewInspectorBase[5:]...)...)
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "TabView",
		Name:            "Standard",
		Summary:         "Tabs sized to their natural label width (default).",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: TabVariantStandard}},
		InspectorFields: standard,
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "TabView",
		Name:            "FullWidth",
		Summary:         "Each tab claims an equal share of the strip width while the labels fit; longer strips pan.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: TabVariantFullWidth}},
		InspectorFields: append([]string{}, tabViewInspectorBase...),
	})
	// Stepper is the Stepper.Vertical shape as a TabView: rail down the left
	// edge with host-drawn state dots + connectors, content filling the right
	// pane, linear gating off by default (NonLinear false). The variant fixes
	// what it decides (Vertical, Stepper, NonLinear) and leaves the rail and
	// content chrome to the instance; IconOnly / NavRail / Emphasis / Centered
	// / Variant are hidden because the stepper rail ignores them.
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "TabView",
		Name:    "Stepper",
		Summary: "Step rail with state dots + connectors; content fills the right pane (linear).",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "Vertical", Value: true},
			{Field: "Stepper", Value: true},
			{Field: "NonLinear", Value: false},
		},
		InspectorFields: []string{
			"NonLinear", "RailWidth",
			"StripHeight", "Closable", "ShowAddButton",
			"StripColor", "Fill", "BorderColor", "BorderWidth",
		},
	})
}
