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

// DrawerAnchor selects the edge the drawer slides in from.
type DrawerAnchor int

const (
	DrawerLeft DrawerAnchor = iota // MUI default
	DrawerRight
	DrawerTop
	DrawerBottom
)

// DrawerVariant selects open/close behaviour.
type DrawerVariant int

const (
	DrawerTemporary  DrawerVariant = iota // overlays content; closes on outside-click
	DrawerPersistent                      // pushes content; manual open/close
	DrawerPermanent                       // always visible (sidebar pattern)
)

// Drag-handle geometry for the bottom-sheet affordance (ShowHandle). Material 3 spec:
// a 32×4dp pill inset 12dp from the interior edge.
const (
	drawerHandleWMult   = 8
	drawerHandleHMult   = 1
	drawerHandlePadMult = 3
)

// Drawer is a panel that slides in from one edge of the screen, used to
// host navigation or supplementary content. Anchored to the bottom edge with
// ShowHandle = true it is also the bottom-sheet (Material 3 Bottom Sheet) — there is no
// separate widget for that case.
//
// Variants supported (mirrors https://mui.com/material-ui/react-drawer/):
//   - Anchor: Left (default) / Right / Top / Bottom.
//   - Variant: Temporary (default, overlays + dismisses on outside click) /
//     Persistent / Permanent.
//   - Open: visibility flag (auto-managed by Toggle()).
//   - Size: pixel extent on the off-axis (drawer width when anchored
//     Left/Right; height when Top/Bottom). 0 → MUI default 240dp.
//   - ShowHandle: paints the Material 3 drag-handle pill on the interior edge when
//     anchored Top/Bottom and insets content past it (the bottom-sheet grip).
//     Ignored for Left/Right anchors.
//
// Drawer composes any glimmer Widget as its content via AddChild — the
// child is laid out to fill the drawer's interior bounds.
//
// **invariant:** Children are positioned inside the drawer's effective
// rect on each Layout pass — they never leak outside the drawer chrome.
type Drawer struct {
	*core.BaseWidget

	Anchor DrawerAnchor
	// variant is the open/close behaviour (SetVariant / Variant).
	variant    DrawerVariant
	Open       bool
	Size       int
	ShowHandle bool

	// Fill and BorderColor are the panel surface and the chrome drawn on it —
	// the inner-edge divider and the bottom-sheet drag handle, which are the
	// same tone by design. Each is zero for "follow the variant": a modal
	// drawer floats at SurfaceHigh, an attached one stays recessive at
	// SurfaceLow.
	Fill        theme.ColorValue
	BorderColor theme.ColorValue

	// slide is the [0..1] open tween, eased toward (Open || Permanent ? 1 : 0)
	// over MotionDurationShort frames. Draw offsets the drawer rect by
	// (1-slide) of its own size along the anchor axis so it animates in
	// from the edge instead of popping.
	slide float64
}

// handleInset returns the content inset the drag handle consumes on the
// interior edge, or 0 when no handle is shown (handle only applies to the
// Top/Bottom anchors).
func (d *Drawer) handleInset() int {
	if !d.ShowHandle || (d.Anchor != DrawerTop && d.Anchor != DrawerBottom) {
		return 0
	}
	return drawerHandlePad() + drawerHandleH() + drawerHandlePad()
}

func NewDrawer(id string) *Drawer {
	d := &Drawer{BaseWidget: core.NewBaseWidget(id)}
	// Permanent drawers start fully visible; everything else starts at
	// slide=0 (off-screen) and tweens in when Open flips to true.
	return d
}

// snapOpenIfStarted ensures a fresh Drawer with Open=true (or Permanent)
// renders immediately at slide=1 rather than fading in from zero on first
// draw — avoids the "ghost first frame" when widgets are constructed
// pre-open. Idempotent across frames.
func (d *Drawer) snapOpenIfStarted() {
	if d.slide == 0 && (d.Open || d.variant == DrawerPermanent) {
		d.slide = 1
	}
}

// Variant reports the open/close behaviour (Temporary / Persistent /
// Permanent).
func (d *Drawer) Variant() DrawerVariant { return d.variant }

// SetVariant switches the open/close behaviour. A Permanent drawer is
// always shown, so switching to it remeasures; the panel chrome (fill,
// corners, edge divider) follows on the next paint. Setting the current
// variant does nothing: AppShell calls this from every Layout, where a
// repaint would schedule the next layout and never let the window go idle.
func (d *Drawer) SetVariant(v DrawerVariant) {
	if d.variant == v {
		return
	}
	d.variant = v
	d.Repaint()
}

// OpenForShot opens the drawer for a picture tool at its resting open
// frame, through the Open field, with no slide animation in progress.
func (d *Drawer) OpenForShot(screenW, screenH int) {
	d.Open = true
	d.slide = 1
}

var _ catalog.ShotOpener = (*Drawer)(nil)

// Toggle flips Open.
func (d *Drawer) Toggle() {
	d.Open = !d.Open
	d.Repaint()
}

// Update eases slide toward the target (Open || Permanent ? 1 : 0) over
// MotionDurationShort frames. Matches MUI's ~225ms slide transition.
func (d *Drawer) Update() {
	target := 0.0
	if d.Open || d.variant == DrawerPermanent {
		target = 1.0
	}
	if d.slide == target {
		return
	}
	dur := theme.Active().Tokens.MotionDurationShort
	if dur <= 0 {
		dur = 6
	}
	step := 1.0 / float64(dur)
	if d.slide < target {
		d.slide += step
		if d.slide > target {
			d.slide = target
		}
	} else {
		d.slide -= step
		if d.slide < target {
			d.slide = target
		}
	}
	d.RepaintSelf()
}

func (d *Drawer) effectiveSize() int {
	if d.Size > 0 {
		return d.Size
	}
	return 240 // MUI default
}

func (d *Drawer) Measure(c render.Constraints) render.Size {
	if !d.Open && d.variant != DrawerPermanent {
		return d.ClampToHints(render.Size{}, c)
	}
	sz := d.effectiveSize()
	switch d.Anchor {
	case DrawerTop, DrawerBottom:
		return d.ClampToHints(render.Size{W: c.MaxW, H: sz}, c)
	default:
		return d.ClampToHints(render.Size{W: sz, H: c.MaxH}, c)
	}
}

func (d *Drawer) Layout(r render.Rect) {
	d.SetBounds(r)
	// Lay out children inside the drawer's interior, reserving the handle row
	// on the interior edge when a drag handle is shown.
	content := r
	if inset := d.handleInset(); inset > 0 {
		content.H -= inset
		if d.Anchor == DrawerBottom {
			content.Y += inset // handle sits at the top; content below it
		}
	}
	// Stack children from the drawer's outer edge in the anchor axis
	// order; each takes its natural height and the content width.
	y := content.Y
	for _, ch := range d.Children() {
		sz := ch.Measure(render.Constraints{MaxW: content.W, MaxH: content.H})
		if sz.H > content.H-(y-content.Y) {
			sz.H = max(0, content.H-(y-content.Y))
		}
		ch.Layout(render.Rect{X: content.X, Y: y, W: content.W, H: sz.H})
		y += sz.H
	}
	// No blanket repaint: SetBounds dirties on a geometry change (hosts
	// re-run Layout every frame).
}

func (d *Drawer) Draw(s canvas.Surface) {
	d.snapOpenIfStarted()
	if d.slide <= 0 {
		return
	}
	tok := theme.Active().Tokens
	r := d.Bounds()

	// Offset along the anchor axis by (1-slide) of the drawer's main
	// extent so it animates in from the edge. Permanent drawers stay at
	// slide=1 (no offset).
	off := 1.0 - d.slide
	switch d.Anchor {
	case DrawerLeft:
		r.X -= int(float64(r.W) * off)
	case DrawerRight:
		r.X += int(float64(r.W) * off)
	case DrawerTop:
		r.Y -= int(float64(r.H) * off)
	case DrawerBottom:
		r.Y += int(float64(r.H) * off)
	}

	// Solid surface background. Material 3 modal (temporary) drawers round the
	// TRAILING corners to Large (16dp) — the inner edge away from the screen
	// edge — while persistent/permanent drawers stay square (they read as an
	// attached panel). https://m3.material.io/components/navigation-drawer/specs
	//
	// A modal (Temporary) drawer floats above the page on a scrim, so it takes
	// the highest tonal step (SurfaceHigh) plus a cast shadow to read
	// as a lifted plane. Attached (Persistent/Permanent) drawers sit on the
	// page and stay recessive at SurfaceLow.
	bg := d.Fill.Or(drawerFill(tok, d.variant))
	edge := d.BorderColor.Or(tok.OutlineVariant)
	if d.variant == DrawerTemporary {
		rad := theme.ShapeRadius(d.Shape(), r.W, r.H)
		// Cast an Material 3 modal-elevation shadow (level 3) hugging the rounded
		// trailing corners before painting the surface. Modal only — attached
		// panels stay flat.
		render.DrawElevationShadowRounded(s, r, rad, 3)
		st := &render.Style{BackgroundColor: &bg}
		switch d.Anchor {
		case DrawerLeft:
			st.BorderRadiusTR, st.BorderRadiusBR = rad, rad
		case DrawerRight:
			st.BorderRadiusTL, st.BorderRadiusBL = rad, rad
		case DrawerTop:
			st.BorderRadiusBL, st.BorderRadiusBR = rad, rad
		case DrawerBottom:
			st.BorderRadiusTL, st.BorderRadiusTR = rad, rad
		}
		render.DrawBackgroundBorder(s, st, r)
	} else {
		render.DrawRoundedFilled(s, r, 0, bg)
	}
	// Material 3 bottom-sheet drag handle on the interior edge (Top/Bottom anchors).
	if d.handleInset() > 0 {
		hx := r.X + (r.W-drawerHandleW())/2
		hy := r.Y + drawerHandlePad()
		if d.Anchor == DrawerTop {
			hy = r.Bottom() - drawerHandlePad() - drawerHandleH()
		}
		render.DrawRoundedFilled(s,
			render.Rect{X: hx, Y: hy, W: drawerHandleW(), H: drawerHandleH()},
			drawerHandleH()/2, edge)
	}

	// Children paint over the background; they were laid out against the
	// resting (slide==1) rect so they ride the same offset.
	for _, ch := range d.Children() {
		ch.Draw(s)
	}
	// 1dp Outline divider on the inner edge — only for standard/persistent
	// and permanent drawers. Material 3 modal (temporary) drawers float on a scrim
	// with rounded trailing corners and carry no edge divider.
	if d.variant != DrawerTemporary {
		switch d.Anchor {
		case DrawerLeft:
			s.FillRect(image.Rect(r.Right()-1, r.Y, r.Right(), r.Y+r.H), edge)
		case DrawerRight:
			s.FillRect(image.Rect(r.X, r.Y, r.X+1, r.Y+r.H), edge)
		case DrawerTop:
			s.FillRect(image.Rect(r.X, r.Bottom()-1, r.X+r.W, r.Bottom()), edge)
		case DrawerBottom:
			s.FillRect(image.Rect(r.X, r.Y, r.X+r.W, r.Y+1), edge)
		}
	}
}

// drawerFill is the resting panel surface. A modal (Temporary) drawer floats
// above the page on a scrim, so it takes the highest tonal step to read as a
// lifted plane; attached (Persistent/Permanent) drawers sit on the page and
// stay recessive.
func drawerFill(t theme.Tokens, variant DrawerVariant) color.RGBA {
	if variant == DrawerTemporary {
		return t.SurfaceHigh
	}
	return t.SurfaceLow
}

// effFill and effBorderColor report the override when set and otherwise recover
// the derived colour as a token, so the property panel shows a concrete slot.
func (d *Drawer) effFill() theme.ColorValue {
	if !d.Fill.IsZero() {
		return d.Fill
	}
	return theme.ColorValueForColor(drawerFill(theme.Active().Tokens, d.variant))
}

func (d *Drawer) effBorderColor() theme.ColorValue {
	if !d.BorderColor.IsZero() {
		return d.BorderColor
	}
	return theme.ColorValueForColor(theme.Active().Tokens.OutlineVariant)
}

func drawerHandleW() int   { return theme.Active().Tokens.Space(drawerHandleWMult) }
func drawerHandleH() int   { return theme.Active().Tokens.Space(drawerHandleHMult) }
func drawerHandlePad() int { return theme.Active().Tokens.Space(drawerHandlePadMult) }
