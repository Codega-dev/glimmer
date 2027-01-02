package inputs

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// countedLeaf is a fixed-size widget that counts how often it is measured. A
// forgetful one also makes every container around it measure afresh each time.
type countedLeaf struct {
	*core.BaseWidget
	size      render.Size
	measures  int
	forgetful bool
}

func newCountedLeaf(id string, w, h int) *countedLeaf {
	l := &countedLeaf{BaseWidget: core.NewBaseWidget(id), size: render.Size{W: w, H: h}}
	l.SetSelf(l)
	return l
}

func (l *countedLeaf) Measure(c render.Constraints) render.Size {
	l.measures++
	if l.forgetful {
		core.ForgetMeasures()
	}
	return l.ClampToHints(l.size, c)
}

func plainStack(id string, l core.Layout, kids ...core.Widget) *Container {
	c := NewContainer(id)
	c.SetVariant(theme.ContainerPlain)
	c.SetLayout(l)
	for _, k := range kids {
		c.AddChild(k)
	}
	return c
}

func layoutRoot(root core.Widget, w, h int) {
	root.Measure(render.Constraints{MaxW: w, MaxH: h})
	root.Layout(render.Rect{W: w, H: h})
}

// A scroll step measures each widget in the content once for every width it is
// offered, however many containers are above it: the step's own layout, the frame's
// layout pass and the draw all ask, and only the first is answered by measuring.
func TestContainer_ScrollStepMeasuresContentOnce(t *testing.T) {
	leaf := newCountedLeaf("leaf", 50, 40)
	var content core.Widget = leaf
	for i := range 6 {
		content = plainStack(fmt.Sprintf("level%d", i), layout.NewVerticalLayout(0), content)
	}
	scroll := plainStack("scroll", layout.NewVerticalLayout(0), content, newCountedLeaf("tail", 50, 900))
	scroll.OverflowY = OverflowAuto
	scroll.SetStretch(1, 1)
	root := plainStack("root", layout.NewVerticalLayout(0), scroll)
	s := canvas.NewCPUSurface(200, 100)
	layoutRoot(root, 200, 100)
	root.Draw(s)

	leaf.measures = 0
	if _, rest := scroll.ScrollBy(0, 10); rest != 0 {
		t.Fatalf("the container did not scroll: %d left", rest)
	}
	layoutRoot(root, 200, 100)
	root.Draw(s)
	if got := leaf.Bounds().Y; got != -10 {
		t.Errorf("leaf at y=%d after scrolling 10, want -10", got)
	}
	// The innermost container measures its child, then its layout asks once more to
	// place it: a leaf has no memory of its own.
	if leaf.measures > 4 {
		t.Errorf("a scroll step measured the leaf %d times, want at most 4", leaf.measures)
	}
}

// Whatever changes the size of something deep inside a scrolled container reaches
// the container's content extent and the place of what follows.
func TestContainer_ChangedContentIsMeasuredAgain(t *testing.T) {
	const line = "a line that is long enough to wrap when the column is narrow "
	for _, c := range []struct {
		name   string
		change func(card *Container, label *Label, extra *countedLeaf)
	}{
		{"text", func(_ *Container, l *Label, _ *countedLeaf) { l.SetText(strings.Repeat(line, 5)) }},
		{"a raw field and a repaint", func(_ *Container, l *Label, _ *countedLeaf) {
			l.Text = strings.Repeat(line, 5)
			l.Repaint()
		}},
		{"a child added", func(card *Container, _ *Label, _ *countedLeaf) { card.AddChild(newCountedLeaf("new", 10, 70)) }},
		{"a child shown", func(_ *Container, _ *Label, x *countedLeaf) { x.SetVisible(true) }},
		{"a minimum", func(_ *Container, l *Label, _ *countedLeaf) { l.SetMinSize(0, 200) }},
		{"padding", func(card *Container, _ *Label, _ *countedLeaf) {
			card.SetStyle(&render.Style{Padding: render.Box{Top: 30, Bottom: 30}})
		}},
		{"the variant", func(card *Container, _ *Label, _ *countedLeaf) { card.SetVariant(theme.ContainerOutlined) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			label := NewLabel("label", line)
			label.Wrap = true
			extra := newCountedLeaf("extra", 10, 60)
			extra.SetVisible(false)
			card := plainStack("card", layout.NewVerticalLayout(0), label, extra)
			next := newCountedLeaf("next", 10, 500)
			scroll := plainStack("scroll", layout.NewVerticalLayout(0),
				plainStack("outer", layout.NewVerticalLayout(0), card), next)
			scroll.OverflowY = OverflowAuto
			layoutRoot(scroll, 200, 100)
			nextY, extent := next.Bounds().Y, scroll.lastContent.H

			c.change(card, label, extra)
			layoutRoot(scroll, 200, 100)
			grown := next.Bounds().Y - nextY
			if grown <= 0 {
				t.Fatalf("what follows did not move down (y %d, was %d)", next.Bounds().Y, nextY)
			}
			if got := scroll.lastContent.H - extent; got != grown {
				t.Errorf("the scrolled content grew by %d, what follows moved by %d", got, grown)
			}
		})
	}
}

// Measure publishes a minimum that belongs to the constraints it was asked about, so
// an answer from memory brings its own minimum back.
func TestContainer_RememberedMeasurePublishesItsMinimum(t *testing.T) {
	field := NewTextInput("field")
	field.SetHelperText(strings.Repeat("a long hint that needs many rows in a narrow field ", 4))
	field.SetStretch(1, 0)
	c := plainStack("c", layout.NewVerticalLayout(0), field)

	wide := c.Measure(render.Constraints{MaxW: 900})
	wideMin := c.Hints.Min
	c.Measure(render.Constraints{MaxW: 150})
	if c.Hints.Min.H <= wideMin.H {
		t.Fatalf("the narrow minimum %v is not taller than the wide one %v: the test shows nothing", c.Hints.Min, wideMin)
	}
	if got := c.Measure(render.Constraints{MaxW: 900}); got != wide || c.Hints.Min != wideMin {
		t.Errorf("asked again: size %v, minimum %v; want %v, %v", got, c.Hints.Min, wide, wideMin)
	}
	c.SetMinSize(0, wideMin.H+100)
	c.Measure(render.Constraints{MaxW: 900})
	if c.Hints.Min.H != wideMin.H+100 {
		t.Errorf("a minimum the owner set gave %d, want %d", c.Hints.Min.H, wideMin.H+100)
	}
}

// Random trees through random changes come out the same, widget for widget, as the
// same trees in which nothing is ever remembered. Rectangles are what is compared: the
// minimum a leaf last published depends on which constraints it was asked about last.
func TestContainer_RememberingChangesNoLayout(t *testing.T) {
	for seed := range int64(40) {
		got, want := randomLayouts(seed, false), randomLayouts(seed, true)
		for i := range want {
			for j := range want[i] {
				if got[i][j] != want[i][j] {
					t.Errorf("seed %d, step %d: remembered\n%s\nmeasured afresh\n%s", seed, i, got[i][j], want[i][j])
				}
			}
		}
	}
}

// randomLayouts builds the tree of a seed, takes it through the seed's changes and
// returns where every widget was after each. forgetful trees remember no measurement.
func randomLayouts(seed int64, forgetful bool) [][]string {
	r := rand.New(rand.NewSource(seed))
	n := 0
	id := func(kind string) string { n++; return fmt.Sprintf("%s%d", kind, n) }
	var labels []*Label
	var boxes []*Container
	var build func(depth int) core.Widget
	build = func(depth int) core.Widget {
		if depth == 0 || r.Intn(4) == 0 {
			switch r.Intn(5) {
			case 3:
				return newFillLeaf(id("fill"))
			case 4:
				p := NewImage(id("picture"), nil)
				p.AspectRatio = 1.5
				return p
			case 0:
				f := NewTextInput(id("field"))
				f.SetHelperText(strings.Repeat("some help ", r.Intn(12)))
				f.SetStretch(r.Intn(2), 0)
				return f
			case 1:
				return newCountedLeaf(id("leaf"), 10+r.Intn(60), 5+r.Intn(30))
			}
			l := NewLabel(id("label"), strings.Repeat("some words ", 1+r.Intn(12)))
			l.Wrap = r.Intn(3) > 0
			l.SetStretch(r.Intn(2), 0)
			labels = append(labels, l)
			return l
		}
		var l core.Layout
		switch r.Intn(5) {
		case 0, 1:
			l = layout.NewVerticalLayout(r.Intn(6))
		case 2, 3:
			l = layout.NewHorizontalLayout(r.Intn(6))
		default:
			l = layout.NewWrapLayout(3, 3)
		}
		rest := newCountedLeaf(id("rest"), 0, 0)
		rest.forgetful = forgetful
		c := plainStack(id("box"), l, rest)
		c.SetVariant([]theme.ContainerVariant{theme.ContainerPlain, theme.ContainerOutlined}[r.Intn(2)])
		c.SetStretch(r.Intn(2), r.Intn(2))
		switch r.Intn(8) {
		case 0, 1:
			c.OverflowY = OverflowAuto
		case 2:
			c.OverflowX = OverflowAuto
		case 3:
			c.SetFixedSize(0, 60+r.Intn(100))
		}
		boxes = append(boxes, c)
		for range 1 + r.Intn(3) {
			c.AddChild(build(depth - 1))
		}
		return c
	}
	scroll := plainStack("scroll", layout.NewVerticalLayout(4), build(4), build(4), build(3))
	scroll.OverflowY = OverflowAuto
	scroll.SetStretch(1, 1)
	boxes = append(boxes, scroll)
	rest := newCountedLeaf("rest", 0, 0)
	rest.forgetful = forgetful
	root := plainStack("root", layout.NewVerticalLayout(0), rest, scroll)

	w, h := 400, 200
	s := canvas.NewCPUSurface(400, 200)
	var out [][]string
	for range 14 {
		layoutRoot(root, w, h)
		root.Draw(s)
		var places []string
		var walk func(core.Widget)
		walk = func(w core.Widget) {
			places = append(places, fmt.Sprintf("%s %v", w.ID(), w.Bounds()))
			for _, k := range w.Children() {
				walk(k)
			}
		}
		walk(root)
		out = append(out, places)

		box := boxes[r.Intn(len(boxes))]
		switch op := r.Intn(8); {
		case op == 0 && len(labels) > 0:
			labels[r.Intn(len(labels))].SetText(strings.Repeat("new words ", 1+r.Intn(20)))
		case op == 1:
			box.SetVisible(!box.IsVisible())
		case op == 2:
			box.SetMinSize(r.Intn(80), r.Intn(80))
		case op == 3:
			box.AddChild(newCountedLeaf(id("leaf"), 20, 10+r.Intn(40)))
		case op == 4:
			w = 150 + r.Intn(250)
		case op == 5:
			box.ScrollBy(0, r.Intn(30))
		default:
			scroll.ScrollBy(0, r.Intn(80)-20)
		}
	}
	return out
}

// tryer shows its long text where it fits and its short one elsewhere, writing the
// label's field for each try as a widget does that must not mark itself every frame.
type tryer struct {
	*Container
	label *Label
	after func()
}

func (w *tryer) Measure(c render.Constraints) render.Size {
	w.label.Text = "a text too long for a narrow place"
	w.after()
	if sz := w.Container.Measure(c); sz.W <= 60 {
		return sz
	}
	w.label.Text = "short"
	w.after()
	return w.Container.Measure(c)
}

// A widget that tries arrangements by writing plain fields gets the size of each when
// it says so with ForgetMeasures, and marks no frame.
func TestContainer_ForgetMeasuresBetweenTries(t *testing.T) {
	label := NewLabel("label", "")
	w := &tryer{Container: plainStack("box", layout.NewVerticalLayout(0), label), label: label, after: core.ForgetMeasures}
	gen := core.FrameGeneration()
	got := w.Measure(render.Constraints{MaxW: 500})
	if want := label.Measure(render.Constraints{}).W; got.W != want {
		t.Errorf("measured %d wide, want the short text's %d", got.W, want)
	}
	if core.FrameGeneration() != gen {
		t.Error("measuring marked the frame")
	}
}
