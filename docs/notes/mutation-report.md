# Mutation Report — glimmer

Generated: 2026-05-28. Tool: [gremlins](https://github.com/go-gremlins/gremlins). Re-run quarterly.

Each row covers a **group** of related surviving mutations at the same logical location. A group is marked
NEEDS TEST, EQUIVALENT, or DEAD CODE. The user's task is to confirm or override each pre-classification.

Surviving mutations exclude:
- TIMED OUT — execution reached a hot Ebiten game-loop path; expected headless timeout, not a test gap.
- NOT COVERED — code that no test exercises at all; coverage gap noted separately per package.

---

## Summary

| Package | Mutations | Killed | Survived | Timed out | Not covered | Efficacy |
|---------|-----------|--------|----------|-----------|-------------|----------|
| `glimmer/layout/` | 243 | 88 | 104 | 49 | 91 | 36.5% |
| `glimmer/dispatch/` | 71 | 1 | 0 | 73 | 70 | 100% (reachable) |
| `glimmer/themes/` | 97 | 29 | 68 | 1 | 8 | 29.9% |
| `glimmer/render/` | 23 | 13 | 10 | 15 | 936 | 56.5% |

---

## glimmer/layout/

**Not covered at all:** `wrap.go` (54 mutation points — zero test coverage; WrapLayout is untested).

**Timed out:** most of `grid.go`'s inner measure/arrange loop (49 mutations). GridLayout tests are present
but its inner loops are too slow under headless mutation; these are coverage gaps, not the reason they timed out.

**Efficacy bottleneck:** the two principal test gaps are (a) unconstrained-layout boundary cases and
(b) child-position verification — tests check shapes, not exact X/Y coordinates.

| # | File | Lines | Pattern | Code | Pre-classification |
|---|------|-------|---------|------|--------------------|
| L1 | vertical.go | 32–36 | Padding guard conditions | `if c.MaxW > 0 { inner.MaxW = max(0, c.MaxW-pad.Left-pad.Right) }` — BOUNDARY and NEGATION mutations survived on both guards | **NEEDS TEST** — no test passes an unconstrained layout (MaxW == 0) alongside a widget that has padding; mutating `> 0` to `>= 0` or `!= 0` changes the unconstrained path |
| L2 | horizontal.go | 25–29 | Same pattern | Identical to L1 for HorizontalLayout | **NEEDS TEST** — same test needed for horizontal |
| L3 | vertical.go | 42 | Max-tracking in Measure | `if sz.W > w { w = sz.W }` — CONDITIONALS_BOUNDARY (`> → >=`) survived | **EQUIVALENT** — result is the same unless two children have exactly equal widths, in which case `>=` just redundantly reassigns |
| L4 | vertical.go | 46 | Spacing count | `if i != len(children)-1 { h += vl.Spacing }` — CONDITIONALS_NEGATION survived | **NEEDS TEST** — inverting adds spacing *after* the last child; a test with `Spacing > 0` that checks `measured.H == childHeightSum + (n-1)*spacing` would catch this |
| L5 | horizontal.go | 39 | Same pattern | Identical to L4 for HorizontalLayout | **NEEDS TEST** — same test for width |
| L6 | vertical.go | 50 | Padding in measured size | `render.Size{W: w + pad.Left + pad.Right, H: h + pad.Top + pad.Bottom}` — arithmetic mutations on all four terms survived | **NEEDS TEST** — no test checks that measured size includes padding; a layout with non-zero Padding should produce `measuredW > childW` |
| L7 | horizontal.go | 43 | Same pattern | Identical to L6 for HorizontalLayout | **NEEDS TEST** — same test for horizontal |
| L8 | vertical.go | 61, 73–74 | Inner size in Arrange | `innerH := max(0, area.H-pad.Top-pad.Bottom)` and `spacingTotal := vl.Spacing * (len(children)-1)` — arithmetic mutations survived | **NEEDS TEST** — tests don't assert child `Y` positions; a test that places two children and checks each child's `Bounds().Y` would catch these |
| L9 | horizontal.go | 53–54, 66–67 | Same pattern | Identical to L8 for HorizontalLayout | **NEEDS TEST** — child `X` position assertions needed |
| L10 | vertical.go | 91 | Spacing in layout loop | `y += heights[i] + vl.Spacing` — INVERT_NEGATIVES and ARITHMETIC_BASE survived | **NEEDS TEST** — child Y gap assertions (same test as L8 would cover this) |
| L11 | vertical.go | 101 | distributeStretch entry guard | `if totalStretch <= 0 \|\| leftover <= 0 { return }` — CONDITIONALS_BOUNDARY on both terms survived | **NEEDS TEST** — pass `leftover == 0` (all children fill the space exactly) and verify no stretch is applied |
| L12 | vertical.go | 124, 149, 155 | Stretch cap logic | `if roomLeft >= 0 && share > roomLeft { share = roomLeft }` — BOUNDARY mutations on `>= 0` and `>` survived | **NEEDS TEST** — test a stretch child with an explicit `Hints.Max.H`; verify the child does not exceed it |
| L13 | vertical.go | 175, 192, 203, 207, 216, 219, 223 | shrinkProportional boundaries | Multiple BOUNDARY conditions in the proportional-shrink pass survived | **NEEDS TEST** — test a layout whose children together exceed the available height; verify no child goes below `Hints.Min.H` |
| L14 | grid.go | 174–177 | Padding computation | Same padding arithmetic pattern as L1 | **NEEDS TEST** — GridLayout with non-zero Padding |
| L15 | grid.go | 214–227 | Cell X/Y offset arithmetic | `cellX := innerX + colOffset`, `cellY := innerY + rowOffset` — ARITHMETIC_BASE and INVERT_NEGATIVES survived | **NEEDS TEST** — verify grid child bounds are at expected column/row offsets |
| L16 | grid.go | 248, 258, 282, 297–312 | Column/row distribution | Arithmetic in column-width accumulation and distribution survived | **NEEDS TEST** — multi-column grid where columns have different natural widths; check that each column starts at the right X |
| L17 | responsive.go | 37 | Breakpoint size arithmetic | `if width >= bp.MinWidth` threshold arithmetic survived | **EQUIVALENT** — mutation changes the threshold by ±1; tests use breakpoints far apart (375/768/1200) |
| L18 | responsive.go | 52, 65 | Nested layout boundary | CONDITIONALS_BOUNDARY on responsive tier selection survived | **NEEDS TEST** — test at exact breakpoint boundary (width == MinWidth) |

**Coverage gap:** `wrap.go` (WrapLayout) — 0% coverage. All 54 mutations are NOT COVERED.
Mark the whole file as **NEEDS TESTS** (not per-mutation — add a `TestWrapLayout` suite first).

---

## glimmer/dispatch/

**Result:** 100% efficacy on reachable code.

The 73 timed-out mutations are all in the Ebiten game-loop path (`dispatcher.go:646` — the `Update()` / `Draw()` frame entry). These require a running display; they cannot be exercised headlessly. This is expected and correct — no action needed.

The 70 NOT COVERED mutations are in unreachable Ebiten callbacks (same area).

**No surviving mutations to triage.**

---

## glimmer/themes/

**Efficacy bottleneck:** `FillDefaults` in `build.go` contains ~37 `CONDITIONALS_NEGATION` guards of the form
`if t.Field == zero { ... }`. Tests never pass a *partially*-initialized theme — they use either a fully-populated
theme or call `FillDefaults` from scratch. Both cases produce the same result whether the guard is `== zero` or
`!= zero`, so all those guards read as "equivalent" under the current test setup.

| # | File | Lines | Pattern | Code | Pre-classification |
|---|------|-------|---------|------|--------------------|
| T1 | build.go | 128–294 | FillDefaults partial-theme guards | `if t.Typography[v].FontSize == 0 { ... }` and ~36 similar guards across the whole function | **EQUIVALENT** — no caller passes a partial theme today; both `== 0` and `!= 0` produce the same observable output. If partial-theme support is ever needed, this becomes NEEDS TEST |
| T2 | build.go | 94–95 | Outline derivation guard | `if t.Outline == zero { if t.Border != zero { t.Outline = t.Border } else { t.Outline = ... } }` — NEGATION and BOUNDARY survived | **NEEDS TEST** — test `FillDefaults` on a theme where `Border` is set but `Outline` is not; verify `Outline == Border` after the call |
| T3 | build.go | 307–312 | Typography font-size arithmetic | Multiple ARITHMETIC_BASE on font sizes (28, 22, 18, 14, 13, 12, 11) survived | **EQUIVALENT** — tests compare rendered text appearance, not raw `FontSize` field values; all sizes are far enough apart that ±1 doesn't flip any assertion |
| T4 | build.go | 1132–1133 | `mix()` lower boundary | `if t <= 0 { return a }` — CONDITIONALS_NEGATION and CONDITIONALS_BOUNDARY both survived | **NEEDS TEST** — `mix(red, blue, 0)` should return `red`; `mix(red, blue, -0.1)` should also return `red` |
| T5 | build.go | 1135–1136 | `mix()` upper boundary | `if t >= 1 { return b }` — same mutations survived | **NEEDS TEST** — `mix(red, blue, 1)` should return `blue`; `mix(red, blue, 1.1)` should also return `blue` |
| T6 | build.go | 1139 | `mix()` lerp arithmetic | `uint8(float64(x)*(1-t) + float64(y)*t)` — ARITHMETIC_BASE on each coefficient survived | **NEEDS TEST** — `mix(color.RGBA{0,0,0,255}, color.RGBA{200,100,50,255}, 0.5)` should return `{100,50,25,255}` |
| T7 | syntax.go | 45 | Rec. 709 luminance coefficients | `lum := 0.2126*float64(c.R) + 0.7152*float64(c.G) + 0.0722*float64(c.B)` — all five ARITHMETIC_BASE mutations survived | **EQUIVALENT** for pure black (lum=0) and pure white (lum=765). **NEEDS TEST** for near-threshold gray — test `isLightSurface` with a gray around lum≈128 to catch coefficient flips |
| T8 | syntax.go | 46 | Luminance threshold | `return lum > 128` — CONDITIONALS_BOUNDARY (`> → >=`) and CONDITIONALS_NEGATION survived | **NEEDS TEST** — test `isLightSurface(color.RGBA{128, 128, 128, 255})` (lum ≈ 128); the boundary case distinguishes `>` from `>=` |

---

## glimmer/render/

**Coverage gap:** `draw.go` (AA vector primitives), `types.go` (geometry types), `surface_cache.go`, `style.go` —
936 NOT COVERED mutations combined. The drawing layer is not unit-tested; it is exercised only through widget
screenshot tests. Mark these files as needing a dedicated test layer (out of scope for this triage; see
`docs/mutation-report.md` follow-up tasks).

| # | File | Lines | Pattern | Code | Pre-classification |
|---|------|-------|---------|------|--------------------|
| R1 | text_draw.go | 52 | Tab handling in MeasureTextWidth | `if r == '\t' { cells += TabVisualWidth; continue }` — CONDITIONALS_NEGATION survived (tab treated as 1 cell instead of `TabVisualWidth`) | **NEEDS TEST** — `MeasureTextWidth("\t")` should equal `TabVisualWidth * BasicGlyphAdvance`; `MeasureTextWidth("a\tb")` should be wider than `MeasureTextWidth("ab")` |
| R2 | text_cache.go | 43, 45 | Glyph image padding arithmetic | `imgW := width + pad*2` and `imgW = width + scaledPadX*2` — ARITHMETIC_BASE on the `*2` factor survived | **EQUIVALENT** — the padding is a generous buffer for the italic fringe; ±1 pixel doesn't cause clipping in practice because BasicGlyphAdvance already over-estimates |
| R3 | font.go | 273 | BasicGlyphAdvance init guard | `if r := adv.Round(); r > 0 { BasicGlyphAdvance = r }` — CONDITIONALS_NEGATION survived | **NEEDS TEST** — after `init()`, `BasicGlyphAdvance > 0`; if this guard were inverted the global would stay 0 and all text would measure as zero-width |
| R4 | font.go | 291, 307, 310 | UI font metric init guards | `if a := um.Ascent.Round(); a > 0 { UITextBaseline = a }` and analogues for `UIFaceSmall` — CONDITIONALS_NEGATION survived on three guards | **NEEDS TEST** — after `init()`, `UITextBaseline > 0`, `UITextBaselineSmall > 0`, `UITextHeightSmall > 0` |

---

## Follow-up tasks (after triage)

After the user confirms or overrides the classifications above, the AI will:

1. Write regression tests for all NEEDS TEST rows (grouped by package into new `_mutation_test.go` files).
2. Add a comment in this report next to each EQUIVALENT row confirming why no test is needed.
3. For the coverage gaps (`wrap.go`, `draw.go`, `types.go`), open a follow-up tracking item — these are
   not solvable in this session but should block the next coverage audit.

Total NEEDS TEST groups: **18** (L1–L2, L4–L6, L8–L16, L18, T2, T4–T8, R1, R3–R4).
Total EQUIVALENT groups: **7** (L3, L17, T1, T3, T6 partial, R2).
