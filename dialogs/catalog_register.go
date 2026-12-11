package dialogs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:            "Dialog",
		Summary:         "Modal surface with backdrop. Supports MUI maxWidth variants.",
		Category:        "dialogs",
		Overlay:         true,
		Constructor:     "NewDialog",
		Qualifier:       "dialogs",
		AcceptsChildren: true,
		// Open / Close are nullary, wireable from a Button's Clicked in the
		// connector — e.g. "+ Add" → dialog.Open(), and a Create button inside
		// → table.Create() + dialog.Close() for a modal-form insert.
		Methods: []catalog.MethodEntry{
			{Name: "Open", Doc: "Shows the dialog over the page."},
			{Name: "Close", Doc: "Dismisses the dialog."},
		},
		New: func(id string) core.Widget { return NewDialog(id) },
		Fields: []catalog.FieldSpec{
			{
				Name: "Title", Label: "Title", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*Dialog).Title },
				Set: func(w core.Widget, v any) { w.(*Dialog).Title = v.(string) },
			},
		},
		Features: []catalog.FieldSpec{
			{
				Name: "MaxWidthVariant", Label: "Max width", Type: catalog.FieldEnum,
				Default: DialogMaxWidthNone,
				Options: []catalog.FieldOption{
					{Value: DialogMaxWidthNone, Label: "None"},
					{Value: DialogMaxWidthXS, Label: "XS"},
					{Value: DialogMaxWidthSM, Label: "SM"},
					{Value: DialogMaxWidthMD, Label: "MD"},
					{Value: DialogMaxWidthLG, Label: "LG"},
					{Value: DialogMaxWidthXL, Label: "XL"},
				},
				Get: func(w core.Widget) any { return w.(*Dialog).MaxWidthVariant },
				Set: func(w core.Widget, v any) { w.(*Dialog).MaxWidthVariant = v.(DialogMaxWidth) },
			},
			{
				Name: "Variant", Label: "Variant", Type: catalog.FieldEnum,
				Default: DialogCentered,
				Options: []catalog.FieldOption{
					{Value: DialogCentered, Label: "Centered"},
					{Value: DialogFullScreen, Label: "FullScreen"},
					{Value: DialogAnchorTop, Label: "AnchorTop"},
					{Value: DialogAnchorBottom, Label: "AnchorBottom"},
				},
				Get: func(w core.Widget) any { return w.(*Dialog).effectiveVariant() },
				Set: func(w core.Widget, v any) { w.(*Dialog).SetVariant(v.(DialogVariant)) },
			},
			{
				Name: "Scrollable", Label: "Scrollable", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*Dialog).Scrollable },
				Set: func(w core.Widget, v any) { w.(*Dialog).Scrollable = v.(bool) },
			},
			{
				Name: "DismissOnBackdropClick", Label: "Dismiss on backdrop click",
				Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*Dialog).DismissOnBackdropClick },
				Set: func(w core.Widget, v any) { w.(*Dialog).DismissOnBackdropClick = v.(bool) },
			},
			{
				Name: "FullWidth", Label: "Full width", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*Dialog).FullWidth },
				Set: func(w core.Widget, v any) { w.(*Dialog).FullWidth = v.(bool) },
			},
			{
				Name: "HideBackdrop", Label: "Hide backdrop", Type: catalog.FieldBool, Default: false,
				Doc: "No scrim behind the dialog; use for a non-modal dialog that floats over a live page.",
				Get: func(w core.Widget) any { return w.(*Dialog).HideBackdrop },
				Set: func(w core.Widget, v any) { d := w.(*Dialog); d.HideBackdrop = v.(bool); d.Repaint() },
			},
			{
				Name: "BackdropBlur", Label: "Blur backdrop", Type: catalog.FieldBool, Default: false,
				Doc: "Softens the scrim with a stacked-alpha blur approximation.",
				Get: func(w core.Widget) any { return w.(*Dialog).BackdropBlur },
				Set: func(w core.Widget, v any) { d := w.(*Dialog); d.BackdropBlur = v.(bool); d.Repaint() },
			},
		},
		Style: []catalog.FieldSpec{
			{
				Name: "Fill", Label: "Fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Dialog).effFill() },
				Set: func(w core.Widget, v any) { d := w.(*Dialog); d.Fill = v.(theme.ColorValue); d.surfaceStyle = nil },
			},
			{
				Name: "BackdropColor", Label: "Backdrop color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Dialog).effBackdropColor() },
				Set: func(w core.Widget, v any) { w.(*Dialog).BackdropColor = v.(theme.ColorValue) },
			},
		},
	})
}
