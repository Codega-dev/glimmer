package tests

import (
	"fmt"
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/scenes"
	"github.com/ricochet2200/glimmer/theme"
)

// The scene registry is 400-odd CONFIGURED widget states — a TextInput that has
// a required label, a Tree with columns and a filter bar, an Alert with an
// action and a close button. That is what makes it worth sweeping. The catalog
// smoke test next door drives every registered widget through its lifecycle,
// but it builds each one with its default constructor, and a widget in its
// default state exhibits almost none of the behaviour a bug lives in: a label
// that clips has to have a label, a row that overlaps its neighbour has to have
// rows.
//
// These sweeps assert properties, not appearances. Nothing here knows what any
// particular widget should look like, so nothing here has to be updated when
// one changes — which is the only way a test over 400 states stays affordable.
// What they do know is what the framework promises for all of them, and each
// promise below is a contract written down somewhere else: core.ClampSize's
// hard-floor rule, Measure's freedom from side effects, the stability of a
// widget's child list, and the plain expectation that laying a widget out twice
// at one size settles.

// knownBroken lists the scenes a sweep currently fails on, each with the defect
// it demonstrates. They are filed bugs, not exemptions.
//
// The list is checked in BOTH directions: a scene named here that starts
// passing fails the test just as loudly as one that starts failing. An
// allow-list nobody is forced to prune stops describing the code within a
// month, and then it is worse than no list at all — it hides the regressions it
// was supposed to be tracking.
var knownBroken = map[string]map[string]string{
	// pickerShell subtracts its toolbar and action-bar heights from the space it
	// was given without flooring the remainder at zero, so a picker shorter than
	// its own chrome lays its body out with a negative height. Nothing crashes;
	// the body simply isn't there.
	"resize": {
		"datepicker-static":         "dps-cal gets H:-48 at 40x24",
		"timepicker-static-analog":  "tps-a-clock gets H:-48 at 40x24",
		"timepicker-static-digital": "tps-d-clock gets H:-48 at 40x24",
		"datetimepicker-static":     "dtps-body gets H:-48 at 40x24",
	},
	// diagram/view's chartFigure keeps one chart, for one width. Measured at its
	// natural width and laid out wider, it builds a new chart in each, on every
	// pass, and building one marks the frame: a stretched figure keeps the
	// window drawing.
	"idle": {
		"pie-basic":          chartRebuilt,
		"pie-data":           chartRebuilt,
		"pie-donut":          chartRebuilt,
		"pie-many":           chartRebuilt,
		"pie-tiny":           chartRebuilt,
		"pie-long":           chartRebuilt,
		"xychart-vertical":   chartRebuilt,
		"xychart-horizontal": chartRebuilt,
		"xychart-mixed":      chartRebuilt,
		"xychart-negative":   chartRebuilt,
		"xychart-labels":     chartRebuilt,
		"xychart-range":      chartRebuilt,
		"xychart-outside":    chartRebuilt,
		"sankey-basic":       chartRebuilt,
		"sankey-energy":      chartRebuilt,
		"sankey-settings":    chartRebuilt,
		"sankey-link-colour": chartRebuilt,
		"sankey-cycle":       chartRebuilt,
	},
}

const chartRebuilt = "the chart is rebuilt in Measure and again in Layout when the two widths differ"

// blankByDesign names the scenes whose whole point is that nothing shows: a
// badge with a zero count, a dismissed snackbar, an invisible spacer.
//
// They are not exceptions to the ink sweep, they are its other half. Asserting
// that these paint NOTHING is a real test — a hidden widget that starts drawing
// is a defect the eye catches late and no other test looks for.
var blankByDesign = map[string]bool{
	"badge-count-zero-hidden":  true,
	"snackbar-hidden":          true,
	"spacer-runtime-invisible": true,
}

// sweepSizes returns the sizes a scene is laid out at: its own, half and a
// quarter of it, a deliberately cramped box, and twice its size.
//
// The cramped and quarter cases carry the weight. A widget is designed at its
// natural size and shot at its natural size, so that is the one size everyone
// has already looked at; the interesting question is what it does at a size
// nobody chose, which is what a real layout hands it when a window shrinks or a
// sibling grows.
func sweepSizes(s scenes.Scene) []render.Rect {
	return []render.Rect{
		{W: s.W, H: s.H},
		{W: s.W / 2, H: s.H},
		{W: s.W, H: s.H / 2},
		{W: s.W / 4, H: s.H / 4},
		{W: 40, H: 24},
		{W: s.W * 2, H: s.H * 2},
	}
}

// TestSceneSweep_ResizeHoldsEveryState lays every scene out across a range of
// sizes and asserts nothing in the tree comes out inverted or absurd. Resizing
// is where layout bugs live, and it is the one thing no screenshot ever shows:
// a shot is taken at one size.
func TestSceneSweep_ResizeHoldsEveryState(t *testing.T) {
	sweep(t, "resize", func(s scenes.Scene) []string {
		w := build(s)
		var out []string
		for _, r := range sweepSizes(s) {
			w.Layout(r)
			out = append(out, saneBoundsProblems(w, r)...)
		}
		return out
	})
}

// TestSceneSweep_MeasureRespectsItsOwnMinimum checks the hard-floor rule
// core.ClampSize documents: a widget's Hints.Min beats the constraint, so a
// parent squeezing a child never gets back a size below what the child says it
// needs to stay legible. The whole shrinking story rests on it — a widget that
// quietly reports less than its minimum leaves every layout above it believing
// the squeeze succeeded.
func TestSceneSweep_MeasureRespectsItsOwnMinimum(t *testing.T) {
	tight := render.Constraints{MaxW: 1, MaxH: 1}
	sweep(t, "measure-min", func(s scenes.Scene) []string {
		w := build(s)
		got := w.Measure(tight)
		min := w.Base().Hints.Min
		var out []string
		if min.W > 0 && got.W < min.W {
			out = append(out, fmt.Sprintf("Measure under a 1px constraint returned width %d, below the widget's own minimum %d", got.W, min.W))
		}
		if min.H > 0 && got.H < min.H {
			out = append(out, fmt.Sprintf("Measure under a 1px constraint returned height %d, below the widget's own minimum %d", got.H, min.H))
		}
		return out
	})
}

// TestSceneSweep_MeasureIsFreeOfSideEffects measures twice at one constraint and
// requires the same answer. Measure is asked speculatively — layouts call it on
// candidates they may not use, several times per frame — so a Measure that
// mutates as it goes makes the result depend on how many times a parent
// happened to ask.
func TestSceneSweep_MeasureIsFreeOfSideEffects(t *testing.T) {
	sweep(t, "measure-pure", func(s scenes.Scene) []string {
		w := build(s)
		c := render.Constraints{MaxW: s.W, MaxH: s.H}
		first := w.Measure(c)
		if second := w.Measure(c); first != second {
			return []string{fmt.Sprintf("Measure(%+v) returned %+v then %+v — measuring changed the widget", c, first, second)}
		}
		return nil
	})
}

// TestSceneSweep_LayoutSettles lays a scene out twice at one size and requires
// every widget to land in the same place both times.
//
// A layout that moves on the second pass never stops moving: the same widget is
// laid out repeatedly in a real frame — a scroll container measuring its
// content, a splitter settling, a parent reacting to a child's new hints — and
// each pass would shift it again. On screen that reads as drift or a shimmer,
// and a test that lays out once cannot see it.
//
// Widgets are matched by identity rather than by position in the walk, so a
// parent handing its children back in a new order is reported by the test that
// is actually about ordering instead of showing up here as movement.
func TestSceneSweep_LayoutSettles(t *testing.T) {
	sweep(t, "settles", func(s scenes.Scene) []string {
		w := build(s)
		r := render.Rect{W: s.W, H: s.H}
		w.Layout(r)
		first := placements(w)
		w.Layout(r)
		second := placements(w)

		if len(first) != len(second) {
			return []string{fmt.Sprintf("the tree changed shape between two layouts at one size: %d widgets then %d", len(first), len(second))}
		}
		var out []string
		for id, was := range first {
			now, still := second[id]
			switch {
			case !still:
				out = append(out, fmt.Sprintf("laying out twice at %+v dropped %s", r, id))
			case was != now:
				out = append(out, fmt.Sprintf("laying out twice at %+v moved %s: %+v then %+v", r, id, was, now))
			}
			if len(out) > 4 {
				break
			}
		}
		return out
	})
}

// TestSceneSweep_ChildOrderIsStable calls Children() repeatedly on a settled
// tree, with no layout in between, and requires the same order every time.
//
// A parent that builds its child list by ranging a map hands back a different
// order on every call, because Go randomises map iteration. That is not
// cosmetic: the child list IS the paint order, so overlapping children swap
// z-order between frames; it is the hit-test order, so which of two overlapping
// widgets receives a click is a coin flip; and it is the focus order, so tab
// moves through the widget differently every time. Tree did exactly this until
// its cell cache was walked row by row instead of by map iteration.
func TestSceneSweep_ChildOrderIsStable(t *testing.T) {
	const repeats = 20
	sweep(t, "child-order", func(s scenes.Scene) []string {
		w := build(s)
		w.Layout(render.Rect{W: s.W, H: s.H})
		var out []string
		var walk func(x core.Widget, depth int)
		walk = func(x core.Widget, depth int) {
			if x == nil || depth > maxDepth || len(out) > 0 {
				return
			}
			base := childIDs(x)
			for i := 0; i < repeats; i++ {
				if !sameIDs(base, childIDs(x)) {
					out = append(out, fmt.Sprintf("%s hands back its children in a different order each call — paint, hit-test and focus order are all a coin flip", x.ID()))
					return
				}
			}
			for _, c := range x.Children() {
				walk(c, depth+1)
			}
		}
		walk(w, 0)
		return out
	})
}

// TestSceneSweep_DrawsWithoutPanicking paints every scene onto a CPU surface at
// several sizes. This is the sweep that reaches the Draw methods, the
// least-covered code in the framework and the hardest to reach any other way —
// there is no GPU and no frame loop here, so the pixels are ready the moment
// Draw returns.
//
// It asserts no panic rather than any particular pixel. What a widget should
// look like is a judgement and there are hundreds of them; that a widget can be
// painted at a size nobody has looked at is a fact, and the cramped sizes are
// where a Draw that assumed its natural geometry divides by zero or indexes off
// the end of a row.
func TestSceneSweep_DrawsWithoutPanicking(t *testing.T) {
	sweep(t, "draw", func(s scenes.Scene) []string {
		w := build(s)
		var out []string
		for _, r := range sweepSizes(s)[:4] {
			if r.W <= 0 || r.H <= 0 {
				continue
			}
			w.Layout(r)
			if _, _, drew := paintScene(w, r); !drew {
				out = append(out, fmt.Sprintf("Draw at %dx%d panicked", r.W, r.H))
			}
		}
		return out
	})
}

// TestSceneSweep_PaintsWhatItShould requires each scene to put ink on the
// surface at its own size — and requires the deliberately blank ones not to.
//
// A widget that renders nothing is the rendering failure that raises nothing:
// no panic, no error, no wrong colour, just an empty rectangle where a control
// should be. It is what a missing theme produces, and a shot harness hides it
// by writing a plausible-looking blank PNG that nobody opens.
func TestSceneSweep_PaintsWhatItShould(t *testing.T) {
	sweep(t, "ink", func(s scenes.Scene) []string {
		w := build(s)
		r := render.Rect{W: s.W, H: s.H}
		w.Layout(r)
		surf, bg, drew := paintScene(w, r)
		if !drew {
			return nil // the draw sweep reports the panic
		}
		switch inked := hasInk(surf, bg); {
		case blankByDesign[s.Name] && inked:
			return []string{"this scene exists to show nothing, and it painted something"}
		case !blankByDesign[s.Name] && !inked:
			return []string{fmt.Sprintf("drew nothing but the background at %dx%d", s.W, s.H)}
		}
		return nil
	})
}

// --- the sweep harness -------------------------------------------------------

const maxDepth = 64

// sweep runs check over every scene and reconciles the result against
// knownBroken[group].
//
// A check reports problems by RETURNING them rather than by failing a *T, which
// is what lets the harness decide what a failure means: for a scene listed as
// broken the problems become a log line, and for one that isn't they become
// errors. A panic is caught and reported as a problem, so a single scene that
// blows up doesn't take the other four hundred with it.
func sweep(t *testing.T, group string, check func(scenes.Scene) []string) {
	t.Helper()
	known := knownBroken[group]
	covered := sweepScenes()
	if len(covered) == 0 {
		t.Skipf("%s=%q matches no scene", sceneFilterEnv, sceneFilter())
	}
	for _, s := range covered {
		s := s
		t.Run(s.Name, func(t *testing.T) {
			problems := runCheck(s, check)
			defect, expected := known[s.Name]
			if !expected {
				for _, p := range problems {
					t.Error(p)
				}
				return
			}
			if len(problems) == 0 {
				t.Errorf("listed as broken (%q) but it passes now — delete the entry", defect)
				return
			}
			// The live problems are logged alongside the stored description,
			// not instead of it. The description is what someone wrote when
			// they filed it; the problems are what the code does today, and
			// when those two drift apart the entry has stopped describing the
			// defect it names.
			t.Logf("known defect: %s\n  %s", defect, strings.Join(problems, "\n  "))
		})
	}
	// The both-directions check asks the REGISTRY, not the covered set. A
	// filtered run reaches only some of the entries, and "this sweep didn't run
	// it" is not the same claim as "this scene is gone" — reading the covered
	// set here would turn every narrowed sweep into a false failure over scenes
	// that are still right there.
	registry := map[string]bool{}
	for _, s := range scenes.All() {
		registry[s.Name] = true
	}
	for name := range known {
		if !registry[name] {
			t.Errorf("knownBroken[%q] names %q, which is no longer a scene", group, name)
		}
	}
}

func runCheck(s scenes.Scene, check func(scenes.Scene) []string) (problems []string) {
	defer func() {
		if r := recover(); r != nil {
			problems = append(problems, fmt.Sprintf("panicked: %v", r))
		}
	}()
	return check(s)
}

// build constructs a scene. A nil widget panics rather than returning, so
// runCheck reports it as that scene's problem and the sweep carries on.
func build(s scenes.Scene) core.Widget {
	w := s.Make()
	if w == nil {
		panic("scene built no widget")
	}
	return w
}

// saneBoundsProblems walks the laid-out tree for bounds that can't be right at
// any size.
//
// Containment is deliberately NOT asserted. A scroll viewport positions its
// content outside itself on purpose and clips on the way out, and so do menus,
// dropdowns, and anything that paints above the tree — an assertion that every
// child sits inside its parent would fail on correct code, and a sweep that
// cries wolf over hundreds of states gets switched off. Negative and absurd
// dimensions are wrong for everyone.
func saneBoundsProblems(root core.Widget, r render.Rect) []string {
	const absurd = 1 << 20
	var out []string
	var walk func(w core.Widget, depth int)
	walk = func(w core.Widget, depth int) {
		if w == nil || depth > maxDepth || len(out) > 4 {
			return
		}
		b := w.Bounds()
		switch {
		case b.W < 0 || b.H < 0:
			out = append(out, fmt.Sprintf("Layout(%+v): %s got negative bounds %+v", r, w.ID(), b))
		case b.W > absurd || b.H > absurd:
			out = append(out, fmt.Sprintf("Layout(%+v): %s got bounds %+v, past any real surface", r, w.ID(), b))
		}
		for _, c := range w.Children() {
			walk(c, depth+1)
		}
	}
	walk(root, 0)
	return out
}

// placements records where every widget in the tree landed, keyed by id. Two
// widgets sharing an id collapse to one entry, which costs nothing here: the
// question is whether anything moved, and a duplicated id that moves still
// shows up.
func placements(root core.Widget) map[string]render.Rect {
	out := map[string]render.Rect{}
	var walk func(w core.Widget, depth int)
	walk = func(w core.Widget, depth int) {
		if w == nil || depth > maxDepth {
			return
		}
		out[w.ID()] = w.Bounds()
		for _, c := range w.Children() {
			walk(c, depth+1)
		}
	}
	walk(root, 0)
	return out
}

func childIDs(w core.Widget) []string {
	kids := w.Children()
	out := make([]string, len(kids))
	for i, c := range kids {
		if c != nil {
			out[i] = c.ID()
		}
	}
	return out
}

func sameIDs(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// paintScene draws a laid-out widget onto a fresh CPU surface filled with the
// theme's container colour, mirroring what the shot harness does — including
// the overlay pass, without which an open dropdown paints nothing. drew is
// false when Draw panicked.
func paintScene(w core.Widget, r render.Rect) (surf *canvas.CPUSurface, bg color.RGBA, drew bool) {
	bg = theme.Active().Tokens.SurfaceDim
	if bg.A == 0 {
		bg = color.RGBA{R: 0xfe, G: 0xfb, B: 0xff, A: 0xff}
	}
	surf = canvas.NewCPUSurface(r.W, r.H)
	surf.FillRect(image.Rect(0, 0, r.W, r.H), bg)
	defer func() {
		if recover() != nil {
			drew = false
		}
	}()
	w.Draw(surf)
	if ov, ok := w.(overlay.Overlay); ok {
		ov.DrawOverlay(surf)
	}
	return surf, bg, true
}

// hasInk reports whether anything was painted over the background. A tolerance
// of one per channel ignores the rounding an anti-aliased edge leaves behind
// when it blends against the very colour it is covering.
func hasInk(surf *canvas.CPUSurface, bg color.RGBA) bool {
	img := surf.Image()
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			if diff(uint8(r>>8), bg.R) > 1 || diff(uint8(g>>8), bg.G) > 1 || diff(uint8(bl>>8), bg.B) > 1 {
				return true
			}
		}
	}
	return false
}

func diff(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}
