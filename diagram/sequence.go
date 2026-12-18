package diagram

import (
	"fmt"

	"github.com/ricochet2200/glimmer/theme"
)

// Sequence is the sequence-diagram payload of a [Doc]: its own model, not a
// graph, because a sequence diagram is an ordered script and not a set of
// nodes and edges.
//
// Participants are in the order they were first mentioned, which is the order
// they are drawn left to right. The body is Items, in the order a reader
// reads it down the page. A fragment (loop, alt, ...) holds its own items, so
// the nesting the text has is the nesting the model has: a layout recurses over
// it to give each fragment its rows, and a writer closes each one with its own
// `end`. The alternative, begin and end markers in one flat list, can say a
// diagram that is not one (an `end` with no beginning), and every consumer
// would have to match the markers back up.
//
// Created and destroyed participants are items ([SeqCreate], [SeqDestroy]),
// not flags of the participant: what matters to a drawing is the row at which
// the participant appears or ends, and an item has a row.
type Sequence struct {
	Participants []*Participant
	Boxes        []*SeqBox
	Items        []SeqItem
	// Settings are the diagram-wide choices the document's `config` makes for
	// sequence diagrams. A document that makes none has the zero value.
	Settings SeqSettings
}

// SeqSetting is one on-or-off setting that a document may leave alone, so that
// the default, which differs from setting to setting, stays the reader's to
// state.
type SeqSetting int

// Setting values. The zero value is a document that does not say.
const (
	SeqSettingDefault SeqSetting = iota
	SeqSettingOn
	SeqSettingOff
)

// Or is the setting as a bool, def when the document did not say.
func (s SeqSetting) Or(def bool) bool {
	switch s {
	case SeqSettingOn:
		return true
	case SeqSettingOff:
		return false
	}
	return def
}

// SeqSettings are the `sequence` settings of Mermaid's config that change what
// is drawn and are read from the front matter's `config:` and from `%%{init}%%`
// directives, the directive winning. They are not statements of the diagram, so
// the writer never emits them: the front matter and the directive that carry
// them are kept as written.
type SeqSettings struct {
	// Wrap is `sequence.wrap`: texts wrap unless marked `nowrap:` (default off).
	Wrap SeqSetting
	// MirrorActors is `sequence.mirrorActors`: the participants are drawn again
	// at the bottom (default on).
	MirrorActors SeqSetting
	// ShowSequenceNumbers is `sequence.showSequenceNumbers`: every message is
	// numbered from 1 as if the text began with `autonumber` (default off).
	ShowSequenceNumbers SeqSetting
	// HideUnusedParticipants is `sequence.hideUnusedParticipants`: a participant
	// that no message starts or ends at is left out (default off).
	HideUnusedParticipants SeqSetting
}

// ParticipantKind is a participant's symbol. A kind the model has no constant
// for (the text can name any) is kept as written and drawn as a participant.
type ParticipantKind string

// Participant kinds; the empty kind reads as PartParticipant.
const (
	PartParticipant ParticipantKind = "participant"
	PartActor       ParticipantKind = "actor"
	PartBoundary    ParticipantKind = "boundary"
	PartControl     ParticipantKind = "control"
	PartEntity      ParticipantKind = "entity"
	PartDatabase    ParticipantKind = "database"
	PartCollections ParticipantKind = "collections"
	PartQueue       ParticipantKind = "queue"
)

// SeqWrap says whether a text was marked to wrap (`wrap:`) or not (`nowrap:`);
// the zero value is unmarked, which follows the diagram's default (no wrap).
type SeqWrap int

// Wrap marks.
const (
	SeqWrapDefault SeqWrap = iota
	SeqWrapOn
	SeqWrapOff
)

// Participant is one lifeline.
type Participant struct {
	// Key is the stable identity the parser assigns ("p0", "p1", ...); empty
	// for a participant added in code. Renaming a participant changes ID and
	// not Key, which is how a writer knows it is the same one.
	Key string
	ID  string
	// Kind is the symbol; empty reads as PartParticipant.
	Kind ParticipantKind
	// Label is the text drawn: the alias (`participant A as Alice`), else the ID.
	Label Text
	Wrap  SeqWrap
	// Box is the ID of the SeqBox that holds the participant; empty for none.
	Box string
	// Links are the `link` and `links` entries, in the order given; a later
	// entry of a label replaces the earlier one in place.
	Links []SeqLink
	// Properties are the `properties` entries, in order; a later entry of a
	// key replaces the earlier one in place.
	Properties []SeqProperty
	// Details is what a `details` statement named: the id of an HTML element
	// that holds JSON. A document in glimmer has no such element, so it is
	// kept and never read.
	Details string
}

// SeqLink is a labelled URL attached to a participant.
type SeqLink struct{ Label, URL string }

// SeqProperty is one key of a participant's `properties`; Value is the JSON
// text of the value, so a string keeps its quotes and `1` is not `"1"`.
type SeqProperty struct{ Key, Value string }

// SeqBox groups participants under a name and a colour (`box ... end`).
type SeqBox struct {
	// ID names the box in Participant.Box. The parser assigns "b0", "b1", ...; a
	// box made in code chooses its own, which must not be empty.
	ID string
	// Name is the title, empty for none.
	Name Text
	Wrap SeqWrap
	// Color is the colour as written (`Aqua`, `rgb(1,2,3)`, `transparent`);
	// empty means none was written, which draws transparent.
	Color string
	// Fill is Color parsed; nil when none was written or it does not parse.
	Fill *theme.ColorValue
}

// SeqItem is one entry of a sequence's body: a [SeqMessage], [SeqNote],
// [SeqActivation], [SeqFragment], [SeqAutonumber], [SeqCreate] or [SeqDestroy].
//
// **invariant:** only this package implements it; a consumer type-switches over
// the seven concrete types.
// **invariant:** SeqKey is the parser's identity for the item ("i0", "i1", ...
// in text order, a fragment before its contents) and is empty for an item added
// in code.
type SeqItem interface {
	SeqKey() string
	cloneItem() SeqItem
}

// Head is the decoration at the arrow end of a message.
type SeqHead int

// Message heads. HeadNone is an open line (`->`), HeadAsync the open arrow
// head `)`, and the four half heads draw one barb above or below the line, solid
// (`-|\`, `-|/`) or as a stick (`-\\`, `-//`).
const (
	HeadArrow SeqHead = iota
	HeadNone
	HeadCross
	HeadAsync
	HeadSolidTop
	HeadSolidBottom
	HeadStickTop
	HeadStickBottom
)

// SeqEnds says which end of a message carries the head.
type SeqEnds int

// Head ends. EndsFrom is the reverse spelling of a half arrow (`/|-`), EndsBoth
// the bidirectional arrow (`<<->>`).
const (
	EndsTo SeqEnds = iota
	EndsFrom
	EndsBoth
)

// SeqCentral marks a message that ends at a central connection: a small
// circle on the lifeline (`->>()`, `()->>`, `()->>()`).
type SeqCentral int

// Central connections.
const (
	CentralNone SeqCentral = iota
	CentralTo
	CentralFrom
	CentralBoth
)

// SeqMessage is an arrow between two participants (the same one for a
// message to self).
type SeqMessage struct {
	Key      string
	From, To string
	Text     Text
	Wrap     SeqWrap
	// Line is LineSolid or LineDotted.
	Line LineKind
	Head SeqHead
	Ends SeqEnds
	// Central is where the arrow ends on a central connection.
	Central SeqCentral
	// Activate is the `+` shorthand: the target is activated by the message.
	Activate bool
	// Deactivate is the `-` shorthand: the sender is deactivated by the message.
	Deactivate bool
}

// SeqPlacement is where a note sits.
type SeqPlacement int

// Note placements.
const (
	NoteLeftOf SeqPlacement = iota
	NoteRightOf
	NoteOver
)

// SeqNote is a note beside or across lifelines. Participants holds one ID,
// or for NoteOver one or two.
type SeqNote struct {
	Key          string
	Placement    SeqPlacement
	Participants []string
	Text         Text
	Wrap         SeqWrap
}

// SeqActivation is an `activate` or `deactivate` statement; the `+` and `-`
// shorthands are flags of the message instead.
type SeqActivation struct {
	Key         string
	Participant string
	// On is true for `activate` and false for `deactivate`.
	On bool
}

// FragmentKind is the keyword of a fragment.
type FragmentKind int

// Fragment kinds. A loop, opt, break and rect have one section; alt (`else`),
// par and par_over (`and`) and critical (`option`) have more.
const (
	FragLoop FragmentKind = iota
	FragAlt
	FragOpt
	FragPar
	FragParOver
	FragCritical
	FragBreak
	FragRect
)

// SeqFragment is a labelled block of items: its first section is Items under
// Label, and each Branch is a further section (`else`, `and`, `option`) with
// a label of its own. For FragRect the label is the colour.
type SeqFragment struct {
	Key   string
	Kind  FragmentKind
	Label Text
	Wrap  SeqWrap
	// Fill is the colour of a FragRect, parsed from Label; nil otherwise or
	// when it does not parse.
	Fill     *theme.ColorValue
	Items    []SeqItem
	Branches []*SeqBranch
}

// SeqBranch is a further section of a fragment.
type SeqBranch struct {
	Key   string
	Label Text
	Wrap  SeqWrap
	Items []SeqItem
}

// SeqAutonumber is an `autonumber` statement: it numbers the messages that
// follow, from Start by Step when they are given, or switches numbering off.
type SeqAutonumber struct {
	Key               string
	Off               bool
	Start, Step       float64
	HasStart, HasStep bool
}

// SeqCreate marks the participant that the next message creates: the
// participant appears at that message's row and not at the top. Its kind, alias
// and the rest are the participant's own.
type SeqCreate struct {
	Key         string
	Participant string
}

// SeqDestroy marks the participant that the next message destroys: its lifeline
// ends at that message's row.
type SeqDestroy struct {
	Key         string
	Participant string
}

// SeqKey implements [SeqItem].
func (m *SeqMessage) SeqKey() string { return m.Key }

// SeqKey implements [SeqItem].
func (n *SeqNote) SeqKey() string { return n.Key }

// SeqKey implements [SeqItem].
func (a *SeqActivation) SeqKey() string { return a.Key }

// SeqKey implements [SeqItem].
func (f *SeqFragment) SeqKey() string { return f.Key }

// SeqKey implements [SeqItem].
func (a *SeqAutonumber) SeqKey() string { return a.Key }

// SeqKey implements [SeqItem].
func (c *SeqCreate) SeqKey() string { return c.Key }

// SeqKey implements [SeqItem].
func (d *SeqDestroy) SeqKey() string { return d.Key }

// Participant returns the participant with the given ID, or nil.
func (s *Sequence) Participant(id string) *Participant {
	for _, p := range s.Participants {
		if p.ID == id {
			return p
		}
	}
	return nil
}

// Walk calls fn for every item in reading order, a fragment before its
// contents and each branch's items after the previous section's; depth is the
// fragment nesting of the item.
func (s *Sequence) Walk(fn func(it SeqItem, depth int)) {
	var walk func(items []SeqItem, depth int)
	walk = func(items []SeqItem, depth int) {
		for _, it := range items {
			fn(it, depth)
			if f, ok := it.(*SeqFragment); ok {
				walk(f.Items, depth+1)
				for _, b := range f.Branches {
					walk(b.Items, depth+1)
				}
			}
		}
	}
	walk(s.Items, 0)
}

// MessageCount is the number of messages in the diagram, fragments included.
func (s *Sequence) MessageCount() int {
	n := 0
	s.Walk(func(it SeqItem, _ int) {
		if _, ok := it.(*SeqMessage); ok {
			n++
		}
	})
	return n
}

func (s *Sequence) clone() *Sequence {
	c := &Sequence{}
	if s.Participants != nil {
		c.Participants = make([]*Participant, len(s.Participants))
		for i, p := range s.Participants {
			v := *p
			v.Links = append([]SeqLink(nil), p.Links...)
			v.Properties = append([]SeqProperty(nil), p.Properties...)
			c.Participants[i] = &v
		}
	}
	if s.Boxes != nil {
		c.Boxes = make([]*SeqBox, len(s.Boxes))
		for i, b := range s.Boxes {
			v := *b
			v.Fill = cloneColor(b.Fill)
			c.Boxes[i] = &v
		}
	}
	c.Items = cloneItems(s.Items)
	c.Settings = s.Settings
	return c
}

func cloneColor(c *theme.ColorValue) *theme.ColorValue {
	if c == nil {
		return nil
	}
	v := *c
	return &v
}

func cloneItems(in []SeqItem) []SeqItem {
	if in == nil {
		return nil
	}
	out := make([]SeqItem, len(in))
	for i, it := range in {
		out[i] = it.cloneItem()
	}
	return out
}

func (m *SeqMessage) cloneItem() SeqItem    { v := *m; return &v }
func (a *SeqActivation) cloneItem() SeqItem { v := *a; return &v }
func (a *SeqAutonumber) cloneItem() SeqItem { v := *a; return &v }
func (c *SeqCreate) cloneItem() SeqItem     { v := *c; return &v }
func (d *SeqDestroy) cloneItem() SeqItem    { v := *d; return &v }
func (n *SeqNote) cloneItem() SeqItem {
	v := *n
	v.Participants = cloneStrings(n.Participants)
	return &v
}
func (f *SeqFragment) cloneItem() SeqItem {
	v := *f
	v.Fill = cloneColor(f.Fill)
	v.Items = cloneItems(f.Items)
	if f.Branches != nil {
		v.Branches = make([]*SeqBranch, len(f.Branches))
		for i, b := range f.Branches {
			c := *b
			c.Items = cloneItems(b.Items)
			v.Branches[i] = &c
		}
	}
	return &v
}

// validate reports the sequence's structural faults: empty or repeated ids and
// keys, an item that names a participant or box that does not exist, and a note
// with the wrong number of participants. Activations, creates and destroys may
// name a participant nothing declared, because Mermaid reads such a statement
// without declaring one.
func (s *Sequence) validate() []error {
	var errs []error
	add := func(format string, a ...any) { errs = append(errs, fmt.Errorf("diagram: "+format, a...)) }
	ids := map[string]bool{}
	keys := map[string]bool{}
	for _, p := range s.Participants {
		switch {
		case p == nil:
			add("nil participant")
			continue
		case p.ID == "":
			add("participant with empty ID")
		case ids[p.ID]:
			add("duplicate participant %q", p.ID)
		}
		ids[p.ID] = true
		if p.Key != "" {
			if keys["p:"+p.Key] {
				add("duplicate participant key %q", p.Key)
			}
			keys["p:"+p.Key] = true
		}
	}
	boxes := map[string]bool{}
	for _, b := range s.Boxes {
		if b == nil {
			add("nil box")
			continue
		}
		if b.ID == "" {
			add("box with empty ID")
		}
		if boxes[b.ID] {
			add("duplicate box %q", b.ID)
		}
		boxes[b.ID] = true
	}
	for _, p := range s.Participants {
		if p != nil && p.Box != "" && !boxes[p.Box] {
			add("participant %q is in unknown box %q", p.ID, p.Box)
		}
	}
	need := func(what, id string) {
		if !ids[id] {
			add("%s names unknown participant %q", what, id)
		}
	}
	itemKeys := map[string]bool{}
	var check func(items []SeqItem)
	check = func(items []SeqItem) {
		for _, it := range items {
			if it == nil {
				add("nil item")
				continue
			}
			if k := it.SeqKey(); k != "" {
				if itemKeys[k] {
					add("duplicate item key %q", k)
				}
				itemKeys[k] = true
			}
			switch v := it.(type) {
			case *SeqMessage:
				need("message", v.From)
				need("message", v.To)
			case *SeqNote:
				if v.Placement == NoteOver && (len(v.Participants) < 1 || len(v.Participants) > 2) || v.Placement != NoteOver && len(v.Participants) != 1 {
					add("note has %d participants", len(v.Participants))
				}
				for _, id := range v.Participants {
					need("note", id)
				}
			case *SeqCreate:
				need("create", v.Participant)
			case *SeqFragment:
				check(v.Items)
				for _, b := range v.Branches {
					if b == nil {
						add("nil branch")
						continue
					}
					check(b.Items)
				}
			}
		}
	}
	check(s.Items)
	return errs
}
