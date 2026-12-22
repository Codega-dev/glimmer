package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "Avatar",
		Summary:     "Initials/icon portrait in a circular or rounded frame. MUI Avatar.",
		Category:    "display",
		Constructor: "NewAvatar",
		Qualifier:   "inputs",
		New:         func(id string) core.Widget { return NewAvatar(id, "A") },
		// A record field (e.g. a person's initials/name) drives the label.
		Inputs: []catalog.BindInput{{
			Field: "label", Type: "string", Setter: "SetLabel", Property: "Label",
		}},
		Methods: []catalog.MethodEntry{
			{Name: "SetLabel", ParamTypes: []string{"string"}, Doc: "Sets the initials/text shown in the avatar."},
		},
		Fields: []catalog.FieldSpec{
			{Name: "Label", Label: "Label", Type: catalog.FieldString, Default: "A",
				Get: func(w core.Widget) any { return w.(*Avatar).Label },
				Set: func(w core.Widget, v any) { w.(*Avatar).Label = v.(string) }},
			{Name: "Icon", Label: "Icon", Type: catalog.FieldIcon, Default: "",
				Get: func(w core.Widget) any { return w.(*Avatar).Icon },
				Set: func(w core.Widget, v any) { w.(*Avatar).Icon = v.(string) }},
		},
		Features: []catalog.FieldSpec{
			{Name: "Variant", Label: "Variant", Type: catalog.FieldEnum, Default: AvatarCircular,
				Options: avatarVariantOptions,
				Get:     func(w core.Widget) any { return w.(*Avatar).Variant },
				Set:     func(w core.Widget, v any) { w.(*Avatar).Variant = v.(AvatarVariant) }},
			{Name: "AutoColorOff", Label: "Disable hash-bg", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*Avatar).AutoColorOff },
				Set: func(w core.Widget, v any) { w.(*Avatar).AutoColorOff = v.(bool) }},
		},
		Style: []catalog.FieldSpec{
			{Name: "Size", Label: "Size", Type: catalog.FieldInt, Default: 40,
				Get: func(w core.Widget) any { return w.(*Avatar).Size },
				Set: func(w core.Widget, v any) { w.(*Avatar).SetSize(v.(int)) }},
			{Name: "Fill", Label: "Fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Avatar).effFill() },
				Set: func(w core.Widget, v any) { a := w.(*Avatar); a.Fill = v.(theme.ColorValue); a.RepaintSelf() }},
			{Name: "TextColor", Label: "Text color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Avatar).effTextColor() },
				Set: func(w core.Widget, v any) { a := w.(*Avatar); a.TextColor = v.(theme.ColorValue); a.RepaintSelf() }},
			{Name: "Ring", Label: "Ring", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Avatar).effRing() },
				Set: func(w core.Widget, v any) { a := w.(*Avatar); a.Ring = v.(theme.ColorValue); a.RepaintSelf() }},
			{Name: "RingUnits", Label: "Ring width", Type: catalog.FieldFloat, Default: 0.0,
				Get: func(w core.Widget) any { return w.(*Avatar).RingUnits },
				Set: func(w core.Widget, v any) { a := w.(*Avatar); a.RingUnits = v.(float64); a.RepaintSelf() }},
		},
	})
	registerAvatarVariants()
}

// registerAvatarVariants registers Avatar's built-in variants. Called from the
// init above, right after the base registers — base and variants in
// one init, so registration never depends on file-name order.
func registerAvatarVariants() {
	catalog.RegisterEnumVariants("Avatar", "Variant", []catalog.EnumVariant{
		{Name: "Circular", Value: AvatarCircular, Summary: "Circular frame."},
		{Name: "Rounded", Value: AvatarRounded, Summary: "Rounded-square frame."},
		{Name: "Square", Value: AvatarSquare, Summary: "Square frame."},
	})
}
