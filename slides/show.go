package slides

import (
	"image"
	"strings"

	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/slidescript"
)

// Show is a deck being shown: its parsed source, and its slides laid out as
// they come into view. The widgets of this package share one, so a slide is
// laid out once for the page, the filmstrip and the full screen.
//
// **invariant:** drawn has one entry for each slide of deck, nil until the slide
// is asked for or after what it shows changed.
type Show struct {
	flavor  editors.MarkdownFlavor
	deck    *slidescript.Document
	source  string
	err     error
	drawn   []*Drawn
	ground  Ground
	look    *look
	changed []func()
}

// NewShow returns a show with no slides. fl reads the text of slides and loads
// pictures (OnLoadImage).
func NewShow(fl editors.MarkdownFlavor) *Show {
	return &Show{flavor: fl, deck: &slidescript.Document{}}
}

// SetSource shows another text. Slides that are the same as before keep their
// layout, so typing in one slide of a long deck lays out only that one. A text
// that is not a deck leaves the slides as they were and is reported by Err: an
// author halfway through a line should not see the deck vanish.
func (s *Show) SetSource(src string) {
	if src == s.source && s.err == nil {
		return
	}
	s.source = src
	deck, err := slidescript.Parse(src)
	if s.err = err; err == nil {
		old, was := s.deck, s.drawn
		s.deck, s.drawn = deck, make([]*Drawn, len(deck.Slides))
		for i := range deck.Slides {
			if j := sameSlide(old.Slides, was, deck.Slides, i); j >= 0 {
				s.drawn[i] = was[j]
			}
		}
	}
	s.notify()
}

// sameSlide finds slide i among the old ones, looking at its own place and at
// the places it has when one slide was added or taken away.
func sameSlide(old []slidescript.Slide, was []*Drawn, now []slidescript.Slide, i int) int {
	for _, j := range [...]int{i, i + len(old) - len(now)} {
		if j >= 0 && j < len(old) && was[j] != nil && old[j].Equal(now[i]) {
			return j
		}
	}
	return -1
}

// SetFlavor changes what reads the text and loads the pictures.
func (s *Show) SetFlavor(fl editors.MarkdownFlavor) {
	s.flavor = fl
	s.Refresh()
}

// Ground is what the slides are drawn on.
func (s *Show) Ground() Ground { return s.ground }

// SetGround draws the slides on another ground, for every widget that shares the
// show. A new show has GroundPaper.
func (s *Show) SetGround(g Ground) {
	if g != s.ground {
		s.ground = g
		s.Refresh()
	}
}

// Refresh lays every slide out anew: call it when a picture that was still
// loading has come.
func (s *Show) Refresh() {
	clear(s.drawn)
	s.notify()
}

// Source is the text last given to SetSource, a deck or not.
func (s *Show) Source() string { return s.source }

// Err says why the text last given is not a deck; nil when it is one.
func (s *Show) Err() error { return s.err }

// Deck is the deck shown. It must not be changed.
func (s *Show) Deck() *slidescript.Document { return s.deck }

// Len is the number of slides.
func (s *Show) Len() int { return len(s.deck.Slides) }

// Slide is slide i laid out, or nil when there is none.
func (s *Show) Slide(i int) *Drawn {
	if i < 0 || i >= len(s.drawn) {
		return nil
	}
	if body, _ := looksFor(s.ground); body != s.look {
		clear(s.drawn)
		s.look = body
	}
	if s.drawn[i] == nil {
		s.drawn[i] = layoutOn(s.deck.Slides[i], s.flavor, s.ground)
	}
	return s.drawn[i]
}

// Name is slide i's title, or "Slide N".
func (s *Show) Name(i int) string {
	if i < 0 || i >= s.Len() {
		return ""
	}
	return s.deck.Slides[i].Name(i)
}

// Spoken is what is read aloud for slide i: its text as it is shown, then its
// speaker notes. The slide's title is not on the slide and is left out.
func (s *Show) Spoken(i int) string {
	if i < 0 || i >= s.Len() {
		return ""
	}
	sl := s.deck.Slides[i]
	var parts []string
	say := func(md string) {
		for _, n := range s.flavor.Parse(md).Children() {
			if t := strings.TrimSpace(plainText(n)); t != "" {
				parts = append(parts, strings.TrimRight(t, "."))
			}
		}
	}
	text := flowSource(sl)
	say(text.lead)
	for _, c := range text.columns {
		say(c)
	}
	for _, n := range sl.Nodes {
		say(n.Body)
	}
	if t := strings.TrimSpace(sl.Config.Speaker); t != "" {
		parts = append(parts, t)
	}
	return strings.Join(parts, ". ")
}

func plainText(n editors.Node) string {
	if n.IsLeaf() {
		return n.Text()
	}
	var out []string
	for _, ch := range n.Children() {
		if t := plainText(ch); t != "" {
			out = append(out, t)
		}
	}
	sep := ". "
	if _, ok := n.(*editors.ParagraphNode); ok {
		sep = ""
	}
	return strings.Join(out, sep)
}

// Subscribe calls fn after the slides changed. The returned func ends it.
func (s *Show) Subscribe(fn func()) (cancel func()) {
	s.changed = append(s.changed, fn)
	i := len(s.changed) - 1
	return func() { s.changed[i] = nil }
}

func (s *Show) notify() {
	for i := 0; i < len(s.changed); i++ {
		if fn := s.changed[i]; fn != nil {
			fn()
		}
	}
}

// LinkAt is the address of the link at (x, y), in canvas units, or "". A
// callout over the text hides the links under it but has none of its own.
func (d *Drawn) LinkAt(x, y float64) string {
	for i := range d.callouts {
		if c := &d.callouts[i]; x >= c.x && y >= c.y && x < c.x+c.w && y < c.y+c.h {
			return ""
		}
	}
	for _, t := range d.flow {
		per := layoutUnits / t.fit
		at := image.Pt(int((x-t.x)*per), int((y-t.y)*per))
		size := t.text.Size()
		if at.X < 0 || at.Y < 0 || at.Y >= size.H {
			continue
		}
		href := ""
		for _, l := range t.text.Links() {
			if l.Rect.Contains(at.X, at.Y) {
				href = l.Href
			}
		}
		if href != "" {
			return href
		}
	}
	return ""
}
