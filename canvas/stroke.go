package canvas

import (
	"image"
	"image/color"
	"math"

	"golang.org/x/image/vector"
)

// Stroke draws p's outline at the given width. golang.org/x/image/vector only
// fills, and it fills by SUMMING the signed area every edge sweeps through a
// pixel (then clamping): two overlapping pieces in one rasterizer do not
// union, their partial coverage adds. So the CPU backend strokes each
// flattened subpath as ONE outline whose edge pixels are covered exactly once:
// an open polyline becomes a single polygon (left offsets forward, a round end
// cap, right offsets backward, a round start cap); a closed polyline becomes
// its left loop plus its reversed right loop, so the ring's coverage is
// area(outer) - area(inner) with no overlap and no doubled start vertex. The
// outside of every turn gets a round join; the inside uses the miter point of
// the two offset lines, or, where that point would reach past half of a
// neighbouring segment (a thick stroke on a tight curve, a sharp zig-zag), it
// runs through the vertex itself, which keeps the winding positive everywhere
// at the cost of a sliver of overlap inside the stroke. Round join/cap is the
// fixed style, matching EbitenSurface.Stroke.
func (s *CPUSurface) Stroke(p *Path, width float64, c color.Color) {
	hw := float32(width) / 2
	if hw <= 0 {
		return
	}
	// Same bounded rasterizer as Fill, grown by the half-width the stroke adds
	// on each side of the path. Intersecting the clip also stops a stroke from
	// painting outside the surface's clip region, which the old full-image
	// rasterize did not.
	pad := int(hw) + 2
	box := p.Bounds().Inset(-pad).Intersect(s.clip)
	if box.Empty() {
		return
	}
	ox, oy := float32(box.Min.X), float32(box.Min.Y)
	ras := vector.NewRasterizer(box.Dx(), box.Dy())
	st := stroker{ras: ras, hw: hw, step: arcStep(hw)}
	for _, poly := range flatten(p) {
		st.polyline(poly, ox, oy)
	}
	ras.Draw(s.img, box, image.NewUniform(Premultiply(c)), image.Point{})
}

// arcStep is the largest angle one chord of a round join or cap may span at
// half-width hw: the chord stays within 0.02px of the true arc, and never
// coarser than the 24-gon the joins used to be.
func arcStep(hw float32) float64 {
	step := math.Pi / 12
	if c := 1 - 0.02/float64(hw); c > -1 {
		if a := 2 * math.Acos(c); a < step {
			step = a
		}
	}
	return step
}

// stroker builds stroke outlines into ras. Its slices are scratch reused across
// the subpaths of one Stroke call.
type stroker struct {
	ras         *vector.Rasterizer
	hw          float32
	step        float64
	pts, dir    []fpt
	seg         []float32
	left, right []fpt
}

// samePoint reports whether two flattened points coincide (a zero-length
// segment: the repeated closing point, a doubled curve endpoint).
func samePoint(a, b fpt) bool {
	dx, dy := a.x-b.x, a.y-b.y
	return dx*dx+dy*dy < 1e-6
}

// polyline strokes one flattened subpath, shifted to the rasterizer origin.
func (st *stroker) polyline(poly fpoly, ox, oy float32) {
	if n := len(poly.pts); cap(st.pts) < n {
		// Size the scratch once per subpath: the outline holds roughly one
		// point per vertex per side, plus a few for caps and corner joins.
		st.pts = make([]fpt, 0, n)
		st.dir = make([]fpt, 0, n)
		st.seg = make([]float32, 0, n)
		st.left = make([]fpt, 0, 2*n+48)
		st.right = make([]fpt, 0, n+48)
	}
	pts := st.pts[:0]
	for _, q := range poly.pts {
		q = fpt{q.x - ox, q.y - oy}
		if n := len(pts); n > 0 && samePoint(pts[n-1], q) {
			continue
		}
		pts = append(pts, q)
	}
	closed := poly.closed
	if closed {
		for len(pts) > 1 && samePoint(pts[0], pts[len(pts)-1]) {
			pts = pts[:len(pts)-1]
		}
	}
	st.pts = pts
	switch {
	case len(pts) == 0:
		return
	case len(pts) == 1:
		// A zero-length subpath still paints its round cap: a dot.
		st.left = st.arc(st.left[:0], pts[0], 1, 0, 2*math.Pi, false)
		rawEmit(st.ras, st.left)
		return
	case len(pts) == 2:
		closed = false // a closed two-point path is the same there-and-back line
	}

	// Unit direction and length of every segment; a closed polyline also has
	// the segment from its last point back to its first.
	n := len(pts)
	nseg := n - 1
	if closed {
		nseg = n
	}
	st.dir, st.seg = st.dir[:0], st.seg[:0]
	for i := 0; i < nseg; i++ {
		a, b := pts[i], pts[(i+1)%n]
		dx, dy := b.x-a.x, b.y-a.y
		l := float32(math.Hypot(float64(dx), float64(dy)))
		st.dir = append(st.dir, fpt{dx / l, dy / l})
		st.seg = append(st.seg, l)
	}

	hw := st.hw
	L, R := st.left[:0], st.right[:0]
	if closed {
		for i := 0; i < n; i++ {
			L, R = st.join(L, R, pts[i], (i+nseg-1)%nseg, i)
		}
		rawEmit(st.ras, L)
		reverse(R)
		rawEmit(st.ras, R)
	} else {
		d0 := st.dir[0]
		L = append(L, fpt{pts[0].x - d0.y*hw, pts[0].y + d0.x*hw})
		R = append(R, fpt{pts[0].x + d0.y*hw, pts[0].y - d0.x*hw})
		for i := 1; i < n-1; i++ {
			L, R = st.join(L, R, pts[i], i-1, i)
		}
		// End cap: from the left offset round the end to the right offset.
		dl := st.dir[nseg-1]
		L = st.arc(L, pts[n-1], -dl.y, dl.x, -math.Pi, false)
		// Right side backward, then the start cap closes back to L[0].
		for i := len(R) - 1; i >= 0; i-- {
			L = append(L, R[i])
		}
		L = st.arc(L, pts[0], d0.y, -d0.x, -math.Pi, true)
		rawEmit(st.ras, L)
	}
	st.left, st.right = L, R
}

// join appends the left and right outline points at vertex p between segment
// a (incoming) and segment b (outgoing). The outer side gets a round join; the
// inner side gets the offset lines' miter point, or runs through p itself when
// that miter would reach past half of either neighbouring segment.
func (st *stroker) join(L, R []fpt, p fpt, a, b int) ([]fpt, []fpt) {
	hw := st.hw
	da, db := st.dir[a], st.dir[b]
	na, nb := fpt{-da.y, da.x}, fpt{-db.y, db.x} // left normals
	cross := da.x*db.y - da.y*db.x
	dot := da.x*db.x + da.y*db.y
	theta := math.Atan2(float64(cross), float64(dot))
	if math.Abs(theta) < 1e-4 {
		mx, my := (na.x+nb.x)/2*hw, (na.y+nb.y)/2*hw
		return append(L, fpt{p.x + mx, p.y + my}), append(R, fpt{p.x - mx, p.y - my})
	}
	inner := func(side []fpt, sgn float32) []fpt {
		if 1+dot > 1e-3 {
			trim := hw * float32(math.Abs(float64(cross))) / (1 + dot)
			if trim <= st.seg[a]/2 && trim <= st.seg[b]/2 {
				k := sgn * hw / (1 + dot)
				return append(side, fpt{p.x + (na.x+nb.x)*k, p.y + (na.y+nb.y)*k})
			}
		}
		return append(side,
			fpt{p.x + sgn*hw*na.x, p.y + sgn*hw*na.y}, p,
			fpt{p.x + sgn*hw*nb.x, p.y + sgn*hw*nb.y})
	}
	// Turning towards the left normal (theta > 0) puts the left side inside.
	// Decide on theta, not cross: a full reversal has cross == 0 and theta
	// == ±pi, and the round join must sweep the side theta's sign names.
	if theta > 0 {
		L = inner(L, 1)
		R = st.arc(R, p, -na.x, -na.y, theta, false)
	} else {
		R = inner(R, -1)
		L = st.arc(L, p, na.x, na.y, theta, false)
	}
	return L, R
}

// arc appends points on the circle of radius hw around c, starting at the unit
// vector (ux, uy) and sweeping by sweep radians. Both ends are included unless
// skipEnds, which drops them (the caller already holds them).
func (st *stroker) arc(dst []fpt, c fpt, ux, uy float32, sweep float64, skipEnds bool) []fpt {
	k := int(math.Ceil(math.Abs(sweep) / st.step))
	if k < 1 {
		k = 1
	}
	base := math.Atan2(float64(uy), float64(ux))
	hw := float64(st.hw)
	lo, hi := 0, k
	if skipEnds {
		lo, hi = 1, k-1
	}
	if sweep == 2*math.Pi {
		hi = k - 1 // a full circle: the last point would repeat the first
	}
	for i := lo; i <= hi; i++ {
		ang := base + sweep*float64(i)/float64(k)
		dst = append(dst, fpt{c.x + float32(hw*math.Cos(ang)), c.y + float32(hw*math.Sin(ang))})
	}
	return dst
}

// rawEmit adds pts as one closed polygon in the winding it was built with.
func rawEmit(ras *vector.Rasterizer, pts []fpt) {
	if len(pts) < 3 {
		return
	}
	ras.MoveTo(pts[0].x, pts[0].y)
	for _, p := range pts[1:] {
		ras.LineTo(p.x, p.y)
	}
	ras.ClosePath()
}

func reverse(pts []fpt) {
	for i, j := 0, len(pts)-1; i < j; i, j = i+1, j-1 {
		pts[i], pts[j] = pts[j], pts[i]
	}
}

type fpt struct{ x, y float32 }

type fpoly struct {
	pts    []fpt
	closed bool
}

// flatten reduces a Path to polylines, subdividing quadratic/cubic segments into
// line segments. A Close appends the subpath's start so the closing edge is
// stroked like any other (the stroker drops that repeated point again).
func flatten(p *Path) []fpoly {
	var polys []fpoly
	var pts []fpt
	var closed bool
	var x, y, sx, sy float32

	flush := func() {
		if len(pts) > 0 {
			polys = append(polys, fpoly{pts: pts, closed: closed})
		}
		pts, closed = nil, false
	}
	add := func(nx, ny float32) { pts = append(pts, fpt{nx, ny}); x, y = nx, ny }

	p.Each(func(op Op, o []float32) {
		switch op {
		case OpMove:
			flush()
			add(o[0], o[1])
			sx, sy = o[0], o[1]
		case OpLine:
			add(o[0], o[1])
		case OpQuad:
			flattenQuad(x, y, o[0], o[1], o[2], o[3], add)
		case OpCube:
			flattenCube(x, y, o[0], o[1], o[2], o[3], o[4], o[5], add)
		case OpClose:
			closed = true
			if len(pts) > 0 {
				add(sx, sy)
			}
		}
	})
	flush()
	return polys
}

func flattenQuad(x0, y0, cx, cy, x1, y1 float32, add func(x, y float32)) {
	const n = 16
	for i := 1; i <= n; i++ {
		t := float32(i) / n
		mt := 1 - t
		a, b, c := mt*mt, 2*mt*t, t*t
		add(a*x0+b*cx+c*x1, a*y0+b*cy+c*y1)
	}
}

func flattenCube(x0, y0, c1x, c1y, c2x, c2y, x1, y1 float32, add func(x, y float32)) {
	const n = 20
	for i := 1; i <= n; i++ {
		t := float32(i) / n
		mt := 1 - t
		a := mt * mt * mt
		b := 3 * mt * mt * t
		c := 3 * mt * t * t
		d := t * t * t
		add(a*x0+b*c1x+c*c2x+d*x1, a*y0+b*c1y+c*c2y+d*y1)
	}
}
