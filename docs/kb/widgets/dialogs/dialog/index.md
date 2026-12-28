# Dialog

Part of `dialogs` — package overview: [../index.md](../index.md).

A modal overlay whose layout mirrors MUI's Dialog. `NewDialog(id)`.

**Structure:**
- **Title** (optional) — the theme's **Title** text role (`theme.UITextStyleTitle`),
  drawn in a header band whose height is measured from the role. A title wider
  than the card wraps, and the band grows by one line for each wrapped line.
- **Content** — the body widget, set via `SetContent`, padded by `Padding`.
- **Actions** (optional) — right-aligned widgets in a fixed-height footer; add
  them with `AddAction` (which links their parent so clicks bubble to the dialog).

**Variants:** presentation is the variant axis, one variant per `DialogVariant`:

- [`Basic`](basic.md) — the centred modal on a scrim (the resting look).
- [`FullScreen`](full-screen.md) — covers the viewport, square corners, no scrim.
- [`AnchorTop`](anchor-top.md) / [`AnchorBottom`](anchor-bottom.md) — snaps to an
  edge at full width, like a banner or a bottom sheet.

Each pins `Variant`, so the choice is the variant picker's, not a per-instance
field. Within `Basic`, width is a per-instance setting: `MaxWidthVariant` selects
an MUI breakpoint cap (`DialogMaxWidthXS` 444px / `SM` 600px, the default / `MD`
960px / `LG` 1280px / `XL` 1920px / `None` to grow to content), and `MaxWidthPx`
overrides with a literal pixel cap and wins when both are set. Beyond that there
are no style variants — a dialog is a surface you fill. The shots on the variant
pages are blank because a dialog paints only while shown, and the shot tool never
shows it.

**Use when:** any modal interaction — a form, a confirmation, an alert. While
visible the dialog blocks events from the rest of the tree (mouse capture), and
ESC dismisses; `DismissOnBackdropClick` (default true) closes on an outside click.
`Scrollable` (default true) lets an over-tall body scroll with the wheel. When the body overflows, the scrolled content is inset by `Space(4)` at each end of its travel so the first and last lines clear the title/footer dividers; the viewport itself still reaches the dividers. A body that fits is untouched.

**Geometry** (all at the default 4px grid):

- **Insets:** content sits 24px (`InsetUnitXL`) from every card edge —
  `Padding` defaults to the `InsetUnitXL` role resolved at construction. The
  title line box starts 24px below the card top; an untitled dialog starts its
  content 24px below the top; action buttons end 24px above the card bottom.
- **Title band:** 24px top pad (`InsetUnitXL`) + the Title role's line height
  + 16px (`Space(4)`), the Material 3 16dp gap under the title — 60px at the
  default base. Measured at call time, so it re-measures when the theme
  changes.
- **Gaps:** 8px (`GapUnitDefault`) between adjacent action buttons and between
  the content and the action row.
- **Footer band:** 8px + the tallest action + 24px (72px for default 40px
  buttons). A trailing `Text`-variant action button is pulled outward by its
  `OpticalPad` so its label — not its invisible box — lands on the 24px inset.
- **Screen margin:** the dialog keeps 16px (`ScreenMarginUnits`) from each
  screen edge; the wheel step is `ScrollStepUnits` (32px). The in-dialog
  scrollbar stays 6px wide: a size, not spacing, deliberately fixed.

In a dark theme a floating (`Basic`) dialog carries a faint 1px `OutlineVariant`
border drawn by its style, because its shadow does not read on a near-black
scrim; light themes keep the shadow alone, and the anchored and full-screen
variants are unchanged.

Show it with `Open()` (or `Show(screenW, screenH)`, the sized primitive `Open` calls) and dismiss it with `Close()`. A dialog can be
attached anywhere in the tree (it still must be *in* the tree for focus/keyboard
routing) because rendering escapes to the overlay layer when visible. A dialog in a
child list takes no room and no gap — it implements `core.OutOfFlow`, so its
parent's layout never measures it, never moves it, and never gives it a slot,
open or closed; the dialog owns its screen-space bounds. In design mode
(`DesignMode`) it keeps its slot and paints inline instead. Dialogs are
not auto-dismissed by other dialogs, so they **stack** — pushing one closes any
open dropdown/menu/tooltip but leaves other dialogs in place.

**Alerts & confirms** are not separate types: compose them by giving a `Dialog` a
title, a body label as `Content`, and one or two action buttons (e.g. Cancel / OK)
via `AddAction`. For an inline (non-modal) status banner, reach for a
`display.NotificationList` Stack notice instead of a dialog.

## Saved properties in the catalog

Every property a page saves is a catalog field under its Go name (see
[How a catalog field is saved](../../../glimmer-files-and-catalog.md#how-a-catalog-field-is-saved)):
`Title` (Fields); `MaxWidthVariant`, `Variant`, `Scrollable`,
`DismissOnBackdropClick`, `FullWidth`, `HideBackdrop`, `BackdropBlur`,
`MaxWidthPx` and `Padding` (Features); `Fill` and `BackdropColor` (Style).
`Padding` sizes the frame, a layout contract, so it is a Feature.
`dialogs.DialogCatalogFields(dialog)` returns these lists with every closure
reading the `*Dialog` through `dialog`, so a widget that embeds a Dialog
(`files.OpenFileDialog`) lists the same declarations rather than a copy.
