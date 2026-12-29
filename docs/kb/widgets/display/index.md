# Display

Display widgets present information; most are non-interactive (a few, like
`Link` and `NotificationList`, carry a click or a close affordance, but their
job is presentation, not data entry). They paint with theme tokens and, where
it makes sense, take inspiration from MUI's component vocabulary for their
variants.

- **[Label](label/index.md)** — Text rendering with selectable UI text-style variants.
- **[Link](link/index.md)** — Inline clickable text with hover underline + keyboard activation. MUI Link.
- **[Discussion](discussion/index.md)** — One general discussion thread (notes, messages, anchored comments, suggestions, mentions) with replies and a pinned composer, driven by a `DiscussionSource`.
- **[NotificationList](notification-list/index.md)** — A feed of `Notice` items (icon, title, wrapped body, action, close) presented as a List (Tree-backed rows), a Stack (vertical banners), or floating Toasts. Alert and AlertGroup are now a Stack; Snackbar is now Toasts.
- **[Image](image/index.md)** — Static or path-loaded image with object-fit scaling.
- **[Avatar](avatar/index.md)** — Initials/icon portrait in a circular or rounded frame. MUI Avatar.
- **[Badge](badge/index.md)** — Small indicator dot or numeric count overlay.
- **[Backdrop](backdrop/index.md)** — Translucent full-screen scrim. MUI Backdrop.
- **[Skeleton](skeleton/index.md)** — Loading-state placeholder. MUI Skeleton.
- **[Separator](separator/index.md)** — Line divider with optional label.
- **[Spacer](spacer/index.md)** — Empty flex spacer — adapts to its parent layout's main axis (row or column).
- **[ProgressBar](progress-bar/index.md)** — Progress indicator — linear bar or circular ring (determinate or indeterminate).
- **[ToolTip](tool-tip/index.md)** — Hover popup with MUI-style placement.

### Popover

The reusable anchored, dismissible floating surface that every dropdown, menu,
and picker composes — instead of re-implementing popup + anchor math + dismissal.
It hosts a single content widget in an anchored "paper," lives on the hit-tested
popup layer, follows its trigger every frame, and flips above when there's no
room below. The content owns its own body rendering; the popover only paints the
paper chrome.

**Variants:** none (geometry flags only).

**Key props:** `MatchAnchorWidth` (the select/dropdown shape), `PreferAbove`,
`MinWidth`, `Fixed` (pin to content height, never crop); `Show` / `Dismiss`;
`SetOnDismiss`. Constructor `NewPopover(id, anchor, content)`.

Content wider than the screen is measured again for the screen's width, so a
panel that can wrap fits a phone.

**Use when:** building a custom anchored overlay; for menus and selects, reach
for the higher-level widgets that already compose it.

### Dropdown helpers

`dropdown.go` is not a widget but a set of paint helpers — `DropdownPaperPadY`
(the paper's vertical inset), `MenuSurfaceChrome` (the paper style every
menu-like surface sits on), `DrawDropdownChrome`, `DrawDropdownScrollbar` and
`DrawHoverOverlay` — shared by `Popover`, `MenuBar` and the dropdown list to
paint dropdown bodies consistently.

## See also

- [Inputs](../inputs/index.md) — the interactive controls (buttons, fields, pickers).
- [Theme & tokens](../../theme-and-tokens.md) — the values these widgets paint with.
- [Widget reference](index.md) · [Back to the KB index](../index.md)
