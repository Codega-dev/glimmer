package editorshots

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/editors"
)

// metaPanelShots are the MetaPanel scenes, one per state of its shell.
func metaPanelShots() []Shot {
	return []Shot{
		shotMetaPanel("meta-panel-empty",
			"A page with no front matter: the panel is collapsed and offers the Add chip",
			"A bordered panel with the title \"Page settings\" and, beside it, an outlined chip reading \"Add page settings\" with a plus icon. No chevron and no text area.",
			"Body text only.", func(*editors.MetaPanel) {}),
		shotMetaPanel("meta-panel-collapsed",
			"A page with front matter, collapsed: the header carries a one-line summary",
			"A chevron pointing right, the title, and a muted summary line: Title “Garden notes” · Position “4”. Nothing below the header.",
			"---\ntitle: Garden notes\norder: 4\ntags: [soil, water]\n---\nBody text.",
			func(*editors.MetaPanel) {}),
		shotMetaPanel("meta-panel-yaml",
			"Expanded in the YAML view: the text of the block, with the read-only record left out of it and shown as a row",
			"A chevron pointing down, the title and a \"Back to the form\" text button. A multi-line text field holds title, order and tags but not the signed record, which sits below it as a Signed row with its value.",
			"---\ntitle: Garden notes\nsigned:\n  - by: Ada Reed\n    on: 2026-01-02\norder: 4\ntags: [soil, water]\n---\nBody text.",
			func(p *editors.MetaPanel) { p.SetExpanded(true); p.SetYAMLView(true) }),
		shotMetaPanel("meta-panel-invalid",
			"Expanded over broken YAML: the raw text under the parser's message, the view toggle disabled",
			"An error-coloured message \"These settings aren't valid YAML, so they're shown as text:\" followed by the parser's message, then the raw text in a text field. The \"Edit as YAML\" button is dimmed.",
			"---\ntitle: [unclosed\norder: 4\n---\nBody text.",
			func(p *editors.MetaPanel) { p.SetExpanded(true) }),
		shotMetaPanelSized("meta-panel-form",
			"Expanded in the form view: one control per schema field, in two columns, with a read-only record under it",
			"A chevron pointing down, the title and an \"Edit as YAML\" text button. A two-column grid of fields: Title and Position, a wide three-line Summary, Owner and Reviewed (a date as 2026-03-01), Status (Draft) and a wide Tags field with chips soil and water. Two checkboxes follow with help text under them: Hide from menu (ticked) and Show reviewer notes (unticked). A Revision field, then a Signed row with its value.",
			"---\ntitle: Garden notes\nsummary: How we keep the beds watered through a dry summer.\norder: 4\nowner: Ada Reed\nreviewed: 2026-03-01\nstatus: draft\ntags: [soil, water]\nhidden: true\nhide_notes: true\nrevision: \"2\"\nsigned:\n  - by: Ada Reed\n    on: 2026-01-02\n---\nBody text.",
			560, 600, func(p *editors.MetaPanel) { p.SetExpanded(true) }),
		shotMetaPanelSized("meta-panel-form-errors",
			"The form with a missing required title and a position that is not a number: the errors under their fields",
			"The form with a red outline and message \"Title is required.\" under the Title field, whose label ends in an asterisk, and \"Use a whole or decimal number, like 3 or -1.\" under Position. Other fields are blank.",
			"---\norder: abc\n---\nBody text.",
			560, 600, func(p *editors.MetaPanel) { p.SetExpanded(true) }),
	}
}

// shotMetaPanel builds one panel scene over source, with an invented schema,
// after setup has put the panel in the state the scene shows.
func shotMetaPanel(name, desc, expect, source string, setup func(*editors.MetaPanel)) Shot {
	return shotMetaPanelSized(name, desc, expect, source, 560, 600, setup)
}

// metaShotSchema is the invented schema every panel scene uses.
func metaShotSchema() editors.MetaSchema {
	return editors.MetaSchema{Fields: []editors.MetaField{
		{Key: "title", Label: "Title", Type: editors.MetaFieldText, Required: true, Summary: true},
		{Key: "summary", Label: "Summary", Placeholder: "One sentence for search results", Type: editors.MetaFieldLongText, Wide: true},
		{Key: "weight", Aliases: []string{"order"}, Label: "Position", Help: "Lower first; blank sorts A–Z.", Type: editors.MetaFieldNumber, Summary: true},
		{Key: "owner", Label: "Owner", Type: editors.MetaFieldPerson},
		{Key: "reviewed", Label: "Reviewed", Type: editors.MetaFieldDate},
		{Key: "status", Label: "Status", Type: editors.MetaFieldChoice,
			Choices: []editors.MetaChoice{{Value: "draft", Label: "Draft"}, {Value: "final", Label: "Final"}}},
		{Key: "tags", Label: "Tags", Type: editors.MetaFieldTags, Wide: true},
		{Key: "hidden", Label: "Hide from menu", Help: "The page still exists at its link.", Type: editors.MetaFieldSwitch},
		{Key: "hide_notes", Label: "Show reviewer notes", Help: "Notes stay in the file either way.", Type: editors.MetaFieldSwitch, Invert: true},
		{Key: "revision", Label: "Revision", Type: editors.MetaFieldText, Group: "control"},
		{Key: "signed", Label: "Signed", Type: editors.MetaFieldRecord, ReadOnly: true},
	}}
}

// shotMetaPanelSized is shotMetaPanel on a canvas of w by h.
func shotMetaPanelSized(name, desc, expect, source string, w, h int, setup func(*editors.MetaPanel)) Shot {
	return Shot{
		Name: name, W: w, H: h, Desc: desc, Expect: expect,
		Make: func() core.Widget {
			ed := editors.NewEditor("meta-shot-editor", editors.MarkdownFlavor{FrontMatter: true})
			ed.Reload(source)
			p := editors.NewMetaPanel("meta-shot")
			p.SetTitle("Page settings")
			p.SetSchema(metaShotSchema())
			p.SetGroupsInUse("control")
			p.Bind(ed)
			setup(p)
			// The scene harness places a widget at its natural size, centred;
			// a panel is a full-width block, so its natural width is the canvas.
			p.SetMinSize(w-2*shotInset, 0)
			return p
		},
	}
}
