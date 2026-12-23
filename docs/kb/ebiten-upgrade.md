# Ebiten upgrade: 2.9.9 → 2.10.7 → 2.11.0-alpha (and main)

This page is the comparison of glimmer on two Ebiten versions, so that a move
is a decision with evidence instead of a hope. It was produced by
`cmd/ebiten-compare` and `cmd/gpu-parity -dump`, which exist for exactly this
(see [Testing & conformance](testing-and-conformance.md#dumping-the-gpus-pictures--dump-and-ebiten-compare)).

## The three versions and the command

| Role | Module | Notes |
|---|---|---|
| BASE | `github.com/hajimehoshi/ebiten/v2@v2.9.9` | what `go.mod` requires today (tag `f65118d0`, 2026-03-03) |
| ALPHA | `github.com/hajimehoshi/ebiten/v2@v2.10.7` | latest 2.10 release (tag `a6099c92`, 2026-12-05, on the `2.10` branch) |
| TARGET | `github.com/hajimehoshi/ebiten/v2@v2.11.0-alpha` | latest v2.11 pre-release (tag `13dafaed`, 2026-09-05) |
| MAIN | `github.com/hajimehoshi/ebiten/v2@v2.11.0-alpha.0.20261223170817-ec712765df19` | `main` at `ec712765`, 2026-12-23: 757 commits past TARGET |

TARGET is the plan's target; MAIN is added because it is what a consumer would
get by moving to `main`, and because several fixes the plan names (259cc9b2,
7846f326, 4dcb479b) landed *after* the TARGET tag. v2.9.9 → MAIN is 1655
commits, which is the "about 1650" in the plan.

The command that produced the numbers (one window at a time; it needs a
display, `DISPLAY=:0` on WSL):

```
go run ./cmd/ebiten-compare -out DIR \
  github.com/hajimehoshi/ebiten/v2@v2.9.9 \
  github.com/hajimehoshi/ebiten/v2@v2.10.7 \
  github.com/hajimehoshi/ebiten/v2@v2.11.0-alpha
```

and, for MAIN, the same command with the pseudo-version as the third target.
The module cache here is read-only, so the runs used a writable copy
(`GOMODCACHE` set to a copy of `go/pkg/mod/cache/download`); nothing else was
changed. Giving one version twice gives an empty report (`no difference across
2 version(s)`), which is the control that the differences below are real.

## The counts

688 scenes are dumped, on both backends. A scene counts as differing when at
least one of its two backends differs from BASE.

| Version | GPU scenes | CPU scenes | Scenes differing | GPU only | CPU only |
|---|---|---|---|---|---|
| ALPHA (v2.10.7) | 602 | 602 | 603 | 1 (`chart-flow-general-dense`) | 1 (`container-plain`) |
| TARGET (v2.11.0-alpha) | 601 | 602 | 602 | 0 | 1 (`container-plain`) |
| MAIN (2026-12-23) | 675 | 602 | 676 | 74 | 1 (`container-plain`) |

- 602 of 688 scenes differ at TARGET. The 86 that do not are the scenes whose
  pixels are shapes or solid fills with no text and no scaled image (see
  below: at MAIN, `parity-concave`, `parity-large-rounded`, `parity-primitives`,
  spacer and skeleton scenes join the differing set, so shape scenes are not
  all stable).
- ALPHA and TARGET differ from each other by one GPU scene
  (`chart-flow-general-dense` differs on ALPHA only, 143 px: it is a
  chart with animation, so its dump is not stable frame to frame) and by
  counts on 77 of the 601 common GPU scenes: in 74 of them ALPHA differs by
  more (up to 129 px) and in 3 by less (up to 13). 524 are identical. These
  are sub-pixel shifts, not new features: no scene appears or disappears.
- `metrics.json` at TARGET: `textureMemory.bytes` 786267136 → 787792896
  (+1525760 B, +1.46 MiB; 749.8 → 751.3 MiB as the dump prints it) and 28
  advance fields of 14 text styles: every `advance.latin` and `advance.accent`
  grew (`Body.latin` 94 → 97, `Display Large.latin` 416 → 429,
  `Caption.accent` 58 → 59, …). `cjk`, `emoji`, `tab`, line height and ascent
  did not change. ALPHA reports the same 28 advances and the same texture
  number. MAIN reports the same 28 advances but `textureMemory.bytes`
  716489728 (−69.8 MiB against BASE).

## Grouping: what actually differs

Because the same scenes differ on the CPU backend, and the CPU backend does
not touch Ebiten's drawing, the biggest group is not Ebiten's GPU at all: it is
the text measurement Ebiten drags in.

### Cause 1: go-text/typesetting moved from v0.3.0 to v0.3.5 (TARGET/ALPHA module graph)

Ebiten v2.10 and later require `github.com/go-text/typesetting v0.3.5` (BASE
resolved v0.3.0). glimmer shapes with go-text on the CPU backend, and
`go list -m all` in this checkout's go.mod copy with the Ebiten replace shows
v0.3.5 in the graph, so the CPU pixels move too. The measured effect on the
advance of `Hamburgefonstiv` at 14 px: 110 (BASE) → 113 (v0.3.5), and Ebiten's
own text/v2 face moves the same way (110.125 → 113.094, see Cause 4: both
engines shape with go-text, so this is one change seen twice, not two). Upstream
commit that brought it:
`text/v2: update go-text/typesetting and use ShapeNoExtents to calculate
advance` (`54103ad0`, 2026-05-06) plus the later go-text bumps
(`a8b362d3`, `4f474b00`, `a0974baf`, 2026-07-11…2026-09-05).
**Verdict: intended upstream change** (a dependency bump; the advance really is
the font's, and Ebiten's own measurement moved with it by the same amount:
110.125 → 113.094, Cause 4).

This is why glimmer's CPU pictures and its GPU pictures both differ: on the
GPU path glimmer draws with Ebiten's text/v2, but it *measures* with the
go-text face (`canvas.CPUFace`, see `render.MeasureRichText`), so a wider
measurement re-lays-out every text-bearing scene and the GPU picture moves with
it. Checked: `go test -short ./canvas ./render` passes on both versions, and
`gpu/text.go` documents that the two engines are meant to match to the pixel.
They no longer do for Latin (110 vs 113): a glimmer goal, not an Ebiten bug.

### Cause 2: the built-in linear filter changed (all GPU scenes with scaled or rotated images)

Between v2.9.9 and v2.11.0-alpha the built-in linear/pixelated filter shaders
were regenerated: `p0 := srcPos - 1/2.0; p1 := srcPos + 1/2.0; rate :=
fract(p1)` became `inversedScale := vec2(abs(dfdx(srcPos.x)),
abs(dfdy(srcPos.y)))` with `p0 := srcPos - inversedScale/2.0; p1 :=
srcPos + inversedScale/2.0; rate := clamp(fract(p1)/inversedScale, 0, 1)`
(BASE's `imageSrc0UnsafeAt(srcPos)` single fetch also became a four-tap
mix). Upstream commit: `internal/colormshader: extract ColorM shader logic
from builtinshader` (`708b3d4c`, 2026-03-14) and its follow-ups `b1101bb9`
(revert) and `b78d867e`, which moved the filter code; the texel-unit change
`2b809fcc` (2026-06-28) and `3ba8e96a` (2026-08-22, floor at texel fetches)
share the same shader. A standalone probe (`DrawImage` of a 4×4 checker with
scale 1.5 and 2.5, each filter) hashes differently on BASE and TARGET for
every linear and every pixelated scaled case; the rotated-90° linear case is
the visible one. Upstream has since changed this shader twice more, on
purpose: `7846f326` (#4018, rotated pixelated) and `4dcb479b` (#4084, texel
rounding), both *after* TARGET, and MAIN's hashes differ from TARGET's for
rotated cases.
**Verdict: intended upstream change** (the shader is upstream's, and both
later commits are upstream fixes of this same shader, not glimmer's).

### Cause 3: the atlas and the source-region path changed (GPU only)

At ALPHA one scene differs only on the GPU side (`chart-flow-general-dense`,
143 px, a chart with animation, so its dump is not stable frame to frame) and
one only on the CPU side (`container-plain`); the other 601 common scenes
differ on both backends. On 77 of those 601 the counts differ between ALPHA and
TARGET without any scene changing side: in 74 ALPHA differs by more (up to
129 px) and in 3 by less (up to 13), and 524 are identical. At TARGET no scene
differs GPU-only; the 74 GPU-only scenes appear at MAIN, and they are Cause 6,
not this one. So this group is the small sub-pixel shift on ALPHA's GPU path,
absorbed at TARGET. Upstream commits in the BASE…TARGET range that
touch this: `c22ac2f9 internal/atlas: pack images up to the edges of a page`
and `26a90f88 internal/atlas: allow a regular image of the maximum size`
(2026-08-22), `ff3508ba internal/atlas: bug fix: a data race in Deallocate`,
and `3ba8e96a` (floor at texel fetches: content at the left/top edge of a
texture now fades instead of sampling a neighbour).
**Verdict: intended upstream change** for the atlas packing; the share of
each scene is not attributed pixel by pixel (the difference images show
changes spread over the drawing, not one border), so the cause is named as a
group and not proven per pixel.

### Cause 4: text advance in Ebiten's own text/v2 (GPU text scenes)

Ebiten's `Advance` went through `ShapeNoExtents` (`54103ad0`) and later a
bidi-aware, chunked `advanceAt` (`7875dbd5`, `66068847`, `95e2e816`,
`aa5fda04`, `435e16c4`). Measured with a probe that calls `text.Advance` on a
`GoTextFace{Source: bundled Geist, Size: 14}`: BASE 110.125 → TARGET 113.094
for `Hamburgefonstiv`; unchanged for CJK (67.25), emoji (8.406) and tab
(24.453). This is the same move as Cause 1 (glimmer's go-text face: 110 → 113):
Ebiten's text/v2 also shapes with go-text, so both engines' advances grew
together and neither attribution stands alone.
**Verdict: intended upstream change** (documented in the commit messages as
making advance match the shaped output).

### Cause 5: color emoji and SVG glyph support (TARGET only)

`0012728c text/v2: support color emoji glyphs`, `f56c2f93` (do not tint color
glyphs), `0ae736fc` (oksvg fork) are in the range. The dump's `emoji` metric
did not move, so this is not visible in the numbers; it is listed because it
is a text/v2 change glimmer's fallback emoji drawing could meet.
**Verdict: intended upstream change** (no difference measured).

### Cause 6: MAIN-only GPU scenes: post-TARGET bug fixes

74 GPU scenes start differing on MAIN. Upstream commits after TARGET that
touch drawing: `19df8ba0 vector: bug fix: StrokeCircle non-AA overfilled a
disk when the width is thick (#3678)` (2026-09-07), `59ac369a vector: bug fix:
AddStroke into a path ending in MoveTo` (2026-09-21), `7846f326` and
`4dcb479b` (filtering), `beaf4110 text/v2: round negative glyph origins down`
(2026-11-11), `259cc9b2 ebiten: draw the default final screen in one pass`
(2026-11-10).
**Verdict: intended upstream change** for the vector/filter fixes; none of
the 74 is a glimmer bug (the CPU counts did not change, and the scenes are
shape/icon scenes).
The StrokeCircle bug is real and reproducible on TARGET (see the draft
below): `vector.StrokeCircle(dst, 32, 32, r=10, width=15, non-AA)` fills the
centre, while the AA path draws a ring. It is fixed on MAIN.

### Cause 7: texture memory

`textureMemory.bytes` 786267136 (BASE) → 787792896 (TARGET, +1.46 MiB) →
716489728 (MAIN, −69.8 MiB). The TARGET increase tracks the wider text
(atlas entries grow); the MAIN drop is the atlas/glyph-cache work after
TARGET (`f32ffa21 text/v2: bug fix: unbounded growth of the glyph image
caches`, atlas packing). **Verdict: intended upstream change** (MAIN is
better; TARGET slightly worse).

## The pictures: which side is right

For each differing scene the report writes baseline | candidate | difference.
Both sides were compared with the CPU picture of the same scene (the CPU
backend draws the same tree with glimmer's own rasterizer, so it is the
reference for "what glimmer asked for"):

- Text-bearing scenes: the CPU picture differs too, and by a similar amount
  (e.g. `button-filled`: GPU 340, CPU 352; `tree-empty`: GPU 54, CPU 96). The
  difference is in the text, on both backends: the widget layout follows the
  measurement, so the picture is *right* on both versions and only the glyph
  positions differ. Not a bug on either side.
- `parity-halo` and `parity-tree` (the two parity scenes that draw text) differ
  on both backends, `parity-tree` 1120 (GPU) / 1128 (CPU) at TARGET.
- Diagram scenes: GPU and CPU counts are close (flowchart-links 83678 vs
  83581, sankey-energy 69111 vs 73277, sequence-wiki 60126 vs 60399,
  er-cardinalities 53512 vs 53675) and the difference image is spread over the
  drawing, not one edge: the GPU's filtering/atlas path, as in Cause 2/3.
- `parity-concave`, `parity-large-rounded` and `parity-primitives` differ by a
  few pixels on the GPU at MAIN (24, 24, 14) and not on the CPU: the filtering
  path again (Cause 2), not a shape change.

No scene was found where the GPU picture differs and the CPU picture is
identical with a difference confined to a border, which would have pointed at
the `3ba8e96a` edge-fade specifically.

## Behaviour the pictures do not show

Probes were written against every Ebiten API glimmer and garnish call
(`mainwindow/input.go`: `IsKeyPressed`, `KeyPressDuration`, `Wheel`,
`AppendInputChars`, `DroppedFiles`, `AppendTouchIDs`, `TouchPosition`,
`SetCursorShape`, `SetScreenClearedEveryFrame`, `SetWindowSize`,
`SetWindowTitle`, `SetWindowResizingMode`, `ReadDebugInfo`, `RunGame`).

| Area | BASE → TARGET result |
|---|---|
| Key names | `keys.go` is identical between v2.9.9 and TARGET (diff empty); no key glimmer maps changed. |
| Key repeat | `inpututil.KeyPressDuration` unchanged; upstream only documented combined modifier keys (`5a44a966`) and fixed a gamepad read across reports (`14fac071`). No change measured. |
| Text input | TARGET fixes IME edge cases (composition keys, stale input). `exp/textinput` is not called by glimmer; no API glimmer uses changed. |
| Dropped files | `DroppedFiles` unchanged at TARGET (a `AbsPather` was added on MAIN). |
| Cursor shapes | `cursor.go` unchanged at TARGET; only a mobile/console doc change. MAIN documents behaviour for Switch/PS5. |
| Wheel | `Wheel` is unchanged at TARGET; `ScrollDelta` and pinch/rotation are new APIs on MAIN, not replacements. glimmer keeps using `Wheel` (raw values). |
| Touch | `AppendTouchIDs`/`TouchPosition` unchanged at TARGET; `TouchPositionF` is new on MAIN. |
| Window size / device scale | TARGET has window-size bookkeeping fixes (`5d7e0148`, `5212b54e`, `11b908a5`); MAIN adds `a7b0b5eb` (repeated size requests) and `cd110bf1` (monitor clamp). No difference measurable headless. |
| `SetScreenClearedEveryFrame` | unchanged; glimmer turns it off in `mainwindow.Game.Run` and clears in `DrawRootIfChanged`. MAIN's `259cc9b2` changes the default final screen to one pass, which does not touch this path. |
| Graphics library selection | `EBITENGINE_GRAPHICS_LIBRARY=opengl` and unset both report `OpenGL` on BASE and TARGET (`ReadDebugInfo().GraphicsLibrary`); a bogus value behaves the same (no window, exit 0). Same on MAIN. |
| Frame time / allocations, showcase idle | BASE 33.0–41.9 µs/frame, 53 allocs, 12750 B; ALPHA 36.4 µs, 53 allocs, 12754 B; TARGET 34.6 µs, 53 allocs, 12754 B (100 frames each, `go test -bench`). |
| Frame time / allocations, showcase scrolling | BASE 1.33–1.43 ms/frame, 2882 allocs, 391.7 KB; ALPHA 1.47 ms, 2891 allocs, 392.2 KB; TARGET 1.41 ms, 2891 allocs, 392.2 KB. Within run-to-run noise (±5%); +9 allocs per frame is Ebiten's own input bookkeeping. |

The frame numbers are one-shot runs (100 frames each) of a temporary
benchmark in `cmd/showcase` that drove the same root the idle test builds;
the benchmark was removed after measuring.

## The js/wasm build

`CGO_ENABLED=0 GOOS=js GOARCH=wasm go build ./cmd/demo`:

| Version | Compiles | Size |
|---|---|---|
| BASE | yes | 69235349 B |
| ALPHA | yes | 71918222 B (+2.68 MB) |
| TARGET | yes | 71911438 B (+2.68 MB) |
| MAIN | yes | 51096218 B (−26.2%) |

`text/template` is in the dependency graph in every version, and in every
version it comes from Ebiten itself: `internal/builtinshader` (and at TARGET
also `internal/colormshader`) import it for their generated shader sources.
So the answer to "is text/template in its dependencies" is yes, and it is
Ebiten's, not glimmer's. MAIN alone drops it: `010fcd3d`/`eb712765 all:
generate built-in shader sources ahead of time (#4135)` generates the sources
("so that programs do not link text/template, which keeps the linker from
removing unused methods"). That is also most of MAIN's 21 MB smaller wasm.

## Drafts

Only one upstream bug is real and confirmed by a program, and it is already
fixed on MAIN. Upstream has no open issue to link: the fix's issue (#3677) is
closed by `19df8ba0`. So the draft is below, kept for the record; nothing is
posted.

### Title: vector: StrokeCircle with a thick non-AA stroke fills the centre of the ring

**What happens.** `vector.StrokeCircle(dst, x, y, r, width, clr, false)` with
`r <= width < 2r` fills the whole disk: the centre pixel is opaque. The
antialiased call draws a ring with an empty centre.

**What is expected.** The centre stays empty for `width < 2r`, as the AA path
draws it. The hole disappears only at `width >= 2r`.

**Versions.** Ebitengine v2.9.9 and v2.11.0-alpha (BASE and TARGET); fixed on
`main` by `19df8ba0` (2026-09-07, "Use the regular ring path whenever the hole
still exists", closes #3677). The same bug is in v2.10.7: the `2.10` branch
got the fix as `148c064f`.

**System.** Linux amd64 (WSL), X11, OpenGL backend, but the bug is in pure Go
(Ebiten's `vector` package) and reproduces without a GPU.

**Program** (standard library and Ebiten only):

```go
package main

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func main() {
	ebiten.SetWindowSize(1, 1)
	ebiten.RunGame(&game{})
}

type game struct {
	frames int
	done   bool
}

func (g *game) Update() error {
	g.frames++
	if g.frames > 60 {
		return ebiten.Termination
	}
	return nil
}

func (g *game) Layout(_, _ int) (int, int) { return 1, 1 }

func (g *game) Draw(*ebiten.Image) {
	if g.done || g.frames < 2 {
		return
	}
	g.done = true
	const w, h = 64, 64
	for _, aa := range []bool{true, false} {
		dst := ebiten.NewImage(w, h)
		vector.StrokeCircle(dst, w/2, h/2, 10, 15, color.RGBA{255, 0, 0, 255}, aa)
		r, _, _, a := dst.At(w/2, h/2).RGBA()
		fmt.Printf("aa=%v centre r=%d a=%d\n", aa, r>>8, a>>8)
	}
}
```

**Results.** On BASE and TARGET the program prints

```
aa=true centre r=0 a=0
aa=false centre r=255 a=255
```

and on MAIN

```
aa=true centre r=0 a=0
aa=false centre r=0 a=0
```

The same was measured with a hash-and-centre-count probe: non-AA centre
coverage 25/25 on BASE and TARGET, 9/25 on MAIN.

## What was not covered

- Windows (DirectX) and macOS (Metal): this run is WSL with X11 and OpenGL
  only, and the filtering/atlas differences are backend shaders. The exact
  commands for a run on Windows (PowerShell, from the glimmer checkout; no
  DISPLAY is needed, the window opens natively):
  ```
  $env:EBITENGINE_GRAPHICS_LIBRARY = "directx"
  go run ./cmd/ebiten-compare -out DIR `
    github.com/hajimehoshi/ebiten/v2@v2.9.9 `
    github.com/hajimehoshi/ebiten/v2@v2.11.0-alpha
  ```
  (in `cmd.exe`, `set EBITENGINE_GRAPHICS_LIBRARY=directx` and one line
  without the backticks), and the same with the Ebiten version replaced for
  MAIN. On macOS set `EBITENGINE_GRAPHICS_LIBRARY=metal` instead.
- WebGL (js/wasm window): the wasm build was checked for compiling, size and
  dependencies, not run in a browser.
- Real input devices: key repeat, wheel values, touch and IME were read in the
  upstream diffs and probed through the APIs, not on physical hardware.
- Frame time on a real window: the showcase numbers are headless `go test`
  benchmarks, not a running app's frame rate.
- Per-pixel attribution of the atlas/edge-fade group: the group is named, its
  members are not each proven.
- The 74 MAIN-only scenes were counted, not inspected one by one (three were
  inspected: analog-clock-dragging, avatar-different, badge-count-capped).

## Verdict

**Can glimmer and garnish move to the new Ebiten? Yes.** glimmer's Ebiten-facing
packages pass `go test -short` on TARGET and MAIN (`render`, `canvas`, `graphs`,
`mainwindow`, `gpu`, `dispatch`), the GPU/CPU parity assertions pass, and the
wasm build of `cmd/demo` compiles. Every cause is classed as an intended
upstream change, and no cause is an upstream bug, a glimmer bug or a garnish
bug: the one real upstream bug found (StrokeCircle, Cause 6) is already fixed
on MAIN, and the filter change (Cause 2) is upstream's intended shader change,
with `7846f326` and `4dcb479b` being upstream's later fixes of that same shader.

no glimmer fixes were needed

garnish was not built here (it is not in this plan's checkout), so its move is
judged only from the API surface it shares with glimmer: every Ebiten symbol
glimmer maps in `mainwindow/input.go` is unchanged at TARGET.

**What blocks it:** nothing for correctness, and no glimmer fixes were
needed: every difference the table lists is an intended upstream change, not a
glimmer bug. One open glimmer-side issue remains and is not a blocker for the
Ebiten move: glimmer's CPU measurement no longer matches Ebiten's text
advance (Cause 1/4: 110 vs 113 at 14 px — the dependency bump both engines
share), and `gpu/text.go` says the two engines must match to the pixel. It
should be re-aligned before goldens are re-recorded, since that is where most of the 602
differing scenes come from; otherwise every golden and screenshot will move
once, on purpose. Moving to MAIN rather than TARGET is preferable: it fixes the
upstream bugs, drops `text/template`, and cuts texture memory by 70 MiB and the
wasm by 26%.
