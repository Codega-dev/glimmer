# ComboBox widget — visual verification

Each section pairs a PNG in `docs/shots/` with the state the variant claims
to demonstrate. Skim every section and flag any whose **Expect** does
not match the rendered image.

## combobox-closed-default

![combobox-closed-default](../shots/combobox-closed-default.png)

**Config:** Default single-select, collapsed, Selected=0 — with a floating label and helper text (the standard MUI Select chrome).

**Expect:** Outlined trigger (the default) with 'Fruit' label floated into the top border notch, 'Apple' as the value, trailing down-chevron. Helper text 'Pick one' below the field in OnSurfaceVariant.

## combobox-closed-selected

![combobox-closed-selected](../shots/combobox-closed-selected.png)

**Config:** Single-select with a non-first option chosen (Selected=2).

**Expect:** Outlined trigger (the default) reading 'Cherry'; down-chevron at the right edge; no dropdown.

## combobox-closed-empty-selection

![combobox-closed-empty-selection](../shots/combobox-closed-empty-selection.png)

**Config:** Single-select with Selected=-1 (nothing chosen) and a label. The label sits in the value area as a MUI-style placeholder.

**Expect:** Outlined trigger (the default) with 'Fruit' (the label) sitting in the value area (in OnSurfaceVariant idle tone) since nothing is selected; down-chevron at the right edge; helper text 'Pick one' below.

## combobox-open

![combobox-open](../shots/combobox-open.png)

**Config:** Outlined trigger (the default), single-select dropdown expanded with Selected=0.

**Expect:** Outlined trigger (the default) with up-chevron at the right edge sits flush against a menu paper below so the two read as one connected control. Paper contains 'Apple' (selected overlay), 'Banana', 'Cherry'.

## combobox-open-selected

![combobox-open-selected](../shots/combobox-open-selected.png)

**Config:** Outlined trigger (the default), open dropdown, Selected=1, hot row tracking Selected.

**Expect:** Outlined trigger (the default) open with 'Banana' in the value area; dropdown paper below with 'Banana' row highlighted as selected; up-chevron at the trigger's right edge.

## combobox-multi-closed-empty

![combobox-multi-closed-empty](../shots/combobox-multi-closed-empty.png)

**Config:** Multiple=true, nothing picked yet — label sits in the value area (placeholder-style) like the single-select empty state.

**Expect:** Outlined trigger (the default) with 'Colors' label in the value area, down-chevron, and 'Pick any' helper text below.

## combobox-multi-closed-several

![combobox-multi-closed-several](../shots/combobox-multi-closed-several.png)

**Config:** Multiple=true with three picks — trigger summarises them as a comma-joined list.

**Expect:** Outlined trigger (the default) reading 'Red, Green, Blue' (comma-joined). Down-chevron at the right edge.

## combobox-multi-open

![combobox-multi-open](../shots/combobox-multi-open.png)

**Config:** Outlined trigger (the default), Multiple=true, open, two picks (Red + Blue) — checked rows show a leading checkbox cell.

**Expect:** Outlined trigger (the default) open with 'Red, Blue' in the value area; dropdown paper sits flush against the trigger's bottom edge. Each row carries an M3 checkbox cell (Primary-filled with OnPrimary check when picked). 'Red' and 'Blue' checked + selected overlay; 'Green' shows an empty box.

## combobox-multi-open-all

![combobox-multi-open-all](../shots/combobox-multi-open-all.png)

**Config:** Outlined trigger (the default), Multiple=true, every option picked — every dropdown row shows a filled checkbox cell.

**Expect:** Outlined trigger (the default) reading 'Red, Green, Blue'; every dropdown row shows a leading Primary-filled checkbox plus the selected overlay.

## combobox-chip-icon

![combobox-chip-icon](../shots/combobox-chip-icon.png)

**Config:** Outlined trigger (the default) with a leading ComboChip holding an icon (no text) — purpose-at-a-glance affordance.

**Expect:** Outlined trigger (the default) with a small rounded pill on the left holding a 'star' icon, then the value 'Apple' to its right, then the down-chevron at the right edge.

## combobox-chip-text

![combobox-chip-text](../shots/combobox-chip-text.png)

**Config:** Multi-select with ChipDisplay=true — each picked option renders as a chip pill inside the trigger (MUI's renderValue=Chip pattern).

**Expect:** Outlined trigger (the default) with three chip pills ('Red', 'Green', 'Blue') filling the value area, down-chevron at the right edge; helper text 'Pick any' below. No comma-joined value text — the chips ARE the value inputs.

## combobox-chip-icon-text

![combobox-chip-icon-text](../shots/combobox-chip-icon-text.png)

**Config:** Outlined trigger (the default) with a ComboChip holding both an icon and text.

**Expect:** Outlined trigger (the default) with a left-side pill showing a 'home' icon followed by 'house' text, then the value 'Apple', then the down-chevron.

## combobox-sorted-default

![combobox-sorted-default](../shots/combobox-sorted-default.png)

**Config:** Outlined trigger (the default); default option order: SortOptions is on, so an unordered option list is listed alphabetically by label.

**Expect:** Outlined trigger (the default) with open paper listing 'Almond', 'Pecan', 'Walnut' — alphabetical, not the supplied Walnut/Almond/Pecan order. The trigger still shows 'Walnut': sorting reorders rows, not the option list, so Walnut is option 0 either way.

## combobox-sort-off

![combobox-sort-off](../shots/combobox-sort-off.png)

**Config:** Outlined trigger (the default) with SortOptions off — the opt-out for a list whose supplied order carries meaning (severity here).

**Expect:** Outlined trigger (the default) with open paper listing 'Low', 'Medium', 'High' in that supplied order (sorted it would read High, Low, Medium). 'Low' carries the selected overlay.

## combobox-grouped-closed

![combobox-grouped-closed](../shots/combobox-grouped-closed.png)

**Config:** GroupBy callback set; closed — trigger ignores groups and just shows the value.

**Expect:** Outlined trigger (the default) reading 'apple'; down-chevron at the right edge. Group headers are a dropdown-only concern and not visible here.

## combobox-grouped-open

![combobox-grouped-open](../shots/combobox-grouped-open.png)

**Config:** Outlined trigger (the default) with GroupBy splitting the options into two sticky-style headers ('A', 'B') with two options each.

**Expect:** Outlined trigger (the default) open over a menu paper whose body interleaves: header 'A', rows 'apple' + 'apricot', header 'B', rows 'banana' + 'blueberry'. Headers render in OnSurfaceVariant; options in OnSurface. 'apple' (Selected=0) carries the selected overlay.

## combobox-render-value

![combobox-render-value](../shots/combobox-render-value.png)

**Config:** Multiple=true with a RenderValue that summarises the pick count instead of joining values.

**Expect:** Outlined trigger (the default) reading '2 selected' instead of the default 'Red, Blue' join; down-chevron at the right edge.

## combobox-variant-filled

![combobox-variant-filled](../shots/combobox-variant-filled.png)

**Config:** Trigger.Variant=Filled — MUI Filled-style background fill + bottom underline.

**Expect:** Trigger with a tinted (SurfaceHighest) fill and a bottom underline rather than a full outline; value 'Apple' inside; down-chevron at the right edge.

## combobox-variant-outlined

![combobox-variant-outlined](../shots/combobox-variant-outlined.png)

**Config:** Trigger.Variant=Outlined — MUI Outlined-style full border with the label notched into the top border.

**Expect:** Outlined trigger with a full rectangular border and 'Email' label notched into the top border; value 'Apple' inside; down-chevron at the right edge.

## combobox-label-placeholder

![combobox-label-placeholder](../shots/combobox-label-placeholder.png)

**Config:** Outlined trigger (the default) with BOTH a Label and a Placeholder, nothing selected (Selected=-1). The label floats into the notch when a placeholder is set (MUI parity), so it never paints over the placeholder.

**Expect:** Outlined trigger (the default) with 'Server Table' floated into the top border notch and 'Select a table' shown as the placeholder in the value area — the two must NOT be painted on top of each other. Down-chevron at the right edge.

## combobox-size-small

![combobox-size-small](../shots/combobox-size-small.png)

**Config:** Outlined trigger (the default) at Trigger.Size=Small — denser vertical padding (MUI dense Select).

**Expect:** Outlined trigger (the default) with 'Apple' fitted into the dense row; down-chevron at the right edge.

## combobox-small-label-value

![combobox-small-label-value](../shots/combobox-small-label-value.png)

**Config:** Outlined trigger (the default) at Size=Small WITH a Label AND a selected value — the 24px dense box with the label floated into the notch, so the value never paints on top of it.

**Expect:** Dense Outlined trigger (the default) with 'Category' floated into the top border notch and the value 'None' on the value row — the two must NOT overlap. Down-chevron at the right edge, 24px box.

## combobox-disabled

![combobox-disabled](../shots/combobox-disabled.png)

**Config:** SetEnabled(false) — chrome fades, the dropdown can't be opened.

**Expect:** Outlined trigger (the default) with 'Fruit' label and value 'Apple' rendered at the disabled tone; helper text 'Pick one' below also dimmed. No down-chevron: it cannot act, so it hides.

## combobox-readonly

![combobox-readonly](../shots/combobox-readonly.png)

**Config:** SetReadOnly(true) — the frame's faint read-only ring; the value stays selectable but the dropdown can't be opened.

**Expect:** Outlined trigger (the default) with the faint read-only outline, 'Fruit' label + 'Apple' value at full strength and the 'Pick one' helper. No down-chevron: it cannot act, so it hides.

## combobox-error

![combobox-error](../shots/combobox-error.png)

**Config:** Trigger.Error=true with ErrorText — invalid state surfaced via the field's Error styling.

**Expect:** Outlined trigger (the default) with 'Fruit' label + 'Apple' value rendered with an Error-toned underline (Tokens.Error); below the field, error text 'Please pick a fruit' in the same Error tone.

## combobox-required

![combobox-required](../shots/combobox-required.png)

**Config:** Trigger.Required=true — appends an Error-toned asterisk to the floated label.

**Expect:** Outlined trigger (the default) with label 'Fruit *' (asterisk in Error tone), value 'Apple', down-chevron, helper text 'Required' below.

## combobox-focused-empty

![combobox-focused-empty](../shots/combobox-focused-empty.png)

**Config:** Trigger marked focused (without Expanded) and Selected=-1 — shows the active-state chrome alone, no dropdown.

**Expect:** Outlined trigger (the default) with a Primary-toned 2px outline and label 'Fruit' floated into the top border notch; value area empty; down-chevron at the right edge; helper text 'Pick one' below.

## combobox-open-scrolling

![combobox-open-scrolling](../shots/combobox-open-scrolling.png)

**Config:** Outlined trigger (the default) with an open dropdown of 30 options — the paper caps height and a scrollbar appears on the right edge.

**Expect:** Outlined trigger (the default) open over a menu paper showing the top slice of the option list; a slim scrollbar track on the right edge of the paper with a thumb near the top.

## combobox-empty

![combobox-empty](../shots/combobox-empty.png)

**Config:** Empty Options slice + Selected=-1 — the trigger still renders the label as a placeholder so callers know what the combobox is for even when there's nothing to pick.

**Expect:** Outlined trigger (the default) with 'Fruit' label sitting in the value area (idle placeholder position) and the down-chevron at the right edge.

