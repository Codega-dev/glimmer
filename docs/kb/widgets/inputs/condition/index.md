# Condition

Part of `inputs` — package overview: [../index.md](../index.md).

One predicate comparison — **field, operator, value** — as a chip sentence:
up to three segments in one rounded shell. It is the leaf that rule surfaces
(the rule editor, the column funnel, inspector conditions) are built from, and
a standalone input in its own right.
`NewCondition(id, schema, init)`.

**Variants:** `Outlined` (default — a hairline outline on the raised surface),
`Filled` (tonal fill, no outline), `Outlined Small`, `Filled Small` (shorter
shell, tighter segments — for table cells and toolbars). The look is the
`ConditionVariant` enum; the sizes are the `HeightMult` / `PadMult` multiples,
which the named variants set together.

**Use when:** the user builds one comparison against a known set of fields — a
quick filter, a guard, a "show this when…" rule. For several conditions joined
by All / Any / None, use the [Rule editor](../rule-editor/index.md).

## The value

The value is **canonical predicate text** — the form guards and conditional
rules already store, e.g. `{"op":"gt","ref":"amount","val":"1000"}`:

- `Value()` / `SetValue(text)` read and write it; `""` means no condition yet.
  Text holding a group (and / or / not) rather than one comparison clears the
  condition — a group belongs to a rule editor.
- `Changed` publishes a `ConditionChangeEvent{Value, Node, Complete}` on every
  edit. `Complete` is false while a field is unpicked, a value is missing, or a
  segment is invalid.
- `Node()` / `SetNode(n)` are the typed form of the same leaf.

As a catalog input it binds like other inputs: a `value` output (read by a
filter or a wire) and a `value` input (a stored rule loads straight in).

## The schema decides every segment

The host supplies a `predicate.Schema` — the fields that can be compared, each
with a ref, label, kind (text / number / choice / date / flag) and, for a
choice, its options. In code that is `SetSchema`; in the designer it comes from
a data binding (`DataShapeSchema`) that emits the schema from a source's
columns. The condition stores only `{op, ref, val, val_ref}` and looks the kind up again
on every rebuild, so a schema that changed under a stored condition shows as an
invalid segment instead of being silently reinterpreted.

| Segment | Widget |
|---|---|
| Field | autocomplete over the schema's fields, led by the kind glyph; hidden when the schema has exactly one field (adopted automatically); a typed box with no schema |
| Operator | a select over the kind's operators; a flag reads **is on** / **is off** and has no value segment |
| Value | chosen by kind × operator × whether the field lists options (below) |

Value editors: none for *is set* / *is not set* and for flags; a numeric text
field for numbers (empty reads as empty, never `0`); a closed autocomplete for a
choice; a free-solo combo for text that lists suggestions, else a text field; a
multi-select for *is any of* / *is none of* (closed for a choice, typed chips
for text); a date field for dates. **Free solo appears only for text, and for
a choice with no options of its own** — a choice's listed options are its whole
domain, a text field's options are suggestions.

## A value that is another field

For every kind, a one-value operator offers the schema's other fields of
the same kind as the value, shown by their schema labels. Picking one
stores `node.ValRef` and clears `node.Val` — a field comparison: the
left field is compared with the right field's current value at evaluation
time. Typing or picking a fixed value clears `ValRef`; changing the row's
field or operator so the chosen field is no longer offered clears it too.
With a nil schema, or no other field of that kind, nothing is offered and
the segment behaves as before. A `ValRef` naming no field of the schema
(or of a different kind) is reported like an unknown left field; a `ValRef`
naming a field of the schema makes the row `Complete()`. A set operator
never offers a field pick.

Separately, for a text or choice field with a one-scalar operator, the
value segment also offers every schema field with `Field.AsValue` set and
the same kind, shown by its label. Picking one stores a ref value —
`{"ref": "<ref>"}` (`predicate.RefValue`) — meaning "the current value of
that field"; evaluation resolves it through the `Resolver`, and when the
referenced value is absent the comparison is false for every operator.
A ref value naming a field the schema no longer lists shows as an
invalid value segment, like any other stale value. Widget-output value
sources (`SetValueSources`) are offered next to both, unchanged.

## Edits carry over

- A new field keeps the operator when its kind offers it (else the kind's
  first) and keeps the value only when it still fits.
- Switching between one value and a list wraps the value or keeps the first.
- Switching to *is set* parks the value; switching back restores it.

## States

- **Unpicked** — dashed outline, only the field segment ("pick a field").
- **Invalid** — red outline, the faulty segment's text in red, and a caption
  below: unknown field, an operator the kind doesn't offer, a value that doesn't
  parse, or a choice not in the list. The stored condition is never rewritten.

A valid condition measures exactly its shell; the hidden caption takes no
space, and adds its line only while it is visible — so a hosting row (a
rule leaf sits at chip height plus its host's gap) grows only for invalid
leaves.

The prompt and error outlines show on a `Filled` condition too.

## Composition

Segments are stock widgets in their bare (cell) form — `ComboBox`,
`TextInput`, and the date field datetime registers through
`RegisterConditionDateEditor` — inside a `SegmentedRow`, which draws the one
shell and the dividers. The grip, remove button and drag belong to the host.
