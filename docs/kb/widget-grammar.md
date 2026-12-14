# Widget grammar

A compositional notation for describing what a widget *is*, so authors can
tell whether a widget should paint or compose — and so training data can
distinguish the curated pattern from pre-migration code.

## Operators

```
:=  defines
&   compose (all present)
&|  choice (exactly one)
?   optional
<X> list of X (0..n), <X>+ non-empty list
+   attach (variant / behavior decorator)
```

`variant := style & feature & fields & conditions & child-styles` is the
shared tail: every widget is `structure + variant`. See
[Variants & styles](variants-and-styles.md) for the field-kind rules.

## L0 — primitives (paint, no child widgets)

The only layer that should implement `Draw`:

```
text := chars & font & color
icon := name & size & tint
fill := color & shape & border
line := color & thickness
gap  := space-mult
image := bitmap & fit
```

Live carriers: `Label.Draw` (`inputs/label_draw.go`), `Container.Draw`
(`inputs/container.go`), `Separator.Draw`
(`inputs/separator.go`), `Spacer.Draw`
(`inputs/spacer.go`), `Image.Draw` (`inputs/image.go`).

Known gap: there is **no Icon leaf widget**. `IconName` is a string field
on Button/Chip/Avatar; each call site resolves it through the active icon
provider and tints it inline. Adding
`icon := name & size & tint + variant` lets those branches collapse.

## L1 — first layer (compose L0; a `Draw` here is migration debt)

```
label  := text &| icon + variant
button := label & onclick + variant
chip   := label & [close] & onclick + variant
badge  := [label | icon] & fill + variant
avatar := [label | icon] & fill & shape + variant
link   := label & onclick + variant
```

Debt signal: `Button.Draw` (`inputs/button.go`), `Chip.Draw`
(`inputs/chip.go`), `Badge.Draw` (`inputs/badge.go`),
`Avatar.Draw` (`inputs/avatar.go`), `Link.Draw`
(`inputs/link.go`) each re-implement rounded-fill + text-measure +
icon-layout. The shared shape is `pill := fill & label`; one core
collapses five `Draw`s.

Field-chrome duplicates: `TextInput.Draw`
(`inputs/textinput_draw.go`), `NumberInput.Draw`
(`inputs/number_input.go`), `ComboBox.Draw`
(`inputs/combobox_layout.go`) each carry their own field ring instead of
sharing `theme.OutlinedField`. Selection duplicates: the `ButtonFill`
painter is gone; `SelectableList.Draw` vs `Tree.Draw` remains.

L1s that should become L2 (their `Draw` is the missing-slots list):

```
card   := fill & [headline & supporting & actions] + variant
switch := track-fill & thumb-fill & onclick + variant
slider := track-line & thumb-fill & value + variant
```

(The old `alert` entry lived here; it retired to a `Notice` row composed
from child `Button`s — see the `notificationlist` entry below.)

## L2 — compose L1 (no `Draw`, or frame-only `Draw`)

```
buttongroup     := <button> + variant
tabview         := buttongroup & stacked-pages & [close-buttons] & indicator + variant
notificationlist := <notice> + variant
toolbar         := <button> & <separator> + variant
dialog          := title & content & <action-button> + variant
```

`NotificationList` (`inputs/notificationlist.go`) is the clean
exemplar: no `Draw`, rows composed from a `Tree` plus child `Button`s (a text
button for the action, a dense `Close` button for dismiss), membership
through the `SetSource` seam. `TabView.Draw`
(`inputs/tabview_draw.go`) keeps frame/strip/indicator paint — the
active indicator tracks the selected button's bounds, so it stays a
*tracking-only* `Draw` while strip and pages move to `Build`. Same hybrid
applies to dialogs.

## Tab family: one membership model, two rails

`TabView` and `Stepper` are the same widget at the membership layer:
an ordered rail of keyed entries plus a page stack, with identical
two-level binding semantics — a `data.PagedSource[data.Row]` drives
membership (label from `row.Label`, key from `row.Key`; see
`tabview_source.go`, `stepper_source.go`), while each page binds its own
record independently. The direction is Stepper-as-variant-of-TabView (the
`Tree` family is the precedent: one type, variants reconfiguring chrome
and behavior). What differs today is rail chrome (button strip vs
numbered nodes with connectors) and gating (scroll/close vs
linear/nonlinear/completed): a full type merge waits on unifying those,
so the shared layer is the source/key contract, not the struct.

The composition gate (`TestCompositionConformance` in
`composition_conformance_test.go`) enforces the L2/L3 rule: an
exported widget with `New<Name>` that constructs children (painting or
not; per-row and per-item cells, shown-on-demand popups and `Add…`
membership are exempt by rule) must declare its tree in a
same-directory `.glimmer.go` `Build()`. The pill probe (`TestPillCandidateConformance`, next to it)
flags the L1 duplicates: a `Draw` that both measures UI text and fills a
rounded rect.

## L3 — compose L2 + data (never `Draw`)

```
chat           := transcript-list & composer-field + variant
commandpalette := search-field & option-list + variant
filterbar      := <chip> & add-button + variant
kanban         := <card-list> & dnd + variant
propertygrid   := tree & <name & value-editor & [toggle] & [actions]> + variant
timeline       := <event-row> + variant
filedialog     := tree & explorer & filter-row & action-row + variant
```

`OpenFileDialog.Build` (`files/open_file_dialog.glimmer.go`) is
the exemplar: structure only, ids prefixed by the dialog id, behavior in
`wire()`, sources in `bindData()`. `ColorField`
(`inputs/color_field.glimmer.go`) shows the minimal form.

## See also

- [Variants & styles](variants-and-styles.md) — what a variant can pin.
- [Files & catalog](glimmer-files-and-catalog.md) — the registry metadata.
- [Testing & conformance](testing-and-conformance.md) — the gates that
  enforce this grammar.
- [Custom widgets](widgets/custom-widgets/index.md) — authoring a new
  first-class widget.
- [Philosophy](philosophy.md) — fewer widgets, expressed as variants.
