# Autocomplete widget — visual verification

Each section pairs a PNG in `shots/` with the state the variant claims
to demonstrate. Skim every section and flag any whose **Expect** does
not match the rendered image. Reference: https://mui.com/material-ui/react-autocomplete/.

## autocomplete-closed-default

![autocomplete-closed-default](shots/autocomplete-closed-default.png)

**Config:** Default Autocomplete, collapsed, empty value — outlined text field with a floating label and helper text. The dropdown only appears once the field is focused.

**Expect:** Outlined trigger with 'Fruit' label sitting in the value area (idle placeholder position) and 'Pick one' helper text below in OnSurfaceVariant. No dropdown.

## autocomplete-closed-with-value

![autocomplete-closed-with-value](shots/autocomplete-closed-with-value.png)

**Config:** Autocomplete with a selected value pre-populated — label floats into the notched top border because Value is non-empty.

**Expect:** Outlined trigger with 'Fruit' label floated into the top border (notched outline), 'Cherry' as the value, 'Pick one' helper text below.

## autocomplete-focused-empty

![autocomplete-focused-empty](shots/autocomplete-focused-empty.png)

**Config:** Trigger focused with an empty value but the dropdown has not been opened (no ArrowDown yet) — shows the active-state chrome alone.

**Expect:** Outlined trigger with a Primary 2px border, 'Fruit' label floated into the notched top border, empty value area, 'Pick one' helper text below. No dropdown.

## autocomplete-disabled

![autocomplete-disabled](shots/autocomplete-disabled.png)

**Config:** Input().Enabled=false — chrome fades and the field is unusable. HelperText is suppressed by the wrapped TextInput in its disabled state.

**Expect:** Outlined trigger with 'Fruit' label and disabled-tone border, value area empty, all rendered at the disabled tone. No helper text visible below.

## autocomplete-readonly

![autocomplete-readonly](shots/autocomplete-readonly.png)

**Config:** Input().ReadOnly=true — chrome stays at the enabled tone but the input does not accept typing or render a caret.

**Expect:** Outlined trigger at full opacity with 'Fruit' label floated into the top border, value 'Cherry' inside (no caret visible), 'Pick one' helper text below. Visually identical to the default with-value state.

## autocomplete-error

![autocomplete-error](shots/autocomplete-error.png)

**Config:** Input().Error=true with ErrorText — invalid state surfaced via the field's Error styling.

**Expect:** Outlined trigger with 'Fruit' label and value 'Apple' rendered with an Error-toned border (Tokens.Error); below the field, error text 'Please pick a fruit' in the same Error tone.

## autocomplete-required

![autocomplete-required](shots/autocomplete-required.png)

**Config:** Input().Required=true — appends an Error-toned asterisk to the floated label.

**Expect:** Outlined trigger with label 'Fruit *' (asterisk in Error tone), value 'Apple', helper text 'Required' below.

## autocomplete-open-all-options

![autocomplete-open-all-options](shots/autocomplete-open-all-options.png)

**Config:** Focused trigger with an empty filter — ArrowDown opens the dropdown with all options visible (MUI's default focus-then-arrow behaviour).

**Expect:** Outlined trigger over a menu paper that sits flush against its bottom edge; paper lists 'Apple', 'Banana', 'Cherry'. First row carries a hover overlay because ArrowDown highlighted index 0.

## autocomplete-open-filtered

![autocomplete-open-filtered](shots/autocomplete-open-filtered.png)

**Config:** Typed text reduces the dropdown to substring matches. Filter is case-insensitive.

**Expect:** Outlined trigger reading 'ap' over a menu paper with two rows ('Apple', 'Apricot'). First row carries the hover overlay.

## autocomplete-open-no-matches

![autocomplete-open-no-matches](shots/autocomplete-open-no-matches.png)

**Config:** Typed text that matches nothing — openIfHasMatches collapses the dropdown so no empty paper is shown (MUI auto-hides the listbox when filteredOptions is empty).

**Expect:** Outlined trigger reading 'zzz' with no dropdown paper below. Just the trigger chrome.

## autocomplete-open-hot-row

![autocomplete-open-hot-row](shots/autocomplete-open-hot-row.png)

**Config:** Keyboard navigation: ArrowDown twice from the initial highlight lands on the third option.

**Expect:** Outlined trigger over a menu paper with 'Apple', 'Banana', 'Cherry'. The 'Cherry' row carries the hover overlay (keyboard-driven hot row).

## autocomplete-freesolo-typed

![autocomplete-freesolo-typed](shots/autocomplete-freesolo-typed.png)

**Config:** FreeSolo=true with typed text that partially matches Options. The user can press Enter to accept the typed text even if no option matches.

**Expect:** Outlined trigger reading 'Ba' over a menu paper showing the single matching option ('Banana'). The match row carries the hover overlay.

## autocomplete-createnew-no-matches

![autocomplete-createnew-no-matches](shots/autocomplete-createnew-no-matches.png)

**Config:** CreateNew=true with typed text that matches nothing — instead of the dropdown collapsing (the FreeSolo / strict default), a synthetic '+ Create new "…"' footer row appears in Primary tint so the user can spawn a creation flow.

**Expect:** Outlined trigger reading 'Customer' over a menu paper with a single Primary-tinted row: '+ Create new "Customer"'. No other rows.

## autocomplete-createnew-with-matches

![autocomplete-createnew-with-matches](shots/autocomplete-createnew-with-matches.png)

**Config:** CreateNew=true with partial-match text. The dropdown still shows the substring matches and the '+ Create new …' footer below, so the user can pick an existing struct or escalate to creation without backing out first.

**Expect:** Outlined trigger reading 'Ap' over a menu paper with 'Apple' on top, then 'Apricot', then a Primary-tinted '+ Create new "Ap"' footer row.

## autocomplete-createnew-empty-field

![autocomplete-createnew-empty-field](shots/autocomplete-createnew-empty-field.png)

**Config:** CreateNew=true with an empty options list AND empty text — the focus-open path keeps the '+ Create new…' footer reachable on a brand-new project where there's nothing to filter or pick.

**Expect:** Outlined trigger with no value, focused. A single Primary-tinted '+ Create new…' row in the menu paper below (no quoted value yet — the empty payload renders as a generic prompt).

## autocomplete-grouped-closed

![autocomplete-grouped-closed](shots/autocomplete-grouped-closed.png)

**Config:** GroupBy callback set; closed — the trigger ignores groups and just shows the chrome.

**Expect:** Outlined trigger with 'Fruit' label sitting in the value area (idle placeholder position) and no dropdown. Group headers are a dropdown-only concern and not visible here.

## autocomplete-grouped-open

![autocomplete-grouped-open](shots/autocomplete-grouped-open.png)

**Config:** GroupBy splits the options into two headers ('A', 'B') with two options each, rendered as sticky-style header rows above each cluster.

**Expect:** Outlined trigger over a menu paper whose body interleaves: header 'A', rows 'apple' + 'apricot', header 'B', rows 'banana' + 'blueberry'. Headers render uppercase in OnSurfaceVariant; options in OnSurface. First option row carries the hover overlay.

## autocomplete-open-scrolling

![autocomplete-open-scrolling](shots/autocomplete-open-scrolling.png)

**Config:** Open dropdown with 30 options — the paper caps height (10-row fallback when no screenH cached) and a scrollbar appears on the right edge.

**Expect:** Outlined trigger over a menu paper showing the top slice of the option list; a slim scrollbar track on the right edge of the paper with a thumb near the top. First row carries the hover overlay.

## autocomplete-variant-filled

![autocomplete-variant-filled](shots/autocomplete-variant-filled.png)

**Config:** Input().Variant=Filled — MUI Filled-style background fill + bottom underline.

**Expect:** Trigger with a tinted (SurfaceContainerHighest) fill and a bottom underline rather than a full outline; value 'Apple' inside.

## autocomplete-variant-standard

![autocomplete-variant-standard](shots/autocomplete-variant-standard.png)

**Config:** Input().Variant=Standard — MUI Standard-style underline only.

**Expect:** Trigger with no fill and no left/right/top border; a single bottom underline; value 'Apple' inside.

## autocomplete-size-small

![autocomplete-size-small](shots/autocomplete-size-small.png)

**Config:** Input().Size=Small — denser vertical padding (MUI dense Autocomplete).

**Expect:** Trigger noticeably shorter than the default height with 'Apple' fitted into the dense row.

## autocomplete-multi-empty

![autocomplete-multi-empty](shots/autocomplete-multi-empty.png)

**Config:** Multiple=true, no values selected — outlined multi-value field with just the bare text input inside.

**Expect:** Outlined field chrome (same width/padding as a single Autocomplete) containing only the bare text input. No chips visible.

## autocomplete-multi-with-values

![autocomplete-multi-with-values](shots/autocomplete-multi-with-values.png)

**Config:** Multiple=true with two values pre-selected — chips 'Apple' and 'Cherry' appear before the bare text input inside the outlined chrome.

**Expect:** Outlined field chrome containing two small filled chips ('Apple', 'Cherry' each with a × delete affordance) followed by an empty bare text input on the same row. No stray text.

## autocomplete-multi-open

![autocomplete-multi-open](shots/autocomplete-multi-open.png)

**Config:** Multiple=true, 'Apple' already selected, dropdown open — 'Apple' is hidden from the option list; the paper shows only the remaining unselected options.

**Expect:** Outlined chrome with an 'Apple' chip and empty text input; below it a menu paper listing 'Banana' and 'Cherry' (Apple omitted). First row carries the hover overlay.

## autocomplete-multi-limit-tags

![autocomplete-multi-limit-tags](shots/autocomplete-multi-limit-tags.png)

**Config:** Multiple=true, LimitTags=2, three values selected while unfocused — only the first two chips are shown; a '+1' overflow chip replaces the rest.

**Expect:** Outlined chrome containing chip 'Apple', chip 'Banana', then a '+1' overflow chip (no delete affordance), then the bare text input. No stray text.

## autocomplete-multi-freesolo

![autocomplete-multi-freesolo](shots/autocomplete-multi-freesolo.png)

**Config:** Multiple=true, FreeSolo=true, 'Apple' already selected and 'ap' typed — dropdown shows 'Apricot' (the only unselected substring match); pressing Enter would add the typed text as a free-form chip instead.

**Expect:** Outlined chrome with an 'Apple' chip and 'ap' in the text input; dropdown paper below showing 'Apricot' as the only unselected match (Apple is filtered out).

