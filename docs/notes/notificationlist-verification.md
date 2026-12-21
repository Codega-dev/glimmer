# NotificationList widget — visual verification

Each section pairs a PNG in `docs/shots/` with the state the variant claims
to demonstrate. Skim every section and flag any whose **Expect** does
not match the rendered image.

## notificationlist-default

![notificationlist-default](../shots/notificationlist-default.png)

**Config:** Default variant over a mixed-severity feed: warning/success/error/info rows, server and group scope chips, action buttons on rows with a label, no button on the label-less row, unread dots on the three unread rows.

**Expect:** Four two-line rows, each leading with its severity icon in the semantic colour (warning amber, success green, error red, info blue). Rows 1–3 carry a primary-coloured unread dot; row 4 (read) has none. 'Server' and 'Group' chips sit beside rows 1–2; no chip on the user-scoped rows. Trailing relative times ('3m', '2h', 'yesterday', a month-day). 'View', 'Details' and 'Retry' buttons on rows 1–3; no button — not a disabled one — on row 4.

## notificationlist-compact

![notificationlist-compact](../shots/notificationlist-compact.png)

**Config:** Compact variant over the same mixed-severity feed: headline-only rows, the detail line hidden, denser row padding.

**Expect:** The same four rows as notificationlist-default but single-line: headlines, severity icons, unread dots, scope chips, times and action buttons all present; no supporting-line text under any headline. Noticeably shorter rows than the Default shot at the same width.

## notificationlist-narrow

![notificationlist-narrow](../shots/notificationlist-narrow.png)

**Config:** Default variant at a narrow grant with ActionsOverflowNarrow: the body column's minimum plus the two action buttons' natural widths cannot fit, so both buttons fold into the trailing kebab menu rather than clipping.

**Expect:** The same four rows squeezed into a narrow column: headlines wrap, and no per-row 'View'/'Details'/'Retry' buttons or dismiss affordances are visible inline — each row ends in a single kebab affordance whose menu offers the row's actions by label (the button text, else 'Dismiss').

## notificationlist-empty

![notificationlist-empty](../shots/notificationlist-empty.png)

**Config:** Default variant bound to a source that returns no rows: the list shows its muted empty state instead of rows.

**Expect:** No rows, no buttons, no dots — a single centred muted 'No notifications' label on the surface. The label is chrome, not a row: nothing about it is clickable.

## notificationlist-empty-state

![notificationlist-empty-state](../shots/notificationlist-empty-state.png)

**Config:** Default variant bound to a source that returns no rows, with EmptyTitle "All caught up", EmptyHint "New notices will show up here" and EmptyAction "Refresh": the list shows its configured empty state instead of the muted label.

**Expect:** No rows — centred in the body: the inbox glyph, bold 'All caught up', the muted 'New notices will show up here' and a Filled 'Refresh' button with a leading plus; the muted 'No notifications' label is hidden.

## notificationlist-stack-single

![notificationlist-stack-single](../shots/notificationlist-stack-single.png)

**Config:** Stack variant (Standard surface), used as a single banner: ShowError posts one item and opens the list — the single-message API that makes a lone Stack read like an Alert.

**Expect:** A soft red banner — the same look an Error Alert rendered — with the error icon, body text 'Upload failed.', and a close ✕ at the right edge (ShowError's posted item is Dismissible).

## notificationlist-stack-mixed

![notificationlist-stack-mixed](../shots/notificationlist-stack-mixed.png)

**Config:** Stack variant (Standard surface) with four posted items spanning every severity — a feed can mix an error and an info row because severity is per-notice data, not a variant.

**Expect:** Four stacked soft banners top to bottom: info (blue), success (green), warning (amber), error (red). Each shows its tone icon and body text; the warning one is unread (shows its dot) and the rest are read.

## notificationlist-stack-filled

![notificationlist-stack-filled](../shots/notificationlist-stack-filled.png)

**Config:** Stack Filled variant: the saturated Filled surface instead of Stack's soft tone.

**Expect:** A saturated solid-red banner with a white error icon and white body text 'Something went wrong.' — distinctly bolder than the Standard stack shots.

## notificationlist-stack-outlined

![notificationlist-stack-outlined](../shots/notificationlist-stack-outlined.png)

**Config:** Stack Outlined variant: a border-only ring with a transparent fill instead of Stack's soft tone.

**Expect:** A banner with a thin red border, a near-white interior fill, a red error icon and red body text. No solid background.

## notificationlist-toasts-bottom-center

![notificationlist-toasts-bottom-center](../shots/notificationlist-toasts-bottom-center.png)

**Config:** Toasts variant (Inverse surface, Snackbar's dark tone-agnostic bar), default Anchor (bottom center). The toast is posted after the layout mounts, so it shows.

**Expect:** A dark pill-shaped bar centred near the bottom of the canvas with a white success icon and white text 'Deploy complete' / 'main is live on all six platforms.'. Nothing else on the canvas — Toasts take no inline layout space.

## notificationlist-toasts-top-right

![notificationlist-toasts-top-right](../shots/notificationlist-toasts-top-right.png)

**Config:** Toasts variant, Anchor set to top-right instead of the default bottom-center.

**Expect:** The same dark toast bar as the bottom-center shot, but anchored near the top-right corner of the canvas instead of the bottom.

## notificationlist-toasts-folded

![notificationlist-toasts-folded](../shots/notificationlist-toasts-folded.png)

**Config:** Toasts Light variant with five persistent toasts and MaxVisible 3: the newest three show newest-first and two older persistent toasts are folded behind the footer.

**Expect:** Three light surface toast cards stacked newest on top near the bottom, each casting a level-3 shadow, with a Surface-filled footer row reading '+2 more' below them.

## notificationlist-toasts-expanded

![notificationlist-toasts-expanded](../shots/notificationlist-toasts-expanded.png)

**Config:** Toasts Light variant with five persistent toasts expanded: every held toast shows newest-first and the footer holds the Show less and Close all text buttons.

**Expect:** Five light surface toast cards stacked newest on top, each casting a level-3 shadow, with a Surface-filled footer row holding the text buttons 'Show less' and 'Close all' below them.

## notificationlist-surface-standard

![notificationlist-surface-standard](../shots/notificationlist-surface-standard.png)

**Config:** Notice surface: Standard — the soft tone background (the default).

**Expect:** A pale red banner with a red error icon, red body text, and a close ✕.

## notificationlist-surface-filled

![notificationlist-surface-filled](../shots/notificationlist-surface-filled.png)

**Config:** Notice surface: Filled — the saturated background.

**Expect:** A saturated solid-red banner with a white error icon, white body text, and a white close ✕.

## notificationlist-surface-outlined

![notificationlist-surface-outlined](../shots/notificationlist-surface-outlined.png)

**Config:** Notice surface: Outlined — border-only, transparent fill.

**Expect:** A banner with a thin red border and a near-white interior, a red error icon, red body text, and a red close ✕. No solid background.

## notificationlist-surface-inverse

![notificationlist-surface-inverse](../shots/notificationlist-surface-inverse.png)

**Config:** Notice surface: Inverse — Snackbar's dark, tone-agnostic bar. Severity is still Error here, but Inverse ignores it: the bar renders the same dark tone for every severity.

**Expect:** A dark bar with light icon/text/close — NOT tinted red despite the Error severity, unlike the other four surface shots.

## notificationlist-surface-row

![notificationlist-surface-row](../shots/notificationlist-surface-row.png)

**Config:** Notice surface: Row — flat, for List rows: no fill, no ring, just the icon and ink on the bare canvas background.

**Expect:** No banner box at all: a red error icon and plain-ink body text sitting directly on the canvas background, with a close ✕ — the look every List row uses.

