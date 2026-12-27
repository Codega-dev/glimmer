package dialogs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	fields, features, style := DialogCatalogFields(asDialog)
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
		Example: func(w core.Widget) {
			d := w.(*Dialog)
			if len(d.Actions) > 0 {
				return
			}
			d.SetContent(newShotBodyLabel(d.ID()+"-body", "This is the dialog body. Choose an action below to continue."))
			cancel := newShotAction(d.ID()+"-cancel", "Cancel", false)
			cancel.SetVariant(theme.ButtonText)
			d.AddAction(cancel)
			ok := newShotAction(d.ID()+"-ok", "OK", true)
			ok.SetVariant(theme.ButtonFilled)
			d.AddAction(ok)
		},
		Fields:   fields,
		Features: features,
		Style:    style,
	})
	registerDialogVariants()
}

// asDialog is the Dialog's own accessor: the registered widget is the *Dialog.
func asDialog(w core.Widget) *Dialog { return w.(*Dialog) }

// DialogCatalogFields returns the Dialog's Fields, Features and Style lists
// with every closure reading the *Dialog through dialog, so a widget that
// embeds a Dialog (files.OpenFileDialog) declares the Dialog's properties
// from this one declaration instead of a copy. A caller whose constructor
// configures the Dialog differently overrides the Defaults.
func DialogCatalogFields(dialog func(core.Widget) *Dialog) (fields, features, style []catalog.FieldSpec) {
	fields = []catalog.FieldSpec{
		{
			Name: "Title", Label: "Title", Type: catalog.FieldString, Default: "",
			Get: func(w core.Widget) any { return dialog(w).Title },
			Set: func(w core.Widget, v any) { dialog(w).Title = v.(string) },
		},
	}
	features = []catalog.FieldSpec{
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
			Get: func(w core.Widget) any { return dialog(w).MaxWidthVariant },
			Set: func(w core.Widget, v any) { dialog(w).MaxWidthVariant = v.(DialogMaxWidth) },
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
			Get: func(w core.Widget) any { return dialog(w).effectiveVariant() },
			Set: func(w core.Widget, v any) { dialog(w).SetVariant(v.(DialogVariant)) },
		},
		{
			Name: "Scrollable", Label: "Scrollable", Type: catalog.FieldBool, Default: false,
			Get: func(w core.Widget) any { return dialog(w).Scrollable },
			Set: func(w core.Widget, v any) { dialog(w).Scrollable = v.(bool) },
		},
		{
			Name: "DismissOnBackdropClick", Label: "Dismiss on backdrop click",
			Type: catalog.FieldBool, Default: false,
			Get: func(w core.Widget) any { return dialog(w).DismissOnBackdropClick },
			Set: func(w core.Widget, v any) { dialog(w).DismissOnBackdropClick = v.(bool) },
		},
		{
			Name: "FullWidth", Label: "Full width", Type: catalog.FieldBool, Default: false,
			Get: func(w core.Widget) any { return dialog(w).FullWidth },
			Set: func(w core.Widget, v any) { dialog(w).FullWidth = v.(bool) },
		},
		{
			Name: "HideBackdrop", Label: "Hide backdrop", Type: catalog.FieldBool, Default: false,
			Doc: "No scrim behind the dialog; use for a non-modal dialog that floats over a live page.",
			Get: func(w core.Widget) any { return dialog(w).HideBackdrop },
			Set: func(w core.Widget, v any) { d := dialog(w); d.HideBackdrop = v.(bool); d.Repaint() },
		},
		{
			Name: "BackdropBlur", Label: "Blur backdrop", Type: catalog.FieldBool, Default: false,
			Doc: "Softens the scrim with a stacked-alpha blur approximation.",
			Get: func(w core.Widget) any { return dialog(w).BackdropBlur },
			Set: func(w core.Widget, v any) { d := dialog(w); d.BackdropBlur = v.(bool); d.Repaint() },
		},
	}
	style = []catalog.FieldSpec{
		{
			Name: "Fill", Label: "Fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
			Get: func(w core.Widget) any { return dialog(w).effFill() },
			Set: func(w core.Widget, v any) { d := dialog(w); d.Fill = v.(theme.ColorValue); d.surfaceStyle = nil },
		},
		{
			Name: "BackdropColor", Label: "Backdrop color", Type: catalog.FieldColor, Default: theme.ColorValue{},
			Get: func(w core.Widget) any { return dialog(w).effBackdropColor() },
			Set: func(w core.Widget, v any) { dialog(w).BackdropColor = v.(theme.ColorValue) },
		},
	}
	features = append(features, catalog.FieldSpec{
		Name: "MaxWidthPx", Label: "Max width (px)", Type: catalog.FieldInt, Default: 0,
		Doc: "A literal pixel cap on the dialog's width; wins over MaxWidthVariant when set (0 = no pixel cap).",
		Get: func(w core.Widget) any { return dialog(w).MaxWidthPx },
		Set: func(w core.Widget, v any) { d := dialog(w); d.MaxWidthPx = v.(int); d.Repaint() },
	})
	// Padding sizes the frame around title, body and actions, a layout
	// contract, so it is a Feature (and no variant's InspectorFields has to
	// list it, as a Style spec would).
	features = append(features, catalog.FieldSpec{
		Name: "Padding", Label: "Padding", Type: catalog.FieldInt,
		Default: theme.Active().Tokens.Space(theme.InsetUnitXL),
		Doc:     "Inset in pixels between the card edge and its title, body and actions.",
		Get:     func(w core.Widget) any { return dialog(w).Padding },
		Set:     func(w core.Widget, v any) { d := dialog(w); d.Padding = v.(int); d.Repaint() },
	})
	return fields, features, style
}

// registerDialogVariants registers Dialog's built-in variants. Called from the
// init above, right after the base registers, so base and variants are one
// registration order in one function and never depend on file-name order.
//
// Dialog ships one variant per DialogVariant: Basic (the centred, scrimmed
// modal), FullScreen, AnchorTop and AnchorBottom. Each pins Variant because
// the presentation is the shape; the names after Basic follow the enum
// constants so a source that set the enum directly converges onto them.
//
// The anchored variants stay registered (not only Basic and FullScreen) so a
// host who picks a variant can still reach an edge-anchored dialog: Variant is
// pinned, so it is absent from every property panel list.
func registerDialogVariants() {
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
