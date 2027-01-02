package slides

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/clock"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

const threeSlides = "---\ntitle: Tour\n---\n\n---\ntitle: One\nspeaker: Say hello.\n---\n\n# First\n\nSee [the pier](/pier/) today.\n\n" +
	":::node x=60% y=60% step=1\nfirst\n:::\n\n:::node x=70% y=70% step=2\nsecond\n:::\n\n" +
	"---\ntitle: Two\n---\n\nSecond\n\n---\n---\n\nThird\n"

func tour(t *testing.T) *Deck {
	t.Helper()
	useTheme(t, themes.Light())
	d := NewDeck("deck")
	d.SetFlavor(flavor())
	d.SetSource(threeSlides)
	if d.Show().Len() != 3 {
		t.Fatalf("%d slides", d.Show().Len())
	}
	return d
}

func press(p *Presenter, keys ...core.Key) {
	for _, k := range keys {
		p.key(&core.KeyEvent{Key: k})
	}
}

func TestPresenterStepsThenSlides(t *testing.T) {
	p := NewPresenter("p", tour(t).Show())
	at := func(slide, step int, after string) {
		t.Helper()
		if p.Index() != slide || p.Step() != step {
			t.Errorf("after %s: slide %d step %d, want %d and %d", after, p.Index(), p.Step(), slide, step)
		}
	}
	at(0, 0, "opening")
	if p.stage.prev.IsVisible() || !p.stage.next.IsVisible() {
		t.Error("the first slide has a way back, or none on")
	}
	press(p, core.KeyArrowRight, core.KeyArrowDown)
	at(0, 2, "two steps")
	press(p, core.KeyArrowLeft)
	at(0, 1, "a step back")
	press(p, core.KeySpace, core.KeyPageDown)
	at(1, 0, "going on")
	press(p, core.KeyArrowUp)
	at(0, 0, "going back a slide")
	press(p, core.KeyEnd, core.KeyArrowRight)
	at(2, 0, "the end")
	if p.stage.next.IsVisible() {
		t.Error("the last slide has a way on")
	}
	if got := p.progress.Text; got != "3 / 3" {
		t.Errorf("progress reads %q", got)
	}
	press(p, core.KeyHome, core.KeyArrowRight)
	if got := p.progress.Text; got != "1 / 3 · Step 1/2" {
		t.Errorf("progress reads %q", got)
	}
}

func TestPresenterNotesAndExit(t *testing.T) {
	p := NewPresenter("p", tour(t).Show())
	left := false
	p.SubscribeExited(func() { left = true })
	if p.notesPane.IsVisible() {
		t.Error("the notes show before S")
	}
	press(p, core.KeyS)
	if !p.notesPane.IsVisible() || p.notesText.Text != "Say hello." {
		t.Errorf("notes: %v %q", p.notesPane.IsVisible(), p.notesText.Text)
	}
	press(p, core.KeyEscape)
	if !left {
		t.Error("Escape did not leave")
	}
	e := &core.KeyEvent{Key: core.KeyS, Modifiers: core.PrimaryModifier()}
	if p.key(e); e.Handled {
		t.Error("the save chord was taken")
	}
}

// voice is a Speaker that ends each reading when told to.
type voice struct {
	said []string
	lang string
	done func()
}

func (v *voice) Speak(text, lang string, done func()) {
	v.said, v.lang, v.done = append(v.said, text), lang, done
}
func (v *voice) Stop() { v.done = nil }

func TestReadingAloudGoesOn(t *testing.T) {
	p := NewPresenter("p", tour(t).Show())
	v := &voice{}
	p.Speaker, p.Lang = v, "de"
	p.sync()
	p.ToggleReading()
	if want := "First. See the pier today. first. second. Say hello."; v.said[0] != want || v.lang != "de" {
		t.Errorf("read %q in %q, want %q", v.said[0], v.lang, want)
	}
	v.done()
	v.done()
	if p.Index() != 2 || len(v.said) != 3 {
		t.Errorf("slide %d after %d readings", p.Index(), len(v.said))
	}
	v.done()
	if p.reading {
		t.Error("still reading after the last slide")
	}
	p.GoTo(0)
	p.ToggleReading()
	late := v.done
	press(p, core.KeyArrowRight)
	if p.reading || v.done != nil {
		t.Error("a key did not stop the reading")
	}
	if late(); p.Index() != 0 || len(v.said) != 4 {
		t.Error("a reading that was stopped went on")
	}
}

func TestShowKeepsUnchangedSlides(t *testing.T) {
	s := tour(t).Show()
	one, two, three := s.Slide(0), s.Slide(1), s.Slide(2)
	s.SetSource(strings.Replace(threeSlides, "Second", "Second, changed", 1))
	if s.Slide(0) != one || s.Slide(1) == two || s.Slide(2) != three {
		t.Error("typing in one slide laid out another, or not that one")
	}
	s.SetSource(strings.Replace(threeSlides, "---\ntitle: Two\n---\n\nSecond\n\n", "", 1))
	if s.Len() != 2 || s.Slide(1) != three {
		t.Error("taking a slide away laid out the one after it")
	}
	s.SetSource("---\ntitle: [\n---\n")
	if s.Err() == nil || s.Len() != 2 {
		t.Errorf("a broken text: %v, %d slides", s.Err(), s.Len())
	}
	two = s.Slide(1)
	if s.Refresh(); s.Slide(1) == two {
		t.Error("a picture that came did not lay the slide out")
	}
}

func TestLinkOnASlide(t *testing.T) {
	d := tour(t)
	var got string
	d.SubscribeLinkFollowed(func(href string) { got = href })
	d.Layout(render.Rect{X: 40, Y: 10, W: 640, H: d.Measure(render.Constraints{MaxW: 640}).H})
	links := map[string]bool{}
	for y := 0; y < CanvasH; y += 6 {
		for x := 0; x < CanvasW; x += 6 {
			if href := d.Show().Slide(0).LinkAt(float64(x), float64(y)); href != "" {
				links[href] = true
				if got == "" {
					b := d.slides[0].SlideRect()
					d.slides[0].OnClick(&core.MouseEvent{Pos: render.Point{X: b.X + x/2, Y: b.Y + y/2}})
				}
			}
		}
	}
	if len(links) != 1 || got != "/pier/" {
		t.Errorf("links %v, clicked %q", links, got)
	}
}

func TestFilmstripSelects(t *testing.T) {
	f := NewFilmstrip("film", tour(t).Show())
	var picked []int
	f.SubscribeSelected(func(i int) { picked = append(picked, i) })
	h := f.Measure(render.Constraints{MaxW: 200}).H
	f.Layout(render.Rect{W: 200, H: h})
	if b := f.rows[2].Bounds(); b.Bottom() != h {
		t.Errorf("the last row ends at %d of %d", b.Bottom(), h)
	}
	f.rows[1].OnClick(&core.MouseEvent{})
	f.key(&core.KeyEvent{Key: core.KeyArrowDown})
	f.key(&core.KeyEvent{Key: core.KeyArrowDown})
	f.SetSelected(0)
	if len(picked) != 2 || picked[0] != 1 || picked[1] != 2 || f.Selected() != 0 {
		t.Errorf("picked %v, selected %d", picked, f.Selected())
	}
	if f.rows[2].name.Text != "3  Slide 3" {
		t.Errorf("a slide without a title is called %q", f.rows[2].name.Text)
	}
}

// drive lays root out in a window with a dispatcher of its own.
func drive(t *testing.T, root core.Widget, w, h int) (*canvas.CPUSurface, *dispatch.Dispatcher) {
	t.Helper()
	d := dispatch.NewDispatcher()
	d.AttachOverlayLayer(overlay.NewLayer())
	was := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(was) })
	root.Layout(render.Rect{W: w, H: h})
	return canvas.NewCPUSurface(w, h), d
}

func TestPresentCoversTheWindow(t *testing.T) {
	deck := tour(t)
	root := inputs.NewContainer("root")
	root.AddChild(deck)
	s, d := drive(t, root, 1000, 700)
	deck.Present(1)
	if !deck.Presenting() || deck.stage.shown.Index() != 1 {
		t.Fatal("not presenting the slide asked for")
	}
	if d.Focused() != core.Widget(deck.stage.shown) {
		t.Errorf("focus is on %v", d.Focused())
	}
	root.Draw(s)
	deck.stage.dialog.DrawOverlay(s)
	if b := deck.stage.shown.Bounds(); b.W != 1000 || b.H != 700 {
		t.Errorf("the presenter covers %v", b)
	}
	press(deck.stage.shown, core.KeyEscape)
	if deck.Presenting() {
		t.Error("Escape did not close it")
	}
}

func TestSlideComesToRest(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	defer clock.Set(func() time.Time { return now })()
	p := NewPresenter("p", tour(t).Show())
	p.Layout(render.Rect{W: 800, H: 600})
	s := canvas.NewCPUSurface(800, 600)
	p.Draw(s)
	p.Forward()
	p.Draw(s)
	if !p.stage.slide.NeedsRepaint() {
		t.Error("a callout coming in is not drawn again")
	}
	now = now.Add(revealFor)
	p.Draw(s)
	if p.stage.slide.NeedsRepaint() {
		t.Error("the slide keeps moving")
	}
}

func TestPicturesOfTheWidgets(t *testing.T) {
	dir := os.Getenv("SLIDES_OUT")
	if dir == "" {
		t.Skip("set SLIDES_OUT to a folder for pictures")
	}
	src, err := os.ReadFile("testdata/tour.ss")
	if err != nil {
		t.Fatal(err)
	}
	for name, th := range map[string]func() *theme.Theme{"light": themes.Light, "dark": themes.Dark} {
		useTheme(t, th())
		deck := NewDeck("deck")
		deck.SetFlavor(flavor())
		deck.SetSource(string(src))
		deck.show.Slide(0)
		for size, wh := range map[string][2]int{"": {1280, 800}, "-phone": {390, 844}} {
			p := NewPresenter("p", deck.show)
			p.Speaker = &voice{}
			p.list = wh[0] > 600
			p.sync()
			p.ToggleNotes()
			p.Layout(render.Rect{W: wh[0], H: wh[1]})
			s := canvas.NewCPUSurface(wh[0], wh[1])
			p.Draw(s)
			f, err := os.Create(filepath.Join(dir, "present-"+name+size+".png"))
			if err != nil {
				t.Fatal(err)
			}
			_ = png.Encode(f, s.Image())
			f.Close()
		}
	}
}

// A deck shown in a small dialog is presented on the whole screen, with the list
// of slides that a small screen has no room for.
func TestPresentFromADialogUsesTheScreen(t *testing.T) {
	deck := tour(t)
	drive(t, inputs.NewContainer("root"), 1400, 900)
	host := dialogs.NewDialog("host")
	host.MaxWidthVariant = dialogs.DialogMaxWidthXS
	host.SetContent(deck)
	host.Show(1400, 900)
	if !core.IsBelow(render.Constraints{MaxW: host.Bounds().W}, core.BpSm) {
		t.Fatalf("the dialog is %d wide: the test proves nothing", host.Bounds().W)
	}
	deck.Present(0)
	if w, h := deck.stage.dialog.ScreenSize(); w != 1400 || h != 900 {
		t.Errorf("presented on a screen of %dx%d", w, h)
	}
	if !deck.stage.shown.list {
		t.Error("the list of slides is left out")
	}
}
