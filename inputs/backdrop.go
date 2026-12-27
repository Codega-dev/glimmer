package inputs

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Backdrop paints a translucent scrim over its bounds when Open is true.
//
// Variants supported (mirrors https://mui.com/material-ui/react-backdrop/):
//   - Open: visibility flag.
//   - Invisible: when true, render fully transparent (still captures
//     clicks via OnClicked). Matches MUI's `invisible` prop.
//   - Color: explicit scrim colour; zero alpha → Tokens.Scrim at
//     the Material 3 backdrop opacity (Tokens.DialogBackdropOpacity, default 0.50).
//
// **invariant:** when Open is false the widget renders nothing once the
// fade-out animation completes (alpha hits 0). Update() drives the alpha
// ramp toward (Open ? 1 : 0) over MotionDurationShort frames; toggling Open
// is the caller's job.
type Backdrop struct {
	*core.BaseWidget

	Open      bool
	Invisible bool
	// Color overlays the derived scrim; zero follows Tokens.Scrim at
	// Tokens.DialogBackdropOpacity.
	Color theme.ColorValue

	clicked core.Publisher[struct{}]

	// fade is the [0..1] visibility tween, eased toward (Open ? 1 : 0).
	fade float64
}

func NewBackdrop(id string) *Backdrop {
	b := &Backdrop{BaseWidget: core.NewBaseWidget(id)}
	b.OnMouseDown = func(ev *core.MouseEvent) {
		if !b.Open || ev.Button != core.MouseButtonLeft {
			return
		}
		b.clicked.Publish(struct{}{})
		ev.Handled = true
	}
	return b
}

// SubscribeClicked registers fn for backdrop-click notifications. Used to
// dismiss modal content the backdrop is shielding.
func (b *Backdrop) SubscribeClicked(fn func()) func() {
	return b.clicked.Subscribe(func(struct{}) { fn() })
}

func (b *Backdrop) Measure(c render.Constraints) render.Size {
	return b.ClampToHints(render.Size{W: c.MaxW, H: c.MaxH}, c)
}

func (b *Backdrop) Layout(r render.Rect) {
	// SetBounds dirties on a geometry change; no blanket repaint (hosts
	// re-run Layout every frame).
	b.SetBounds(r)
}

// OpenForShot opens the backdrop for a picture tool at its resting open
// frame, through the Open field, with no fade animation in progress.
func (b *Backdrop) OpenForShot(screenW, screenH int) {
	b.Open = true
	b.fade = 1
}

var _ catalog.ShotOpener = (*Backdrop)(nil)

// Update drives the fade tween toward (Open ? 1 : 0) over
// MotionDurationShort frames, mirroring MUI's `transitionDuration` default.
func (b *Backdrop) Update() {
	target := 0.0
	if b.Open {
		target = 1.0
	}
	if b.fade == target {
		return
	}
	dur := theme.Active().Tokens.MotionDurationShort
	if dur <= 0 {
		dur = 6
	}
	step := 1.0 / float64(dur)
	if b.fade < target {
		b.fade += step
		if b.fade > target {
			b.fade = target
		}
	} else {
		b.fade -= step
		if b.fade < target {
			b.fade = target
		}
	}
	b.RepaintSelf()
}

func (b *Backdrop) Draw(s canvas.Surface) {
	if b.Invisible || b.fade <= 0 {
		return
	}
	col := render.WithOpacity(b.Color.Or(backdropScrim(theme.Active().Tokens)), b.fade)
	r := b.Bounds()
	s.FillRect(image.Rect(r.X, r.Y, r.X+r.W, r.Y+r.H), col)
}

// backdropScrim is the derived scrim: Tokens.Scrim at the Material 3 backdrop opacity
// (Tokens.DialogBackdropOpacity, falling back to 0.5).
func backdropScrim(t theme.Tokens) color.RGBA {
	op := t.DialogBackdropOpacity
	if op <= 0 {
		op = 0.5
	}
	return render.WithOpacity(t.Scrim, op)
}

// effColor reports the scrim colour the property panel should show: the override
// when set, else the derived scrim recovered to a ColorValue.
func (b *Backdrop) effColor() theme.ColorValue {
	if !b.Color.IsZero() {
		return b.Color
	}
	return theme.ColorValueForColor(backdropScrim(theme.Active().Tokens))
}
