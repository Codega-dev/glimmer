package dispatch

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// flingFriction is the per-frame velocity multiplier of a fling. It is a fixed
// feel value, not a physical model or a wall-clock timestep: momentum advances
// one step per frame so tests and screenshots stay deterministic. A 30 px/frame
// fling travels about 900 px, since 30 / (1 - 0.967) ≈ 909.
const flingFriction = 0.967

// flingStopSpeed is the velocity magnitude, in pixels per frame, below which a
// fling stops and below which a pan lift starts none.
const flingStopSpeed = 0.5

// scrollChain is the scroller a pan or fling drives, together with the touch
// information needed to chain leftovers outward to its ancestors.
type scrollChain struct {
	scroller   core.Scroller
	widget     core.Widget
	down       render.ScreenPoint
	horizontal bool
	locked     bool
}

// apply scrolls dx, dy through the chosen scroller and then outward through
// ancestor scrollers that can take the remainder, honoring the pan's axis lock.
// It returns whatever no scroller could apply.
func (c scrollChain) apply(dx, dy int) (restX, restY int) {
	if c.locked {
		if c.horizontal {
			dy = 0
		} else {
			dx = 0
		}
	}
	if dx == 0 && dy == 0 {
		return 0, 0
	}
	restX, restY = c.scroller.ScrollBy(dx, dy)
	for w := c.widget.Parent(); w != nil && (restX != 0 || restY != 0); w = w.Parent() {
		if c.locked {
			if c.horizontal {
				restY = 0
			} else {
				restX = 0
			}
			if restX == 0 && restY == 0 {
				return restX, restY
			}
		}
		s, ok := w.(core.Scroller)
		if !ok {
			continue
		}
		at := cursorInWidgetSpace(w, c.down)
		if !s.CanScroll(at, restX, restY) {
			continue
		}
		restX, restY = s.ScrollBy(restX, restY)
	}
	return restX, restY
}

// flingState is the momentum left by a pan lift. vx and vy are in scroll
// direction (the sign ScrollBy takes); carry holds the sub-pixel fraction kept
// between frames.
type flingState struct {
	active bool
	vx, vy float64
	carryX float64
	carryY float64
	chain  scrollChain
}

// scrollChain returns the pan's chosen scroller and chaining state.
func (tp *touchPanState) scrollChain() scrollChain {
	return scrollChain{
		scroller:   tp.scroller,
		widget:     tp.scrollWidget,
		down:       tp.down,
		horizontal: tp.horizontal,
		locked:     tp.locked,
	}
}

// flingVelocity averages the pan's recorded frame deltas, negated into scroll
// direction and with the pan's axis lock applied.
func (tp *touchPanState) flingVelocity() (vx, vy float64) {
	if tp.recentCount == 0 {
		return 0, 0
	}
	var sx, sy int
	for i := 0; i < tp.recentCount; i++ {
		sx += tp.recent[i].X
		sy += tp.recent[i].Y
	}
	n := float64(tp.recentCount)
	vx = -float64(sx) / n
	vy = -float64(sy) / n
	if tp.locked {
		if tp.horizontal {
			vy = 0
		} else {
			vx = 0
		}
	}
	return vx, vy
}

// startFling starts momentum from a pan lift unless it is too slow to notice.
func (d *Dispatcher) startFling(vx, vy float64, chain scrollChain) {
	if maxAbsFloat(vx, vy) < flingStopSpeed {
		d.fling = flingState{}
		return
	}
	d.fling = flingState{active: true, vx: vx, vy: vy, chain: chain}
}

// stepFling advances momentum by one frame: carry the fraction, apply the
// whole-pixel part through the pan's chaining, then decay the velocity. It
// stops on an edge (a non-zero whole-pixel delta returned entirely), once the
// speed falls below flingStopSpeed, or when DispatchFrame stops it for a new
// touch or mouse press.
func (d *Dispatcher) stepFling() {
	f := &d.fling
	if !f.active {
		return
	}
	if maxAbsFloat(f.vx, f.vy) < flingStopSpeed {
		f.active = false
		return
	}
	f.carryX += f.vx
	f.carryY += f.vy
	dx := int(f.carryX)
	dy := int(f.carryY)
	f.carryX -= float64(dx)
	f.carryY -= float64(dy)
	if dx != 0 || dy != 0 {
		restX, restY := f.chain.apply(dx, dy)
		if restX == dx && restY == dy {
			f.active = false
		}
	}
	f.vx *= flingFriction
	f.vy *= flingFriction
	if maxAbsFloat(f.vx, f.vy) < flingStopSpeed {
		f.active = false
	}
	core.MarkFrameDirty()
}

func maxAbsFloat(ax, ay float64) float64 {
	if ax < 0 {
		ax = -ax
	}
	if ay < 0 {
		ay = -ay
	}
	if ax > ay {
		return ax
	}
	return ay
}

// anyMouseButtonJustPressed reports whether a mouse button went down this
// frame; a press stops a fling and is then delivered as usual.
func anyMouseButtonJustPressed() bool {
	return input.IsMouseButtonJustPressed(core.MouseButtonLeft) ||
		input.IsMouseButtonJustPressed(core.MouseButtonRight) ||
		input.IsMouseButtonJustPressed(core.MouseButtonMiddle)
}
