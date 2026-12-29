# Editor widget — proportional-font visual verification

Each section pairs a PNG in `docs/shots/` with the rendering variant being tested.
Inspect each screenshot and flag any whose **Expect** description does not match
the rendered image. Pay particular attention to:

- **Character spacing:** proportional faces show variable widths (i < W), monospace shows uniform widths
- **Heading scales:** H1 ≈1.6×, H2 ≈1.35×, H3 ≈1.15× relative to body text
- **Inline code:** spans with `code` attr stay monospace even inside proportional text
- **Cursor alignment:** caret position matches the clicked glyph, no flicker or jump on heading format

## editor-plaintext

![editor-plaintext](../shots/editor-plaintext.png)

**Config:** Plain text in monospace flavor (fixed-width grid)

**Expect:** Text rendered in monospace, cursor is a thin vertical line, character spacing is uniform

## editor-markdown-body

![editor-markdown-body](../shots/editor-markdown-body.png)

**Config:** Markdown body text (proportional flavor, no heading)

**Expect:** Text rendered in proportional serif face, variable character width ('i' narrow, 'W' wide), smooth natural spacing

## editor-h1-heading

![editor-h1-heading](../shots/editor-h1-heading.png)

**Config:** Markdown H1 heading sandwiched between two paragraphs of body text — shows the extra air above and below the heading

**Expect:** Body line, then a clear vertical gap, then the 1.6× heading, then another clear gap, then another body line. The heading has visibly more breathing room above and below than the paragraphs do between themselves.

## editor-h2-heading

![editor-h2-heading](../shots/editor-h2-heading.png)

**Config:** Markdown H2 heading sandwiched between two paragraphs of body text — shows the extra air above and below the heading

**Expect:** Body line, vertical gap, 1.35× heading, vertical gap, body line. Heading air is visible on both sides; spacing is smaller than H1 but unmistakable.

## editor-h3-heading

![editor-h3-heading](../shots/editor-h3-heading.png)

**Config:** Markdown H3 heading sandwiched between two paragraphs of body text — shows the extra air above and below the heading

**Expect:** Body line, gap, 1.15× heading, gap, body line. The heading is only slightly larger than body but still gets the proper top/bottom margins.

## editor-mixed-heading-body

![editor-mixed-heading-body](../shots/editor-mixed-heading-body.png)

**Config:** Markdown with an H2 heading framed by intro and outro paragraphs — the canonical 'how does this header sit in flowing prose' shot

**Expect:** Three blocks stacked vertically: intro paragraph, H2 heading with visible air above and below, outro paragraph. The heading sits with more room than the paragraphs use between themselves.

## editor-inline-code

![editor-inline-code](../shots/editor-inline-code.png)

**Config:** Markdown text with inline code span (the Code role's face and colour on the shared code chip)

**Expect:** Body text in proportional face; the `inline code` portion is in the Code role's monospace face and colour on a chip with the shared code fill (EditorStyles.CodeBackground, SurfaceHighest by default) and the shared OutlineVariant hairline.

## editor-inline-code-wrapped

![editor-inline-code-wrapped](../shots/editor-inline-code-wrapped.png)

**Config:** An inline code span that spans a SOURCE line break inside a list item — the CLAUDE.md `**requires:** / **ensures:** / **on:**` case (open backtick on one line, close on the next).

**Expect:** The code span renders monospace on its chip with evenly-spaced glyphs and NO overlapping/struck text — the source newline inside the span is collapsed to a space, not a hard line break that overlaps the next line.

## editor-code-block

![editor-code-block](../shots/editor-code-block.png)

**Config:** Fenced ```go block — header band with the language chip over a divider, in the shared code fill and border.

**Expect:** Rounded block with the same fill and OutlineVariant hairline as an inline code chip; a header strip showing a 'go' chip above a divider; Go below in the Code role's face.

## editor-code-shared-look

![editor-code-shared-look](../shots/editor-code-shared-look.png)

**Config:** Inline `code` chip and a fenced block in one document.

**Expect:** The inline chip and the code block share one background, one hairline border and one text colour (the Code role's); only geometry differs — a cap-height chip inside prose versus a padded block with a header band.

## editor-empty

![editor-empty](../shots/editor-empty.png)

**Config:** Empty markdown editor (proportional flavor)

**Expect:** Blank canvas with cursor visible at top-left, proportional baseline established

## editor-wrapped-paragraph

![editor-wrapped-paragraph](../shots/editor-wrapped-paragraph.png)

**Config:** Long markdown paragraph that wraps across multiple lines

**Expect:** Text wraps naturally in proportional face, wrapped lines are aligned and readable, variable character widths visible

## editor-markdown-emphasis

![editor-markdown-emphasis](../shots/editor-markdown-emphasis.png)

**Config:** Markdown with bold and italic text

**Expect:** Body text in proportional face, **bold** text darker/heavier, *italic* text slanted, emphasis visible without monospace interference

## editor-unordered-list

![editor-unordered-list](../shots/editor-unordered-list.png)

**Config:** Markdown unordered list framed by paragraphs above and below — shows both the lead-in and the trailing air around the list block

**Expect:** Intro paragraph, vertical gap, three bullet items stacked tight (no inter-item gap), another vertical gap, outro paragraph. List margins are visible above the first bullet and below the last.

## editor-nested-list

![editor-nested-list](../shots/editor-nested-list.png)

**Config:** Markdown list with sub-bullets (Tab-indented items) framed by paragraphs above and below — verifies nested ListNode rendering: each level steps right by one indent, with the sub-bullet marker sitting under its parent's text.

**Expect:** Intro paragraph, vertical gap, two top-level bullets. The first has two sub-bullets indented one step (marker under the parent text, sub-text indented further); the second sub-bullet has its own deeper sub-bullet. Markers stay aligned per level. Another vertical gap, then the outro paragraph.

## editor-ordered-list

![editor-ordered-list](../shots/editor-ordered-list.png)

**Config:** Markdown ordered list framed by paragraphs above and below — shows both the lead-in and the trailing air around the list block

**Expect:** Intro paragraph, vertical gap, three numbered items stacked tight (no inter-item gap), another vertical gap, outro paragraph. List margins are visible above the first item and below the last.

## editor-checkbox-list

![editor-checkbox-list](../shots/editor-checkbox-list.png)

**Config:** Markdown checkbox list framed by paragraphs above and below — shows both the lead-in and the trailing air around the checkbox block

**Expect:** Intro paragraph, vertical gap, four checkbox items stacked tight (no inter-item gap), another vertical gap, outro paragraph. Checked items show a filled M3 box; unchecked items show a thin outline.

## editor-table

![editor-table](../shots/editor-table.png)

**Config:** Markdown pipe table embedded below a paragraph of body text

**Expect:** A line of body text, then a inputs.Tree data grid below it — header row with column titles, two body rows, the Score column right-aligned, a '+ Add row' strip beneath. The grid fits inside the editor's width without spanning past it.

## editor-table-cell-cursor

![editor-table-cell-cursor](../shots/editor-table-cell-cursor.png)

**Config:** Table embed with the grid cell cursor parked on a body cell

**Expect:** The table grid with a 2px Primary-coloured outline framing one body cell (row 2, 'Designer') — the grid-edit cell cursor. No text caret (the cell is not being edited).

## editor-table-cell-editing

![editor-table-cell-editing](../shots/editor-table-cell-editing.png)

**Config:** Table embed with one cell mid-edit (type-to-edit), text caret visible

**Expect:** One body cell shows in-progress edited text ('Mgr') with the text caret bar visible immediately after the last character — the caret is not clipped at the cell edge.

## editor-toolbar

![editor-toolbar](../shots/editor-toolbar.png)

**Config:** The current editor toolbar — markdown flavor commands as rendered today (analysis baseline)

**Expect:** A row of buttons covering Save / Undo / Redo / Bold / Italic / Underline / Code / Strike / Normal text / Bullet list / Numbered list / Checkbox / Quote / Code block / Horizontal rule / Image / Link / Table / Emoji and icons, on one bar, a vertical divider between groups.

## editor-toolbar-active

![editor-toolbar-active](../shots/editor-toolbar-active.png)

**Config:** The redesigned editor toolbar with a live selected toggle — the caret sits in a bold run so Bold shows the filled Primary-container pill; the rest stay flat/transparent.

**Expect:** Flat, boxless icon buttons on a raised bar. The Bold button is filled with a rounded neutral selected-surface pill with its glyph in OnSurface — the selected state. The block-type control is an inset outlined box on the lighter Surface tone (label reflects the caret's block, e.g. Normal text). Save/Undo/Redo read disabled.

## editor-suggestions

![editor-suggestions](../shots/editor-suggestions.png)

**Config:** Pending suggested edits in the text, with the Editing / Suggesting button in the toolbar

**Expect:** The toolbar starts with a menu button that says Suggesting. In the text "upright and " is struck through on a red wash, "in the dark " is underlined on a green wash, a bold word "cold" stands as a struck copy and an underlined bold one, and a new paragraph under the last item is underlined whole. In a grey copy of the picture the struck and the underlined runs still differ.

## editor-comparison

![editor-comparison](../shots/editor-comparison.png)

**Config:** ShowComparison of two versions of a document with metadata, text, a list, a table and a rule.

**Expect:** One read-only document: what only the new version has underlined on a green wash, what only the old one has struck through on a red wash ahead of it. The metadata's changed line is a code block with - and + lines, only the changed cell and the removed row of the table are marked, and the new rule stands on green beside a bar with a plus.

## editor-multiline-selection

![editor-multiline-selection](../shots/editor-multiline-selection.png)

**Config:** Markdown text with a multiline selection highlight, framed by an unhighlighted paragraph above and below — shows that the selection band tints only the selected lines without bleeding into surrounding blocks

**Expect:** Top paragraph unhighlighted, then three lines with selection background spanning partial→full→partial widths, then bottom paragraph unhighlighted. Text colour inside the highlight stays the same as outside — the selection only tints the background, never overrides the glyph colour.

## editor-block-spacing

![editor-block-spacing](../shots/editor-block-spacing.png)

**Config:** Block spacing showcase — heading, body paragraph, bullet list, body paragraph, table, body paragraph all in one editor; vertical air between blocks scales with the block's role

**Expect:** Each block has visible breathing room above and below: the H1 heading has extra space below before the body paragraph; the bullet list has air above its first item and below its last; the table has the largest gap on both sides. Adjacent bullet items stack tight (no inter-item gap). Spacing visibly distinguishes block transitions.

## editor-view-only-vs-edit

![editor-view-only-vs-edit](../shots/editor-view-only-vs-edit.png)

**Config:** Same read-only markdown in both chrome variants: Field (left, outlined box) and Page (right, borderless web-page look)

**Expect:** Left editor has a visible 1px outlined border even though it is read-only; right editor has no border or focus ring and blends into the page. Text content is identical.

## editor-link-dialog

![editor-link-dialog](../shots/editor-link-dialog.png)

**Config:** The link dialog open on a caret inside a markdown link: Text and Link to fields prefilled, a broken-target notice, and the Remove / Open / Cancel / Apply buttons.

**Expect:** A centred modal over the editor with Text 'setup guide' and Link to '/guides/setup/', a warning notice reading 'No page at /guides/setup/', and Apply enabled despite it (a broken target never blocks Apply). The editor behind shows 'See the setup guide first.' with the link underlined.

## editor-image-dialog

![editor-image-dialog](../shots/editor-image-dialog.png)

**Config:** The image dialog open on ![Logo](images/logo.png "width=120"): Alt text, File name, Location and Width fields prefilled, with the Cancel / Apply footer.

**Expect:** A centred modal titled Image over the editor. Alt text reads Logo, File name reads logo.png, Location reads This page, Width (px) reads 120. Apply is enabled; no notice shows (the host reports the image present). The editor behind shows the image paragraph.

## editor-image-dialog-inline-data

![editor-image-dialog-inline-data](../shots/editor-image-dialog-inline-data.png)

**Config:** The image dialog open on ![Chart](data:image/png;base64,…): the inline-image notice with its Store as a file action, over the address field.

**Expect:** A centred modal titled Image. The notice reads This image is stored inside the page. with a Store as a file action button. The Address field shows the data address head. No file name, Location or width field is editable against the scheme address; Cancel and Apply sit in the footer.

## meta-panel-empty

![meta-panel-empty](../shots/meta-panel-empty.png)

**Config:** A page with no front matter: the panel is collapsed and offers the Add chip

**Expect:** A bordered panel with the title "Page settings" and, beside it, an outlined chip reading "Add page settings" with a plus icon. No chevron and no text area.

## meta-panel-collapsed

![meta-panel-collapsed](../shots/meta-panel-collapsed.png)

**Config:** A page with front matter, collapsed: the header carries a one-line summary

**Expect:** A chevron pointing right, the title, and a muted summary line: Title “Garden notes” · Position “4”. Nothing below the header.

## meta-panel-yaml

![meta-panel-yaml](../shots/meta-panel-yaml.png)

**Config:** Expanded in the YAML view: the text of the block, with the read-only record left out of it and shown as a row

**Expect:** A chevron pointing down, the title and a "Back to the form" text button. A multi-line text field holds title, order and tags but not the signed record, which sits below it as a Signed row with its value.

## meta-panel-invalid

![meta-panel-invalid](../shots/meta-panel-invalid.png)

**Config:** Expanded over broken YAML: the raw text under the parser's message, the view toggle disabled

**Expect:** An error-coloured message "These settings aren't valid YAML, so they're shown as text:" followed by the parser's message, then the raw text in a text field. The "Edit as YAML" button is dimmed.

## meta-panel-form

![meta-panel-form](../shots/meta-panel-form.png)

**Config:** Expanded in the form view: one control per schema field, in two columns, with a read-only record under it

**Expect:** A chevron pointing down, the title and an "Edit as YAML" text button. A two-column grid of fields: Title and Position, a wide three-line Summary, Owner and Reviewed (a date as 2026-03-01), Status (Draft) and a wide Tags field with chips soil and water. Two checkboxes follow with help text under them: Hide from menu (ticked) and Show reviewer notes (unticked). A Revision field, then a Signed row with its value.

## meta-panel-form-errors

![meta-panel-form-errors](../shots/meta-panel-form-errors.png)

**Config:** The form with a missing required title and a position that is not a number: the errors under their fields

**Expect:** The form with a red outline and message "Title is required." under the Title field, whose label ends in an asterisk, and "Use a whole or decimal number, like 3 or -1." under Position. Other fields are blank.

## diagnostics-pill-none

![diagnostics-pill-none](../shots/diagnostics-pill-none.png)

**Config:** A file with no problems: the pill is hidden, the strip shows only the file name

**Expect:** A bordered strip holding the file name "garden-notes.md" at the left and nothing after it.

## diagnostics-pill-few

![diagnostics-pill-few](../shots/diagnostics-pill-few.png)

**Config:** A few problems: two errors and a warning

**Expect:** After the file name in the strip a red-tinted pill with an error icon and "2 errors, 1 warning", and beside it a small arrow-down icon button.

## diagnostics-pill-warnings

![diagnostics-pill-warnings](../shots/diagnostics-pill-warnings.png)

**Config:** Only warnings: the pill takes the warning colours

**Expect:** After the file name in the strip an amber-tinted pill with a warning icon and "2 warnings", and beside it a small arrow-down icon button.

## diagnostics-pill-many

![diagnostics-pill-many](../shots/diagnostics-pill-many.png)

**Config:** Many problems: the count grows, the pill stays one line

**Expect:** After the file name in the strip a red-tinted pill with an error icon and "24 errors, 7 warnings", and beside it a small arrow-down icon button.

## diagnostics-pill-open

![diagnostics-pill-open](../shots/diagnostics-pill-open.png)

**Config:** The open list: whole-file, page-setting and text problems, errors first, each with where it is

**Expect:** Below the pill a menu of five rows with an error or warning icon each: "Front matter is not valid YAML." over "Whole file"; "Title is required." over "Page settings · Title"; two text errors, "Link to /guides/setup is broken." over "links" and "Heading levels skip from 2 to 4." over "headings"; and last a warning, "Position should be a number.", over "Page settings · Position". The pill above reads "4 errors, 1 warning".

## symbol-picker-emoji

![symbol-picker-emoji](../shots/symbol-picker-emoji.png)

**Config:** The emoji and icon picker as it opens: the first emoji group

**Expect:** Under a small face button a panel: a field labelled "Search emoji", a strip of nine tabs each headed by an emoji, and a tab "Icons" after them, with the first one underlined, and four rows of emoji over their small grey names, long ones cut with an ellipsis. No row of colours.

## symbol-picker-icons

![symbol-picker-icons](../shots/symbol-picker-icons.png)

**Config:** The icon tab with a colour chosen: every preview is drawn in it

**Expect:** The field is labelled "Search icons", the "Icons" tab is underlined, four rows of icons are drawn in the theme's info blue over their names, and below them are two rows of colour swatches, the third one outlined as the chosen one.

## symbol-picker-search

![symbol-picker-search](../shots/symbol-picker-search.png)

**Config:** A search on an emoji tab: matches of every group, the first highlighted

**Expect:** The field holds "red"; the grid shows emoji of several groups whose names hold it, the red heart first and highlighted in grey, a red apple among them.

## symbol-picker-phone

![symbol-picker-phone](../shots/symbol-picker-phone.png)

**Config:** The icon tab on a narrow screen: the panel is as wide as the screen, with fewer columns

**Expect:** The panel is as wide as the canvas allows; the strip is panned to its end, with the "Icons" tab underlined; the grid has four columns and nothing is cut at the right edge; the colours wrap to two rows.

