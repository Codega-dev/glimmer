package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "IconDropdown",
		Summary:     "Space-conserving selector: one icon button showing the active option, opening a menu of all options (toolbar section collapse, alignment pickers).",
		Category:    "inputs",
		Constructor: "NewIconDropdown",
		Qualifier:   "inputs",
		New:         func(id string) core.Widget { return NewIconDropdown(id) },
		Example: func(w core.Widget) {
			d := w.(*IconDropdown)
			if len(d.Options()) > 0 {
				return
			}
			d.AddOption(IconDropdownOption{Icon: theme.IconHome, Label: "Home"})
			d.AddOption(IconDropdownOption{Icon: theme.IconSearch, Label: "Search"})
			d.AddOption(IconDropdownOption{Icon: theme.IconSettings, Label: "Settings"})
			d.Select(0)
		},
		Signals: []catalog.SignalEntry{
			{Name: "Changed", ParamType: "int"},
		},
		// Bindable value (the selected option's label): a record field
		// selects by label (SetValue) and reads back through Value,
		// mirroring ComboBox — indices stay widget state (Selected).
		Outputs: []catalog.BindOutput{{
			Field: "value", Type: "string",
			Accessor: "Value", Subscribe: "SubscribeChanged", EventArg: "int",
		}},
		Inputs: []catalog.BindInput{{
			Field: "value", Type: "string", Setter: "SetValue", Property: "Value",
		}},
		Methods: []catalog.MethodEntry{
			{Name: "Select", ParamTypes: []string{"int"}, Doc: "Makes idx the selection without running its click."},
		},
		Fields: []catalog.FieldSpec{
			{
				Name: "Value", Label: "Value", Type: catalog.FieldString, Default: "",
				Doc: "Selected option's label — the bindable value.",
				Get: func(w core.Widget) any { return w.(*IconDropdown).Value() },
				Set: func(w core.Widget, v any) { w.(*IconDropdown).SetValue(v.(string)) },
			},
			{
				Name: "Tooltip", Label: "Tooltip", Type: catalog.FieldString, Default: "",
				Doc: "Hover text for the icon trigger; set it on every icon-only control.",
				Get: func(w core.Widget) any { return w.(*IconDropdown).Tooltip() },
				Set: func(w core.Widget, v any) { w.(*IconDropdown).SetTooltip(v.(string)) },
			},
		},
		Features: []catalog.FieldSpec{
			{
				Name: "Selected", Label: "Selected", Type: catalog.FieldInt, Default: -1,
				Doc: "Active option index (-1 when empty). Selection is widget state, hence Features, never data.",
				Get: func(w core.Widget) any { return w.(*IconDropdown).Selected() },
				Set: func(w core.Widget, v any) { w.(*IconDropdown).Select(v.(int)) },
			},
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "IconDropdown",
		Name:            "Default",
		Summary:         "One icon button showing the active option and opening a menu of all options; the widget has no look to vary.",
		InspectorFields: []string{},
	})
}
