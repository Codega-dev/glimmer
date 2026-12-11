# Plan — Proportional-font support in the Editor widget

## Context

`glimmer/editors` is a document-tree text editor. Its flavors already declare
layout intent — `Flavor.Mode()` returns `ModeProportional` (markdown, glimmerdoc,
richtext) or `ModeMonospace` (Go, regex/JSON/log presets). **But nothing wires
`Mode()` to font selection.** The editor renders *everything* with the monospace
`MainFace`, so prose flavors are mis-rendered: markdown body text, headings, and
emphasis all come out in a fixed-cell code font.

This plan makes `ModeProportional` flavors render and edit with the proportional
UI face, while leaving `ModeMonospace` flavors byte-for-byte unchanged. The
canonical copy of this plan lives at
`glimmer/docs/editor-proportional-fonts-plan.md` — update that file to match as
the first implementation step.

## Decisions (locked this session)

- **Italic** — load a *real* italic UI face (`gofont/goitalic`); keep a
  slant-transform path as a defensive fallback if the face fails to build.
- **Scope** — full: all phases, including caret-critical chrome and widget-shot
  regeneration. One coherent landing.
- **PlainText is monospace** — `PlainTextFlavor` inherits `BaseFlavor.Mode()`,
  which currently returns `ModeProportional`. Flip the `BaseFlavor` default to
  `ModeMonospace` (the conservative default; markdown/richtext already return
  `ModeProportional` explicitly, so they are unaffected). `Mode()` is unwired
  today, so this flip has **zero behavior impact until** this plan lands — it
  just prevents plaintext from silently becoming proportional.
- **Inline `code` spans stay monospace** even inside proportional prose
  (universal convention). Per-run face is selected by the `code` attr.
- **Caret model consumes `paragraphRuneWidths`** — there is no new parallel
  offset primitive. `paragraphRuneWidths` becomes the single source of per-rune
  pixel widths; wrapping, paint x-advance, caret paint, click hit-test, and
  selection all read it. This is the central anti-divergence mechanism.
- **No garnish changes** — the Files page / EditorPage already pick proportional
  flavors; they get proportional rendering for free once glimmer is wired.

## Current state (verified by exploration)

Hard scope rule: gate every change on `Mode()`; the monospace path must stay
identical so every existing Go/plaintext/regex editor test passes **unedited**.

### `glimmer/render`
- `DrawRichStyledText` (`text_draw.go:347-382`) — the rich renderer (bold via
  overstrike, italic via skewed glyph, heading scale, colored spans). Monospace-
  only: built on `scaledTextGlyph` → `MainFace`.
- `scaledTextGlyph` (`text_cache.go:33-57`) — rasterizes+caches via `MainFace`.
- Proportional primitives exist: `UITextCaretOffsets` (`text_draw.go:114-146`,
  kerning-aware cumulative offsets), `UITextColumnAt` (`148-163`), `DrawUIText`
  (`72-79`), `DrawUITextBold` (`103-112`, overstrike). **No `UIFaceAtSize`, no
  italic UI face.**
- `font.go` — `MainFace`, `UIFace`, `UIFaceSmall`; `MainFaceAtSize` (`57-82`)
  + `Main{PointSize,GlyphAdvance,LineHeight,Baseline}AtScale` (`84-157`). No
  `UI*` equivalents.
- `WrapTextWidths` (`text_draw.go:415-484`) already consumes a per-rune width
  slice — proportional wrapping follows for free once widths are real.

### `glimmer/editors`
- `flavor.go` — `FlavorMode` (`12-17`), `BaseFlavor.Mode()` returns
  `ModeProportional` (`78`). `PlainTextFlavor` does **not** override it.
- `node.go` — `RenderCtx` carries `Flavor` (`179-197`, field at `184`), so node
  code can already see `ctx.Flavor.Mode()`. `paragraphRuneWidths` (`276-311`)
  assigns every non-tab/non-embed rune a flat `BasicGlyphAdvance`. `ParagraphNode`
  `Measure` (`425-453`) / `Paint` (`455-559`), `paragraphSpans` (`350-380`),
  `paragraphLineHeights` (`382-406`), `TextRunNode` `Measure`/`Paint`
  (`640-654`) — all monospace.
- `editor.go` caret model — `pointForPosition` (`2050-2054`) →
  `naturalPointForPosition` (`2060-2124`); inverse `caretFromPoint`
  (`2161-2242`) + `visualOffsetToRune` (`2253-2274`); `paintSelection`
  (`1779-1878`); `paintCaret` (`1736-1753`); `populateLayoutCache`
  (`1552-1582`); `nodeLayout` struct (`229-236`).
  Fixed-cell `column × advance` sites: **`2108`, `2121`, `2223`, `2266`,
  `1860`, `1868`**, plus a hardcoded `/7` in `movePositionVertical` (`~2311`).
- Chrome: `bracket_match.go` (`~196-227`) is **caret-critical** — it positions
  the bracket-highlight rect with `MeasureTextWidth` + `BasicGlyphAdvance` and
  must migrate. `gutter.go`, `find.go`, `completion_popup.go`, `hover_popup.go`,
  `toolbar.go` are cosmetic width math (~18 refs, 6 files).

### Reference pattern
`glimmer/inputs/textinput.go` was migrated to `UIFace`: caret X, click
hit-test, and selection rects all index `render.UITextCaretOffsets(line)` /
`render.UITextColumnAt(line, x)` instead of `col * BasicGlyphAdvance`. Same
shape applies here — but per wrap-line of a paragraph, and sourced from
`paragraphRuneWidths`.

## Phases

Keep `go test ./...` green at the end of every phase.

### Phase 1 — `render`: proportional + scaled primitives

`render` stays mode-agnostic (CLAUDE.md "no leaky abstractions") — it offers
faces/helpers; `editors` decides when to use them.

- **`font.go`** — add `UIItalicFace` built from `gofont/goitalic`; add
  `UIFaceAtSize(pt int)` and `UIItalicFaceAtSize(pt int)` mirroring
  `MainFaceAtSize`'s size cache. Add `UI{PointSize,GlyphAdvance,LineHeight,
  Baseline}AtScale` analogues of the `Main*AtScale` family.
- **`text_draw.go`** — proportional rich-text rendering. Add a face-family
  selector to the rich path: extend `TextAttr` with a `Proportional bool`
  (default false ⇒ existing monospace path is byte-for-byte unchanged) and
  branch inside `DrawRichStyledText`, or add a `DrawRichStyledTextProportional`
  sibling — prefer the single-entry-point branch. The proportional branch must
  handle: heading scale (`UIFaceAtSize`), **bold** (existing `DrawUITextBold`
  overstrike), **italic** (`UIItalicFace`; if it is nil, fall back to the
  skew-transform of a UIFace-rasterized glyph), underline, colored syntax spans.
- **Proportional caret offsets** — a kerning-aware, scaled cumulative-offset
  helper for proportional text at heading sizes (generalize the
  `UITextCaretOffsets` math to take a face + size). Used by Phase 3/4.

This is the largest phase. A real `goitalic` face means the skew path is a
rarely-hit safety net, not the primary route.

### Phase 2 — `editors`: a metrics seam

Add one place (`glimmer/editors/metrics.go`) that answers "how do I measure /
draw / advance text for this flavor." Construct it from `Flavor.Mode()`; expose
draw-string, per-rune advance, per-rune caret offsets, line height, baseline.
Two concrete impls — monospace (wraps `render.Main*`) and proportional (wraps
`render.UI*`). Two real modes, no speculative third (not a YAGNI hatch).

### Phase 3 — `node.go`: proportional widths & faces

- `paragraphRuneWidths` — when `ctx.Flavor.Mode() == ModeProportional`, measure
  each rune with the proportional face at the run's size, **except** runs with
  the `code` attr, which keep the monospace advance. Preserve tab + embed
  handling. Wrapping then follows automatically via `WrapTextWidths`.
- `ParagraphNode.Paint` / `Measure`, `TextRunNode.Paint`/`Measure`,
  `paragraphSpans`, `paragraphLineHeights` — route draw/measure through the
  Phase-2 seam. Headings + bold/italic spans go through the Phase-1 proportional
  rich-text path.
- **Divergence guard:** Paint must advance x by the *same* per-rune widths
  `paragraphRuneWidths` produced (draw span-by-span at precomputed offsets), so
  paint, wrapping, and the caret model never disagree.

### Phase 4 — `editor.go`: variable-width caret model

The core change. In `populateLayoutCache`, for proportional blocks compute and
store a per-rune cumulative-offset slice (prefix-sum of `paragraphRuneWidths`)
on `nodeLayout` (new optional field; nil for monospace). Then:

- `naturalPointForPosition` — proportional blocks index the offset slice
  (`offset[i] - offset[lineStart]`) instead of `rel * scaledAdv` (sites
  `2108`, `2121`).
- `caretFromPoint` / `visualOffsetToRune` — proportional blocks find the rune
  by nearest cumulative offset instead of `rel / scaledAdv` (sites `2223`,
  `2266`).
- `paintSelection` — proportional EOL padding uses a face-derived width, not
  the hardcoded `BasicGlyphAdvance` (`1860`, `1868`).
- `movePositionVertical` — replace the hardcoded `/7` (`~2311`).

Monospace flavors keep the existing `column × advance` fast path untouched.

### Phase 5 — chrome

- `bracket_match.go` — caret-critical; migrate its rect math to the Phase-2
  seam / offset slice so the highlight aligns on proportional flavors.
- `gutter.go` — keep monospace **always** (right-aligned numerals); just
  confirm it does not inherit the document mode.
- `find.go`, `completion_popup.go`, `hover_popup.go`, `toolbar.go` — cosmetic
  width math; route through the seam where it affects proportional flavors.

### Phase 6 — tests & shots

- New `editors` tests for a proportional flavor: caret X, click hit-test, and
  selection — round-trip a `Position` through pixel and back; assert paint and
  hit-test agree. Follow `glimmer/editors/*_test.go` patterns.
- Every existing monospace-flavor test must pass **unedited** — proof the mode
  gate is clean.
- Regenerate widget shots (`go run ./cmd/widget-shots`); review editor /
  markdown / glimmerdoc shots under `docs/shots/`.
- `go test ./...` incl. conformance must be green.

## File map

**Modify**
- `glimmer/editors/flavor.go` — flip `BaseFlavor.Mode()` default to
  `ModeMonospace`.
- `glimmer/render/font.go` — `UIItalicFace`, `UIFaceAtSize`,
  `UIItalicFaceAtSize`, `UI*AtScale` family.
- `glimmer/render/text_draw.go` — proportional branch in the rich-text
  renderer; scaled proportional caret-offset helper.
- `glimmer/editors/node.go` — proportional widths + faces (Phase 3).
- `glimmer/editors/editor.go` — variable-width caret model + offset cache
  (Phase 4).
- `glimmer/editors/bracket_match.go` — caret-critical rect migration.
- `glimmer/editors/{gutter,find,completion_popup,hover_popup,toolbar}.go` —
  cosmetic width math via the seam.
- `glimmer/docs/editor-proportional-fonts-plan.md` — sync to this plan.

**New**
- `glimmer/editors/metrics.go` — mode-driven metrics seam (Phase 2).
- `glimmer/editors/<proportional caret>_test.go` — Phase 6 tests.

**Reference — read, do not change**
- `glimmer/inputs/textinput.go` — the `UITextCaretOffsets` / `UITextColumnAt`
  migration template.

**Out of scope** — monospace flavors (Go/plaintext/regex/JSON/log) must be
behaviorally unchanged.

## Risks

- **Caret/hit-test divergence** (#1) — if paint and hit-test measure text
  differently, clicks land on the wrong rune. Mitigation: one source of
  per-rune widths (`paragraphRuneWidths`); paint draws at the offsets it
  produces; caret + hit-test + selection index the same cached prefix-sum.
- **Kerning** — proportional advance is neighbor-dependent. Offsets must be
  kerning-aware within a run and reset at run/face boundaries; Paint draws
  run-by-run so intra-run kerning matches `text.Draw`.
- **Rich-text path is real work** — proportional headings/bold/italic is the
  bulk of Phase 1.
- **Editor is foundational** — `lists.Table/List`, the file explorer, and the
  garnish designer build on it. The strict `Mode()` gate contains the blast
  radius; monospace tests passing unedited is the proof.

## Verification

1. `go build ./...` and `go test ./...` (incl. conformance) green after each
   phase.
2. Existing monospace editor tests pass with **no edits**.
3. New proportional tests: for a markdown editor, assert
   `caretFromPoint(naturalPointForPosition(p)) == p` for positions across
   wrapped lines and headings; assert selection rects align with painted glyph
   runs.
4. Manual: open a `.md`/`.gdoc` in the garnish Files page and EditorPage —
   body text, headings, bold, italic, and inline `code` render correctly;
   clicking places the caret on the glyph under the cursor; a Go file in the
   same session is still monospace and column-aligned.
5. Regenerate and eyeball `docs/shots/` editor/markdown shots.
