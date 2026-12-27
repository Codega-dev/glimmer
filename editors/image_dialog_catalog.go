package editors

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dialogs"
)

// ImageDialog is an Overlay entry: it paints in the top-most overlay layer
// only while shown, so palettes hide it and hosts open it in code with
// Editor.OpenImageDialog, which binds it to one image embed. It is registered
// because every exported widget constructor must appear in the catalog
// (garnish's catalog-drift rule). Like LinkDialog it is grouped under inputs
// by role, because the editors package may only use the inputs palette group.
func init() {
	fields, features, style := dialogs.DialogCatalogFields(func(w core.Widget) *dialogs.Dialog {
		return w.(*ImageDialog).Dialog
	})
	// NewImageDialog sets Title "Image", not the Dialog's empty default, so
	// the spec's Default is overridden as DialogCatalogFields' doc directs.
	for i := range fields {
		if fields[i].Name == "Title" {
			fields[i].Default = "Image"
		}
	}
	catalog.Register(catalog.Widget{
		Name:        "ImageDialog",
		Summary:     "Modal that edits one image embed's alt text, file name, location and width as one undo step, and offers the repair for the image's condition. Opened by Editor.OpenImageDialog.",
		Category:    "inputs",
		Overlay:     true,
		Constructor: "NewImageDialog",
		Qualifier:   "editors",
		// AcceptsChildren stays false: the dialog builds its own content.
		New: func(id string) core.Widget { return NewImageDialog(id) },
		Example: func(w core.Widget) {
			d := w.(*ImageDialog)
			if d.AltText() == "" {
				d.SetAltText("A sample image")
			}
			if d.FileName() == "" {
				d.SetFileName("photo.png")
			}
		},
		// The dialog publishes its own dismissal, and forwards the address
		// change its editor publishes: an Apply or a repair moves the image to
		// a new address, and the host decides what that means for the stored
		// bytes. Both names resolve to a method on *ImageDialog.
		Signals: []catalog.SignalEntry{
			{Name: "Dismissed"},
			{Name: "ImageAddressChanged", ParamType: "ImageAddressChangedEvent"},
		},
		// Open / Close are the dialog's own, nullary and wireable from a
		// Button's Clicked, as Dialog's entry lists them.
		Methods: []catalog.MethodEntry{
			{Name: "Open", Doc: "Shows the dialog over the page."},
			{Name: "Close", Doc: "Dismisses the dialog."},
		},
		// Beyond the Dialog's own Title, a designer can set the four values the
		// dialog edits: the field values themselves. Each reads and writes
		// through the widget's exported accessor, so the saved page and the
		// property panel agree (catalog-save-access).
		Fields: append(fields,
			catalog.FieldSpec{
				Name: "AltText", Label: "Alt text", Type: catalog.FieldString, Default: "",
				Doc: "The alt text field's value, applied to the image's alt attr on Apply. OpenImageDialog seeds it from the image's own alt.",
				Get: func(w core.Widget) any { return w.(*ImageDialog).AltText() },
				Set: func(w core.Widget, v any) { w.(*ImageDialog).SetAltText(v.(string)) },
			},
			catalog.FieldSpec{
				Name: "FileName", Label: "File name", Type: catalog.FieldString, Default: "",
				Doc: "The file name field's value, joined onto the location to form the image's new address. Hidden when the address carries a scheme, so the address shows instead.",
				Get: func(w core.Widget) any { return w.(*ImageDialog).FileName() },
				Set: func(w core.Widget, v any) { w.(*ImageDialog).SetFileName(v.(string)) },
			},
			catalog.FieldSpec{
				Name: "Location", Label: "Location", Type: catalog.FieldString, Default: "",
				Doc: "The address prefix the file name is joined onto — an ImageFolder's Prefix. SetLocation offers a prefix no offered folder carries and selects it, so the value reads back. Hidden when the address carries a scheme or the editor has no ImageDialogHost.",
				Get: func(w core.Widget) any { return w.(*ImageDialog).Location() },
				Set: func(w core.Widget, v any) { w.(*ImageDialog).SetLocation(v.(string)) },
			},
			catalog.FieldSpec{
				Name: "WidthPx", Label: "Width (px)", Type: catalog.FieldInt, Default: 0,
				Doc: "The width field's value, written to the image's size title (\"width=N height=M\") on Apply. 0 clears it; a title that is hover text disables the field instead of being overwritten.",
				Get: func(w core.Widget) any { return w.(*ImageDialog).WidthPx() },
				Set: func(w core.Widget, v any) { w.(*ImageDialog).SetWidthPx(v.(int)) },
			},
		),
		Features: features,
		Style:    style,
	})

	// The one built-in variant is the image dialog's single look, and it
	// surfaces the presentation slots: the dialog's shape is not a choice the
	// host makes here (OpenImageDialog fixes it), so the variant only names
	// what the inspector can reach. It registers here, right after the base in
	// this same init, so registration never depends on file-name order.
	//
	// Empty InspectorFields means "show all" for the variant sweep, and
	// surfaces every Style spec (Fill, BackdropColor).
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "ImageDialog",
		Name:    "Default",
		Summary: "The image dialog as Editor.OpenImageDialog opens it: the condition notice, the address / alt text / file name / location / width fields, and the Cancel and Apply band.",
	})
}
