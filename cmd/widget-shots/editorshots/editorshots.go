// Package editorshots provides Editor widget shot factories for visual
// verification of proportional-font and heading-scale rendering.
package editorshots

import (
	"image"
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// shotInset mirrors cmd/widget-shots renderOneInFrame's canvas inset.
const shotInset = 8

// Shot describes one Editor variant screenshot.
type Shot struct {
	Name   string
	W, H   int
	Make   func() core.Widget
	Desc   string
	Expect string
}

// editorScene wraps an Editor so the shot harness — which has no dispatcher —
// still renders interactive embed widgets such as tables. Editor.Draw paints
// the document and records embed bounds; the embed widgets themselves are
// drawn by the dispatcher in the live app. Here we draw Editor.Children()
// right after, reproducing that pass.
type editorScene struct {
	*editors.Editor
}

func (s *editorScene) Draw(screen canvas.Surface) {
	s.Editor.Draw(screen)
	for _, c := range s.Editor.Children() {
		c.Draw(screen)
	}
}

// scene wraps e so its embedded widgets render in a static shot.
func scene(e *editors.Editor) core.Widget { return &editorScene{Editor: e} }

// twoEditorScene draws two editors side by side (a left/right pair already
// laid out) so a single shot contrasts edit vs view-only mode.
type twoEditorScene struct {
	*core.BaseWidget
	left, right *editors.Editor
}

func (s *twoEditorScene) Draw(screen canvas.Surface) {
	s.left.Draw(screen)
	s.right.Draw(screen)
}

// tableIn returns the first table widget embedded in e's document, or nil.
func tableIn(e *editors.Editor) *inputs.Tree {
	for _, leaf := range editors.LeavesInOrder(e.Doc) {
		eb, ok := leaf.(*editors.EmbedNode)
		if !ok || eb.Renderer == nil {
			continue
		}
		ie, ok := eb.Renderer.(editors.InteractiveEmbed)
		if !ok {
			continue
		}
		if t, ok := ie.Widget().(*inputs.Tree); ok {
			return t
		}
	}
	return nil
}

// All returns every Editor shot in stable order.
func All() []Shot {
	return append([]Shot{
		shotPlainText(),
		shotMarkdownBody(),
		shotH1Heading(),
		shotH2Heading(),
		shotH3Heading(),
		shotMixedHeadingAndBody(),
		shotInlineCode(),
		shotInlineCodeWrapped(),
		shotCodeBlock(),
		shotCodeSharedLook("editor-code-shared-look"),
		shotEmptyEditor(),
		shotLongParagraphWrapped(),
		shotMarkdownWithEmphasis(),
		shotUnorderedList(),
		shotNestedList(),
		shotOrderedList(),
		shotCheckboxList(),
		shotTable(),
		shotTableCellCursor(),
		shotTableCellEditing(),
		shotToolbar(),
		shotToolbarActive(),
		shotSuggestions(),
		shotComparison(),
		shotMultilineSelection(),
		shotBlockSpacing(),
		shotViewOnlyVsEdit(),
		shotLinkDialog(),
		shotImageDialog(),
		shotImageDialogInlineData(),
	}, append(append(metaPanelShots(), diagnosticsPillShots()...), symbolPickerShots()...)...)
}

// shotViewOnlyVsEdit contrasts the editor's two chrome variants, both read-only
// so only the Variant differs: left is theme.EditorField (an outlined
// form-control box — a read-only field is still a field), right is
// theme.EditorPage (the borderless "reading" style that renders like a web
// page). Editable governs the caret, never the chrome; both stay selectable
// and copyable.
func shotViewOnlyVsEdit() Shot {
	src := "# Release Notes\n" +
		"The editor renders the same document two ways.\n" +
		"- Field keeps its outlined box.\n" +
		"- Page reads like a page."
	const w, h = 760, 560
	const eh = 220
	gap := theme.Active().Tokens.Space(4)
	ew := (w - 2*shotInset - gap) / 2
	return Shot{
		Name: "editor-view-only-vs-edit", W: w, H: h,
		Desc:   "Same read-only markdown in both chrome variants: Field (left, outlined box) and Page (right, borderless web-page look)",
		Expect: "Left editor has a visible 1px outlined border even though it is read-only; right editor has no border or focus ring and blends into the page. Text content is identical.",
		Make: func() core.Widget {
			left := editors.NewEditorFromSource("edit", src, editors.MarkdownFlavor{})
			left.SetEditable(false)
			left.Layout(render.Rect{X: shotInset, Y: shotInset, W: ew, H: eh})
			right := editors.NewEditorFromSource("view", src, editors.MarkdownFlavor{})
			right.SetEditable(false)
			right.SetVariant(theme.EditorPage)
			right.Layout(render.Rect{X: shotInset + ew + gap, Y: shotInset, W: ew, H: eh})
			return &twoEditorScene{BaseWidget: core.NewBaseWidget("view-vs-edit"), left: left, right: right}
		},
	}
}

// ── shot factories ────────────────────────────────────────────────────────

func shotPlainText() Shot {
	return Shot{
		Name: "editor-plaintext", W: 760, H: 560,
		Desc:   "Plain text in monospace flavor (fixed-width grid)",
		Expect: "Text rendered in monospace, cursor is a thin vertical line, character spacing is uniform",
		Make: func() core.Widget {
			e := editors.NewEditorFromSource("e", "Hello world this is plain text", editors.PlainTextFlavor{})
			e.Layout(render.Rect{X: 0, Y: 0, W: 380, H: 180})
			return e
		},
	}
}

func shotMarkdownBody() Shot {
	return Shot{
		Name: "editor-markdown-body", W: 760, H: 560,
		Desc:   "Markdown body text (proportional flavor, no heading)",
		Expect: "Text rendered in proportional serif face, variable character width ('i' narrow, 'W' wide), smooth natural spacing",
		Make: func() core.Widget {
			e := editors.NewEditorFromSource("e", "The quick brown fox jumps over the lazy dog", editors.MarkdownFlavor{})
			e.Layout(render.Rect{X: 0, Y: 0, W: 380, H: 180})
			return e
		},
	}
}

func shotH1Heading() Shot {
	return Shot{
		Name: "editor-h1-heading", W: 760, H: 560,
		Desc:   "Markdown H1 heading sandwiched between two paragraphs of body text — shows the extra air above and below the heading",
		Expect: "Body line, then a clear vertical gap, then the 1.6× heading, then another clear gap, then another body line. The heading has visibly more breathing room above and below than the paragraphs do between themselves.",
		Make: func() core.Widget {
			src := "A short intro paragraph above the heading.\n" +
				"# Large Heading Text\n" +
				"A short outro paragraph after the heading."
			e := editors.NewEditorFromSource("e", src, editors.MarkdownFlavor{})
			e.Layout(render.Rect{X: 0, Y: 0, W: 380, H: 220})
			return e
		},
	}
}

func shotH2Heading() Shot {
	return Shot{
		Name: "editor-h2-heading", W: 760, H: 560,
		Desc:   "Markdown H2 heading sandwiched between two paragraphs of body text — shows the extra air above and below the heading",
		Expect: "Body line, vertical gap, 1.35× heading, vertical gap, body line. Heading air is visible on both sides; spacing is smaller than H1 but unmistakable.",
		Make: func() core.Widget {
			src := "A short intro paragraph above the heading.\n" +
				"## Medium Heading\n" +
				"A short outro paragraph after the heading."
			e := editors.NewEditorFromSource("e", src, editors.MarkdownFlavor{})
			e.Layout(render.Rect{X: 0, Y: 0, W: 380, H: 200})
			return e
		},
	}
}

func shotH3Heading() Shot {
	return Shot{
		Name: "editor-h3-heading", W: 760, H: 560,
		Desc:   "Markdown H3 heading sandwiched between two paragraphs of body text — shows the extra air above and below the heading",
		Expect: "Body line, gap, 1.15× heading, gap, body line. The heading is only slightly larger than body but still gets the proper top/bottom margins.",
		Make: func() core.Widget {
			src := "A short intro paragraph above the heading.\n" +
				"### Small Heading\n" +
				"A short outro paragraph after the heading."
			e := editors.NewEditorFromSource("e", src, editors.MarkdownFlavor{})
			e.Layout(render.Rect{X: 0, Y: 0, W: 380, H: 200})
			return e
		},
	}
}

func shotMixedHeadingAndBody() Shot {
	return Shot{
		Name: "editor-mixed-heading-body", W: 760, H: 560,
		Desc:   "Markdown with an H2 heading framed by intro and outro paragraphs — the canonical 'how does this header sit in flowing prose' shot",
		Expect: "Three blocks stacked vertically: intro paragraph, H2 heading with visible air above and below, outro paragraph. The heading sits with more room than the paragraphs use between themselves.",
		Make: func() core.Widget {
			src := "Before the heading sits a regular paragraph of body text.\n" +
				"## Main Title\n" +
				"After the heading sits another paragraph of body text."
			e := editors.NewEditorFromSource("e", src, editors.MarkdownFlavor{})
			e.Layout(render.Rect{X: 0, Y: 0, W: 380, H: 220})
			return e
		},
	}
}

func shotInlineCode() Shot {
	return Shot{
		Name: "editor-inline-code", W: 760, H: 560,
		Desc:   "Markdown text with inline code span (the Code role's face and colour on the shared code chip)",
		Expect: "Body text in proportional face; the `inline code` portion is in the Code role's monospace face and colour on a chip with the shared code fill (EditorStyles.CodeBackground, SurfaceHighest by default) and the shared OutlineVariant hairline.",
		Make: func() core.Widget {
			e := editors.NewEditorFromSource("e", "Use the `fmt.Println()` function in Go", editors.MarkdownFlavor{})
			e.Layout(render.Rect{X: 0, Y: 0, W: 380, H: 180})
			return e
		},
	}
}

func shotInlineCodeWrapped() Shot {
	return Shot{
		Name: "editor-inline-code-wrapped", W: 760, H: 560,
		Desc:   "An inline code span that spans a SOURCE line break inside a list item — the CLAUDE.md `**requires:** / **ensures:** / **on:**` case (open backtick on one line, close on the next).",
		Expect: "The code span renders monospace on its chip with evenly-spaced glyphs and NO overlapping/struck text — the source newline inside the span is collapsed to a space, not a hard line break that overlaps the next line.",
		Make: func() core.Widget {
			// The code span spans a source line break (as in CLAUDE.md): open
			// backtick on one line, close on the next. The parser must collapse
			// that newline to a space, else text.Draw hard-breaks mid-run and
			// the tail overlaps the following line.
			e := editors.NewEditorFromSource("e",
				"- `**invariant:**` lines required on every exported stateful type.\n  Functions get a one-line summary — no `**requires:** /\n  **ensures:** / **on:**` blocks.",
				editors.MarkdownFlavor{})
			e.Layout(render.Rect{X: 0, Y: 0, W: 420, H: 170})
			return e
		},
	}
}

func shotCodeBlock() Shot {
	return Shot{
		Name: "editor-code-block", W: 760, H: 560,
		Desc:   "Fenced ```go block — header band with the language chip over a divider, in the shared code fill and border.",
		Expect: "Rounded block with the same fill and OutlineVariant hairline as an inline code chip; a header strip showing a 'go' chip above a divider; Go below in the Code role's face.",
		Make: func() core.Widget {
			e := editors.NewEditorFromSource("e",
				"```go\nfunc greet(name string) string {\n    return \"hi, \" + name\n}\n```",
				editors.MarkdownFlavor{})
			e.Layout(render.Rect{X: 0, Y: 0, W: 440, H: 200})
			return e
		},
	}
}

// shotCodeSharedLook puts an inline code span and a fenced block in one
// document, so the shared look — same fill, same border, same Code-role text —
// is visible side by side. The dark look comes from widget-shots -dark, which
// writes the -dark file for this scene.
func shotCodeSharedLook(name string) Shot {
	return Shot{
		Name: name, W: 760, H: 560,
		Desc:   "Inline `code` chip and a fenced block in one document.",
		Expect: "The inline chip and the code block share one background, one hairline border and one text colour (the Code role's); only geometry differs — a cap-height chip inside prose versus a padded block with a header band.",
		Make: func() core.Widget {
			e := editors.NewEditorFromSource("e",
				"Call `fmt.Println()` from Go:\n\n```go\nfunc greet(name string) string {\n    return \"hi, \" + name\n}\n```",
				editors.MarkdownFlavor{})
			e.Layout(render.Rect{X: 0, Y: 0, W: 440, H: 240})
			return scene(e)
		},
	}
}

func shotEmptyEditor() Shot {
	return Shot{
		Name: "editor-empty", W: 760, H: 560,
		Desc:   "Empty markdown editor (proportional flavor)",
		Expect: "Blank canvas with cursor visible at top-left, proportional baseline established",
		Make: func() core.Widget {
			e := editors.NewEditorFromSource("e", "", editors.MarkdownFlavor{})
			e.Layout(render.Rect{X: 0, Y: 0, W: 380, H: 180})
			return e
		},
	}
}

func shotLongParagraphWrapped() Shot {
	return Shot{
		Name: "editor-wrapped-paragraph", W: 760, H: 560,
		Desc:   "Long markdown paragraph that wraps across multiple lines",
		Expect: "Text wraps naturally in proportional face, wrapped lines are aligned and readable, variable character widths visible",
		Make: func() core.Widget {
			e := editors.NewEditorFromSource("e",
				"The quick brown fox jumps over the lazy dog again and again to demonstrate how proportional text wraps at the edge.",
				editors.MarkdownFlavor{})
			e.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 220})
			return e
		},
	}
}

func shotMarkdownWithEmphasis() Shot {
	return Shot{
		Name: "editor-markdown-emphasis", W: 760, H: 560,
		Desc:   "Markdown with bold and italic text",
		Expect: "Body text in proportional face, **bold** text darker/heavier, *italic* text slanted, emphasis visible without monospace interference",
		Make: func() core.Widget {
			e := editors.NewEditorFromSource("e",
				"This is **bold text** and this is *italic text* in markdown.",
				editors.MarkdownFlavor{})
			e.Layout(render.Rect{X: 0, Y: 0, W: 380, H: 180})
			return e
		},
	}
}

func shotUnorderedList() Shot {
	return Shot{
		Name: "editor-unordered-list", W: 760, H: 560,
		Desc:   "Markdown unordered list framed by paragraphs above and below — shows both the lead-in and the trailing air around the list block",
		Expect: "Intro paragraph, vertical gap, three bullet items stacked tight (no inter-item gap), another vertical gap, outro paragraph. List margins are visible above the first bullet and below the last.",
		Make: func() core.Widget {
			src := "Things to pack for the trip:\n\n" +
				"- First item\n- Second item\n- Third item with longer text\n\n" +
				"That should cover everything we need."
			e := editors.NewEditorFromSource("e", src, editors.MarkdownFlavor{})
			e.Layout(render.Rect{X: 0, Y: 0, W: 380, H: 260})
			return e
		},
	}
}

func shotNestedList() Shot {
	return Shot{
		Name: "editor-nested-list", W: 760, H: 560,
		Desc:   "Markdown list with sub-bullets (Tab-indented items) framed by paragraphs above and below — verifies nested ListNode rendering: each level steps right by one indent, with the sub-bullet marker sitting under its parent's text.",
		Expect: "Intro paragraph, vertical gap, two top-level bullets. The first has two sub-bullets indented one step (marker under the parent text, sub-text indented further); the second sub-bullet has its own deeper sub-bullet. Markers stay aligned per level. Another vertical gap, then the outro paragraph.",
		Make: func() core.Widget {
			src := "Grocery list for the week:\n\n" +
				"- Fruit\n  - Apple\n  - Citrus\n    - Lemon\n- Vegetables\n\n" +
				"Grab the dairy on the way home."
			e := editors.NewEditorFromSource("e", src, editors.MarkdownFlavor{})
			e.Layout(render.Rect{X: 0, Y: 0, W: 380, H: 220})
			return e
		},
	}
}

func shotOrderedList() Shot {
	return Shot{
		Name: "editor-ordered-list", W: 760, H: 560,
		Desc:   "Markdown ordered list framed by paragraphs above and below — shows both the lead-in and the trailing air around the list block",
		Expect: "Intro paragraph, vertical gap, three numbered items stacked tight (no inter-item gap), another vertical gap, outro paragraph. List margins are visible above the first item and below the last.",
		Make: func() core.Widget {
			src := "Follow these steps in order:\n\n" +
				"1. First step\n2. Second step\n3. Third step with longer text\n\n" +
				"Repeat the loop until the build is green."
			e := editors.NewEditorFromSource("e", src, editors.MarkdownFlavor{})
			e.Layout(render.Rect{X: 0, Y: 0, W: 380, H: 260})
			return e
		},
	}
}

func shotCheckboxList() Shot {
	return Shot{
		Name: "editor-checkbox-list", W: 760, H: 560,
		Desc:   "Markdown checkbox list framed by paragraphs above and below — shows both the lead-in and the trailing air around the checkbox block",
		Expect: "Intro paragraph, vertical gap, four checkbox items stacked tight (no inter-item gap), another vertical gap, outro paragraph. Checked items show a filled M3 box; unchecked items show a thin outline.",
		Make: func() core.Widget {
			src := "Release checklist for this sprint:\n\n" +
				"- [x] Completed task\n- [ ] Pending task\n" +
				"- [x] Another done item\n- [ ] Still to do\n\n" +
				"Sign off once everything above is green."
			e := editors.NewEditorFromSource("e", src, editors.MarkdownFlavor{})
			e.Layout(render.Rect{X: 0, Y: 0, W: 380, H: 280})
			return e
		},
	}
}

func shotTable() Shot {
	return Shot{
		Name: "editor-table", W: 760, H: 560,
		Desc:   "Markdown pipe table embedded below a paragraph of body text",
		Expect: "A line of body text, then a inputs.Tree data grid below it — header row with column titles, two body rows, the Score column right-aligned, a '+ Add row' strip beneath. The grid fits inside the editor's width without spanning past it.",
		Make: func() core.Widget {
			src := "Quarterly results are summarized in the table below:\n" +
				"| Name | Role | Score |\n" +
				"| --- | --- | ---: |\n" +
				"| Alice | Engineer | 92 |\n" +
				"| Bob | Designer | 87 |"
			e := editors.NewEditorFromSource("e", src, editors.MarkdownFlavor{})
			e.Layout(render.Rect{X: 0, Y: 0, W: 460, H: 240})
			return scene(e)
		},
	}
}

func shotTableCellCursor() Shot {
	return Shot{
		Name: "editor-table-cell-cursor", W: 760, H: 560,
		Desc:   "Table embed with the grid cell cursor parked on a body cell",
		Expect: "The table grid with a 2px Primary-coloured outline framing one body cell (row 2, 'Designer') — the grid-edit cell cursor. No text caret (the cell is not being edited).",
		Make: func() core.Widget {
			src := "Click a cell to move the grid cursor:\n" +
				"| Name | Role |\n| --- | --- |\n" +
				"| Alice | Engineer |\n| Bob | Designer |"
			e := editors.NewEditorFromSource("e", src, editors.MarkdownFlavor{})
			e.Layout(render.Rect{X: 0, Y: 0, W: 460, H: 220})
			if t := tableIn(e); t != nil {
				t.SetCellCursor(1, 1) // body row 2, "Designer"
			}
			return scene(e)
		},
	}
}

func shotTableCellEditing() Shot {
	return Shot{
		Name: "editor-table-cell-editing", W: 760, H: 560,
		Desc:   "Table embed with one cell mid-edit (type-to-edit), text caret visible",
		Expect: "One body cell shows in-progress edited text ('Mgr') with the text caret bar visible immediately after the last character — the caret is not clipped at the cell edge.",
		Make: func() core.Widget {
			src := "Type into a cell to edit it:\n" +
				"| Name | Role |\n| --- | --- |\n" +
				"| Alice | Engineer |\n| Bob | Designer |"
			e := editors.NewEditorFromSource("e", src, editors.MarkdownFlavor{})
			e.Layout(render.Rect{X: 0, Y: 0, W: 460, H: 220})
			if t := tableIn(e); t != nil {
				t.SetCellCursor(0, 1) // "Engineer"
				for _, r := range "Mgr" {
					t.OnTextInput(r) // type-to-edit replaces the cell
				}
			}
			return scene(e)
		},
	}
}

func shotToolbar() Shot {
	return Shot{
		Name: "editor-toolbar", W: 900, H: 560,
		Desc:   "The current editor toolbar — markdown flavor commands as rendered today (analysis baseline)",
		Expect: "A row of buttons covering Save / Undo / Redo / Bold / Italic / Underline / Code / Strike / Normal text / Bullet list / Numbered list / Checkbox / Quote / Code block / Horizontal rule / Image / Link / Table / Emoji and icons, on one bar, a vertical divider between groups.",
		Make: func() core.Widget {
			e := editors.NewEditorFromSource("e", "hello", editors.MarkdownFlavor{})
			e.OnSave = func(string, string) {} // surface the Save button
			t := editors.NewEditorToolbar(e)
			t.Layout(render.Rect{X: 0, Y: 0, W: 820, H: 28})
			return t
		},
	}
}

// shotToolbarActive renders the redesigned toolbar with a live toggle
// selected: the caret is parked inside a bold run, so the Bold command polls
// active and shows M3's selected treatment — a filled Primary-container pill
// behind the glyph — while every other command stays flat and transparent.
func shotToolbarActive() Shot {
	return Shot{
		Name: "editor-toolbar-active", W: 900, H: 560,
		Desc:   "The redesigned editor toolbar with a live selected toggle — the caret sits in a bold run so Bold shows the filled Primary-container pill; the rest stay flat/transparent.",
		Expect: "Flat, boxless icon buttons on a raised bar. The Bold button is filled with a rounded neutral selected-surface pill with its glyph in OnSurface — the selected state. The block-type control is an inset outlined box on the lighter Surface tone (label reflects the caret's block, e.g. Normal text). Save/Undo/Redo read disabled.",
		Make: func() core.Widget {
			e := editors.NewEditorFromSource("e", "**bold** and more text", editors.MarkdownFlavor{})
			e.OnSave = func(string, string) {} // surface the Save button
			// Park the caret inside the bold run so the Bold toggle polls active.
			for _, leaf := range editors.LeavesInOrder(e.Doc) {
				if on, _ := leaf.Attr("bold").(bool); on {
					p := editors.Position{NodeID: leaf.NodeID(), Offset: 1}
					e.Selection = editors.Range{Anchor: p, Focus: p}
					break
				}
			}
			t := editors.NewEditorToolbar(e)
			t.Layout(render.Rect{X: 0, Y: 0, W: 780, H: 28})
			t.Update() // poll IsActive → Bold flips to the checked pill
			return t
		},
	}
}

// shotSuggestions renders a document two people have suggested changes to, under
// a toolbar with the mode button.
func shotSuggestions() Shot {
	return Shot{
		Name: "editor-suggestions", W: 760, H: 560,
		Desc:   "Pending suggested edits in the text, with the Editing / Suggesting button in the toolbar",
		Expect: "The toolbar starts with a menu button that says Suggesting. In the text \"upright and \" is struck through on a red wash, \"in the dark \" is underlined on a green wash, a bold word \"cold\" stands as a struck copy and an underlined bold one, and a new paragraph under the last item is underlined whole. In a grey copy of the picture the struck and the underlined runs still differ.",
		Make: func() core.Widget {
			box := core.NewBaseWidget("suggestions")
			box.SetLayout(layout.NewVerticalLayout(0))
			e := editors.NewEditorFromSource("e", "## Storage\n\nStore the sample upright and sealed until testing. Keep it cold at all times.\n\n- Label the tube\n- Close the box", editors.MarkdownFlavor{})
			e.SetVariant(theme.EditorPage)
			at := func(text string, off int) editors.Position {
				for _, l := range editors.LeavesInOrder(e.Doc) {
					if i := strings.Index(l.Text(), text); i >= 0 {
						return editors.Position{NodeID: l.NodeID(), Offset: len([]rune(l.Text()[:i])) + off}
					}
				}
				return editors.FirstPosition(e.Doc)
			}
			over := func(text string) editors.Range { return editors.Range{Anchor: at(text, 0), Focus: at(text, len(text))} }
			e.Author, e.Suggesting = "ana", true
			e.DeleteRange(over("upright and "))
			e.InsertText(at("until", 0), "in the dark ")
			e.Selection = over("cold")
			e.ToggleMark("bold")
			e.SplitNode(at(" box", len(" box")))
			e.InsertText(e.Selection.Focus, "Write the time on it")
			e.GoToSuggestion(e.Suggestions()[0].ID())
			e.Selection.Anchor = e.Selection.Focus
			t := editors.NewUnboundEditorToolbar("e_toolbar")
			t.PrefixCommands = []editors.Command{editors.SuggestModeCommand()}
			t.SetEditor(e)
			box.AddChild(t)
			box.AddChild(e)
			box.Layout(render.Rect{W: 960, H: 380})
			t.Update()
			return box
		},
	}
}

func shotBlockSpacing() Shot {
	return Shot{
		Name: "editor-block-spacing", W: 760, H: 560,
		Desc:   "Block spacing showcase — heading, body paragraph, bullet list, body paragraph, table, body paragraph all in one editor; vertical air between blocks scales with the block's role",
		Expect: "Each block has visible breathing room above and below: the H1 heading has extra space below before the body paragraph; the bullet list has air above its first item and below its last; the table has the largest gap on both sides. Adjacent bullet items stack tight (no inter-item gap). Spacing visibly distinguishes block transitions.",
		Make: func() core.Widget {
			src := "# Trip Planning\n\n" +
				"Quick notes before we leave for the weekend.\n\n" +
				"- Pack a tent\n- Pack a sleeping bag\n- Pack the stove\n\n" +
				"Here are the headcounts by role:\n\n" +
				"| Name | Role |\n| --- | --- |\n| Alice | Driver |\n| Bob | Cook |\n\n" +
				"That should be everything for now."
			e := editors.NewEditorFromSource("e", src, editors.MarkdownFlavor{})
			e.Layout(render.Rect{X: 0, Y: 0, W: 460, H: 540})
			return scene(e)
		},
	}
}

func shotMultilineSelection() Shot {
	return Shot{
		Name: "editor-multiline-selection", W: 760, H: 560,
		Desc:   "Markdown text with a multiline selection highlight, framed by an unhighlighted paragraph above and below — shows that the selection band tints only the selected lines without bleeding into surrounding blocks",
		Expect: "Top paragraph unhighlighted, then three lines with selection background spanning partial→full→partial widths, then bottom paragraph unhighlighted. Text colour inside the highlight stays the same as outside — the selection only tints the background, never overrides the glyph colour.",
		Make: func() core.Widget {
			src := "An unhighlighted intro paragraph above the selection.\n" +
				"This is the first line of text.\n" +
				"This is the second line.\n" +
				"This is the third line here.\n" +
				"An unhighlighted outro paragraph below the selection."
			e := editors.NewEditorFromSource("e", src, editors.MarkdownFlavor{})
			e.Layout(render.Rect{X: 0, Y: 0, W: 380, H: 300})

			// Select from partway through line 2 (the first of the three middle
			// lines) to partway through line 4. Each line is a separate
			// paragraph, so the selection crosses paragraph boundaries.
			leaves := editors.LeavesInOrder(e.Doc)
			if len(leaves) >= 4 {
				e.Selection = editors.Range{
					Anchor: editors.Position{NodeID: leaves[1].NodeID(), Offset: 10},
					Focus:  editors.Position{NodeID: leaves[3].NodeID(), Offset: 15},
				}
			} else if len(leaves) >= 1 {
				n := leaves[0].RuneCount()
				if n > 10 {
					e.Selection = editors.Range{
						Anchor: editors.Position{NodeID: leaves[0].NodeID(), Offset: 5},
						Focus:  editors.Position{NodeID: leaves[0].NodeID(), Offset: n - 5},
					}
				}
			}
			return e
		},
	}
}

// linkDialogScene draws an editor with its link dialog open above it. It is
// deliberately not an overlay.Overlay: the dialog is drawn once here, after
// the editor, the way newPickerScene stages a modal against the full canvas.
type linkDialogScene struct {
	*core.BaseWidget
	editor *editors.Editor
	dialog *dialogs.Dialog
	w, h   int
}

func (s *linkDialogScene) Measure(render.Constraints) render.Size {
	return render.Size{W: s.w - 2*shotInset, H: s.h - 2*shotInset}
}

// Layout opens the dialog on the inset area rather than the full canvas: a
// modal scrim sized to the canvas would reach its edge, and this scene has no
// edge-backlog entry to excuse that.
func (s *linkDialogScene) Layout(render.Rect) {
	iw, ih := s.w-2*shotInset, s.h-2*shotInset
	s.editor.Layout(render.Rect{X: shotInset, Y: shotInset, W: iw, H: ih})
	// OpenLinkDialog sized the modal from the editor's root bounds; re-show it
	// at the inset size so it matches the layer Draw blits it from.
	s.dialog.Show(iw, ih)
}

func (s *linkDialogScene) Draw(screen canvas.Surface) {
	s.editor.Draw(screen)
	// The modal paints into a layer the size of the inset area, then lands at
	// the inset like any other subject. The harness has no dispatcher, so the
	// dialog is drawn by hand.
	iw, ih := s.w-2*shotInset, s.h-2*shotInset
	layer := screen.NewLayer(iw, ih)
	s.dialog.DrawOverlay(layer)
	screen.DrawSurface(layer, image.Pt(shotInset, shotInset))
}

// fakeLinkSource is the shot's host: it offers two pages and flags the
// document's own target (which is not among them) as missing, so both the
// suggestions and the notice show.
type fakeLinkSource struct{ targets []editors.LinkSuggestion }

func (f fakeLinkSource) SuggestLinks(query string, limit int) []editors.LinkSuggestion {
	var out []editors.LinkSuggestion
	for _, s := range f.targets {
		if len(out) >= limit {
			break
		}
		if query == "" || strings.Contains(s.Target, query) || strings.Contains(s.Title, query) {
			out = append(out, s)
		}
	}
	return out
}

func (f fakeLinkSource) CheckLink(target string) string {
	for _, s := range f.targets {
		if s.Target == target {
			return ""
		}
	}
	return "No page at " + target
}

// shotComparison shows two versions of a document as one.
func shotComparison() Shot {
	const w, h = 640, 740
	was := "---\ntitle: Harbour\nversion: 1\n---\n# Harbour\n\nKeep the lamp lit until morning.\n\nThe old pier is closed.\n\n- ropes\n- two buoys\n\n" +
		"| Boat | Berth |\n| --- | --- |\n| Heron | 12 |\n| Gull | 14 |\n| Tern | 15 |\n"
	now := "---\ntitle: Harbour\nversion: 2\n---\n# Harbour\n\nKeep the lamp **clean** and lit until morning.\n\nEvery boat needs an anchor.\n\n- ropes\n- two red buoys\n- a ladder\n\n" +
		"| Boat | Berth |\n| --- | --- |\n| Heron | 13 |\n| Gull | 14 |\n\n---\n"
	return Shot{
		Name: "editor-comparison", W: w, H: h,
		Desc:   "ShowComparison of two versions of a document with metadata, text, a list, a table and a rule.",
		Expect: "One read-only document: what only the new version has underlined on a green wash, what only the old one has struck through on a red wash ahead of it. The metadata's changed line is a code block with - and + lines, only the changed cell and the removed row of the table are marked, and the new rule stands on green beside a bar with a plus.",
		Make: func() core.Widget {
			e := editors.NewEditor("e", editors.MarkdownFlavor{FrontMatter: true})
			e.SetVariant(theme.EditorPage)
			e.ShowComparison(was, now, editors.ComparisonOptions{})
			return scene(e)
		},
	}
}

// shotLinkDialog shows the link dialog on a caret inside a link, with the
// host flagging the target as broken.
func shotLinkDialog() Shot {
	const w, h = 760, 560
	return Shot{
		Name: "editor-link-dialog", W: w, H: h,
		Desc:   "The link dialog open on a caret inside a markdown link: Text and Link to fields prefilled, a broken-target notice, and the Remove / Open / Cancel / Apply buttons.",
		Expect: "A centred modal over the editor with Text 'setup guide' and Link to '/guides/setup/', a warning notice reading 'No page at /guides/setup/', and Apply enabled despite it (a broken target never blocks Apply). The editor behind shows 'See the setup guide first.' with the link underlined.",
		Make: func() core.Widget {
			src := fakeLinkSource{targets: []editors.LinkSuggestion{
				{Target: "/guides/install/", Title: "Install"},
				{Target: "/guides/deploy/", Title: "Deploy"},
			}}
			e := editors.NewEditorFromSource("e", "See the [setup guide](/guides/setup/) first.", editors.MarkdownFlavor{Links: src})
			// CanLink refuses a read-only editor, so the dialog would never open.
			e.SetEditable(true)
			e.Layout(render.Rect{X: shotInset, Y: shotInset, W: w - 2*shotInset, H: h - 2*shotInset})
			for _, leaf := range editors.LeavesInOrder(e.Doc) {
				if u, _ := leaf.Attr("linkURL").(string); u != "" {
					p := editors.Position{NodeID: leaf.NodeID(), Offset: 1}
					e.Selection = editors.Range{Anchor: p, Focus: p}
					break
				}
			}
			// The harness has no dispatcher, so PushOverlay would drop the
			// dialog; give Make a throwaway one with an overlay layer to catch it.
			d := dispatch.NewDispatcher()
			d.AttachOverlayLayer(overlay.NewLayer())
			prev := dispatch.SetActiveDispatcher(d)
			opened := e.OpenLinkDialog()
			var modal *dialogs.Dialog
			for _, o := range overlay.Widgets() {
				if dlg, ok := o.(*dialogs.Dialog); ok {
					modal = dlg
				}
			}
			dispatch.SetActiveDispatcher(prev)
			if !opened || modal == nil {
				panic("editor-link-dialog: the link dialog did not open on the caret inside the link")
			}
			return &linkDialogScene{
				BaseWidget: core.NewBaseWidget("editor-link-dialog_scene"),
				editor:     e,
				dialog:     modal,
				w:          w, h: h,
			}
		},
	}
}

// fakeImageHost is the image dialog shot's host: it offers the page's own
// images folder and the shared one, and says the image may be renamed.
type fakeImageHost struct{}

func (fakeImageHost) ImageFolders() []editors.ImageFolder {
	return []editors.ImageFolder{
		{Label: "This page", Prefix: "images/"},
		{Label: "Shared", Prefix: "/images/"},
	}
}

func (fakeImageHost) ImageRenamable(string) bool { return true }

func (fakeImageHost) ImageMissing(string) bool { return false }

// shotImageDialog shows the image dialog open on an image with a width title,
// the host offering two locations and allowing a rename.
func shotImageDialog() Shot {
	const w, h = 760, 560
	return Shot{
		Name: "editor-image-dialog", W: w, H: h,
		Desc:   "The image dialog open on ![Logo](images/logo.png \"width=120\"): Alt text, File name, Location and Width fields prefilled, with the Cancel / Apply footer.",
		Expect: "A centred modal titled Image over the editor. Alt text reads Logo, File name reads logo.png, Location reads This page, Width (px) reads 120. Apply is enabled; no notice shows (the host reports the image present). The editor behind shows the image paragraph.",
		Make: func() core.Widget {
			e := editors.NewEditorFromSource("e", "![Logo](images/logo.png \"width=120\")", editors.MarkdownFlavor{})
			e.SetEditable(true)
			e.ImageDialogHost = fakeImageHost{}
			e.Layout(render.Rect{X: shotInset, Y: shotInset, W: w - 2*shotInset, H: h - 2*shotInset})
			var imageID string
			for _, leaf := range editors.LeavesInOrder(e.Doc) {
				if eb, ok := leaf.(*editors.EmbedNode); ok && eb.Kind() == "image" {
					imageID = eb.NodeID()
					break
				}
			}
			// The harness has no dispatcher, so PushOverlay would drop the
			// dialog; give Make a throwaway one with an overlay layer to catch it.
			d := dispatch.NewDispatcher()
			d.AttachOverlayLayer(overlay.NewLayer())
			prev := dispatch.SetActiveDispatcher(d)
			opened := e.OpenImageDialog(imageID)
			var modal *dialogs.Dialog
			for _, o := range overlay.Widgets() {
				if dlg, ok := o.(*dialogs.Dialog); ok {
					modal = dlg
				}
			}
			dispatch.SetActiveDispatcher(prev)
			if !opened || modal == nil {
				panic("editor-image-dialog: the image dialog did not open on the image")
			}
			return &linkDialogScene{
				BaseWidget: core.NewBaseWidget("editor-image-dialog_scene"),
				editor:     e,
				dialog:     modal,
				w:          w, h: h,
			}
		},
	}
}

// png1x1DataImage is a valid 1x1 PNG as a data address: the inline image the
// image-dialog-inline-data shot opens on, so the notice offers "Store as a
// file".
const png1x1DataImage = "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII="

// shotImageDialogInlineData shows the image dialog open on an image stored
// inside the page as base64, with OnInsertImage wired: the notice reads
// "This image is stored inside the page." and offers the "Store as a file"
// action.
func shotImageDialogInlineData() Shot {
	const w, h = 760, 560
	return Shot{
		Name: "editor-image-dialog-inline-data", W: w, H: h,
		Desc:   "The image dialog open on ![Chart](data:image/png;base64,…): the inline-image notice with its Store as a file action, over the address field.",
		Expect: "A centred modal titled Image. The notice reads This image is stored inside the page. with a Store as a file action button. The Address field shows the data address head. No file name, Location or width field is editable against the scheme address; Cancel and Apply sit in the footer.",
		Make: func() core.Widget {
			e := editors.NewEditorFromSource("e", "![Chart]("+png1x1DataImage+")", editors.MarkdownFlavor{})
			e.SetEditable(true)
			e.ImageDialogHost = fakeImageHost{}
			e.OnInsertImage = func([]byte, string) (string, error) {
				return "images/chart.png", nil
			}
			e.Layout(render.Rect{X: shotInset, Y: shotInset, W: w - 2*shotInset, H: h - 2*shotInset})
			var imageID string
			for _, leaf := range editors.LeavesInOrder(e.Doc) {
				if eb, ok := leaf.(*editors.EmbedNode); ok && eb.Kind() == "image" {
					imageID = eb.NodeID()
					break
				}
			}
			// The harness has no dispatcher, so PushOverlay would drop the
			// dialog; give Make a throwaway one with an overlay layer to catch it.
			d := dispatch.NewDispatcher()
			d.AttachOverlayLayer(overlay.NewLayer())
			prev := dispatch.SetActiveDispatcher(d)
			opened := e.OpenImageDialog(imageID)
			var modal *dialogs.Dialog
			for _, o := range overlay.Widgets() {
				if dlg, ok := o.(*dialogs.Dialog); ok {
					modal = dlg
				}
			}
			dispatch.SetActiveDispatcher(prev)
			if !opened || modal == nil {
				panic("editor-image-dialog-inline-data: the image dialog did not open on the image")
			}
			return &linkDialogScene{
				BaseWidget: core.NewBaseWidget("editor-image-dialog-inline-data_scene"),
				editor:     e,
				dialog:     modal,
				w:          w, h: h,
			}
		},
	}
}
