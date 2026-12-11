# ComboBox widget — visual verification

Each section pairs a PNG in `shots/` with the state the variant claims
to demonstrate. Skim every section and flag any whose **Expect** does
not match the rendered image.

## combobox-closed-default

![combobox-closed-default](shots/combobox-closed-default.png)

**Config:** Default single-select, collapsed, Selected=0 — with a floating label and helper text (the standard MUI Select chrome).

**Expect:** Outlined trigger with 'Fruit' label floated into the top border (notched outline), 'Apple' as the value, trailing down-chevron. Helper text 'Pick one' below the field in OnSurfaceVariant.

## combobox-closed-selected

![combobox-closed-selected](shots/combobox-closed-selected.png)

**Config:** Single-select with a non-first option chosen (Selected=2).

**Expect:** Outlined trigger reading 'Cherry'; down-chevron at the right edge; no dropdown.

## combobox-closed-empty-selection

![combobox-closed-empty-selection](shots/combobox-closed-empty-selection.png)

**Config:** Single-select with Selected=-1 (nothing chosen) and a label. The label sits in the value area as a MUI-style placeholder.

**Expect:** Outlined trigger with 'Fruit' (the label) sitting in the value area (in OnSurfaceVariant idle tone) since nothing is selected; down-chevron at the right edge; helper text 'Pick one' below.

## combobox-open

![combobox-open](shots/combobox-open.png)

**Config:** Single-select dropdown expanded with Selected=0 (default).

**Expect:** Trigger with up-chevron at the right edge sits flush against a menu paper below (1px border overlap so the two read as one connected control). Paper contains 'Apple' (selected overlay), 'Banana', 'Cherry'.

## combobox-open-selected

![combobox-open-selected](shots/combobox-open-selected.png)

**Config:** Open dropdown, Selected=1, hot row tracking Selected.

**Expect:** Open trigger with 'Banana' in the value area; dropdown paper below with 'Banana' row highlighted as selected; up-chevron at the trigger's right edge.

## combobox-multi-closed-empty

![combobox-multi-closed-empty](shots/combobox-multi-closed-empty.png)

**Config:** Multiple=true, nothing picked yet — label sits in the value area (placeholder-style) like the single-select empty state.

**Expect:** Outlined trigger with 'Colors' label in the value area, down-chevron, and 'Pick any' helper text below.

## combobox-multi-closed-several

![combobox-multi-closed-several](shots/combobox-multi-closed-several.png)

**Config:** Multiple=true with three picks — trigger summarises them as a comma-joined list.

**Expect:** Outlined trigger reading 'Red, Green, Blue' (comma-joined). Down-chevron at the right edge.

## combobox-multi-open

![combobox-multi-open](shots/combobox-multi-open.png)

**Config:** Multiple=true, open, two picks (Red + Blue) — checked rows show a leading checkbox cell.

**Expect:** Open trigger with 'Red, Blue' in the value area; dropdown paper sits flush against the trigger's bottom edge. Each row carries an M3 checkbox cell (Primary-filled with OnPrimary check when picked, Outline border when not). 'Red' and 'Blue' checked + selected overlay; 'Green' shows an empty box.

## combobox-multi-open-all

![combobox-multi-open-all](shots/combobox-multi-open-all.png)

**Config:** Multiple=true, every option picked — every dropdown row shows a filled checkbox cell.

**Expect:** Trigger reads 'Red, Green, Blue'; every dropdown row shows a leading Primary-filled checkbox plus the selected overlay.

## combobox-chip-icon

![combobox-chip-icon](shots/combobox-chip-icon.png)

**Config:** Leading ComboChip with an icon (no text) — purpose-at-a-glance affordance.

**Expect:** Trigger with a small rounded pill on the left holding a 'star' icon, then the value 'Apple' to its right, then the down-chevron at the right edge.

## combobox-chip-text

![combobox-chip-text](shots/combobox-chip-text.png)

**Config:** Multi-select with ChipDisplay=true — each picked option renders as a chip pill inside the trigger (MUI's renderValue=Chip pattern).

**Expect:** Outlined trigger with three chip pills ('Red', 'Green', 'Blue') filling the value area, down-chevron at the right edge; helper text 'Pick any' below. No comma-joined value text — the chips ARE the value inputs.

## combobox-chip-icon-text

![combobox-chip-icon-text](shots/combobox-chip-icon-text.png)

**Config:** ComboChip with both an icon and text.

**Expect:** Trigger with a left-side pill showing a 'home' icon followed by 'house' text, then the value 'Apple', then the down-chevron.

## combobox-sorted-default

![combobox-sorted-default](shots/combobox-sorted-default.png)

**Config:** Default option order: SortOptions is on, so an unordered option list is listed alphabetically by label.

**Expect:** Open paper listing 'Almond', 'Pecan', 'Walnut' — alphabetical, not the supplied Walnut/Almond/Pecan order. The trigger still shows 'Walnut': sorting reorders rows, not the option list, so Walnut is option 0 either way.

## combobox-sort-off

![combobox-sort-off](shots/combobox-sort-off.png)

**Config:** SortOptions off — the opt-out for a list whose supplied order carries meaning (severity here).

**Expect:** Open paper listing 'Low', 'Medium', 'High' in that supplied order (sorted it would read High, Low, Medium). 'Low' carries the selected overlay.

## combobox-grouped-closed

![combobox-grouped-closed](shots/combobox-grouped-closed.png)

**Config:** GroupBy callback set; closed — trigger ignores groups and just shows the value.

**Expect:** Outlined trigger reading 'apple'; down-chevron at the right edge. Group headers are a dropdown-only concern and not visible here.

## combobox-grouped-open

![combobox-grouped-open](shots/combobox-grouped-open.png)

**Config:** GroupBy splits the options into two sticky-style headers ('A', 'B') with two options each.

**Expect:** Open trigger over a menu paper whose body interleaves: header 'A', rows 'apple' + 'apricot', header 'B', rows 'banana' + 'blueberry'. Headers render in OnSurfaceVariant; options in OnSurface. 'apple' (Selected=0) carries the selected overlay.

## combobox-render-value

![combobox-render-value](shots/combobox-render-value.png)

**Config:** Multiple=true with a RenderValue that summarises the pick count instead of joining values.

**Expect:** Outlined trigger reading '2 selected' instead of the default 'Red, Blue' join; down-chevron at the right edge.

## combobox-variant-filled

![combobox-variant-filled](shots/combobox-variant-filled.png)

**Config:** Trigger.Variant=Filled — MUI Filled-style background fill + bottom underline.

**Expect:** Trigger with a tinted (SurfaceHighest) fill and a bottom underline rather than a full outline; value 'Apple' inside; down-chevron at the right edge.

## combobox-label-placeholder

![combobox-label-placeholder](shots/combobox-label-placeholder.png)

**Config:** Filled variant with BOTH a Label and a Placeholder, nothing selected (Selected=-1). Reproduces the reported overlap: the resting label and the placeholder both live at the value baseline.

**Expect:** Filled trigger with 'Server Table' floated compactly at the top of the fill and 'Select a table' shown as the placeholder in the value area — the two must NOT be painted on top of each other. Down-chevron at the right edge.

## combobox-size-small

![combobox-size-small](shots/combobox-size-small.png)

**Config:** Trigger.Size=Small — denser vertical padding (MUI dense Select).

**Expect:** Trigger noticeably shorter than the default height with 'Apple' fitted into the dense row; down-chevron at the right edge.

## combobox-small-label-value

![combobox-small-label-value](shots/combobox-small-label-value.png)

**Config:** Filled trigger at Size=Small WITH a Label AND a selected value — the reported overlap: a dense Filled field mustn't crush the top padding that reserves room for the floated label, or the value paints on top of it.

**Expect:** Dense Filled trigger with 'Category' floated compactly at the top of the fill and the value 'None' on the line below it — the two must NOT overlap. Down-chevron at the right edge, bottom underline.

## combobox-disabled

![combobox-disabled](shots/combobox-disabled.png)

**Config:** Trigger.Enabled=false — chrome fades, the dropdown can't be opened.

**Expect:** Outlined trigger with 'Fruit' label, value 'Apple', and down-chevron all rendered at the disabled tone; helper text 'Pick one' below also dimmed.

## combobox-readonly

![combobox-readonly](shots/combobox-readonly.png)

**Config:** Trigger.ReadOnly=true — chrome stays at enabled tone but the trigger doesn't accept clicks for opening.

**Expect:** Outlined trigger at full opacity with 'Fruit' label + 'Apple' value + down-chevron + 'Pick one' helper. Visually identical to the default; readonly affects input handling only.

## combobox-error

![combobox-error](shots/combobox-error.png)

**Config:** Trigger.Error=true with ErrorText — invalid state surfaced via the field's Error styling.

**Expect:** Outlined trigger with 'Fruit' label + 'Apple' value rendered with an Error-toned border (Tokens.Error); below the field, error text 'Please pick a fruit' in the same Error tone.

## combobox-required

![combobox-required](shots/combobox-required.png)

**Config:** Trigger.Required=true — appends an Error-toned asterisk to the floated label.

**Expect:** Outlined trigger with label 'Fruit *' (asterisk in Error tone), value 'Apple', down-chevron, helper text 'Required' below.

## combobox-focused-empty

![combobox-focused-empty](shots/combobox-focused-empty.png)

**Config:** Trigger marked focused (without Expanded) and Selected=-1 — shows the active-state chrome alone, no dropdown.

**Expect:** Outlined trigger with Primary 2px border and label 'Fruit' floated into the notched top border; value area empty; down-chevron at the right edge; helper text 'Pick one' below.

## combobox-open-scrolling

![combobox-open-scrolling](shots/combobox-open-scrolling.png)

**Config:** Open dropdown with 30 options — the paper caps height and a scrollbar appears on the right edge.

**Expect:** Open trigger over a menu paper showing the top slice of the option list; a slim scrollbar track on the right edge of the paper with a thumb near the top.

## combobox-empty

![combobox-empty](shots/combobox-empty.png)

**Config:** Empty Options slice + Selected=-1 — the trigger still renders the label as a placeholder so callers know what the combobox is for even when there's nothing to pick.

**Expect:** Outlined trigger with 'Fruit' label sitting in the value area (idle placeholder position) and the down-chevron at the right edge.

