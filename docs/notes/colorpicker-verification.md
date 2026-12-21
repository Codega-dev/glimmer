# Color picker — visual verification

Each section pairs a PNG in `docs/shots/` with the state the variant claims
to demonstrate. Skim every section and flag any whose **Expect** does
not match the rendered image.

The picker is one dialog with two tabs. **The active tab is the mode:**
applying from *Themes* returns a `theme.ColorRef` token binding, applying
from *Custom* returns a `#RRGGBBAA` literal — which is why there is no
separate "Link to token" switch. With `AllowLink=false` the Themes tab
and the whole strip are omitted rather than shown inert.

## colorwheel

![colorwheel](../shots/colorwheel.png)

**Config:** Bare ColorWheel selection surface seeded to a saturated violet (#6750A4).

**Expect:** A full 360° hue ring, red at twelve o'clock running clockwise through yellow / green / cyan / blue / magenta back to red, with smooth anti-aliased inner and outer edges. Inside sits an equilateral triangle, point up: its top corner is the pure hue, bottom-right white, bottom-left black. Two two-tone ring cursors — one on the ring at the current hue, one inside the triangle.

## colorwheel-neutral

![colorwheel-neutral](../shots/colorwheel-neutral.png)

**Config:** ColorWheel seeded to mid gray — the case the old 90° wedge could not address.

**Expect:** Same ring and triangle, but the triangle cursor sits ON the bottom (white→black) edge, roughly halfway along it. This is the neutral axis: every gray is reachable as a distinct point rather than collapsing into a vertex.

## colorwheel-chooser

![colorwheel-chooser](../shots/colorwheel-chooser.png)

**Config:** The picker's Custom tab: ColorWheelChooser with the alpha row shown, at 62% alpha.

**Expect:** Ring + triangle on top. Below it a caption reading "Alpha" over a horizontal checkerboard track washed left-to-right from transparent to the working colour, with a two-tone marker about 62% along. Then a row of three small fields labelled Hue / Sat / Light, and a full-width field labelled "Hex" (NOT "RGBA") holding an #RRGGBBAA value.

## colorwheel-chooser-noalpha

![colorwheel-chooser-noalpha](../shots/colorwheel-chooser-noalpha.png)

**Config:** ColorWheelChooser with ShowAlpha=false — the opaque-only configuration.

**Expect:** Identical to colorwheel-chooser except the "Alpha" caption and its track are absent entirely — no greyed-out or inert track is drawn (no dead controls). The Hue / Sat / Light row and Hex field sit directly under the wheel.

## colorpicker-theme-swatches

![colorpicker-theme-swatches](../shots/colorpicker-theme-swatches.png)

**Config:** The picker's Themes tab body: SwatchPicker fed theme.RolePalette(), grouped by role.

**Expect:** Four captioned sections in order — Brand, Status, Surface, Outline — each followed by its swatch row. Brand holds Primary / Primary Container / Inverse Primary / Accent; Status holds Error / Warning / Success / Info; Surface holds the five surface tones; Outline holds Outline / Outline Variant / Inverse Surface. Every tile is a rounded square with a thin outline.

## colorpicker-dialog-custom

![colorpicker-dialog-custom](../shots/colorpicker-dialog-custom.png)

**Config:** ColorPickerDialog opened on a literal (#6750A4FF), so it rests on the Custom tab.

**Expect:** Scrim + dialog surface titled "Pick a color". Under the title: a was/now preview split (both halves the same violet on first open) with the hex beside it. Then a two-tab strip, Custom | Themes, with Custom underlined/active. Body is the wheel, Alpha track, Hue/Sat/Light and Hex. Footer: a low-emphasis "Cancel" and a FILLED "Apply" — Apply must clearly dominate.

## colorpicker-dialog-themes

![colorpicker-dialog-themes](../shots/colorpicker-dialog-themes.png)

**Config:** ColorPickerDialog opened on the token ref token:Theme/Primary, so it rests on the Themes tab.

**Expect:** Same frame as colorpicker-dialog-custom, but the Themes tab is active and the body shows "Linked to Primary", a WCAG contrast readout against Surface, and the role swatches grouped Brand / Status / Surface / Outline with the Primary tile outlined as selected. The readout beside the preview reads the token name, not a hex.

## colorpicker-dialog-nolink

![colorpicker-dialog-nolink](../shots/colorpicker-dialog-nolink.png)

**Config:** ColorPickerDialog with AllowLink=false — the configuration GradientEditor uses for literal-only stops.

**Expect:** Same dialog, but NO tab strip at all: with only literals on offer there is no second tab to reach, so the strip is omitted rather than shown with one dead tab. Body is the Custom wheel directly under the preview row.

