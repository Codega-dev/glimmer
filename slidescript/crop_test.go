package slidescript

import (
	"math"
	"testing"
)

func near(t *testing.T, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-6 {
		t.Errorf("got %v, want %v", got, want)
	}
}

var chrome = &Crop{Top: 0.09}

func TestParseCropSpec(t *testing.T) {
	for _, tc := range []struct {
		name, spec string
		want       map[string]float64
		clear      bool
	}{
		{name: "empty", spec: ""},
		{name: "none clears", spec: "none", clear: true},
		{name: "none is case-insensitive", spec: "None", clear: true},
		{name: "single side", spec: "top=9%", want: map[string]float64{"top": 0.09}},
		{name: "percent sign optional", spec: "top=9", want: map[string]float64{"top": 0.09}},
		{name: "all four sides", spec: "top=10% right=5% bottom=2.5% left=1%",
			want: map[string]float64{"top": 0.1, "right": 0.05, "bottom": 0.025, "left": 0.01}},
		{name: "explicit zero is kept", spec: "top=0", want: map[string]float64{"top": 0}},
		{name: "unknown attrs ignored", spec: "top=9% middle=4%", want: map[string]float64{"top": 0.09}},
		{name: "negative ignored", spec: "top=-9%"},
		{name: "unparseable ignored", spec: "top=abc"},
		{name: "over-large inset is clamped", spec: "top=140%", want: map[string]float64{"top": MaxCropInset}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, clear := ParseCropSpec(tc.spec)
			eq(t, got, tc.want)
			eq(t, clear, tc.clear)
		})
	}
}

func TestResolveCrop(t *testing.T) {
	for _, tc := range []struct {
		name, deck, slide string
		want              *Crop
	}{
		{"cascades per side", "top=9%", "bottom=4%", &Crop{Top: 0.09, Bottom: 0.04}},
		{"the slide wins on a side it names", "top=9%", "top=15%", &Crop{Top: 0.15}},
		{"explicit zero cancels one side", "top=9% bottom=4%", "top=0", &Crop{Bottom: 0.04}},
		{"none cancels the whole crop", "top=9% bottom=4%", "none", nil},
		{"no spec anywhere", "", "", nil},
		{"every side zeroed", "top=0 left=0", "", nil},
		{"slide zeroes the whole", "top=9%", "top=0", nil},
		{"degenerate height", "", "top=60% bottom=60%", nil},
		{"degenerate width", "", "left=50% right=50%", nil},
	} {
		t.Run(tc.name, func(t *testing.T) { eq(t, ResolveCrop(tc.deck, tc.slide), tc.want) })
	}
}

func TestFormatCrop(t *testing.T) {
	eq(t, FormatCrop(&Crop{Top: 0.09, Bottom: 0.04}), "top=9% bottom=4%")
	eq(t, FormatCrop(&Crop{}), "")
	eq(t, FormatCrop(nil), "")
	c := &Crop{Top: 0.09, Right: 0.025, Bottom: 0.04, Left: 0.01}
	eq(t, ResolveCrop("", FormatCrop(c)), c)
}

func TestFormatCropOverride(t *testing.T) {
	deck := &Crop{Top: 0.09}
	eq(t, FormatCropOverride(&Crop{Top: 0.09, Bottom: 0.04}, deck), "bottom=4%")
	eq(t, FormatCropOverride(&Crop{Bottom: 0.04}, deck), "top=0% bottom=4%")
	eq(t, FormatCropOverride(deck, deck), "")
	eq(t, FormatCropOverride(nil, deck), "none")
	eq(t, FormatCropOverride(nil, nil), "")
	c := &Crop{Bottom: 0.04}
	eq(t, ResolveCrop(FormatCrop(deck), FormatCropOverride(c, deck)), c)
}

func TestCropWith(t *testing.T) {
	eq(t, (*Crop)(nil).With("top", 0.2), &Crop{Top: 0.2})
	eq(t, chrome.With("left", 2), &Crop{Top: 0.09, Left: MaxCropInset})
	eq(t, chrome.With("top", -1), (*Crop)(nil))
	eq(t, chrome, &Crop{Top: 0.09})
}

func TestCropRectAndScale(t *testing.T) {
	r := (&Crop{Top: 0.1, Right: 0.05, Bottom: 0.1, Left: 0.05}).Rect()
	near(t, r.X, 0.05)
	near(t, r.Y, 0.1)
	near(t, r.W, 0.9)
	near(t, r.H, 0.8)
	near(t, chrome.Scale(), 1/0.91)
	if s := (&Crop{0.2, 0.2, 0.2, 0.2}).Scale(); s <= 1 {
		t.Errorf("scale %v", s)
	}
}

func TestCropTransform(t *testing.T) {
	s, dx, dy := chrome.Transform()
	near(t, s, 1/0.91)
	near(t, dy, -0.09*s)      // the trimmed top is pulled off; height fits exactly
	near(t, dx, (1-1/0.91)/2) // width overflows, half on each side
	s, dx, _ = (&Crop{Right: 0.1, Left: 0.1}).Transform()
	near(t, s, 1/0.8)
	near(t, dx, -0.1*s)
}

func TestCropMap(t *testing.T) {
	box := chrome.Map(chrome.Rect())
	near(t, box.Y, 0)
	near(t, box.H, 1)
	near(t, box.X, -(box.W-1)/2)

	r := chrome.Rect()
	centre := chrome.Map(Rect{X: r.X + r.W/2, Y: r.Y + r.H/2})
	near(t, centre.X, 0.5)
	near(t, centre.Y, 0.5)

	before := Rect{0.3, 0.4, 0.2, 0.1}
	after := chrome.Map(before)
	if after.Y >= before.Y || after.H <= before.H {
		t.Errorf("after %+v", after)
	}
	box = (&Crop{0.09, 0.03, 0.02, 0.01}).Map(Rect{0.2, 0.2, 0.3, 0.3})
	near(t, box.W, box.H)

	for _, c := range []*Crop{nil, chrome, {0.09, 0.03, 0.02, 0.01}, {Top: 0.1}} {
		back := c.Unmap(c.Map(before))
		near(t, back.X, before.X)
		near(t, back.Y, before.Y)
		near(t, back.W, before.W)
		near(t, back.H, before.H)
	}
	eq(t, (*Crop)(nil).Map(before), before)
	eq(t, (*Crop)(nil).Unmap(before), before)
}

func TestPercentFraction(t *testing.T) {
	for v, want := range map[string]float64{"62%": 0.62, "62": 0.62, " 5.5%": 0.055, "150px": 1.5, "": 0, "abc": 0, "NaN": 0} {
		near(t, PercentFraction(v), want)
	}
}
