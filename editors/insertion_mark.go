package editors

import (
	"math"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// InsertionState is what an InsertionMark waits for.
type InsertionState int

const (
	// InsertionListening: the person is still giving the text, by speaking for
	// example. The mark has the Error colour, as recording has everywhere.
	InsertionListening InsertionState = iota
	// InsertionWorking: the text is being worked out. The mark has the Primary
	// colour.
	InsertionWorking
)

// InsertionMark shows where text that is not there yet will go: a line at the
// place with three dots that swell and fade over it. The person can go on
// editing, and the mark stays with the text around it (Place).
//
// It is the editor's half of dictation and of whatever else answers late. The
// document holds nothing of it: it is not saved, not undone and not sent to
// people who edit the same document.
//
// **invariant:** a mark ends once, with Insert or Remove. After that both do
// nothing.
type InsertionMark struct {
	place *Place
	state InsertionState
	frame int
}

// MarkInsertion puts a mark at p.
func (e *Editor) MarkInsertion(p Position, state InsertionState) *InsertionMark {
	m := &InsertionMark{place: e.Track(p), state: state}
	e.insertionMarks = append(e.insertionMarks, m)
	e.Repaint()
	return m
}

// SetState says what the mark waits for now.
func (m *InsertionMark) SetState(s InsertionState) {
	m.state = s
	m.place.ed.Repaint()
}

// Neighbors are the characters on both sides of the mark, 0 at an end of the
// paragraph, for a caller that keeps the words apart.
func (m *InsertionMark) Neighbors() (before, after rune) {
	m.place.follow()
	text, at := m.place.text, m.place.at
	if at > 0 && at <= len(text) && text[at-1] != placeBlock {
		before = text[at-1]
	}
	if at >= 0 && at < len(text) && text[at] != placeBlock {
		after = text[at]
	}
	return before, after
}

// Remove takes the mark away.
func (m *InsertionMark) Remove() { m.end() }

func (m *InsertionMark) end() bool {
	e := m.place.ed
	for i, o := range e.insertionMarks {
		if o == m {
			e.insertionMarks = append(e.insertionMarks[:i:i], e.insertionMarks[i+1:]...)
			e.Repaint()
			return true
		}
	}
	return false
}

// Insert types text where the mark is and takes the mark away. It is one step
// to undo, and a suggestion while the editor is Suggesting. A caret at the mark
// goes to the end of the text, one that the person has put elsewhere stays.
//
// It reports whether the text went in: not when the mark had ended, and not
// when the editor may no longer be edited.
func (m *InsertionMark) Insert(text string) bool {
	e := m.place.ed
	if !m.end() || text == "" || !e.effectiveEditable() {
		return false
	}
	p, ok := m.place.Position()
	if !ok {
		return false
	}
	_, at := placeText(e.Doc, p)
	_, caret := placeText(e.Doc, e.Selection.Focus)
	keep, focus := e.Track(e.Selection.Anchor), e.Track(e.Selection.Focus)
	stay := caret != at || !e.Selection.IsCollapsed()
	gen := e.validateGen
	e.beginUndoGroup()
	e.InsertText(p, text)
	e.endUndoGroup()
	if gen == e.validateGen {
		return false
	}
	if stay {
		a, _ := keep.Position()
		f, _ := focus.Position()
		e.Selection = Range{Anchor: a, Focus: f}
	}
	return true
}

// tickInsertionMarks moves the dots on. It runs every frame.
func (e *Editor) tickInsertionMarks() {
	for _, m := range e.insertionMarks {
		m.frame++
	}
	if len(e.insertionMarks) > 0 {
		e.Repaint()
	}
}

// paintInsertionMarks draws the marks over the text. The dots are above the
// line, as the name of another person's caret is, and under it at the top edge.
func (e *Editor) paintInsertionMarks(layer canvas.Surface) {
	for _, m := range e.insertionMarks {
		p, ok := m.place.Position()
		if _, laid := e.layoutCache[p.NodeID]; !ok || !laid {
			continue
		}
		tk := theme.Active().Tokens
		ink, on := tk.Error, tk.OnError
		if m.state == InsertionWorking {
			ink, on = tk.Primary, tk.OnPrimary
		}
		pt := e.pointForPosition(p)
		line := e.caretHeight(p)
		stripe := max(tk.Space(0.5), 1)
		fillRect(layer, float64(pt.X), float64(pt.Y), float64(stripe), float64(line), ink)

		dot, gap := max(tk.Space(1), 1), max(tk.Space(0.75), 1)
		box := render.Rect{X: pt.X, W: 3*dot + 4*gap, H: dot + 2*gap}
		if box.Y = pt.Y - box.H; box.Y < 0 {
			box.Y = pt.Y + line
		}
		if over := box.X + box.W - e.Bounds().W; over > 0 {
			box.X -= over
		}
		render.DrawRoundedFilled(layer, box, box.H/2, ink)
		period := max(tk.MotionDurationLong, 1) * 2
		for i := range 3 {
			phase := 2 * math.Pi * (float64(m.frame%period)/float64(period) - float64(i)/6)
			strength := 0.35 + 0.65*(0.5-0.5*math.Cos(phase))
			r := render.Rect{X: box.X + gap + i*(dot+gap), Y: box.Y + gap, W: dot, H: dot}
			render.DrawRoundedFilled(layer, r, dot/2, render.WithOpacity(on, strength))
		}
	}
}
