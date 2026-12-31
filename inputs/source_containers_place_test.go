package inputs

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// boundList is a scrolled column of rows whose heights are the lengths of their labels.
func boundList(src *fakeRowSource) *Container {
	c := NewContainer("feed")
	c.SetVariant(theme.ContainerPlain)
	c.SetLayout(layout.NewVerticalLayout(2))
	c.OverflowY = OverflowAuto
	c.SetStretch(1, 1)
	c.SetSource(src, func() (core.Widget, func(data.Row)) {
		leaf := newCountedLeaf("", 50, 0)
		box := plainStack("", layout.NewVerticalLayout(1), leaf)
		return box, func(r data.Row) {
			leaf.size.H = len(r.Label)
			leaf.Repaint()
		}
	})
	return c
}

// Scrolling right after a change reaches the rows the change brought.
func TestContainerScrollCountsRowsNotYetPlaced(t *testing.T) {
	for name, scroll := range map[string]func(*Container){
		"ScrollTo": func(c *Container) { c.ScrollTo(0, 1<<20) },
		"ScrollBy": func(c *Container) { c.ScrollBy(0, 1<<20) },
	} {
		src := &fakeRowSource{rows: makeRows(30)}
		c := boundList(src)
		layoutRoot(c, 100, 50)
		c.ScrollTo(0, 1<<20)
		added := data.Row{Key: "new", Label: "a new row at the end"}
		src.changes.Publish(data.Change[data.Row]{Kind: data.ChangeInsert, Index: 30, Key: added.Key, Item: &added})
		scroll(c)
		if got := c.Children()[30].Base().Bounds(); got.Bottom() != 50 || got.H != len(added.Label) {
			t.Errorf("%s: the new last row is at %+v, want its end at the view's end, 50", name, got)
		}
	}
}

// Through random changes, a list that places its rows once a frame has every rectangle
// where a twin has it that is laid out after each single change.
func TestContainerRowsPlacedOnceMatchPlacingAfterEachChange(t *testing.T) {
	for seed := range int64(60) {
		r := rand.New(rand.NewSource(seed))
		var srcs [2]*fakeRowSource
		var lists, roots [2]*Container
		for i := range srcs {
			srcs[i] = &fakeRowSource{rows: makeRows(12)}
			lists[i] = boundList(srcs[i])
			roots[i] = plainStack("root", layout.NewVerticalLayout(0), newCountedLeaf("head", 10, 7), lists[i])
			layoutRoot(roots[i], 100, 60)
		}
		publish := func(ch data.Change[data.Row], rows []data.Row) {
			for i := range srcs {
				srcs[i].rows = append([]data.Row{}, rows...)
				srcs[i].changes.Publish(ch)
			}
			lists[1].Layout(lists[1].Bounds())
		}
		next := 100
		label := func() string { return fmt.Sprintf("%0*d", 1+r.Intn(20), 0) }
		for step := range 25 {
			for range r.Intn(6) {
				rows := append([]data.Row{}, srcs[0].rows...)
				at := r.Intn(len(rows) + 1)
				switch op := r.Intn(8); {
				case op == 0:
					publish(data.Change[data.Row]{Kind: data.ChangeReload}, rows)
				case op < 3 || at == len(rows):
					row := data.Row{Key: data.Key(fmt.Sprint(next)), Label: label()}
					next++
					rows = append(rows[:at], append([]data.Row{row}, rows[at:]...)...)
					publish(data.Change[data.Row]{Kind: data.ChangeInsert, Index: at, Key: row.Key, Item: &row}, rows)
				case op < 5:
					gone := rows[at]
					rows = append(rows[:at], rows[at+1:]...)
					publish(data.Change[data.Row]{Kind: data.ChangeRemove, Key: gone.Key}, rows)
					// A change to a row that has just gone is nothing.
					publish(data.Change[data.Row]{Kind: data.ChangeUpdate, Key: gone.Key, Item: &gone}, rows)
				default:
					rows[at].Label = label()
					publish(data.Change[data.Row]{Kind: data.ChangeUpdate, Key: rows[at].Key, Item: &rows[at]}, rows)
				}
			}
			// The twin clamps its offset at every change on the way, so a list that got
			// short and long again may stand elsewhere: both go to one offset.
			y := r.Intn(200)
			for i := range lists {
				lists[i].Update()
				lists[i].ScrollTo(0, y)
			}
			same := func(when string) {
				a, b := lists[0], lists[1]
				if a.scroll.OffsetY != b.scroll.OffsetY || len(a.Children()) != len(b.Children()) {
					t.Fatalf("seed %d, step %d, %s: offset %d and %d rows, want %d and %d", seed, step, when,
						a.scroll.OffsetY, len(a.Children()), b.scroll.OffsetY, len(b.Children()))
				}
				for i, w := range a.Children() {
					v := b.Children()[i]
					if w.Base().Bounds() != v.Base().Bounds() || w.Children()[0].Base().Bounds() != v.Children()[0].Base().Bounds() {
						t.Fatalf("seed %d, step %d, %s: row %d at %+v, want %+v", seed, step, when, i, w.Base().Bounds(), v.Base().Bounds())
					}
				}
			}
			same("before the pass")
			for i := range roots {
				layoutRoot(roots[i], 100, 60)
			}
			same("after the pass")
		}
	}
}

// What a frame places does not come back: an idle bound list lays nothing out.
func TestContainerPlacesRowsOnceThenRests(t *testing.T) {
	src := &fakeRowSource{rows: makeRows(3)}
	c := boundList(src)
	layoutRoot(c, 100, 50)
	src.changes.Publish(data.Change[data.Row]{Kind: data.ChangeUpdate, Key: src.rows[0].Key, Item: &src.rows[0]})
	c.Update()
	gen := core.FrameGeneration()
	c.Draw(canvas.NewCPUSurface(100, 50))
	c.Update()
	if core.FrameGeneration() != gen {
		t.Error("drawing after Update, or a second Update, placed the rows again")
	}
	src.changes.Publish(data.Change[data.Row]{Kind: data.ChangeReload})
	c.SetSource(nil, nil)
	gen = core.FrameGeneration()
	c.Update()
	if core.FrameGeneration() != gen {
		t.Error("a dropped binding left rows to place")
	}
}
