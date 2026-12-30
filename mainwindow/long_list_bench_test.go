package mainwindow

import (
	"fmt"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

const (
	longListW = 1000
	longListH = 700
)

// longList is a page whose scrolled column holds n cards. A card is a number beside
// a column: a heading row, a row of text fields, a wrapping paragraph and a short
// list whose rows are again a mark beside a column. That is the shape of any page of
// editable records, and rows inside rows are what makes measuring it dear.
type longList struct {
	win    *MainWindow
	scroll *inputs.Container
	fields []*inputs.TextInput
	in     *listInput
	s      canvas.Surface
}

// listInput is a pointer resting over the list, with what one frame's wheel turned
// and keyboard typed.
type listInput struct {
	wheel float64
	typed []rune
}

func (*listInput) CursorPosition() (int, int)                      { return longListW / 2, longListH / 2 }
func (*listInput) IsMouseButtonPressed(core.MouseButton) bool      { return false }
func (*listInput) IsMouseButtonJustPressed(core.MouseButton) bool  { return false }
func (*listInput) IsMouseButtonJustReleased(core.MouseButton) bool { return false }
func (in *listInput) Wheel() (float64, float64)                    { return 0, in.wheel }
func (*listInput) IsKeyPressed(core.Key) bool                      { return false }
func (*listInput) AppendJustPressedKeys(k []core.Key) []core.Key   { return k }
func (*listInput) AppendJustReleasedKeys(k []core.Key) []core.Key  { return k }
func (*listInput) KeyPressDuration(core.Key) int                   { return 0 }
func (in *listInput) AppendInputChars(r []rune) []rune             { return append(r, in.typed...) }
func (*listInput) AppendTouches(t []core.Touch) []core.Touch       { return t }

func newLongList(tb testing.TB, n int) *longList {
	tb.Helper()
	prevTheme := theme.Active()
	theme.SetTheme(themes.Light())
	column := func(id string, gap int) *inputs.Container {
		c := inputs.NewContainer(id)
		c.SetVariant(theme.ContainerPlain)
		c.SetLayout(layout.NewVerticalLayout(gap))
		return c
	}
	row := func(id string) *inputs.Container {
		c := inputs.NewContainer(id)
		c.SetVariant(theme.ContainerPlain)
		c.SetLayout(layout.NewHorizontalLayout(8))
		return c
	}
	l := &longList{in: &listInput{}, s: canvas.NewCPUSurface(longListW, longListH)}
	l.scroll = column("scroll", 12)
	l.scroll.OverflowY = inputs.OverflowAuto
	l.scroll.SetStretch(1, 1)
	for i := range n {
		id := fmt.Sprintf("card%d", i)
		card := inputs.NewContainer(id)
		card.SetVariant(theme.ContainerOutlined)
		card.SetLayout(layout.NewHorizontalLayout(12))
		card.AddChild(inputs.NewLabel(id+"-n", fmt.Sprintf("%d.", i+1)))
		body := column(id+"-body", 8)
		body.SetStretch(1, 0)
		card.AddChild(body)

		head := row(id + "-head")
		title := inputs.NewLabel(id+"-title", fmt.Sprintf("Parcel %d", i))
		title.SetStretch(1, 0)
		head.AddChild(title)
		head.AddChild(inputs.NewButton(id+"-open", "Open"))
		body.AddChild(head)

		fields := row(id + "-fields")
		for f, name := range []string{"Sender", "Receiver", "Contents"} {
			in := inputs.NewTextInput(fmt.Sprintf("%s-f%d", id, f))
			in.SetLabel(name)
			in.SetText(fmt.Sprintf("%s of parcel %d", name, i))
			in.SetStretch(1, 0)
			fields.AddChild(in)
			l.fields = append(l.fields, in)
		}
		body.AddChild(fields)

		note := inputs.NewLabel(id+"-note", fmt.Sprintf("Parcel %d left the depot in the morning and is carried by hand up the hill, because the road is closed to anything wider than a bicycle until the end of the month.", i))
		note.Wrap = true
		body.AddChild(note)

		stops := column(id+"-stops", 4)
		for s := range 3 {
			sid := fmt.Sprintf("%s-s%d", id, s)
			stop := row(sid)
			stop.AddChild(inputs.NewLabel(sid+"-mark", "•"))
			about := column(sid+"-about", 2)
			about.SetStretch(1, 0)
			about.AddChild(inputs.NewLabel(sid+"-name", fmt.Sprintf("Stop %d", s+1)))
			about.AddChild(inputs.NewLabel(sid+"-where", fmt.Sprintf("Lantern street %d", i+s)))
			stop.AddChild(about)
			stops.AddChild(stop)
		}
		body.AddChild(stops)
		l.scroll.AddChild(card)
	}
	root := column("root", 8)
	root.AddChild(inputs.NewLabel("title", "Parcels"))
	root.AddChild(l.scroll)
	prev := dispatch.ActiveDispatcher()
	l.win = NewMainWindow(root)
	prevInput := dispatch.SetInputSource(l.in)
	tb.Cleanup(func() {
		l.win.Close()
		theme.SetTheme(prevTheme)
		dispatch.SetInputSource(prevInput)
		dispatch.SetActiveDispatcher(prev)
	})
	for range 3 {
		l.frame()
	}
	return l
}

// frame is one frame as the live window runs it, input first, and spends the input.
func (l *longList) frame() {
	l.win.UpdateRoot()
	l.win.LayoutIfChanged(longListW, longListH)
	l.win.DrawSurface(l.s)
	*l.in = listInput{}
}

// BenchmarkLongListScrollStep is a frame with one turn of the wheel in it.
func BenchmarkLongListScrollStep(b *testing.B) {
	l := newLongList(b, 300)
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		l.in.wheel = -1
		if i/50%2 == 1 {
			l.in.wheel = 1
		}
		l.frame()
	}
}

// BenchmarkLongListTypeLetter is a frame with one letter typed into a field in it.
func BenchmarkLongListTypeLetter(b *testing.B) {
	l := newLongList(b, 300)
	dispatch.SetFocus(l.fields[0])
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		if i%20 == 19 {
			l.fields[0].SetText("Sender")
		}
		l.in.typed = []rune{'a'}
		l.frame()
	}
}

// BenchmarkLongListUnchanged is the frame painted again with nothing changed.
func BenchmarkLongListUnchanged(b *testing.B) {
	l := newLongList(b, 300)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		l.frame()
	}
}
