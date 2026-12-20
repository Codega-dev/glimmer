package mermaid

import (
	"bytes"
	"encoding/json"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

func init() { registerReader(diagram.KindSequence, readSequence) }

// readSequence reads a `sequenceDiagram` document per sequenceDiagram.jison and
// sequenceDb.ts at Mermaid 12.4.1. The model follows what the renderer is given:
//
//   - a participant is first made by the statement that first names it (a
//     `participant` or `actor` line, a message, a note, `links`, ...), in that
//     order; Label is its alias or its id, Kind its symbol. A later declaration
//     with an alias replaces the label, the kind and the links and properties;
//     one without changes nothing, and the first `@{ type: ... }` wins likewise;
//   - a message, note, activation and fragment are items, nested as the text
//     nests them; `+` and `-` are flags of the message that has them;
//   - `create` is an item, and so is `destroy`; the participant a create makes is
//     the participant's own.
//
// Mermaid's database raises an error in four places, and rejects the whole
// diagram when it does. The reader keeps the statement that raises it as a raw
// statement and carries on, so the rest of the diagram still reads:
//
//   - deactivating a participant that is not active (`activate`'s counterpart, or
//     the `-` shorthand): the statement is raw;
//   - `create` of a participant that already exists: the statement is raw;
//   - the message after a `create` or `destroy` that does not involve its
//     participant: that message is raw, and the pending create or destroy is
//     cleared so one fault does not make every message after it raw;
//   - a participant declared inside a second box: its declaration is raw.
//
// A `link`, `links` or `properties` whose JSON does not parse is accepted by
// Mermaid and does nothing; it is raw, and still names its participant. A stray
// character the lexer cannot place (the grammar reads it as an empty line), and
// an empty `accDescr { }`, are raw too.
func readSequence(f *frame, d *diagram.Doc) []core {
	d.Sequence = &diagram.Sequence{Settings: readSeqSettings(f)}
	p := newSeqParser(f)
	p.setTokens(newScanner(string(f.text.b), sqRules).tokens())
	if p.toks[0].kind != qkSD {
		// Mermaid rejects a text that does not start with the keyword.
		if body := f.bodyCore(); body != nil {
			return []core{*body}
		}
		return nil
	}
	hdr := p.next()
	p.cores = append(p.cores, core{start: p.tokStart(hdr), end: p.stmtEnd(hdr), kind: "header"})
	root := p.document(nil)

	b := &seqBuild{p: p, d: d, seq: d.Sequence, refs: map[int][]diagram.Ref{}, byID: map[string]*diagram.Participant{},
		declCore: map[string]int{}, linkCores: map[string][]int{}, propCores: map[string][]int{}, detailCores: map[string][]int{},
		group: map[int]string{}, active: map[string]int{}, accTitleCore: -1, accDescrCore: -1, titleCore: -1}
	b.exec(root, &d.Sequence.Items, "", "")
	b.finish()
	for i := range p.cores {
		if g, ok := b.group[i]; ok {
			p.cores[i].group = g
		}
		if rs := b.refs[i]; len(rs) > 0 && p.cores[i].kind != kindRaw {
			p.cores[i].refs = rs
		}
	}
	return b.withComments(p.cores)
}

// withComments adds a comment statement for each comment the lexer skipped that
// no statement already holds: a line of its own, or what follows a `;`.
func (b *seqBuild) withComments(cores []core) []core {
	p := b.p
	out := append([]core(nil), cores...)
	for _, c := range p.comments {
		held := false
		for _, k := range cores {
			if c.s >= k.start && c.s < k.end {
				held = true
				break
			}
		}
		if held {
			continue
		}
		out = append(out, core{start: c.s, end: p.lineEndAt(max(c.e-1, c.s)), kind: kindComment})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].start < out[j].start })
	return out
}

type seqBuild struct {
	p    *sqParser
	d    *diagram.Doc
	seq  *diagram.Sequence
	refs map[int][]diagram.Ref

	byID   map[string]*diagram.Participant
	curBox *diagram.SeqBox
	nItem  int
	nPart  int
	nBox   int

	pendingCreate, pendingDestroy       string
	hasPendingCreate, hasPendingDestroy bool
	active                              map[string]int

	// declCore is the statement that set a participant last: the one that owns
	// what the participant's declaration says.
	declCore    map[string]int
	linkCores   map[string][]int
	propCores   map[string][]int
	detailCores map[string][]int
	group       map[int]string

	accTitleCore, accDescrCore, titleCore int
}

func (b *seqBuild) ref(core int, elem, part string) {
	if core < 0 {
		return
	}
	b.refs[core] = append(b.refs[core], diagram.Ref{Elem: elem, Part: part})
}

func (b *seqBuild) raw(core int) {
	b.p.cores[core].kind = kindRaw
	b.refs[core] = nil
}

func (b *seqBuild) newKey(prefix string, n *int) string {
	k := prefix + strconv.Itoa(*n)
	*n++
	return k
}

// parseMessage is sequenceDb.parseMessage: the text trimmed, and a leading
// `wrap:` or `nowrap:` (after an optional colon) taken off as a mark.
func seqParseMessage(s string) (string, diagram.SeqWrap) {
	t := jsTrimSpace(s)
	w := diagram.SeqWrapDefault
	body := strings.TrimPrefix(t, ":")
	switch {
	case strings.HasPrefix(body, "wrap:"):
		w, t = diagram.SeqWrapOn, body[len("wrap:"):]
	case strings.HasPrefix(body, "nowrap:"):
		w, t = diagram.SeqWrapOff, body[len("nowrap:"):]
	}
	return jsTrimSpace(t), w
}

// txtValue is a TXT token's text: trimmed, without its colon, parsed as a message.
func seqTxt(tok string) (diagram.Text, diagram.SeqWrap) {
	t := jsTrimSpace(tok)
	if len(t) > 0 {
		t = t[1:]
	}
	s, w := seqParseMessage(t)
	return diagram.Text{Raw: dec(s)}, w
}

// part returns the participant of id, making it when nothing has named it.
func (b *seqBuild) part(id string) *diagram.Participant {
	if p := b.byID[id]; p != nil {
		return p
	}
	p := &diagram.Participant{Key: b.newKey("p", &b.nPart), ID: id, Kind: diagram.PartParticipant, Label: diagram.Text{Raw: id}}
	if b.curBox != nil {
		p.Box = b.curBox.ID
	}
	b.byID[id] = p
	b.seq.Participants = append(b.seq.Participants, p)
	return p
}

// mention names a participant from statement core, making it when it is new.
func (b *seqBuild) mention(id string, core int) *diagram.Participant {
	p := b.part(id)
	b.ref(core, "participant:"+p.Key, "id")
	return p
}

// addActor is sequenceDb.addActor. It reports false when the database raises
// its box error. desc is the alias when one was given, draw the keyword's kind
// ("" for none), and meta the `@{ }` text.
func (b *seqBuild) addActor(id string, desc string, hasDesc bool, draw string, meta string, hasMeta bool) (ok bool, set bool) {
	var doc shapeDoc
	if hasMeta {
		var err error
		if !seqMetaOK(meta) {
			return false, false
		}
		doc, err = parseShapeData(meta)
		if err != nil {
			return false, false
		}
	}
	text, wrap := desc, diagram.SeqWrapDefault
	if hasDesc {
		text, wrap = seqParseMessage(desc)
	}
	typ := draw
	if t := doc.str("type"); t != "" {
		typ = t
	}
	if a := doc.str("alias"); a != "" && (!hasDesc || text == id) {
		text, hasDesc = a, true
	}
	old := b.byID[id]
	if old != nil {
		if b.curBox != nil && old.Box != "" && b.curBox.ID != old.Box {
			return false, false
		}
		if old.Box == "" && b.curBox != nil {
			old.Box = b.curBox.ID
		}
		if !hasDesc {
			return true, false
		}
	}
	if !hasDesc || typ == "" {
		text, hasDesc, wrap = id, true, diagram.SeqWrapDefault
	}
	p := b.part(id)
	p.Label = diagram.Text{Raw: dec(text)}
	p.Wrap = wrap
	p.Links, p.Properties = nil, nil
	if typ == "" {
		typ = string(diagram.PartParticipant)
	}
	p.Kind = diagram.ParticipantKind(typ)
	if b.curBox != nil {
		p.Box = b.curBox.ID
	}
	delete(b.linkCores, id)
	delete(b.propCores, id)
	return true, true
}

// seqMetaOK holds the two rules of js-yaml that parseShapeData does not: in a
// block mapping every entry after the first starts at the margin, and a flow
// mapping has no empty entry between commas.
func seqMetaOK(meta string) bool {
	if strings.Contains(meta, "\n") {
		seen := false
		for _, l := range strings.Split(meta, "\n") {
			if strings.TrimSpace(l) == "" {
				continue
			}
			if seen && (l[0] == ' ' || l[0] == '\t') {
				return false
			}
			seen = true
		}
		return true
	}
	parts := splitFlow(meta)
	for i, e := range parts {
		if strings.TrimSpace(e) == "" && !(i == len(parts)-1 && i > 0 || len(parts) == 1) {
			return false
		}
	}
	return true
}

func (b *seqBuild) exec(nodes []*sqNode, into *[]diagram.SeqItem, group, at string) {
	for _, n := range nodes {
		b.group[n.core] = group
		switch n.kind {
		case "participant":
			b.execParticipant(n)
		case "create":
			b.execCreate(n, into, at)
		case "destroy":
			b.execDestroy(n, into, at)
		case "message":
			b.execMessage(n, into, at)
		case "note":
			b.execNote(n, into, at)
		case "links", "link", "properties", "details":
			b.execActorText(n)
		case "activate", "deactivate":
			b.execActivation(n, into, at)
		case "autonumber":
			it := &diagram.SeqAutonumber{Key: b.newKey("i", &b.nItem), Off: n.off}
			if len(n.nums) > 0 {
				it.HasStart, it.Start = true, seqNumber(n.nums[0])
				it.HasStep, it.Step = true, 1
			}
			if len(n.nums) > 1 {
				it.Step = seqNumber(n.nums[1])
			}
			b.itemRefs(n.core, it.Key, at)
			*into = append(*into, it)
		case "title":
			b.d.Title = n.value
			b.titleCore = n.core
		case "accTitle":
			b.d.AccTitle = n.value
			b.accTitleCore = n.core
		case "accDescr":
			b.d.AccDescr = n.value
			b.accDescrCore = n.core
		case "fragment":
			b.execFragment(n, into, group, at)
		case "box":
			b.execBox(n, into, at)
		}
	}
}

func (b *seqBuild) execDestroy(n *sqNode, into *[]diagram.SeqItem, at string) {
	it := &diagram.SeqDestroy{Key: b.newKey("i", &b.nItem), Participant: n.id}
	b.pendingDestroy, b.hasPendingDestroy = n.id, true
	b.itemRefs(n.core, it.Key, at)
	if p := b.byID[n.id]; p != nil {
		b.ref(n.core, "participant:"+p.Key, "id")
	}
	*into = append(*into, it)
}

func seqNumber(s string) float64 {
	v, _ := strconv.ParseFloat(s, 64)
	return v
}

// itemRefs gives a statement the refs of the item it says: its content, and the
// container it sits in (a fragment's or branch's key, "" at the top), so that a
// statement whose item moved is told apart from one that did not.
func (b *seqBuild) itemRefs(core int, key, at string) {
	b.ref(core, "item:"+key, "decl")
	b.ref(core, "item:"+key, "at")
}

func (b *seqBuild) execParticipant(n *sqNode) {
	draw := "participant"
	if n.draw == qkActorKw {
		draw = "actor"
	}
	if n.draw == 0 {
		draw = ""
	}
	ok, set := b.addActor(n.id, n.alias, n.hasAs, draw, n.cfg, n.hasCfg)
	if !ok {
		b.raw(n.core)
		return
	}
	p := b.byID[n.id]
	if p == nil {
		p = b.part(n.id)
	}
	b.ref(n.core, "participant:"+p.Key, "id")
	if set {
		b.declCore[n.id] = n.core
	}
	if n.inBox {
		b.ref(n.core, "participant:"+p.Key, "box")
	}
}

func (b *seqBuild) execCreate(n *sqNode, into *[]diagram.SeqItem, at string) {
	c := n.created
	if b.byID[n.id] != nil {
		b.raw(n.core)
		return
	}
	draw := "participant"
	switch c.draw {
	case qkActorKw:
		draw = "actor"
	case qkDestroy:
		draw = ""
	}
	ok, set := b.addActor(n.id, c.alias, c.hasAs, draw, c.cfg, c.hasCfg)
	if !ok {
		b.raw(n.core)
		return
	}
	p := b.byID[n.id]
	b.pendingCreate, b.hasPendingCreate = n.id, true
	if set {
		b.declCore[n.id] = n.core
	}
	it := &diagram.SeqCreate{Key: b.newKey("i", &b.nItem), Participant: n.id}
	b.ref(n.core, "participant:"+p.Key, "id")
	b.itemRefs(n.core, it.Key, at)
	*into = append(*into, it)
}

// pendingCheck is addMessage's check of a pending create or destroy; it clears
// the flag whether the message passes or not.
func (b *seqBuild) pendingCheck(from, to string) bool {
	switch {
	case b.hasPendingCreate:
		ok := to == b.pendingCreate
		b.hasPendingCreate = false
		return ok
	case b.hasPendingDestroy:
		ok := to == b.pendingDestroy || from == b.pendingDestroy
		b.hasPendingDestroy = false
		return ok
	}
	return true
}

// arrows is the model's reading of each arrow token, lowercase as written.
var seqArrows = map[string]struct {
	line diagram.LineKind
	head diagram.SeqHead
	ends diagram.SeqEnds
}{
	"->>": {diagram.LineSolid, diagram.HeadArrow, diagram.EndsTo}, "-->>": {diagram.LineDotted, diagram.HeadArrow, diagram.EndsTo},
	"<<->>": {diagram.LineSolid, diagram.HeadArrow, diagram.EndsBoth}, "<<-->>": {diagram.LineDotted, diagram.HeadArrow, diagram.EndsBoth},
	"->": {diagram.LineSolid, diagram.HeadNone, diagram.EndsTo}, "-->": {diagram.LineDotted, diagram.HeadNone, diagram.EndsTo},
	"-x": {diagram.LineSolid, diagram.HeadCross, diagram.EndsTo}, "--x": {diagram.LineDotted, diagram.HeadCross, diagram.EndsTo},
	"-)": {diagram.LineSolid, diagram.HeadAsync, diagram.EndsTo}, "--)": {diagram.LineDotted, diagram.HeadAsync, diagram.EndsTo},
	`-|\`: {diagram.LineSolid, diagram.HeadSolidTop, diagram.EndsTo}, "-|/": {diagram.LineSolid, diagram.HeadSolidBottom, diagram.EndsTo},
	`-\\`: {diagram.LineSolid, diagram.HeadStickTop, diagram.EndsTo}, "-//": {diagram.LineSolid, diagram.HeadStickBottom, diagram.EndsTo},
	`--|\`: {diagram.LineDotted, diagram.HeadSolidTop, diagram.EndsTo}, "--|/": {diagram.LineDotted, diagram.HeadSolidBottom, diagram.EndsTo},
	`--\\`: {diagram.LineDotted, diagram.HeadStickTop, diagram.EndsTo}, "--//": {diagram.LineDotted, diagram.HeadStickBottom, diagram.EndsTo},
	"/|-": {diagram.LineSolid, diagram.HeadSolidTop, diagram.EndsFrom}, `\|-`: {diagram.LineSolid, diagram.HeadSolidBottom, diagram.EndsFrom},
	"//-": {diagram.LineSolid, diagram.HeadStickTop, diagram.EndsFrom}, `\\-`: {diagram.LineSolid, diagram.HeadStickBottom, diagram.EndsFrom},
	"/|--": {diagram.LineDotted, diagram.HeadSolidTop, diagram.EndsFrom}, `\|--`: {diagram.LineDotted, diagram.HeadSolidBottom, diagram.EndsFrom},
	"//--": {diagram.LineDotted, diagram.HeadStickTop, diagram.EndsFrom}, `\\--`: {diagram.LineDotted, diagram.HeadStickBottom, diagram.EndsFrom},
}

func (b *seqBuild) execMessage(n *sqNode, into *[]diagram.SeqItem, at string) {
	from, to := n.ids[0], n.ids[1]
	b.mention(from, n.core)
	b.mention(to, n.core)
	a, known := seqArrows[n.arrow]
	if !known {
		b.raw(n.core)
		return
	}
	if !b.pendingCheck(from, to) {
		b.raw(n.core)
		return
	}
	if n.mid == "-" && b.active[from] < 1 {
		b.raw(n.core)
		return
	}
	text, wrap := seqTxt(n.text)
	m := &diagram.SeqMessage{Key: b.newKey("i", &b.nItem), From: from, To: to, Text: text, Wrap: wrap,
		Line: a.line, Head: a.head, Ends: a.ends}
	switch {
	case n.pre != "" && n.mid == "()":
		m.Central = diagram.CentralBoth
	case n.pre != "":
		m.Central = diagram.CentralFrom
	case n.mid == "()":
		m.Central = diagram.CentralTo
	}
	switch n.mid {
	case "+":
		m.Activate = true
		b.activate(to)
	case "-":
		m.Deactivate = true
		b.active[from]--
	}
	b.itemRefs(n.core, m.Key, at)
	*into = append(*into, m)
}

func (b *seqBuild) activate(id string) {
	if b.active == nil {
		b.active = map[string]int{}
	}
	b.active[id]++
}

func (b *seqBuild) execActivation(n *sqNode, into *[]diagram.SeqItem, at string) {
	on := n.kind == "activate"
	if !on && b.active[n.id] < 1 {
		b.raw(n.core)
		return
	}
	if on {
		b.activate(n.id)
	} else {
		b.active[n.id]--
	}
	it := &diagram.SeqActivation{Key: b.newKey("i", &b.nItem), Participant: n.id, On: on}
	if p := b.byID[n.id]; p != nil {
		b.ref(n.core, "participant:"+p.Key, "id")
	}
	b.itemRefs(n.core, it.Key, at)
	*into = append(*into, it)
}

func (b *seqBuild) execNote(n *sqNode, into *[]diagram.SeqItem, at string) {
	for _, id := range n.ids {
		b.mention(id, n.core)
	}
	text, wrap := seqTxt(n.text)
	it := &diagram.SeqNote{Key: b.newKey("i", &b.nItem), Participants: append([]string(nil), n.ids...), Text: text, Wrap: wrap}
	switch {
	case n.left:
		it.Placement = diagram.NoteLeftOf
	case n.right:
		it.Placement = diagram.NoteRightOf
	default:
		it.Placement = diagram.NoteOver
	}
	b.itemRefs(n.core, it.Key, at)
	*into = append(*into, it)
}

// execActorText reads links, link, properties and details: each names its
// participant (making it), and the JSON or `label @ url` it carries is merged in.
func (b *seqBuild) execActorText(n *sqNode) {
	id := n.ids[0]
	p := b.mention(id, n.core)
	t, _ := seqTxt(n.text)
	text := t.Raw
	switch n.kind {
	case "links":
		pairs, ok := seqJSONObject(text)
		if !ok {
			b.raw(n.core)
			return
		}
		for _, kv := range pairs {
			setLink(p, kv.key, kv.text, kv.isString)
		}
		b.linkCores[id] = append(b.linkCores[id], n.core)
		b.ref(n.core, "participant:"+p.Key, "links")
	case "link":
		runes := []rune(text)
		sep := -1
		for i, r := range runes {
			if r == '@' {
				sep = i
				break
			}
		}
		cut := func(i int) int {
			if i < 0 {
				i += len(runes)
			}
			return min(max(i, 0), len(runes))
		}
		label := jsTrimSpace(string(runes[:cut(sep-1)]))
		link := jsTrimSpace(string(runes[cut(sep+1):]))
		setLink(p, label, link, true)
		b.linkCores[id] = append(b.linkCores[id], n.core)
		b.ref(n.core, "participant:"+p.Key, "links")
	case "properties":
		pairs, ok := seqJSONObject(text)
		if !ok {
			b.raw(n.core)
			return
		}
		for _, kv := range pairs {
			setProperty(p, kv.key, kv.raw)
		}
		b.propCores[id] = append(b.propCores[id], n.core)
		b.ref(n.core, "participant:"+p.Key, "props")
	default:
		p.Details = text
		b.detailCores[id] = append(b.detailCores[id], n.core)
		b.ref(n.core, "participant:"+p.Key, "details")
	}
}

func setLink(p *diagram.Participant, label, url string, isString bool) {
	for i := range p.Links {
		if p.Links[i].Label == label {
			p.Links[i].URL = url
			return
		}
	}
	p.Links = append(p.Links, diagram.SeqLink{Label: label, URL: url})
}

func setProperty(p *diagram.Participant, key, raw string) {
	for i := range p.Properties {
		if p.Properties[i].Key == key {
			p.Properties[i].Value = raw
			return
		}
	}
	p.Properties = append(p.Properties, diagram.SeqProperty{Key: key, Value: raw})
}

type seqKV struct {
	key      string
	raw      string // the JSON text of the value
	text     string // the value as a string: the string itself, else its JSON text
	isString bool
}

// seqJSONObject reads the JSON of a `links` or `properties` statement the way
// the database walks it, with `for (key in value)`: an object gives its keys in
// order, an array its indexes and a string its characters'. Anything else has no
// keys, and the statement does nothing.
func seqJSONObject(text string) ([]seqKV, bool) {
	dec := json.NewDecoder(strings.NewReader(text))
	var raw json.RawMessage
	if err := dec.Decode(&raw); err != nil {
		return nil, false
	}
	if _, err := dec.Token(); err == nil {
		return nil, false
	}
	switch strings.TrimSpace(string(raw))[0] {
	case '[':
		var items []json.RawMessage
		if json.Unmarshal(raw, &items) != nil {
			return nil, false
		}
		var out []seqKV
		for i, it := range items {
			out = append(out, seqKVOf(strconv.Itoa(i), it))
		}
		return out, len(out) > 0
	case '"':
		var s string
		if json.Unmarshal(raw, &s) != nil {
			return nil, false
		}
		var out []seqKV
		for i, r := range []rune(s) {
			out = append(out, seqKV{key: strconv.Itoa(i), raw: strconv.Quote(string(r)), text: string(r), isString: true})
		}
		return out, len(out) > 0
	case '{':
	default:
		return nil, false
	}
	dec = json.NewDecoder(strings.NewReader(string(raw)))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return nil, false
	}
	var out []seqKV
	for dec.More() {
		kt, err := dec.Token()
		key, ok := kt.(string)
		if err != nil || !ok {
			return nil, false
		}
		var v json.RawMessage
		if err := dec.Decode(&v); err != nil {
			return nil, false
		}
		kv := seqKVOf(key, v)
		replaced := false
		for i := range out {
			if out[i].key == key {
				out[i], replaced = kv, true
			}
		}
		if !replaced {
			out = append(out, kv)
		}
	}
	return out, len(out) > 0
}

func seqKVOf(key string, raw json.RawMessage) seqKV {
	kv := seqKV{key: key, raw: compactJSON(raw)}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		kv.text, kv.isString = s, true
	} else {
		kv.text = kv.raw
	}
	return kv
}

func compactJSON(raw json.RawMessage) string {
	var buf bytes.Buffer
	if err := json.Compact(&buf, raw); err != nil {
		return string(raw)
	}
	return buf.String()
}

func (b *seqBuild) execFragment(n *sqNode, into *[]diagram.SeqItem, group, at string) {
	f := &diagram.SeqFragment{Key: b.newKey("i", &b.nItem)}
	switch n.fkind {
	case qkLoop:
		f.Kind = diagram.FragLoop
	case qkRect:
		f.Kind = diagram.FragRect
	case qkOpt:
		f.Kind = diagram.FragOpt
	case qkAlt:
		f.Kind = diagram.FragAlt
	case qkPar:
		f.Kind = diagram.FragPar
	case qkParOver:
		f.Kind = diagram.FragParOver
	case qkCritical:
		f.Kind = diagram.FragCritical
	default:
		f.Kind = diagram.FragBreak
	}
	f.Label, f.Wrap = seqLabel(n.label)
	if f.Kind == diagram.FragRect {
		if c, ok := diagram.ParseColor(f.Label.Raw); ok {
			f.Fill = &c
		}
	}
	b.group[n.core] = group
	b.itemRefs(n.core, f.Key, at)
	b.ref(n.core, "group:"+f.Key, "decl")
	b.exec(n.body, &f.Items, f.Key, f.Key)
	for _, br := range n.branches {
		sb := &diagram.SeqBranch{Key: b.newKey("i", &b.nItem)}
		sb.Label, sb.Wrap = seqLabel(br.label)
		b.group[br.core] = f.Key
		b.ref(br.core, "item:"+sb.Key, "decl")
		b.ref(br.core, "item:"+sb.Key, "at")
		b.exec(br.body, &sb.Items, f.Key, sb.Key)
		f.Branches = append(f.Branches, sb)
	}
	b.group[n.closer] = f.Key
	b.ref(n.closer, "item:"+f.Key, "end")
	*into = append(*into, f)
}

func seqLabel(rest string) (diagram.Text, diagram.SeqWrap) {
	s, w := seqParseMessage(rest)
	return diagram.Text{Raw: dec(s)}, w
}

var boxDataRe = regexp.MustCompile(`^((?:rgba?|hsla?)[` + jsSpace + `]*\(.*\)|\w*)(.*)$`)

// seqBoxData is sequenceDb.parseBoxData: the colour word or function first, the
// title after it; when the first word is not a colour the whole text is the title.
// hasColor is false when the text said no colour.
func seqBoxData(str string) (color, title string, hasColor bool) {
	m := boxDataRe.FindStringSubmatch(str)
	if m != nil {
		if c := jsTrimSpace(m[1]); c != "" {
			if _, ok := diagram.ParseColor(c); ok || strings.EqualFold(c, "currentcolor") {
				return c, jsTrimSpace(m[2]), true
			}
		}
	}
	return "", jsTrimSpace(str), false
}

func (b *seqBuild) execBox(n *sqNode, into *[]diagram.SeqItem, at string) {
	color, title, hasColor := seqBoxData(n.label)
	text, wrap := seqParseMessage(title)
	box := &diagram.SeqBox{ID: b.newKey("b", &b.nBox), Name: diagram.Text{Raw: dec(text)}, Wrap: wrap}
	if hasColor {
		box.Color = color
		if c, ok := diagram.ParseColor(color); ok {
			box.Fill = &c
		}
	}
	b.seq.Boxes = append(b.seq.Boxes, box)
	b.curBox = box
	b.ref(n.core, "box:"+box.ID, "decl")
	b.ref(n.core, "group:"+box.ID, "decl")
	b.group[n.core] = ""
	for _, c := range n.body {
		b.group[c.core] = box.ID
		if c.kind == "destroy" {
			// A destroy in a box destroys, and sits in the body of what holds the box.
			b.execDestroy(c, into, at)
			continue
		}
		b.execParticipant(c)
	}
	b.curBox = nil
	b.group[n.closer] = box.ID
	b.ref(n.closer, "box:"+box.ID, "end")
}

// finish adds the refs that need the whole walk: who owns each participant's
// declaration, and the document's own lines.
func (b *seqBuild) finish() {
	for id, core := range b.declCore {
		if p := b.byID[id]; p != nil {
			b.ref(core, "participant:"+p.Key, "decl")
		}
	}
	b.ref(b.titleCore, "doc", "title")
	b.ref(b.accTitleCore, "doc", "accTitle")
	b.ref(b.accDescrCore, "doc", "accDescr")
}
