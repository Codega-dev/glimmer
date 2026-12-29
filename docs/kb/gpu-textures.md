# GPU textures

A glimmer render target is an **unmanaged** ebiten image, and `gpu/texture.go`
is the only file that creates an ebiten image.

## Managed vs unmanaged

`ebiten.NewImage` makes a **managed** image: ebiten places it on a shared
destination page once it is drawn into. A page starts at 16 x 16 and doubles
one side each time an allocation does not fit, up to the driver's limit
(16384 on DirectX 11, so one page can reach 1 GB), and a page never shrinks —
it is freed only when its last image is. On the first frame glimmer's layers
and ebiten `vector`'s growing stencil buffer land on the same page; the
stencil buffer is reallocated larger as bigger paths arrive, each reallocation
leaves a hole the next size does not fit, and the page doubles away. On
2026-11-27 a garnish window held a 16384 x 8192 page (512 MB) for a single
52 MB stencil-buffer image.

`ebiten.NewImageWithOptions` with `NewImageOptions{Unmanaged: true}` makes an
**unmanaged** image: it gets a texture of its own size (rounded up to powers
of two by the driver layer) that is freed with the image. It never shares a
page, so it can never strand one. Glimmer releases an unmanaged layer
explicitly when a resize replaces it or its widget unmounts
(`canvas.ReleaseLayer`, implemented on `gpu.EbitenSurface` by
`Deallocate`), rather than waiting for the garbage collector to finalise a
pointer-sized wrapper. A layer lent out through `BaseWidget.CacheImage` (the
drag ghost) is not released while borrowed and falls to the garbage collector.

## The rule

Every render target glimmer hands out — `EbitenSurface.NewLayer`, the
`acquireScratch` work texture, the offscreen factory `mainwindow` installs
(`core.OffscreenSurfaceFactory`) — is built by `gpu.NewRenderTarget` in
`gpu/texture.go`. Nothing else creates an
ebiten image: `TestGPUTextureConformance` fails any call to `NewImage`,
`NewImageWithOptions`, `NewImageFromImage` or
`NewImageFromImageWithOptions` outside `gpu/texture.go` (and `cmd/`), and
fails a `NewRenderTarget` that is not unmanaged.

## Measured effect

Same garnish page, same 25 seconds, every layer unmanaged:

| | managed (today) | unmanaged |
|---|---|---|
| ebiten texture memory | 683 MB | 163 MB |
| process private memory | 1,222 MB | 624 MB |
| process working set | 1,035 MB | 445 MB |

## What stays managed, and why

Source images — icons and other `image.Image` sources uploaded through
`sourceTexture` — the sheet of discs `canvas.DrawDots` draws from, and the 3 x 3
white texel batched rect fills draw against
stay **managed** so their draws batch on the shared source page. The source
texture cache holds at most 512 entries and evicts the single least recently
used entry when full, deallocating its image, so a run of new images does not
rebuild every live texture in one frame. Generated gradients do not use
`sourceTexture`: the unexported `drawGradient` rasterises them into unmanaged layers
cached per backend in `render/draw.go` (up to 64, dropped wholesale when full)
and composites each as a layer blit. The GPU and CPU face caches likewise hold
at most 512 faces and evict the one least recently used. An unmanaged layer
cannot share a texture with another, so compositing N cached layers is N draw
calls; ebiten can batch managed layers once it moves them to a shared source
page. Managed sources keep that batching; render targets give it up, which is
the measured cost above.

## What the stencil buffer still costs

Unmanaged layers move the stencil buffer onto a page of its own, but the page
is still 64 MB: it is sized by the bounding boxes of the anti-aliased paths
drawn in one batch (a 1840 x 994 rounded rectangle needs 3680 x 1008).
Shrinking it meant drawing large rounded rectangles as a plain rectangle plus
four corners — the split below; the CPU path keeps drawing one path, so the
committed shots are untouched.

## The stencil buffer and the rounded-rectangle split

The stencil buffer is sized by the bounding boxes of the anti-aliased paths
drawn into a target in one batch — ebiten doubles the width for
anti-aliasing, the buffer grows to fit the largest batch and never shrinks.
In garnish the sizer was `canvas.DrawRoundedFilled` (18 calls up to
1840 x 994, all from `render.RenderBackgroundBorder`),
`canvas.DrawRoundedFilledCornersAA` (4 calls of 1841 x 994) and
`canvas.DrawRoundedFrame` (2 strokes of 1920 x 994): every one a rounded
rectangle whose only curved parts are four corners a few pixels across.

The rule: on the GPU, a rounded rectangle of 65,536 pixels or more is drawn
as plain rectangles for the straight runs (which use no stencil at all) plus
one small corner path per rounded corner — `canvas.RoundedRectSurface`,
implemented by `gpu.EbitenSurface`, declining to one path below the
threshold (where the stencil region is small and one path is fewer draw
calls) and whenever the corner boxes would overlap. No two pieces overlap,
so translucent colours blend once.

Measured in garnish (1920 x 1009 window) with the split forced on for every
rounded rectangle whatever its size:

| | before | after |
|---|---|---|
| stencil buffer | 4093 x 3326 | 4093 x 986 |
| its texture | 64 MB | 16 MB |
| ebiten texture memory | 141 MB | 93 MB |

One thing that does not work: drawing the full-size path through a small
sub-surface for each corner. ebiten sizes the stencil region from the path's
bounding box inside the original image, not from the sub-image it is drawn
through, so four clipped draws reserve four full-size regions and the buffer
grew to 4093 x 4093. Each corner needs its own small path.

## Checking a running app

`ebiten.ReadDebugInfo(&di)` reports
`di.TotalGPUImageMemoryUsageInBytes`. The `texture budget` scenario in
`cmd/gpu-parity` builds the measured garnish layer mix (one 1840 x 994,
sixteen 454 x 950, forty 430 x 96, one hundred sixty 398 x 16, composited onto
1920 x 1009) and fails when usage exceeds 4 x pow2(w) x pow2(h) per render
target (including the composite) plus 128 MiB for the stencil buffer and the
source page. It needs a display: run
`GLIMMER_GPU_PARITY=1 go test ./tests -run TestGPUParity` on a machine with
a window.

## Recording the reading: `gpu-parity -dump`

`cmd/gpu-parity -dump DIR` runs the same window without the assertions and
writes what it drew and measured: every scene's GPU render to
`DIR/gpu/<scene>.png` and its CPU render to `DIR/cpu/<scene>.png`, and
`DIR/metrics.json` with the Ebiten version, the text measurements and
`textureMemory` (`bytes` from `TotalGPUImageMemoryUsageInBytes`, plus the same
number in MiB) read after the whole sweep. Because every layer of the sweep has
been drawn and dropped by then, the reading counts the textures still
referenced, not the ones merely uncollected: the harness runs the collector and
a read-back between scenes for that reason, so two runs of one version report
the same number. `cmd/ebiten-compare` builds this command against several
Ebiten versions and compares the dumps; see [Testing &
conformance](testing-and-conformance.md#dumping-the-gpus-pictures--dump-and-ebiten-compare).

## See also

- [Rendering](rendering.md) — the anti-aliased drawing layer beneath the theme.
- [Testing & conformance](testing-and-conformance.md) — the texture gate and
  the windowed budget check.
