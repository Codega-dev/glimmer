package editors

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

// EditorVariantOptions is the chrome picker the host surfaces: a form-control
// box or a chrome-free document surface. See theme.EditorVariant.
var EditorVariantOptions = []catalog.FieldOption{
	{Value: theme.EditorField, Label: "Field"},
	{Value: theme.EditorPage, Label: "Page"},
}

// editorFlavorKindOptions is the document-behavior picker behind the
// flavor-backed variants below. Each option factories a default Flavor
// (see FlavorForKind); host closures are wired in code afterwards.
var editorFlavorKindOptions = []catalog.FieldOption{
	{Value: FlavorKindPlain, Label: "Plain"},
	{Value: FlavorKindRichText, Label: "RichText"},
	{Value: FlavorKindMarkdown, Label: "Markdown"},
	{Value: FlavorKindGlimmerDoc, Label: "GlimmerDoc"},
	{Value: FlavorKindGo, Label: "Go"},
	{Value: FlavorKindDocx, Label: "Docx"},
	{Value: FlavorKindSlides, Label: "Slides"},
}

// EditorFieldChromeFields is the property panel for the form-box chromes (Plain,
// Go File): the document source, the per-instance edit toggle and row
// bounds, and every style slot — the border paints there, so it is surfaced.
// EditorPageChromeFields is the property panel for the chrome-free page surfaces:
// the same minus the border slots, which have nothing to paint without a
// box. Pinned selectors (FlavorKind, Variant) are excluded so the variant
// picker stays authoritative; Editable stays per-instance so a look never
// locks interaction.
var EditorFieldChromeFields = []string{"Source", "Editable", "MinRows", "MaxRows", "MaxContentWidth", "Fill", "TextColor", "BorderColor", "BorderWidth"}

var EditorPageChromeFields = []string{"Source", "Editable", "MinRows", "MaxRows", "MaxContentWidth", "Fill", "TextColor"}

func init() {
	catalog.Register(catalog.Widget{
		Name:        "Editor",
		Summary:     "Flavor-driven text editor. Pick a variant for the document behavior (Plain, Markdown Document, Rich Text, Glimmer Doc); flavors implement the behavior in code. Go and Word flavors live in the golang and docx leaf packages: importing them registers their variants.",
		Category:    "inputs",
		Constructor: "NewEditor",
		Qualifier:   "editors",
		// A record field replaces the document — a long-text / markdown column
		// shown as a real editor rather than a one-line TextInput. This is what
		// makes a detail form's body field bindable in the host.
		Inputs: []catalog.BindInput{{
			Field: "source", Type: "string", Setter: "SetSource", Property: "Source",
		}},
		Signals: []catalog.SignalEntry{{Name: "Changed", ParamType: "string"}},
		New:     func(id string) core.Widget { return NewEditor(id, nil) },
		Example: func(w core.Widget) {
			e := w.(*Editor)
			if e.Source() == "" {
				e.SetSource("# Getting started\n\nSample text for the editor.")
			}
		},
		Fields: []catalog.FieldSpec{
			{
				Name: "Source", Label: "Source", Type: catalog.FieldString, Default: "",
				Doc: "Document source, round-tripped through the flavor.",
				Get: func(w core.Widget) any { return w.(*Editor).Source() },
				Set: func(w core.Widget, v any) { w.(*Editor).SetSource(v.(string)) },
			},
			{
				Name: "Author", Label: "Author", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*Editor).Author },
				Set: func(w core.Widget, v any) { w.(*Editor).Author = v.(string) },
			},
		},
		Features: []catalog.FieldSpec{
			{
				Name: "Variant", Label: "Variant", Type: catalog.FieldEnum,
				Default: theme.EditorField,
				Options: EditorVariantOptions,
				Get:     func(w core.Widget) any { return w.(*Editor).Variant() },
				Set:     func(w core.Widget, v any) { w.(*Editor).SetVariant(v.(theme.EditorVariant)) },
			},
			{
				Name: "FlavorKind", Label: "Flavor", Type: catalog.FieldEnum,
				Default: FlavorKindPlain,
				Options: editorFlavorKindOptions,
				Doc:     "Document behavior; factories a default flavor (host closures are wired in code).",
				Get:     func(w core.Widget) any { return w.(*Editor).FlavorKind() },
				Set:     func(w core.Widget, v any) { w.(*Editor).SetFlavorKind(v.(EditorFlavorKind)) },
			},
			{
				Name: "Editable", Label: "Editable", Type: catalog.FieldBool, Default: true,
				Get: func(w core.Widget) any { return w.(*Editor).Editable() },
				Set: func(w core.Widget, v any) { w.(*Editor).SetEditable(v.(bool)) },
			},
			{
				Name: "MinRows", Label: "Min rows", Type: catalog.FieldInt, Default: 0,
				Get: func(w core.Widget) any { return w.(*Editor).MinRows },
				Set: func(w core.Widget, v any) { w.(*Editor).MinRows = v.(int) },
			},
			{
				Name: "MaxRows", Label: "Max rows", Type: catalog.FieldInt, Default: 0,
				Get: func(w core.Widget) any { return w.(*Editor).MaxRows },
				Set: func(w core.Widget, v any) { w.(*Editor).MaxRows = v.(int) },
			},
		},
		Style: []catalog.FieldSpec{
			{
				Name: "MaxContentWidth", Label: "Max content width", Type: catalog.FieldInt, Default: 0,
				Doc: "Widest line of text, in pixels; the rest of the width stays free at the right. 0 fills the width.",
				Get: func(w core.Widget) any { return w.(*Editor).MaxContentWidth },
				Set: func(w core.Widget, v any) {
					e := w.(*Editor)
					e.MaxContentWidth = v.(int)
					e.invalidateLayout()
				},
			},
			{
				Name: "Fill", Label: "Fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Editor).effFill() },
				Set: func(w core.Widget, v any) { e := w.(*Editor); e.Fill = v.(theme.ColorValue); e.chromeStyle = nil },
			},
			{
				Name: "TextColor", Label: "Text color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Editor).effText() },
				Set: func(w core.Widget, v any) { e := w.(*Editor); e.TextColor = v.(theme.ColorValue); e.chromeStyle = nil },
			},
			{
				Name: "BorderColor", Label: "Border color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Editor).effBorderColor() },
				Set: func(w core.Widget, v any) {
					e := w.(*Editor)
					e.BorderColor = v.(theme.ColorValue)
					e.chromeStyle = nil
				},
			},
			{
				Name: "BorderWidth", Label: "Border width", Type: catalog.FieldDim, Default: theme.DimValue{},
				Get: func(w core.Widget) any { return w.(*Editor).effBorderWidth() },
				Set: func(w core.Widget, v any) { e := w.(*Editor); e.BorderWidth = v.(theme.DimValue); e.chromeStyle = nil },
			},
		},
	})

	catalog.Register(catalog.Widget{
		Name:        "EditorToolbar",
		Category:    "inputs",
		Qualifier:   "editors",
		Constructor: "NewUnboundEditorToolbar",
		Summary:     "Formatting toolbar for an Editor: the editor's Save / Undo / Redo plus its flavor's commands. Declared on its own; the host binds the editor with SetEditor.",
		New:         func(id string) core.Widget { return NewUnboundEditorToolbar(id) },
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "EditorToolbar",
		Name:    "Docked",
		Summary: "The resting look: a flat bar fused with the surface above its editor.",
	})

	catalog.Register(catalog.Widget{
		Name:        "MetaPanel",
		Category:    "inputs",
		Qualifier:   "editors",
		Constructor: "NewMetaPanel",
		Summary:     "Properties panel for a document's front matter: a header with a one-line summary, an Add chip when there is none, and the settings as YAML text (the form comes from the host's schema). Declared on its own; the host binds the editor with Bind and the schema with SetSchema.",
		New:         func(id string) core.Widget { return NewMetaPanel(id) },
		Features: []catalog.FieldSpec{
			{
				Name: "Title", Label: "Title", Type: catalog.FieldString, Default: metaPanelDefaultTitle,
				Doc: "Header text.",
				Get: func(w core.Widget) any { return w.(*MetaPanel).title },
				Set: func(w core.Widget, v any) { w.(*MetaPanel).SetTitle(v.(string)) },
			},
			{
				Name: "AddLabel", Label: "Add label", Type: catalog.FieldString, Default: metaPanelDefaultAdd,
				Doc: "Text of the chip that creates the block.",
				Get: func(w core.Widget) any { return w.(*MetaPanel).addLabel },
				Set: func(w core.Widget, v any) { w.(*MetaPanel).SetAddLabel(v.(string)) },
			},
		},
	})

	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "MetaPanel",
		Name:    "Outlined",
		Summary: "The resting look: a bordered panel with a header row, so it sits above an editor as its own block.",
	})

	catalog.Register(catalog.Widget{
		Name:        "DiagnosticsPill",
		Category:    "inputs",
		Qualifier:   "editors",
		Constructor: "NewDiagnosticsPill",
		Summary:     "Problem indicator for an editor: a pill with the error and warning count, a next-problem button and a list of every problem, whole-file and page-setting ones included. Hidden while there is none. Declared on its own; the host binds the editor with Bind.",
		New:         func(id string) core.Widget { return NewDiagnosticsPill(id) },
		Example: func(w core.Widget) {
			p := w.(*DiagnosticsPill)
			if len(p.Entries()) > 0 {
				return
			}
			p.SetDiagnostics([]Diagnostic{
				{Severity: SeverityError, Message: "Title is required.", MetaKey: "title"},
				{Severity: SeverityError, Message: "Link is broken."},
				{Severity: SeverityWarning, Message: "Image has no description."},
			})
		},
	})

	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "DiagnosticsPill",
		Name:    "Pill",
		Summary: "The resting look: a rounded count in the Error or Warning container colours with a next-problem icon button beside it, for the end of an editor toolbar.",
	})

	// Flavor-backed Editor variants: the host-facing interface over
	// the Flavor implementation pattern. Each pins the document behavior
	// (FlavorKind) and the chrome (Variant); Editable stays per-instance
	// so a look never locks interaction, and host closures (image
	// loaders, embed registries, analyzers, build hooks) are wired in
	// code after selection. The Go File and Word Document variants live
	// with their flavors in the golang and docx leaf packages: importing
	// the leaf registers them, so a consumer that wants no x/tools or
	// archive/zip in its binary simply does not import the leaf.
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Editor",
		Name:    "Plain",
		Summary: "Line buffer in a form box. Lossless round-trip, no toolbar. Pins FlavorKind and Variant because the behavior and chrome are the shape.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "FlavorKind", Value: FlavorKindPlain},
			{Field: "Variant", Value: theme.EditorField},
		},
		InspectorFields: EditorFieldChromeFields,
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Editor",
		Name:    "Markdown Document",
		Summary: "CommonMark + GFM on a chrome-free surface. Lossless round-trip. Pins FlavorKind and Variant because the behavior and chrome are the shape.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "FlavorKind", Value: FlavorKindMarkdown},
			{Field: "Variant", Value: theme.EditorPage},
		},
		InspectorFields: EditorPageChromeFields,
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Editor",
		Name:    "Rich Text",
		Summary: "Styled prose on a chrome-free surface. The tree is the truth. Pins FlavorKind and Variant because the behavior and chrome are the shape.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "FlavorKind", Value: FlavorKindRichText},
			{Field: "Variant", Value: theme.EditorPage},
		},
		InspectorFields: EditorPageChromeFields,
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Editor",
		Name:    "Glimmer Doc",
		Summary: "Markdown plus {{kind:id}} embeds on a chrome-free surface. Pins FlavorKind and Variant because the behavior and chrome are the shape.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "FlavorKind", Value: FlavorKindGlimmerDoc},
			{Field: "Variant", Value: theme.EditorPage},
		},
		InspectorFields: EditorPageChromeFields,
	})
}
