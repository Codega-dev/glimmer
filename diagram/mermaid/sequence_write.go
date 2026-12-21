package mermaid

import (
	"encoding/json"
	"sort"
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

func init() {
	registerWriter(diagram.KindSequence, kindWriter{
		facets:    seqFacets,
		plan:      newSeqPlan,
		header:    func(*diagram.Doc) string { return "sequenceDiagram\n" },
		skeleton:  func(d *diagram.Doc) *diagram.Doc { return &diagram.Doc{Kind: d.Kind, Sequence: &diagram.Sequence{}} },
		signature: seqSignature,
	})
}

// --- facets -------------------------------------------------------------------

func seqKind(p *diagram.Participant) string {
	if p.Kind == "" {
		return string(diagram.PartParticipant)
	}
	return string(p.Kind)
}

// seqPartDecl values what a declaration says of a participant: its kind and
// alias. A label that is the id is no alias, so a participant with no alias
// that is renamed has the same declaration.
func seqPartDecl(p *diagram.Participant) string {
	alias := p.Label.Raw
	if alias == p.ID && p.Wrap == diagram.SeqWrapDefault {
		alias = ""
	}
	return seqKind(p) + "\x1f" + alias + "\x1f" + strconv.Itoa(int(p.Wrap))
}

func seqLinksKey(p *diagram.Participant) string {
	var s []string
	for _, l := range p.Links {
		s = append(s, l.Label+"\x1f"+l.URL)
	}
	return strings.Join(s, "\x1e")
}

func seqPropsKey(p *diagram.Participant) string {
	var s []string
	for _, l := range p.Properties {
		s = append(s, l.Key+"\x1f"+l.Value)
	}
	return strings.Join(s, "\x1e")
}

func seqBoxDecl(b *diagram.SeqBox) string {
	return b.Name.Raw + "\x1f" + strconv.Itoa(int(b.Wrap)) + "\x1f" + b.Color
}

// seqItemDecl values everything an item says, apart from where it sits.
func seqItemDecl(it diagram.SeqItem) string {
	n := strconv.Itoa
	switch v := it.(type) {
	case *diagram.SeqMessage:
		return strings.Join([]string{"message", v.From, v.To, v.Text.Raw, n(int(v.Wrap)), n(int(v.Line)), n(int(v.Head)), n(int(v.Ends)),
			n(int(v.Central)), strconv.FormatBool(v.Activate), strconv.FormatBool(v.Deactivate)}, "\x1f")
	case *diagram.SeqNote:
		return strings.Join([]string{"note", n(int(v.Placement)), strings.Join(v.Participants, ","), v.Text.Raw, n(int(v.Wrap))}, "\x1f")
	case *diagram.SeqActivation:
		return strings.Join([]string{"activation", v.Participant, strconv.FormatBool(v.On)}, "\x1f")
	case *diagram.SeqFragment:
		return strings.Join([]string{"fragment", n(int(v.Kind)), v.Label.Raw, n(int(v.Wrap))}, "\x1f")
	case *diagram.SeqAutonumber:
		return strings.Join([]string{"autonumber", strconv.FormatBool(v.Off), seqNum(v.Start, v.HasStart), seqNum(v.Step, v.HasStep)}, "\x1f")
	case *diagram.SeqCreate:
		return "create\x1f" + v.Participant
	case *diagram.SeqDestroy:
		return "destroy\x1f" + v.Participant
	}
	return ""
}

func seqNum(v float64, has bool) string {
	if !has {
		return "-"
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// seqWalk calls onItem for every item in reading order with the key of the
// container it sits in (a fragment's key, a branch's key, "" at the top), and
// onBranch for each section of a fragment after the first.
func seqWalk(items []diagram.SeqItem, at string, onItem func(it diagram.SeqItem, at string), onBranch func(b *diagram.SeqBranch, frag string)) {
	for _, it := range items {
		onItem(it, at)
		if f, ok := it.(*diagram.SeqFragment); ok {
			seqWalk(f.Items, f.Key, onItem, onBranch)
			for _, b := range f.Branches {
				onBranch(b, f.Key)
				seqWalk(b.Items, b.Key, onItem, onBranch)
			}
		}
	}
}

func seqDocParts(d *diagram.Doc) map[string]string {
	return map[string]string{"title": d.Title, "accTitle": d.AccTitle, "accDescr": d.AccDescr}
}

func seqFacets(d *diagram.Doc) map[diagram.Ref]string {
	f := map[diagram.Ref]string{}
	for part, v := range seqDocParts(d) {
		f[diagram.Ref{Elem: "doc", Part: part}] = v
	}
	if d.Sequence == nil {
		return f
	}
	s := d.Sequence
	var order, added []string
	for _, p := range s.Participants {
		if p.Key == "" {
			added = append(added, "p\x1f"+p.ID+"\x1f"+seqPartDecl(p)+"\x1f"+p.Box+"\x1f"+seqLinksKey(p)+"\x1f"+seqPropsKey(p)+"\x1f"+p.Details)
			continue
		}
		order = append(order, p.Key)
		e := "participant:" + p.Key
		f[diagram.Ref{Elem: e, Part: "id"}] = p.ID
		f[diagram.Ref{Elem: e, Part: "decl"}] = seqPartDecl(p)
		f[diagram.Ref{Elem: e, Part: "box"}] = p.Box
		f[diagram.Ref{Elem: e, Part: "links"}] = seqLinksKey(p)
		f[diagram.Ref{Elem: e, Part: "props"}] = seqPropsKey(p)
		f[diagram.Ref{Elem: e, Part: "details"}] = p.Details
	}
	for _, b := range s.Boxes {
		order = append(order, "box:"+b.ID)
		f[diagram.Ref{Elem: "box:" + b.ID, Part: "decl"}] = seqBoxDecl(b)
		f[diagram.Ref{Elem: "box:" + b.ID, Part: "end"}] = "1"
		f[diagram.Ref{Elem: "group:" + b.ID, Part: "decl"}] = "1"
	}
	seqWalk(s.Items, "", func(it diagram.SeqItem, at string) {
		k := it.SeqKey()
		if k == "" {
			added = append(added, "i\x1f"+at+"\x1f"+seqItemDecl(it))
			return
		}
		order = append(order, k)
		f[diagram.Ref{Elem: "item:" + k, Part: "decl"}] = seqItemDecl(it)
		f[diagram.Ref{Elem: "item:" + k, Part: "at"}] = at
		if _, ok := it.(*diagram.SeqFragment); ok {
			f[diagram.Ref{Elem: "group:" + k, Part: "decl"}] = "1"
			f[diagram.Ref{Elem: "item:" + k, Part: "end"}] = "1"
		}
	}, func(b *diagram.SeqBranch, frag string) {
		if b.Key == "" {
			added = append(added, "branch\x1f"+frag+"\x1f"+b.Label.Raw)
			return
		}
		order = append(order, b.Key)
		f[diagram.Ref{Elem: "item:" + b.Key, Part: "decl"}] = b.Label.Raw + "\x1f" + strconv.Itoa(int(b.Wrap))
		f[diagram.Ref{Elem: "item:" + b.Key, Part: "at"}] = frag
	})
	// Reordering and adding have no statement to compare: they are facets of the
	// document, so the text written for them is read back and checked.
	f[diagram.Ref{Elem: "doc", Part: "order"}] = strings.Join(order, ",")
	f[diagram.Ref{Elem: "doc", Part: "new"}] = strings.Join(added, "\x1e")
	return f
}

// seqSignature is what a reparse must give back: the model without the keys the
// parser assigns, as a list in reading order.
func seqSignature(d *diagram.Doc) []string {
	var out []string
	for _, k := range []string{"title", "accTitle", "accDescr"} {
		out = append(out, k+"="+seqDocParts(d)[k])
	}
	out = append(out, "raw\x1e"+strconv.Itoa(len(d.Raw)))
	if d.Sequence == nil {
		return out
	}
	boxIdx := map[string]int{}
	for i, b := range d.Sequence.Boxes {
		boxIdx[b.ID] = i
		out = append(out, "box\x1e"+strconv.Itoa(i)+"\x1e"+seqBoxDecl(b))
	}
	for _, p := range d.Sequence.Participants {
		bx := "-"
		if p.Box != "" {
			bx = strconv.Itoa(boxIdx[p.Box])
		}
		out = append(out, "participant\x1e"+p.ID+"\x1e"+seqPartDecl(p)+"\x1e"+bx+"\x1e"+seqLinksKey(p)+"\x1e"+seqPropsKey(p)+"\x1e"+p.Details)
	}
	var walk func(items []diagram.SeqItem, depth string)
	walk = func(items []diagram.SeqItem, depth string) {
		for _, it := range items {
			out = append(out, "item\x1e"+depth+"\x1e"+seqItemDecl(it))
			if f, ok := it.(*diagram.SeqFragment); ok {
				walk(f.Items, depth+">")
				for _, b := range f.Branches {
					out = append(out, "branch\x1e"+depth+"\x1e"+b.Label.Raw+"\x1f"+strconv.Itoa(int(b.Wrap)))
					walk(b.Items, depth+">")
				}
				out = append(out, "end\x1e"+depth)
			}
		}
	}
	walk(d.Sequence.Items, "")
	return out
}

// --- spelling -----------------------------------------------------------------

var seqEntityRe = `#(?:[A-Za-z][A-Za-z0-9]*|[0-9]+);`

// seqTextSrc spells a text that sits after a colon or a keyword: a `#` or `;`
// that is not part of an entity code would end it, so it is written as the
// entity, and a line break as `<br/>`.
func seqTextSrc(raw string) string {
	var b strings.Builder
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		switch {
		case c == '#':
			if n := entityLen(raw[i:]); n > 0 {
				b.WriteString(raw[i : i+n])
				i += n - 1
			} else {
				b.WriteString("#35;")
			}
		case c == ';':
			b.WriteString("#59;")
		case c == '\n':
			b.WriteString("<br/>")
		case c == '\r':
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// entityLen is the length of an entity code `#name;` or `#35;` at the start of s, or 0.
func entityLen(s string) int {
	if len(s) < 3 || s[0] != '#' {
		return 0
	}
	i := 1
	if s[i] >= '0' && s[i] <= '9' {
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
	} else if c := s[i] | 0x20; c >= 'a' && c <= 'z' {
		for i < len(s) && (isWordByte(s[i]) && s[i] != '_') {
			i++
		}
	} else {
		return 0
	}
	if i < len(s) && s[i] == ';' {
		return i + 1
	}
	return 0
}

func seqWrapPrefix(w diagram.SeqWrap) string {
	switch w {
	case diagram.SeqWrapOn:
		return "wrap: "
	case diagram.SeqWrapOff:
		return "nowrap: "
	}
	return ""
}

// seqRestSrc spells a label that follows a keyword (`as`, `loop`, `else`, `box`).
func seqRestSrc(t diagram.Text, w diagram.SeqWrap) string {
	return seqWrapPrefix(w) + seqTextSrc(t.Raw)
}

var seqArrowTokens = func() map[[3]int]string {
	out := map[[3]int]string{}
	for tok, a := range seqArrows {
		out[[3]int{int(a.line), int(a.head), int(a.ends)}] = tok
	}
	return out
}()

func seqArrowToken(m *diagram.SeqMessage) string {
	line := m.Line
	if line != diagram.LineDotted {
		line = diagram.LineSolid
	}
	for _, ends := range []diagram.SeqEnds{m.Ends, diagram.EndsTo} {
		if t, ok := seqArrowTokens[[3]int{int(line), int(m.Head), int(ends)}]; ok {
			return t
		}
	}
	return "->>"
}

func seqMessageSrc(m *diagram.SeqMessage) string {
	pre, mid := "", ""
	switch m.Central {
	case diagram.CentralTo:
		mid = "()"
	case diagram.CentralFrom:
		pre = "()"
	case diagram.CentralBoth:
		pre, mid = "()", "()"
	}
	switch {
	case m.Activate && mid == "":
		mid = "+"
	case m.Deactivate && mid == "":
		mid = "-"
	}
	return m.From + pre + seqArrowToken(m) + mid + m.To + seqTxtSrc(m.Text, m.Wrap)
}

// seqTxtSrc is the `: text` of a message or a note.
func seqTxtSrc(t diagram.Text, w diagram.SeqWrap) string {
	s := seqRestSrc(t, w)
	if s == "" {
		return ":"
	}
	return ": " + s
}

func seqNoteSrc(n *diagram.SeqNote) string {
	var where string
	switch n.Placement {
	case diagram.NoteLeftOf:
		where = "left of " + strings.Join(n.Participants, ",")
	case diagram.NoteRightOf:
		where = "right of " + strings.Join(n.Participants, ",")
	default:
		where = "over " + strings.Join(n.Participants, ",")
	}
	return "Note " + where + seqTxtSrc(n.Text, n.Wrap)
}

func seqJSONString(s string) string {
	b, _ := json.Marshal(s)
	return strings.NewReplacer("\u003c", "<", "\u003e", ">", "\u0026", "&").Replace(string(b))
}

// seqPartSrc spells a participant's declaration: its keyword, id, kind and alias.
func seqPartSrc(p *diagram.Participant) string {
	kw := "participant"
	if p.Kind == diagram.PartActor {
		kw = "actor"
	}
	s := kw + " " + p.ID
	if k := seqKind(p); k != "participant" && k != "actor" {
		s += "@{ \"type\": " + seqJSONString(k) + " }"
	}
	if p.Label.Raw != p.ID || p.Wrap != diagram.SeqWrapDefault {
		s += " as " + seqRestSrc(p.Label, p.Wrap)
	}
	return s
}

func seqLinksSrc(p *diagram.Participant) string {
	var parts []string
	for _, l := range p.Links {
		parts = append(parts, seqJSONString(l.Label)+": "+seqJSONString(l.URL))
	}
	return "links " + p.ID + ": {" + strings.Join(parts, ", ") + "}"
}

func seqPropsSrc(p *diagram.Participant) string {
	var parts []string
	for _, l := range p.Properties {
		parts = append(parts, seqJSONString(l.Key)+": "+l.Value)
	}
	return "properties " + p.ID + ": {" + strings.Join(parts, ", ") + "}"
}

var seqFragWord = map[diagram.FragmentKind]string{
	diagram.FragLoop: "loop", diagram.FragAlt: "alt", diagram.FragOpt: "opt", diagram.FragPar: "par",
	diagram.FragParOver: "par_over", diagram.FragCritical: "critical", diagram.FragBreak: "break", diagram.FragRect: "rect",
}

func seqBranchWord(k diagram.FragmentKind) string {
	switch k {
	case diagram.FragPar, diagram.FragParOver:
		return "and"
	case diagram.FragCritical:
		return "option"
	}
	return "else"
}

func seqKeyword(word string, label string) string {
	if label == "" {
		return word
	}
	return word + " " + label
}

func seqBoxSrc(b *diagram.SeqBox) string {
	s := "box"
	if b.Color != "" {
		s += " " + b.Color
	}
	if t := seqRestSrc(b.Name, b.Wrap); t != "" {
		s += " " + t
	}
	return s
}

func seqAutonumberSrc(a *diagram.SeqAutonumber) string {
	switch {
	case a.Off:
		return "autonumber off"
	case a.HasStart && a.HasStep && a.Step == 1:
		return "autonumber " + seqNum(a.Start, true)
	case a.HasStart && a.HasStep:
		return "autonumber " + seqNum(a.Start, true) + " " + seqNum(a.Step, true)
	case a.HasStart:
		return "autonumber " + seqNum(a.Start, true)
	}
	return "autonumber"
}

// seqLines writes an item as canonical lines, nested lines indented from the
// item's own column; a participant a `create` makes is declared by that line.
func (p *seqPlan) seqLines(it diagram.SeqItem, indent string) []string {
	switch v := it.(type) {
	case *diagram.SeqMessage:
		return []string{indent + seqMessageSrc(v)}
	case *diagram.SeqNote:
		return []string{indent + seqNoteSrc(v)}
	case *diagram.SeqActivation:
		if v.On {
			return []string{indent + "activate " + v.Participant}
		}
		return []string{indent + "deactivate " + v.Participant}
	case *diagram.SeqAutonumber:
		return []string{indent + seqAutonumberSrc(v)}
	case *diagram.SeqDestroy:
		return []string{indent + "destroy " + v.Participant}
	case *diagram.SeqCreate:
		if q := p.cur.Participant(v.Participant); q != nil {
			return []string{indent + "create " + seqPartSrc(q)}
		}
		return []string{indent + "create participant " + v.Participant}
	case *diagram.SeqFragment:
		out := []string{indent + seqKeyword(seqFragWord[v.Kind], seqRestSrc(v.Label, v.Wrap))}
		for _, c := range v.Items {
			out = append(out, p.seqLines(c, indent+"    ")...)
		}
		for _, b := range v.Branches {
			out = append(out, indent+seqKeyword(seqBranchWord(v.Kind), seqRestSrc(b.Label, b.Wrap)))
			for _, c := range b.Items {
				out = append(out, p.seqLines(c, indent+"    ")...)
			}
		}
		return append(out, indent+"end")
	}
	return nil
}

// --- the plan -------------------------------------------------------------------

type seqPlan struct {
	w         *writer
	text      string
	stmts     []diagram.Stmt
	orig, cur *diagram.Sequence

	nodes    map[int]*sqNode
	branches map[int]*sqBranch

	origItem, curItem     map[string]diagram.SeqItem
	origBranch, curBranch map[string]*diagram.SeqBranch
	origPart, curPart     map[string]*diagram.Participant
	origBox, curBox       map[string]*diagram.SeqBox

	// declIdx is the statement that opens an item (a fragment's header, a
	// branch's line, a box's header), endIdx the one that closes it.
	declIdx, endIdx map[string]int
	// headerOf and endOf map a group to its header and its `end`; groupOfHeader is
	// the reverse of headerOf.
	headerOf, endOf map[string]int
	groupOfHeader   map[int]string
	headerAt        int

	// mentioned is where each participant is first named by a statement that
	// stays; carried the refs some statement has; done which restated facets
	// have been written already.
	mentioned map[string]int
	carried   map[diagram.Ref]bool
	done      map[string]bool
}

func newSeqPlan(w *writer) kindPlan {
	p := &seqPlan{w: w, text: w.src.Text, stmts: w.src.Stmts, orig: w.orig.Sequence, cur: w.d.Sequence,
		nodes: map[int]*sqNode{}, branches: map[int]*sqBranch{},
		origItem: map[string]diagram.SeqItem{}, curItem: map[string]diagram.SeqItem{},
		origBranch: map[string]*diagram.SeqBranch{}, curBranch: map[string]*diagram.SeqBranch{},
		origPart: map[string]*diagram.Participant{}, curPart: map[string]*diagram.Participant{},
		origBox: map[string]*diagram.SeqBox{}, curBox: map[string]*diagram.SeqBox{},
		declIdx: map[string]int{}, endIdx: map[string]int{}, headerOf: map[string]int{}, endOf: map[string]int{},
		groupOfHeader: map[int]string{}, headerAt: -1,
		mentioned: map[string]int{}, carried: map[diagram.Ref]bool{}, done: map[string]bool{}}
	if p.orig == nil {
		p.orig = &diagram.Sequence{}
	}
	if p.cur == nil {
		p.cur = &diagram.Sequence{}
	}
	index := func(s *diagram.Sequence, parts map[string]*diagram.Participant, boxes map[string]*diagram.SeqBox,
		items map[string]diagram.SeqItem, branches map[string]*diagram.SeqBranch) {
		for _, q := range s.Participants {
			if q.Key != "" {
				parts[q.Key] = q
			}
		}
		for _, b := range s.Boxes {
			boxes[b.ID] = b
		}
		seqWalk(s.Items, "", func(it diagram.SeqItem, _ string) {
			if k := it.SeqKey(); k != "" {
				items[k] = it
			}
		}, func(b *diagram.SeqBranch, _ string) {
			if b.Key != "" {
				branches[b.Key] = b
			}
		})
	}
	index(p.orig, p.origPart, p.origBox, p.origItem, p.origBranch)
	index(p.cur, p.curPart, p.curBox, p.curItem, p.curBranch)

	// The tree of the source text, for the spans of each statement's parts.
	f := newFrame(p.text)
	ps := newSeqParser(f)
	ps.setTokens(newScanner(string(f.text.b), sqRules).tokens())
	if ps.toks[0].kind == qkSD {
		ps.next()
		var visit func(ns []*sqNode)
		visit = func(ns []*sqNode) {
			for _, n := range ns {
				p.nodes[ps.cores[n.core].end] = n
				visit(n.body)
				for _, b := range n.branches {
					p.branches[ps.cores[b.core].end] = b
					visit(b.body)
				}
			}
		}
		visit(ps.document(nil))
	}

	for i, st := range p.stmts {
		if st.Kind == "header" && p.headerAt < 0 {
			p.headerAt = i
		}
		for _, r := range st.Refs {
			p.carried[r] = true
			switch {
			case strings.HasPrefix(r.Elem, "item:") && r.Part == "decl":
				p.declIdx[strings.TrimPrefix(r.Elem, "item:")] = i
			case strings.HasPrefix(r.Elem, "item:") && r.Part == "end":
				p.endIdx[strings.TrimPrefix(r.Elem, "item:")] = i
				p.endOf[strings.TrimPrefix(r.Elem, "item:")] = i
			case strings.HasPrefix(r.Elem, "box:") && r.Part == "decl":
				p.declIdx[r.Elem] = i
			case strings.HasPrefix(r.Elem, "box:") && r.Part == "end":
				p.endIdx[r.Elem] = i
				p.endOf[strings.TrimPrefix(r.Elem, "box:")] = i
			case strings.HasPrefix(r.Elem, "group:") && r.Part == "decl":
				g := strings.TrimPrefix(r.Elem, "group:")
				p.headerOf[g] = i
				p.groupOfHeader[i] = g
			}
		}
	}
	return p
}

func (p *seqPlan) stmtText(i int) string { return p.text[p.stmts[i].Start:p.stmts[i].End] }

// note records where each participant a statement names is first named.
func (p *seqPlan) note(i int) {
	for _, r := range p.stmts[i].Refs {
		if k, ok := strings.CutPrefix(r.Elem, "participant:"); ok && r.Part == "id" {
			if _, seen := p.mentioned[k]; !seen {
				p.mentioned[k] = i
			}
		}
	}
}

func (p *seqPlan) dirty(i int, byRefs bool) bool { return byRefs }

func (p *seqPlan) keep(i int) { p.note(i) }

func (p *seqPlan) restate(i int) string {
	t := p.restate1(i)
	if t != "" {
		p.note(i)
	}
	return t
}

// itemOf is the key of the item a statement says.
func (p *seqPlan) itemOf(st diagram.Stmt) string {
	for _, r := range st.Refs {
		if k, ok := strings.CutPrefix(r.Elem, "item:"); ok && r.Part == "decl" {
			return k
		}
	}
	return ""
}

func (p *seqPlan) partOf(st diagram.Stmt, part string) string {
	for _, r := range st.Refs {
		if k, ok := strings.CutPrefix(r.Elem, "participant:"); ok && r.Part == part {
			return k
		}
	}
	return ""
}

func (p *seqPlan) emit(indent, term string, lines ...string) string {
	if len(lines) == 0 {
		return ""
	}
	return indent + strings.ReplaceAll(strings.Join(lines, "\n"), "\n", p.w.nl) + term
}

// tail is where a token's patch ends and the spaces after it that the patch
// keeps: a token's span runs over the white space that follows it, and the
// statement's terminator takes that when the token is its last.
func (p *seqPlan) tail(sp sqSpan, limit int) (end int, trail string) {
	end = min(sp.e, limit)
	s := p.text[sp.s:end]
	trail = s[len(strings.TrimRight(s, " \t")):]
	return end, trail
}

// restPatch patches a label token, or inserts one right after the keyword (the
// word that starts the statement) when the token was empty: what follows an
// empty label may be a comment, and the label must not land in it.
func (p *seqPlan) restPatch(sp sqSpan, limit int, label string, base int, body string) patch {
	if sp.s >= sp.e || sp.s >= limit {
		kw := 0
		for kw < len(body) && (body[kw] >= 'a' && body[kw] <= 'z' || body[kw] >= 'A' && body[kw] <= 'Z' || body[kw] == '_') {
			kw++
		}
		at := base + kw
		if label == "" {
			return patch{at, at, ""}
		}
		return patch{at, at, " " + label}
	}
	end, trail := p.tail(sp, limit)
	if label == "" {
		return patch{sp.s, end, ""}
	}
	return patch{sp.s, end, label + trail}
}

// txtPatch replaces a `: text` token, keeping the spacing the colon had.
func (p *seqPlan) txtPatch(n *sqNode, limit int, t diagram.Text, w diagram.SeqWrap) patch {
	end, trail := p.tail(n.txtSp, limit)
	rest := p.text[n.txtSp.s+1 : end]
	gap := rest[:len(rest)-len(strings.TrimLeft(rest, " \t"))]
	s := seqRestSrc(t, w)
	if s == "" {
		return patch{n.txtSp.s, end, ":"}
	}
	if strings.TrimSpace(rest) == "" {
		gap = " "
	}
	return patch{n.txtSp.s, end, ":" + gap + s + trail}
}

func (p *seqPlan) restate1(i int) string {
	st := p.stmts[i]
	text := p.stmtText(i)
	indent, body, term := splitStmt(text)
	base := st.Start + len(indent)
	limit := base + len(body)
	n := p.nodes[st.End]
	patched := func(ps []patch) string { return indent + applyPatches(body, base, ps) + term }
	switch st.Kind {
	case "message":
		cur, ok := p.curItem[p.itemOf(st)].(*diagram.SeqMessage)
		orig, _ := p.origItem[p.itemOf(st)].(*diagram.SeqMessage)
		if !ok {
			return ""
		}
		if orig == nil || n == nil || len(n.ids) != 2 || cur.Activate != orig.Activate || cur.Deactivate != orig.Deactivate || cur.Central != orig.Central {
			return p.emit(indent, term, seqMessageSrc(cur))
		}
		var ps []patch
		if cur.From != orig.From {
			ps = append(ps, patch{n.idSps[0].s, n.idSps[0].e, cur.From})
		}
		if cur.To != orig.To {
			ps = append(ps, patch{n.idSps[1].s, n.idSps[1].e, cur.To})
		}
		if cur.Line != orig.Line || cur.Head != orig.Head || cur.Ends != orig.Ends {
			ps = append(ps, patch{n.arrowSp.s, n.arrowSp.e, seqArrowToken(cur)})
		}
		if cur.Text != orig.Text || cur.Wrap != orig.Wrap {
			ps = append(ps, p.txtPatch(n, limit, cur.Text, cur.Wrap))
		}
		return patched(ps)
	case "note":
		cur, ok := p.curItem[p.itemOf(st)].(*diagram.SeqNote)
		orig, _ := p.origItem[p.itemOf(st)].(*diagram.SeqNote)
		if !ok {
			return ""
		}
		if orig == nil || n == nil || cur.Placement != orig.Placement || len(cur.Participants) != len(orig.Participants) || len(n.idSps) != len(cur.Participants) {
			return p.emit(indent, term, seqNoteSrc(cur))
		}
		var ps []patch
		for j := range cur.Participants {
			if cur.Participants[j] != orig.Participants[j] {
				ps = append(ps, patch{n.idSps[j].s, n.idSps[j].e, cur.Participants[j]})
			}
		}
		if cur.Text != orig.Text || cur.Wrap != orig.Wrap {
			ps = append(ps, p.txtPatch(n, limit, cur.Text, cur.Wrap))
		}
		return patched(ps)
	case "activate", "deactivate":
		cur, ok := p.curItem[p.itemOf(st)].(*diagram.SeqActivation)
		if !ok {
			return ""
		}
		return p.emit(indent, term, p.seqLines(cur, "")...)
	case "autonumber":
		cur, ok := p.curItem[p.itemOf(st)].(*diagram.SeqAutonumber)
		if !ok {
			return ""
		}
		return p.emit(indent, term, seqAutonumberSrc(cur))
	case "destroy":
		cur, ok := p.curItem[p.itemOf(st)].(*diagram.SeqDestroy)
		if !ok {
			return ""
		}
		return p.emit(indent, term, p.seqLines(cur, "")...)
	case "create":
		cur, ok := p.curItem[p.itemOf(st)].(*diagram.SeqCreate)
		if !ok {
			return ""
		}
		return p.emit(indent, term, p.seqLines(cur, "")...)
	case "participant":
		return p.restateParticipant(st, n, indent, body, term, base, limit)
	case "links", "link", "properties", "details":
		return p.restateActorText(st, indent, term)
	case "title":
		if p.w.d.Title == "" {
			return ""
		}
		return p.emit(indent, term, "title "+seqTextSrc(p.w.d.Title))
	case "accTitle":
		if p.w.d.AccTitle == "" {
			return ""
		}
		return p.emit(indent, term, "accTitle: "+seqTextSrc(p.w.d.AccTitle))
	case "accDescr":
		if p.w.d.AccDescr == "" {
			return ""
		}
		return p.emit(indent, term, seqAccDescrLines(p.w.d.AccDescr, indent)...)
	case "subgraph":
		return p.restateHeader(st, n, indent, term, patched, limit, base, body)
	case "branch":
		b := p.curBranch[p.itemOf(st)]
		br := p.branches[st.End]
		if b == nil {
			return ""
		}
		if br == nil {
			return text
		}
		return patched([]patch{p.restPatch(br.restSp, limit, seqRestSrc(b.Label, b.Wrap), base, body)})
	case "subgraph-end":
		for _, r := range st.Refs {
			if k, ok := strings.CutPrefix(r.Elem, "item:"); ok && r.Part == "end" && p.curItem[k] == nil {
				return ""
			}
			if k, ok := strings.CutPrefix(r.Elem, "box:"); ok && r.Part == "end" && p.curBox[k] == nil {
				return ""
			}
		}
		return text
	}
	return text
}

func seqAccDescrLines(s, indent string) []string {
	if !strings.Contains(s, "\n") {
		return []string{"accDescr: " + s}
	}
	lines := []string{"accDescr {"}
	for _, l := range strings.Split(s, "\n") {
		lines = append(lines, indent+"    "+l)
	}
	return append(lines, indent+"}")
}

func (p *seqPlan) restateParticipant(st diagram.Stmt, n *sqNode, indent, body, term string, base, limit int) string {
	k := p.partOf(st, "id")
	cur, orig := p.curPart[k], p.origPart[k]
	if cur == nil {
		return ""
	}
	if orig == nil || n == nil {
		return p.emit(indent, term, seqPartSrc(cur))
	}
	hasDecl := p.carriedBy(st, "decl")
	var ps []patch
	if cur.ID != orig.ID {
		ps = append(ps, patch{n.idSp.s, n.idSp.e, cur.ID})
	}
	if hasDecl && seqPartDecl(cur) != seqPartDecl(orig) {
		if seqKind(cur) != seqKind(orig) {
			return p.emit(indent, term, seqPartSrc(cur))
		}
		newAlias := cur.Label.Raw != cur.ID || cur.Wrap != diagram.SeqWrapDefault
		afterID := n.idSp.e
		if n.hasCfg {
			afterID = n.cfgSp.e
		}
		switch {
		case n.hasAs && newAlias:
			ps = append(ps, p.restPatch(n.restSp, limit, seqRestSrc(cur.Label, cur.Wrap), base, body))
		case n.hasAs:
			ps = append(ps, patch{afterID, min(n.restSp.e, limit), ""})
		case newAlias:
			ps = append(ps, patch{afterID, afterID, " as " + seqRestSrc(cur.Label, cur.Wrap)})
		}
	}
	return indent + applyPatches(body, base, ps) + term
}

func (p *seqPlan) carriedBy(st diagram.Stmt, part string) bool {
	for _, r := range st.Refs {
		if r.Part == part && strings.HasPrefix(r.Elem, "participant:") {
			return true
		}
	}
	return false
}

// restateActorText restates `links`, `link`, `properties` and `details`: the
// first statement of a participant that carries the facet says all of it, the
// others are dropped.
func (p *seqPlan) restateActorText(st diagram.Stmt, indent, term string) string {
	var k, part string
	for _, r := range st.Refs {
		if kk, ok := strings.CutPrefix(r.Elem, "participant:"); ok && r.Part != "id" && r.Part != "decl" && r.Part != "box" {
			k, part = kk, r.Part
		}
	}
	cur := p.curPart[k]
	if cur == nil || p.done[k+part] {
		return ""
	}
	p.done[k+part] = true
	switch part {
	case "links":
		if len(cur.Links) == 0 {
			return ""
		}
		return p.emit(indent, term, seqLinksSrc(cur))
	case "props":
		if len(cur.Properties) == 0 {
			return ""
		}
		return p.emit(indent, term, seqPropsSrc(cur))
	}
	if cur.Details == "" {
		return ""
	}
	return p.emit(indent, term, "details "+cur.ID+": "+seqTextSrc(cur.Details))
}

func (p *seqPlan) restateHeader(st diagram.Stmt, n *sqNode, indent, term string, patched func([]patch) string, limit, base int, body string) string {
	for _, r := range st.Refs {
		if k, ok := strings.CutPrefix(r.Elem, "box:"); ok && r.Part == "decl" {
			b := p.curBox[k]
			if b == nil {
				return ""
			}
			return p.emit(indent, term, seqBoxSrc(b))
		}
	}
	k := p.itemOf(st)
	f, ok := p.curItem[k].(*diagram.SeqFragment)
	if !ok {
		return ""
	}
	orig, _ := p.origItem[k].(*diagram.SeqFragment)
	if orig == nil || n == nil || orig.Kind != f.Kind {
		return p.emit(indent, term, p.seqLines(&diagram.SeqFragment{Kind: f.Kind, Label: f.Label, Wrap: f.Wrap}, "")[0])
	}
	return patched([]patch{p.restPatch(n.restSp, limit, seqRestSrc(f.Label, f.Wrap), base, body)})
}

// --- additions --------------------------------------------------------------------

// topStart is the index of the top-level statement that holds statement i: i
// itself at the top, the header of the outermost fragment or box otherwise.
func (p *seqPlan) topStart(i int) int {
	for steps := 0; p.stmts[i].Group != "" && steps < len(p.stmts); steps++ {
		h, ok := p.headerOf[p.stmts[i].Group]
		if !ok {
			break
		}
		i = h
	}
	return i
}

// topEnd is the index of the last statement of the top-level statement that holds i.
func (p *seqPlan) topEnd(i int) int {
	h := p.topStart(i)
	if g, ok := p.groupOfHeader[h]; ok {
		if e, ok := p.endOf[g]; ok {
			return e
		}
	}
	return h
}

func (p *seqPlan) isNewItem(it diagram.SeqItem) bool {
	k := it.SeqKey()
	return k == "" || p.origItem[k] == nil
}

func (p *seqPlan) adds() []addition {
	var out []addition
	d := p.w.d
	if len(p.w.changed) == 0 {
		return nil
	}

	// Document lines nothing says yet.
	type docLine struct {
		kind, part, val string
		lines           []string
	}
	for _, c := range []docLine{
		{"title", "title", d.Title, []string{"title " + seqTextSrc(d.Title)}},
		{"accTitle", "accTitle", d.AccTitle, []string{"accTitle: " + seqTextSrc(d.AccTitle)}},
		{"accDescr", "accDescr", d.AccDescr, seqAccDescrLines(d.AccDescr, "")},
	} {
		if c.val == "" || p.hasStmtKind(c.kind) || c.kind == "title" && p.titleInFront(c.val) || seqDocParts(p.w.orig)[c.part] == c.val {
			continue
		}
		out = append(out, addition{text: strings.Join(c.lines, "\x00"), before: p.headerAt + 1})
	}

	// A participant a `create` declares needs no line of its own, and cannot be
	// declared earlier: Mermaid refuses to create one that exists.
	byCreate := map[string]bool{}
	seqWalk(p.cur.Items, "", func(it diagram.SeqItem, _ string) {
		if c, ok := it.(*diagram.SeqCreate); ok {
			byCreate[c.Participant] = true
		}
	}, func(*diagram.SeqBranch, string) {})

	// Boxes that are new, with their participants.
	inNewBox := map[string]bool{}
	for _, b := range p.cur.Boxes {
		if p.origBox[b.ID] != nil {
			continue
		}
		lines := []string{seqBoxSrc(b)}
		for _, q := range p.cur.Participants {
			if q.Box == b.ID {
				lines = append(lines, "    "+seqPartSrc(q))
				inNewBox[q.ID] = true
			}
		}
		out = append(out, addition{text: strings.Join(append(lines, "end"), "\x00")})
	}

	// Items no statement says, and the participants they would name before
	// the text does.
	var items []itemAdd
	p.itemAdditions(p.cur.Items, "", 0, &items)

	// Where each participant needs a declaration of its own. The order the
	// participants are first named in is their order in the model, so a
	// declaration goes where the order holds: see declBefore.
	const never = 1 << 30
	want := map[*diagram.Participant]int{}
	request := func(q *diagram.Participant, at int) {
		if at == 0 {
			at = never
		}
		if have, ok := want[q]; !ok || at < have {
			want[q] = at
		}
	}
	for idx, q := range p.cur.Participants {
		o := p.origPart[q.Key]
		_, said := p.mentioned[q.Key]
		switch {
		case inNewBox[q.ID] || byCreate[q.ID]:
		case q.Key == "" || o == nil || !said && p.carried[diagram.Ref{Elem: "participant:" + q.Key, Part: "id"}]:
			request(q, p.declBefore(idx))
		case seqPartDecl(q) != seqPartDecl(o) && !p.carried[diagram.Ref{Elem: "participant:" + q.Key, Part: "decl"}]:
			// Only an alias makes a later declaration change a participant that
			// exists, so the declaration goes before the line that names it first.
			request(q, p.topStart(p.mentioned[q.Key]))
		}
	}
	for _, it := range items {
		at := it.before
		if at == 0 && it.group != "" {
			at = p.endOf[it.group]
		}
		if at == 0 {
			continue
		}
		for _, id := range seqMentions(it.item) {
			q := p.cur.Participant(id)
			if q == nil || inNewBox[q.ID] || byCreate[q.ID] {
				continue
			}
			if q.Key == "" || p.origPart[q.Key] == nil {
				request(q, at)
			} else if first, ok := p.mentioned[q.Key]; ok && first >= at {
				request(q, at)
			}
		}
	}
	// Taking out the first line that names a participant can leave it named
	// after one that comes later in the model: the earlier one is declared
	// first.
	for j, q := range p.cur.Participants {
		m, ok := p.mentioned[q.Key]
		if !ok || q.Key == "" {
			continue
		}
		for _, e := range p.cur.Participants[:j] {
			if inNewBox[e.ID] || byCreate[e.ID] {
				continue
			}
			if f, ok := p.mentioned[e.Key]; e.Key != "" && ok && f <= m {
				continue
			}
			request(e, p.topStart(m))
		}
	}
	// A participant named before another that has to be declared at a point is
	// declared there too, unless the text names it earlier.
	for changed := true; changed; {
		changed = false
		for idx, q := range p.cur.Participants {
			at, ok := want[q]
			if !ok || at == never {
				continue
			}
			for _, e := range p.cur.Participants[:idx] {
				if inNewBox[e.ID] || byCreate[e.ID] {
					continue
				}
				first := never
				if f, ok := p.mentioned[e.Key]; ok && e.Key != "" {
					first = f
				}
				if have, ok := want[e]; first >= at && (!ok || have > at) {
					want[e] = at
					changed = true
				}
			}
		}
	}
	for _, q := range p.cur.Participants {
		at, ok := want[q]
		if !ok {
			continue
		}
		a := addition{text: seqPartSrc(q)}
		if at != never {
			a.before = at
			if at < len(p.stmts) {
				a.group = p.stmts[at].Group
			}
		}
		out = append(out, a)
	}
	for _, q := range p.cur.Participants {
		out = append(out, p.partExtras(q, p.origPart[q.Key])...)
	}
	for _, it := range items {
		out = append(out, it.addition)
	}
	return out
}

// itemAdd is an addition that says an item.
type itemAdd struct {
	addition
	item diagram.SeqItem
}

// seqMentions lists the participants an item names, the items of a fragment
// included.
func seqMentions(it diagram.SeqItem) []string {
	var out []string
	var visit func(it diagram.SeqItem)
	visit = func(it diagram.SeqItem) {
		switch v := it.(type) {
		case *diagram.SeqMessage:
			out = append(out, v.From, v.To)
		case *diagram.SeqNote:
			out = append(out, v.Participants...)
		case *diagram.SeqActivation:
			out = append(out, v.Participant)
		case *diagram.SeqFragment:
			for _, c := range v.Items {
				visit(c)
			}
			for _, b := range v.Branches {
				for _, c := range b.Items {
					visit(c)
				}
			}
		}
	}
	visit(it)
	return out
}

func (p *seqPlan) hasStmtKind(kind string) bool {
	for _, st := range p.stmts {
		if st.Kind == kind {
			return true
		}
	}
	return false
}

// titleInFront reports whether the front matter says the title.
func (p *seqPlan) titleInFront(title string) bool {
	for _, st := range p.stmts {
		if st.Kind == kindFrontmatter {
			if _, body, _, ok := matchFrontMatter(p.text[st.Start:st.End]); ok && yamlTitle(body) == title {
				return true
			}
		}
	}
	return false
}

// declBefore is the statement index a declaration of participant number idx
// goes before: after the top-level statement that first names the nearest
// earlier participant the text names, else before the one that names the
// nearest later one, else 0 (the end of the top level).
func (p *seqPlan) declBefore(idx int) int {
	for j := idx - 1; j >= 0; j-- {
		if at, ok := p.mentioned[p.cur.Participants[j].Key]; ok && p.cur.Participants[j].Key != "" {
			return p.topEnd(at) + 1
		}
	}
	for j := idx + 1; j < len(p.cur.Participants); j++ {
		if at, ok := p.mentioned[p.cur.Participants[j].Key]; ok && p.cur.Participants[j].Key != "" {
			return p.topStart(at)
		}
	}
	return 0
}

// partExtras are the link, property and detail statements a participant needs
// that no statement carries.
func (p *seqPlan) partExtras(q, o *diagram.Participant) []addition {
	var out []addition
	if o == nil {
		o = &diagram.Participant{}
	}
	has := func(part string) bool {
		return q.Key != "" && p.carried[diagram.Ref{Elem: "participant:" + q.Key, Part: part}]
	}
	if len(q.Links) > 0 && seqLinksKey(q) != seqLinksKey(o) && !has("links") {
		out = append(out, addition{text: seqLinksSrc(q)})
	}
	if len(q.Properties) > 0 && seqPropsKey(q) != seqPropsKey(o) && !has("props") {
		out = append(out, addition{text: seqPropsSrc(q)})
	}
	if q.Details != "" && q.Details != o.Details && !has("details") {
		out = append(out, addition{text: "details " + q.ID + ": " + seqTextSrc(q.Details)})
	}
	return out
}

// lastOf is the index of the last statement an item has.
func (p *seqPlan) lastOf(k string) int {
	if e, ok := p.endIdx[k]; ok {
		return e
	}
	return p.declIdx[k]
}

// itemAdditions adds the items of one container that have no statement yet:
// each goes after the last statement of the item before it that has one, else
// before the first statement of the item after it, else before endAt (0 is the
// end of the group). Fragments that have statements are searched in turn.
func (p *seqPlan) itemAdditions(items []diagram.SeqItem, group string, endAt int, out *[]itemAdd) {
	last := -1
	for i, it := range items {
		if !p.isNewItem(it) {
			last = p.lastOf(it.SeqKey())
			if f, ok := it.(*diagram.SeqFragment); ok {
				p.fragmentAdditions(f, out)
			}
			continue
		}
		a := addition{group: group, text: strings.Join(p.seqLines(it, ""), "\x00")}
		switch {
		case last >= 0:
			a.before = last + 1
		default:
			a.before = endAt
			for _, nx := range items[i+1:] {
				if !p.isNewItem(nx) {
					a.before = p.declIdx[nx.SeqKey()]
					break
				}
			}
		}
		*out = append(*out, itemAdd{a, it})
	}
}

// fragmentAdditions searches an existing fragment's sections, and adds the
// sections that are new before its `end`.
func (p *seqPlan) fragmentAdditions(f *diagram.SeqFragment, out *[]itemAdd) {
	nextBranch := func(i int) int {
		for _, b := range f.Branches[i:] {
			if b.Key != "" && p.origBranch[b.Key] != nil {
				return p.declIdx[b.Key]
			}
		}
		return 0
	}
	p.itemAdditions(f.Items, f.Key, nextBranch(0), out)
	for i, b := range f.Branches {
		if b.Key == "" || p.origBranch[b.Key] == nil {
			lines := []string{seqKeyword(seqBranchWord(f.Kind), seqRestSrc(b.Label, b.Wrap))}
			for _, c := range b.Items {
				lines = append(lines, p.seqLines(c, "    ")...)
			}
			holder := &diagram.SeqFragment{Items: b.Items}
			*out = append(*out, itemAdd{addition{group: f.Key, text: strings.Join(lines, "\x00"), before: nextBranch(i + 1)}, holder})
			continue
		}
		p.itemAdditions(b.Items, f.Key, nextBranch(i+1), out)
	}
}

// sortedSeqKeys is a helper for stable debug output.
func sortedSeqKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
