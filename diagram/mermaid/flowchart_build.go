package mermaid

import (
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

// builder is flowDb.ts: the state the grammar's actions fill in, kept in the
// same shapes (and with the same last-wins and exists-at-the-time rules) so
// what a parse means is decided in one place, as in Mermaid. finish turns it
// into the model.

// label is a text with the type the lexer gave it: "text", "string" (a quoted
// string) or "markdown".
type label struct{ text, typ string }

type fvertex struct {
	id        string
	text      string
	labelType string
	labelSet  bool
	typ       string // the vertex type: a bracket form's, or the @{ shape }
	named     bool   // typ came from `@{ shape: ... }`
	styles    []string
	classes   []string
	dir       string
	doc       shapeDoc
	data      string
	link      *diagram.NodeLink
	linkArgs  string
	props     map[string]string
}

type fedge struct {
	key       string
	start     string
	end       string
	typ       string
	stroke    string
	length    int
	text      string
	labelType string
	hasText   bool
	id        string // the id Mermaid uses to find the edge (auto ids included)
	userID    bool
	classes   []string
	style     []string
	hasStyle  bool
	interp    string
	data      string
	doc       shapeDoc
}

type fsub struct {
	id      string
	title   string
	typ     string
	members []string
	classes []string
	dir     string
	seq     int // header order, for declaration order of groups
	doc     shapeDoc
	data    string
}

type fclass struct {
	name  string
	decls []string
}

type builder struct {
	vertices []*fvertex
	vmap     map[string]*fvertex
	edges    []*fedge
	classes  map[string]*fclass
	clsOrder []string
	subs     []*fsub // registration order, as Mermaid's getSubGraphs
	subMap   map[string]*fsub
	tooltips map[string]string
	subCount int

	defaultStyle    []string
	hasDefaultStyle bool
	defaultInterp   string

	direction string
	accTitle  string
	accDescr  string

	// refs collects the model facets the statement being applied declares.
	refs []diagram.Ref
}

func newBuilder() *builder {
	return &builder{
		vmap:     map[string]*fvertex{},
		classes:  map[string]*fclass{},
		subMap:   map[string]*fsub{},
		tooltips: map[string]string{},
	}
}

// ref records a facet for the current statement. Elem "id:X" is resolved to a
// node or a group once every group is known.
func (b *builder) ref(elem, part string) {
	r := diagram.Ref{Elem: elem, Part: part}
	for _, x := range b.refs {
		if x == r {
			return
		}
	}
	b.refs = append(b.refs, r)
}

// vtxArgs are addVertex's arguments; a nil pointer is JavaScript's undefined.
type vtxArgs struct {
	id     string
	text   *label
	typ    string
	styles []string
	props  map[string]string
	doc    shapeDoc
	data   *string
}

func (b *builder) findEdge(id string) *fedge {
	for _, e := range b.edges {
		if e.id == id {
			return e
		}
	}
	return nil
}

func mergeDoc(base, add shapeDoc) shapeDoc {
	out := append(shapeDoc(nil), base...)
	for _, e := range add {
		replaced := false
		for i := range out {
			if out[i].key == e.key {
				out[i].val = e.val
				replaced = true
			}
		}
		if !replaced {
			out = append(out, e)
		}
	}
	return out
}

func (b *builder) addVertex(a vtxArgs) {
	if strings.TrimSpace(a.id) == "" {
		return
	}
	if a.data != nil {
		if sg := b.subMap[a.id]; sg != nil {
			if len(a.doc) > 0 {
				sg.doc = mergeDoc(sg.doc, a.doc)
				sg.data = *a.data
				b.ref("id:"+a.id, "data")
			}
			return
		}
	}
	if e := b.findEdge(a.id); e != nil {
		if a.data != nil {
			e.doc = mergeDoc(e.doc, a.doc)
			e.data = *a.data
			b.ref("edge:"+e.key, "data")
		}
		return
	}

	v := b.vmap[a.id]
	if v == nil {
		v = &fvertex{id: a.id, labelType: "text"}
		b.vmap[a.id] = v
		b.vertices = append(b.vertices, v)
	}
	b.ref("id:"+a.id, "decl")

	if a.text != nil {
		t := strings.TrimSpace(a.text.text)
		if len(t) >= 2 && strings.HasPrefix(t, `"`) && strings.HasSuffix(t, `"`) {
			t = t[1 : len(t)-1]
		}
		v.text, v.labelType, v.labelSet = t, a.text.typ, true
		b.ref("id:"+a.id, "label")
	} else if !v.labelSet {
		v.text, v.labelSet = a.id, true
	}
	if a.typ != "" {
		v.typ, v.named = a.typ, false
		b.ref("id:"+a.id, "shape")
	}
	if a.styles != nil {
		v.styles = append(v.styles, a.styles...)
		b.ref("id:"+a.id, "style")
	}
	if a.props != nil {
		v.props = a.props
	}
	if a.data == nil {
		return
	}
	v.data = *a.data
	v.doc = mergeDoc(v.doc, a.doc)
	b.ref("id:"+a.id, "data")
	if s := a.doc.str("shape"); s != "" {
		v.typ, v.named = s, true
		b.ref("id:"+a.id, "shape")
	}
	if l := a.doc.str("label"); l != "" {
		v.text, v.labelSet = l, true
		v.labelType = nodeLabelType(a.doc.str("labelType"))
		b.ref("id:"+a.id, "label")
	}
	if (a.doc.str("icon") != "" || a.doc.str("img") != "") && a.doc.str("label") == "" && v.text == a.id {
		v.text = ""
	}
}

// nodeLabelType is sanitizeNodeLabelType: anything that is not one of the
// three types is markdown.
func nodeLabelType(t string) string {
	switch t {
	case "markdown", "string", "text":
		return t
	}
	return "markdown"
}

// linkInfo is what the grammar hands addLink.
type linkInfo struct {
	typ, stroke string
	length      int
	text        *label
	id          string // LINK_ID text, "e1@"
}

func (b *builder) addLink(starts, ends []string, l linkInfo) {
	id := ""
	if l.id != "" {
		id = strings.Replace(l.id, "@", "", 1)
	}
	for _, s := range starts {
		for _, e := range ends {
			useID := id != "" && s == starts[len(starts)-1] && e == ends[0]
			if useID {
				b.addSingleLink(s, e, l, id)
			} else {
				b.addSingleLink(s, e, l, "")
			}
		}
	}
}

func (b *builder) addSingleLink(start, end string, l linkInfo, id string) {
	e := &fedge{start: start, end: end, labelType: "text", typ: l.typ, stroke: l.stroke}
	if l.text != nil {
		t := strings.TrimSpace(l.text.text)
		if len(t) >= 2 && strings.HasPrefix(t, `"`) && strings.HasSuffix(t, `"`) {
			t = t[1 : len(t)-1]
		}
		e.text, e.hasText = t, true
		e.labelType = nodeLabelType(l.text.typ)
	}
	e.length = min(l.length, 10)
	e.interp = b.defaultInterp
	if id != "" && b.findEdge(id) == nil {
		e.id, e.userID = id, true
	} else {
		n := 0
		for _, x := range b.edges {
			if x.start == start && x.end == end {
				n++
			}
		}
		counter := 0
		if n > 0 {
			counter = n + 1
		}
		e.id = "L_" + start + "_" + end + "_" + strconv.Itoa(counter)
	}
	e.key = "e" + strconv.Itoa(len(b.edges))
	b.edges = append(b.edges, e)
	b.ref("edge:"+e.key, "decl")
	// The label is a facet of every edge, written or not, so the statement
	// that declares the edge is the one that owns a label added later.
	b.ref("edge:"+e.key, "label")
}

// updateLink is linkStyle's style update; pos "default" is the default style.
func (b *builder) updateLink(pos []string, style []string) {
	for _, p := range pos {
		if p == "default" {
			b.defaultStyle, b.hasDefaultStyle = style, true
			b.ref("doc", "linkstyle-default")
			continue
		}
		i, _ := strconv.Atoi(p)
		b.edges[i].style, b.edges[i].hasStyle = style, true
		b.ref("edge:"+b.edges[i].key, "style")
	}
}

func (b *builder) updateLinkInterpolate(pos []string, interp string) {
	for _, p := range pos {
		if p == "default" {
			b.defaultInterp = interp
			b.ref("doc", "linkstyle-default")
			continue
		}
		i, _ := strconv.Atoi(p)
		b.edges[i].interp = interp
		b.ref("edge:"+b.edges[i].key, "interpolate")
	}
}

// addClass is classDef: every id in the comma list gets the declarations. A
// `\,` keeps its comma inside a declaration.
func (b *builder) addClass(ids string, styles []string) {
	joined := strings.Join(styles, ",")
	joined = strings.ReplaceAll(joined, `\,`, "§§§")
	joined = strings.ReplaceAll(joined, ",", ";")
	joined = strings.ReplaceAll(joined, "§§§", ",")
	decls := strings.Split(joined, ";")
	for _, id := range strings.Split(ids, ",") {
		c := b.classes[id]
		if c == nil {
			c = &fclass{name: id}
			b.classes[id] = c
			b.clsOrder = append(b.clsOrder, id)
		}
		c.decls = append(c.decls, decls...)
		b.ref("class:"+id, "style")
	}
}

// setClass is class and `:::`: it applies to whatever of that id exists now.
func (b *builder) setClass(ids, class string) {
	for _, id := range strings.Split(ids, ",") {
		if v := b.vmap[id]; v != nil {
			v.classes = append(v.classes, class)
			b.ref("id:"+id, "classes")
		}
		if e := b.findEdge(id); e != nil {
			e.classes = append(e.classes, class)
			b.ref("edge:"+e.key, "classes")
		}
		if sg := b.subMap[id]; sg != nil {
			sg.classes = append(sg.classes, class)
			b.ref("id:"+id, "classes")
		}
	}
}

func (b *builder) setLink(ids, href, target string) {
	for _, id := range strings.Split(ids, ",") {
		if v := b.vmap[id]; v != nil {
			v.link = &diagram.NodeLink{Href: href, Target: target}
			b.ref("id:"+id, "link")
		}
	}
}

func (b *builder) setClickEvent(ids, fn, args string, hasArgs bool) {
	for _, id := range strings.Split(ids, ",") {
		if v := b.vmap[id]; v != nil {
			v.link = &diagram.NodeLink{Callback: fn}
			v.linkArgs = ""
			if hasArgs {
				v.linkArgs = args
			}
			b.ref("id:"+id, "link")
		}
	}
}

func (b *builder) setTooltip(ids, tip string) {
	for _, id := range strings.Split(ids, ",") {
		b.tooltips[id] = tip
		b.ref("id:"+id, "tooltip")
	}
}

// subArgs are addSubGraph's arguments.
type subArgs struct {
	id      label // the text before any bracket
	title   label
	sameTxt bool // id and title are one object (no bracketed title)
	members []string
	dir     string
	seq     int
}

// addSubGraph registers a subgraph when its `end` is reached, so an inner one
// registers before the one that holds it. A member already claimed by an
// earlier subgraph stays with that one.
func (b *builder) addSubGraph(a subArgs) string {
	id := strings.TrimSpace(a.id.text)
	if a.sameTxt && strings.ContainsFunc(a.title.text, isJSSpace) {
		id = ""
	}
	if id == "" {
		id = "subGraph" + strconv.Itoa(b.subCount)
	}
	b.subCount++

	seen := map[string]bool{}
	var members []string
	for _, m := range a.members {
		if strings.TrimSpace(m) == "" || seen[m] {
			continue
		}
		seen[m] = true
		claimed := false
		for _, sg := range b.subs {
			for _, x := range sg.members {
				if x == m {
					claimed = true
				}
			}
		}
		if !claimed && m != id {
			members = append(members, m)
		}
	}
	sg := &fsub{
		id: id, title: strings.TrimSpace(a.title.text), typ: nodeLabelType(a.title.typ),
		members: members, dir: a.dir, seq: a.seq,
	}
	if existing := b.subMap[id]; existing != nil {
		existing.members = append(existing.members, members...)
		return id
	}
	b.subs = append(b.subs, sg)
	b.subMap[id] = sg
	return id
}

// destructLink is flowDb's destructLink: the type, stroke and length a LINK
// token spells, joined with its START_LINK when the text sat inside the link.
// ok is false where Mermaid's answer is the INVALID type.
func destructLink(link, start string) (typ, stroke string, length int, ok bool) {
	endType, endStroke, endLen := destructEnd(link)
	if start == "" {
		return endType, endStroke, endLen, true
	}
	startType, startStroke := destructStart(start)
	if startStroke != endStroke {
		return "", "", 0, false
	}
	if startType == "arrow_open" {
		startType = endType
	} else {
		if startType != endType {
			return "", "", 0, false
		}
		startType = "double_" + startType
	}
	if startType == "double_arrow" {
		startType = "double_arrow_point"
	}
	return startType, startStroke, endLen, true
}

func destructStart(s string) (typ, stroke string) {
	s = strings.TrimSpace(s)
	typ = "arrow_open"
	if s != "" {
		switch s[0] {
		case '<':
			typ, s = "arrow_point", s[1:]
		case 'x':
			typ, s = "arrow_cross", s[1:]
		case 'o':
			typ, s = "arrow_circle", s[1:]
		}
	}
	stroke = "normal"
	if strings.Contains(s, "=") {
		stroke = "thick"
	}
	if strings.Contains(s, ".") {
		stroke = "dotted"
	}
	return typ, stroke
}

func destructEnd(s string) (typ, stroke string, length int) {
	s = strings.TrimSpace(s)
	line := s[:len(s)-1]
	typ = "arrow_open"
	switch s[len(s)-1] {
	case 'x':
		typ = "arrow_cross"
		if strings.HasPrefix(s, "x") {
			typ, line = "double_"+typ, line[1:]
		}
	case '>':
		typ = "arrow_point"
		if strings.HasPrefix(s, "<") {
			typ, line = "double_"+typ, line[1:]
		}
	case 'o':
		typ = "arrow_circle"
		if strings.HasPrefix(s, "o") {
			typ, line = "double_"+typ, line[1:]
		}
	}
	stroke = "normal"
	length = len(line) - 1
	if strings.HasPrefix(line, "=") {
		stroke = "thick"
	}
	if strings.HasPrefix(line, "~") {
		stroke = "invisible"
	}
	if dots := strings.Count(line, "."); dots > 0 {
		stroke, length = "dotted", dots
	}
	return typ, stroke, length
}
