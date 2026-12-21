# Button widget — visual verification

Each section pairs a PNG in `docs/shots/` with the state the variant claims
to demonstrate. Skim every section and flag any whose **Expect** does
not match the rendered image. Reference: https://mui.com/material-ui/react-button/.

## button-filled

![button-filled](../shots/button-filled.png)

**Config:** Default Filled variant (MUI 'contained' Button): Primary fill, OnPrimary label, no border, M3 elevation 0 at rest.

**Expect:** Filled pill with the Primary tone background, 'Submit' in OnPrimary text, fully-rounded corners (RadiusXL=28), no visible border.

## button-outlined

![button-outlined](../shots/button-outlined.png)

**Config:** Outlined variant: transparent fill, Outline-toned border, Primary label.

**Expect:** Transparent pill with a 1dp Outline-coloured border, 'Cancel' label in Primary tone, no inner fill.

## button-elevated

![button-elevated](../shots/button-elevated.png)

**Config:** Elevated variant: SurfaceLow fill with an M3 elevation-1 shadow, Primary label.

**Expect:** Pill with the very light Surface-level fill sitting on a soft shadow, 'Upload' in Primary tone, no border.

## button-text

![button-text](../shots/button-text.png)

**Config:** Text variant: transparent at rest, Primary label only — the lowest-emphasis M3 button.

**Expect:** No fill, no border. Just 'Learn more' rendered in Primary tone with the same M3 padding as the other variants.

## button-tab

![button-tab](../shots/button-tab.png)

**Config:** Tab variant in its idle (unchecked) state: rectangular tab-strip button used by TabView.

**Expect:** Rectangular (not pill) button with no fill, 'Tab one' in OnSurfaceVariant (muted) tone, no underline.

## button-tab-selected

![button-tab-selected](../shots/button-tab-selected.png)

**Config:** Tab variant with Checked=true — the active tab in a TabView strip.

**Expect:** Rectangular tab with 'Active tab' rendered in Primary tone; the underlying CheckedStyle paints the M3 tab indicator (Primary-toned underline / strip).

## button-filled-disabled

![button-filled-disabled](../shots/button-filled-disabled.png)

**Config:** Filled variant with Enabled=false — clicks suppressed and disabled tone applied.

**Expect:** Pill rendered in the Disabled tone (low-opacity OnSurface fill, OnSurface @ 38% label). No state-layer on hover.

## button-outlined-disabled

![button-outlined-disabled](../shots/button-outlined-disabled.png)

**Config:** Outlined variant disabled — border + label both faded.

**Expect:** Transparent pill with the Outline-coloured border and label both rendered at the disabled (~38%) opacity. No state layer on hover.

## button-text-disabled

![button-text-disabled](../shots/button-text-disabled.png)

**Config:** Text variant disabled — label only, faded.

**Expect:** No fill, no border. 'Learn more' rendered in the disabled tone (~38% OnSurface).

## button-start-icon

![button-start-icon](../shots/button-start-icon.png)

**Config:** Filled with a leading 'save' icon (MUI Button.startIcon).

**Expect:** Filled pill with the Material 'save' glyph tinted to OnPrimary on the leading edge, a 4dp gap, then the 'Save' label.

## button-end-icon

![button-end-icon](../shots/button-end-icon.png)

**Config:** Filled with a trailing 'arrow_forward' icon (MUI Button.endIcon).

**Expect:** Filled pill: 'Continue' label followed by a 4dp gap and the Material 'arrow_forward' glyph tinted to OnPrimary on the trailing edge.

## button-start-and-end-icon

![button-start-and-end-icon](../shots/button-start-and-end-icon.png)

**Config:** Filled with BOTH startIcon ('cloud') and endIcon ('arrow_forward') — verifies icon slots render independently.

**Expect:** Filled pill: leading 'cloud' glyph, 4dp gap, 'Upload' label, 4dp gap, trailing 'arrow_forward' glyph. All icons tinted to OnPrimary.

## button-size-small

![button-size-small](../shots/button-size-small.png)

**Config:** Filled at Size=Small — denser vertical padding (≈SpacingCompact, ~32dp pill).

**Expect:** Visibly shorter pill than the default Filled shot; same horizontal padding, smaller top/bottom inset.

## button-size-large

![button-size-large](../shots/button-size-large.png)

**Config:** Filled at Size=Large — taller vertical padding (≈SpacingMd, ~48dp pill).

**Expect:** Visibly taller pill than the default Filled shot; same horizontal padding, larger top/bottom inset.

## button-loading

![button-loading](../shots/button-loading.png)

**Config:** Filled with Loading=true (MUI loading prop) — label is swapped for an indeterminate spinner.

**Expect:** Filled-Primary pill chrome unchanged in size; no 'Submitting' text visible — a centred indeterminate CircularProgress paints in OnPrimary instead.

## button-loading-outlined

![button-loading-outlined](../shots/button-loading-outlined.png)

**Config:** Outlined with Loading=true — verifies the spinner replaces the label without losing the variant chrome.

**Expect:** Outlined pill (border preserved, transparent fill) with a centred indeterminate spinner in Primary tone; no 'Refreshing' text.

## button-full-width

![button-full-width](../shots/button-full-width.png)

**Config:** Filled with FullWidth=true — stretches to fill the parent's width hint instead of sizing to content.

**Expect:** Filled pill spanning the full inset canvas width; 'Continue' centred horizontally inside it.

## button-checkable-checked

![button-checkable-checked](../shots/button-checkable-checked.png)

**Config:** Filled with Checkable=true, Checked=true — used by toggle groups (e.g. ButtonGroup, ToggleButton).

**Expect:** Filled pill in the CheckedStyle tone (Primary-derived check fill differs subtly from idle Filled — refer to themes/build.go); 'On' label rendered in OnPrimary.

