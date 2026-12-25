# Field conditions

Any field a designer can set can instead be chosen by conditions: an ordered
list of *when → value* rows, read top-down exactly as it evaluates — **first
match wins** — ending in the field's own value, the **otherwise**. Conditional
formatting, conditional visibility and conditional enablement are one
primitive.

```go
catalog.Conditional{When: `v2:{"op":"eq","ref":"status","val":"overdue"}`, Value: "token:Theme/ErrorContainer"}
```

`When` is canonical predicate text (`predicate`); `Value` is the field's
value in the string form `catalog.EncodeFieldValue` writes and
`catalog.DecodeFieldValue` reads: `true`/`false`, a decimal, a colour's storage
form (a token reference, never a bare literal in a designed file), a dimension,
an enum's option label, or the string itself.

## Otherwise is the plain value

A field's conditions never hold its plain value — that stays wherever it
already lives (an instance prop, a variant override, the widget default). So
adding a condition changes nothing until it names a field, and removing the
last returns the field to exactly what it was. The round trip is lossless by
construction.

## Two scopes, two evaluators

| Field | Conditions read | Evaluated by | Lives on |
|---|---|---|---|
| **Widget-level** (Visible, Enabled, Text, Fill…) | page context: another widget's output (`statusPick.value`), the enclosing record (`record.status`) | `conditions` — the host re-evaluates when anything it reads changes | the instance |
| **Per-row** (`FieldSpec.PerRow`: a table's RowFill, RowTextColor, RowVisible) | the row: its columns and `state.selected` / `state.hovered` / `state.disabled` | the widget, per row at paint (`catalog.RowConditionalHost`) | the instance or a **variant** |

A variant cannot carry widget-level conditions: it knows nothing of the page it
will be used on. `catalog.ApplyVariant` hands a variant's per-row lists to the
widget and clears them when the next variant has none.

### `conditions`

```go
f, _ := conditions.Bind(btn, "Button", "Enabled", rows) // otherwise = btn's value now
f.Eval(resolve)                                          // writes only when the winner changes
```

Bind belongs after the widget's own setup: the value the field holds then is
the otherwise. A condition that does not parse, or a value that does not
decode, is dropped and reported; the rest still evaluate. `conditions.Set`
evaluates a page's fields together against one resolver.

### Per-row on Tree

`Tree.SetRowConditionals(field, rows)` installs a per-row field's list.
RowFill paints under the selection and hover washes (a formatted row still
reads as selected); RowTextColor tints the Tree's own cells (authored cells
keep their styling); RowVisible false drops the row like a filter.
`Tree.RowSchema()` lists what per-row conditions may compare.

## What a condition can read

A widget-level condition reads another widget's catalog Outputs as
`<id>.<output>` — for example `apply-discount.checked` (a Checkbox) or
`status.value` (a TextInput) — and the record scope's columns as
`record.<column>`. Every value input declares an Output for the condition
picker to name (pinned by the catalog outputs conformance test); a
checkbox's ref is `.checked`.

## Comparison semantics

`When` always answers the same whether it runs through `predicate.Evaluate`
(ad hoc) or a compiled `predicate.Program` (`predicate.Compile` +
`Program.Match`, the path a Tree's per-row rules and `conditions`
take) — one comparison core backs both. The rule it follows:

- String ops (`eq`, `ne`, `in`, `not_in`, `contains`, `starts_with`) fold
  case and **trim surrounding whitespace** on both sides, so `" a"` equals
  `"a"`. `regex` is the exception: the pattern carries its own case
  semantics (`(?i)`), and the subject is matched exactly, untrimmed.
- Numeric ops (`gt`, `gte`, `lt`, `lte`) parse strictly: a numeric prefix
  followed by trailing junk (`"12abc"`) is not a number, so the comparison
  denies rather than reading it as `12`.
- Temporal ops (`before`, `after`) parse with `timefmt.ParseTime`, the
  same layout table `data` uses for a frame's time column, so a
  date string compares the same whether it drives a chart or a predicate.
  `timefmt` imports only the standard library: `predicate` runs
  server-side in omni's workflow guards and must not pull in the widget
  stack.
- Zoned text keeps its zone; screens read the rest as local time; server
  guards read it as UTC.
- A resolver may return an unconverted scalar (an `int` link count, a
  `bool`); it compares as its `fmt` text. Lists and objects compare as
  empty.
- A comparison's right side may be another field instead of a fixed
  value: a `ValRef` names the ref whose resolved value is compared, with
  the same coercion as a fixed value. Such a comparison never holds when
  either side is absent — `ne` included. Stored predicate text carrying a
  field comparison starts with the `v3:` prefix; text without one keeps
  the `v2:` prefix.

## A value that is another field

A comparison's value can be another field instead of a literal: `Val`
holding `{"ref": "<ref>"}` (`predicate.RefValue`) means "the current
value of `<ref>`, read through the same `Resolver`" — `ticket.assignee_id`
equals `actor.id`. It works for `eq`, `ne`, `gt`, `gte`, `lt`, `lte`,
`before`, `after`, `contains` and `starts_with`; `in`, `not_in`, `regex`,
`empty` and `not_empty` refuse it. When the referenced value is absent
(the resolver returns nil or an empty value) the comparison is false for
every operator, `ne` included. A schema marks a field that may stand on
the value side with `Field.AsValue`; the `Condition` value segment then
offers those fields beside literal values.

## Visible is common

`catalog.CommonFields()` holds the fields every widget has by being one —
today `Visible`, on `core.BaseWidget`. `catalog.FieldSpecFor` falls back to
them, so a Visible condition works on any widget.

Where a designed file may carry behaviour, and where not: [Behaviour in a designed file](glimmer-files-and-catalog.md#behaviour-in-a-designed-file).
