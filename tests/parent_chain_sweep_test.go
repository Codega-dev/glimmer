package tests

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/clock"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/mainwindow"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/scenes"
	"github.com/ricochet2200/glimmer/theme"
)

// The dispatcher drops focus, each frame, from a focused widget whose Parent()
// chain does not reach the frame's root, a registered overlay or a registered
// popup; core.EffectiveAccess and Repaint walk the same chain. So a widget
// that returns a part from Children() without parenting it has a part that
// loses focus one frame after it gains it, reads the wrong access and cannot
// repaint its owner. These sweeps hold every catalog widget and every scene to
// the rule in docs/kb/core-widget-model.md: everything reachable through
// Children() (and AllChildren / LayoutChildren) has a parent chain that arrives
// at the root it was reached from, at write and at read access.

// parentChainExceptions names the catalog widgets and scenes that keep a part
// without a parent chain on purpose, with the reason. A name listed here that
// passes fails the sweep, so the list cannot hide a widget that was fixed. It
// is empty: no widget has a reason.
var parentChainExceptions = map[string]string{}

// parentChainProblems walks everything reachable from root through Children,
// core.AllChildrenOwner and core.LayoutChildrenOwner, and from each of the
// extra roots (open popups and overlays, which live on their own layers), and
// reports every widget whose Parent() chain ends anywhere but at one of those
// roots. Each problem names the widget's id and Go type and the widget at which
// its chain ends.
func parentChainProblems(root core.Widget, extraRoots []core.Widget) []string {
	const maxProblems, maxChain = 12, 512
	roots := map[core.Widget]bool{root: true}
	for _, r := range extraRoots {
		roots[r] = true
	}
	var out []string
	seen := map[core.Widget]bool{}
	var walk func(w core.Widget, from core.Widget)
	walk = func(w, from core.Widget) {
		if w == nil || seen[w] || len(out) >= maxProblems {
			return
		}
		seen[w] = true
		if !roots[w] {
			end, steps := w, 0
			for !roots[end] && end.Parent() != nil && steps < maxChain {
				end = end.Parent()
				steps++
			}
			if !roots[end] {
				out = append(out, fmt.Sprintf("%s (%T) is reached through Children() from %s (%T), but its parent chain ends at %s (%T), not at the root",
					w.ID(), w, from.ID(), from, end.ID(), end))
			}
		}
		// Widgets only AllChildren hands out (a closed dialog, an unopened
		// popup, a body kept for the popup) are detached roots of their own:
		// their subtree must chain to them, not to the widget that keeps
		// them. Accept them as roots before walking any child.
		if o, ok := w.(core.AllChildrenOwner); ok {
			for _, c := range o.AllChildren() {
				if c == nil {
					continue
				}
				inChildren := false
				for _, ch := range w.Children() {
					if ch == c {
						inChildren = true
						break
					}
				}
				if !inChildren {
					roots[c] = true
				}
			}
		}
		for _, c := range reachableChildren(w) {
			walk(c, w)
		}
	}
	walk(root, root)
	for _, r := range extraRoots {
		walk(r, r)
	}
	return out
}

// reachableChildren is every widget w hands out: Children, plus the child sets
// a widget keeps outside it when it says so.
func reachableChildren(w core.Widget) []core.Widget {
	out := append([]core.Widget{}, w.Children()...)
	if o, ok := w.(core.AllChildrenOwner); ok {
		out = append(out, o.AllChildren()...)
	}
	if o, ok := w.(core.LayoutChildrenOwner); ok {
		out = append(out, o.LayoutChildren()...)
	}
	return out
}

// parentChainSweepProblems hosts w in a tree at access a, lays it out, and
// returns parentChainProblems for the host and whatever popups and overlays
// are open by then.
func parentChainSweepProblems(w core.Widget, width, height int, a core.Access) []string {
	now := time.Date(2026, time.May, 28, 9, 30, 0, 0, time.UTC)
	defer clock.Set(func() time.Time { return now })()
	defer dispatch.SetActiveDispatcher(dispatch.ActiveDispatcher())

	host := inputs.NewContainer("chain-host")
	host.SetVariant(theme.ContainerPlain)
	host.SetLayout(layout.NewVerticalLayout(0))
	host.AddChild(w)
	host.SetAccess(a)
	mw := mainwindow.NewMainWindow(host)
	defer mw.Close()
	in := dispatch.NewScriptInput()
	prevIn := dispatch.SetInputSource(in)
	defer dispatch.SetInputSource(prevIn)

	surf := canvas.NewCPUSurface(width, height)
	for i := 0; i < 3; i++ {
		now = now.Add(time.Second / 60)
		mw.MeasureAndLayout(width, height)
		mw.UpdateRoot()
		mw.DrawSurface(surf)
		in.NextFrame()
	}
	extra := append(popup.Widgets(), overlay.Widgets()...)
	return parentChainProblems(host, extra)
}

var parentChainAccesses = []core.Access{core.AccessWrite, core.AccessRead}

func reportParentChain(t *testing.T, name string, problems []string) {
	t.Helper()
	why, listed := parentChainExceptions[name]
	if listed {
		if len(problems) == 0 {
			t.Errorf("%s is listed as an exception (%s) but its parent chains are whole now; delete the entry", name, why)
		}
		return
	}
	for _, p := range problems {
		t.Errorf("%s: %s", name, p)
	}
}

func TestParentChainSweep_Catalog(t *testing.T) {
	for _, e := range catalog.All() {
		e := e
		t.Run(e.Name, func(t *testing.T) {
			var all []string
			for _, a := range parentChainAccesses {
				for _, p := range parentChainSweepProblems(e.New("chain-"+e.Name), 640, 480, a) {
					all = append(all, fmt.Sprintf("at %s access: %s", a, p))
				}
			}
			reportParentChain(t, e.Name, all)
		})
	}
}

func TestParentChainSweep_Scenes(t *testing.T) {
	for _, a := range parentChainAccesses {
		a := a
		t.Run(a.String(), func(t *testing.T) {
			sweep(t, "parentchain", func(s scenes.Scene) []string {
				problems := parentChainSweepProblems(build(s), s.W, s.H, a)
				if why, ok := parentChainExceptions[s.Name]; ok {
					if len(problems) == 0 {
						return []string{fmt.Sprintf("listed as an exception (%s) but its parent chains are whole now; delete the entry", why)}
					}
					return nil
				}
				return problems
			})
		})
	}
}

func TestParentChainSweep_ExceptionsNameRealWidgets(t *testing.T) {
	names := map[string]bool{}
	for _, e := range catalog.All() {
		names[e.Name] = true
	}
	for _, s := range scenes.All() {
		names[s.Name] = true
	}
	for name := range parentChainExceptions {
		if !names[name] {
			t.Errorf("parentChainExceptions names %q, which is neither a catalog entry nor a scene", name)
		}
	}
}

// leakyParent returns a child from Children() that it never parented: the
// mistake the sweep exists to find.
type leakyParent struct {
	*core.BaseWidget
	part core.Widget
}

func (l *leakyParent) Children() []core.Widget { return []core.Widget{l.part} }

// TestParentChainSweep_Bites proves the checking function reports a widget that
// returns an unparented child, by the child's id, and stays quiet once the
// owner parents it.
func TestParentChainSweep_Bites(t *testing.T) {
	part := core.NewBaseWidget("orphan-part")
	owner := &leakyParent{BaseWidget: core.NewBaseWidget("leaky-owner"), part: part}
	owner.SetSelf(owner)

	got := parentChainProblems(owner, nil)
	if len(got) != 1 {
		t.Fatalf("want one problem for the unparented child, got %d: %v", len(got), got)
	}
	for _, want := range []string{"orphan-part", "leaky-owner"} {
		if !strings.Contains(got[0], want) {
			t.Errorf("problem %q does not name %q", got[0], want)
		}
	}

	part.SetParent(owner)
	if got := parentChainProblems(owner, nil); len(got) != 0 {
		t.Errorf("a parented child was reported: %v", got)
	}
}
