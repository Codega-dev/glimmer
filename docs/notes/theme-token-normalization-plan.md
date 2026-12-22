# Theme Token Normalization — route `Light()`/`Dark()` through `normalizeTokens`

Self-contained implementation plan. A fresh session should be able to execute
this from the repo + this file alone.

---

## 1. Root cause

`glimmer/themes/build.go` has three functions:

- `Build(t theme.Tokens) *theme.Theme` (line 17) — the public entry point:
  `return buildTheme(normalizeTokens(t))`.
- `normalizeTokens(t theme.Tokens) theme.Tokens` (line 23) — fills every
  zero-value token with an M3 default or a derived value (surface-container
  hierarchy, secondary/tertiary/error families, outline family, typography
  scale, component sizing, motion, tooltip…).
- `buildTheme(t theme.Tokens) *theme.Theme` (line 289) — assembles the
  `*theme.Theme`: component style tables, then `Tokens: t` (line 541).

The bug: [glimmer/themes/light.go](../../themes/light.go) (line 97) and
[glimmer/themes/dark.go](../../themes/dark.go) (line 99) both end with
`return buildTheme(t)` — calling `buildTheme` **directly**, skipping
`normalizeTokens`.

The Light/Dark token literals explicitly set: every colour + colour alias,
`Scrim`/`Shadow`, `SpacingXS..XL`, `RadiusXS..Full` — and nothing else.

**Every other token that `normalizeTokens` would default stays at its zero
value in the shipped Light/Dark themes.** Those tokens are effectively dead.
Nothing is *visibly* broken today only because widget readers mostly carry
`if token == 0 { hardcoded fallback }` guards. But the theme is the wrong
source of truth, and any new code that reads a token without a guard silently
gets `0` — exactly what happened with `CellPadding`/`IconLabelGap` (returned
`0`, collapsing the Tree cell inset and the icon→label gap).

Two of these tokens — `CellPadding` and `IconLabelGap` — are a step further
behind: they already have fields in `theme.Tokens`, but `normalizeTokens` has
**no default for them at all**, so even `Build`-constructed themes get `0`.
This plan adds those two defaults as part of the same pass.

### Tokens currently zero in Light/Dark (defaulted only by `normalizeTokens`)

Confirm the exact list by diffing `normalizeTokens`' `if t.X == 0` set against
the light.go/dark.go literals. As of this writing:

| Token | `normalizeTokens` default |
|---|---|
| `IconSizeSm` / `IconSizeMd` / `IconSizeLg` | 16 / 20 / 24 |
| `ScrollbarWidth` | 8 |
| `ScrollWheelLineStep` | 32 |
| `RowHeightDense` / `RowHeightDefault` | 36 / 40 |
| `SliderHandleSize` / `SliderTrackThick` | 20 / 4 |
| `SpacingCompact` | `SpacingXS/2` = 2 |
| `MotionDurationShort` / `Medium` / `Long` | 6 / 15 / 30 (frames) |
| `UndoCoalesceWindow` | 30 |
| `TooltipMaxWidth` | 300 |
| `Typography[H1..Button]` | 13 variant `TypographyStyle`s (FontSize 56…11) |
| `DropIndicator` | `= Tertiary` |
| `DialogBackdropOpacity` | 0.50 |
| `CellPadding` | 16 — **token field exists but `normalizeTokens` has no default; add it** |
| `IconLabelGap` | 16 — **token field exists but `normalizeTokens` has no default; add it.** M3 list-item icon→text gap; `display.Label.IconGap` already lets `Button` override to 8dp |

The colour-family derivations in `normalizeTokens` (surface containers,
secondary/tertiary/error, inverse, outline) are **no-ops** for Light/Dark —
every colour is already set explicitly — so the fix changes *only* the
component-sizing / typography / motion / tooltip tokens above.

Note: `theme.Tokens.Typography` is a fixed-size array
(`[typographyVariantCount]TypographyStyle`, see [theme.go](../../theme/theme.go) line 223),
not a map — so `normalizeTokens` writing into it is panic-safe even from the
Light/Dark path.

---

## 2. The fix

Make normalization impossible to bypass by moving it inside `buildTheme`:

1. **`buildTheme`** ([build.go](../../themes/build.go) line 289) — make the first
   statement `t = normalizeTokens(t)`. Now Light, Dark, and Build all funnel
   through it.
2. **`Build`** (line 17) — simplify to `return buildTheme(t)` (drop the now-
   redundant explicit `normalizeTokens` — `buildTheme` does it). Keep the
   exported `Build` function and its doc comment.
3. **`normalizeTokens`** — add the two missing component-sizing defaults
   alongside the existing ones (next to `SliderTrackThick` / `SpacingCompact`):
   `if t.CellPadding == 0 { t.CellPadding = 16 }` and
   `if t.IconLabelGap == 0 { t.IconLabelGap = 16 }`.

`Light()`/`Dark()` keep `return buildTheme(t)` unchanged — they are auto-fixed
because `buildTheme` now normalizes. light.go/dark.go need no edits (they
already set only colours + spacing + radius).

Apply all of 1–3 together before testing (order: edit `buildTheme`, then
`Build`, then add the two `normalizeTokens` defaults).

---

## 3. Why this needs its own session — the blast radius

Routing Light/Dark through `normalizeTokens` flips ~16 tokens from `0` to real
values. Most widget readers guard with `if token == 0 { fallback }` and the
fallback equals the `normalizeTokens` default, so they are **unaffected**.
Verified examples:

- `inputs.NewIconButton` ([iconbutton.go](../glimmer/inputs/iconbutton.go) line 43):
  `size := tk.IconSizeMd; if size == 0 { size = 20 }` — fallback 20 == default.
- `inputs.TextInput.themedStyle` ([textinput.go](../../inputs/textinput.go) line 887):
  `compact := Tokens.SpacingCompact; if compact == 0 { compact = 2 }` — 2 == default.

The **genuine visible change is Typography**. `display.Label.effectiveAttr()`
([label.go](../../inputs/label.go) line 105) returns `nil` when
`Tokens.Typography[Variant].FontSize == 0` — so today *every* Label with a
non-default `Variant` (H1…H6, Subtitle, Caption, Overline, Button) renders at
the **default** font instead of the variant size. After normalization those
Labels render at their proper variant size. Headings, captions, and overline
text across every widget will resize.

Therefore: **full shot regeneration + per-shot visual review is mandatory** —
which is why this is a standalone task, not an inline fix.

---

## 4. Tasks

### 4.1 Apply the fix
Edits 1–3 from §2.

### 4.2 Blast-radius audit
For each affected token (§1 table), `grep "Tokens.<Name>"` across `glimmer/`
and classify every reader:

- **(a)** guarded `if ==0 { fallback }` and fallback == `normalizeTokens`
  default → no change.
- **(b)** unguarded, or fallback ≠ default → behaviour changes; record it.

Known **(b)** candidates to check explicitly:
- `display.Label` Typography (described above) — expected, desired.
- `inputs.ColorField` ([colorfield.go](../../inputs/colorfield.go) line 92):
  `size := tk.IconSizeLg` in the constructor — confirm whether it is guarded.
- Any reader of `DropIndicator` / `DialogBackdropOpacity` (drag-over tint,
  modal scrim) — these are `0`→real now.

Also audit **`buildTheme`'s own body** (build.go ~289–540): it builds component
style tables from tokens. `SpacingLg/Sm/Md` are set in Light/Dark so padding
helpers (`btnPad` etc.) are unaffected, but any style built from an
IconSize / RowHeight / Slider token will change. Walk the body for such reads.

### 4.3 Regenerate and review shots
```sh
go run ./cmd/widget-shots
git diff --stat docs/shots/
```
Review **every** changed PNG. Each change must be explained by the audit
(expected: Typography-variant Labels resizing; component cells picking up
themed sizes). Anything unexplained is a regression — investigate before
proceeding.

### 4.4 Tests
```sh
go test ./...        # includes conformance
```
Theme-environment note: tests that never call `theme.SetTheme` still get a
zero-token `theme.Active()` — unchanged. Tests that build via `Light()`/
`Dark()` or `Build()` now see normalized values; check theme/typography tests
(e.g. [label_typography_test.go](../../inputs/label_typography_test.go),
[themes/build_*_test.go](../glimmer/themes/)) and update expectations only
where the new value is correct.

### 4.5 Optional cleanup (only if zero-risk)
Once a token is guaranteed populated, a widget's `if token == 0 { fallback }`
guard is dead code. Removing it is optional — do it only where it clearly
reduces duplication; do **not** churn widgets for its own sake. The guards are
also the safety net for the no-theme test path, so leaving them is defensible.

---

## 5. Files

| File | Change |
|---|---|
| [glimmer/themes/build.go](../../themes/build.go) | `buildTheme` normalizes; `Build` simplified |
| [glimmer/themes/light.go](../../themes/light.go) | remove stopgap `IconLabelGap`/`CellPadding` lines |
| [glimmer/themes/dark.go](../../themes/dark.go) | remove stopgap `IconLabelGap`/`CellPadding` lines |
| `docs/shots/*.png` | regenerated (review the diff) |
| widget files | only if §4.2 finds a **(b)** reader that needs adjusting |

---

## 6. Verification checklist

- [ ] `buildTheme` calls `normalizeTokens` as its first statement; `Build`
      simplified; stopgap lines gone from light.go/dark.go.
- [ ] `go build ./...` clean.
- [ ] `go test ./...` green, including conformance.
- [ ] `go run ./cmd/widget-shots` regenerates all shots; every PNG in
      `git diff --stat docs/shots/` is explained by the §4.2 audit.
- [ ] Typography-variant Labels render at their variant sizes (spot-check a
      shot with a heading/caption).
- [ ] No widget renders a zero-sized icon / scrollbar / row after the change.

---

## 7. Notes / risks

- The Typography resize is **expected and desired** — variant Labels finally
  honour the theme. It is the headline visible change.
- Motion-duration tokens only affect animation timing; static PNG shots will
  not show motion changes, but interactive behaviour now runs at themed
  durations instead of per-widget fallbacks.
- **garnish** (downstream consumer at `../garnish`) consumes glimmer's themes.
  It inherits this normalization automatically; its component sizing may shift.
  Out of scope for this plan — flag it for a follow-up garnish review.
- Keep `normalizeTokens` itself unchanged — it has been the intended spec all
  along; the bug was purely that Light/Dark bypassed it.
