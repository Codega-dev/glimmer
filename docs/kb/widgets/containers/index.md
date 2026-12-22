# Containers

Containers are the layout hosts: widgets whose job is to hold and arrange other
widgets. They compose a layout engine from package `layout` and feed their
children to it; some add chrome (a themed background, a draggable handle, a tab
strip) on top.

A note that surprises newcomers: **scrolling is a property, not a separate
widget.** The base `Container` becomes a scroll viewport by setting its overflow
mode — there is no standalone `ScrollArea`.

## Container

The base layout host. It paints a theme-styled background and arranges its
children inside themed padding, consulting the active theme on every `Measure` /
`Layout` / `Draw` so a padding change in the theme actually pushes children
inward.

It is also the **scroll viewport**. Set `OverflowX` / `OverflowY` and the
container clips overflowing content, reserves a scrollbar gutter, and accepts
wheel + thumb-drag scrolling.

**Variants:** none in the typed-enum sense, but it carries a `theme.ContainerVariant`
(or a named `VariantName`) that selects its themed surface style, and an
`Overflow` mode per axis:

- `OverflowVisible` (default) — unclipped; content's natural extent propagates up
  so an ancestor can grow.
- `OverflowHidden` — clips, no scrollbar, no wheel.
- `OverflowAuto` — scrollbar + wheel/drag only when content overflows.
- `OverflowScroll` — always reserves the gutter and shows the bar.

**Key API:** `NewContainer(id)`; `SetLayout` to attach a layout engine;
`OverflowX` / `OverflowY`; `ScrollTo(x, y)` / `ScrollOffset()`.

**Use when:** you need a panel, card, or any region that groups and lays out
children — and, by toggling overflow, whenever a region needs to scroll.

Implements `core.Revealer`: navigation scrolls the container so a routed
widget's bounds fall inside the viewport.

### ScrollState

Not a widget — the embeddable two-axis scroll mechanism (`offset`, thumb-drag,
wheel stepping, scrollbar chrome) that `Container` embeds. A host feeds it the
viewport rect and content size via `SetMetrics` and routes wheel/mouse events
into its handlers. You only touch this directly when building a *new* scrolling
container; for normal use, set `Container`'s overflow.

## Accordion

A header + body disclosure group. Clicking the header (which carries a chevron)
toggles the body open or closed with a reveal animation. The body is any widget
— typically a `Container` of section content; `NewAccordion` seeds an empty
vertical-layout body so it's always a valid drop target.

**Variants:** none as a typed enum. Configurable treatments: `IconPosition`
(`AccordionIconStart` / `AccordionIconEnd`) for an optional header icon, `Square`
(flush, no corner radius). `DisableGutters` is stored but not yet implemented, so it is not
exposed in the catalog or inspector.

**Key API:** `NewAccordion(id, title)`; `SetBody` / `Body()`; `SetExpanded` /
`Toggle`; `SubscribeToggled(fn)`; `SetTitle`.

**Use when:** inspector sections, side panels, FAQ-style disclosure.

Implements `core.Revealer`: navigation expands the section holding a routed
widget.

### AccordionGroup

Composes multiple `Accordion`s and, when `Exclusive` is true (the default),
keeps at most one open at a time — opening one collapses the others. `Spacing`
sets the vertical gap.

**Use when:** a set of related sections where only one should be open at once.

## Drawer

A panel that slides in from a screen edge to host navigation or supplementary
content. Anchored to the bottom edge with `ShowHandle = true`, it is also the M3
bottom sheet — there is no separate widget for that case. Content is composed via
`AddChild` and laid out to fill the drawer interior.

**Variants:**

- `Anchor`: `DrawerLeft` (default) / `DrawerRight` / `DrawerTop` / `DrawerBottom`.
- `Variant`: `DrawerTemporary` (default — overlays content, dismisses on
  outside-click, rounded trailing corners) / `DrawerPersistent` (pushes content,
  manual open/close) / `DrawerPermanent` (always visible — the sidebar pattern).

**Key API:** `NewDrawer(id)`; `Open` / `Toggle()`; `Size` (off-axis extent;
0 → 240dp default); `ShowHandle` (the bottom-sheet grip, Top/Bottom only).

**Use when:** navigation drawers, side panels, and bottom sheets.

Implements `core.Revealer`: navigation opens a temporary drawer holding a
routed widget.

## Splitter

Divides its area between two children with a draggable handle. `Ratio` (0..1) is
the fraction given to the first child; dragging the handle updates it (clamped to
5%–95%).

**Variants:** `Orientation` — `SplitterVertical` (children side by side, default)
or `SplitterHorizontal` (stacked top/bottom).

**Key API:** `NewSplitter(id, orientation)`; `SetChildren(first, second)` (or the
generic `AddChild`, which fills `First` then `Second`); `Ratio`; `HandleSize`.

**Use when:** a resizable two-pane layout (editor + preview, list + detail).

## StackedWidget

Shows exactly one of its pages at a time, like Qt's `QStackedWidget`. Only the
active page is laid out, drawn, and hit-tested; the others keep their parent link
but are inert. Typically driven by a `TabView` strip or a sidebar list.

**Variants:** none.

**Key API:** `NewStackedWidget(id)`; `AddPage(w)` (the first becomes active);
`Select(idx)`; `ActivePage()`; `SubscribePageChanged(fn)`; `Count` / `Pages` /
`PageAt`. `FindByID` resolves widgets inside inactive pages via `AllChildren`.

**Use when:** wizard steps, tab content, or any "swap one of N panels" surface
where you drive selection yourself.

Implements `core.Revealer`: navigation shows the page holding a routed
widget.

## TabView

A tab strip next to a content area. The content area is a `StackedWidget` whose
active page mirrors the selected tab button; the strip is backed by a
`ButtonGroup`, so `group.Len() == stack.PageCount()` always holds. Supports
horizontal strips and a left-edge vertical rail (the navigation-rail shape).

**Variants:**

- `Variant` (horizontal only): `TabVariantStandard` (natural label widths,
  default) / `TabVariantFullWidth` (equal share each) / `TabVariantScrollable`
  (natural widths, wheel-scroll with edge chevrons).
- `Emphasis`: `TabSecondary` (default, full-width 3dp indicator) / `TabPrimary`
  (label-width indicator, rounded top corners).
- Layout/treatment flags: `Vertical` (left-edge rail), `IconOnly` (vertical —
  glyph alone, label → tooltip), `NavRail` (vertical — M3 nav-rail cells with a
  pill behind the selected one), `Centered` (standard only), `Closable` (per-tab
  ✕).

**Key API:** `NewTabView(id)`; `AddTab(label, content)`; `AddActionTab` /
`AddMenuAction` / `AddSpacer` for rail composition; `Select(idx)` / `Active()`;
`SetTabIcon` / `SetTabLabel` / `SetTabBadge` / `SetTabTooltip`;
`SubscribeTabChanged(fn)`; `OnTabClose`.

**Use when:** top-level page navigation, document tabs, or a navigation rail.

Implements `core.Revealer`: navigation selects the tab whose page holds a
routed widget.

## AppShell

The application frame: a navigation chrome around a set of pages, one shown at
a time, plus three host-fillable areas (brand, header, actions). It is the
widget a host installs as its `nav.PageHost`.

**Variants:** `Nav` (a `ShellNav` enum, one built-in variant per value):
`ShellRail` (default) / `ShellTopTabs` / `ShellDrawer` / `ShellSidebar` /
`ShellSearchHeader` / `ShellTopBar` — each placing the areas differently (rail
with the brand on top, a bar of tabs, a drawer behind a hamburger, a permanent
sidebar, a search bar, or one top bar).

**Key API:** `NewAppShell(id)`; `AddPage(title, icon, content) int` /
`PageCount` / `PageAt` / `Active` / `Select` / `SubscribePageChanged` (the
`nav.PageHost` set); `SetPageTitle` / `SetPageIcon` /
`SetPageBadgeCount` / `PageBadgeCountAt`; `Brand()` / `Header()` / `Actions()`;
`SetNav`.

**Use when:** you are building an application shell with navigation between
pages.

Implements `core.Revealer`: navigation selects the page holding a routed
widget and opens the drawer under the Drawer variant.

## See also

- [Navigation](../../navigation.md) — every widget's URL and the `Revealer` walk.
- [Layout](../../layout.md) — the layout engines containers feed their children to.
- [Widget reference](index.md) · [Back to the KB index](../index.md)

## Not yet written up

These widgets have a page seeded from the catalog summary; the prose
is still to be written.

- **[Accordion](accordion/index.md)** — Collapsible titled section.
- **[Card](card/index.md)** — M3 card: media, headline, supporting text, and actions on a tonal surface.
- **[Container](container/index.md)** — Theme-styled background host (Filled / Outlined / Plain).
- **[Drawer](drawer/index.md)** — Slide-in side panel. MUI Drawer.
- **[Splitter](splitter/index.md)** — Draggable divider between two siblings.
- **[StackedWidget](stacked-widget/index.md)** — Single-active-page stack (Qt's QStackedWidget). TabView composes one internally.
- **[Stepper](stepper/index.md)** — Ordered step progress: numbered nodes + connectors (Horizontal / Vertical, linear / non-linear).
- **[TabView](tab-view/index.md)** — Tab strip plus stacked content (Standard / FullWidth / Scrollable).
