package mainwindow

import (
	"fmt"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// drawnRow is a row of a bound list that notes where it was each time it was drawn.
type drawnRow struct {
	*core.BaseWidget
	key   data.Key
	h     int
	drawn map[data.Key]render.Rect
}

func (r *drawnRow) Measure(c render.Constraints) render.Size {
	return r.ClampToHints(render.Size{W: 50, H: r.h}, c)
}

func (r *drawnRow) Draw(canvas.Surface) { r.drawn[r.key] = r.Bounds() }

// polledSource hands over what changed when the container polls it, as a source that
// fetches in the background does.
type polledSource struct {
	cardSource
	onPoll func()
}

func (s *polledSource) Poll() {
	if f := s.onPoll; f != nil {
		s.onPoll = nil
		f()
	}
}

// ticker runs a function once from its Update.
type ticker struct {
	*core.BaseWidget
	fn func()
}

func (t *ticker) Update() {
	if f := t.fn; f != nil {
		t.fn = nil
		f()
	}
}

// Ebiten asks for the layout before Update and draws after it, so what a source changes
// during Update is drawn before the window's next layout pass. Every row must be drawn
// in its place in that very frame, wherever in the frame the change came from and
// whatever surface the list is on.
func TestBoundListRowsAreDrawnInPlaceInTheFrameOfTheChange(t *testing.T) {
	row := func(i int) data.Row { return data.Row{Key: data.Key(fmt.Sprint(i)), Label: "10"} }
	changes := []struct {
		name  string
		apply func(*polledSource)
	}{
		{"reload with other rows of the same size", func(s *polledSource) {
			s.rows = []data.Row{row(10), row(11), row(12)}
			s.changes.Publish(data.Change[data.Row]{Kind: data.ChangeReload})
		}},
		{"insert", func(s *polledSource) {
			r := row(10)
			s.rows = []data.Row{s.rows[0], r, s.rows[1], s.rows[2]}
			s.changes.Publish(data.Change[data.Row]{Kind: data.ChangeInsert, Index: 1, Key: r.Key, Item: &r})
		}},
		{"a row grows", func(s *polledSource) {
			s.rows[0].Label = "25"
			s.changes.Publish(data.Change[data.Row]{Kind: data.ChangeUpdate, Key: s.rows[0].Key, Item: &s.rows[0]})
		}},
		{"remove", func(s *polledSource) {
			k := s.rows[0].Key
			s.rows = s.rows[1:]
			s.changes.Publish(data.Change[data.Row]{Kind: data.ChangeRemove, Key: k})
		}},
	}
	for _, host := range []string{"window", "dialog", "popover"} {
		for _, overflow := range []inputs.Overflow{inputs.OverflowVisible, inputs.OverflowAuto} {
			for _, from := range []string{"poll", "a later widget's Update", "after UpdateRoot"} {
				for _, ch := range changes {
					t.Run(fmt.Sprintf("%s/overflow %v/%s/%s", host, overflow, from, ch.name), func(t *testing.T) {
						drawn := map[data.Key]render.Rect{}
						src := &polledSource{}
						src.rows = []data.Row{row(0), row(1), row(2)}
						list := inputs.NewContainer("list")
						list.SetVariant(theme.ContainerPlain)
						list.SetLayout(layout.NewVerticalLayout(0))
						list.OverflowY = overflow
						list.SetStretch(1, 1)
						list.SetSource(src, func() (core.Widget, func(data.Row)) {
							w := &drawnRow{BaseWidget: core.NewBaseWidget("row"), drawn: drawn}
							return w, func(r data.Row) {
								w.key = r.Key
								fmt.Sscan(r.Label, &w.h)
								w.Repaint()
							}
						})
						late := &ticker{BaseWidget: core.NewBaseWidget("late")}
						root := inputs.NewContainer("root")
						root.SetVariant(theme.ContainerPlain)
						root.SetLayout(layout.NewVerticalLayout(0))
						if host == "window" {
							root.AddChild(list)
						}
						root.AddChild(late)
						prev := dispatch.ActiveDispatcher()
						win := NewMainWindow(root)
						prevInput := dispatch.SetInputSource(&listInput{})
						defer func() {
							win.Close()
							dispatch.SetInputSource(prevInput)
							dispatch.SetActiveDispatcher(prev)
						}()
						switch host {
						case "dialog":
							d := dialogs.NewDialog("dialog")
							d.SetContent(list)
							d.Show(600, 600)
							defer d.Close()
						case "popover":
							p := inputs.NewPopover("popover", late, list)
							p.Show()
							defer p.Dismiss()
						}
						s := canvas.NewCPUSurface(600, 600)
						var after func()
						frame := func() {
							win.LayoutIfChanged(600, 600)
							win.UpdateRoot()
							if after != nil {
								after()
								after = nil
							}
							clear(drawn)
							win.DrawSurface(s)
						}
						for range 3 {
							frame()
						}

						apply := func() { ch.apply(src) }
						switch from {
						case "poll":
							src.onPoll = apply
						case "after UpdateRoot":
							after = apply
						default:
							late.fn = apply
						}
						frame()
						y := list.Bounds().Y
						for _, r := range src.rows {
							h := 10
							fmt.Sscan(r.Label, &h)
							// A dialog grows in its next Update; until then a row past the
							// old end is cut off, not drawn elsewhere.
							got, ok := drawn[r.Key]
							if cut := !ok && y >= list.Bounds().Bottom(); !cut && (got.Y != y || got.H != h || got.W == 0) {
								t.Errorf("row %s was drawn at %+v, want Y %d H %d", r.Key, got, y, h)
							}
							y += h
						}
					})
				}
			}
		}
	}
}
