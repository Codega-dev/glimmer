package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
)

// registerDrawerVariants registers Drawer's built-in variants. Called from
// the Drawer init in drawer_catalog.go, right after the base registers —
// base and variants in one init, so registration never depends on
// file-name order.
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
