# FAB widget — visual verification

Each section pairs a PNG in `docs/shots/` with the state the variant claims
to demonstrate. Skim every section and flag any whose **Expect** does
not match the rendered image. Reference: https://mui.com/material-ui/react-floating-action-button/.

## fab-surface

![fab-surface](../shots/fab-surface.png)

**Config:** FABSurface (default): SurfaceHigh background, Primary icon. FABSizeMedium (56dp). RadiusLg (16dp) corners.

**Expect:** A 56×56dp rounded-square button centered in the canvas. SurfaceHigh fill with a subtle drop shadow (elevation 3). Primary-toned 'add' icon centered inside.

## fab-primary

![fab-primary](../shots/fab-primary.png)

**Config:** FABPrimary: solid Primary background, OnPrimary icon. FABSizeMedium (56dp).

**Expect:** Same shape as fab-surface. Solid Primary fill (purple in the default theme), OnPrimary icon (white). Elevation shadow visible.

## fab-small

![fab-small](../shots/fab-small.png)

**Config:** FABSizeSmall (40dp): SurfaceHigh bg, RadiusMd (12dp) corners. Smaller than the standard 56dp FAB.

**Expect:** A 40×40dp rounded button. Same SurfaceHigh surface and Primary icon as fab-surface, visibly smaller. Corner radius is tighter (12dp vs 16dp).

## fab-large

![fab-large](../shots/fab-large.png)

**Config:** FABSizeLarge (96dp): SurfaceHigh bg, RadiusXL (28dp) corners, 36dp icon. Visibly larger than the standard FAB.

**Expect:** A 96×96dp rounded button with noticeably larger corners (28dp). The centered icon is 36dp (larger than the 24dp used by small/medium). Elevation shadow scales with the larger surface.

## fab-extended

![fab-extended](../shots/fab-extended.png)

**Config:** Extended FAB (Surface variant): pill shape (RadiusFull), 'add' icon on the leading edge, 'New document' label on the trailing. Fixed 56dp height.

**Expect:** A horizontal pill 56dp tall. SurfaceHigh fill, elevation shadow. Leading 'add' icon (Primary tint, 24dp) followed by 12dp gap then 'New document' label text. 16dp leading inset, 20dp trailing inset.

## fab-extended-primary

![fab-extended-primary](../shots/fab-extended-primary.png)

**Config:** Extended FAB in Primary variant: solid Primary pill, 'edit' icon, 'Compose' label.

**Expect:** Same pill shape as fab-extended. Solid Primary fill. OnPrimary icon and label text. Elevation shadow.

