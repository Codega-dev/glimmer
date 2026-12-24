# Access

Access is what the host allows a person to do with a widget: change its
value, see it read-only, or not get it at all. The host decides it; a
widget only reads it through `core.EffectiveAccess`. Every widget starts
at `AccessWrite`.

## The three values

- `AccessWrite` — the person may change the widget's value. This is the
  zero value, so a widget that is never given an access is writable.
- `AccessRead` — the person may see the widget but may not change it.
- `AccessHidden` — the person does not get the widget at all.

`Access` has a `String()` returning `write`, `read`, `hidden`.

## The most-restrictive rule

`core.EffectiveAccess(w)` returns the most restrictive of the widget's
own value and the own values of all its ancestors: `AccessHidden` over
`AccessRead` over `AccessWrite`. A nil widget is `AccessWrite`. A hidden
ancestor hides the whole subtree; a read-only ancestor makes everything
under it read-only. It walks only the parent chain, so it is cheap
enough to call from `Draw` and from input handlers on every frame.

## Hidden beside `SetVisible`

A widget whose own access is `AccessHidden` behaves exactly like a
widget with `SetVisible(false)`: no layout space, not painted, not hit,
not in the tab order. `IsVisible()` reports false for it, and a widget
that has keyboard focus or an open popup when it or an ancestor becomes
`AccessHidden` loses the focus and closes the popup.

`SetVisible` and `SetAccess` never overwrite each other: `SetVisible`
does not change the access, and `SetAccess` does not change the flag
`SetVisible` wrote. The widget shows only when both allow it.
`OwnVisible()` returns the flag `SetVisible` wrote, and the `Visible`
entry of `catalog.CommonFields` reads it, so a design surface reads back
what the page set and not the access.

## Read beside `SetEnabled`

`SetEnabled` means the control does not apply now, and it dims. Read
means the value is shown at full strength with no way to change it. A
widget that is both looks disabled. Read changes nothing in `core` or
`dispatch` beyond being readable through `EffectiveAccess`; widgets act
on it themselves. A widget with no value of its own — Button, Link,
Tabs, Accordion, a scroll container — is not affected by read.

Read beside the per-widget read-only setters: either one makes the
widget read-only. A widget that is read-only by its own setter stays
read-only at `AccessWrite`; a widget at `AccessRead` is read-only even
with no read-only setter set. The two are independent; neither clears
the other.

## What each widget shows at read

| Widget | At read |
| ------ | ------- |
