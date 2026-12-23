# FilterEditor

Part of `inputs` — package overview: [../index.md](../index.md).

The operator + value control at the heart of column filtering: an operator
picker above (Stacked) or beside (Inline) a value field. `NewFilterEditor(id,
ops, opts, init)` builds the panel shape; `SetVariant` switches it to the row
shape. It owns no buttons and no apply/clear semantics — the host (a column
funnel popup, a filter bar's add/edit popover, a design-time authoring row)
composes those around it.

`ops` is the operator set the column offers (see `FilterOpsFor`), so the editor
only ever shows operators that make sense for the column: a single-operator
column hides the picker and just shows the value. `opts` is the column's value
set; nil means free text. `init` seeds the operator and value. `SetOperands`
swaps all three when the edited column changes.

**Use when:** editing one column filter. For a whole predicate as chips use
[RuleEditor](../rule-editor/index.md); for the same predicate typed, use
[ExpressionBar](../expression-bar/index.md).

## Variants

- **`Stacked`** (default) — the panel shape: the operator set as a radio list
  with the value field beneath it. Used in a popover with room for every
  operator.
- **`Inline`** — the row shape: the operator as a compact dropdown beside the
  value field. Used where a filter is edited in a form row.

`SetVariant` returns the editor, so a construction can chain
(`NewFilterEditor(...).SetVariant(FilterEditorInline)`); the edited filter is
carried across the rebuild, and subscribers stay subscribed because the signals
belong to the editor, not to the controls it rebuilds.

## Fields

| Group | Name | Default | What it does |
|---|---|---|---|
| Features | `Variant` | `Stacked` | Stacked (panel) or Inline (row). |

No data Fields: the operator set, the value set and the seeded filter come from
the constructor or `SetOperands`, not from a saved field.

## Signals

- `SubscribeChanged(func(ColumnFilter))` — live edits: operator change or value
  change/pick, with the current filter.
- `SubscribeSubmitted(func())` — an Enter keypress in the free-text value field
  (never fires for the combo path). Hosts wire this to their Apply.

`Filter()` reads the edited `ColumnFilter{Op, Value, Values}` at any time.

## Keyboard

Enter in the free-text value field submits (the `Submitted` signal). Otherwise
the keys are the embedded controls': the radio list or combo moves with its
usual keys and the value field edits as a text field or combo.

## Value shapes

The operators need two value shapes, so the editor builds both and shows the
one the selected operator needs: scalar operators (Contains, Equals, Starts
with, Greater than, Less than, Not equals) edit one value in a text field or
combo; the set operators (Is one of, Is not one of) edit a list in a
multi-select combo. The hidden field collapses out of the layout.

## Example

```go
fe := inputs.NewFilterEditor("title-filter", inputs.FilterOpsFor(inputs.FilterKindText), nil, inputs.ColumnFilter{})
fe.SetVariant(inputs.FilterEditorInline)
fe.SubscribeChanged(func(f inputs.ColumnFilter) { apply(f) })
fe.SubscribeSubmitted(func() { commit() })
root.AddChild(fe)
```

## Screenshots

Per-variant shots: [Stacked](stacked.md) and [Inline](inline.md).
