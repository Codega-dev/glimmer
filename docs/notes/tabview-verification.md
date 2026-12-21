# TabView widget — visual verification

Each section pairs a PNG in `docs/shots/` with the state the variant claims
to demonstrate. Skim every section and flag any whose **Expect** does
not match the rendered image. Reference: https://mui.com/material-ui/react-tabs/.

## tabview-standard

![tabview-standard](../shots/tabview-standard.png)

**Config:** Default TabView, three tabs, Variant=Standard. Tab 0 active — the active-tab Primary underline sits under the first label.

**Expect:** Strip across the top with three left-aligned tab labels ('One', 'Two', 'Three'). 3dp Primary underline beneath 'One'. Content area below shows 'Page 1 content'.

## tabview-primary-emphasis

![tabview-primary-emphasis](../shots/tabview-primary-emphasis.png)

**Config:** TabView with Emphasis=TabPrimary + FullWidth tabs — the M3 primary-tab style. The active indicator is a label-width bar with rounded top corners, clearly shorter than the (wide) tab slot.

**Expect:** Three equal-width tabs; beneath the centred 'One' label a short, rounded-top Primary indicator the width of the label — not the full tab slot.

## tabview-standard-active-mid

![tabview-standard-active-mid](../shots/tabview-standard-active-mid.png)

**Config:** Same Standard variant, but tab 1 is selected — the Primary indicator has moved to the middle label.

**Expect:** Three tab labels at the top; 3dp Primary underline beneath the middle label ('Two'). Content area shows 'Page 2 content'.

## tabview-fullwidth

![tabview-fullwidth](../shots/tabview-fullwidth.png)

**Config:** Variant=TabVariantFullWidth — each of the three tabs claims an equal third of the strip width, regardless of label length.

**Expect:** Three tab buttons spanning the full strip in equal thirds. Active indicator under the first tab. Labels centered within their slots.

## tabview-scrollable

![tabview-scrollable](../shots/tabview-scrollable.png)

**Config:** Eight long-labelled tabs with the strip capped at 320px wide (Standard — overflow pans automatically). A wheel gesture drives scrollX past zero so the first tab is partially hidden and both edge chevrons are usable.

**Expect:** Strip with chevron-left and chevron-right arrows in OnSurfaceVariant tone at the left/right edges (both active because there's overflow on both sides), the middle band showing the visible slice of tabs clipped to the inner span.

## tabview-centered

![tabview-centered](../shots/tabview-centered.png)

**Config:** Variant=Standard + Centered=true. Three short tabs, natural width well under the strip — the run is horizontally centered.

**Expect:** Three tab labels grouped in the middle of the strip with equal left/right margins; not anchored to the left edge.

## tabview-single-tab

![tabview-single-tab](../shots/tabview-single-tab.png)

**Config:** Edge case: only one tab. Strip still draws the divider; the lone tab is active and its underline spans its natural width.

**Expect:** One tab labelled 'Only' at the top-left, with a Primary underline beneath it. Content area below shows 'Page only'.

## tabview-many-tabs-no-scroll

![tabview-many-tabs-no-scroll](../shots/tabview-many-tabs-no-scroll.png)

**Config:** Five short tabs in a wide-enough strip — Variant=Standard so each tab takes its natural width, no overflow, no scrolling.

**Expect:** Five short tab labels (A B C D E) left-aligned across the strip with their natural widths; no scroll affordance, full strip visible.

## tabview-many-tabs-scrollable-editor

![tabview-many-tabs-scrollable-editor](../shots/tabview-many-tabs-scrollable-editor.png)

**Config:** Same eight long file-name tabs as tabview-many-tabs-overflow on a standard strip. Tabs keep their natural widths; the strip overflows via wheel + edge chevrons instead of clipping.

**Expect:** Tab strip with a chevron-right arrow at the right edge (the left chevron appears once the strip scrolls). Tab labels fit at natural widths inside the inner span; the rightmost tab(s) are off-screen but reachable via the right chevron / mouse wheel. No tab is silently clipped at the strip edge.

## tabview-with-icons

![tabview-with-icons](../shots/tabview-with-icons.png)

**Config:** Each tab carries a leading Material Symbols icon set via SetTabIcon. The icon renders to the left of the label via the underlying Button's StartIcon path (sized to 18dp so it doesn't crowd the active-tab underline).

**Expect:** Three tabs labelled 'Home', 'Search', 'Settings' each with an icon glyph to the left of the label, all three fully inside the widget. Active underline under the first tab.

## tabview-with-badges

![tabview-with-badges](../shots/tabview-with-badges.png)

**Config:** Mix of label widths and badge variants: a long-label dot tab ('Notifications'), a short-label dot tab ('Drafts'), a single-digit count tab ('Spam' = 5), and a multi-digit count tab ('Updates' = 42). Dots anchor at the end of their label (X = label end + small inset, Y = top inset). Single-digit counts render as a true circle in UIFaceSmall; multi-digit counts grow horizontally into a rounded pill.

**Expect:** Five tabs ('Inbox', 'Notifications', 'Drafts', 'Spam', 'Updates'). 'Notifications' and 'Drafts' each have a small Primary dot right after the last letter, near the top edge — at different X positions because the labels are different widths. 'Spam' has an Error-toned '5' circle; 'Updates' has a wider '42' pill — both with the count centered vertically and horizontally in the badge, in the smaller UI font.

## tabview-count-badges

![tabview-count-badges](../shots/tabview-count-badges.png)

**Config:** Tabs Inbox, Drafts, Sent with count badges via SetTabBadgeCount: Inbox 12, Drafts 3, Sent none. Inbox selected.

**Expect:** Three tabs ('Inbox', 'Drafts', 'Sent'). 'Inbox' shows a count badge reading '12', 'Drafts' shows '3', 'Sent' shows no badge. Inbox is the active tab with its underline.

## tabview-tab-with-tooltip

![tabview-tab-with-tooltip](../shots/tabview-tab-with-tooltip.png)

**Config:** Tab 1 carries an explicit SetTabTooltip text. The tooltip is dormant in a static shot (the pointer isn't hovering it), but the field is set — the state assertion proves it.

**Expect:** Three tabs ('Edit', 'Preview', 'Diff'). Visually identical to the standard shot; the tooltip on 'Preview' only appears on hover at runtime.

## tabview-vertical

![tabview-vertical](../shots/tabview-vertical.png)

**Config:** Vertical=true — left-edge rail with content on the right. Four tabs, labels visible. Active indicator is a 3dp Primary bar on the rail's right edge.

**Expect:** Left rail (default 160px wide) holding four uppercase labels ('HOME', 'INBOX', 'OUTBOX', 'TRASH') stacked vertically. Primary 3dp vertical bar on the rail's right edge aligned with the active (first) row. Content 'Home page' to the right of the rail.

## tabview-vertical-icon-only

![tabview-vertical-icon-only](../shots/tabview-vertical-icon-only.png)

**Config:** Vertical + IconOnly — labels demoted to tooltips; only the icon glyphs render in the rail. With IconOnly set and RailWidth unset, the rail auto-narrows to 48dp — just wide enough to seat the 18dp icon with breathing room for the state-layer hover ring, no empty drawer expanse.

**Expect:** Tight 48dp rail with three icon glyphs stacked vertically and no labels under them. Primary 3dp vertical bar on the rail's right edge aligned with the first icon. Content 'Home page' to the right takes nearly all of the canvas width.

## tabview-vertical-narrow-rail

![tabview-vertical-narrow-rail](../shots/tabview-vertical-narrow-rail.png)

**Config:** Vertical with RailWidth=80 — a narrower rail than the 160px default. Labels still visible but the rail occupies less horizontal real estate.

**Expect:** Left rail noticeably narrower than the default (80px). Three uppercase short labels stacked. Content 'Item 1' to the right takes most of the canvas width.

## tabview-closable

![tabview-closable](../shots/tabview-closable.png)

**Config:** Closable=true with no tab hovered — the active tab shows its close × at rest; the other tabs reveal theirs only on hover (Chrome / VS Code convention).

**Expect:** Three tabs ('File 1', 'File 2', 'File 3'). Active 'File 1' shows its ×; 'File 2' and 'File 3' show none and their labels sit centred in their tabs. Active indicator under 'File 1'.

## tabview-closable-hovered

![tabview-closable-hovered](../shots/tabview-closable-hovered.png)

**Config:** Closable=true with the middle tab hovered — the active tab and the hovered tab each show their ×, anchored in their top-right corners.

**Expect:** Three tabs ('File 1', 'File 2', 'File 3'). 'File 1' (active) and 'File 2' (hovered, slightly darker label) each show a small × in their top-right corner; 'File 3' shows none.

## tabview-closable-dirty-dot

![tabview-closable-dirty-dot](../shots/tabview-closable-dirty-dot.png)

**Config:** Closable=true + a dirty-dot Badge on the middle tab ('widget.go'). No tab hovered. The active tab ('layout.go') shows its close × at rest; on the badged tab the dot occupies the close-button slot at the tab's top-right corner, signaling the unsaved state.

**Expect:** Three tabs ('layout.go', 'widget.go', 'button.go'). The active tab 'layout.go' shows its × in its top-right corner. 'widget.go' shows a small Primary dot in its top-right corner, with no × beside it. 'button.go' shows no corner affordance.

## tabview-closable-dirty-hovered

![tabview-closable-dirty-hovered](../shots/tabview-closable-dirty-hovered.png)

**Config:** Same dirty-tab scaffold as tabview-closable-dirty-dot, but the dirty tab ('widget.go') is hovered. The active tab ('layout.go') shows its × at rest, and on the hovered tab the close × wins the corner slot so the user can still close a dirty file — this is the swap-on-hover convention from VS Code / IntelliJ. The dot is hidden while the × is visible.

**Expect:** Three tabs ('layout.go', 'widget.go', 'button.go'). 'widget.go' shows a small × in its top-right corner; the dirty dot is NOT visible while the tab is hovered. The active tab 'layout.go' shows its × too; 'button.go' has no corner affordance. Before the fix to TabView.shouldPaintCloseAt, the dot stayed and the × never painted — making it impossible to close a dirty tab via the mouse.

## tabview-closable-one-tab

![tabview-closable-one-tab](../shots/tabview-closable-one-tab.png)

**Config:** Closable=true on the single-tab edge case, not hovered — the tab is the active one, so its close × shows at rest, same as the active tab of the multi-tab case.

**Expect:** One tab labelled 'Only' showing its × (the active tab always shows it). Active indicator spans the tab's full width.

## tabview-with-add-button

![tabview-with-add-button](../shots/tabview-with-add-button.png)

**Config:** ShowAddButton=true with a designer-add subscriber — TabView renders a '+' affordance at the right edge of the strip. The button appears only when the field opts in; a subscription alone reserves nothing. Hosts (e.g. garnish's designer) use this to surface 'add tab' from the canvas.

**Expect:** Three tabs left-aligned across the strip with a small '+' button anchored to the right edge of the strip. The '+' sits on a SurfaceHigh fill with a left divider.

## tabview-scrollable-with-add-button

![tabview-scrollable-with-add-button](../shots/tabview-scrollable-with-add-button.png)

**Config:** Overflowing strip capped at 320px wide plus ShowAddButton. The left chevron sits at the strip edge; the right chevron sits left of the '+' slot; the '+' anchors to the strip's right edge.

**Expect:** Strip with a chevron-left at the left edge, visible middle tabs, a chevron-right, then a '+' button at the right edge. No chevron hides under the '+'.

## tabview-vertical-spacer

![tabview-vertical-spacer](../shots/tabview-vertical-spacer.png)

**Config:** Vertical rail with a spacer between two tab groups. AddTab → AddTab → AddSpacer → AddTab pushes the trailing destination to the bottom of the rail — the M3 Navigation Rail / VS Code activity-bar pattern. The spacer occupies the leftover main-axis space; railHasSpacer() expands the rail to fill the canvas height so the spacer has room to claim.

**Expect:** Left rail (160px) with three uppercase labels: 'HOME' and 'INBOX' clustered at the top, then a large empty band, then 'TRASH' anchored near the bottom of the rail. Primary 3dp vertical bar on the rail's right edge aligned with 'HOME' (active). Content 'Home page' to the right of the rail.

## tabview-horizontal-spacer

![tabview-horizontal-spacer](../shots/tabview-horizontal-spacer.png)

**Config:** Horizontal strip with a spacer between two tab groups. AddTab → AddTab → AddSpacer → AddTab pushes the trailing tab to the right edge of the strip — useful when a 'Help' / 'Profile' tab should sit far from the primary navigation.

**Expect:** Strip across the top. Tabs 'One' and 'Two' clustered at the left; a large empty band in the middle; 'Help' anchored to the right edge of the strip (before the right border). 3dp Primary underline beneath 'One' (active). Content area below shows 'Page 1 content'.

## tabview-vertical-action-trailing

![tabview-vertical-action-trailing](../shots/tabview-vertical-action-trailing.png)

**Config:** Vertical rail with an action button trailing the destination tabs (no spacer). AddActionTab renders a tab-styled button whose click fires a callback instead of selecting — useful for 'Settings' or 'Profile' triggers that open a menu / dialog rather than swap content. The action never shows the active-tab indicator.

**Expect:** Left rail (160px) with two uppercase labels 'HOME' and 'INBOX' at the top — and an 'OPEN MENU' entry beneath them styled identically to the tabs. Primary 3dp vertical bar on the rail's right edge aligned with 'HOME' (active). 'OPEN MENU' carries no indicator regardless of clicks. Content 'Home page' to the right of the rail.

## tabview-vertical-spacer-and-action

![tabview-vertical-spacer-and-action](../shots/tabview-vertical-spacer-and-action.png)

**Config:** Vertical rail in the typical 'destinations + spacer + settings action' VS Code / Slack composition. AddTab → AddTab → AddSpacer → AddActionTab places two destinations at the top, the spacer fills the leftover height, and the action button pins itself to the bottom — fires its callback (opens a menu) without ever becoming the active tab.

**Expect:** Left rail (160px) with 'HOME' and 'INBOX' clustered at the top, a large empty band, then 'SETTINGS' anchored at the bottom of the rail. Primary 3dp vertical bar on the rail's right edge aligned with 'HOME' (active). 'SETTINGS' never shows the indicator. Content 'Home page' to the right of the rail.

## tabview-custom-strip-height

![tabview-custom-strip-height](../shots/tabview-custom-strip-height.png)

**Config:** StripHeight=48 — a taller strip than the 32px default. The active underline still sits 3dp from the strip's bottom.

**Expect:** Visibly taller strip (48px) than the standard shot. Three labels, active underline under tab 0. Content area takes up correspondingly less of the canvas height.

