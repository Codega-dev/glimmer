package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:            "Drawer",
		Summary:         "Slide-in side panel. MUI Drawer.",
		Category:        "containers",
		Constructor:     "NewDrawer",
		Qualifier:       "inputs",
		AcceptsChildren: true,
		New:             func(id string) core.Widget { return NewDrawer(id) },
		Example: func(w core.Widget) {
			d := w.(*Drawer)
			if len(d.Children()) > 0 {
				return
			}
			nav := NewContainer(d.ID() + "-nav")
			nav.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(2)))
			for _, label := range []string{"Home", "Search", "Settings"} {
				nav.AddChild(NewButton(d.ID()+"-"+label, label))
			}
			d.AddChild(nav)
		},
		Features: []catalog.FieldSpec{
			{Name: "Anchor", Label: "Anchor", Type: catalog.FieldEnum, Default: DrawerLeft,
				Options: drawerAnchorOptions,
				Get:     func(w core.Widget) any { return w.(*Drawer).Anchor },
				Set:     func(w core.Widget, v any) { w.(*Drawer).Anchor = v.(DrawerAnchor) }},
			{Name: "Variant", Label: "Variant", Type: catalog.FieldEnum, Default: DrawerTemporary,
				Options: drawerVariantOptions,
				Get:     func(w core.Widget) any { return w.(*Drawer).Variant() },
				Set:     func(w core.Widget, v any) { w.(*Drawer).SetVariant(v.(DrawerVariant)) }},
			{Name: "Open", Label: "Open", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*Drawer).Open },
				Set: func(w core.Widget, v any) { w.(*Drawer).Open = v.(bool) }},
			{Name: "ShowHandle", Label: "Show handle", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*Drawer).ShowHandle },
				Set: func(w core.Widget, v any) { w.(*Drawer).ShowHandle = v.(bool) }},
		},
		Style: []catalog.FieldSpec{
			{Name: "Size", Label: "Size", Type: catalog.FieldInt, Default: 240,
				Get: func(w core.Widget) any { return w.(*Drawer).Size },
				Set: func(w core.Widget, v any) { w.(*Drawer).Size = v.(int) }},
			{Name: "Fill", Label: "Fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Drawer).effFill() },
				Set: func(w core.Widget, v any) { d := w.(*Drawer); d.Fill = v.(theme.ColorValue); d.Repaint() }},
			{Name: "BorderColor", Label: "Edge color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Drawer).effBorderColor() },
				Set: func(w core.Widget, v any) { d := w.(*Drawer); d.BorderColor = v.(theme.ColorValue); d.Repaint() }},
		},
	})
	registerDrawerVariants()
}

// registerDrawerVariants registers Drawer's built-in variants. Called from the
// init above, right after the base registers — base and variants in
// one init, so registration never depends on file-name order.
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
