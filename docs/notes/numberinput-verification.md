# NumberInput widget — visual verification

Each section pairs a PNG in `shots/` with the state the variant claims
to demonstrate. Skim every section and flag any whose **Expect** does
not match the rendered image.

## numberinput-default

![numberinput-default](shots/numberinput-default.png)

**Config:** Default NumberInput (NumberInputPlain): Label='Number', Value=0, no stepper affordance — a bare numeric text field.

**Expect:** Outlined field with the 'Number' label notched into the top border. Value '0' right-justified inside the field. No +/- column or chevrons; the field reads as an ordinary outlined TextField.

## numberinput-positive

![numberinput-positive](shots/numberinput-positive.png)

**Config:** Value=42, unbounded.

**Expect:** Value field reads '42'; both spinner buttons enabled (unbounded range).

## numberinput-negative

![numberinput-negative](shots/numberinput-negative.png)

**Config:** Value=-7, unbounded — verifies the minus sign renders inside the value field.

**Expect:** Value field reads '-7'; both spinner buttons enabled.

## numberinput-with-min-max

![numberinput-with-min-max](shots/numberinput-with-min-max.png)

**Config:** Min=0, Max=100, Value=50 (mid-range). Spinners stay enabled.

**Expect:** Value field reads '50'; both spinners enabled (Value is strictly between Min and Max).

## numberinput-at-min

![numberinput-at-min](shots/numberinput-at-min.png)

**Config:** Value pinned to Min=0 (range [0,100]) — '−' button must render disabled.

**Expect:** Value field reads '0'; '−' button border + glyph at reduced opacity (disabled); '+' button enabled.

## numberinput-at-max

![numberinput-at-max](shots/numberinput-at-max.png)

**Config:** Value pinned to Max=100 (range [0,100]) — '+' button must render disabled.

**Expect:** Value field reads '100'; '+' button border + glyph at reduced opacity (disabled); '−' button enabled.

## numberinput-with-step

![numberinput-with-step](shots/numberinput-with-step.png)

**Config:** Step=5, Value=15 (plain default). Arrow-up while focused would move to 20.

**Expect:** Value field reads '15'; visually identical to default (plain, no stepper); Step is observable via the state assertion (tt.Step == 5).

## numberinput-decimals

![numberinput-decimals](shots/numberinput-decimals.png)

**Config:** Decimals=2, Value=3.14, Step=0.01 — float inputs.

**Expect:** Value field reads '3.14' (two decimal places), wider to fit four characters with leading digit.

## numberinput-digits-narrow

![numberinput-digits-narrow](shots/numberinput-digits-narrow.png)

**Config:** Digits=1 — narrowest sensible capacity. Tests the field doesn't collapse below readability.

**Expect:** Value field is noticeably narrower than the default; still wide enough to comfortably render a single digit ('5') with its horizontal padding.

## numberinput-digits-wide

![numberinput-digits-wide](shots/numberinput-digits-wide.png)

**Config:** Digits=8 — wide capacity, useful for currency or counters.

**Expect:** Value field is significantly wider than default; reads '12345678' fully inside the field with no clipping.

## numberinput-error

![numberinput-error](shots/numberinput-error.png)

**Config:** Error=true with no ErrorText and no bounds (so derived text is empty).

**Expect:** Value field outline rendered in the Error tone (red); no supporting-text row beneath (ErrorText is empty and no bounds to derive a message from).

## numberinput-error-custom-text

![numberinput-error-custom-text](shots/numberinput-error-custom-text.png)

**Config:** Error=true with a caller-supplied ErrorText.

**Expect:** Red field outline; supporting-text row beneath reads the custom message 'Required for shipping calculation' in the Error tone.

## numberinput-error-derived-text

![numberinput-error-derived-text](shots/numberinput-error-derived-text.png)

**Config:** Error=true with bounds [0,10] and no explicit ErrorText — auto-derived message.

**Expect:** Red field outline; supporting-text row reads 'Must be between 0 and 10' in the Error tone.

## numberinput-with-helper

![numberinput-with-helper](shots/numberinput-with-helper.png)

**Config:** Error=false with HelperText shown beneath the field.

**Expect:** Field outline normal (not red); supporting-text row reads 'Pick a value between 0 and 100' in OnSurfaceVariant (muted) tone.

## numberinput-adornment-style

![numberinput-adornment-style](shots/numberinput-adornment-style.png)

**Config:** SpinnerStyle=NumberInputAdornment: +/- chevrons stacked inside the field's right edge (MUI 'NumberField' pattern). No longer the default — opt in where stepping is the primary interaction.

**Expect:** Single outlined field reading '5'; stacked ▲/▼ chevrons inside the right edge, separated from the value by a vertical divider line in the outline color.

## numberinput-spinner-style

![numberinput-spinner-style](shots/numberinput-spinner-style.png)

**Config:** SpinnerStyle=NumberInputSpinner: square '−' and '+' buttons flanking the outlined value field (MUI 'NumberSpinner' pattern).

**Expect:** Three flush-touching segments: square '−' button | outlined value field reading '5' | square '+' button. All share one outlined frame with no internal seam.

## numberinput-spinner-style-at-max

![numberinput-spinner-style-at-max](shots/numberinput-spinner-style-at-max.png)

**Config:** SpinnerStyle=NumberInputSpinner at Max=10 — '+' button disabled.

**Expect:** Spinner layout with the right '+' button at reduced opacity; '−' stays enabled.

## numberinput-with-label

![numberinput-with-label](shots/numberinput-with-label.png)

**Config:** Default Adornment style with a floating label ('Quantity').

**Expect:** Outlined field with stacked +/- inside the right edge AND a 'Quantity' label notched into the top border (M3 outlined-field label).

## numberinput-with-label-required

![numberinput-with-label-required](shots/numberinput-with-label-required.png)

**Config:** Default Adornment style with a floating label and Required=true (asterisk on label).

**Expect:** 'Age' label notched into the border with a red '*' appended; stacked +/- inside the right edge.

## numberinput-disabled

![numberinput-disabled](shots/numberinput-disabled.png)

**Config:** Disabled=true — the whole control is non-interactive.

**Expect:** Field outline, value '42', label 'Quantity', and both chevrons all rendered at disabled tone. No state-layer on hover; clicks / wheel / arrow keys are no-ops.

## numberinput-readonly

![numberinput-readonly](shots/numberinput-readonly.png)

**Config:** ReadOnly=true — chrome stays normal but every value-mutating interaction is suppressed.

**Expect:** Field outline, value '7', and label 'Quantity' all at normal (enabled) tone. Spinner chevrons faded to disabled tone (ReadOnly users cannot step). Typing, wheel, arrow keys are no-ops.

## numberinput-size-small

![numberinput-size-small](shots/numberinput-size-small.png)

**Config:** Size=Small — denser vertical padding (M3 / MUI small TextField).

**Expect:** Field renders ~24dp tall (vs the default ~40dp), with the value '5' and the +/- chevrons fitted into the shorter row.

## numberinput-with-prefix

![numberinput-with-prefix](shots/numberinput-with-prefix.png)

**Config:** StartAdornment 'US$' prefix (MUI InputAdornment position=start).

**Expect:** Field shows 'US$' in OnSurfaceVariant (muted) immediately before the value '199', with the +/- chevrons still flush to the right edge.

