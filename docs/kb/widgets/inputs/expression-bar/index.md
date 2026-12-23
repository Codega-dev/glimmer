# ExpressionBar

Part of `inputs` (catalog category `inputs`) — package overview: [../index.md](../index.md).

Typed predicate with field completion, the keyboard twin of
[RuleEditor](../rule-editor/index.md)'s chips: both views parse into the
identical tree, so chips and text never disagree and the keyboard is never a
second-class route. `NewExpressionBar(id, schema, init)`.

**Use when:** a filter is typed faster than it is built from chips. The schema
is the host's to supply; nil accepts any ref (completion then offers nothing).

What it does:

- **Live re-parse.** Typing re-parses on every keystroke. A tail that does not
  parse stays visible (it is never silently dropped) with its problem stated
  underneath, plus a did-you-mean fix when the parser has one.
- **Completion.** Offers the schema's fields at the caret — the same source a
  chip field picker reads, so the two views can never offer different fields.
  Picking one splices the ref in.
- **Chips handoff.** The chips toggle hands off to the host, which swaps in
  whatever chip view it owns (typically a RuleEditor over the same schema); the
  bar never embeds an editor.

## Variants

- **`Default`** (default) — the typed predicate line with field completion;
  the widget has no look to vary (the variant names the form and anchors
  descendant styling).

## Fields

| Group | Name | Default | What it does |
|---|---|---|---|
| Fields | `Value` | empty | The raw text, exactly as shown. |

No Features or Style in the catalog entry: the bar composes TextInput, Button
and Label, so visual styling lives on those.

## Signals

- `SubscribeChanged(func(ExprChangeEvent))` — the catalog `Changed` signal and
  the `value` binding output (accessor `Value`). `ExprChangeEvent` carries the
  raw `Text`, the parsed `Node` (zero when it does not parse), every `ExprError`
  with byte offsets, and `Complete` (non-blank text with no errors).
- `SubscribeSwitchToChips(func())` — the chips toggle was pressed.

Read the parsed state with `Node()` (valid exactly when `Complete()`), the text
with `Value()`, and seed it with `SetValue(text)` / `SetNode(n)` /
`SetSchema(s)`.

## Keyboard

Type to edit; the text field's own keys apply (arrows, Home/End, selection,
clipboard). Completion opens at the caret and is accepted with Enter or Tab,
dismissed with Escape. The chips button is a normal Button in the tab order
(Enter/Space).

## Example

```go
schema := predicate.SliceSchema([]predicate.Field{
	{Ref: "status", Label: "Status", Kind: predicate.KindText},
	{Ref: "amount", Label: "Amount", Kind: predicate.KindNumber},
})
bar := inputs.NewExpressionBar("expr", schema, predicate.Node{})
bar.SubscribeChanged(func(ev inputs.ExprChangeEvent) {
	if ev.Complete {
		apply(ev.Node)
	}
})
bar.SubscribeSwitchToChips(func() { showChips() })
root.AddChild(bar)
```

## Screenshots

The variant generator writes the Default page with its shot: [Default](default.md).
