# TextInput widget — visual verification

Each section pairs a PNG in `shots/` with the state the variant claims
to demonstrate. Skim every section and flag any whose **Expect** does
not match the rendered image.

## textinput-empty

![textinput-empty](shots/textinput-empty.png)

**Config:** Bare outlined field. No label, no placeholder, no value — the M3 empty state.

**Expect:** Outlined rectangle with no inner content. No label above; no helper below.

## textinput-placeholder

![textinput-placeholder](shots/textinput-placeholder.png)

**Config:** Empty field with a Placeholder ('Search products...').

**Expect:** Outlined rectangle with muted (OnSurfaceVariant) 'Search products...' inside, no value, no label.

## textinput-with-value

![textinput-with-value](shots/textinput-with-value.png)

**Config:** Field with a value, no label, no helper.

**Expect:** Outlined rectangle with 'Hello world' rendered left-justified in OnSurface tone.

## textinput-variant-outlined

![textinput-variant-outlined](shots/textinput-variant-outlined.png)

**Config:** MUI Outlined variant (default): full rectangular border, label notched into top.

**Expect:** Rectangular outline, 'Email' label notched into the top border, value 'billing@example.com' inside the field.

## textinput-variant-filled

![textinput-variant-filled](shots/textinput-variant-filled.png)

**Config:** MUI Filled variant: SurfaceHighest fill + bottom underline only.

**Expect:** Field has a grey/tinted fill (no left/right/top borders), with a bottom underline. 'Email' label sits above the value inside the fill area. Value 'user@example.com' visible.

## textinput-size-small

![textinput-size-small](shots/textinput-size-small.png)

**Config:** Size=Small — denser vertical padding (MUI dense TextField).

**Expect:** Outlined field at noticeably reduced height vs default. 'Name' label notched into top border, value 'Jane' visible.

## textinput-label-idle

![textinput-label-idle](shots/textinput-label-idle.png)

**Config:** Outlined field with Label set, empty, not focused — label sits IDLE inside the field (M3 placeholder behaviour).

**Expect:** Outlined field with 'First name' label rendered inside the field at the text baseline (NOT notched into the border). Field is empty.

## textinput-label-floated

![textinput-label-floated](shots/textinput-label-floated.png)

**Config:** Outlined field with Label set and a value — label is FLOATED into the top border (notched outline).

**Expect:** Outlined field with 'First name' label notched into the top border in a smaller / floated position. Value 'Alex' visible inside the field.

## textinput-label-required

![textinput-label-required](shots/textinput-label-required.png)

**Config:** Label + Required=true — asterisk appended to the floated label.

**Expect:** 'Password' label notched into the top border with a red '*' appended. Value '••••' (or similar mask) visible.

## textinput-label-focused

![textinput-label-focused](shots/textinput-label-focused.png)

**Config:** Outlined field with Label set, empty, FOCUSED — label floats even with no value (focus triggers float).

**Expect:** Outlined field with 'Search' label notched into the top border in the floated position. Border drawn in Primary color (2px focused stroke). Field is empty; a caret may or may not be visible depending on blink phase.

## textinput-type-password

![textinput-type-password](shots/textinput-type-password.png)

**Config:** Type=Password — every character is masked as a bullet glyph.

**Expect:** Outlined field showing six bullet glyphs '••••••' instead of the underlying text 'hunter'.

## textinput-type-number

![textinput-type-number](shots/textinput-type-number.png)

**Config:** Type=Number — filters keyboard input to digits / '.' / '-' (visually identical when populated).

**Expect:** Outlined field showing value '12345'. (Type=Number's main effect is input filtering, which a static shot cannot demonstrate; the visual is the same as Text type.)

## textinput-type-email

![textinput-type-email](shots/textinput-type-email.png)

**Config:** Type=Email — semantic type hint for accessibility (no visual difference).

**Expect:** Outlined field showing value 'user@example.com'. Type=Email's effect is on input method (mobile keyboards), not rendering.

## textinput-helper

![textinput-helper](shots/textinput-helper.png)

**Config:** HelperText='8-20 characters' rendered beneath the field in OnSurfaceVariant.

**Expect:** Outlined field with value 'mypass'; below the field a muted (OnSurfaceVariant) row reading '8-20 characters'.

## textinput-error

![textinput-error](shots/textinput-error.png)

**Config:** Error=true with no ErrorText — only the outline turns red.

**Expect:** Outlined field with the border drawn in Error (red) at 2px. No supporting-text row beneath the field.

## textinput-error-text

![textinput-error-text](shots/textinput-error-text.png)

**Config:** Error=true with ErrorText — red outline plus an error message below.

**Expect:** Outlined field with red border; supporting-text row beneath reads 'Enter a valid email address' in the Error tone.

## textinput-counter

![textinput-counter](shots/textinput-counter.png)

**Config:** MaxLength=20 with ShowCounter=true — character counter appears beneath the field on the right.

**Expect:** Outlined field with value 'Hello world'; below the field, on the right, a small '11/20' counter in OnSurfaceVariant.

## textinput-start-adornment

![textinput-start-adornment](shots/textinput-start-adornment.png)

**Config:** StartAdornment — a leading icon (search) inside the field's left edge.

**Expect:** Outlined field with a small search icon inset from the left outline by the field's padding, vertically centered. Value 'cats' rendered to its right with a small gap.

## textinput-end-adornment

![textinput-end-adornment](shots/textinput-end-adornment.png)

**Config:** EndAdornment — a trailing icon (visibility marker) inside the field's right edge.

**Expect:** Outlined field with value 'hunter2' and a visibility (eye) icon inset from the right outline by the field's padding, vertically centered. Icon fully visible with breathing room from the outline.

## textinput-both-adornments

![textinput-both-adornments](shots/textinput-both-adornments.png)

**Config:** Both start (lock) and end (visibility) adornments.

**Expect:** Outlined field with a lock icon at the left, value 'hunter2' centered, and a visibility icon at the right edge — all vertically centered, equal margins from the field outline.

## textinput-disabled

![textinput-disabled](shots/textinput-disabled.png)

**Config:** Enabled=false — chrome and value fade to the disabled tones.

**Expect:** Outlined field with the border at DisabledContentOpacity. Label 'Username' and value 'guest' both faded. Click / typing have no effect (not testable in a static shot).

## textinput-readonly

![textinput-readonly](shots/textinput-readonly.png)

**Config:** ReadOnly=true — chrome stays at enabled tone but every editing interaction is suppressed.

**Expect:** Outlined field with normal (Outline) border. Label 'Username' and value 'guest' at full opacity. Visually indistinguishable from a normal field with a value — ReadOnly's effect is on input handlers.

## textinput-focused

![textinput-focused](shots/textinput-focused.png)

**Config:** focused=true — the outlined border thickens to 2px Primary. Caret placed at end of value (conventional behavior when a populated field receives focus programmatically).

**Expect:** Outlined field with a 2px Primary-colored border. 'Email' label notched into the top border at floated position. Value 'user@' visible with caret at the end ('user@|').

## textinput-multiline

![textinput-multiline](shots/textinput-multiline.png)

**Config:** Multiline=true with a two-line value, MinRows=0 (grows to fit).

**Expect:** Outlined field tall enough to show two lines of text: 'Hello world' on line 1, 'second line' on line 2.

## textinput-multiline-minrows

![textinput-multiline-minrows](shots/textinput-multiline-minrows.png)

**Config:** Multiline + MinRows=4 + empty text — field reserves vertical space for four rows.

**Expect:** Outlined field at roughly the height of four text rows, empty inside. 'Notes' label notched into the top border.

## textinput-multiline-scrolled

![textinput-multiline-scrolled](shots/textinput-multiline-scrolled.png)

**Config:** Multiline + MaxRows=3 with 6 lines of text — internal scrollbar visible.

**Expect:** Outlined field clipped to three rows of visible content; a slim scrollbar track on the right edge with a thumb sitting near the top (scrollLine starts at 0).

## textinput-multiline-resizable

![textinput-multiline-resizable](shots/textinput-multiline-resizable.png)

**Config:** Multiline + Resizable=true — paints a SE-corner resize handle (HTML textarea default). Drag the handle at runtime to grow the field.

**Expect:** Outlined multiline field with two short lines of text. In the bottom-right corner, a small diagonal-stripe resize handle is drawn in the Outline tone.

