# Dialog widget — visual verification

Each section pairs a PNG in `docs/shots/` with the state the variant claims
to demonstrate. Skim every section and flag any whose **Expect** does
not match the rendered image. Reference: https://mui.com/material-ui/react-dialog/.

## dialog-basic

![dialog-basic](../shots/dialog-basic.png)

**Config:** Basic dialog: title "Use location service?", three-line wrapped body text, Disagree + Agree text buttons. Mirrors the canonical MUI Dialog example.

**Expect:** Semi-transparent scrim darkens the canvas. A rounded SurfaceHigh surface sits above it with a drop shadow. "Use location service?" appears in a larger titleLarge font (~22px) pinned 24dp from the top edge. Three lines of body text fill the content area. "DISAGREE" and "AGREE" text buttons sit right-aligned in the footer, 8dp from the bottom edge.

## dialog-scrollable

![dialog-scrollable](../shots/dialog-scrollable.png)

**Config:** Scrollable dialog: title "Terms of Service", tall body content (~22 lines) that clearly overflows the capped body height (~12 lines visible), Decline + Accept buttons. Tests the M3 divider rule — 1px OutlineVariant lines appear at the title↔content and content↔actions boundaries when content overflows.

**Expect:** Scrim backdrop. "Terms of Service" in titleLarge. A thin horizontal OutlineVariant divider separates the title band from the body. Roughly 12 lines of body text are visible; the content is clearly cut off before the end, indicating scroll. A second divider separates the body from the "DECLINE" / "ACCEPT" footer. The two divider lines are the key visual signal for scrollability.

## dialog-form

![dialog-form](../shots/dialog-form.png)

**Config:** Form dialog: title "Subscribe to newsletter", a description label and a TextInput field stacked via vstack (no Container border), Cancel + Subscribe buttons. Mirrors MUI's "form dialog" example.

**Expect:** Scrim backdrop. "Subscribe to newsletter" in titleLarge. Below the title band, a brief description sentence, then an outlined TextInput labelled "Email address". No extra box or border around the form body. "CANCEL" and "SUBSCRIBE" text buttons sit right-aligned in the footer.

## dialog-fullscreen

![dialog-fullscreen](../shots/dialog-fullscreen.png)

**Config:** Full-screen dialog: Variant=DialogFullScreen makes the surface cover the entire canvas with no margin and no rounded corners. Mirrors MUI's fullScreen prop.

**Expect:** No scrim or margin — the dialog surface fills the entire canvas edge-to-edge with sharp corners. "Full-screen dialog" title in titleLarge at the top. Body text occupies the middle region. "CANCEL" and "OK" text buttons sit right-aligned in the footer.

## dialog-size-xs

![dialog-size-xs](../shots/dialog-size-xs.png)

**Config:** XS-capped dialog: MaxWidthVariant=XS (444px) keeps the surface narrower than the default SM (600px) cap, useful for compact confirmations.

**Expect:** Scrim backdrop. Dialog surface is noticeably narrower than the canvas width (444px vs 1060px canvas), with visible scrim margins on each side. Title and body text wrap to the narrower column. Action buttons right-aligned in the footer.

## dialog-size-md

![dialog-size-md](../shots/dialog-size-md.png)

**Config:** MD-capped dialog: MaxWidthVariant=MD (960px) produces a wide surface suitable for data-rich content like tables or comparison panels.

**Expect:** Scrim backdrop. Dialog surface spans ~960px of the 1060px canvas, with narrow scrim margins. Title and body text render in the wider column. Action buttons right-aligned in the footer.

## dialog-non-modal

![dialog-non-modal](../shots/dialog-non-modal.png)

**Config:** Non-modal cookie banner: AnchorBottom=true + HideBackdrop=true. Message text and action buttons share a single horizontal row at the bottom of the canvas. A 1px OutlineVariant line separates the banner from the page above. No scrim; no rounded corners. Mirrors MUI's cookie-banner non-modal pattern.

**Expect:** No scrim. Page text visible in the upper area. A compact full-width SurfaceHigh bar is flush against the bottom edge with sharp corners and no margin. A thin OutlineVariant line sits at the banner's top edge. "We use cookies to improve your experience." sits left-aligned; "DECLINE" and "ACCEPT" text buttons sit right-aligned — all in the same row.

## dialog-layout-host

![dialog-layout-host](../shots/dialog-layout-host.png)

**Config:** Layout-host dialog: built with d.SetLayout(VerticalLayout) + d.AddChild(...) instead of a single SetContent widget — the same path garnish's designer uses to give a Dialog a layout.

**Expect:** Scrim backdrop. "Edit profile" titleLarge. The body holds three evenly-spaced stacked rows — a description label and two outlined TextInputs (Name, Email address) — arranged by the dialog's own VerticalLayout with no wrapping Container. "CANCEL" and "SAVE" text buttons sit right-aligned in the footer.

