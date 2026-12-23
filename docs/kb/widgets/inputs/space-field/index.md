# SpaceField

Part of `inputs` — package overview: [../index.md](../index.md).

glimmer's spacing input: a ComboBox of the theme's spacing rungs, each shown as
"×3 · 12dp" (multiplier · resolved pixels), with a trailing "Custom…" entry that
reveals a raw-pixel NumberInput. `NewSpaceField(id)` defaults to 3 base units
(the standard gap). It is the spacing analogue of [ColorField](../color-field/index.md)
and the host's spacing-property editor, composed of a ComboBox and a
NumberInput with no per-pixel drawing.

**Use theming units, not pixels:** a rung choice is theme-relative and tracks
`SpacingBase`, so it follows a theme retune. Custom is the off-scale escape
hatch for a value that genuinely is a pixel count.

An off-scale unit value (one not in `SpacingScale`) gets its own rung, inserted
in units order and labelled "×<n> · <px>dp", kept while the value stays
off-scale and dropped once it moves back onto the scale or to Custom. Rung
labels resolve against the active theme and re-label on a theme change.

**Use when:** a property editor or settings form edits a spacing value. For a
free numeric entry use [NumberInput](../number-input/index.md); for a colour,
ColorField.

## Variants

The shared field variant set, from the field's TextInput frame:

- **`Outlined`** (default) — outlined box, the label in the notch.
- **`Filled`** — tinted fill with an underline, the label inside the fill.
- **`Bare`** — no decoration, inline editing.

## Fields

| Group | Name | Default | What it does |
|---|---|---|---|
| Fields | `Label` | empty | The visible field's label. |
| Fields | `HelperText` | empty | Supporting line under the field. |
| Fields | `ErrorText` | empty | The message shown when `Error` is set. |
| Fields | `SpaceValue` | `theme.UnitsSpace(3)` | The picked spacing: a grid-unit multiple or raw pixels (`theme.SpaceValue{Units, Px, Raw, Name}`). |
| Features | `Variant` | `Outlined` | Outlined / Filled / Bare. |
| Features | `Size` | `Medium` | Small / Medium / Large, applied to both the rung combo and the custom px input. |
| Features | `Required` | false | Marks the field required and joins `ValidateAll`. |
| Features | `ValidationMessage` | empty | The error message used instead of the default. |
| Features | `ValidateOn` | `ValidateOnSave` | Save (the default) or Blur trigger for validation; `ValidateAll` always checks. |
| Features | `Error` | false | Forces the error tone. |
| Features | `Enabled` | true | Enabled state of both fields. |
| Features | `ReadOnly` | false | Read-only state of both fields. |

The field API is split across the two fields so the pair reads as one: Label,
HelperText, Error + ErrorText and Required go to the rung ComboBox's trigger
(the visible field); Variant, Size, Enabled and ReadOnly go to both the
ComboBox and the Custom NumberInput so the two match.

## Signals

- `SubscribeChanged(func(theme.SpaceValue))` — fires when the user picks a rung
  or edits the Custom px value. It is the catalog `Changed` signal and the
  `space` binding output (accessor `SpaceValue`).

Also `SetSpaceValue` / `SpaceValue` for programmatic edits (which do not fire
the signal). See [Signals & pub/sub](../../../signals-and-pubsub.md).

## Keyboard

The keys are the embedded controls': the combo opens and moves with its usual
combo keys, and the px field edits as a NumberInput (digits, arrows to step,
Enter to commit) when Custom is showing. No key is bound by SpaceField itself.

## Example

```go
fld := inputs.NewSpaceField("gap")
fld.SetLabel("Gap")
fld.SetSpaceValue(theme.UnitsSpace(2))
fld.SubscribeChanged(func(v theme.SpaceValue) {
	row.Gap = v
})
root.AddChild(fld)
```

## Screenshots

The variant generator writes one page per variant, each with a shot per swept
setting: [Outlined](outlined.md), [Filled](filled.md) and [Bare](bare.md).
