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
// catalog (garnish's catalog-drift rule).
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
		Category:    "dialogs",
		Overlay:     true,
		Constructor: "NewLinkDialog",
		Qualifier:   "editors",
		// AcceptsChildren stays false: the dialog builds its own content.
		New:    func(id string) core.Widget { return NewLinkDialog(id) },
		Fields: fields,
		// Methods and Signals stay empty: the editor wires the dialog in code.
		Features: features,
		Style:    style,
	})
}
