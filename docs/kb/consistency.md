# Cross-widget consistency

One design system, not a shelf of widgets. A user never meets a widget
alone — they meet rows of them in one surface — so any treatment that
appears twice must match: the same state, the same role, the same rhythm,
wherever it shows up.

## The pairs test

Hold any two widgets side by side — or one widget in two states — and ask
four questions. This is the `pairs` lens in widget-audit, promoted from
audit heuristic to contract:

- **Radii** — do related surfaces share a radius? A control and the popup
  it owns resolve the same shape role (the role comes from `w.Shape()`,
  never a literal), so a field and its dropdown read as one object.
- **Spacing rhythm** — do gaps step to the same grid (`tk.Space(mult)` on
  the `SpacingBase` unit)? One widget breathing at 8px beside another at
  10px breaks the surface even when each is internally even.
- **Fill tones** — do the same states use the same derivation (see
  [Interaction states](theme-and-tokens.md))? Two selection fills or two
  focus treatments in one surface is a defect even when each looks fine
  alone.
- **Text sizes** — do labels come from the same `UITextStyles` scale at the
  same `BaseFontSize`? Two adjacent captions at visibly different sizes read
  as two systems.

## Same role, same look

Widgets that play the same role converge: text-entry fields share a height
rhythm, pills resolve `Pill`, cards sit at the same elevation step. A widget
may differ from its peers only where its function differs — a difference
with no functional reason is a different system wearing the same theme.

## See also

- [Theme & tokens](theme-and-tokens.md) — the token vocabulary and the
  interaction states these comparisons judge against.
- [Shape & density](shape-and-density.md) — shape roles and the focus ring.
- [Layout](layout.md) — the spacing grid these comparisons measure on.
