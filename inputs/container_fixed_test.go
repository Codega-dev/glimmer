package inputs_test

// Tests for a fixed-size Container (Plan 707): SetFixedSize keeps exactly
// that size, an axis left at Overflow Default clips and scrolls content that
// is larger (with no gutter while it fits), and an explicit Overflow wins.

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

const fixedCaption = "Recent activity for this workspace, newest first. Older items are archived after 30 days."

// useLightTheme installs the Light theme and restores whatever was active.
func useLightTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// newFixedActivityBox is the fixed 240 x 140 Outlined box: a wrapping caption
// and six Body rows with the history icon, taller together than the box.
func newFixedActivityBox() *inputs.Container {
	box := inputs.NewContainer("box")
	box.SetVariant(theme.ContainerOutlined)
	box.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	box.SetFixedSize(240, 140)
	caption := inputs.NewLabel("box.caption", fixedCaption)
	caption.Truncate = inputs.TruncateWrap
	box.AddChild(caption)
	for _, text := range []string{"Report exported", "Member invited", "Ticket closed", "Board renamed", "Filter saved", "Comment added"} {
		row := inputs.NewLabel("box."+text, text)
		row.Typography = theme.UITextStyleBody
		row.IconName = theme.IconHistory
		box.AddChild(row)
	}
	return box
}

// newNeighbour is an Outlined box holding one label, fixed to w wide.
func newNeighbour(id string, w int) *inputs.Container {
	c := inputs.NewContainer(id)
	c.SetVariant(theme.ContainerOutlined)
	c.SetLayout(layout.NewVerticalLayout(0))
	c.SetFixedSize(w, 0)
	c.AddChild(inputs.NewLabel(id+".label", id))
	return c
}

// layoutTwice measures and lays w out at width wd twice, as a host does on
// consecutive frames, and returns its measured height.
func layoutTwice(w core.Widget, wd int) int {
	h := 0
	for range 2 {
		h = w.Measure(render.Constraints{MaxW: wd}).H
		w.Layout(render.Rect{X: 0, Y: 0, W: wd, H: h})
	}
	return h
}

func drawCPU(w core.Widget, wd, ht int) *image.RGBA {
	s := canvas.NewCPUSurface(wd, ht)
	w.Draw(s)
	return s.Image()
}

// minThumbPixels is the fewest thumb pixels that count as a painted bar: a
// thumb is never shorter than 16px, so its interior alone exceeds this.
const minThumbPixels = 16

func barW() int { return theme.Active().Tokens.Space(theme.ScrollbarUnits) }

// thumbTinted reports whether p is the box fill tinted toward Primary, the
// way the scrollbar thumb (Primary at a rest opacity over a clear track)
// paints. Text and icons tint toward a neutral, so they do not match.
func thumbTinted(p, fill, primary color.RGBA) bool {
	d := [3]float64{float64(primary.R) - float64(fill.R), float64(primary.G) - float64(fill.G), float64(primary.B) - float64(fill.B)}
	q := [3]float64{float64(p.R) - float64(fill.R), float64(p.G) - float64(fill.G), float64(p.B) - float64(fill.B)}
	dd, qd := 0.0, 0.0
	for i := range d {
		dd += d[i] * d[i]
		qd += q[i] * d[i]
	}
	if dd == 0 {
		return false
	}
	// The thumb's interior is Primary at the rest opacity over the fill.
	a := qd / dd
	if a < render.ScrollbarThumbRestOpacity-0.05 || a > render.ScrollbarThumbRestOpacity+0.05 {
		return false
	}
	for i := range d {
		if r := q[i] - a*d[i]; r > 3 || r < -3 {
			return false
		}
	}
	return true
}

// countThumb counts thumb-tinted pixels in rect r of img.
func countThumb(img *image.RGBA, box *inputs.Container, r image.Rectangle) int {
	fill, primary := box.EffectiveFill(), theme.Active().Tokens.Primary
	n := 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if thumbTinted(img.RGBAAt(x, y), fill, primary) {
				n++
			}
		}
	}
	return n
}

// gutterPixels counts thumb pixels in the box's vertical gutter: the barW
// strip just inside its right padding.
func gutterPixels(img *image.RGBA, box *inputs.Container) int {
	b, pad := box.Bounds(), box.EffectivePadding()
	return countThumb(img, box, image.Rect(b.Right()-pad.Right-barW(), b.Y+pad.Top, b.Right()-pad.Right, b.Bottom()-pad.Bottom))
}

// hGutterPixels counts thumb pixels in the box's horizontal gutter: the barW
// rows just inside its bottom padding.
func hGutterPixels(img *image.RGBA, box *inputs.Container) int {
	b, pad := box.Bounds(), box.EffectivePadding()
	return countThumb(img, box, image.Rect(b.X+pad.Left, b.Bottom()-pad.Bottom-barW(), b.Right()-pad.Right, b.Bottom()-pad.Bottom))
}

// paintedBelow counts non-transparent pixels on rows y0..img bottom across
// the box's width.
func paintedBelow(img *image.RGBA, x0, x1, y0 int) int {
	n := 0
	for y := y0; y < img.Bounds().Dy(); y++ {
		for x := x0; x < x1; x++ {
			if img.RGBAAt(x, y) != (color.RGBA{}) {
				n++
			}
		}
	}
	return n
}

// checkRowsNatural fails when a box child was laid out at anything but its
// natural height at the width it got.
func checkRowsNatural(t *testing.T, box *inputs.Container) {
	t.Helper()
	for _, ch := range box.Children() {
		b := ch.Bounds()
		if want := ch.Measure(render.Constraints{MaxW: b.W}).H; b.H != want {
			t.Errorf("child %s laid out %d tall, want its natural %d (crushed)", ch.ID(), b.H, want)
		}
	}
}

// contentHeight is the box's content height plus padding at its inner width.
func contentHeight(box *inputs.Container) int {
	pad := box.EffectivePadding()
	inner := render.Constraints{MaxW: 240 - pad.Left - pad.Right}
	return box.LayoutEngine().Measure(box.LayoutInputs(), inner).H + pad.Top + pad.Bottom
}

func TestFixedBoxInRow(t *testing.T) {
	useLightTheme(t)
	gap := theme.Active().Tokens.Space(theme.GapUnitDefault)
	box := newFixedActivityBox()
	if h := contentHeight(box); h <= 140 {
		t.Fatalf("premise: content height %d, want taller than the 140px box", h)
	}
	beside := newNeighbour("Beside", 150)
	below := newNeighbour("Below", 0)
	row := inputs.NewContainer("row")
	row.SetVariant(theme.ContainerPlain)
	row.SetLayout(layout.NewHorizontalLayout(gap))
	row.AddChild(box)
	row.AddChild(beside)
	col := inputs.NewContainer("col")
	col.SetVariant(theme.ContainerPlain)
	col.SetLayout(layout.NewVerticalLayout(gap))
	col.AddChild(row)
	col.AddChild(below)

	colW := 240 + gap + 150
	colH := layoutTwice(col, colW)

	if got := box.Measure(render.Constraints{MaxW: colW}); got != (render.Size{W: 240, H: 140}) {
		t.Errorf("box Measure = %v, want 240x140", got)
	}
	if b := box.Bounds(); b.W != 240 || b.H != 140 {
		t.Errorf("box bounds = %v, want 240x140", b)
	}
	if h := row.Bounds().H; h != 140 {
		t.Errorf("row height = %d, want 140", h)
	}
	if h := beside.Bounds().H; h != 140 {
		t.Errorf("Beside height = %d, want 140 (stretched to the row, not to the content)", h)
	}
	if got, want := below.Bounds().Y, row.Bounds().Bottom()+gap; got != want {
		t.Errorf("Below Y = %d, want row bottom + gap = %d", got, want)
	}
	if !box.ScrollsY() {
		t.Error("box.ScrollsY() = false, want true (fixed height, Overflow Default)")
	}
	checkRowsNatural(t, box)

	img := drawCPU(col, colW, colH)
	if n := gutterPixels(img, box); n < minThumbPixels {
		t.Errorf("%d scrollbar pixels in the box's gutter, want a painted thumb (>= %d)", n, minThumbPixels)
	}

	box.ScrollTo(0, 1<<20)
	if _, y := box.ScrollOffset(); y <= 0 {
		t.Errorf("offset after ScrollTo(0, 1<<20) = %d, want > 0", y)
	}
	img = drawCPU(col, colW, colH)
	if n := gutterPixels(img, box); n < minThumbPixels {
		t.Errorf("%d scrollbar pixels in the gutter after scrolling to the end, want a painted thumb", n)
	}
}

func TestFixedBoxInColumn(t *testing.T) {
	useLightTheme(t)
	gap := theme.Active().Tokens.Space(theme.GapUnitDefault)
	box := newFixedActivityBox()
	below := newNeighbour("Below", 240)
	vl := layout.NewVerticalLayout(gap)
	vl.CrossAlign = core.AlignStart
	col := inputs.NewContainer("col")
	col.SetVariant(theme.ContainerPlain)
	col.SetLayout(vl)
	col.AddChild(box)
	col.AddChild(below)

	colH := layoutTwice(col, 264)

	if b := box.Bounds(); b.W != 240 || b.H != 140 {
		t.Errorf("box bounds = %v, want 240x140", b)
	}
	if got, want := below.Bounds().Y, box.Bounds().Bottom()+gap; got != want {
		t.Errorf("Below Y = %d, want box bottom + gap = %d", got, want)
	}
	checkRowsNatural(t, box)
	if n := gutterPixels(drawCPU(col, 264, colH), box); n < minThumbPixels {
		t.Errorf("%d scrollbar pixels in the box's gutter, want a painted thumb (>= %d)", n, minThumbPixels)
	}
}

func TestFixedBoxExplicitOverflowWins(t *testing.T) {
	useLightTheme(t)
	for _, tc := range []struct {
		name   string
		mode   inputs.Overflow
		bothXY bool
	}{
		{"hidden", inputs.OverflowHidden, false},
		{"visible", inputs.OverflowVisible, false},
		{"visible both axes", inputs.OverflowVisible, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			box := newFixedActivityBox()
			box.OverflowY = tc.mode
			if tc.bothXY {
				box.OverflowX = tc.mode
			}
			for range 2 {
				if got := box.Measure(render.Constraints{MaxW: 400}); got != (render.Size{W: 240, H: 140}) {
					t.Fatalf("Measure = %v, want 240x140", got)
				}
				box.Layout(render.Rect{X: 0, Y: 0, W: 240, H: 140})
			}
			if box.ScrollsY() {
				t.Error("ScrollsY() = true, want false (an explicit Overflow wins)")
			}
			if got := box.EffectiveOverflowY(); got != tc.mode {
				t.Errorf("EffectiveOverflowY = %v, want %v", got, tc.mode)
			}
			// Laid out in place from the top: the first row at the padding
			// edge, the last past the bottom edge.
			pad := box.EffectivePadding()
			kids := box.Children()
			if y := kids[0].Bounds().Y; y != pad.Top {
				t.Errorf("first child Y = %d, want %d (in place, unscrolled)", y, pad.Top)
			}
			if bot := kids[len(kids)-1].Bounds().Bottom(); bot <= 140 {
				t.Errorf("last child bottom = %d, want past the 140px edge", bot)
			}
			checkRowsNatural(t, box)

			img := drawCPU(box, 240, 260)
			if n := gutterPixels(img, box); n != 0 {
				t.Errorf("%d scrollbar pixels in the gutter, want none", n)
			}
			if n := paintedBelow(img, 0, 240, 140); n != 0 {
				t.Errorf("%d pixels painted below the box, want the overflow clipped", n)
			}
		})
	}
}

func TestFixedBoxThatFitsReservesNoGutter(t *testing.T) {
	useLightTheme(t)
	box := inputs.NewContainer("box")
	box.SetVariant(theme.ContainerOutlined)
	box.SetLayout(layout.NewVerticalLayout(0))
	box.SetFixedSize(240, 140)
	lbl := inputs.NewLabel("short", "Short")
	box.AddChild(lbl)
	if got := box.Measure(render.Constraints{MaxW: 400}); got != (render.Size{W: 240, H: 140}) {
		t.Fatalf("Measure = %v, want 240x140", got)
	}
	box.Layout(render.Rect{X: 0, Y: 0, W: 240, H: 140})

	pad := box.EffectivePadding()
	if got, want := lbl.Bounds().W, 240-pad.Left-pad.Right; got != want {
		t.Errorf("label width = %d, want the inner width %d (no gutter taken)", got, want)
	}
	img := drawCPU(box, 240, 140)
	if n := gutterPixels(img, box); n != 0 {
		t.Errorf("%d scrollbar pixels in the vertical gutter, want none", n)
	}
	if n := hGutterPixels(img, box); n != 0 {
		t.Errorf("%d scrollbar pixels in the horizontal gutter, want none", n)
	}
}

func TestFixedWidthWrapsInsteadOfScrolling(t *testing.T) {
	useLightTheme(t)
	box := inputs.NewContainer("box")
	box.SetVariant(theme.ContainerOutlined)
	box.SetLayout(layout.NewVerticalLayout(0))
	box.SetFixedSize(240, 0)
	lbl := inputs.NewLabel("caption", fixedCaption)
	lbl.Truncate = inputs.TruncateWrap
	box.AddChild(lbl)

	pad := box.EffectivePadding()
	innerW := 240 - pad.Left - pad.Right
	wrapped := lbl.Measure(render.Constraints{MaxW: innerW}).H
	if one := lbl.Measure(render.Constraints{}).H; wrapped <= one {
		t.Fatalf("premise: caption %d tall at %dpx, want it to wrap (one line is %d)", wrapped, innerW, one)
	}

	h := box.Measure(render.Constraints{MaxW: 400}).H
	if want := wrapped + pad.Top + pad.Bottom; h != want {
		t.Errorf("Measure.H = %d, want wrapped content %d + padding = %d (no gutter)", h, wrapped, want)
	}
	box.Layout(render.Rect{X: 0, Y: 0, W: 240, H: h})
	if w := lbl.Bounds().W; w > innerW {
		t.Errorf("label width = %d, want within the inner width %d (wrapped)", w, innerW)
	}
	if !box.ScrollsX() {
		t.Error("ScrollsX() = false, want true (a fixed width left at Default runs as Auto)")
	}
	if x, _ := box.ScrollOffset(); x != 0 {
		t.Errorf("offset X = %d, want 0", x)
	}
	if n := hGutterPixels(drawCPU(box, 240, h), box); n != 0 {
		t.Errorf("%d scrollbar pixels in the horizontal gutter, want no bar", n)
	}
}

func TestMaxOnlyContainerDoesNotFlip(t *testing.T) {
	useLightTheme(t)
	c := inputs.NewContainer("capped")
	c.SetVariant(theme.ContainerPlain)
	c.SetLayout(layout.NewVerticalLayout(0))
	c.SetMaxSize(0, 100)
	for i := 0; i < 4; i++ {
		row := core.NewBaseWidget("row")
		row.SetFixedSize(100, 40) // floors sum to 160, past the 100 cap
		c.AddChild(row)
	}
	type pass struct {
		mode  inputs.Overflow
		h     int
		minH  int
		scrol bool
	}
	var first pass
	for i := 0; i < 3; i++ {
		h := c.Measure(render.Constraints{MaxW: 200}).H
		c.Layout(render.Rect{X: 0, Y: 0, W: 200, H: h})
		got := pass{c.EffectiveOverflowY(), h, c.Base().Hints.Min.H, c.ScrollsY()}
		if i == 0 {
			first = got
			if got.h != 100 {
				t.Errorf("pass 0: height = %d, want 100 (the Max)", got.h)
			}
			if got.mode != inputs.OverflowVisible {
				t.Errorf("pass 0: effective Y = %v, want Visible (max-only is not fixed)", got.mode)
			}
			continue
		}
		if got != first {
			t.Errorf("pass %d = %+v, want the same as pass 0 %+v", i, got, first)
		}
	}
}

func TestEffectiveOverflow(t *testing.T) {
	for want, o := range []inputs.Overflow{inputs.OverflowVisible, inputs.OverflowHidden, inputs.OverflowAuto, inputs.OverflowScroll, inputs.OverflowDefault} {
		if int(o) != want {
			t.Errorf("Overflow ordinal %v = %d, want %d", o, int(o), want)
		}
	}

	c := inputs.NewContainer("c")
	if c.OverflowX != inputs.OverflowDefault || c.OverflowY != inputs.OverflowDefault {
		t.Errorf("fresh fields = %v/%v, want Default/Default", c.OverflowX, c.OverflowY)
	}
	if x, y := c.EffectiveOverflowX(), c.EffectiveOverflowY(); x != inputs.OverflowVisible || y != inputs.OverflowVisible {
		t.Errorf("fresh effective = %v/%v, want Visible/Visible", x, y)
	}

	c.SetFixedSize(0, 50)
	if x, y := c.EffectiveOverflowX(), c.EffectiveOverflowY(); x != inputs.OverflowVisible || y != inputs.OverflowAuto {
		t.Errorf("SetFixedSize(0, 50) effective = %v/%v, want Visible/Auto", x, y)
	}

	all := []inputs.Overflow{inputs.OverflowVisible, inputs.OverflowHidden, inputs.OverflowAuto, inputs.OverflowScroll, inputs.OverflowDefault}
	for _, fixed := range []bool{false, true} {
		for _, o := range all {
			c := inputs.NewContainer("c")
			if fixed {
				c.SetFixedSize(80, 50)
			}
			c.OverflowX, c.OverflowY = o, o
			for _, got := range []inputs.Overflow{c.EffectiveOverflowX(), c.EffectiveOverflowY()} {
				if got == inputs.OverflowDefault {
					t.Errorf("fixed=%v field %v: effective returned Default", fixed, o)
				}
				if o != inputs.OverflowDefault && got != o {
					t.Errorf("fixed=%v field %v: effective = %v, want the explicit value", fixed, o, got)
				}
			}
		}
	}
}

func TestContainerOverflowCatalogDefault(t *testing.T) {
	for _, name := range []string{"OverflowX", "OverflowY"} {
		fs, ok := catalog.FieldSpecFor("Container", name)
		if !ok {
			t.Fatalf("Container registers no %s field", name)
		}
		if fs.Default != inputs.OverflowDefault {
			t.Errorf("Container.%s Default = %v, want OverflowDefault", name, fs.Default)
		}
		if len(fs.Options) == 0 || fs.Options[0].Value != inputs.OverflowDefault || fs.Options[0].Label != "Default" {
			t.Errorf("Container.%s options = %+v, want Default first", name, fs.Options)
		}
		if got := fs.Get(inputs.NewContainer("c")); got != inputs.OverflowDefault {
			t.Errorf("Container.%s Get on a fresh container = %v, want the raw Default", name, got)
		}
	}
	for _, f := range []struct{ widget, field string }{
		{"Discussion", "OverflowY"},
	} {
		fs, ok := catalog.FieldSpecFor(f.widget, f.field)
		if !ok {
			t.Fatalf("%s registers no %s field", f.widget, f.field)
		}
		for _, opt := range fs.Options {
			if opt.Value == inputs.OverflowDefault {
				t.Errorf("%s.%s offers Default; only Container and Tree resolve it", f.widget, f.field)
			}
		}
	}
	// Tree.OverflowX now resolves Default too (derived Auto).
	if fs, ok := catalog.FieldSpecFor("Tree", "OverflowX"); !ok {
		t.Fatal("Tree registers no OverflowX field")
	} else {
		if fs.Default != inputs.OverflowDefault {
			t.Errorf("Tree.OverflowX Default = %v, want OverflowDefault", fs.Default)
		}
		found := false
		for _, opt := range fs.Options {
			if opt.Value == inputs.OverflowDefault {
				found = true
			}
		}
		if !found {
			t.Error("Tree.OverflowX does not offer Default")
		}
	}
	// Tree.OverflowY now resolves Default too (height-bounded -> Auto).
	if fs, ok := catalog.FieldSpecFor("Tree", "OverflowY"); !ok {
		t.Fatal("Tree registers no OverflowY field")
	} else {
		if fs.Default != inputs.OverflowDefault {
			t.Errorf("Tree.OverflowY Default = %v, want OverflowDefault", fs.Default)
		}
		found := false
		for _, opt := range fs.Options {
			if opt.Value == inputs.OverflowDefault {
				found = true
			}
		}
		if !found {
			t.Error("Tree.OverflowY does not offer Default")
		}
	}
}
