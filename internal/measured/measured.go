package measured

import (
	"sync/atomic"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// gen counts the changes that may alter a size. It moves with every invalidation of
// a widget (see frameGen in core) but one: a widget that only moved. Moving is what
// scrolling does to every widget below the scrolled container, and no widget's size
// depends on where it is.
//
// **invariant:** whatever a Measure reads (content, children, hints, visibility,
// style, theme) changes only together with a call that moves gen: an invalidation, a
// size-hint setter that changed something, ProbeVisible, theme.SetTheme or
// core.ForgetMeasures. A widget may write its own Hints inside its own Measure, since
// that repeats. A widget that changes one further down than its own child, during
// Measure or Layout, uses the setters or calls core.ForgetMeasures.
var gen atomic.Uint64

func init() { theme.SubscribeThemeChange(Forget) }

// Forget makes every Memo measure afresh. Applications call it as core.ForgetMeasures.
func Forget() { gen.Add(1) }

// scrolled is gen as the last scroll step left it.
var scrolled atomic.Uint64

// Scrolled notes that a scrolled container has just laid its content out at a new
// offset, so the pass of the same frame can use what that measured.
func Scrolled() { scrolled.Store(gen.Load()) }

// StartPass begins a window's layout pass: it forgets, unless nothing was marked since
// a scroll step. An application may write plain fields and lay a part out by itself
// before the frame does; what was remembered then must not reach the screen.
func StartPass() {
	if scrolled.Load() != gen.Load() {
		Forget()
	}
}

// moment is everything outside the widget that its size depends on.
// theme.With swaps the theme and the scale without telling anybody, so both are held.
type moment struct {
	gen   uint64
	theme *theme.Theme
	scale float64
	emoji uint64
}

func now() moment {
	return moment{
		gen:   gen.Load(),
		theme: theme.Active(),
		scale: render.UIScale(),
		emoji: canvas.EmojiGeneration(),
	}
}

// Answer is what one Measure of a container gave: its size, the Hints.Min it
// published while finding it, and the room above and below its alignment box
// when it forwards a row's insets.
type Answer struct {
	Size        render.Size
	Min         render.Size
	AlignTop    int
	AlignBottom int
}

type measuredAt struct {
	c   render.Constraints
	out Answer
}

// Held is how many constraints a Memo remembers at a time. A container inside a row
// inside a scrolled column is asked about eight in one pass.
const Held = 8

// Memo remembers what a container measured under the last few constraints. The
// zero value is ready to use.
//
// **invariant:** it answers only while nothing that may alter a size has changed (see
// gen), so a caller gets what measuring again would give.
type Memo[H comparable] struct {
	at    moment
	hints H
	mode  int
	known []measuredAt
	next  int // the entry the next one replaces once known is full
}

// Measure returns what measure gave under c, or calls it when that is not known.
// hints are the container's own size hints as its owner set them, and mode is whatever
// else of its own fields the size depends on, as one number; both are plain fields
// that change without a mark, so they are compared.
//
// An answer for a taller limit also serves a shorter one that the size still fits in: a
// widget offered less, but sufficient, height reports the same size, which the stacking
// layouts rely on as well. An answer for no limit serves only that: a widget may fill
// the height it is offered and ask for nothing when it is offered none. Without a width
// limit only the same height serves, since a picture that keeps its ratio then takes its
// width from the height.
func (m *Memo[H]) Measure(c render.Constraints, hints H, mode int, measure func() Answer) Answer {
	asked := now()
	if m.at != asked || m.hints != hints || m.mode != mode {
		m.at, m.hints, m.mode = asked, hints, mode
		m.known, m.next = m.known[:0], 0
	}
	for i := range m.known {
		if m.known[i].serves(c) {
			return m.known[i].out
		}
	}
	out := measure()
	if now() != asked {
		return out // something changed on the way; the next caller measures again
	}
	at := measuredAt{c: c, out: out}
	if len(m.known) < Held {
		m.known = append(m.known, at)
	} else {
		m.known[m.next] = at
		m.next = (m.next + 1) % Held
	}
	return out
}

// Mark is a snapshot of everything outside the widget that a measurement
// depends on. Two marks compare equal while nothing that may alter a size has
// changed.
//
// **invariant:** a Mark equals only marks taken at the same moment; Current
// reports whether now() is still that moment.
type Mark struct{ m moment }

// TakeMark returns the current Mark.
func TakeMark() Mark { return Mark{m: now()} }

// Current reports whether nothing that may alter a size has changed since the
// mark was taken.
func (k Mark) Current() bool { return k.m == now() }

// Remember records out as the answer for c under the current moment, hints and
// mode, discarding what was known for other ones. It is the write side of
// Remembered, for a caller that measured without a Memo and only wants later
// questions about the same measurement answered without measuring again.
func (m *Memo[H]) Remember(c render.Constraints, hints H, mode int, out Answer) {
	asked := now()
	if m.at != asked || m.hints != hints || m.mode != mode {
		m.at, m.hints, m.mode = asked, hints, mode
		m.known, m.next = m.known[:0], 0
	}
	m.put(c, out)
}

// Remembered returns the answer remembered for a Measure whose MaxW limit was
// width, when one is known for this moment, hints and mode. It never measures.
func (m *Memo[H]) Remembered(width int, hints H, mode int) (Answer, bool) {
	if m.at != now() || m.hints != hints || m.mode != mode {
		return Answer{}, false
	}
	for i := len(m.known) - 1; i >= 0; i-- {
		if m.known[i].c.MaxW == width {
			return m.known[i].out, true
		}
	}
	return Answer{}, false
}

func (m *Memo[H]) put(c render.Constraints, out Answer) {
	if len(m.known) < Held {
		m.known = append(m.known, measuredAt{c: c, out: out})
	} else {
		m.known[m.next] = measuredAt{c: c, out: out}
		m.next = (m.next + 1) % Held
	}
}

func (at *measuredAt) serves(c render.Constraints) bool {
	if at.c == c {
		return true
	}
	if c.MaxW <= 0 || c.MaxH <= 0 || at.out.Size.H > c.MaxH || at.c.MaxH < c.MaxH {
		return false
	}
	c.MaxH = at.c.MaxH
	return at.c == c
}
