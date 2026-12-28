# Typography

The text roles a theme carries, the one look of code, and how the editor's
styling divides. The token vocabulary they belong to is in
[Theme & tokens](theme-and-tokens.md).

 **Typography** lives on the token set too, as named `TextStyle` sets:
`UITextStyles` (interface chrome — Title, Subtitle, Body, Strong,
Label, Caption, Button, …) and `EditorTextStyles` (document content — H1–H6,
Paragraph, Code). A single `BaseFontSize` token (18 by
default) acts as 1 rem; each style's `Rem` multiplies it, so changing the
base rescales the whole type scale at once. Strong is emphasised text at
Body size (Rem 0.875, weight 700): totals, and the strong part of a line.

**Display roles are for display pages.** Display Large (Rem 4.0, weight 300;
FontSize 72 at the default base, a 54 px em) is a display page's hero
heading, used once per page. Display Medium (Rem 3.125, weight 300; FontSize
56, a 42 px em) is for the section headings beneath it. Display Small
(Rem 2.0, weight 500; FontSize 36, a 27 px em) is for big dashboard numbers —
KPI figures and funnel/flow counts; choose Display Medium over Display Small
when the text heads a section, and Display Small over Display Medium for a
figure that stands alone as data. All three were appended after the original
roles (Display Large then Display Medium as values 12 and 13), so every older
role keeps its persisted enum value.

**Line spacing belongs to the role.** `TextStyle.LineSpacing` is the role's
line height as a multiple of its natural (font-metric) height — 1.0 natural,
1.5 roomy, 0 unset. A wrapping Label lays its lines at its role's multiple:
each line's height becomes `round(natural × LineSpacing)`, the extra room
splitting half above the glyphs and the odd pixel below. `Inherit` reads the
Body role; a value below 1.0 acts as 1.0 so glyphs never clip; a label
carrying an explicit `TextAttr` keeps natural spacing; a single-line label is
unchanged. The editor multiplies its paragraph lines by the same kind of
multiple. A Label reads `LineSpacing`, never `LineHeight` — the wrapped
height comes from the font metrics times the multiple, not from the role's
`LineHeight` token.

**Code has one look.** The `Code` role (`EditorTextStyles[EditorTextStyleCode]`)
defines how code appears, for inline `code` spans and fenced code blocks alike:
the editor reads its family, custom family, weight and colour (a zero colour
falls back to `OnSurface`, like every other role) for every code glyph. Only
the size rule and the geometry differ:

- a code block renders at the `Code` role's size;
- an inline run renders at the `Code` size multiplied by the surrounding
  role's size over Paragraph's size, so inline code inside an H2 scales with
  the heading.

The shared fill and edge are `EditorStyles.CodeBackground` (falls back to
`SurfaceHighest`) and `EditorStyles.CodeBorder` (falls back to
`OutlineVariant`); a block's language label keeps `CodeBlockLangLabel`. Inline
code is a cap-height chip with a `Space(1)` inset and radius inside prose; a
block is a padded panel (`Space(2)` padding, `Space(1.5)` radius unless
`EditorBlockSpacing.CodeBlockPadding` / `CodeBlockRadius` are set) with a header
band. A block's spacing before and after is Paragraph's.

**Editor styling has three kinds of thing, and only one is a font role.**

- *Type roles* are the entries of `EditorTextStyles`: H1–H6, Paragraph and
  Code. They are the only editor font cards. A role carries family, size,
  weight, colour and spacing. There is no Blockquote, Link, Strikethrough,
  Mark or Code Block role, and no `TextDecoration` enum: those were a mix of
  block chrome and inline marks that nothing read.
- *Block treatments* are chrome around a block, not a face. The code block's
  padding and radius are `EditorBlockSpacing.CodeBlockPadding` and
  `CodeBlockRadius`, its fill and edge are `EditorStyles.CodeBackground` and
  `CodeBorder` (shared with the inline chip), and a blockquote's text is
  Paragraph with a left rule coloured by `EditorStyles.BlockquoteBar`
  (falls back to `OutlineVariant`).
- *Inline marks* — bold, italic, strikethrough, link, inline code — compose
  with any role, so they are not roles. A mark gets at most a colour in
  `EditorStyles`, and only when the editor paints that mark: links paint in
  `EditorStyles.LinkText` (falls back to `Tokens.LinkText`, then `Primary`),
  underlined always or, with `LinkUnderlineOnHover`, only under the pointer;
  struck runs paint text and line in `EditorStyles.StrikethroughText`, and
  zero keeps the run's own colour; inline code is the Code role plus the
  `CodeBackground` / `CodeBorder` chip. The editor has no highlight mark, so
  there is no colour for one.

Saved themes persist `EditorTextStyles` as a positional JSON array. Roles are
only ever added at the end, and `encoding/json` drops surplus elements when
decoding into the shorter array, so a theme saved with the old 14-element
array still loads: H1 to Code keep their values.

## See also

- [Theme & tokens](theme-and-tokens.md) — the token vocabulary these styles
  live on.
- [Text units](text-units.md) — how a style's `Rem` becomes painted pixels.
