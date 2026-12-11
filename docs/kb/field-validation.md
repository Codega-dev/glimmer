# Field validation

A field checks itself. `Required` is no longer only an asterisk: a required
field may not be empty when it is checked, and a failed check shows an error
under the field in the Error colour, through the field frame's existing error
state (`SetError`, `SetErrorText`).

## The two fields

Validation is two more frame fields beside `Required`, registered once in
`inputs.FieldSpecs`, so every field-like widget's catalog lists them directly
after Required (and garnish's generic inspector shows them):

- `ValidationMessage` (Label "Error message"): the text shown when a check
  fails. Empty uses the default message; when set it replaces every default.
- `ValidateOn` (Label "Validate on"), a `ValidateTrigger`: `ValidateOnSave`
  (the zero value; only `ValidateAll` checks) or `ValidateOnBlur` (also
  checked when the field loses focus). There is no blur-only mode:
  `ValidateAll` always checks every field, so "both" is the same as Blur.

No Min / Max / Pattern: NumberInput already has Min / Max with its own message.

## Default messages

A required empty field shows "{Label} is required" when it has a label, else
"Required".

## The Validator interface

```go
type Validator interface{ Validate() bool }
```

`Validate` runs the field's checks, shows the failure (sets the error and its
text) or clears an error it showed itself, and reports whether the value
passed. TextInput implements it today; the other fields follow.

## Error ownership and live re-check

A field remembers whether the error showing is its own validation error, and
what was showing before. On a pass it clears only its own error and restores
the earlier error state and text, so an error a host set (a server refusal)
survives a passing `Validate`. A host calling `SetError` or `SetErrorText`
takes the error over. Once a validation error has shown, every change to the
value re-runs `Validate`, so the error clears as soon as the value is fixed,
whatever `ValidateOn` says.

## ValidateAll

`inputs.ValidateAll(root) bool` is the call a page's save makes first
(`if !inputs.ValidateAll(p) { return }`). It walks `Children()` depth-first,
skips a widget that is not visible together with its subtree (a hidden field
never blocks a save, see [field conditions](field-conditions.md)), skips a
`Validator` that is disabled or read-only, validates any other `Validator`
without descending into it, and checks every field instead of stopping at the
first failure, so every error shows at once. It does not move focus.

## What is not validation

Computed values and cross-field rules are not validation: a total is computed
by the data source, and a field shown only when a box is ticked is a Visible
condition, not validation.

Required, messages and triggers are typed fields in a designed file; the rule is in [Behaviour in a designed file](glimmer-files-and-catalog.md#behaviour-in-a-designed-file).
