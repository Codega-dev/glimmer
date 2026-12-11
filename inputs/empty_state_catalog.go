package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "EmptyState",
		Summary:     "Centred icon, bold title, muted hint and one Filled call-to-action for an empty table, list or panel body.",
		Category:    "display",
		Constructor: "NewEmptyState",
		Qualifier:   "inputs",
		New:         func(id string) core.Widget { return NewEmptyState(id) },
		// A record field can feed the title and the hint (an empty view
		// that names what is missing).
		Inputs: []catalog.BindInput{
			{Field: "title", Type: "string", Setter: "SetTitle", Property: "Title"},
			{Field: "hint", Type: "string", Setter: "SetHint", Property: "Hint"},
		},
		Signals: []catalog.SignalEntry{{Name: "ActionClicked"}},
		Methods: []catalog.MethodEntry{
			{Name: "SetTitle", ParamTypes: []string{"string"}, Doc: "Sets the bold headline."},
			{Name: "SetHint", ParamTypes: []string{"string"}, Doc: "Sets the muted supporting sentence; empty hides it."},
		},
		Fields: []catalog.FieldSpec{
			{Name: "Icon", Label: "Icon", Type: catalog.FieldIcon, Default: material.Inbox,
				Doc: "Icon shown above the title (empty hides it).",
				Get: func(w core.Widget) any { return w.(*EmptyState).Icon },
				Set: func(w core.Widget, v any) { w.(*EmptyState).SetIcon(v.(string)) }},
			{Name: "Title", Label: "Title", Type: catalog.FieldString, Default: emptyStateDefaultTitle,
				Doc: "Bold headline naming what is missing.",
				Get: func(w core.Widget) any { return w.(*EmptyState).Title },
				Set: func(w core.Widget, v any) { w.(*EmptyState).SetTitle(v.(string)) }},
			{Name: "Hint", Label: "Hint", Type: catalog.FieldString, Default: "",
				Doc: "Muted supporting sentence under the title; wraps (empty hides it).",
				Get: func(w core.Widget) any { return w.(*EmptyState).Hint },
				Set: func(w core.Widget, v any) { w.(*EmptyState).SetHint(v.(string)) }},
			{Name: "ActionText", Label: "Action text", Type: catalog.FieldString, Default: "",
				Doc: "Label of the Filled call-to-action button (empty hides the button).",
				Get: func(w core.Widget) any { return w.(*EmptyState).ActionText },
				Set: func(w core.Widget, v any) { e := w.(*EmptyState); e.SetAction(v.(string), e.ActionIcon) }},
			{Name: "ActionIcon", Label: "Action icon", Type: catalog.FieldIcon, Default: theme.IconAdd,
				Doc: "Start icon of the action button (empty shows none).",
				Get: func(w core.Widget) any { return w.(*EmptyState).ActionIcon },
				Set: func(w core.Widget, v any) { e := w.(*EmptyState); e.SetAction(e.ActionText, v.(string)) }},
		},
		Style: []catalog.FieldSpec{
			{Name: "IconUnits", Label: "Icon size (units)", Type: catalog.FieldFloat, Default: float64(emptyStateDefaultIconUnits),
				Doc: "The icon's size as a spacing-grid multiple.",
				Get: func(w core.Widget) any { return w.(*EmptyState).IconUnits },
				Set: func(w core.Widget, v any) { e := w.(*EmptyState); e.IconUnits = v.(float64); e.restyle() }},
			{Name: "PadUnits", Label: "Padding (units)", Type: catalog.FieldFloat, Default: float64(emptyStateDefaultPadUnits),
				Doc: "The inset on all four sides as a spacing-grid multiple: the space above the icon equals the space below the action.",
				Get: func(w core.Widget) any { return w.(*EmptyState).PadUnits },
				Set: func(w core.Widget, v any) { e := w.(*EmptyState); e.PadUnits = v.(float64); e.restyle() }},
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "EmptyState",
		Name:            "Standard",
		Summary:         "Icon, bold title, muted hint and a Filled action, centred with an equal inset on every side.",
		InspectorFields: []string{"IconUnits", "PadUnits"},
	})
}
