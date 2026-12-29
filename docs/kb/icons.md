# Icons

Widgets never draw raw images for their glyphs: every icon slot resolves a
Material Symbols name through the active theme, and an unknown name draws a
visible placeholder in the same slot — never a silent gap.

## Where icons come from

The default set is a curated subset of Google's Material Symbols (the
"outlined" style at the regular weight, optical-size 24), exposed as the
`material` IconSet. SVGs live under `icons/material/assets/` and
pre-rasterized PNG masks under `icons/material/assets_png/`; both are
embedded into the binary at compile time.

The subset is fetched by `go run ./cmd/fetch-icons` from a pinned
`@material-symbols/svg-400` version (see `mirrorVersion` there) — a pinned
version keeps re-runs byte-identical, since upstream renames and removes
symbols over time. Two naming wrinkles: a `_fill` name ships the same
symbol's filled form, and a legacy name (`star_border`, `launch`, …) is a
copy of a current symbol's outlined SVG under its MUI-era name. Linking the
`icons/svg` leaf swaps the fallback scaling for crisp SVG rasterization
(and enables custom `Register` SVGs to resolve).

Naming follows the upstream snake_case convention (`home`,
`arrow_forward`, `more_vert`). The `theme` package also declares the
semantic `IconXxx` constants so themed code reads `theme.IconSave` instead
of a stringly-typed literal.

## How a widget resolves one

Widgets draw through the seam on `*theme.Theme` (see `theme/icon.go`):

- `ResolveIcon(name, sizePx)` — `""` returns nil; a nil theme or provider
  returns nil; a name the provider resolves returns its glyph at the asked
  size; any other non-empty name returns the provider's `IconMissing`
  glyph (`indeterminate_question_box`) at the asked size.
- `KnownIcon(name)` — a yes/no check, true exactly when the provider
  resolves the name itself. `""` is false.

`IconProvider.Get` (and `material.Get` under it) keeps returning nil for
an unknown name — checks and gates rely on it. Widgets never call `Get` to
draw.

## What an unknown name looks like

The placeholder is `indeterminate_question_box`: four corner brackets
around a question mark, tinted by whatever the slot already tints its icon
with (button text colour, label text colour, avatar foreground), at the
size the caller asked for — so the slot and the text position are identical
to the resolved case. It carries no colour of its own: the shape is the
signal. One exception: an `Avatar` with an unknown `Icon` falls back to its
`Label` initials first, and only draws the placeholder when it has no label.

## Icon addresses in markdown

A markdown editor can flag an image whose address names an icon no set knows.
The rule is off until the host sets `MarkdownFlavor.IconLookup` (it reports
whether an address is an icon address, whether it is known, and up to three
suggestions); see [GLFM](glfm.md#format-rules). Its picker shows the theme's
icons, and a host's from `MarkdownFlavor.IconSets`; see
[Emoji and icons](widgets/editors/editor/emoji-and-icons.md).

## Gates

Two build-time gates catch an unknown name before it ships:

- `TestIconNameConformance` — every icon name named in shipped Go source
  must resolve in the bundled set.
- `TestIconsResolveThroughTheSeam` — every icon resolution outside
  `theme/`, `themes/`, `icons/` and `cmd/` goes through `ResolveIcon` or
  `KnownIcon`; files still calling `IconProvider.Get` sit in a shrink-only
  backlog until they are adopted.
