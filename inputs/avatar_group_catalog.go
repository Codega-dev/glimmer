package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "AvatarGroup",
		Summary:     "Overlapping stack of avatars with a \"+N\" overflow circle, for assignees and watchers. MUI AvatarGroup.",
		Category:    "display",
		Constructor: "NewAvatarGroup",
		Qualifier:   "inputs",
		New:         func(id string) core.Widget { return NewAvatarGroup(id) },
		Starter: catalog.Starter{Fields: []catalog.FieldOverride{
			{Field: "Names", Value: "Ada Lovelace, Grace Hopper, Alan Turing"},
		}},
		// A record field holding the people (a list of names, or one
		// comma-separated string) drives the stack.
		Inputs: []catalog.BindInput{{
			Field: "names", Type: "string", Setter: "SetNames", Property: "Names",
		}},
		Methods: []catalog.MethodEntry{
			{Name: "SetNames", ParamTypes: []string{"string"}, Doc: "Sets the comma-separated display names and rebuilds the avatars."},
		},
		Fields: []catalog.FieldSpec{
			{Name: "Names", Label: "Names", Type: catalog.FieldString, Default: "",
				Doc: "Comma-separated display names; one avatar (initials, full name as tooltip) per shown name.",
				Get: func(w core.Widget) any { return w.(*AvatarGroup).Names },
				Set: func(w core.Widget, v any) { w.(*AvatarGroup).SetNames(v.(string)) }},
		},
		Features: []catalog.FieldSpec{
			{Name: "Max", Label: "Max", Type: catalog.FieldInt, Default: avatarGroupDefaultMax,
				Doc: "Most circles shown, the \"+K\" overflow circle included (below 2 reads as 2).",
				Get: func(w core.Widget) any { return w.(*AvatarGroup).Max },
				Set: func(w core.Widget, v any) { w.(*AvatarGroup).SetMax(v.(int)) }},
		},
		Style: []catalog.FieldSpec{
			{Name: "SizeUnits", Label: "Size (units)", Type: catalog.FieldFloat, Default: float64(avatarGroupDefaultSizeUnits),
				Doc: "Each circle's diameter as a spacing-grid multiple.",
				Get: func(w core.Widget) any { return w.(*AvatarGroup).SizeUnits },
				Set: func(w core.Widget, v any) { g := w.(*AvatarGroup); g.SizeUnits = v.(float64); g.restyle() }},
			{Name: "OverlapUnits", Label: "Overlap (units)", Type: catalog.FieldFloat, Default: float64(avatarGroupDefaultOverlapUnits),
				Doc: "How far each circle covers the one before it, as a spacing-grid multiple.",
				Get: func(w core.Widget) any { return w.(*AvatarGroup).OverlapUnits },
				Set: func(w core.Widget, v any) { g := w.(*AvatarGroup); g.OverlapUnits = v.(float64); g.restyle() }},
			{Name: "RingUnits", Label: "Ring width (units)", Type: catalog.FieldFloat, Default: avatarGroupDefaultRingUnits,
				Doc: "The separating ring painted inside each circle, as a spacing-grid multiple (0 = no ring).",
				Get: func(w core.Widget) any { return w.(*AvatarGroup).RingUnits },
				Set: func(w core.Widget, v any) { g := w.(*AvatarGroup); g.RingUnits = v.(float64); g.restyle() }},
			{Name: "Ring", Label: "Ring", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Doc: "Ring colour (unset = Surface).",
				Get: func(w core.Widget) any { return w.(*AvatarGroup).effRing() },
				Set: func(w core.Widget, v any) { g := w.(*AvatarGroup); g.Ring = v.(theme.ColorValue); g.restyle() }},
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "AvatarGroup",
		Name:            "Stack",
		Summary:         "Overlapping circles, each ringed in the surface colour, with a \"+K\" overflow circle last.",
		InspectorFields: []string{"Max", "SizeUnits", "OverlapUnits", "RingUnits", "Ring"},
	})
}
