package charts

import (
	"math"

	"github.com/ricochet2200/glimmer/data"
)

// channels3 is the set of columns a Scatter3D reads, and how it scales them.
type channels3 struct {
	x, y, z, color, size, label, detail string
	equal                               bool
}

// group3 is one group of points: a legend entry.
type group3 struct {
	name  string
	count int
}

// points3 is a frame set resolved into scene space: the box's middle at the
// origin, its longest side from -1 to 1, z up.
type points3 struct {
	at    [][3]float32 // NaN x marks a row that is not drawn
	drawn int
	// group indexes groups, -1 where the points have none; value is the
	// place on the colour ramp, nil without a numeric ColorBy.
	group  []int
	groups []group3
	value  []float32
	size   []float32 // radius factor, nil without SizeBy

	// axes are the columns the points sit on, one per frame.
	frames  []frame3
	lo, hi  [3]float64 // the box, in data units
	half    [3]float64 // half the box, in scene units
	scale   [3]float64 // scene units per data unit
	axis    [3]data.Field
	colorOf data.Field
	vLo     float64
	vHi     float64
}

// frame3 is one frame's columns and the index of its first row.
type frame3 struct {
	first         int
	pos           [3]data.Field
	label, detail data.Field
	color         data.Field
}

// has reports whether row i exists and is drawn.
func (p *points3) has(i int) bool {
	return i >= 0 && i < len(p.at) && !isNaN32(p.at[i][0])
}

func isNaN32(v float32) bool { return v != v }

// frameOf returns the frame row i belongs to and its row there.
func (p *points3) frameOf(i int) (*frame3, int) {
	for f := len(p.frames) - 1; f >= 0; f-- {
		if i >= p.frames[f].first {
			return &p.frames[f], i - p.frames[f].first
		}
	}
	return nil, 0
}

// raw returns row i's coordinates as the source gave them.
func (p *points3) raw(i int) (x, y, z float64) {
	f, r := p.frameOf(i)
	if f == nil {
		return math.NaN(), math.NaN(), math.NaN()
	}
	return f.pos[0].Num(r), f.pos[1].Num(r), f.pos[2].Num(r)
}

func (p *points3) labelOf(i int) string {
	if f, r := p.frameOf(i); f != nil && f.label.Len() > 0 {
		return f.label.Str(r)
	}
	return ""
}

func (p *points3) detailOf(i int) string {
	if f, r := p.frameOf(i); f != nil && f.detail.Len() > 0 {
		return f.detail.Str(r)
	}
	return ""
}

// valueOf is row i's ramp value as text, and false without a ramp or a value.
func (p *points3) valueOf(i int) (string, bool) {
	f, r := p.frameOf(i)
	if p.value == nil || f == nil {
		return "", false
	}
	v := f.color.Num(r)
	return formatAxis3(f.color, v), !math.IsNaN(v)
}

// radius is how far the box's corners are from its middle.
func (p *points3) radius() float64 { return norm3(p.half) }

// toScene places data coordinates in the scene.
func (p *points3) toScene(x, y, z float64) [3]float64 {
	v := [3]float64{x, y, z}
	for a := range v {
		v[a] = (v[a] - (p.lo[a]+p.hi[a])/2) * p.scale[a]
	}
	return v
}

// scatterPad is the share of an axis' range left clear at each end.
const scatterPad = 0.04

// resolvePoints3 reads the frames through the channels.
func resolvePoints3(frames []data.Frame, ch channels3) points3 {
	p := points3{half: [3]float64{1, 1, 1}, scale: [3]float64{1, 1, 1}, vLo: math.Inf(1), vHi: math.Inf(-1)}
	sLo, sHi := math.Inf(1), math.Inf(-1)
	for a := range p.lo {
		p.lo[a], p.hi[a] = math.Inf(1), math.Inf(-1)
	}
	byName := map[string]int{}
	groupOf := func(name string) int {
		g, ok := byName[name]
		if !ok {
			g = len(p.groups)
			byName[name] = g
			p.groups = append(p.groups, group3{name: name})
		}
		p.groups[g].count++
		return g
	}

	type src struct {
		pos         [3]data.Field
		color, size data.Field
		name        string
		n           int
	}
	var srcs []src
	for _, fr := range frames {
		pos, ok := positions3(fr, ch)
		if !ok {
			continue
		}
		sc := src{pos: pos, name: fr.Name, n: fr.Len()}
		sc.color, _ = fr.Field(ch.color)
		sc.size, _ = fr.Field(ch.size)
		f := frame3{first: len(p.group), pos: pos, color: sc.color}
		f.label, _ = fr.Field(ch.label)
		f.detail, _ = fr.Field(ch.detail)
		p.frames = append(p.frames, f)
		p.group = append(p.group, make([]int, sc.n)...)
		srcs = append(srcs, sc)
	}
	total := len(p.group)
	p.at = make([][3]float32, total)

	// The first pass fits the ranges, over the rows that have a place.
	placed := func(sc src, r int) ([3]float64, bool) {
		var v [3]float64
		for a := range v {
			v[a] = sc.pos[a].Num(r)
			if math.IsNaN(v[a]) || math.IsInf(v[a], 0) {
				return v, false
			}
		}
		return v, true
	}
	for f, sc := range srcs {
		ramp := sc.color.Len() > 0 && sc.color.Kind != data.KindString
		if ramp && p.value == nil {
			p.value = make([]float32, total)
			p.colorOf = sc.color
		}
		if sc.size.Len() > 0 && p.size == nil {
			p.size = make([]float32, total)
			for i := range p.size {
				p.size[i] = 1
			}
		}
		for r := 0; r < sc.n; r++ {
			i := p.frames[f].first + r
			p.group[i] = -1
			v, ok := placed(sc, r)
			if !ok {
				p.at[i][0] = float32(math.NaN())
				continue
			}
			p.drawn++
			for a := range v {
				p.lo[a], p.hi[a] = math.Min(p.lo[a], v[a]), math.Max(p.hi[a], v[a])
			}
			switch {
			case ramp:
				if c := sc.color.Num(r); !math.IsNaN(c) {
					p.vLo, p.vHi = math.Min(p.vLo, c), math.Max(p.vHi, c)
				}
			case sc.color.Len() > 0:
				p.group[i] = groupOf(sc.color.Str(r))
			case len(srcs) > 1:
				p.group[i] = groupOf(sc.name)
			}
			if c := sc.size.Num(r); !math.IsNaN(c) {
				sLo, sHi = math.Min(sLo, c), math.Max(sHi, c)
			}
		}
	}
	if len(srcs) > 0 {
		p.axis = srcs[0].pos
	}
	p.fitBox(ch.equal)

	// The second pass places the rows in the box.
	for f, sc := range srcs {
		for r := 0; r < sc.n; r++ {
			i := p.frames[f].first + r
			if isNaN32(p.at[i][0]) {
				continue
			}
			v, _ := placed(sc, r)
			q := p.toScene(v[0], v[1], v[2])
			p.at[i] = [3]float32{float32(q[0]), float32(q[1]), float32(q[2])}
			if p.value != nil {
				p.value[i] = ramp01(sc.color.Num(r), p.vLo, p.vHi)
			}
			if p.size != nil && sc.size.Len() > 0 {
				// Area follows the value, so the radius follows its root:
				// from two thirds of the plain radius to two and a half.
				t := float64(ramp01(sc.size.Num(r), sLo, sHi))
				p.size[i] = float32(math.Sqrt(0.45 + t*(6.25-0.45)))
			}
		}
	}
	return p
}

// ramp01 places v between lo and hi, 0 for a value that is missing and the
// middle where all are the same.
func ramp01(v, lo, hi float64) float32 {
	if math.IsNaN(v) {
		return 0
	}
	if hi <= lo {
		return 0.5
	}
	return float32((v - lo) / (hi - lo))
}

// positions3 finds a frame's three position columns: the named ones, and for
// each unnamed one the next numeric column no other channel names.
func positions3(fr data.Frame, ch channels3) ([3]data.Field, bool) {
	var out [3]data.Field
	named := [3]string{ch.x, ch.y, ch.z}
	taken := map[string]bool{ch.x: true, ch.y: true, ch.z: true, ch.color: true, ch.size: true}
	free := fr.NumberFields()
	for a, name := range named {
		if name != "" {
			f, ok := fr.Field(name)
			if !ok {
				return out, false
			}
			out[a] = f
			continue
		}
		for len(free) > 0 && taken[free[0].Name] {
			free = free[1:]
		}
		if len(free) == 0 {
			return out, false
		}
		out[a], free = free[0], free[1:]
	}
	return out, true
}

// fitBox pads the ranges and fits the scene box round them.
func (p *points3) fitBox(equal bool) {
	longest := 0.0
	for a := range p.lo {
		if p.lo[a] > p.hi[a] {
			p.lo[a], p.hi[a] = 0, 1
		}
		pad := (p.hi[a] - p.lo[a]) * scatterPad
		if pad == 0 {
			// One value on an axis is a plane in the middle of a small range.
			pad = math.Max(math.Abs(p.lo[a])*scatterPad, 0.5)
		}
		p.lo[a], p.hi[a] = p.lo[a]-pad, p.hi[a]+pad
		longest = math.Max(longest, p.hi[a]-p.lo[a])
	}
	for a := range p.lo {
		span := p.hi[a] - p.lo[a]
		if equal {
			p.scale[a], p.half[a] = 2/longest, span/longest
		} else {
			p.scale[a], p.half[a] = 2/span, 1
		}
	}
}
