package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

// buttonGroupLookOptions lists the ButtonGroupLook choices for the Look
// FieldSpec, next to the registration (not in catalog_enum_options.go): the
// look is this widget's own axis, not a shared enum. Each entry's Value is
// the Go-typed look handed to Set; the Label is the inspector slug.
var buttonGroupLookOptions = []catalog.FieldOption{
	{Value: ButtonGroupActions, Label: "Actions"},
	{Value: ButtonGroupSegmented, Label: "Segmented"},
	{Value: ButtonGroupSwitch, Label: "Switch"},
	{Value: ButtonGroupNavigation, Label: "Navigation"},
	{Value: ButtonGroupSplit, Label: "Split"},
}

func init() {
	catalog.Register(catalog.Widget{
		Name:         "ButtonGroup",
		Summary:      "Row or column of buttons: an action bar, a segmented selector, or a multi-state switch.",
		Category:     "inputs",
		Constructor:  "NewButtonGroup",
		Qualifier:    "inputs",
		DisplayTypes: []string{"bool"},
		Signals: []catalog.SignalEntry{
			{Name: "Changed", ParamType: "int"},
			{Name: "ActionPressed", ParamType: "ButtonActionEvent"},
		},
		// A bool record field drives the switch pair: SetSwitchOn selects
		// the On segment (index 1) or Off (index 0). The SwitchOn output
		// reads it back for filter gates and wires.
		Outputs: []catalog.BindOutput{{
			Field: "checked", Type: "bool",
			Accessor: "SwitchOn", Subscribe: "SubscribeChanged", EventArg: "int",
		}},
		Inputs: []catalog.BindInput{{
			Field: "checked", Type: "bool", Setter: "SetSwitchOn", Property: "Checked",
		}},
		Methods: []catalog.MethodEntry{
			{Name: "Select", ParamTypes: []string{"int"}, Doc: "Selects the segment at the given index."},
			{Name: "SetSwitchOn", ParamTypes: []string{"bool"}, Doc: "Selects the On segment (index 1) or Off (index 0) of a switch pair."},
		},
		New: func(id string) core.Widget { return NewButtonGroup(id, theme.ButtonFilled) },
		Fields: []catalog.FieldSpec{
			{
				Name: "Checked", Label: "Checked", Type: catalog.FieldBool, Default: false,
				Doc: "Switch-pair state — the bindable checkedness (On selected). Per-row data when bound, hence Fields, not Features.",
				Get: func(w core.Widget) any { return w.(*ButtonGroup).SwitchOn() },
				Set: func(w core.Widget, v any) { w.(*ButtonGroup).SetSwitchOn(v.(bool)) },
			},
			{
				Name: "Active", Label: "Active index", Type: catalog.FieldInt, Default: -1,
				Doc: "Index of the selected destination; -1 selects none. Set silently, after the buttons are added.",
				Get: func(w core.Widget) any { return w.(*ButtonGroup).Active() },
				Set: func(w core.Widget, v any) { w.(*ButtonGroup).SetActive(v.(int)) },
			},
			{
				Name: "CheckedIndices", Label: "Checked indices", Type: catalog.FieldString, Default: []int(nil),
				Doc: "MultiToggle only: the destination indices that are on. Set silently, after the buttons are added.",
				Get: func(w core.Widget) any { return w.(*ButtonGroup).CheckedIndices() },
				Set: func(w core.Widget, v any) { w.(*ButtonGroup).SetCheckedIndices(v.([]int)) },
			},
		},
		Features: []catalog.FieldSpec{
			{
				Name: "Vertical", Label: "Vertical", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*ButtonGroup).Vertical },
				Set: func(w core.Widget, v any) { w.(*ButtonGroup).Vertical = v.(bool) },
			},
			{
				Name: "CollapseToMenu", Label: "Collapse to menu", Type: catalog.FieldBool, Default: false,
				Doc: "Fold trailing entries that don't fit into an overflow (more) menu instead of painting past the edge. Horizontal groups only.",
				Get: func(w core.Widget) any { return w.(*ButtonGroup).CollapseToMenu },
				Set: func(w core.Widget, v any) { w.(*ButtonGroup).CollapseToMenu = v.(bool); w.(*ButtonGroup).Repaint() },
			},
			{
				Name: "PinnedCount", Label: "Pinned head", Type: catalog.FieldInt, Default: 0,
				Doc: "Leading entries that never fold into the overflow (more) menu, however narrow the grant. The tail folds first.",
				Get: func(w core.Widget) any { return w.(*ButtonGroup).PinnedCount },
				Set: func(w core.Widget, v any) { w.(*ButtonGroup).SetPinnedCount(v.(int)) },
			},
			{
				Name: "Gap", Label: "Gap", Type: catalog.FieldInt, Default: 0,
				Doc: "Pixels between buttons; > 0 also switches off connected-corner styling so each button keeps independent rounding (the action-bar look).",
				Get: func(w core.Widget) any { return w.(*ButtonGroup).Gap },
				Set: func(w core.Widget, v any) { g := w.(*ButtonGroup); g.Gap = v.(int); g.Repaint() },
			},
			{
				Name: "AllowNone", Label: "Allow none", Type: catalog.FieldBool, Default: false,
				Doc: "Re-clicking the active destination clears the rail to none (-1) instead of staying pressed. Off for every builtin; set it for a rail that must be able to rest at none.",
				Get: func(w core.Widget) any { return w.(*ButtonGroup).AllowNone },
				Set: func(w core.Widget, v any) { w.(*ButtonGroup).AllowNone = v.(bool) },
			},
			{
				Name: "MultiToggle", Label: "Multiple", Type: catalog.FieldBool, Default: false,
				Doc: "Several options can be on at once: destination clicks toggle independently instead of single-selecting. Read with CheckedIndices.",
				Get: func(w core.Widget) any { return w.(*ButtonGroup).MultiToggle },
				Set: func(w core.Widget, v any) {
					g := w.(*ButtonGroup)
					g.MultiToggle = v.(bool)
					// The group owns toggling (exactly one flip per click in
					// selectButton), so destinations stay non-checkable in
					// MultiToggle mode and checkable otherwise — however the
					// flag was set (before or after the buttons were added).
					// Action entries are unaffected (never checkable).
					for i, btn := range g.buttons {
						if btn == nil || g.kindAt(i) != kindButton {
							continue
						}
						btn.Checkable = !g.MultiToggle
					}
					g.Repaint()
				},
			},
			{
				Name: "Look", Label: "Look", Type: catalog.FieldEnum, Default: ButtonGroupActions,
				Doc:     "Which look the group paints: an action bar whose members wear Variant (Actions), the pick-one-or-several strip (Segmented), the pill track + thumb (Switch), or one split-button pill: a label segment plus a chevron segment opening a menu of the other entries (Split).",
				Options: buttonGroupLookOptions,
				Get:     func(w core.Widget) any { return w.(*ButtonGroup).Look },
				Set: func(w core.Widget, v any) {
					g := w.(*ButtonGroup)
					g.Look = v.(ButtonGroupLook)
					g.rebuildConnectedStyles()
					g.Repaint()
				},
			},
			{
				Name: "Variant", Label: "Variant", Type: catalog.FieldEnum,
				Default: theme.ButtonFilled,
				Options: buttonVariantOptions,
				Get:     func(w core.Widget) any { return w.(*ButtonGroup).Variant },
				Set:     func(w core.Widget, v any) { w.(*ButtonGroup).Variant = v.(theme.ButtonVariant) },
			},
			{
				Name: "Size", Label: "Size", Type: catalog.FieldEnum,
				Default: theme.ButtonSizeMedium,
				Options: buttonSizeOptions,
				Get:     func(w core.Widget) any { return w.(*ButtonGroup).Size() },
				Set:     func(w core.Widget, v any) { w.(*ButtonGroup).SetSize(v.(theme.ButtonSize)) },
			},
			{
				Name: "Enabled", Label: "Enabled", Type: catalog.FieldBool, Default: true,
				Get: func(w core.Widget) any { return w.(*ButtonGroup).Enabled() },
				Set: func(w core.Widget, v any) { w.(*ButtonGroup).SetEnabled(v.(bool)) },
			},
		},
		Style: []catalog.FieldSpec{
			{
				Name: "Fill", Label: "Fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Doc: "Bar fill when the rail paints a frame (see Elevation). Zero follows the tonal-elevation tone.",
				Get: func(w core.Widget) any { return w.(*ButtonGroup).effFill() },
				Set: func(w core.Widget, v any) { g := w.(*ButtonGroup); g.Fill = v.(theme.ColorValue); g.Repaint() },
			},
			{
				Name: "Elevation", Label: "Elevation", Type: catalog.FieldDim, Default: theme.DimValue{},
				Doc: "Bar elevation: paints a rounded tonal fill plus a drop shadow (the floating-toolbar look). Zero keeps the transparent rail.",
				Get: func(w core.Widget) any { return w.(*ButtonGroup).effElevation() },
				Set: func(w core.Widget, v any) { g := w.(*ButtonGroup); g.Elevation = v.(theme.DimValue); g.Repaint() },
			},
			{
				Name: "TextColor", Label: "Text color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*ButtonGroup).effTextColor() },
				Set: func(w core.Widget, v any) { g := w.(*ButtonGroup); g.TextColor = v.(theme.ColorValue); g.Repaint() },
			},
			{
				Name: "MemberVariant", Label: "Member variant", Type: catalog.FieldString, Default: "",
				Doc: "Button variant every member wears instead of the group's imperative styling (empty keeps the typed Variant plus tones).",
				Get: func(w core.Widget) any { return w.(*ButtonGroup).MemberVariant },
				Set: func(w core.Widget, v any) { w.(*ButtonGroup).SetMemberVariant(v.(string)) },
			},
		},
	})
}
