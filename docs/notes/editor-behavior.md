# Editor behavior checklist

This file is the living "what should the editor do?" specification. Every
row encodes one expected behavior in *given / when / expect* form so it
maps 1:1 to a test case. New behaviors get added here first; the matching
test in `editor_behavior_test.go` follows.

Conventions:

- **Source** uses inline notation:
  - `|` marks the caret position.
  - `[abc]` marks a selection (anchor → focus left-to-right).
  - `\n` is a literal newline.
- **When** is the user input — a single keystroke, a typed string, or a
  pasted blob.
- **Expect** is the post-action `Source()` string, again with `|` /
  `[]` notation when caret / selection matters.
- **Flavor** defaults to Markdown unless noted. Plain-text and Go
  behaviors get their own sections.

A row prefixed with `🔴` is a known divergence from the standard
(intentional or not) — keep them visible so we don't pretend they pass.

The reference behavior set comes from:

- **CommonMark / GFM** for parse / serialization round-trips.
- **ProseMirror / TipTap / Lexical** for "split-block on Enter,
  exit-list on empty Enter" rich-text conventions.
- **Notion / Google Docs / Typora** for UX defaults users compare
  against (markdown shortcuts, heading-to-paragraph on Enter,
  checkbox toggle on Space).
- **VS Code / Sublime** for code-editor navigation (Home/End,
  Ctrl-arrow word jump, multi-line selection).

---

## 1. Headings (Markdown flavor)

| #   | Given                       | When                | Expect                            |
| --- | --------------------------- | ------------------- | --------------------------------- |
| H01 | `# Title\|`                 | Enter               | `# Title\n\|`                     |
| H02 | `# Title\|` (paragraph next) | Enter, type `body`  | `# Title\nbody\|`                 |
| H03 | `# Ti\|tle`                 | Enter               | `# Ti\n\|tle` (both still H1? or first H1 + second paragraph?) |
| H04 | `# \|Title`                 | Backspace           | `\|Title` (demote to paragraph)   |
| H05 | `## Title\|`                | Backspace at start  | `# Title\|` (demote one level) — *or* full unwrap depending on convention |
| H06 | `\|`                        | Type `# `           | `# \|` (markdown shortcut: paragraph→H1) |
| H07 | `\|`                        | Type `### `         | `### \|`                          |
| H08 | `# \|`                      | Type `Hello`        | `# Hello\|`                       |
| H09 | `# A\nB\|\n# C`             | Backspace at start  | `# A\n\|B\n# C` (or merge into A) |

## 2. Paragraphs (Markdown flavor)

| #   | Given                | When           | Expect                |
| --- | -------------------- | -------------- | --------------------- |
| P01 | `hello world\|`      | Enter          | `hello world\n\|`     |
| P02 | `hello \|world`      | Enter          | `hello \n\|world`     |
| P03 | `\|hello`            | Backspace      | `\|hello` (no-op at doc start) |
| P04 | `a\n\|b`             | Backspace      | `a\|b` (merge with prev) |
| P05 | `a\|\nb`             | Delete         | `a\|b` (merge with next) |
| P06 | `\|abc`              | Type `# `      | `# \|abc` (markdown shortcut) |
| P07 | `abc\|`              | Type `# `      | `abc# \|` (NOT a shortcut — only at line start) |

## 3. Bullet lists

| #   | Given                  | When                | Expect                |
| --- | ---------------------- | ------------------- | --------------------- |
| B01 | `- item\|`             | Enter               | `- item\n- \|`        |
| B02 | `- item\|\n- two`      | Enter               | `- item\n- \|\n- two` |
| B03 | `- \|`                 | Enter (empty item)  | `\|` (exit list to paragraph) |
| B04 | `- one\n- two\|\n- three` | Enter (mid-list, empty) | n/a (item not empty) |
| B05 | `- \|item`             | Backspace           | `\|item` (demote to paragraph) |
| B06 | `\|`                   | Type `- `           | `- \|` (markdown shortcut) |
| B07 | `- a\|\n- b`           | Down arrow          | `- a\n- \|b` (preserve column) |
| B08 | `- abc\|`              | Type `\n` × 1, then `def` | `- abc\n- def\|` (continuation) |

## 4. Ordered lists

| #   | Given                          | When                | Expect                          |
| --- | ------------------------------ | ------------------- | ------------------------------- |
| O01 | `1. one\|`                     | Enter               | `1. one\n2. \|`                 |
| O02 | `1. one\n2. two\|\n3. three`   | Enter (item empty)  | n/a (item not empty)            |
| O03 | `1. one\n2. \|\n3. three`      | Enter (empty item)  | `1. one\n\|\n2. three` — exit + renumber tail to start at 1? or keep as `1. one\n\|\n3. three`? |
| O04 | `1. one\n2. two\n3. three\|`   | Backspace × 5       | `1. one\n2. tw\|` (item content deleted, item count adjusts) |
| O05 | `\|`                           | Type `1. `          | `1. \|` (markdown shortcut)     |
| O06 | `1. one\n2. two\|`             | Move item 2 above item 1 | `1. two\|\n2. one` (renumber) |

## 5. Checkbox lists

| #   | Given               | When                 | Expect                |
| --- | ------------------- | -------------------- | --------------------- |
| C01 | `- [ ] task\|`      | Enter                | `- [ ] task\n- [ ] \|` |
| C02 | `- [ ] \|`          | Enter (empty)        | `\|` (exit list)      |
| C03 | `- [ ] \|task`      | Click checkbox       | `- [x] \|task`        |
| C04 | `- [x] \|task`      | Click checkbox       | `- [ ] \|task`        |
| C05 | `- [ ] \|task`      | Space at offset 0    | `- [x] \|task` *(or insert space — Notion toggles, Google Docs inserts space)* |
| C06 | `\|`                | Type `- [ ] `        | `- [ ] \|`            |
| C07 | `- [x] one\|`       | Enter                | `- [x] one\n- [ ] \|` (new item starts unchecked) |

## 6. Tables

| #   | Given (caret in cell)              | When        | Expect                                    |
| --- | ---------------------------------- | ----------- | ----------------------------------------- |
| T01 | row 1 col 1 caret                  | Tab         | caret moves to row 1 col 2                |
| T02 | row 1 last col caret               | Tab         | caret moves to row 2 col 1                |
| T03 | last row last col caret            | Tab         | new row appended, caret in row N+1 col 1  |
| T04 | row 2 col 2 caret                  | Shift-Tab   | caret moves to row 2 col 1                |
| T05 | row 1 col 1 caret                  | Shift-Tab   | exits table (caret in paragraph above)    |
| T06 | row 2 col 2 caret                  | Enter       | commits cell, moves to row 3 col 2 (Google Sheets) |
| T07 | row at bottom edge                 | Down arrow  | exits table (caret in paragraph below; or new paragraph created if table is last block) |
| T08 | caret in paragraph above table     | Down arrow  | enters first cell of table                |
| T09 | caret in cell                      | Escape      | exits table to surrounding paragraph      |
| T10 | empty table (1 row × 1 col)        | Delete the last cell content + Backspace | removes the table block |
| T11 | mid-cell                           | type text   | replaces cell selection if type-to-edit; else inserts |
| T12 | table with sort applied            | Source()    | markdown serialization ignores sort (ephemeral view) |

## 7. Selection

| #   | Given          | When               | Expect                       |
| --- | -------------- | ------------------ | ---------------------------- |
| S01 | `abc\|def`     | Shift+Right        | `abc[d\|]ef`                 |
| S02 | `abc\|def`     | Shift+End          | `abc[def\|]`                 |
| S03 | `abc[d\|]ef`   | Shift+Left         | `abc\|def` (collapse)        |
| S04 | `[abc def\|]`  | Ctrl+A             | `[abc def\|]` (already all)  |
| S05 | `abc def`      | Ctrl+A             | `[abc def\|]`                |
| S06 | `abc def`      | Double-click on `def` | `abc [def\|]`             |
| S07 | `abc\ndef\nghi` | Triple-click on `def` | `abc\n[def\|]\nghi`       |
| S08 | `abc\|def`     | Click+drag right 3 | `abc[def\|]`                 |
| S09 | selection across blocks | Ctrl+C → Ctrl+V at end | preserves block structure (each para becomes a para) |
| S10 | `[abc\|]`      | Type `x`           | `x\|` (replace selection)    |

## 8. Navigation

| #   | Given                  | When         | Expect                          |
| --- | ---------------------- | ------------ | ------------------------------- |
| N01 | `abc\|def`             | Home         | `\|abcdef`                      |
| N02 | `abc\|def`             | End          | `abcdef\|`                      |
| N03 | wrapped line           | Home         | start of visual line, not paragraph |
| N04 | wrapped line           | End          | end of visual line              |
| N05 | document               | Ctrl+Home    | caret at doc start              |
| N06 | document               | Ctrl+End     | caret at doc end                |
| N07 | `foo bar\| baz`        | Ctrl+Left    | `foo \|bar baz`                 |
| N08 | `foo \|bar baz`        | Ctrl+Right   | `foo bar\| baz`                 |
| N09 | `abc\n\|def`           | Up           | `\|abc\ndef` (preserve column 0) |
| N10 | `abc\ndef\|`           | Up           | `abc\|\ndef` (column 3 → end of shorter line) |
| N11 | `abcdef\nghi\|`        | Up           | `abc\|def\nghi` (preserve col 3) |
| N12 | block-spacing gap above paragraph | Click in gap | caret at start of paragraph below the gap |

## 9. Undo / Redo

| #   | Given                       | When            | Expect                  |
| --- | --------------------------- | --------------- | ----------------------- |
| U01 | `\|`, type `abc`            | Ctrl+Z          | `\|`                    |
| U02 | `\|`, type `abc`, Ctrl+Z    | Ctrl+Y          | `abc\|`                 |
| U03 | `\|`, type `ab cd`          | Ctrl+Z × 1      | `ab \|` (space breaks coalesce — typing run after space is its own undo step) |
| U04 | `# Title\|`, Enter, type `body`, Ctrl+Z | observe | `# Title\n\|` (text-typing reverted first) |
| U05 | `[abc\|]`, type `x` (replace) | Ctrl+Z       | `[abc\|]` (selection restored along with content) |
| U06 | `\|`, type `a`, wait 60+ frames, type `b` | Ctrl+Z | `a\|` (idle gap breaks coalesce window) |
| U07 | `1. a\|`, Enter → `1. a\n2. \|`, Ctrl+Z | observe | `1. a\|` (one undo step for the list-item insert) |

## 10. Inline formatting

| #   | Given             | When           | Expect                  |
| --- | ----------------- | -------------- | ----------------------- |
| F01 | `[abc\|]`         | Ctrl+B         | `**abc\|**`             |
| F02 | `[**abc\|**]`     | Ctrl+B         | `[abc\|]` (toggle off)  |
| F03 | `\|`              | Ctrl+B, type `a` | `**a\|**` (typing inherits active mark) |
| F04 | `**hello\|**`     | type `!`       | `**hello!\|**` (sticky right — inside the run) |
| F05 | `**hello**\|`     | type `!`       | `**hello**!\|` (sticky outside on exit) |
| F06 | `[abc\|]`         | Ctrl+I         | `*abc\|*`               |
| F07 | `[abc\|]`         | Ctrl+B, Ctrl+I | `***abc\|***` (compound) |

## 11. Markdown autoformat at line start

| #   | Given      | When           | Expect       |
| --- | ---------- | -------------- | ------------ |
| M01 | `\|`       | type `# `      | `# \|`       |
| M02 | `\|`       | type `## `     | `## \|`      |
| M03 | `\|`       | type `### `    | `### \|`     |
| M04 | `\|`       | type `- `      | `- \|`       |
| M05 | `\|`       | type `* `      | `- \|` (normalize to `-`) — *or* keep `*` |
| M06 | `\|`       | type `1. `     | `1. \|`      |
| M07 | `\|`       | type `- [ ] `  | `- [ ] \|`   |
| M08 | `\|`       | type `> `      | `> \|` (blockquote) |
| M09 | `abc\|`    | type `\n# `    | `abc\n# \|`  |
| M10 | `# Title`  | (no autoformat at end) — type `# ` | `# Title# \|` (literal, not nested heading) |

## 12. Paste

| #   | Given        | When                     | Expect                              |
| --- | ------------ | ------------------------ | ----------------------------------- |
| V01 | `\|`         | Paste `hello world`      | `hello world\|`                     |
| V02 | `\|`         | Paste `line1\nline2`     | `line1\nline2\|` (two paragraphs)   |
| V03 | `[abc\|]`    | Paste `xyz`              | `xyz\|` (replace selection)         |
| V04 | `\|`         | Paste `# Heading\n\nbody` | `# Heading\n\nbody\|` (markdown parsed) — *or* literal text? |
| V05 | inside `# T\|` | Paste `extra`          | `# Textra\|` (paste inside heading stays heading) |

## 13. Find / Replace

| #   | Given           | When                | Expect                            |
| --- | --------------- | ------------------- | --------------------------------- |
| R01 | doc, no find bar | Ctrl+F             | find bar opens, caret in find field |
| R02 | find bar open   | Esc                 | find bar closes, focus returns to doc |
| R03 | doc with `abc`, find bar | type `abc` | match highlighted in doc        |
| R04 | doc with `abc abc abc`, find bar `abc` | Enter | next match selected      |
| R05 | doc, find bar `xyz` (no match) | Enter | no-op, no highlight             |

## 14. Block spacing & layout

| #   | Given                  | When         | Expect                                  |
| --- | ---------------------- | ------------ | --------------------------------------- |
| L01 | heading + paragraph    | Layout       | gap between = max(HeadingMarginBottom, ParagraphMarginTop=0) = 12 |
| L02 | paragraph + bullet list | Layout      | gap = max(ParagraphMarginBottom=8, ListMarginTop=12) = 12 |
| L03 | bullet item + bullet item (same listType) | Layout | gap = ListItemSpacing = 0  |
| L04 | paragraph + table      | Layout       | gap = max(ParagraphMarginBottom=8, TableMarginTop=16) = 16 |
| L05 | Go flavor — line + line | Layout      | gap = 0 (monospace flavors get no block spacing) |

## 15. Caret / cursor invariants

| #   | Given                | When                      | Expect                          |
| --- | -------------------- | ------------------------- | ------------------------------- |
| K01 | typing a char        | next paint                | caret renders at the inserted char's right edge (no top-left flicker) |
| K02 | caret at end of line | render                    | caret height = line's scaled font height (H1 caret taller than body) |
| K03 | proportional flavor  | move caret 1 rune right   | caret X advances by that glyph's actual width (not fixed cell) |

## 16. Selection painting

| #   | Given                  | When                | Expect                              |
| --- | ---------------------- | ------------------- | ----------------------------------- |
| X01 | selection over text    | render              | text glyph color unchanged inside selection (background tints only) |
| X02 | multi-block selection  | render              | each block's lines individually banded; bands extend to EOL between blocks |
| X03 | empty selection (collapsed) | render         | no selection band painted (only caret) |

---

## How rows become tests

Each row is encoded as a row in a Go table-driven test in
`glimmer/editors/editor_behavior_test.go`:

```go
{
    name:   "H01: enter at end of heading exits to paragraph",
    flavor: editors.MarkdownFlavor{},
    given:  "# Title|",
    when:   keys("Enter"),
    expect: "# Title\n|",
},
```

`given` / `expect` are parsed by a small helper that splits on `|` (caret)
and `[...]` (selection) and seeds the editor's `Source` + `Selection`.
`when` is a small DSL: `keys("Enter Tab")`, `type("hello")`,
`paste("..."`), `click(line, col)`, etc.

Rows you want to defer get `skip: "reason"` so they stay visible in the
checklist but don't fail CI.
