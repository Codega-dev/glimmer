# Accordion

Part of `inputs` (catalog category `containers`) — category overview: [../index.md](../index.md).

Collapsible titled section.

<!-- seeded from the catalog summary; not yet written up -->

## Variants

Three built-in catalog variants, each pinning the `Variant` field
(`AccordionVariant`; registered by `registerAccordionVariants`, called from
the `Accordion` base's `init` in `inputs/accordion_catalog.go`):

- **Rounded** (default) — a framed section: a 48 tall header band filled
  with `SurfaceDim`, the title in the Title style, the chevron at the
  far edge, a divider under the header and an `OutlineVariant` outline with
  soft corners. [rounded.md](rounded.md)
- **Square** — Rounded with flush square edges, for stacked sections that
  share borders (MUI's `square` prop). [square.md](square.md)
- **Bare** — no chrome at all: no outline, no fill, no divider. The header
  has no padding and is exactly one line of its text tall; `SetVariant`
  drops the header from the Title style to the inherited body-text face
  (leaving Bare restores Title), and the title derives the muted
  `OnSurfaceVariant` tone, brightening to `OnSurface` on hover (the
  `TextColor` slot still wins). The chevron is one text line square and
  sits `Space(1)` after the title instead of at the far edge. The default
  body is flush, `Space(1)` below the header line. This is how chat products
  show reasoning, and it is the chat's Thinking disclosure. Its inspector
  offers Title, Icon, Icon position, Expanded and Text color; Fill and the
  border slots are what Bare decides away. Shots: `docs/shots/accordion-bare.png`,
  `docs/shots/accordion-bare-collapsed.png`. [bare.md](bare.md)

## Title input

The title is a bindable input (`title: string` via `SetTitle`), so an
Accordion can serve as a container row template: one stamped section per
row, titled by column or by a registry value function through the same
input every display widget takes.

## Header actions

An optional trailing action slot sits between the title and the chevron:
`AddHeaderAction` with `HeaderAction{ID, Label, Icon, Variant}` entries
returns the action's `*Button`, so presses are observed with
`SubscribeClicked`. Action presses are consumed by their buttons and never
toggle the section. ReviewPanel's action row (`ReviewAction`) follows the
same shape, plus per-press publish.

## Where tall content scrolls

An Accordion has no stretch weight, so a column keeps it at its natural height; the host column scrolls when the content outgrows it.
