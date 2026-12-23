# Prompts: the `prompts` package

`prompts` composes glimmer's [Dialog](widgets/dialogs/dialog/index.md) with
[input Buttons](widgets/inputs/button/index.md) into ready-made modal prompts,
so a host asks "are you sure?" without hand-building a dialog per page. It sits
above `dialogs` and `inputs` because a button-bearing confirm dialog cannot live
in the `dialogs` package itself: `inputs` already imports `dialogs`, so
`dialogs` importing `inputs` would cycle.

## `Confirm`

```go
d := prompts.Confirm(anchor, "Delete this row?", "Delete", func() {
	row.Delete()
})
```

`Confirm(anchor, message, confirmLabel, onConfirm)` shows a modal dialog titled
`message` with Cancel / `confirmLabel` actions and calls `onConfirm` when the
user accepts. It sizes itself to the running app from `anchor`'s root bounds
(the viewport), so pass any widget on the page you are prompting over.

- **The result** is the `*dialogs.Dialog` it returns, so a caller can inspect
  it (tests) or dismiss it early; callers that do not need it ignore the return
  value. Dismiss with the dialog's own `Close`.
- **`onConfirm`** runs only on the confirm choice, after the dialog closes; a
  nil callback is allowed.
- **Ids:** the dialog is `"prompt-confirm"` and its action group is
  `"prompt-confirm-actions"` (from `inputs.NewDialogActionsGroup`), so a test or
  a page can find the prompt by id with `core.FindByID`.

The footer is a DialogActions ButtonGroup: Cancel in the Outlined variant and
the confirm action Filled, so the emphasis convention lives in the dialog
action group, not in per-button calls at each call site. The dialog is modal and self-dismissing
(it tears down on either choice), so callers do not manage its lifecycle.

## Keyboard

Escape dismisses the dialog like any Dialog; Tab moves between the two actions
and Enter activates the focused one.

## Example

```go
func deleteSelected(page core.Widget, row *inputs.Tree) {
	prompts.Confirm(page, "Delete this row?", "Delete", func() {
		row.DeleteSelected()
	})
}
```
