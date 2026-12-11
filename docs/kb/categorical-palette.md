# Categorical palette

The ten-slot palette that chart series, label tags and avatars share. The
token vocabulary it belongs to is in [Theme & tokens](theme-and-tokens.md).

`Tokens.Categorical` is the theme's categorical palette: ten hues
(`theme.CategoricalCount`), in slot order. Series, label tags and avatars
all read it, so a hue means the same thing everywhere on a page — and a tag
is a slot number, never a colour. The field is an array rather than ten
colour roles: `Tokens` stays comparable, and the slots are not
`ColorToken`s, so a `.glimmer.go` file names a slot by its number, not as a
token.

| Slot | Name | Light (authored) | Dark (authored) |
|---|---|---|---|
| 1 | Indigo | `#5e6ad2` | `#929ef2` |
| 2 | Teal | `#1f9e8f` | `#4fc3b3` |
| 3 | Orange | `#f58518` | `#ffa94d` |
| 4 | Pink | `#d6458f` | `#f07ab5` |
| 5 | Purple | `#9b5dc4` | `#c28fe8` |
| 6 | Brown | `#9d755d` | `#be9a82` |
| 7 | Lime | `#8aa52b` | `#b5d05a` |
| 8 | Red | `#e45756` | `#ff8785` |
| 9 | Cyan | `#1aa3cc` | `#4cc9ec` |
| 10 | Green | `#54a24b` | `#7bc96f` |

The shipped themes author `theme.DefaultCategorical(dark)` (the names are
`theme.CategoricalNames`); a zero slot in any recipe takes the default hue
for its ground. Each slot is authored as the **Strong** hue, and
`CategoricalTone(slot)` derives three tones from it against the page
(`Surface`):

- **Strong** — the mark colour (a chart line, dot or bar): the hue mixed
  toward black on a light page or white on a dark one
  (`theme.CategoricalToward`) until it holds `render.MarkContrastMin` (3:1)
  against the page. Mixing toward black or white keeps the hue.
- **Soft** — the low-emphasis fill of a tag or an avatar: Strong mixed over
  the page at `render.SoftToneWeight`, raised until it separates by
  `render.SoftToneMinContrast` — the same rule as the soft status containers.
- **Ink** — the text and icon colour on Soft: Strong mixed the same way
  until it holds `theme.PaletteInkContrastMin` (5:1) on Soft — headroom over
  4.5:1 for small tag text.

The targets hold whatever hue a slot holds, so a user-chosen colour (a pale
yellow, say) cannot break them. A slot number wraps modulo ten (a negative
one is made positive). Read the tones through `Theme.CategoricalTone(slot)`,
which reads the ten tones the theme builder cached; `Tokens.CategoricalTone`
and `theme.CategoricalTones` are the uncached forms for code that holds only
tokens. Widgets never index `Categorical` raw.

The built tones and their ratios (Strong and Soft against `Surface`, Ink on
Soft), from `TestCategoricalSoftAndInk` (`go test -v -run
TestCategoricalSoftAndInk ./themes/`):

| Slot | Hue | Light Strong | Light Soft | Light Ink | Dark Strong | Dark Soft | Dark Ink |
|---|---|---|---|---|---|---|---|
| 1 | Indigo | `#5e6ad2` 3.90 | `#cecce9` 1.30 | `#424b95` 5.03 | `#929ef2` 6.29 | `#3c3d54` 1.49 | `#a4aef4` 5.00 |
| 2 | Teal | `#1d9687` 3.02 | `#c0d5d8` 1.27 | `#115c53` 5.13 | `#4fc3b3` 7.34 | `#2d4546` 1.54 | `#5bc7b8` 5.02 |
| 3 | Orange | `#cb6e13` 3.02 | `#e6cdbf` 1.26 | `#7f450b` 5.02 | `#ffa94d` 8.27 | `#543f30` 1.60 | `#ffa94d` 5.18 |
| 4 | Pink | `#d6458f` 3.41 | `#e8c4da` 1.31 | `#8b2c5c` 5.11 | `#f07ab5` 6.11 | `#503547` 1.45 | `#f293c3` 5.02 |
| 5 | Purple | `#9b5dc4` 3.67 | `#dbc9e6` 1.29 | `#6a4087` 5.01 | `#c28fe8` 6.29 | `#463952` 1.47 | `#cca2eb` 5.05 |
| 6 | Brown | `#9d755d` 3.39 | `#dccecf` 1.27 | `#674d3d` 5.09 | `#be9a82` 6.10 | `#453c3b` 1.47 | `#c9ac98` 5.01 |
| 7 | Lime | `#788f25` 3.03 | `#d4d4c3` 1.25 | `#4b5a17` 5.05 | `#b5d05a` 9.09 | `#434833` 1.66 | `#b5d05a` 5.48 |
| 8 | Red | `#e45756` 3.01 | `#ebc8ce` 1.27 | `#8d3535` 5.08 | `#ff8785` 6.79 | `#54383c` 1.50 | `#ff9694` 5.00 |
| 9 | Cyan | `#1791b5` 3.03 | `#bed4e3` 1.27 | `#0e5970` 5.11 | `#4cc9ec` 8.15 | `#2c4653` 1.58 | `#4cc9ec` 5.16 |
| 10 | Green | `#4e9645` 3.02 | `#cad5ca` 1.26 | `#315e2b` 5.02 | `#7bc96f` 7.81 | `#374637` 1.57 | `#7dca71` 5.04 |

In light, five hues darken to reach 3:1 (teal, orange, lime, cyan, green;
red already holds 3.01:1 as authored); every dark Strong already sits at
6.1–9.1:1, so the dark hues are kept as authored.

**Colour-vision separation.** Neighbouring slots are the colours most often
drawn side by side (series 1 and 2, adjacent tags), so the order is checked
for them. `TestCategoricalNeighboursSeparateUnderCVD` simulates protanopia
and deuteranopia (Machado, Oliveira and Fernandes 2009, severity 1.0, on
linear RGB) and requires every consecutive pair of Strong tones to sit at
least 0.045 apart in OKLab under normal vision and both simulations, in both
themes. The simulation exists only in that test file; glimmer has no runtime
colour-vision code. The worst neighbour per condition and theme:

| Theme | Condition | Worst neighbour | OKLab distance |
|---|---|---|---|
| light | normal | Brown → Lime | 0.124 |
| light | protanopia | Pink → Purple | 0.086 |
| light | deuteranopia | Lime → Red | 0.046 |
| dark | normal | Pink → Purple | 0.105 |
| dark | protanopia | Pink → Purple | 0.076 |
| dark | deuteranopia | Lime → Red | 0.077 |

**Why slots 6–10 are reordered.** The owner's order put cyan, lime, brown,
red and green in slots 6–10. Measured the same way, three neighbours in that
order collapse: brown → red is 0.017 (light) and 0.009 (dark) under
protanopia, red → green is 0.017 (dark) under deuteranopia, and purple →
cyan is 0.040 (light) under deuteranopia. Keeping the first five slots as
ordered and reordering 6–10 to brown, lime, red, cyan, green lifts the worst
neighbour to 0.046 with every other at least 0.058. A full reorder
(indigo, orange, pink, lime, teal, green, purple, brown, cyan, red) reaches
0.089 but moves the owner's first five slots, so the owner approved the
partial one.

## See also

- [Theme & tokens](theme-and-tokens.md) — the token vocabulary and the
  contrast rules these tones are derived under.
