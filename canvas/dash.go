package canvas

import "math"

// dotEpsilon is the length in px of the segment that stands for a zero-length
// dash. A zero-length subpath paints nothing on the GPU's vector.StrokePath, so
// a dot is a 0.01px segment: both strokers then draw its round caps.
const dotEpsilon = 0.01

// DashPath returns p cut into dashes: pattern alternates on and off lengths in
// px (on first) and phase is the distance into the pattern where each subpath
// starts. Curves are flattened first.
//
// **invariant:** each subpath keeps ONE running distance that continues across
// its vertices, so the pattern does not restart at a corner; each "on" interval
// becomes one open subpath holding every vertex it spans (a dash bends round a
// corner and is stroked once, with the stroker's round join). The distance
// restarts at phase for every subpath, so a gap in the data restarts the
// pattern. A closed subpath dashes its closing segment too. A zero-length "on"
// interval is emitted as a dotEpsilon segment along the local direction. An
// invalid pattern (empty, odd length, a negative entry or a zero sum) returns p
// unchanged: solid.
func DashPath(p *Path, pattern []float64, phase float64) *Path {
	if len(pattern) == 0 || len(pattern)%2 != 0 {
		return p
	}
	sum := 0.0
	for _, v := range pattern {
		if v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			return p
		}
		sum += v
	}
	if sum <= 0 {
		return p
	}
	phase = math.Mod(phase, sum)
	if phase < 0 {
		phase += sum
	}
	out := &Path{}
	for _, poly := range flatten(p) {
		dashPoly(out, poly.pts, pattern, phase)
	}
	return out
}

// dashPoly dashes one flattened subpath into out.
func dashPoly(out *Path, pts []fpt, pattern []float64, phase float64) {
	if len(pts) < 2 {
		return
	}
	i := 0
	rem := pattern[0]
	for phase > 0 {
		if phase >= rem {
			phase -= rem
			i = (i + 1) % len(pattern)
			rem = pattern[i]
			continue
		}
		rem -= phase
		phase = 0
	}
	on := i%2 == 0
	open, dashLen := false, 0.0
	var ux, uy float64
	var cx, cy float64 // current end of the open dash
	begin := func(x, y float64) {
		out.MoveTo(float32(x), float32(y))
		open, dashLen, cx, cy = true, 0, x, y
	}
	end := func() {
		if dashLen == 0 {
			out.LineTo(float32(cx+ux*dotEpsilon), float32(cy+uy*dotEpsilon))
		}
		open = false
	}
	if on {
		begin(float64(pts[0].x), float64(pts[0].y))
	}
	for k := 1; k < len(pts); k++ {
		ax, ay := float64(pts[k-1].x), float64(pts[k-1].y)
		bx, by := float64(pts[k].x), float64(pts[k].y)
		L := math.Hypot(bx-ax, by-ay)
		if L == 0 {
			continue
		}
		ux, uy = (bx-ax)/L, (by-ay)/L
		pos := 0.0
		for {
			if rem > L-pos {
				rem -= L - pos
				if on {
					out.LineTo(float32(bx), float32(by))
					dashLen += L - pos
					cx, cy = bx, by
				}
				break
			}
			pos += rem
			qx, qy := ax+ux*pos, ay+uy*pos
			if on {
				if rem > 0 {
					out.LineTo(float32(qx), float32(qy))
				}
				dashLen += rem
				cx, cy = qx, qy
				end()
			}
			i = (i + 1) % len(pattern)
			rem = pattern[i]
			on = i%2 == 0
			if on {
				begin(qx, qy)
			}
		}
	}
	if open {
		end()
	}
}
