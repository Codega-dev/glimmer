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
	}
}

// shotMetaPanel builds one panel scene over source, with an invented schema,
// after setup has put the panel in the state the scene shows.
func shotMetaPanel(name, desc, expect, source string, setup func(*editors.MetaPanel)) Shot {
	const w, h = 560, 320
	return Shot{
		Name: name, W: w, H: h, Desc: desc, Expect: expect,
		Make: func() core.Widget {
			ed := editors.NewEditor("meta-shot-editor", editors.MarkdownFlavor{FrontMatter: true})
			ed.Reload(source)
			p := editors.NewMetaPanel("meta-shot")
			p.SetTitle("Page settings")
			p.SetSchema(editors.MetaSchema{Fields: []editors.MetaField{
				{Key: "title", Label: "Title", Type: editors.MetaFieldText, Required: true, Summary: true},
				{Key: "weight", Aliases: []string{"order"}, Label: "Position", Type: editors.MetaFieldNumber, Summary: true},
				{Key: "signed", Label: "Signed", Type: editors.MetaFieldRecord, ReadOnly: true},
			}})
			p.Bind(ed)
			setup(p)
			// The scene harness places a widget at its natural size, centred;
			// a panel is a full-width block, so its natural width is the canvas.
			p.SetMinSize(w-2*shotInset, 0)
			return p
		},
	}
}
