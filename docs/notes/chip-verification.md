# Chip widget — visual verification

Each section pairs a PNG in `shots/` with the state the variant claims
to demonstrate. Skim every section and flag any whose **Expect** does
not match the rendered image. Reference: https://mui.com/material-ui/react-chip/.

## chip-filled

![chip-filled](shots/chip-filled.png)

**Config:** Filled medium Chip, default color (WidgetColorDefault → neutral SurfaceHigh fill / OnSurface text). MUI's color="default" pill.

**Expect:** A 32dp-tall fully-rounded pill in a pale neutral fill with dark 'Filled' text, 12dp label padding each side. Corners are a true half-height radius (16dp).

## chip-filled-primary

![chip-filled-primary](shots/chip-filled-primary.png)

**Config:** Filled Chip with Color=Primary — the saturated brand pill.

**Expect:** A Primary-tone (purple) pill with OnPrimary (white) 'Primary' text.

## chip-filled-error

![chip-filled-error](shots/chip-filled-error.png)

**Config:** Filled Chip with Color=Error.

**Expect:** An Error-tone (red) pill with OnError text.

## chip-filled-success

![chip-filled-success](shots/chip-filled-success.png)

**Config:** Filled Chip with Color=Success.

**Expect:** A Success-tone (green) pill with white text.

## chip-filled-warning

![chip-filled-warning](shots/chip-filled-warning.png)

**Config:** Filled Chip with Color=Warning.

**Expect:** A Warning-tone (amber) pill with white text.

## chip-filled-info

![chip-filled-info](shots/chip-filled-info.png)

**Config:** Filled Chip with Color=Info (mapped to the Tertiary role).

**Expect:** An Info/Tertiary-tone pill with its on-color text.

## chip-outlined

![chip-outlined](shots/chip-outlined.png)

**Config:** Outlined medium Chip, default color: a transparent fill with a 1dp Outline-tone border.

**Expect:** A transparent pill with a thin neutral 1dp border and dark 'Outlined' text. No fill — the surface shows through.

## chip-outlined-primary

![chip-outlined-primary](shots/chip-outlined-primary.png)

**Config:** Outlined Chip with Color=Primary — border and text both take the Primary tone.

**Expect:** A transparent pill with a 1dp Primary-tone border and matching Primary 'Primary' text.

## chip-outlined-error

![chip-outlined-error](shots/chip-outlined-error.png)

**Config:** Outlined Chip with Color=Error.

**Expect:** A transparent pill with a 1dp Error-tone (red) border and matching red text.

## chip-small

![chip-small](shots/chip-small.png)

**Config:** Filled Chip at Size=Small — MUI's size="small" (24dp tall, 8dp label padding).

**Expect:** A visibly shorter (24dp) pill than chip-filled, still fully rounded, with tighter horizontal padding.

## chip-small-outlined

![chip-small-outlined](shots/chip-small-outlined.png)

**Config:** Outlined Chip at Size=Small.

**Expect:** A short 24dp transparent pill with a thin 1dp border — the small-density outlined variant.

## chip-icon

![chip-icon](shots/chip-icon.png)

**Config:** Filled Primary Chip with a leading Icon ("home"). The icon nestles ~5dp from the left edge, then the label.

**Expect:** A Primary pill: a white 'home' glyph on the leading edge, a small gap, then white 'Home' text. The icon is vertically centered.

## chip-icon-outlined

![chip-icon-outlined](shots/chip-icon-outlined.png)

**Config:** Outlined Primary Chip with a leading Icon — icon and text both in the Primary tone.

**Expect:** A transparent pill with a 1dp Primary border, a Primary-tone 'home' glyph, then 'Home' text in the same tone.

## chip-deletable

![chip-deletable](shots/chip-deletable.png)

**Config:** Filled Primary Chip with Deletable — a trailing Material 'close' glyph sits inside the pill, ~3dp from the right edge.

**Expect:** A Primary pill: 'Deletable' text, a small gap, then a white ✕ glyph clearly INSIDE the pill near the right edge (not floating outside it).

## chip-deletable-outlined

![chip-deletable-outlined](shots/chip-deletable-outlined.png)

**Config:** Outlined default Chip with Deletable.

**Expect:** A transparent bordered pill with 'Deletable' text and a trailing ✕ glyph inside the border, near the right edge.

## chip-icon-deletable

![chip-icon-deletable](shots/chip-icon-deletable.png)

**Config:** Filled Primary Chip with BOTH a leading Icon and the trailing delete affordance — exercises symmetric leading/trailing slot reservation.

**Expect:** A Primary pill: leading 'home' glyph, 'Home' text, then a trailing ✕ — all inside the pill, icon near the left edge and ✕ near the right.

## chip-small-deletable

![chip-small-deletable](shots/chip-small-deletable.png)

**Config:** Small filled Chip with Deletable — verifies the delete glyph scales down with the 24dp pill.

**Expect:** A short 24dp pill with 'Small' text and a proportionally smaller trailing ✕ inside the pill.

## chip-clickable-hover

![chip-clickable-hover](shots/chip-clickable-hover.png)

**Config:** Clickable filled Chip forced into the hover state — the M3 hover state-layer overlays the fill.

**Expect:** A neutral pill slightly darkened by a translucent hover state-layer, compared to the plain chip-filled.

