package editors

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dialogs"
)

// LinkDialog is an Overlay entry: it paints in the top-most overlay layer
// only while shown, so palettes hide it and hosts open it in code with
// Editor.OpenLinkDialog, which binds it to the editor's selection. It is
// registered because every exported widget constructor must appear in the
// catalog (garnish's catalog-drift rule). LinkDialog is grouped under inputs
// by role, like Editor and OpenFileDialog, because the editors package may
// only use the inputs palette group.
func init() {
	fields, features, style := dialogs.DialogCatalogFields(func(w core.Widget) *dialogs.Dialog {
		return w.(*LinkDialog).Dialog
	})
	// NewLinkDialog sets Title "Insert link", not the Dialog's empty default,
	// so the spec's Default is overridden as DialogCatalogFields' doc directs.
	for i := range fields {
		if fields[i].Name == "Title" {
			fields[i].Default = "Insert link"
		}
	}
	catalog.Register(catalog.Widget{
		Name:        "LinkDialog",
		Summary:     "Modal that edits one markdown link: text, target with suggestions, Open and Remove. Opened by Editor.OpenLinkDialog.",
		Category:    "inputs",
		Overlay:     true,
		Constructor: "NewLinkDialog",
		Qualifier:   "editors",
		// AcceptsChildren stays false: the dialog builds its own content.
		New: func(id string) core.Widget { return NewLinkDialog(id) },
		Example: func(w core.Widget) {
			d := w.(*LinkDialog)
			if d.text.Text() == "" {
				d.text.SetText("Example link")
			}
			if d.target.Value() == "" {
				d.target.SetValue("https://example.com")
			}
		},
		Fields: fields,
		// Methods and Signals stay empty: the editor wires the dialog in code.
		Features: features,
		Style:    style,
	})

	// The one built-in variant is the link dialog's single look, and it
	// surfaces the presentation slots: the dialog's shape is not a choice the
	// host makes here (OpenLinkDialog fixes it), so the variant only names
	// what the inspector can reach. It registers here, right after the base in
	// this same init, so registration never depends on file-name order.
	//
	// Empty InspectorFields means "show all" for the variant sweep, and
	// surfaces every Style spec (Fill, BackdropColor).
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "LinkDialog",
		Name:    "Default",
		Summary: "The link dialog as opened by Editor.OpenLinkDialog: title, body fields and the action band.",
	})
}
