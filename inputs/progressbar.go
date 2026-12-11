package inputs

import (
	"image/color"
	"math"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// ProgressBar is the progress indicator. Form selects the shape (MUI's two
// components are one widget here): ProgressLinear is the horizontal bar
// (LinearProgress), ProgressCircular is the ring (CircularProgress).
//
// Determinate mode fills 0..Value (0..1). Linear Buffered mode adds a paler
// trail from 0..ValueBuffer behind the main fill ("downloaded vs played").
// Indeterminate mode animates (two sliding segments / a rotating pulsing arc)
// and ignores Value.
//
// **invariant:** tick is private and counts animation frames; Value and
// ValueBuffer are clamped to [0, 1] at draw time and not stored in
// normalized form.
type ProgressBar struct {
	*core.BaseWidget
	Value         float64 // 0..1, clamped on read
	ValueBuffer   float64 // 0..1, used when Buffered is true (linear only)
	Buffered      bool    // linear only
	Indeterminate bool
	BarHeight     int // linear track height

	// Variant selects the fill colour; Default uses the Primary token.
	Variant ProgressVariant
	// Form selects the indicator shape: linear bar (default) or circular ring.
	// Named Form so the embedded BaseWidget's Shape() corner role stays
	// reachable as p.Shape().
	Form ProgressShape

	// Circular-only geometry (Form == ProgressCircular):
	Size      int  // diameter in px; defaults to 40
	Thickness int  // ring width in px; defaults to 4
	Rounded   bool // round arc caps (MUI strokeLinecap="round")
	// Color overrides the Variant-derived fill when its alpha is non-zero.
	// Used by composers (e.g. Button.SetLoading) that need the spinner to pick
	// up the surrounding chrome's foreground tone so it stays visible.
	Color color.RGBA
	// TrackColor overlays the derived track tone; zero follows the theme.
	TrackColor theme.ColorValue

	// trackStyle memoises the derived track style. ResolveStyle keys its cache
	// on the pointer it is handed, so a freshly built Style every frame would
	// re-resolve every frame.
	trackStyle    *render.Style
	trackStyleKey color.RGBA

	tick int
}

// ProgressVariant selects the indicator colour. Mirrors MUI's `color` prop
// (primary/info/success/warning/error).
type ProgressVariant int

const (
	ProgressDefault ProgressVariant = iota
	ProgressError
	ProgressWarning
	ProgressSuccess
	ProgressInfo
)

// ProgressShape selects the indicator form. Linear and circular are the two
// MUI components (LinearProgress / CircularProgress) unified into one widget.
type ProgressShape int

const (
	ProgressLinear ProgressShape = iota
	ProgressCircular
)

const (
	circularDefaultSizeMult      = 10
	circularDefaultThicknessMult = 1
)

func NewProgressBar(id string) *ProgressBar {
	p := &ProgressBar{
		BaseWidget: core.NewBaseWidget(id),
		BarHeight:  4, // Material 3 classic: 4dp track height
		Size:       circularDefaultSize(),
		Thickness:  circularDefaultThickness(),
	}
	p.SetShape(render.Pill) // linear track + fill are stadium-shaped
	return p
}

// NewCircularProgress builds a ProgressBar already in circular form — the
// spinner shape every composer (Button.SetLoading, Image's loading
// placeholder, Chat's busy indicator) uses for an indeterminate wait.
func NewCircularProgress(id string) *ProgressBar {
	p := NewProgressBar(id)
	p.Form = ProgressCircular
	return p
}

// SetValue sets the determinate progress (0..1) and repaints. This is the
// uniform setter a data binding's value-sink writes through; the value is
// clamped to [0,1] on read at draw time.
func (p *ProgressBar) SetValue(v float64) {
	p.Value = v
	p.Repaint()
}

func (p *ProgressBar) Update() {
	// Animate only while on screen: a hidden busy spinner ticking here kept
	// an idle window redrawing every frame (core.Shown).
	if p.Indeterminate && core.Shown(p) {
		p.tick++
		p.RepaintSelf()
	}
}

func (p *ProgressBar) diameter() int {
	if p.Size > 0 {
		return p.Size
	}
	return circularDefaultSize()
}

func (p *ProgressBar) Measure(c render.Constraints) render.Size {
	if p.Form == ProgressCircular {
		s := p.diameter()
		// A ring has a fixed intrinsic size; floor the min so a shrinking
		// parent can't crush it below a visible diameter (matches what the
		// standalone CircularProgress did in its constructor).
		if p.Hints.Min.W < s || p.Hints.Min.H < s {
			p.SetMinSize(s, s)
		}
		return p.ClampToHints(render.Size{W: s, H: s}, c)
	}
	return p.ClampToHints(render.Size{W: 200, H: p.BarHeight}, c)
}

// progressTrackFill is the resting tone of the groove the indicator runs in.
// It reproduces what themes/build.go put in the old ProgressBarStyles.Track,
// read live so a theme edit cascades.
func progressTrackFill(t theme.Tokens) color.RGBA { return t.SurfaceHighest }

// trackStyleFor returns the derived track style, rebuilt only when the resolved
// colour changes so ResolveStyle's pointer-keyed cache keeps holding.
func (p *ProgressBar) trackStyleFor(t theme.Tokens) *render.Style {
	col := p.TrackColor.Or(progressTrackFill(t))
	if p.trackStyle == nil || p.trackStyleKey != col {
		c := col
		p.trackStyle = &render.Style{BackgroundColor: &c}
		p.trackStyleKey = col
	}
	return p.trackStyle
}

// effTrackColor reports the track colour the property panel should show: the
// override when set, else the derived default recovered to its theme token.
func (p *ProgressBar) effTrackColor() theme.ColorValue {
	if !p.TrackColor.IsZero() {
		return p.TrackColor
	}
	return theme.ColorValueForColor(progressTrackFill(theme.Active().Tokens))
}

func (p *ProgressBar) fillColor(t *theme.Theme) color.RGBA {
	if p.Color.A > 0 {
		return p.Color
	}
	switch p.Variant {
	case ProgressError:
		return t.Tokens.Error
	case ProgressWarning:
		return t.Tokens.Warning
	case ProgressSuccess:
		return t.Tokens.Success
	case ProgressInfo:
		return t.Tokens.Info
	default:
		return t.Tokens.Primary
	}
}

// bufferColor returns the trail colour for buffer mode: the fill colour at
// reduced alpha so it reads as the same hue, just dimmer.
func (p *ProgressBar) bufferColor(fill color.RGBA) color.RGBA {
	return render.WithOpacity(fill, render.DisabledContentOpacity)
}

func (p *ProgressBar) Draw(s canvas.Surface) {
	if p.Form == ProgressCircular {
		p.drawCircular(s)
		return
	}
	p.drawLinear(s)
}

func (p *ProgressBar) drawLinear(s canvas.Surface) {
	t := theme.Active()
	track := p.ResolveStyle(p.trackStyleFor(t.Tokens))
	p.DrawCachedSelf(s, func(layer canvas.Surface) {
		h := p.Bounds().H
		w := p.Bounds().W
		// Pill role: track and fill share the same stadium radius derived from
		// the bar's height.
		radius := theme.ShapeRadius(p.Shape(), w, h)

		trackBG := *track
		trackBG.BorderRadius = radius
		render.DrawBackgroundBorder(layer, &trackBG, render.Rect{X: 0, Y: 0, W: w, H: h})

		fillCol := p.fillColor(t)

		if p.Indeterminate {
			// Two-segment Material 3 indeterminate animation:
			// Segment 1 leads; segment 2 follows ~600ms behind.
			period := 60 // frames per full cycle (≈1s at 60fps)
			chipW := w / 3
			if chipW < 8 {
				chipW = 8
			}
			drawChip := func(offset int) {
				pos := (p.tick + offset) % (period * 2)
				if pos > period {
					pos = period*2 - pos
				}
				x := pos * w / period
				if x < 0 {
					x = 0
				}
				cx := x - chipW/2
				cw := chipW
				if cx < 0 {
					cw += cx
					cx = 0
				}
				if cx+cw > w {
					cw = w - cx
				}
				if cw > 0 {
					render.DrawRoundedFilled(layer, render.Rect{X: cx, Y: 0, W: cw, H: h}, radius, fillCol)
				}
			}
			drawChip(0)
			drawChip(period / 2) // second segment offset by half a period
		} else {
			if p.Buffered {
				bv := p.ValueBuffer
				if bv < 0 {
					bv = 0
				}
				if bv > 1 {
					bv = 1
				}
				bufW := int(float64(w) * bv)
				if bufW > 0 {
					render.DrawRoundedFilled(layer, render.Rect{X: 0, Y: 0, W: bufW, H: h}, radius, p.bufferColor(fillCol))
				}
			}

			v := p.Value
			if v < 0 {
				v = 0
			}
			if v > 1 {
				v = 1
			}
			fillW := int(float64(w) * v)
			if fillW > 0 {
				render.DrawRoundedFilled(layer, render.Rect{X: 0, Y: 0, W: fillW, H: h}, radius, fillCol)
			}
		}
	})
}

func (p *ProgressBar) drawCircular(s canvas.Surface) {
	t := theme.Active()
	fillCol := p.fillColor(t)
	track := p.ResolveStyle(p.trackStyleFor(t.Tokens))
	var trackCol color.RGBA
	if track != nil && track.BackgroundColor != nil {
		trackCol = *track.BackgroundColor
	}

	p.DrawCachedSelf(s, func(layer canvas.Surface) {
		w := p.Bounds().W
		h := p.Bounds().H
		if w <= 0 || h <= 0 {
			return
		}
		size := w
		if h < size {
			size = h
		}

		thickness := p.Thickness
		if thickness < 1 {
			thickness = 1
		}
		if thickness > size/2 {
			thickness = size / 2
		}
		outerR := float64(size) / 2.0
		// Stroke centreline: half a thickness inside the outer edge, so
		// the band spans [outerR-thickness, outerR].
		midR := outerR - float64(thickness)/2.0
		if midR < 0 {
			midR = 0
		}

		// Centre the ring inside the (potentially non-square) bounds.
		ox := (w - size) / 2
		oy := (h - size) / 2
		cx := float64(ox) + outerR
		cy := float64(oy) + outerR

		var arcStart, arcLen float64
		if p.Indeterminate {
			// MUI's CircularProgress: full rotation ~1.4s, with arc length
			// pulsing between a short tail and a long arc.
			rotation := float64(p.tick) * (2 * math.Pi / 84.0) // ~1.4s @ 60fps
			minLen := 0.10 * 2 * math.Pi
			maxLen := 0.80 * 2 * math.Pi
			pulse := 0.5 + 0.5*math.Sin(float64(p.tick)*(2*math.Pi/96.0))
			arcLen = minLen + (maxLen-minLen)*pulse
			arcStart = rotation
		} else {
			v := p.Value
			if v < 0 {
				v = 0
			}
			if v > 1 {
				v = 1
			}
			arcStart = 0
			arcLen = v * 2 * math.Pi
		}

		// Determinate mode shows the unfilled remainder as a track ring
		// beneath the progress arc.
		if !p.Indeterminate && trackCol.A > 0 {
			render.DrawCircleOutline(layer, cx, cy, midR, float64(thickness), trackCol)
		}
		// Shift by -π/2 so 12 o'clock maps to DrawArc's 3-o'clock origin.
		if arcLen > 0 {
			startAng := arcStart - math.Pi/2
			render.DrawArc(layer, cx, cy, midR, startAng, startAng+arcLen,
				float64(thickness), fillCol)
		}
	})
}

func circularDefaultSize() int      { return theme.Active().Tokens.Space(circularDefaultSizeMult) }
func circularDefaultThickness() int { return theme.Active().Tokens.Space(circularDefaultThicknessMult) }
