# Ebiten upgrade: BASE, ALPHA and TARGET

This page compares glimmer on three Ebiten builds, so that a move is a decision
with evidence. Every number on it comes from the runs and commands shown on it,
made on 2026-12-23 against the committed tree of this branch. The pictures
come from `cmd/ebiten-compare` and `cmd/gpu-parity -dump` (see
[Testing & conformance](testing-and-conformance.md#dumping-the-gpus-pictures--dump-and-ebiten-compare)).

## The three versions and the command

| Role | Module | Version | What it is |
|---|---|---|---|
| BASE | `github.com/ricochet2200/ebiten/v2` | `v2.0.0-20260710120053-5d4f53d7c199` | upstream v2.9.9 (`f65118d0`) plus one commit by the owner, `internal/builtinshader: build shader source without text/template`; garnish shipped BASE until 2026-12-24 and moved to TARGET in task 1169.10; glimmer is on BASE until it moves (see 'The move was made') |
| ALPHA | `github.com/hajimehoshi/ebiten/v2` | `v2.11.0-alpha` | upstream tag `13dafaed`, 2026-09-05 |
| TARGET | `github.com/ricochet2200/ebiten/v2` | `v2.0.0-20261223125316-4224c42db4ac` | upstream `main` of 2026-12-23 plus the owner's two commits of hajimehoshi/ebiten PR 4135; what garnish ships since 2026-12-24 |

Upstream `main` is mentioned only as the commit TARGET was built on
(`458408d0bdcd`, `internal/glfw: clarify X11 pointer representations and
ownership (#4141)`, 2026-12-22). It is not a compared version. glimmer's own
`go.mod` requires `github.com/hajimehoshi/ebiten/v2 v2.9.9`; that is compared
with BASE below, not as a fourth version.

The command (it opens a window, one at a time; `DISPLAY=:0` on WSL; the module
cache under `/home/rick/go/pkg/mod` was writable, so no copy was needed):

```
go run ./cmd/ebiten-compare -out DIR \
  github.com/ricochet2200/ebiten/v2@v2.0.0-20260710120053-5d4f53d7c199 \
  github.com/hajimehoshi/ebiten/v2@v2.11.0-alpha \
  github.com/ricochet2200/ebiten/v2@v2.0.0-20261223125316-4224c42db4ac
```

The tool replaces `github.com/hajimehoshi/ebiten/v2` (the path glimmer's
`go.mod` requires) with each version, in a temporary copy of `go.mod`. The
dump prints `ebiten v2.9.9` for all three, because a replaced module reports
the version `go.mod` requires; the real one is the `ebiten.replace` metric
below.

**The control.** The same command with BASE given twice:

```
go run ./cmd/ebiten-compare -out DIR <BASE> <BASE>
...
no scene differs (688 scenes, gpu and cpu)
metrics.json: identical
ebiten-compare: no difference across 2 version(s); report DIR/report.md
```

**glimmer's own go.mod against BASE.** The same command with BASE and
`github.com/hajimehoshi/ebiten/v2@v2.9.9`:

```
no scene differs (688 scenes, gpu and cpu)
metrics ebiten.replace: v2.0.0-20260710120053-5d4f53d7c199 -> v2.9.9
```

glimmer's own Ebiten (upstream 2.9.9) and BASE draw the same, scene for scene
and on both backends; the one-commit difference between them is the
`text/template` removal, which changes no pixel.

## The counts

688 scenes are dumped, on both backends. The tool reports each version against
the first only, so the BASE columns are from the three-version run; a scene
counts as differing when one of its backends differs from BASE.

| Version against BASE | GPU scenes | CPU scenes | Total scenes differing | GPU only | CPU only |
|---|---|---|---|---|---|
| ALPHA | 601 | 602 | 602 | 0 | 1 (`container-plain`) |
| TARGET | 675 | 602 | 676 | 74 | 1 (`container-plain`) |

The tool does not report ALPHA against TARGET, so that comes from a separate
run, `go run ./cmd/ebiten-compare -out DIR <ALPHA> <TARGET>`: 658 GPU scenes
differ (largest 3482 px, worst channel delta 74), no CPU scene differs, and the
metrics differ in `textureMemory.bytes` only (787792896 → 716489728). Of the
658, 74 are the GPU-only scenes above and 584 are among the 601 that differ on
both backends against BASE.

Metrics against BASE (`metrics.json`): ALPHA and TARGET report the same 28
advance fields, every one larger: `textStyles[Body].advance.latin` 94 → 97,
`[Display Large].latin` 416 → 429, `[Caption].accent` 58 → 59,
`[Overline].latin` 89 → 91; the CJK, emoji and tab advances, the line heights
and the ascents did not move. `textureMemory.bytes` is 786267136 at BASE,
787792896 at ALPHA (+1.46 MiB) and 716489728 at TARGET (−66.5 MiB).

Of the 601 scenes that differ on both backends, the GPU and CPU pixel counts
are close (median ratio 0.99); no ALPHA scene differs on the GPU by more than
1.5 × its CPU count plus 50 px. The CPU pixel counts are the same at ALPHA and
at TARGET in all 602 scenes. The CPU backend draws with glimmer's own
rasterizer and go-text, never with Ebiten's drawing, so that group is text.

## What differs, by cause

Each cause has the upstream commits that bring it, found by listing every commit
between the two tags (`GET /repos/hajimehoshi/ebiten/compare/f65118d0bf2d...13dafaed36a4`,
898 commits, and `13dafaed36a4...458408d0bdcd`, 754 commits) and reading the
subjects, then confirmed by a probe where one is named. Where no probe isolates
a commit it says so: the commits are candidates, not bisected.

### Cause 1: go-text/typesetting v0.3.0 → v0.3.5 (text advances; 601 scenes on both backends, `container-plain` on the CPU)

`go list -m all` in the BASE copy says `github.com/go-text/typesetting v0.3.0`;
in the ALPHA and TARGET copies, `v0.3.5`. glimmer shapes and measures with
go-text on the CPU and Ebiten's text/v2 draws with it on the GPU, so every
text-bearing scene moves on both. The advance of `Hamburgefonstiv` at the Body
size is 94 px at v0.3.0 and 97 px at v0.3.5 (the metrics above). Upstream
commits: the bumps `afd74c61` (v0.3.2), `5129818c` (v0.3.3), `7398e080`
(v0.3.4), `a8b362d3`, `4f474b00` and `a0974baf` (v0.3.5, 2026-09-04); which
bump moved the advances was not bisected. `container-plain` differs on the CPU
only: the word "Plain" changes by one glyph position there and rounds to the
same pixels on the GPU.
**Verdict: intended upstream change** (a dependency bump through Ebiten's
`go.mod`). Its consequences in glimmer are the tests and the one layout bug in
"What changed in glimmer" below.

### Cause 2: scaled images with the linear filter (BASE → ALPHA, and again at TARGET)

The probe below draws a 4×4 checker at scale 1.5 and 2.5 with `FilterLinear`:
the hashes differ between BASE and ALPHA at both scales, and between ALPHA and
TARGET at 2.5 (not at 1.5). No glimmer scene shows it on its own: at ALPHA no
scene's GPU difference exceeds its CPU difference, so the effect is under the
text effect. Candidates in BASE…ALPHA: `708b3d4c`/`b78d867e` (ColorM shader
extracted from builtinshader), `2b809fcc` and `13edcd21` (texel unit → pixel
unit), `3ba8e96a` (floor positions at texel fetches), `c22ac2f9`/`26a90f88`
(atlas packing); in ALPHA…TARGET: `4dcb479b` (texel rounding in linear and
pixelated filtering, #4084) and `7846f326` (rotated pixelated, #4018). Not
bisected.
**Verdict: intended upstream change.**

### Cause 3: anti-aliased vector edges (ALPHA → TARGET; 658 GPU scenes, 74 of them GPU-only)

The probe's anti-aliased fill and strokes (`FillPath`, `StrokePath` with a
round join and cap, miter join) have the same hash at BASE and ALPHA and a new
one at TARGET, with the same number of lit pixels: the coverage values at the
edges moved, the footprint did not. The 74 scenes that differ on the GPU only
are the shape scenes (avatars, badges, FABs, colour wheel, analog clock, number
inputs, skeletons, spacers; 1 to 1231 px, worst delta 60). Candidates in
ALPHA…TARGET: `5fab09c3` and `82257451` (snap stencil vertices to the 1/16
pixel grid, 2026-10-05), `cfdbf6dd` (render a round line join as an arc),
`40e2e341` (account for rounded antialiasing widths), `ec4fb6e7` (keep small
circles non-degenerate). Not bisected.
**Verdict: intended upstream change.**

### Cause 4: `vector.StrokeCircle` with a thick non-AA stroke (BASE and ALPHA only)

Fixed between ALPHA and TARGET by `19df8ba0` (#3678, 2026-09-06). See the draft:
BASE and ALPHA are affected, TARGET is not. glimmer does not call
`StrokeCircle`.
**Verdict: upstream bug, fixed in TARGET** (not a TARGET bug).

### Cause 5: texture memory

`textureMemory.bytes` 786267136 (BASE), 787792896 (ALPHA), 716489728 (TARGET).
The ALPHA rise tracks the wider text; the TARGET fall is not attributed to one
commit (candidates in ALPHA…TARGET: `1c757806` release unused vector atlas
images when shrinking, `a7b272f3` and `a27f35bf` resource-cache aging by ticks,
`82d0f3d2` budget SVG glyph images by bytes; not bisected).
**Verdict: intended upstream change** (TARGET uses less).

No scene was found whose difference is a glimmer bug in what it draws; the one
layout bug the new text exposed is in "What changed in glimmer". What
garnish shows on TARGET is under "garnish on TARGET".

The probe (`DISPLAY=:0`, one module per version with the replace above; the
`strokecircle` program of the draft was run the same way). It imports only the
standard library and Ebiten:

```go
package main

import (
	"fmt"
	"hash/fnv"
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

// digest prints the FNV-1a hash of dst's pixels and how many are not transparent.
func digest(name string, dst *ebiten.Image) {
	b := dst.Bounds()
	pix := make([]byte, 4*b.Dx()*b.Dy())
	dst.ReadPixels(pix)
	h := fnv.New32a()
	h.Write(pix)
	lit := 0
	for i := 3; i < len(pix); i += 4 {
		if pix[i] != 0 {
			lit++
		}
	}
	fmt.Printf("%-22s hash=%08x lit=%d\n", name, h.Sum32(), lit)
}

func (g *game) Draw(*ebiten.Image) {
	if g.done || g.frames < 2 {
		return
	}
	g.done = true
	red := color.RGBA{255, 0, 0, 255}
	opts := func() *vector.DrawPathOptions { return &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(red)} }

	dst := ebiten.NewImage(64, 64)
	var p vector.Path
	p.MoveTo(52, 32)
	p.Arc(32, 32, 20, 0, 2*3.14159265, vector.Clockwise)
	p.Close()
	vector.FillPath(dst, &p, nil, opts())
	digest("fill circle r=20 aa", dst)

	dst = ebiten.NewImage(64, 64)
	p = vector.Path{}
	p.MoveTo(8, 8)
	p.LineTo(40, 20)
	p.LineTo(12, 40)
	p.LineTo(56, 56)
	vector.StrokePath(dst, &p, &vector.StrokeOptions{Width: 2, LineJoin: vector.LineJoinRound, LineCap: vector.LineCapRound}, opts())
	digest("stroke w=2 round join", dst)

	dst = ebiten.NewImage(64, 64)
	vector.StrokePath(dst, &p, &vector.StrokeOptions{Width: 7, LineJoin: vector.LineJoinRound, LineCap: vector.LineCapRound}, opts())
	digest("stroke w=7 round join", dst)

	dst = ebiten.NewImage(64, 64)
	vector.StrokePath(dst, &p, &vector.StrokeOptions{Width: 7, LineJoin: vector.LineJoinMiter, LineCap: vector.LineCapButt}, opts())
	digest("stroke w=7 miter join", dst)

	src := ebiten.NewImage(4, 4)
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			if (x+y)%2 == 0 {
				src.Set(x, y, color.White)
			}
		}
	}
	for _, scale := range []float64{1.5, 2.5} {
		dst = ebiten.NewImage(16, 16)
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Scale(scale, scale)
		dst.DrawImage(src, op)
		digest(fmt.Sprintf("image x%.1f linear", scale), dst)
	}
}

func colorScale(c color.RGBA) ebiten.ColorScale {
	var cs ebiten.ColorScale
	cs.ScaleWithColor(c)
	return cs
}
```

BASE:

```
fill circle r=20 aa    hash=86f094fd lit=1302
stroke w=2 round join  hash=64952831 lit=330
stroke w=7 round join  hash=1ae2a569 lit=949
stroke w=7 miter join  hash=82c7ace3 lit=883
image x1.5 linear      hash=e14fc655 lit=34
image x2.5 linear      hash=315ba771 lit=98
```

ALPHA:

```
fill circle r=20 aa    hash=86f094fd lit=1302
stroke w=2 round join  hash=64952831 lit=330
stroke w=7 round join  hash=1ae2a569 lit=949
stroke w=7 miter join  hash=82c7ace3 lit=883
image x1.5 linear      hash=f1cd47f5 lit=34
image x2.5 linear      hash=e97b3f19 lit=98
```

TARGET:

```
fill circle r=20 aa    hash=01ffd83d lit=1302
stroke w=2 round join  hash=a0b9e9b9 lit=330
stroke w=7 round join  hash=dc264ca1 lit=949
stroke w=7 miter join  hash=64db055b lit=883
image x1.5 linear      hash=f1cd47f5 lit=34
image x2.5 linear      hash=b4c316cd lit=98
```

## Settled against the fork's source and builds

### (a) Which commits are PR 4135's

```
curl -s https://api.github.com/repos/hajimehoshi/ebiten/pulls/4135/commits
7c44fbf9d0a2 all: generate built-in shader sources ahead of time                      (Rick Smith, 2026-12-16)
4224c42db4ac internal/builtinshader, internal/colormshader, vector: make shader generators independent of their packages (Rick Smith, 2026-12-16)

curl -s https://api.github.com/repos/hajimehoshi/ebiten/pulls/4135
state closed, merged true, base 458408d0bdcd, head 4224c42db4ac, 9 files
```

TARGET is the PR's head. Everything else between v2.9.9 and TARGET is
upstream's: the 898 commits to ALPHA, the 754 from ALPHA to `458408d0bdcd`, and
the PR's two on top. The extracted TARGET module compared with upstream at the
commit it was based on:

```
curl -sL https://codeload.github.com/hajimehoshi/ebiten/tar.gz/458408d0bdcd... | tar -xz -C up458
diff -rq up458/ebiten-458408d0bdcd... $GOMODCACHE/github.com/ricochet2200/ebiten/v2@v2.0.0-20261223125316-4224c42db4ac
Files .../internal/builtinshader/defs.go ... differ
Files .../internal/builtinshader/gen.go ... differ
Files .../internal/builtinshader/shader.go ... differ
Files .../internal/colormshader/defs.go ... differ
Files .../internal/colormshader/gen.go ... differ
Files .../internal/colormshader/shader.go ... differ
Files .../vector/internal/vectorpaintshader/defs.go ... differ
Files .../vector/internal/vectorpaintshader/gen.go ... differ
Files .../vector/internal/vectorpaintshader/shader.go ... differ
Only in .../internal/shadercollector/testdata: localmodule
```

Nine files, the same nine the PR lists (`internal/builtinshader`,
`internal/colormshader`, `vector/internal/vectorpaintshader`: `defs.go`,
`gen.go`, `shader.go` each); `localmodule` is a nested module that the module
zip leaves out. The PR generates the built-in shader sources ahead of time
instead of rendering them with `text/template`. The probe above, built against
the upstream tree at `458408d0bdcd` (a local `replace` of the extracted
directory), prints the same hashes as TARGET (fill `01ffd83d`, strokes
`a0b9e9b9`, `dc264ca1`, `64db055b`, images `f1cd47f5`, `b4c316cd`) and
`aa=false centre r=0 a=0`, so the PR changes none of the probe's pixels. It was
not run over all 688 scenes: Causes 2 and 3 are upstream's, with the PR's share
shown to be zero only for the probe.

### (b) Is text/template in the js/wasm build

```
cd <copy of this tree with the replace>
GOOS=js GOARCH=wasm go list -deps ./cmd/demo | grep -cx text/template
GOOS=js GOARCH=wasm go list -deps ./cmd/demo | grep -cx encoding/xml
GOOS=js GOARCH=wasm go list -deps -f '{{.ImportPath}} {{join .Imports " "}}' ./cmd/demo   # importers
```

| | packages in the build | `text/template` | `encoding/xml` |
|---|---|---|---|
| BASE | 275 | no | no |
| ALPHA | 300 | **yes**, from `ebiten/internal/builtinshader` and `ebiten/internal/colormshader` | yes, from `go-text/typesetting/font`, `ebiten/text/v2/internal/oksvg` and `ebiten/text/v2` |
| TARGET | 305 | no | yes, from `go-text/typesetting/font` and `ebiten/text/v2/internal/opentypesvg` |

The Epic's objective is right about ALPHA: it pulls in `text/template`. BASE
has no `text/template` (its one extra commit removed it) and TARGET has none
(PR 4135 does the same upstream). `encoding/xml` arrives with go-text v0.3.5 at
ALPHA and TARGET; see the leaf test below.

### (c) Size of the wasm build

`CGO_ENABLED=0 GOOS=js GOARCH=wasm go build -o X.wasm ./cmd/demo`, on the
committed tree in a copy with each version:

| Version | Bytes | Against BASE |
|---|---|---|
| BASE | 47984163 | |
| ALPHA | 71989339 | +24005176 (+50.0%) |
| TARGET | 51172312 | +3188149 (+6.6%) |

TARGET is 28.9% smaller than ALPHA. ALPHA links 25 more packages than BASE,
`text/template` among them; this page did not isolate how much of the 24 MB that
package accounts for, only that TARGET, which drops it, is 20.8 MB smaller.

### (d) Does glimmer's CPU text measurement agree with Ebiten's text/v2

Yes, on all three versions, and they moved together. `gpu/advance_parity_test.go`
(`TestEbitenAdvanceMatchesCPU`, new) compares `canvas.CPUFace` with Ebiten's
text/v2 face (`gpu.NewEbitenFace`) for Latin, an accent, CJK, an emoji, the
kanban badge text and a long line, in three families, six sizes, three weights
and both slants: the advance and every caret offset are equal. It passes on
glimmer's own go.mod, on BASE, ALPHA and TARGET. The metrics' 94 → 97 is the
CPU face's measurement; the GPU face gives the same.

## Drafts

One upstream bug was found, and TARGET does not have it.

### Title: vector: StrokeCircle with a thick non-AA stroke fills the centre of the ring

**What happens.** `vector.StrokeCircle(dst, x, y, r, width, clr, false)` with
`r <= width < 2r` fills the whole disk: the centre pixel is opaque. The
antialiased call draws a ring with an empty centre.

**What is expected.** The centre stays empty for `width < 2r`, as the AA path
draws it.

**Versions.** v2.9.9 (BASE, the version garnish shipped until 2026-12-24) and v2.11.0-alpha are
affected. TARGET (upstream `main` of 2026-12-23) is not: fixed by `19df8ba0`
(#3678). This is therefore **not a TARGET bug and is not to be reported
upstream**; the draft is kept as a note that users of v2.11.0-alpha and of
BASE are affected.

**System.** Linux amd64 (WSL2), X11 `DISPLAY=:0`, OpenGL via EGL; the bug is in
Ebiten's `vector` package.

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

**Output**, from running exactly this file (Ebiten's `XGB` and `libEGL warning`
lines on stderr are left out; the program prints only the `aa=` lines):

BASE
```
aa=true centre r=0 a=0
aa=false centre r=255 a=255
```
ALPHA
```
aa=true centre r=0 a=0
aa=false centre r=255 a=255
```
TARGET
```
aa=true centre r=0 a=0
aa=false centre r=0 a=0
```

glimmer has no workaround for it (it never calls `StrokeCircle`), so no code
comment names this draft.

## What changed in glimmer

Run on TARGET before any change, the gate failed in `charts`, `cmd/widget-shots/diagramshots`,
`diagram/view`, `editors`, `inputs` and `themes`. Every failure is below.

| Finding | Verdict | What was done |
|---|---|---|
| `TestKanbanTileLabelsGiveWayAtLaneMinimum`: `badge width 96 < natural 97` | **glimmer bug** | `inputs/kanban_row.go` `dropEmptySpacer`: a spacer already at width 0 still held a gap on each side, so a row one pixel too narrow took the pixel from the badge. The spacer's gap now goes before any chip or badge gives width. The fixture `ORB-142  High` and the badge natural-width assertion are as on the Epic branch. New test `TestKanbanRowEmptySpacerGivesItsGapBeforeTheBadge` (inputs/kanban_row_spacer_test.go) fails without the fix (`badge width = 94, want its natural 97`) and passes with it, on any version. The original test passes on TARGET and BASE. The fix moves a board only when its row overflows with a zero-width spacer; no BASE golden or test moved. |
| `go vet` on go 1.26.0: `diagram/view/c4_test.go:173` `%q` with a `[]RawStatement` | **glimmer bug** (test) | `%v`. It hid the whole `diagram/view` package behind a build failure in the TARGET copy. |
| `TestStrikethroughTextColour`: 12 non-magenta ink pixels | **glimmer bug** (test) | The classifier read the premultiplied pixel `(200,0,200,200)`, a pure magenta at alpha 200, as not magenta (`R > 200`). It now reads the channels back at full alpha, for both versions; the assertion is the same. |
| `TestArchitectureShots_DrawWhatTheyShow`: architecture-groups canvas 654 × 544, figure 640 × 528 | **glimmer bug** (shot) | The figure is 638 wide at v0.3.0 and 640 at v0.3.5, so the canvas, which is the figure and a 16 px inset, is one exact width per release: 654 and 656 (`internal/typesetting`). |
| `TestScale_FollowsTheUIScale/state_x3` | **glimmer limitation**, stays | At v0.3.5 the self-loop of `Working` leaves the top-left corner at scales 1 and 2 and the bottom-right at scale 3: the left corner is not clear there by a pixel of the boxes' rounding and the router takes the next one (traced with the candidate list in `loopRound`; the loop was not changed). Two equally good routes; the test's tolerance (7 px) cannot span them. The v0.3.5 source names one transition `stop change`, which moves the boxes so every scale takes one corner; v0.3.0 keeps the original source. This is a per-release input, said here; the assertions are untouched. Fixing it would mean ranking equal corners by a scale-free rule, which moves routes in every diagram with a self-loop. |
| `TestPrintTableSparseColumn`: sparse column 151, want ≥ 162 | rule behaves as documented | `printColumnMinCost` lets a column drop below its 12-em floor when holding it makes the table over 2% taller; at v0.3.5 the text is wider and it does. v0.3.0 keeps the floor assertion; v0.3.5 pins the exact widths `[849 151]`. |
| Pinned widths, offsets, hashes: `TestEditorDocumentTextUnaffected`, `TestDocumentSizesUnchangedAtDefault` (rune offsets), `TestSelectionCoversWholeLinePitch` (wraps to 2 lines in 350 px at v0.3.0, 360 px at v0.3.5), `TestChipAndGroupedButtonsUnchanged` (46 → 47 px), `TestGanttWholeDayChartsKeepTheirGeometry` (header digest), `TestFieldRadiusRetired` (tooltip digests), `TestTruncateSmall` (`changes…` / `change…`) | intended upstream change (Cause 1) | One exact value per release, chosen by `internal/typesetting.Pick`; no tolerance changed. |
| `TestDrawOverlay_Goldens/*_tree` | intended upstream change (Cause 1) | `inputs/testdata/drawoverlay_*_tree.png` (the BASE goldens) are untouched; `drawoverlay_*_tree_ts035.png` are new. Reason: the tree holds text, and v0.3.5 sets it at other advances; I looked at the new picture beside the old one (same layout, same marks, the labels a little wider), so it is right. |
| `themes/leaf_deps_test.go`: `encoding/xml` reaches `core`, `themes`, `inputs`, `editors` | intended upstream change | `encoding/xml` stays in `leafBanned`. The ban now reads importers: `encoding/xml` may be imported only by packages under `github.com/go-text/typesetting/` or `github.com/hajimehoshi/ebiten/v2/` (the one path through Ebiten, named in the test's comment: go-text v0.3.5's font package, and Ebiten's text/v2 SVG readers), and any other importer fails as before. New `TestGlimmerBasePackagesDoNotImportXML` checks that no glimmer package in those graphs imports it, and that `icons/svg`, which does, is seen. |

One probe serves all the pinned values: `internal/typesetting` reads the
release from the advance of `Hamburgefonstiv` at 12 px (94 → `v0.3.0`, 97 →
`v0.3.5`); a test binary has no module list, so the version cannot come from
the build information. `Pick` panics for any other value. It is documented in
[Testing & conformance](testing-and-conformance.md). The values were checked on
glimmer's own go.mod (v0.3.0), on TARGET (v0.3.5), and on an ALPHA copy for the
changed packages (v0.3.5; `inputs editors charts diagram/... diagramshots
themes gpu internal/...` all `ok`).

No upstream workaround was added, so no code comment names a draft.

## The gate, on both versions

### (1) glimmer's own go.mod (upstream Ebiten 2.9.9, go-text v0.3.0)

```
go build ./... && go vet ./... && go test -short ./...
```

```
BUILD-OK
VET-OK
...
ok  	github.com/ricochet2200/glimmer/tests	26.996s
ok  	github.com/ricochet2200/glimmer/tests/orderlines	3.047s
ok  	github.com/ricochet2200/glimmer/testutil	0.853s
ok  	github.com/ricochet2200/glimmer/theme	0.180s
ok  	github.com/ricochet2200/glimmer/themes	1.823s
ok  	github.com/ricochet2200/glimmer/timefmt	0.006s
ok  	github.com/ricochet2200/glimmer/uml	0.142s
ok  	github.com/ricochet2200/glimmer/undo	0.008s
```

(`BUILD-OK` and `VET-OK` are echoed between the three commands; the `...` is
the 85 `ok` lines between.)

`ok` for 93 packages, no `FAIL`. Then:

```
go run ./cmd/gpu-parity
```

```
primitives: worst per-pixel Δ=97, pixels beyond tol(32)=28
concave: worst per-pixel Δ=150, pixels beyond tol(32)=168
texture budget: measured 78.2 MiB, budget 191.0 MiB
large rounded: worst per-pixel Δ=63, pixels beyond tol(32)=15
dashed polyline: worst per-pixel Δ=57, pixels beyond tol(48)=30
halo: worst per-pixel Δ=181, pixels beyond tol(48)=34
clipped image: worst per-pixel Δ=55, pixels beyond tol(32)=10
ok  gpu-parity: frame ring exact on both backends; primitives, concave fill/clip, dashed strokes, the text halo and the clipped image within AA tolerance
exit=0
```

### (2) a copy of the committed tree with Ebiten replaced by TARGET

The copy is `rsync -a --exclude .git` of the committed tree; only `go.mod` and
`go.sum` differ from it: `go mod edit -go=1.26.0 -toolchain=none
-replace=github.com/hajimehoshi/ebiten/v2=github.com/ricochet2200/ebiten/v2@v2.0.0-20261223125316-4224c42db4ac`,
then `GOFLAGS=-mod=mod go list ./...`, which writes the requirements Ebiten's
`go.mod` brings (go-text v0.3.5, x/image v0.47.0, purego v0.11.3, ...) into
`go.mod` and their sums into `go.sum`. (`../ariadne`, which `go.mod` replaces,
sits beside the copy.) The test cache is not trusted across trees (it served a
stale `themes` result once), so the tests ran with `-count=1`.

```
go build ./... && go vet ./... && go test -short -count=1 ./...
```

```
BUILD-OK
VET-OK
...
ok  	github.com/ricochet2200/glimmer/tests/orderlines	2.867s
ok  	github.com/ricochet2200/glimmer/testutil	0.863s
ok  	github.com/ricochet2200/glimmer/theme	0.164s
ok  	github.com/ricochet2200/glimmer/themes	1.656s
ok  	github.com/ricochet2200/glimmer/timefmt	0.013s
ok  	github.com/ricochet2200/glimmer/uml	0.133s
ok  	github.com/ricochet2200/glimmer/undo	0.010s
exit=0
```

(Same echoes; the `...` is the other 86 `ok` lines, and `exit=0` is the shell's status.)

`ok` for 93 packages, no `FAIL`. And:

```
go run ./cmd/gpu-parity
```

```
primitives: worst per-pixel Δ=137, pixels beyond tol(32)=29
concave: worst per-pixel Δ=150, pixels beyond tol(32)=172
texture budget: measured 78.2 MiB, budget 191.0 MiB
large rounded: worst per-pixel Δ=63, pixels beyond tol(32)=16
dashed polyline: worst per-pixel Δ=77, pixels beyond tol(48)=40
halo: worst per-pixel Δ=133, pixels beyond tol(48)=14
clipped image: worst per-pixel Δ=55, pixels beyond tol(32)=11
ok  gpu-parity: frame ring exact on both backends; primitives, concave fill/clip, dashed strokes, the text halo and the clipped image within AA tolerance
exit=0
```

Both pass. Before this branch's changes, the same gate on TARGET failed in
`charts`, `diagramshots`, `diagram/view`, `editors`, `inputs` and `themes`.

### (3) the tests `-short` leaves out, on TARGET

(1) and (2) are the `-short` gate. On 2026-12-24 the whole suite
(`go test ./...`) ran on both, on this branch merged with main. On glimmer's
own go.mod it passes: `ok` for 93 packages. On TARGET 91 pass, and three tests
in two packages fail. They wait for the move itself, because `go.mod` decides
which release they run on:

- `TestCommittedShotsAreCurrent` and `TestCommittedDarkShotsAreCurrent`
  (`cmd/widget-shots`): 659 of the committed pictures in `docs/shots` differ in
  each theme. The cause is Cause 1: the CPU backend draws them, and it differs
  only in text. The light pictures that changed most were looked at beside the
  old ones: same layout, text a little wider, a line that wraps one word earlier,
  an ellipsis one letter earlier; nothing broken. The move regenerates them with
  `go run ./cmd/widget-shots`, and again with `-dark`.
- `TestLabel_NaturalSizeFitsWhatItPaints` (`inputs`), the three
  `long/*/attr-ellipsis` cases: "natural width 250 clips the content: 251px of
  ink". An advance is rounded to the nearest pixel, so the antialiased edge of a
  last letter can fall just outside the natural width. Here that column is
  239 of 255 on a white ground, a 6% grey nobody sees, and the test counts a
  pixel as ink up to 240. BASE has such columns too ("label" at the same size
  leaves one at 249), lighter than the test's limit. **Verdict: glimmer
  limitation, stays until the move**, which decides between rounding a label's
  natural width up (it moves layouts on every release) and a test that measures
  how much ink is lost. Do not raise the limit without that decision.

## garnish on TARGET

garnish's main of 2026-12-24 was built on TARGET beside this branch, in a
scratch copy with the same `go mod edit` as (2). `go build` and `go vet` pass
with no code change. `go test -short ./...` passes in 125 packages, the
conformance suite among them, and fails in two:

- `cards` `TestPageDesignView_Goldens` and `pages` `TestDesignsPage_Goldens`:
  pictures with text, to be compared and re-recorded (Cause 1).
- `pages` `TestRegisteredPagesPassLivePageChecks`, two **garnish bugs**, boxes
  with no room for text a pixel wider: in `theme_page.glimmer.go` the label
  `role-name` needs 70 px for "Placeholder" and has 69; in
  `tickets.glimmer.go` at 1000 × 700 a cell of `Tree1` (x 453, 80 wide) leaves
  the tree (x 16, 514 wide).

Ebiten's `go.mod` also raises libraries there: `golang.org/x/tools` to v0.52.0,
`x/net` to v0.61.0, `x/sys` to v0.49.0, `x/image` to v0.47.0 and `x/text` to
v0.43.0. The tests garnish skips under `-short`, and its wasm build, were not
run.

## What was not covered

- codega, mci and omni were not built or tested on TARGET; garnish only with
  `-short`.
- Only glimmer's code paths were probed: not Ebiten's mobile, Windows or macOS
  backends, not the Metal and DirectX shader paths, which the PR's generated
  shaders also reach. The dumps are OpenGL on Linux through EGL/Mesa.
- The commits in Causes 2 and 3 are candidates found by listing and by probes,
  not bisected, and the PR's pixel share was shown to be zero for the probe's
  six images, not for the 688 scenes.
- The input and window behaviour glimmer relies on (keys, IME, touch, wheel,
  cursor, window size) was not re-probed; only pictures and measurements were
  compared. Frame time and allocations were not measured.
- The js/wasm build was compiled and sized, not run in a browser.
- ALPHA ran the changed packages only, not the whole gate.

## Verdict

**glimmer can move to TARGET: yes.** On the committed tree, the gate
(`go build`, `go vet`, `go test -short ./...` over 93 packages) and
`go run ./cmd/gpu-parity` pass on glimmer's own go.mod and on TARGET, and the
kanban layout bug TARGET exposed is fixed. Nothing blocks glimmer: no TARGET
bug was found, the one upstream bug is fixed in TARGET, and the pictures that
differ are text widths (Cause 1) and anti-aliasing coverage (Cause 3).

The move itself regenerates `docs/shots` and settles one label test; see (3) under
"The gate, on both versions".

**garnish can move to TARGET: yes, with the work under "garnish on TARGET"**: two
pages to widen and two sets of pictures to compare and re-record. Nothing found
there is an upstream bug. The js/wasm build of glimmer's demo grows 6.6% against
BASE (not the +50% of ALPHA), and `encoding/xml` is in every build that links
Ebiten's text/v2.

## The move was made

On 2026-12-24 glimmer moved to BASE: `go.mod` now sets `go 1.26.0` and replaces
`github.com/hajimehoshi/ebiten/v2` with
`github.com/ricochet2200/ebiten/v2 v2.0.0-20260710120053-5d4f53d7c199`. The
fork's `go.mod` is dependency-identical to upstream 2.9.9 (go-text stays
v0.3.0), and the gate passed on the move: `go build ./... && go vet ./... &&
go test -short ./...` (93 packages) and `go run ./cmd/gpu-parity`, with the
parity numbers identical to the BASE run in (1). No golden image was
re-recorded: BASE and upstream 2.9.9 draw the same scene for scene on both
backends, so there is no new picture to justify.

This is a step on the way, not the destination. Garnish ships TARGET
(`v2.0.0-20261223125316-4224c42db4ac`), and glimmer is not yet tested on it:
the Epic's goal of the same version as garnish is not met yet.

The move to TARGET waits on its consumers. Tidying glimmer on TARGET raises
glimmer's own `require` lines to TARGET's `go.mod`: `golang.org/x/text`
v0.43.0, `golang.org/x/sync` v0.24.0, `golang.org/x/sys` v0.49.0,
`golang.org/x/image` v0.47.0, `golang.org/x/tools` v0.52.0,
`golang.org/x/mod` v0.42.0, `go-text/typesetting` v0.3.5 and
`github.com/ebitengine/purego` v0.11.3. The consumers omni and the omni
plugins that replace `../../../glimmer` don't list those versions yet: for
example, `omni/go.mod` has `golang.org/x/text` v0.37.0 and
`golang.org/x/sync` v0.20.0, and `wiki`'s `go.mod` has
`golang.org/x/image` v0.31.0, `golang.org/x/tools` v0.44.0 and
`go-text/typesetting` v0.3.0. Those consumers build against glimmer with a
read-only `go.sum`, so a glimmer move to TARGET would fail that gate until
omni has raised its requirements. A follow-up Epic does both: first omni
takes the new versions, then glimmer moves. That move has to settle, from
section (3) of 'The gate, on both versions': regenerate `docs/shots` in
light and dark, settle the three `TestLabel_NaturalSizeFitsWhatItPaints`
`long/*/attr-ellipsis` cases, and rewrite this section.

Glimmer's next move is to TARGET, the version garnish ships — not to 2.11.0.
At that move, go-text v0.3.5 and the PR 4135 changes become current rather
than future work: go-text v0.3.5's advances change text widths everywhere
(Cause 1) and need `internal/typesetting` values and `_ts035` goldens, and
the PR 4135 changes (TARGET) need the gate on a copy first. The move is a
replace edit and a `go.sum` settle, then `go build ./... && go vet ./... &&
go test -short ./...` plus `go run ./cmd/gpu-parity`; the non-`-short` suite,
which decides `docs/shots` and the label natural-width cases, runs before any
picture is re-recorded, and every re-recorded picture is looked at beside the
old one and justified here.

**When upstream releases 2.11.0**, glimmer and garnish move to it together,
and the replace lines can go once PR 4135 is released. Do not bump the
require by hand. Compare it against BASE with `cmd/ebiten-compare` (the
three-version command at the top of this page), and move only when the
differences are understood and the gate passes.
