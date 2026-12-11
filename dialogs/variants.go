package dialogs

import "github.com/ricochet2200/glimmer/catalog"

// Dialog ships one variant per DialogVariant: Basic (the centred, scrimmed
// modal), FullScreen, AnchorTop and AnchorBottom. Each pins Variant because
// the presentation is the shape; the names after Basic follow the enum
// constants so a source that set the enum directly converges onto them.
//
// The anchored variants stay registered (not only Basic and FullScreen) so a
// host who picks a variant can still reach an edge-anchored dialog:
// Variant is pinned, so it is absent from every property panel list.
//
// Registered from this file so the base in catalog_register.go is Get-able
// first (init() runs in file-name order).
func init() {
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Dialog",
		Name:    "Basic",
		Summary: "Centred modal on a scrim, capped by MaxWidthVariant (the resting look).",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "Variant", Value: DialogCentered},
		},
		InspectorFields: []string{"Title", "Fill", "BackdropColor", "MaxWidthVariant", "FullWidth", "Scrollable", "DismissOnBackdropClick"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Dialog",
		Name:    "FullScreen",
		Summary: "Covers the viewport with square corners and no scrim; for a task that needs the whole window.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "Variant", Value: DialogFullScreen},
		},
		InspectorFields: []string{"Title", "Fill", "Scrollable"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Dialog",
		Name:    "AnchorTop",
		Summary: "Snaps to the top edge at full width, like a banner.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "Variant", Value: DialogAnchorTop},
		},
		InspectorFields: []string{"Title", "Fill", "BackdropColor", "Scrollable", "DismissOnBackdropClick"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Dialog",
		Name:    "AnchorBottom",
		Summary: "Snaps to the bottom edge at full width, like a bottom sheet.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "Variant", Value: DialogAnchorBottom},
		},
		InspectorFields: []string{"Title", "Fill", "BackdropColor", "Scrollable", "DismissOnBackdropClick"},
	})
}
