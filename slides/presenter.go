package slides

import (
	"fmt"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Speaker reads text aloud, a browser's speech synthesis for one.
//
// **invariant:** at most one text is being read at a time.
type Speaker interface {
	// Speak reads text in the language of the tag lang and calls done, on the
	// UI goroutine, when it has come to the end by itself. It ends whatever was
	// being read before, without calling that one's done.
	Speak(text, lang string, done func())
	// Stop ends the reading; done is not called.
	Stop()
}

// Presenter shows a deck one slide at a time to an audience: the slide on a dark
// ground, the list of slides beside it, the speaker notes under it, and the
// keys and buttons to go through it. Deck.Present opens one full screen.
//
// Right, Down, Space and Page Down show the slide's next step, then the next
// slide; Left, Up and Page Up go back the same way; Home and End go to the first
// and the last slide; S shows the notes and Escape leaves.
//
// **invariant:** the slide shown is one of the show's, at a step no greater than
// its last.
type Presenter struct {
	*core.BaseWidget
	// Speaker reads the slides aloud, each going on to the next; nil hides the
	// button. The language is the deck's, or Lang when it names none.
	Speaker Speaker
	Lang    string

	exited  core.Publisher[struct{}]
	show    *Show
	strip   *Filmstrip
	stage   *stage
	notes   bool
	list    bool
	reading bool

	progress, hints, notesText *inputs.Label
	listButton, notesButton    *inputs.Button
	readButton, exitButton     *inputs.Button
	listPane, notesPane        *inputs.Container
}

// NewPresenter returns a presenter at the first slide of show.
func NewPresenter(id string, show *Show) *Presenter {
	p := &Presenter{BaseWidget: core.NewBaseWidget(id), show: show, list: show.Len() > 1}
	p.SetSelf(p)
	p.Focusable = true
	p.Build()
	p.wire()
	return p
}

func (p *Presenter) wire() {
	find := func(name string) core.Widget { return core.FindByID(p, p.ID()+"."+name) }
	p.progress, p.hints = find("progress").(*inputs.Label), find("hints").(*inputs.Label)
	p.notesText = find("notes-text").(*inputs.Label)
	p.listButton, p.notesButton = find("list-button").(*inputs.Button), find("notes-button").(*inputs.Button)
	p.readButton, p.exitButton = find("read").(*inputs.Button), find("exit").(*inputs.Button)
	p.listPane, p.notesPane = find("list").(*inputs.Container), find("notes").(*inputs.Container)
	p.stage = newStage(p.ID()+".stage", p.show)
	p.stage.SetStretch(1, 1)
	find("stage-pane").(*core.BaseWidget).AddChild(p.stage)

	p.strip = NewFilmstrip(p.ID()+".strip", p.show)
	p.strip.SubscribeSelected(func(i int) { p.StopReading(); p.goTo(i) })
	p.listPane.AddChild(p.strip)
	p.stage.prev.SubscribeClicked(p.Back)
	p.stage.next.SubscribeClicked(p.Forward)
	p.listButton.SubscribeClicked(func() { p.list = !p.list; p.sync() })
	p.notesButton.SubscribeClicked(p.ToggleNotes)
	p.exitButton.SubscribeClicked(p.exit)
	p.readButton.SubscribeClicked(p.ToggleReading)
	p.OnKeyDown = p.key
	p.AddUnmountCancel(p.show.Subscribe(func() { p.goTo(p.Index()) }))
	p.sync()
}

// SubscribeExited calls fn when the exit button or Escape asks to leave.
func (p *Presenter) SubscribeExited(fn func()) func() {
	return p.exited.Subscribe(func(struct{}) { fn() })
}

// SubscribeLinkFollowed calls fn with the address of a link clicked on the slide.
func (p *Presenter) SubscribeLinkFollowed(fn func(href string)) func() {
	return p.stage.slide.SubscribeLinkFollowed(fn)
}

// Index is the slide shown.
func (p *Presenter) Index() int { return p.stage.slide.Index() }

// Step is the reveal step shown.
func (p *Presenter) Step() int { return p.stage.slide.Step() }

// GoTo shows slide i before its first step.
func (p *Presenter) GoTo(i int) {
	p.StopReading()
	p.goTo(i)
}

func (p *Presenter) goTo(i int) {
	i = max(0, min(i, p.show.Len()-1))
	if i != p.Index() {
		p.stage.slide.SetIndex(i)
		p.stage.slide.SetStep(0)
	}
	p.sync()
}

func (p *Presenter) lastStep() int {
	if i := p.Index(); i < p.show.Len() {
		return p.show.Deck().Slides[i].MaxStep()
	}
	return 0
}

// Forward shows the next step of the slide, or the next slide.
func (p *Presenter) Forward() {
	p.StopReading()
	if p.Step() < p.lastStep() {
		p.stage.slide.SetStep(p.Step() + 1)
		p.sync()
		return
	}
	p.goTo(p.Index() + 1)
}

// Back takes the last step away, or shows the slide before.
func (p *Presenter) Back() {
	p.StopReading()
	if p.Step() > 0 {
		p.stage.slide.SetStep(p.Step() - 1)
		p.sync()
		return
	}
	p.goTo(p.Index() - 1)
}

// ToggleNotes shows or hides the speaker notes.
func (p *Presenter) ToggleNotes() {
	p.notes = !p.notes
	p.sync()
}

// ToggleReading reads the slides aloud from the one shown, or stops.
func (p *Presenter) ToggleReading() {
	if p.reading {
		p.StopReading()
		return
	}
	if p.Speaker != nil {
		p.reading = true
		p.read(p.Index())
		p.sync()
	}
}

// StopReading ends reading aloud.
func (p *Presenter) StopReading() {
	if p.reading {
		p.reading = false
		p.Speaker.Stop()
		p.sync()
	}
}

func (p *Presenter) read(i int) {
	lang := p.show.Deck().Config.Lang
	if lang == "" {
		lang = p.Lang
	}
	p.Speaker.Speak(p.show.Spoken(i), lang, func() {
		if !p.reading || i != p.Index() {
			return
		}
		if i+1 >= p.show.Len() {
			p.reading = false
			p.sync()
			return
		}
		p.goTo(i + 1)
		p.read(i + 1)
	})
}

func (p *Presenter) exit() {
	p.StopReading()
	p.exited.Publish(struct{}{})
}

func (p *Presenter) key(e *core.KeyEvent) {
	if e.Handled {
		return
	}
	e.Handled = true
	switch e.Key {
	case core.KeyArrowRight, core.KeyArrowDown, core.KeyPageDown, core.KeySpace:
		p.Forward()
	case core.KeyArrowLeft, core.KeyArrowUp, core.KeyPageUp:
		p.Back()
	case core.KeyHome:
		p.GoTo(0)
	case core.KeyEnd:
		p.GoTo(p.show.Len() - 1)
	case core.KeyS:
		if e.Modifiers != 0 {
			e.Handled = false
			return
		}
		p.ToggleNotes()
	case core.KeyEscape:
		p.exit()
	default:
		e.Handled = false
	}
}

// sync writes what the bar and the panes say about the slide shown.
func (p *Presenter) sync() {
	i, n, last := p.Index(), p.show.Len(), p.lastStep()
	at := fmt.Sprintf("%d / %d", min(i+1, n), n)
	if last > 0 {
		at += fmt.Sprintf(" · Step %d/%d", min(p.Step(), last), last)
	}
	p.progress.SetText(at)
	p.strip.SetSelected(i)
	speaker := ""
	if i < n {
		speaker = p.show.Deck().Slides[i].Config.Speaker
	}
	if speaker == "" {
		speaker = "No notes for this slide."
	}
	p.notesText.SetText(speaker)
	p.listPane.SetVisible(p.list && n > 1)
	p.listButton.SetVisible(n > 1)
	p.notesPane.SetVisible(p.notes)
	p.readButton.SetVisible(p.Speaker != nil)
	if p.reading {
		p.readButton.SetIconName("stop")
		p.readButton.SetTooltip("Stop reading")
	} else {
		p.readButton.SetIconName("volume_up")
		p.readButton.SetTooltip("Read all slides aloud")
	}
	p.stage.prev.SetVisible(i > 0 || p.Step() > 0)
	p.stage.next.SetVisible(i < n-1 || p.Step() < last)
	p.Repaint()
}

// Layout leaves the hints out where the bar has no room for them, as on a phone,
// which has no keys either.
func (p *Presenter) Layout(r render.Rect) {
	hints := "Esc = exit · S = notes"
	if core.IsBelow(render.Constraints{MaxW: r.W}, core.BpSm) {
		hints = ""
	}
	if p.hints.Text != hints {
		p.hints.SetText(hints)
	}
	p.BaseWidget.Layout(r)
}

// ── The stage ───────────────────────────────────────────────────────────────

// stage is the slide on its dark ground with the two buttons over its sides.
//
// **invariant:** the buttons are laid out over the slide, never beside it, so the
// slide is as large as the room allows.
type stage struct {
	*core.BaseWidget
	slide      *Slide
	prev, next *inputs.Button
}

func newStage(id string, show *Show) *stage {
	s := &stage{BaseWidget: core.NewBaseWidget(id), slide: NewSlide(id+"-slide", show)}
	s.SetSelf(s)
	s.slide.step, s.slide.Animate, s.slide.Framed = 0, true, false
	button := func(name, icon, tip string) *inputs.Button {
		b := inputs.NewButton(id+"-"+name, "")
		b.SetVariant(theme.ButtonIcon)
		b.SetIconName(icon)
		b.SetTooltip(tip)
		b.SkipTabStop = true
		return b
	}
	s.prev = button("prev", "chevron_left", "Previous")
	s.next = button("next", theme.IconChevronRight, "Next")
	s.AddChild(s.slide)
	s.AddChild(s.prev)
	s.AddChild(s.next)
	return s
}

func (s *stage) Measure(c render.Constraints) render.Size {
	return s.ClampToHints(render.Size{W: c.MaxW, H: heightFor(c.MaxW)}, c)
}

func (s *stage) Layout(b render.Rect) {
	s.SetBounds(b)
	s.slide.Layout(b)
	pad := theme.Active().Tokens.Space(2)
	for _, side := range []*inputs.Button{s.prev, s.next} {
		sz := side.Measure(render.Constraints{MaxW: b.W, MaxH: b.H})
		x := b.X + pad
		if side == s.next {
			x = b.Right() - pad - sz.W
		}
		side.Layout(render.Rect{X: x, Y: b.Y + (b.H-sz.H)/2, W: sz.W, H: sz.H})
	}
}

func (s *stage) Draw(dst canvas.Surface) {
	b := s.Bounds()
	render.DrawFilledRects(dst, []render.Rect{b}, shadeInk())
	core.DrawChildrenClipped(dst, b, []core.Widget{s.slide})
	tk := theme.Active().Tokens
	var shown []core.Widget
	for _, side := range []*inputs.Button{s.prev, s.next} {
		if side.IsVisible() {
			// The button lies on any picture, so it stands on a disc of its own.
			r := side.Bounds()
			render.DrawRoundedFilled(dst, r, r.H/2, tk.SurfaceHigh)
			shown = append(shown, side)
		}
	}
	core.DrawChildrenClipped(dst, b, shown)
}

// ── Full screen ─────────────────────────────────────────────────────────────

// presentation is a deck's presenter in a dialog that covers the window.
//
// **invariant:** the presenter is made when the presentation opens and is
// unmounted when it closes, so it always starts from the deck as it is.
type presentation struct {
	deck   *Deck
	dialog *dialogs.Dialog
	shown  *Presenter
}

func newPresentation(id string, d *Deck) *presentation {
	p := &presentation{deck: d, dialog: dialogs.NewDialog(id)}
	p.dialog.SetVariant(dialogs.DialogFullScreen)
	p.dialog.Padding = 0
	p.dialog.Scrollable = false
	keys := p.dialog.OnKeyDown
	p.dialog.OnKeyDown = func(e *core.KeyEvent) {
		if p.shown != nil {
			p.shown.key(e)
		}
		if !e.Handled && keys != nil {
			keys(e)
		}
	}
	p.dialog.SubscribeDismissed(func() {
		if p.shown != nil {
			p.shown.StopReading()
			d.ScrollToSlide(p.shown.Index())
		}
	})
	return p
}

func (p *presentation) open(i int) {
	screen := core.RootOf(p.deck).Bounds()
	p.shown = NewPresenter(p.dialog.ID()+"-presenter", p.deck.show)
	p.shown.Speaker = p.deck.Speaker
	p.shown.sync()
	p.shown.SubscribeExited(p.dialog.Close)
	p.shown.SubscribeLinkFollowed(func(href string) {
		p.dialog.Close()
		p.deck.links.Publish(href)
	})
	if core.IsBelow(render.Constraints{MaxW: screen.W}, core.BpSm) {
		p.shown.list = false // the list would leave no room for the slide
	}
	p.shown.goTo(i)
	p.dialog.SetContent(p.shown)
	p.dialog.OpenIn(p.deck)
	if d := dispatch.ActiveDispatcher(); d != nil {
		d.SetFocus(p.shown)
	}
}
