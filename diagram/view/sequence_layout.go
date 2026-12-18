package view

import (
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// This file is the result of laying out a sequence diagram and the way in to
// it. The work is in two passes, because nothing horizontal depends on anything
// vertical: sequence_columns.go measures the texts, sizes the columns and the
// fragment frames' sides, and sequence_rows.go then walks the items once, top
// to bottom, and gives each its rows.

// seqLayout is the geometry of a sequence diagram: everything a drawing needs,
// in one pixel space whose origin is the diagram's top left corner.
//
// Every element names the model item it came from, so a click, a link or a test
// can go from a rectangle to its statement and back. Elements of one kind are
// in the order they paint: a fragment before the fragments inside it, an
// activation bar before the bars nested on it. Between kinds the order that
// reads is boxes, the fills of rect fragments, lifelines, bars, fragment
// borders, notes, messages, heads.
//
// Horizontal and vertical are apart: an item's X comes from its participants
// and its Y from its place in the text, so two items never share a row.
//
// **invariant:** Rows is in reading order and its spans never touch: each
// starts below the one before it ends.
// **invariant:** no text meets another text, a note meets no note, and a head
// meets no head.
// **invariant:** a text meets no message line and no lifeline segment: a
// lifeline is broken behind a text that lies across it.
// **invariant:** a fragment's frame contains every row of its items and the
// whole width of what they draw, with a margin, so a nested frame is strictly
// inside its parent on all four sides.
// **invariant:** an activation bar lies on its lifeline (its level times half a
// bar to the right) and between the lifeline's Top and Bottom.
// **invariant:** a message's line attaches at an Edge, which is its
// participant's lifeline, the side of the bar open there, or the symbol of the
// participant it creates; the drawn line starts at X, clear of a badge or a
// central circle that sits on the Edge.
// **invariant:** Size contains every element with the margin around it, and is
// zero for a diagram with nothing in it.
type seqLayout struct {
	Size         render.Size
	Participants []seqColumn
	Boxes        []seqGroup
	Fragments    []seqFrame
	Bars         []seqBar
	Messages     []seqArrow
	Notes        []seqNoteBox
	Rows         []seqRow
}

// seqRowKind says what a row holds.
type seqRowKind int

const (
	seqRowMessage seqRowKind = iota
	seqRowNote
	seqRowFragment // a fragment's top: its tab and label
	seqRowBranch   // a divider and its label
)

// seqRow is one step down the page: the span Top to Bottom holds the item and
// nothing else but the lifelines, bars and frames that pass through. A rect
// fragment has no header, so its row has no height.
type seqRow struct {
	Kind        seqRowKind
	Item        diagram.SeqItem
	Branch      *diagram.SeqBranch // set for seqRowBranch
	Top, Bottom int
}

// seqSpan is a stretch of a vertical line.
type seqSpan struct{ Top, Bottom int }

// seqText is a text and the box it fills. A drawing builds the rich label of
// Text in the Body role, wraps it at WrapW (zero: never) and lays it out in
// Rect, which is exactly its size. A text with nothing to draw has a zero Rect.
type seqText struct {
	Text  diagram.Text
	WrapW int
	Rect  render.Rect
}

// seqTag is a short word in a shape of its own, in the Label role: a
// fragment's keyword or a message's number. Rect is the shape and TextRect the
// word centred in it.
type seqTag struct {
	Text           string
	Rect, TextRect render.Rect
}

// seqColumn is a participant: its heads and its lifeline at X.
type seqColumn struct {
	Participant *diagram.Participant
	X           int
	Header      seqHead
	// Footer mirrors the header at the bottom; HasFooter is false for a
	// participant that was destroyed, whose lifeline ends at Cross instead.
	Footer    seqHead
	HasFooter bool
	// Top and Bottom are the lifeline's ends, and Segments what of it to
	// draw: the rest is behind a text.
	Top, Bottom int
	Segments    []seqSpan
	// Cross is the X that ends a destroyed participant's lifeline, centred on
	// Bottom; zero otherwise.
	Cross render.Rect
	// CreatedBy and DestroyedBy are the messages at whose rows the participant
	// appears and ends; nil for one that is there from the top or to the end.
	CreatedBy, DestroyedBy *diagram.SeqMessage
}

// seqHead is a participant's box or symbol with its label. Box is the whole of
// it. A participant, collections and queue hold the label inside Symbol; an
// actor, boundary, control, entity and database have it under Symbol.
type seqHead struct {
	Box    render.Rect
	Symbol render.Rect
	// Back is the sheet behind a collections symbol; zero for other kinds.
	Back  render.Rect
	Label seqText
}

// seqGroup is the frame of a `box` around participants that stand side by
// side. A box whose participants are split by others has one seqGroup for each
// stretch, and its title on the first.
type seqGroup struct {
	Box   *diagram.SeqBox
	Rect  render.Rect
	Title seqText
}

// seqFrame is a fragment: its border, or for a rect its background. Tab and
// Label are zero for a rect. Depth is how many fragments it is inside.
type seqFrame struct {
	Fragment *diagram.SeqFragment
	Row      int
	Depth    int
	Rect     render.Rect
	Tab      seqTag
	Label    seqText
	Dividers []seqDivider
}

// seqDivider is the dashed line that starts a fragment's further section; it
// runs the width of the frame.
type seqDivider struct {
	Branch *diagram.SeqBranch
	Row    int
	Y      int
	Label  seqText
}

// seqBar is one activation. Opened and Closed are the items that start and end
// it: a [diagram.SeqActivation], or the message that carries the shorthand.
// Closed is nil for a bar nothing closes, which runs to the lifeline's end.
type seqBar struct {
	Participant    *diagram.Participant
	Opened, Closed diagram.SeqItem
	// Level is how many bars of the same lifeline it sits on.
	Level int
	Rect  render.Rect
}

// seqArrow is a message. A message between two participants is the line from
// From to To, at one Y. A message to self (Self) leaves From to the right,
// turns at LoopX and comes back to To, lower down.
type seqArrow struct {
	Message  *diagram.SeqMessage
	Row      int
	From, To seqEnd
	Self     bool
	LoopX    int
	Text     seqText
	// Badge is the message's number; its Text is empty when it has none.
	Badge seqTag
}

// seqEnd is one end of a message's line.
type seqEnd struct {
	// X and Y are where the drawn line ends, and the tip of the head if it has
	// one.
	X, Y int
	// Edge is the x of what the line attaches to.
	Edge int
	// Head is the decoration to draw here, or diagram.HeadNone.
	Head diagram.SeqHead
	// Circle is the circle of a central connection; zero for none.
	Circle render.Rect
}

// seqNoteBox is a note: its box, and its text inside.
type seqNoteBox struct {
	Note *diagram.SeqNote
	Row  int
	Rect render.Rect
	Text seqText
}

// seqMeasurer sizes text for the layout.
//
// **invariant:** the same text and width give the same size, and a wider wrap
// width never gives a text wider than the larger of that width and its longest
// word.
type seqMeasurer interface {
	// Label is the size of t in the Body role, its lines wrapped at wrapW, or
	// not at all when wrapW is zero. A word longer than wrapW is not broken.
	Label(t diagram.Text, wrapW int) render.Size
	// Small is the size of one line in the Label role.
	Small(s string) render.Size
}

// seqLabelMeasurer measures with the labels the view draws, so a box the
// layout gives a text is the size that text takes.
type seqLabelMeasurer struct{}

// Label implements [seqMeasurer].
func (seqLabelMeasurer) Label(t diagram.Text, wrapW int) render.Size {
	l := newRichLabel("", t, false, false)
	if l.IsEmpty() {
		return render.Size{}
	}
	return l.arrange(wrapW)
}

// Small implements [seqMeasurer].
func (seqLabelMeasurer) Small(s string) render.Size {
	h, _ := theme.UITextMetrics(theme.UITextStyleLabel)
	return render.Size{W: render.MeasureUITextWidthSmall(s), H: h}
}

// seqSpace is the layout's spacing in pixels; newSeqSpace resolves it from a
// theme's grid.
type seqSpace struct {
	margin int // around the whole diagram

	headMinW, headPadX, headPadY int // a participant's box around its label
	headGap                      int // least room between two heads
	symbol, symbolGap            int // a symbol's side, and its label's distance
	sheet, cap                   int // collections' second sheet; queue's round ends
	footGap                      int // last row to footer

	rowGap            int // above every row
	textPadX, textGap int // a message's text from its line's ends, and above it
	headHalf          int // half an arrowhead's width
	loopW, loopH      int // a message to self
	circleR           int // a central connection
	badgePadX         int

	barHalf, barTail, barMin int // half a bar's width, its overshoot, its least height
	cross                    int // half the cross of a destroyed participant

	notePadX, notePadY, noteMinW int
	noteGap                      int // a note beside a lifeline, from it
	noteOver                     int // a note over two, past their lifelines

	frameX, frameBottom int // a fragment's margin around its contents
	tabPadX, tabPadY    int
	labelPad            int // around a fragment's label
	labelMinWrap        int // a fragment's label never wraps narrower
	labelMinClear       int // except to stand between two bars, down to this

	boxPad int // a box around its participants
	clear  int // anything from a neighbour's lifeline or bar
	wrapW  int // a text marked to wrap
}

// newSeqSpace resolves the spacing from tk's grid. The proportions are
// Mermaid's (a 10 px bar, 10 px frame margins, 200 px wrapping); its 150 px
// least width of a participant and the 50 px between two are smaller here,
// because glimmer's Body text is smaller than Mermaid's 16 px.
func newSeqSpace(tk theme.Tokens) seqSpace {
	// A grid of one pixel would round the half units to nothing, and the
	// order of rows rests on every gap being there.
	px := func(mult float64) int { return max(1, tk.Space(mult)) }
	return seqSpace{
		margin:   px(2),
		headMinW: px(20), headPadX: px(4), headPadY: px(2.5),
		headGap: px(8),
		symbol:  px(10), symbolGap: px(1),
		sheet: px(1.5), cap: px(2),
		footGap: px(5),
		rowGap:  px(4), textPadX: px(3), textGap: px(1), headHalf: px(1),
		loopW: px(10), loopH: px(5),
		circleR: px(1.25), badgePadX: px(1),
		barHalf: px(1.25), barTail: px(1), barMin: px(4),
		cross:    px(2),
		notePadX: px(2.5), notePadY: px(2), noteMinW: px(16),
		noteGap: px(3), noteOver: px(6),
		frameX: px(3), frameBottom: px(3),
		tabPadX: px(2), tabPadY: px(0.5), labelPad: px(2), labelMinWrap: px(32), labelMinClear: px(24),
		boxPad: px(2.5), clear: px(2), wrapW: px(wrapMult),
	}
}

// seqOptions is what a layout needs beside the diagram.
type seqOptions struct {
	Space   seqSpace
	Measure seqMeasurer
	// Wrap is the diagram's default for a text with no `wrap:` or `nowrap:`
	// mark (Mermaid's `sequence.wrap` setting, off unless the document sets
	// it).
	Wrap bool
	// NoFooter leaves out the heads mirrored at the bottom (Mermaid's
	// `mirrorActors: false`); the lifelines still run to the bottom.
	NoFooter bool
	// NumberAll numbers every message from 1, as if the text began with
	// `autonumber`, and an `autonumber off` does not turn it off (Mermaid's
	// `showSequenceNumbers: true`).
	NumberAll bool
	// HideUnused leaves out a participant no message starts or ends at
	// (Mermaid's `hideUnusedParticipants: true`). What names one that is left
	// out is left out with it.
	HideUnused bool
}

// layoutSequence computes the geometry of s.
//
// It is a pure function of its arguments: it reads no theme, clock or global,
// and leaves s as it was. The model need not be valid: an item that names a
// participant s does not have is left out (a number is not spent on it), and a
// diagram with no participants has only the frames of its fragments.
//
// Time is linear in the items, plus for each message and fragment the
// participants it spans.
func layoutSequence(s *diagram.Sequence, o seqOptions) *seqLayout {
	out := &seqLayout{}
	if s == nil {
		return out
	}
	p := newSeqPlan(s, o)
	p.read(s)
	p.measureItems()
	p.placeColumns()
	p.placeFrames()
	r := newSeqRows(p, out)
	r.run()
	return out
}
