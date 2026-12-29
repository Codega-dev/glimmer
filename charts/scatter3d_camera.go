package charts

import "math"

// The camera looks at a target from a distance, turned about the vertical
// axis (z) by yaw and raised over it by pitch, like a turntable: the vertical
// axis stays vertical on screen, so a reader never loses which way is up.

// tanHalfFOV is the tangent of half the camera's 40 degree field of view:
// narrow enough that the box's far side is not much smaller than its near one.
var tanHalfFOV = math.Tan(20 * math.Pi / 180)

// camera3 is a view of the scene.
//
// **invariant:** after clamp, |pitch| <= 90 degrees and dist lies within the
// box's own scale, so no gesture turns the scene over or loses it.
type camera3 struct {
	yaw, pitch float64
	dist       float64
	target     [3]float64
	// home marks the view a chart opens with, which follows the box when the
	// data's shape changes.
	home bool
}

// homeCamera sees the whole box from the front and above, turned a little
// so that no axis points at the reader.
func homeCamera(half [3]float64) camera3 {
	c := camera3{yaw: -60 * math.Pi / 180, pitch: 25 * math.Pi / 180, home: true}
	// As near as every corner of the box allows, with room round it for the
	// tick labels.
	const room = 1.15
	right, up, back := c.basis()
	for i := range 8 {
		var p [3]float64
		for a := range p {
			if p[a] = half[a]; i>>a&1 == 1 {
				p[a] = -half[a]
			}
		}
		off := math.Max(math.Abs(dot3(right, p)), math.Abs(dot3(up, p)))
		c.dist = math.Max(c.dist, room*off/tanHalfFOV+dot3(back, p))
	}
	return c
}

func norm3(v [3]float64) float64 {
	return math.Sqrt(v[0]*v[0] + v[1]*v[1] + v[2]*v[2])
}

func dot3(a, b [3]float64) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }

// clamp keeps the view usable for a box whose corners are radius away.
func (c *camera3) clamp(radius float64) {
	c.pitch = math.Max(-math.Pi/2, math.Min(math.Pi/2, c.pitch))
	c.yaw = math.Remainder(c.yaw, 2*math.Pi)
	c.dist = math.Max(radius*0.01, math.Min(radius*20, c.dist))
	// The target stays within reach of the box, so panning cannot lose it.
	if n := norm3(c.target); n > radius*2 {
		for a := range c.target {
			c.target[a] *= radius * 2 / n
		}
	}
}

// basis returns the screen's right and up and the way back to the camera.
func (c camera3) basis() (right, up, back [3]float64) {
	sy, cy := math.Sincos(c.yaw)
	sp, cp := math.Sincos(c.pitch)
	return [3]float64{-sy, cy, 0},
		[3]float64{-sp * cy, -sp * sy, cp},
		[3]float64{cp * cy, cp * sy, sp}
}

// eye is where the camera stands.
func (c camera3) eye() [3]float64 {
	_, _, back := c.basis()
	for a := range back {
		back[a] = c.target[a] + c.dist*back[a]
	}
	return back
}

// pan moves the target so that what lies at its depth follows a pointer that
// moved by (dx, dy) pixels in a plot of the given focal length.
func (c camera3) pan(dx, dy, focal float64) camera3 {
	right, up, _ := c.basis()
	k := c.dist / focal
	for a := range c.target {
		c.target[a] += (-dx*right[a] + dy*up[a]) * k
	}
	return c
}

// zoom brings the camera closer by factor, keeping what lies under (dx, dy),
// measured from the plot's middle, where it is.
func (c camera3) zoom(factor, dx, dy, focal, radius float64) camera3 {
	before := c.dist
	c.dist /= factor
	c.clamp(radius)
	f := before / c.dist
	return c.pan(dx*(1-f), dy*(1-f), focal)
}

// view is a camera made ready to project points into a plot.
type view struct {
	right, up, back [3]float64
	target          [3]float64
	dist            float64
	focal           float64
	cx, cy          float64
}

func (c camera3) view(cx, cy, focal float64) view {
	r, u, b := c.basis()
	return view{right: r, up: u, back: b, target: c.target, dist: c.dist, focal: focal, cx: cx, cy: cy}
}

// project returns a scene point's place in the plot and its distance in front
// of the camera; a point at or behind the camera has a distance under near.
func (v view) project(p [3]float64) (x, y, depth float64) {
	for a := range p {
		p[a] -= v.target[a]
	}
	depth = v.dist - dot3(p, v.back)
	k := v.focal / math.Max(depth, v.near())
	return v.cx + dot3(p, v.right)*k, v.cy - dot3(p, v.up)*k, depth
}

// near is the distance in front of the camera at which the scene is cut.
func (v view) near() float64 { return v.dist * 0.05 }

// flight3 is a camera on its way from one view to another, stepped once a
// frame like every motion in the toolkit, so tests and pictures stay
// deterministic and a finished flight costs nothing.
type flight3 struct {
	from, to     camera3
	frames, left int
}

// step advances the flight by one frame, easing out.
func (f *flight3) step() camera3 {
	f.left--
	if f.left <= 0 {
		return f.to
	}
	t := 1 - float64(f.left)/float64(f.frames)
	e := 1 - (1-t)*(1-t)*(1-t)
	mix := func(a, b float64) float64 { return a + (b-a)*e }
	c := camera3{
		yaw:   f.from.yaw + math.Remainder(f.to.yaw-f.from.yaw, 2*math.Pi)*e,
		pitch: mix(f.from.pitch, f.to.pitch),
		dist:  f.from.dist * math.Pow(f.to.dist/f.from.dist, e),
	}
	for a := range c.target {
		c.target[a] = mix(f.from.target[a], f.to.target[a])
	}
	return c
}
