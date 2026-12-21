# ToolTip widget — visual verification

Each section pairs a PNG in `docs/shots/` with the state the variant claims
to demonstrate. Skim every section and flag any whose **Expect** does
not match the rendered image. Reference: https://m3.material.io/components/tooltips/specs.

## tooltip-plain

![tooltip-plain](../shots/tooltip-plain.png)

**Config:** Plain M3 tooltip: short single-line text anchored below an outlined button, shown via Open(). PlacementBottom, no arrow.

**Expect:** An outlined "Save" button near the top. Directly below it, a small dark inverse-surface chip with light text "Save your changes" and 4dp rounded corners. Compact 8x4 padding; the chip is centered under the button.

## tooltip-plain-arrow

![tooltip-plain-arrow](../shots/tooltip-plain-arrow.png)

**Config:** Plain tooltip with Arrow=true and PlacementTop: a triangle points down at the anchor from a tooltip sitting above it.

**Expect:** An outlined "Delete" button near the bottom. Above it, a dark inverse-surface chip "Remove this item" with a small triangle on its lower edge pointing down at the button.

## tooltip-rich

![tooltip-rich](../shots/tooltip-rich.png)

**Config:** M3 rich tooltip: Surface card with a subhead, a wrapped supporting paragraph, and two text action buttons. Anchored below the button; interactive (actions clickable; dismiss on click-outside) in the running app.

**Expect:** An outlined "Features" button near the top. Below it, a light Surface card with a drop shadow and 12dp rounded corners: a bold "Rich tooltip" subhead (OnSurface), a muted multi-line supporting paragraph (OnSurfaceVariant) that wraps within ~320px, then a bottom row of two text buttons "Dismiss" and "Learn more".

## tooltip-rich-no-actions

![tooltip-rich-no-actions](../shots/tooltip-rich-no-actions.png)

**Config:** Rich tooltip without actions: subhead + supporting text only — the minimal rich variant (actions are optional in the M3 spec).

**Expect:** An outlined "Info" button near the top. Below it, a Surface card with a shadow and 12dp corners holding a bold "Keyboard shortcuts" subhead and a muted supporting paragraph. No action-button row.

