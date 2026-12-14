package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

// badgeAnchorOptions lists the BadgeOverlay Anchor choices for the
// catalog's FieldEnum picker. Kept beside the entry (not in
// catalog_enum_options.go) so the overlay's corner vocabulary stays
// next to the geometry it drives.
var badgeAnchorOptions = []catalog.FieldOption{
	{Value: BadgeTopRight, Label: "TopRight"},
	{Value: BadgeTopLeft, Label: "TopLeft"},
	{Value: BadgeBottomRight, Label: "BottomRight"},
	{Value: BadgeBottomLeft, Label: "BottomLeft"},
}

// badgeOverlayNewHost builds the palette-drop host: an icon Button with
// the notifications glyph and its tooltip, so a fresh BadgeOverlay
// reads as the MUI bell-with-count from the first render.
func badgeOverlayNewHost(id string) *Button {
	b := NewButton(id+"-host", "")
	b.SetVariant(theme.ButtonIcon)
	b.SetStartIcon(theme.IconNotifications)
	b.SetTooltip("Notifications")
	return b
}

func init() {
	catalog.Register(catalog.Widget{
		Name:        "BadgeOverlay",
		Summary:     "A host widget (an icon button, an avatar) with a count or dot badge on one corner. MUI Badge.",
		Category:    "display",
		Constructor: "NewBadgeOverlay",
		Qualifier:   "inputs",
		// A BadgeOverlay with no host is inert by design (it measures
		// zero and draws nothing), so dropping one from the palette
		// must install the bell host up front.
		AcceptsChildren: true,
		New:             func(id string) core.Widget { return NewBadgeOverlay(id, badgeOverlayNewHost(id), nil) },
		DataShape:       catalog.DataShapeValue,
		Inputs: []catalog.BindInput{{
			Field: "count", Type: "int", Setter: "SetCount",
		}},
		Methods: []catalog.MethodEntry{
			{Name: "SetCount", ParamTypes: []string{"int"}, Doc: "Shows the count (0 hides the badge)."},
		},
		Fields: []catalog.FieldSpec{
			{
				Name: "Count", Label: "Count", Type: catalog.FieldInt, Default: 0,
				Doc: "Unread count on the badge; forwarded to the badge (0 hides it).",
				Get: func(w core.Widget) any { return w.(*BadgeOverlay).Count() },
				Set: func(w core.Widget, v any) { w.(*BadgeOverlay).SetCount(v.(int)) },
			},
		},
		Features: []catalog.FieldSpec{
			{
				Name: "BadgeVariant", Label: "Badge variant", Type: catalog.FieldEnum, Default: BadgeCount,
				Doc:     "Dot (binary mark) or Count (numeric pill); forwarded to the badge.",
				Options: badgeVariantOptions,
				Get:     func(w core.Widget) any { return w.(*BadgeOverlay).BadgeVariant() },
				Set:     func(w core.Widget, v any) { w.(*BadgeOverlay).SetBadgeVariant(v.(BadgeVariant)) },
			},
			{
				Name: "Max", Label: "Max", Type: catalog.FieldInt, Default: 0,
				Doc: "Optional cap; forwarded to the badge (0 = no cap, Count renders as \"Max+\").",
				Get: func(w core.Widget) any { return w.(*BadgeOverlay).Max() },
				Set: func(w core.Widget, v any) { w.(*BadgeOverlay).SetMax(v.(int)) },
			},
			{
				Name: "Anchor", Label: "Anchor", Type: catalog.FieldEnum, Default: BadgeTopRight,
				Doc:     "Host corner the badge rides, along the outward 45° diagonal.",
				Options: badgeAnchorOptions,
				Get:     func(w core.Widget) any { return w.(*BadgeOverlay).Anchor },
				Set:     func(w core.Widget, v any) { bo := w.(*BadgeOverlay); bo.Anchor = v.(BadgeAnchor); bo.Repaint() },
			},
		},
		Style: []catalog.FieldSpec{
			{
				Name: "OverlapUnits", Label: "Overlap (units)", Type: catalog.FieldFloat, Default: 0.0,
				Doc: "Diagonal badge offset as a spacing-grid multiple, used when Overlap is 0 (0 = badge centre on the corner).",
				Get: func(w core.Widget) any { return w.(*BadgeOverlay).OverlapUnits },
				Set: func(w core.Widget, v any) { bo := w.(*BadgeOverlay); bo.OverlapUnits = v.(float64); bo.Repaint() },
			},
			{
				// Zero follows the badge variant (Primary for a dot, Error
				// for a count); Get reports that derived token so the slot
				// is visible and editable before anything is overridden.
				// Same accessors as the Badge entry's Fill.
				Name: "Fill", Label: "Fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*BadgeOverlay).Badge().effFill() },
				Set: func(w core.Widget, v any) { w.(*BadgeOverlay).SetFill(v.(theme.ColorValue)) },
			},
			{
				// Same accessors as the Badge entry's TextColor.
				Name: "TextColor", Label: "Text color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Doc: "Digits of the count pill (unset = OnError). Only the count variant paints text.",
				Get: func(w core.Widget) any { return w.(*BadgeOverlay).Badge().effTextColor() },
				Set: func(w core.Widget, v any) { w.(*BadgeOverlay).SetTextColor(v.(theme.ColorValue)) },
			},
			{
				Name: "Overlap", Label: "Overlap (px)", Type: catalog.FieldInt, Default: 0,
				Doc: "Diagonal badge offset in pixels; 0 uses Overlap (units).",
				Get: func(w core.Widget) any { return w.(*BadgeOverlay).Overlap },
				Set: func(w core.Widget, v any) { x := w.(*BadgeOverlay); x.Overlap = v.(int); x.Repaint() },
			},
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "BadgeOverlay",
		Name:            "Count",
		Summary:         "Numeric pill on the host's corner; pins the badge to its Count form.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "BadgeVariant", Value: BadgeCount}},
		InspectorFields: []string{"Max", "Anchor", "OverlapUnits", "Fill", "TextColor"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "BadgeOverlay",
		Name:            "Dot",
		Summary:         "Binary dot on the host's corner; pins the badge to its Dot form.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "BadgeVariant", Value: BadgeDot}},
		InspectorFields: []string{"Anchor", "OverlapUnits", "Fill"},
	})
}
