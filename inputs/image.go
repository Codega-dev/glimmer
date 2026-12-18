package inputs

import (
	"bytes"
	"image"
	"image/color"
	_ "image/gif"  // register GIF decoder for image.Decode
	_ "image/jpeg" // register JPEG decoder for image.Decode
	_ "image/png"  // register PNG decoder for image.Decode
	"math"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// ImageFit selects how Source is scaled into the widget's bounds when their
// aspect ratios differ. Mirrors CSS object-fit / Material 3 CardMedia.
type ImageFit int

const (
	// FitContain scales preserving aspect so the whole image fits inside the
	// bounds, letterboxing the slack. Default — never distorts or crops.
	FitContain ImageFit = iota
	// FitCover scales preserving aspect so the image fills the bounds, cropping
	// the overflow.
	FitCover
	// FitFill stretches each axis independently to the bounds. May distort.
	FitFill
	// FitNone draws at natural pixel size; overflow is cropped, slack is
	// letterboxed.
	FitNone
	// FitScaleDown uses FitNone when the image already fits, else FitContain.
	FitScaleDown
)

// ImageAlign positions the painted image within the bounds when the fit leaves
// slack (Contain/None letterbox) or overflow (Cover/None crop). Default centre.
type ImageAlign int

const (
	ImageAlignCenter ImageAlign = iota
	ImageAlignTopLeft
	ImageAlignTop
	ImageAlignTopRight
	ImageAlignLeft
	ImageAlignRight
	ImageAlignBottomLeft
	ImageAlignBottom
	ImageAlignBottomRight
)

// ImageLoader fetches the raw encoded bytes (PNG/JPEG/GIF) for a path. done is
// invoked exactly once on the UI goroutine — synchronously for local/in-memory
// backends, or later (drained via the poller) for async ones. files.BindImage
// adapts a files.FS into this shape, so a single Image accepts local, http,
// and custom-scheme paths through whichever backends the FS routes to.
type ImageLoader func(path string, done func([]byte, error))

// ImagePoller drains an async loader's pending deliveries on the UI goroutine.
// Satisfied by any files.FS that implements data.Poller; synchronous loaders
// pass nil.
//
// **invariant:** Poll is called only from the UI goroutine, never concurrently
// (mirrors data.Poller's contract).
type ImagePoller interface{ Poll() }

// defaultLoad / defaultPoller are the process-wide fallback installed via
// SetDefaultImageLoader, used by any Image that has a path (e.g. typed into the
// host's Source field) but no per-instance loader from files.BindImage.
var (
	defaultLoad   ImageLoader
	defaultPoller ImagePoller
)

// SetDefaultImageLoader registers a process-wide fallback loader so an Image's
// Source string (a local path, http(s):// URL, or app:// URL) resolves without
// wiring each widget. The host app installs a scheme-routing loader here — that
// routing lives in the host, not in glimmer, since the http/custom-scheme
// backends do (no leaky abstractions). files.BindImage still overrides it per widget.
func SetDefaultImageLoader(load ImageLoader, poll ImagePoller) {
	defaultLoad, defaultPoller = load, poll
}

// SetWidgetBackgroundImage loads path through the process-wide image loader
// (SetDefaultImageLoader) and assigns the decoded image as w's Style background
// (render.Style.BackgroundImage), repainting when it arrives. fit selects the
// scaling — cover (default), contain, stretch, or tile. Pass "" to clear an
// existing image background.
//
// This is the loader bridge for image backgrounds: render only paints the
// resolved image, and core/render sit below image loading, so the path→image
// resolution lives here in display alongside the Image widget's loader. The
// image is layered onto the widget's current explicit Style (cloned copy-on-
// write), so a color/gradient set first stays as the backdrop. Local loaders
// deliver synchronously; async backends deliver later and repaint on arrival.
func SetWidgetBackgroundImage(w core.Widget, path string, fit render.BackgroundFit) {
	if w == nil || w.Base() == nil {
		return
	}
	base := w.Base()
	if path == "" {
		st := base.Style()
		if st == nil || st.BackgroundImage == nil {
			return
		}
		ns := st.CloneForWrite()
		ns.BackgroundImage = nil
		base.SetStyle(ns)
		return
	}
	load := defaultLoad
	if load == nil {
		return
	}
	load(path, func(data []byte, err error) {
		if err != nil || len(data) == 0 {
			return
		}
		m, _, derr := image.Decode(bytes.NewReader(data))
		if derr != nil {
			return
		}
		st := base.Style()
		if st == nil {
			st = render.NewDefaultStyle()
		}
		ns := st.CloneForWrite()
		ns.BackgroundImage = m
		ns.BackgroundImageFit = fit
		base.SetStyle(ns)
	})
}

type imageState int

const (
	imgIdle imageState = iota
	imgLoading
	imgLoaded
	imgError
)

// Image displays a static image, either set directly as a decoded
// image.Image (Source) or loaded asynchronously from a path via SetLoader +
// SetPath. The natural size is the image's pixel dimensions; sizing follows the
// embedded BaseWidget's Hints (the host's Fixed/Stretch knobs).
//
// Fit modes (mirrors CSS object-fit / MUI CardMedia): Contain (default) / Cover
// / Fill / None / ScaleDown, positioned by Align. AspectRatio enforces a
// width:height ratio during Measure (mirrors MUI's aspect-ratio prop).
//
// Path loading is backend-agnostic: the local/http/custom-scheme distinction
// lives in the files.FS bound via files.BindImage (or the process-wide loader from
// SetDefaultImageLoader), never in this widget. State placeholders follow the
// no-dead-controls rule: while a path is in flight it paints a
// CircularProgress; on failure an error glyph; with no source at all, the Material 3
// image-not-supported glyph inside a dotted outline of the widget extent.
//
// **invariant:** AspectRatio, when non-zero, must be positive; a negative or
// zero ratio is treated as "no constraint" during Measure.
// **invariant:** Source is owned (and disposed on swap/unmount) only when this
// widget decoded it from a path; a caller-provided Source is never disposed.
// **invariant:** a load delivery is applied only if no later SetPath has
// superseded it (stale async results are dropped).
type Image struct {
	*core.BaseWidget
	Source image.Image

	// AspectRatio, when > 0, forces Measure to clamp the natural size to
	// width / height = AspectRatio. 0 disables the constraint.
	AspectRatio float64

	// Fit and Align control how Source is scaled and positioned within bounds.
	Fit   ImageFit
	Align ImageAlign

	// Loading forces the spinner placeholder regardless of path state — for
	// consumers driving async loading through the Source field directly.
	Loading bool

	path   string
	load   ImageLoader
	poller ImagePoller
	// loading is the indeterminate spinner drawLoadingPlaceholder paints while
	// a source is in flight, kept across frames so it animates from Update
	// (a fresh one per Draw never advanced, and its first layout marked every
	// drawn frame dirty).
	loading *ProgressBar
	state   imageState
	gen     int  // bumped per SetPath; stale deliveries compare against it
	owned   bool // true when we decoded Source ourselves (dispose on swap)

	// cornerRadii clips the painted source to a per-corner rounded shape when
	// non-zero — a Card's bleeding media band rounds its top corners with the
	// card's radius. Set through SetCornerRadii; zero means square corners.
	cornerRadii render.Corners
	// clipLayer is the retained scratch layer the clipped path rasterises the
	// source into before stamping it onto the cache layer. Reused across
	// repaints — a fresh layer per repaint grows resident memory the way
	// DrawCachedSelf's comment warns against — and recreated only when its size
	// changes. Created from the cache layer, so it matches the draw backend.
	clipLayer canvas.Surface
}

func NewImage(id string, src image.Image) *Image {
	i := &Image{BaseWidget: core.NewBaseWidget(id), Source: src}
	// A path-loaded texture is a GPU resource; free it when the widget leaves
	// the tree for good.
	i.OnUnmount = func() { i.setLoaded(nil) }
	return i
}

// Variant returns the object-fit treatment (Contain / Cover / Fill / None /
// ScaleDown). Settable via SetVariant; the Fit field holds the same value,
// so direct field writes (the established caller habit) keep working.
// A Variant *field* is impossible here — it would collide with this method —
// which is why the RadioButton-style method pair fronts the Fit field rather
// than duplicating it. No Size member: AspectRatio is a measure constraint,
// not a density enum.
func (i *Image) Variant() ImageFit { return i.Fit }

// SetVariant swaps the object-fit treatment and repaints. Equivalent to
// writing the Fit field; prefer it in new code.
func (i *Image) SetVariant(v ImageFit) {
	if i.Fit == v {
		return
	}
	i.Fit = v
	i.Repaint()
}

// CornerRadii returns the per-corner radii the painted source is clipped to.
func (i *Image) CornerRadii() render.Corners { return i.cornerRadii }

// SetCornerRadii clips the painted source to a per-corner rounded shape — a
// Card's bleeding media band rounds its top corners with the card's radius.
// Zero corners mean square. No-op when unchanged; otherwise repaints.
func (i *Image) SetCornerRadii(c render.Corners) {
	if i.cornerRadii == c {
		return
	}
	i.cornerRadii = c
	i.Repaint()
}

// SetLoader installs the byte-loader used by SetPath plus an optional poller to
// drain async deliveries (nil for synchronous loaders). If a path was already
// set, it (re)loads now, so loader and path can be set in either order.
func (i *Image) SetLoader(load ImageLoader, poll ImagePoller) {
	i.load = load
	i.poller = poll
	if i.path != "" && i.state != imgLoaded {
		p := i.path
		i.path = ""
		i.SetPath(p)
	}
}

// Path returns the source path/URL most recently requested via SetPath ("" when
// the image is set directly through Source). Paired with SetPath, it gives the
// host a method-backed Source field that round-trips as SetPath.
func (i *Image) Path() string { return i.path }

// SetPath swaps the displayed image to the one at path, fetched through the
// loader installed by SetLoader. Re-requesting the current path is a no-op
// while loaded or in flight; path == "" clears the source.
func (i *Image) SetPath(path string) {
	if path == i.path && i.state != imgError {
		return
	}
	i.path = path
	i.gen++
	if path == "" {
		i.setLoaded(nil)
		i.state = imgIdle
		i.Repaint()
		return
	}
	load := i.load
	if load == nil {
		load = defaultLoad
	}
	if load == nil {
		// No backend wired yet; show the error placeholder until a loader
		// (per-widget or the process default) arrives and retries.
		i.state = imgError
		i.Repaint()
		return
	}
	i.state = imgLoading
	i.Repaint()
	gen := i.gen
	load(path, func(data []byte, err error) {
		if gen != i.gen {
			return // superseded by a newer SetPath
		}
		if err != nil {
			i.state = imgError
			i.Repaint()
			return
		}
		i.decode(data)
	})
}

// decode turns encoded bytes into a GPU texture. The loader contract guarantees
// done (hence this) runs on the UI goroutine, so creating the texture here is
// safe.
func (i *Image) decode(data []byte) {
	m, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		i.state = imgError
		i.Repaint()
		return
	}
	i.setLoaded(m)
	i.state = imgLoaded
	i.Repaint()
}

// setLoaded swaps Source. The previous image is a plain image.Image (GC'd), so
// there is no texture to dispose — owned is kept only for callers that inspect it.
func (i *Image) setLoaded(img image.Image) {
	i.Source = img
	i.owned = img != nil
}

// Update drains the async loader while a path is in flight.
func (i *Image) Update() {
	if i.state != imgLoading {
		return
	}
	if i.loading != nil {
		i.loading.Update()
	}
	p := i.poller
	if p == nil {
		p = defaultPoller
	}
	if p != nil {
		p.Poll()
	}
}

func (i *Image) Measure(c render.Constraints) render.Size {
	natural := render.Size{}
	if i.Source != nil {
		b := i.Source.Bounds()
		natural = render.Size{W: b.Dx(), H: b.Dy()}
	}
	if i.AspectRatio > 0 {
		// Let applyAspectRatio drive from constraints when natural is zero.
		natural = applyAspectRatio(natural, c, i.AspectRatio)
	} else if natural.W == 0 && natural.H == 0 {
		// No source, no ratio: reserve a placeholder so the widget is visible
		// in the host and occupies layout space.
		natural = render.Size{W: 48, H: 48}
	}
	return i.ClampToHints(natural, c)
}

// applyAspectRatio derives a size that matches ratio (= w/h). Picks the larger
// natural dimension as the driver so a tiny natural size still grows to fill the
// constraint when the caller didn't provide a source size yet.
func applyAspectRatio(natural render.Size, c render.Constraints, ratio float64) render.Size {
	w, h := natural.W, natural.H
	if w == 0 && h == 0 {
		if c.MaxW > 0 {
			w = c.MaxW
			h = int(float64(w) / ratio)
		} else if c.MaxH > 0 {
			h = c.MaxH
			w = int(float64(h) * ratio)
		} else {
			return natural
		}
		return render.Size{W: w, H: h}
	}
	if w >= h {
		h = int(float64(w) / ratio)
	} else {
		w = int(float64(h) * ratio)
	}
	return render.Size{W: w, H: h}
}

func (i *Image) Draw(s canvas.Surface) {
	if i.Loading || i.state == imgLoading {
		i.drawLoadingPlaceholder(s)
		return
	}
	if i.state == imgError {
		i.drawErrorPlaceholder(s)
		return
	}
	if i.Source == nil {
		i.drawEmptyPlaceholder(s)
		return
	}
	i.DrawCachedSelf(s, func(layer canvas.Surface) {
		i.paintSource(layer)
	})
}

// paintSource scales and positions Source into the (bounds-sized) cache layer
// per Fit and Align. Overflow is clipped by the layer; slack is left
// transparent. With non-zero corner radii the source is rasterised into a
// retained scratch layer first, then stamped onto the cache layer clipped to
// the corner shape.
func (i *Image) paintSource(layer canvas.Surface) {
	b := i.Source.Bounds()
	sw, sh := b.Dx(), b.Dy()
	if sw <= 0 || sh <= 0 {
		return
	}
	bw, bh := i.Bounds().W, i.Bounds().H
	sx, sy := i.scaleFor(sw, sh, bw, bh)
	dw, dh := float64(sw)*sx, float64(sh)*sy
	ox, oy := i.offsetFor(dw, dh, float64(bw), float64(bh))
	dst := image.Rect(
		int(math.Round(ox)), int(math.Round(oy)),
		int(math.Round(ox+dw)), int(math.Round(oy+dh)),
	)
	if i.cornerRadii.IsZero() {
		layer.DrawImageRect(i.Source, dst)
		return
	}
	area := layer.Bounds()
	if i.clipLayer == nil || i.clipLayer.Bounds().Dx() != area.Dx() || i.clipLayer.Bounds().Dy() != area.Dy() {
		i.clipLayer = layer.NewLayer(area.Dx(), area.Dy())
	}
	i.clipLayer.Clear()
	i.clipLayer.DrawImageRect(i.Source, dst)
	var clip canvas.Path
	clip.RoundedRectCorners(area, i.cornerRadii.TL, i.cornerRadii.TR, i.cornerRadii.BR, i.cornerRadii.BL)
	layer.DrawSurfaceClipped(i.clipLayer, area.Min, &clip)
}

func (i *Image) scaleFor(sw, sh, bw, bh int) (float64, float64) {
	fw := float64(bw) / float64(sw)
	fh := float64(bh) / float64(sh)
	switch i.Fit {
	case FitFill:
		return fw, fh
	case FitCover:
		s := math.Max(fw, fh)
		return s, s
	case FitNone:
		return 1, 1
	case FitScaleDown:
		if sw <= bw && sh <= bh {
			return 1, 1
		}
		s := math.Min(fw, fh)
		return s, s
	default: // FitContain
		s := math.Min(fw, fh)
		return s, s
	}
}

func (i *Image) offsetFor(dw, dh, bw, bh float64) (float64, float64) {
	var ox, oy float64
	switch i.Align {
	case ImageAlignTopLeft, ImageAlignLeft, ImageAlignBottomLeft:
		ox = 0
	case ImageAlignTopRight, ImageAlignRight, ImageAlignBottomRight:
		ox = bw - dw
	default:
		ox = (bw - dw) / 2
	}
	switch i.Align {
	case ImageAlignTopLeft, ImageAlignTop, ImageAlignTopRight:
		oy = 0
	case ImageAlignBottomLeft, ImageAlignBottom, ImageAlignBottomRight:
		oy = bh - dh
	default:
		oy = (bh - dh) / 2
	}
	return ox, oy
}

// DisplayedRect returns the rectangle Source is painted into after Fit and
// Align, in the same coordinates as Bounds() — the rect another widget sitting
// over this Image would frost. It uses the same scaleFor/offsetFor math (and
// the same rounding) as paintSource. With a nil Source, or while the widget
// shows a placeholder instead of the source (Loading, loading or in error), it
// returns the zero Rect.
func (i *Image) DisplayedRect() render.Rect {
	if i.Source == nil || i.Loading || i.state == imgLoading || i.state == imgError {
		return render.Rect{}
	}
	b := i.Source.Bounds()
	sw, sh := b.Dx(), b.Dy()
	bd := i.Bounds()
	bw, bh := bd.W, bd.H
	if sw <= 0 || sh <= 0 || bw <= 0 || bh <= 0 {
		return render.Rect{}
	}
	sx, sy := i.scaleFor(sw, sh, bw, bh)
	dw, dh := float64(sw)*sx, float64(sh)*sy
	ox, oy := i.offsetFor(dw, dh, float64(bw), float64(bh))
	x0, y0 := int(math.Round(ox)), int(math.Round(oy))
	x1, y1 := int(math.Round(ox+dw)), int(math.Round(oy+dh))
	return render.Rect{X: bd.X + x0, Y: bd.Y + y0, W: x1 - x0, H: y1 - y0}
}

// drawLoadingPlaceholder paints a centered CircularProgress sized to fit inside
// the widget's bounds while it waits for Source. Sized to half the shorter side,
// capped at MUI's 40dp default.
func (i *Image) drawLoadingPlaceholder(s canvas.Surface) {
	r := i.Bounds()
	if r.W <= 0 || r.H <= 0 {
		return
	}
	side := r.W
	if r.H < side {
		side = r.H
	}
	d := side / 2
	if d > 40 {
		d = 40
	}
	if d < 12 {
		d = 12
	}
	if i.loading == nil {
		i.loading = NewCircularProgress(i.ID() + "_loading")
		i.loading.Indeterminate = true
		i.loading.SetParent(i)
	}
	cp := i.loading
	cp.Size = d
	cp.Layout(render.Rect{
		X: r.X + (r.W-d)/2,
		Y: r.Y + (r.H-d)/2,
		W: d, H: d,
	})
	cp.Draw(s)
}

// drawErrorPlaceholder paints an error glyph centred on a neutral surface so a
// failed (or not-yet-wired) load reads as an error rather than blank space.
func (i *Image) drawErrorPlaceholder(s canvas.Surface) {
	tok := theme.Active().Tokens
	i.DrawCachedSelf(s, func(layer canvas.Surface) {
		r := i.Bounds()
		local := render.Rect{W: r.W, H: r.H}
		if !i.cornerRadii.IsZero() {
			render.DrawRoundedFilledCornersAA(layer, local, i.cornerRadii.TL, i.cornerRadii.TR, i.cornerRadii.BR, i.cornerRadii.BL, tok.SurfaceHigh)
		} else {
			render.DrawRoundedFilled(layer, local, theme.ShapeRadius(i.Shape(), r.W, r.H), tok.SurfaceHigh)
		}
		// The curated material set has no broken_image glyph; "error" is the
		// closest available failure indicator.
		drawCenteredIcon(layer, r, "error", tok.OnSurfaceVariant)
	})
}

// drawEmptyPlaceholder shows the Material 3 image-not-supported glyph inside a dotted
// outline of the widget extent, so an Image with no source reads as an empty
// slot waiting for content (rather than vanishing).
func (i *Image) drawEmptyPlaceholder(s canvas.Surface) {
	tok := theme.Active().Tokens
	i.DrawCachedSelf(s, func(layer canvas.Surface) {
		r := i.Bounds()
		if !i.cornerRadii.IsZero() {
			// There is no per-corner dotted outline: paint the square outline and
			// icon, then clip the whole placeholder to the corner shape.
			area := layer.Bounds()
			render.PaintRoundedClipped(layer, area, i.cornerRadii, func(scratch canvas.Surface, local image.Rectangle) {
				sq := render.Rect{W: local.Dx(), H: local.Dy()}
				render.DrawDottedRoundedOutline(scratch, sq, theme.ShapeRadius(i.Shape(), sq.W, sq.H), imageDotRadius, float32(tok.Space(2)), tok.Outline)
				drawCenteredIcon(scratch, sq, "image_not_supported", tok.OnSurfaceVariant)
			})
			return
		}
		render.DrawDottedRoundedOutline(layer, render.Rect{W: r.W, H: r.H},
			theme.ShapeRadius(i.Shape(), r.W, r.H), imageDotRadius, float32(tok.Space(2)), tok.Outline)
		drawCenteredIcon(layer, r, "image_not_supported", tok.OnSurfaceVariant)
	})
}

// imageDotRadius is the dot size for the empty-state dotted border — a hairline
// dot, matching the 1dp outline weight used elsewhere (see accordion).
const imageDotRadius = 1.5

// drawCenteredIcon paints the named material glyph centred in r, tinted to col,
// sized to a third of the shorter side (capped at the XL icon token). Shared by
// the error and empty placeholders.
func drawCenteredIcon(layer canvas.Surface, r render.Rect, name string, col color.RGBA) {
	tok := theme.Active().Tokens
	side := r.W
	if r.H < side {
		side = r.H
	}
	sz := side / 3
	if sz > tok.Space(theme.IconUnitXL) {
		sz = tok.Space(theme.IconUnitXL)
	}
	if sz < 12 {
		sz = 12
	}
	img := theme.Active().ResolveIcon(name, sz)
	if img == nil {
		return
	}
	ix := (r.W - img.Bounds().Dx()) / 2
	iy := (r.H - img.Bounds().Dy()) / 2
	layer.DrawImageRectTinted(img,
		image.Rect(ix, iy, ix+img.Bounds().Dx(), iy+img.Bounds().Dy()),
		color.RGBA{col.R, col.G, col.B, 255})
}
