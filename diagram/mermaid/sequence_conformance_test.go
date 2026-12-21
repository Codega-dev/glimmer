package mermaid

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
)

// Parser conformance of the sequence reader against Mermaid 12.4.1, on the same
// plan as TestConformance_ER: the fixtures under testdata/conformance/sequence
// hold what Mermaid's own database holds after parsing (participants, boxes,
// the message list the renderer walks, and where each created and destroyed
// participant sits in it), written by testdata/conformance/gen/gen.mjs; the test
// projects our reading of the file to the same shape and compares.

type seqFixture struct {
	OK        bool         `json:"ok"`
	Error     string       `json:"error"`
	Title     string       `json:"title"`
	AccTitle  string       `json:"accTitle"`
	AccDescr  string       `json:"accDescr"`
	Actors    []seqFxActor `json:"actors"`
	Boxes     []seqFxBox   `json:"boxes"`
	Messages  []seqFxMsg   `json:"messages"`
	Created   [][]any      `json:"created"`
	Destroyed [][]any      `json:"destroyed"`
}

type seqFxActor struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Wrap        bool           `json:"wrap"`
	Type        string         `json:"type"`
	Box         *int           `json:"box"`
	Links       map[string]any `json:"links"`
	Properties  map[string]any `json:"properties"`
}

type seqFxBox struct {
	Name      string   `json:"name"`
	Wrap      bool     `json:"wrap"`
	Fill      string   `json:"fill"`
	ActorKeys []string `json:"actorKeys"`
}

type seqFxMsg struct {
	Type      *int            `json:"type"`
	From      *string         `json:"from"`
	To        *string         `json:"to"`
	Message   json.RawMessage `json:"message"`
	Wrap      bool            `json:"wrap"`
	Activate  *bool           `json:"activate"`
	Placement *int            `json:"placement"`
	Central   *int            `json:"central"`
}

// seqConformanceKnown lists the files whose reading differs from Mermaid's on
// purpose, with the reason; the test fails on one that no longer differs.
var seqConformanceKnown = map[string]string{}

// Mermaid's LINETYPE numbers, written out here and not read from the reader's
// own table.
const (
	ltSolid          = 0
	ltDotted         = 1
	ltNote           = 2
	ltSolidCross     = 3
	ltDottedCross    = 4
	ltSolidOpen      = 5
	ltDottedOpen     = 6
	ltLoopStart      = 10
	ltLoopEnd        = 11
	ltAltStart       = 12
	ltAltElse        = 13
	ltAltEnd         = 14
	ltOptStart       = 15
	ltOptEnd         = 16
	ltActiveStart    = 17
	ltActiveEnd      = 18
	ltParStart       = 19
	ltParAnd         = 20
	ltParEnd         = 21
	ltRectStart      = 22
	ltRectEnd        = 23
	ltSolidPoint     = 24
	ltDottedPoint    = 25
	ltAutonumber     = 26
	ltCriticalStart  = 27
	ltCriticalOption = 28
	ltCriticalEnd    = 29
	ltBreakStart     = 30
	ltBreakEnd       = 31
	ltParOverStart   = 32
	ltBiSolid        = 33
	ltBiDotted       = 34
	ltCentral        = 59
	ltCentralReverse = 60
	ltCentralDual    = 61
)

// seqFragTypes is the LINETYPE of a fragment's start, its further sections and
// its end.
var seqFragTypes = map[diagram.FragmentKind][3]int{
	diagram.FragLoop: {ltLoopStart, 0, ltLoopEnd}, diagram.FragAlt: {ltAltStart, ltAltElse, ltAltEnd},
	diagram.FragOpt: {ltOptStart, 0, ltOptEnd}, diagram.FragPar: {ltParStart, ltParAnd, ltParEnd},
	diagram.FragParOver: {ltParOverStart, ltParAnd, ltParEnd}, diagram.FragCritical: {ltCriticalStart, ltCriticalOption, ltCriticalEnd},
	diagram.FragBreak: {ltBreakStart, 0, ltBreakEnd}, diagram.FragRect: {ltRectStart, 0, ltRectEnd},
}

// seqHalfTypes is LINETYPE of each half arrow: [dotted][head-1][reverse].
var seqHalfTypes = map[[3]int]int{
	// solid: top, bottom, stick top, stick bottom; forward then reverse
	{0, int(diagram.HeadSolidTop), 0}: 41, {0, int(diagram.HeadSolidBottom), 0}: 42,
	{0, int(diagram.HeadStickTop), 0}: 43, {0, int(diagram.HeadStickBottom), 0}: 44,
	{0, int(diagram.HeadSolidTop), 1}: 45, {0, int(diagram.HeadSolidBottom), 1}: 46,
	{0, int(diagram.HeadStickTop), 1}: 47, {0, int(diagram.HeadStickBottom), 1}: 48,
	{1, int(diagram.HeadSolidTop), 0}: 51, {1, int(diagram.HeadSolidBottom), 0}: 52,
	{1, int(diagram.HeadStickTop), 0}: 53, {1, int(diagram.HeadStickBottom), 0}: 54,
	{1, int(diagram.HeadSolidTop), 1}: 55, {1, int(diagram.HeadSolidBottom), 1}: 56,
	{1, int(diagram.HeadStickTop), 1}: 57, {1, int(diagram.HeadStickBottom), 1}: 58,
}

func seqLineType(m *diagram.SeqMessage) int {
	dotted := 0
	if m.Line == diagram.LineDotted {
		dotted = 1
	}
	switch m.Head {
	case diagram.HeadArrow:
		if m.Ends == diagram.EndsBoth {
			return []int{ltBiSolid, ltBiDotted}[dotted]
		}
		return []int{ltSolid, ltDotted}[dotted]
	case diagram.HeadNone:
		return []int{ltSolidOpen, ltDottedOpen}[dotted]
	case diagram.HeadCross:
		return []int{ltSolidCross, ltDottedCross}[dotted]
	case diagram.HeadAsync:
		return []int{ltSolidPoint, ltDottedPoint}[dotted]
	}
	rev := 0
	if m.Ends == diagram.EndsFrom {
		rev = 1
	}
	return seqHalfTypes[[3]int{dotted, int(m.Head), rev}]
}

// seqProjMsg is one message of the database's list, as the fixture holds it.
type seqProjMsg struct {
	Type      *int
	From, To  *string
	Message   string
	Num       map[string]any // autonumber's {start, step, visible}
	Wrap      bool
	Activate  *bool
	Placement *int
	Central   *int
}

func ip(v int) *int       { return &v }
func sp(v string) *string { return &v }
func bp(v bool) *bool     { return &v }

// seqProject lists the messages Mermaid's database would hold for the model,
// and the index of each created and destroyed participant in it.
func seqProject(s *diagram.Sequence) (msgs []seqProjMsg, created, destroyed map[string]int) {
	created, destroyed = map[string]int{}, map[string]int{}
	signal := func(from, to string, text string, wrap bool, typ int) {
		m := seqProjMsg{Type: ip(typ), Message: text, Wrap: wrap, Activate: bp(false), Central: ip(0)}
		if from != "" {
			m.From = sp(from)
		}
		if to != "" {
			m.To = sp(to)
		}
		msgs = append(msgs, m)
	}
	label := func(t diagram.Text, w diagram.SeqWrap) (string, bool) { return t.Raw, w == diagram.SeqWrapOn }
	var walk func(items []diagram.SeqItem)
	walk = func(items []diagram.SeqItem) {
		for _, it := range items {
			switch v := it.(type) {
			case *diagram.SeqMessage:
				text, wrap := label(v.Text, v.Wrap)
				m := seqProjMsg{Type: ip(seqLineType(v)), From: sp(v.From), To: sp(v.To), Message: text, Wrap: wrap, Activate: bp(v.Activate), Central: ip(0)}
				switch v.Central {
				case diagram.CentralTo:
					m.Activate, m.Central = bp(true), ip(ltCentral)
				case diagram.CentralFrom:
					m.Activate, m.Central = bp(false), ip(ltCentralReverse)
				case diagram.CentralBoth:
					m.Activate, m.Central = bp(true), ip(ltCentralDual)
				}
				msgs = append(msgs, m)
				switch {
				case v.Activate:
					signal(v.To, "", "", false, ltActiveStart)
				case v.Deactivate:
					signal(v.From, "", "", false, ltActiveEnd)
				}
				if v.Central == diagram.CentralTo || v.Central == diagram.CentralBoth {
					signal(v.To, "", "", false, ltCentral)
				}
				if v.Central == diagram.CentralFrom || v.Central == diagram.CentralBoth {
					signal(v.From, "", "", false, ltCentralReverse)
				}
			case *diagram.SeqNote:
				text, wrap := label(v.Text, v.Wrap)
				to := v.Participants[0]
				if len(v.Participants) > 1 {
					to = v.Participants[1]
				}
				msgs = append(msgs, seqProjMsg{Type: ip(ltNote), From: sp(v.Participants[0]), To: sp(to), Message: text, Wrap: wrap, Placement: ip(int(v.Placement))})
			case *diagram.SeqActivation:
				typ := ltActiveEnd
				if v.On {
					typ = ltActiveStart
				}
				signal(v.Participant, "", "", false, typ)
			case *diagram.SeqAutonumber:
				num := map[string]any{"visible": !v.Off}
				if v.HasStart {
					num["start"], num["step"] = v.Start, v.Step
				}
				msgs = append(msgs, seqProjMsg{Type: ip(ltAutonumber), Num: num})
			case *diagram.SeqCreate:
				created[v.Participant] = len(msgs)
			case *diagram.SeqDestroy:
				destroyed[v.Participant] = len(msgs)
			case *diagram.SeqFragment:
				ft := seqFragTypes[v.Kind]
				start, mid, end := ft[0], ft[1], ft[2]
				text, wrap := label(v.Label, v.Wrap)
				signal("", "", text, wrap, start)
				walk(v.Items)
				for _, b := range v.Branches {
					text, wrap := label(b.Label, b.Wrap)
					signal("", "", text, wrap, mid)
					walk(b.Items)
				}
				signal("", "", "", false, end)
			}
		}
	}
	walk(s.Items)
	return msgs, created, destroyed
}

func seqSameText(s string) string { return sameText(mermaidText(s)) }

func compareSequence(fx *seqFixture, d *diagram.Doc) []string {
	var diffs []string
	add := func(format string, a ...any) { diffs = append(diffs, fmt.Sprintf(format, a...)) }
	eq := func(what string, want, got any) {
		if !reflect.DeepEqual(want, got) {
			add("%s: Mermaid %#v, ours %#v", what, want, got)
		}
	}
	s := d.Sequence
	if s == nil {
		return []string{"no sequence"}
	}
	// The fixtures are made without the front matter's title (it reaches the
	// database through the render call), so a title is compared when the body says one.
	bodyTitle := false
	for _, st := range d.Source.Stmts {
		bodyTitle = bodyTitle || st.Kind == "title"
	}
	if bodyTitle || fx.Title != "" {
		eq("title", seqSameText(fx.Title), seqSameText(d.Title))
	}
	eq("accTitle", fx.AccTitle, d.AccTitle)
	eq("accDescr", fx.AccDescr, d.AccDescr)

	if len(fx.Actors) != len(s.Participants) {
		add("participants: Mermaid has %d (%v), ours %d", len(fx.Actors), fxActorIDs(fx), len(s.Participants))
	}
	boxIdx := map[string]int{}
	for i, b := range s.Boxes {
		boxIdx[b.ID] = i
	}
	for i, a := range fx.Actors {
		if i >= len(s.Participants) {
			break
		}
		p := s.Participants[i]
		w := "participant " + a.ID
		eq(w+" id", a.ID, p.ID)
		eq(w+" label", seqSameText(a.Description), seqSameText(p.Label.Raw))
		eq(w+" kind", a.Type, string(p.Kind))
		eq(w+" wrap", a.Wrap, p.Wrap == diagram.SeqWrapOn)
		var wantBox *int
		if p.Box != "" {
			wantBox = ip(boxIdx[p.Box])
		}
		eq(w+" box", a.Box, wantBox)
		links := map[string]any{}
		for _, l := range p.Links {
			links[l.Label] = l.URL
		}
		wantLinks := map[string]any{}
		for k, v := range a.Links {
			if str, ok := v.(string); ok {
				wantLinks[k] = str
			} else {
				b, _ := json.Marshal(v)
				wantLinks[k] = string(b)
			}
		}
		eq(w+" links", wantLinks, links)
		props := map[string]any{}
		for _, q := range p.Properties {
			var v any
			_ = json.Unmarshal([]byte(q.Value), &v)
			props[q.Key] = v
		}
		eq(w+" properties", a.Properties, props)
	}

	if len(fx.Boxes) != len(s.Boxes) {
		add("boxes: Mermaid has %d, ours %d", len(fx.Boxes), len(s.Boxes))
	}
	for i, b := range fx.Boxes {
		if i >= len(s.Boxes) {
			break
		}
		o := s.Boxes[i]
		w := fmt.Sprintf("box %d", i)
		eq(w+" name", seqSameText(b.Name), seqSameText(o.Name.Raw))
		eq(w+" wrap", b.Wrap, o.Wrap == diagram.SeqWrapOn)
		fill := o.Color
		if fill == "" {
			fill = "transparent"
		}
		eq(w+" fill", b.Fill, fill)
		// A participant belongs to a box by its own `box`; Mermaid's list of keys
		// in the box leaves out one that was named before the box and declared in
		// it, so the keys are held to be among the members.
		var members, want []string
		for _, p := range s.Participants {
			if p.Box == o.ID {
				members = append(members, p.ID)
			}
		}
		for _, a := range fx.Actors {
			if a.Box != nil && *a.Box == i {
				want = append(want, a.ID)
			}
		}
		sort.Strings(members)
		sort.Strings(want)
		eq(w+" members", want, members)
		for _, k := range b.ActorKeys {
			if !containsString(members, k) {
				add("%s: key %q is not a member", w, k)
			}
		}
	}

	msgs, created, destroyed := seqProject(s)
	if len(fx.Messages) != len(msgs) {
		add("messages: Mermaid has %d, ours %d", len(fx.Messages), len(msgs))
	}
	for i, m := range fx.Messages {
		if i >= len(msgs) {
			break
		}
		o := msgs[i]
		w := fmt.Sprintf("message %d", i)
		eq(w+" type", m.Type, o.Type)
		eq(w+" from", m.From, o.From)
		eq(w+" to", m.To, o.To)
		if o.Num != nil {
			var got map[string]any
			_ = json.Unmarshal(m.Message, &got)
			want := map[string]any{}
			for k, v := range o.Num {
				want[k] = v
			}
			// JSON numbers are float64.
			eq(w+" autonumber", normNum(want), normNum(got))
		} else {
			var got string
			_ = json.Unmarshal(m.Message, &got)
			eq(w+" text", seqSameText(got), seqSameText(o.Message))
		}
		eq(w+" wrap", m.Wrap, o.Wrap)
		eq(w+" activate", m.Activate, o.Activate)
		eq(w+" placement", m.Placement, o.Placement)
		eq(w+" central", m.Central, o.Central)
	}
	idx := func(rows [][]any) map[string]int {
		out := map[string]int{}
		for _, r := range rows {
			out[r[0].(string)] = int(r[1].(float64))
		}
		return out
	}
	eq("created", idx(fx.Created), created)
	eq("destroyed", idx(fx.Destroyed), destroyed)
	return diffs
}

func containsString(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func normNum(m map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range m {
		switch x := v.(type) {
		case int:
			out[k] = float64(x)
		default:
			out[k] = v
		}
	}
	return out
}

func fxActorIDs(fx *seqFixture) []string {
	var out []string
	for _, a := range fx.Actors {
		out = append(out, a.ID)
	}
	return out
}

func TestConformance_Sequence(t *testing.T) {
	root := filepath.Join("testdata", "conformance", "sequence")
	n, rejected := 0, 0
	for _, dir := range []string{"wiki", "mermaid-12.4.1/sequence"} {
		files, _ := filepath.Glob(filepath.Join(root, dir, "*.json"))
		if len(files) == 0 {
			t.Fatalf("no fixtures in %s", dir)
		}
		for _, f := range files {
			name := dir + "/" + strings.TrimSuffix(filepath.Base(f), ".json")
			var fx seqFixture
			b, err := os.ReadFile(f)
			if err == nil {
				err = json.Unmarshal(b, &fx)
			}
			if err != nil {
				t.Fatalf("%s: %v", f, err)
			}
			src := readFile(t, filepath.Join("testdata", "corpus", dir, strings.TrimSuffix(filepath.Base(f), ".json")+".mmd"))
			d := mustParse(t, src)
			n++
			if !fx.OK {
				// Mermaid rejects the input; the reader keeps the statement it
				// cannot read raw.
				rejected++
				if len(d.Raw) == 0 {
					t.Errorf("%s: Mermaid rejects it (%s) but ours reads it whole", name, fx.Error)
				}
				continue
			}
			if d.Kind != diagram.KindSequence {
				t.Errorf("%s: kind %s", name, d.Kind)
				continue
			}
			diffs := compareSequence(&fx, d)
			if why, known := seqConformanceKnown[name]; known {
				if len(diffs) == 0 {
					t.Errorf("%s: listed as differing (%s) but now matches", name, why)
				}
				continue
			}
			for _, x := range diffs {
				t.Errorf("%s: %s", name, x)
			}
		}
	}
	if n != 182 {
		t.Errorf("%d fixtures, want 182 (181 corpus files and the wiki's sequence diagram)", n)
	}
	t.Logf("%d fixtures, %d rejected by Mermaid", n, rejected)
}
