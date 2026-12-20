package mermaid

import (
	"sort"
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

func init() {
	registerWriter(diagram.KindArchitecture, kindWriter{
		facets:    archFacets,
		plan:      newArchPlan,
		header:    func(*diagram.Doc) string { return "architecture-beta\n" },
		skeleton:  archSkeleton,
		signature: archSignature,
		ownTitle:  true,
	})
}

// The architecture writer. A statement is a title, an accTitle or an accDescr, a
// group, a service, a junction, an edge or an alignment, and every part of one
// is a token of its own, so an edit changes only the part that changed.
//
// Facets: doc/title, accTitle, accDescr; group:ID/decl, label, icon, parent;
// node:ID/decl, label, icon, icontext, group, pos; edge:KEY/decl (the two ends),
// from-side, to-side, from-head, to-head, label, from-group, to-group;
// align:KEY/decl (the direction and the members).
//
// What an edit does:
//   - a changed title, icon, icon text, parent, side, arrowhead, edge title or
//     `{group}` patches the token that holds it, or adds or removes the token
//     (`[title]`, `(icon)`, `in group`, `<`, `>`, `{group}`) and nothing else of
//     the statement: spacing, indentation, a comment after it and its line break
//     stay;
//   - a service with a title and an icon text, or an icon, changes between the
//     two in place;
//   - a statement added goes at the end of the diagram: a group before the groups
//     inside it, then services and junctions, edges and alignments, each in the
//     order of the model; a title, an accTitle and an accDescr go after the header;
//   - an element removed drops its statement; an edge that joins a removed node
//     goes with it, and a removed member goes out of an alignment, which goes when
//     fewer than two members are left;
//   - the title, accTitle and accDescr statements are patched as the chart kinds'
//     are.
//
// What the format cannot say, the writer writes the nearest thing to, and the
// text is then not the edited model: the document is written whole, as new (the
// fall-back that write reports):
//   - a title (of a service, a group or an edge) with a space at either end, a
//     backslash before a quote or at its end, or which no quoting round trips;
//   - the document's title, accTitle or accDescr with two spaces in a row, a `%%`
//     or a space at either end (they are read with the spaces made one and the
//     comment cut), or with a line break in the first two;
//   - an id that is not an id (a space, a dash at its end, a non-ASCII letter, a
//     word of the grammar, a first letter L, R, T or B, or one starting `title`),
//     and an icon name outside letters, digits, underscores, dashes and colons;
//   - an edge end with no side, or an end that is neither plain nor an arrow;
//   - a group moved under a group that stands later in the text (the whole text
//     is written with the groups in order, which moves lines).

// --- facets -------------------------------------------------------------------

func archSkeleton(d *diagram.Doc) *diagram.Doc {
	return &diagram.Doc{Kind: d.Kind, Graph: &diagram.GraphData{}}
}

func archNodeParts(n *diagram.Node) map[string]string {
	a := n.Arch
	if a == nil {
		a = &diagram.ArchData{}
	}
	pos := ""
	if n.Pos != nil {
		pos = strconv.Itoa(n.Pos.X) + "," + strconv.Itoa(n.Pos.Y)
	}
	label := n.Label.Raw
	if a.Junction {
		label = ""
	}
	parts := map[string]string{"decl": "1", "label": label, "icon": a.Icon, "icontext": a.IconText, "group": n.Group}
	if n.Pos != nil {
		// A node with no position has no facet, so one added with none leaves the
		// positions block alone.
		parts["pos"] = pos
	}
	return parts
}

func archBool(b bool) string {
	if b {
		return "1"
	}
	return "0"
}

func archHead(m diagram.Marker) string { return archBool(m != diagram.MarkerNone) }

func archEdgeParts(e *diagram.Edge) map[string]string {
	return map[string]string{
		"decl": e.From + "\x1f" + e.To, "from-side": strconv.Itoa(int(e.FromSide)), "to-side": strconv.Itoa(int(e.ToSide)),
		"from-head": archHead(e.FromMarker), "to-head": archHead(e.ToMarker), "label": e.Label.Raw,
		"from-group": archBool(e.FromGroup), "to-group": archBool(e.ToGroup),
	}
}

func archFacets(d *diagram.Doc) map[diagram.Ref]string {
	f := map[diagram.Ref]string{}
	for part, v := range map[string]string{"title": d.Title, "accTitle": d.AccTitle, "accDescr": d.AccDescr} {
		f[diagram.Ref{Elem: "doc", Part: part}] = v
	}
	g := d.Graph
	if g == nil {
		return f
	}
	for _, gr := range g.Groups {
		e := "group:" + gr.ID
		icon := ""
		if gr.Arch != nil {
			icon = gr.Arch.Icon
		}
		f[diagram.Ref{Elem: e, Part: "decl"}] = "1"
		f[diagram.Ref{Elem: e, Part: "label"}] = gr.Label.Raw
		f[diagram.Ref{Elem: e, Part: "icon"}] = icon
		f[diagram.Ref{Elem: e, Part: "parent"}] = gr.Parent
	}
	for _, n := range g.Nodes {
		for part, v := range archNodeParts(n) {
			f[diagram.Ref{Elem: "node:" + n.ID, Part: part}] = v
		}
	}
	// An edge or an alignment with no key has no statement to refer to; the ones
	// in the model are a facet of the document, so adding one counts as a change.
	var newEdges, newAligns []string
	for _, e := range g.Edges {
		if e.Key == "" {
			newEdges = append(newEdges, e.From+"\x1f"+e.To+"\x1f"+strconv.Itoa(int(e.FromSide))+strconv.Itoa(int(e.ToSide)))
			continue
		}
		for part, v := range archEdgeParts(e) {
			f[diagram.Ref{Elem: "edge:" + e.Key, Part: part}] = v
		}
	}
	for _, a := range g.Aligns {
		if a.Key == "" {
			newAligns = append(newAligns, a.Dir+"\x1f"+strings.Join(a.Members, "\x1f"))
			continue
		}
		f[diagram.Ref{Elem: "align:" + a.Key, Part: "decl"}] = a.Dir + "\x1f" + strings.Join(a.Members, "\x1f")
	}
	f[diagram.Ref{Elem: "doc", Part: "new-edges"}] = strings.Join(newEdges, "\x1e")
	f[diagram.Ref{Elem: "doc", Part: "new-aligns"}] = strings.Join(newAligns, "\x1e")
	// No statement owns the order of the elements; a change of it is a change the
	// splice cannot make, so the text written is checked against the model.
	var order []string
	for _, n := range g.Nodes {
		order = append(order, "n"+n.ID)
	}
	for _, e := range g.Edges {
		order = append(order, "e"+e.Key)
	}
	f[diagram.Ref{Elem: "doc", Part: "order"}] = strings.Join(order, "\x1e")
	return f
}

// archSignature is what a reparse must give back: the document's parts, the
// number of statements left raw, and every element in order.
func archSignature(d *diagram.Doc) []string {
	out := []string{"doc\x1etitle=" + d.Title, "doc\x1eaccTitle=" + d.AccTitle, "doc\x1eaccDescr=" + d.AccDescr, "raw\x1e" + strconv.Itoa(len(d.Raw))}
	g := d.Graph
	if g == nil {
		return out
	}
	// The order of the groups is not a fact: the database reads parents first, so
	// the text puts them in an order of its own.
	var groups []string
	for _, gr := range g.Groups {
		icon := ""
		if gr.Arch != nil {
			icon = gr.Arch.Icon
		}
		groups = append(groups, "group\x1e"+gr.ID+"\x1e"+gr.Parent+"\x1e"+gr.Label.Raw+"\x1e"+icon)
	}
	sort.Strings(groups)
	out = append(out, groups...)
	for _, n := range g.Nodes {
		p := archNodeParts(n)
		out = append(out, "node\x1e"+n.ID+"\x1e"+archBool(n.Arch != nil && n.Arch.Junction)+"\x1e"+p["group"]+"\x1e"+p["label"]+"\x1e"+p["icon"]+"\x1e"+p["icontext"])
	}
	for _, e := range g.Edges {
		p := archEdgeParts(e)
		out = append(out, "edge\x1e"+p["decl"]+"\x1e"+p["from-side"]+p["to-side"]+p["from-head"]+p["to-head"]+p["from-group"]+p["to-group"]+"\x1e"+p["label"])
	}
	for _, a := range g.Aligns {
		out = append(out, "align\x1e"+a.Dir+"\x1e"+strings.Join(a.Members, "\x1f"))
	}
	return out
}

// --- spelling -----------------------------------------------------------------

// archIDOK reports whether s reads back as one id.
func archIDOK(s string) bool {
	toks, _ := lexArch(s)
	return len(toks) == 2 && toks[0].kind == atID && toks[0].text == s
}

// archBracketSrc spells a title in brackets: bare when it reads back as it is,
// else in double quotes, else in single quotes. ok is false when none does.
func archBracketSrc(s string) (string, bool) {
	cands := []string{
		"[" + s + "]",
		`["` + strings.ReplaceAll(s, `"`, `\"`) + `"]`,
		"['" + strings.ReplaceAll(s, "'", `\'`) + "']",
	}
	for _, c := range cands {
		toks, _ := lexArch(c + "\n")
		if len(toks) == 3 && toks[0].kind == atBracket && toks[0].text == c && archBracketValue(c) == s {
			return c, true
		}
	}
	return cands[1], false
}

// archTextSrc spells an icon text as a double-quoted string.
func archTextSrc(s string) string { return pieLabelSrc(s) }

// archFront is the spelling of what stands between a service's id and its title:
// an icon in parentheses, or an icon text in quotes, or nothing.
func archFront(icon, text string) string {
	switch {
	case icon != "":
		return "(" + icon + ")"
	case text != "":
		return archTextSrc(text)
	}
	return ""
}

func archSideLetter(s diagram.Side) string {
	if c := archSideChar(s); c != "" {
		return c
	}
	return "?"
}

func archBoundary(b bool) string {
	if b {
		return "{group}"
	}
	return ""
}

func archSideChar(s diagram.Side) string {
	switch s {
	case diagram.SideLeft:
		return "L"
	case diagram.SideRight:
		return "R"
	case diagram.SideTop:
		return "T"
	case diagram.SideBottom:
		return "B"
	}
	return ""
}

// archDeclSrc is a group, a service or a junction as a canonical statement.
func archDeclSrc(kind, id, icon, text, title, in string) string {
	var b strings.Builder
	b.WriteString(kind + " " + id)
	if kind == "service" && icon == "" && text != "" {
		b.WriteString(" " + archTextSrc(text))
		if title != "" {
			b.WriteString(" ")
		}
	} else if icon != "" && kind != "junction" {
		b.WriteString("(" + icon + ")")
	}
	if title != "" && kind != "junction" {
		s, _ := archBracketSrc(title)
		b.WriteString(s)
	}
	if in != "" {
		b.WriteString(" in " + in)
	}
	return b.String()
}

func archEdgeSrc(e *diagram.Edge) string {
	core := "--"
	if e.Label.Raw != "" {
		s, _ := archBracketSrc(e.Label.Raw)
		core = "-" + s + "-"
	}
	if e.FromMarker != diagram.MarkerNone {
		core = "<" + core
	}
	if e.ToMarker != diagram.MarkerNone {
		core += ">"
	}
	return e.From + archBoundary(e.FromGroup) + ":" + archSideLetter(e.FromSide) + " " + core + " " + archSideLetter(e.ToSide) + ":" + e.To + archBoundary(e.ToGroup)
}

// --- a statement read again ----------------------------------------------------

// archPiece is a statement of the source read again: its parts, with the offsets
// of its tokens in the statement's own text.
type archPiece struct {
	st   archStmt
	toks []atok
	// at maps an offset of the lexed body to one of the statement text.
	at func(int) int
}

// archSplit splits a statement's text into the blanks before it, its body, and
// the line break after it.
func archSplit(text string) (indent, body, term string) {
	i := archBlanks(text, 0)
	indent, rest := text[:i], text[i:]
	switch {
	case strings.HasSuffix(rest, "\r\n"):
		return indent, rest[:len(rest)-2], "\r\n"
	case strings.HasSuffix(rest, "\n"), strings.HasSuffix(rest, "\r"):
		return indent, rest[:len(rest)-1], rest[len(rest)-1:]
	}
	return indent, rest, ""
}

// archReparse reads one statement's text again.
func archReparse(text string) (*archPiece, bool) {
	indent, body, _ := archSplit(text)
	norm := newBuf(body)
	if strings.Contains(body, "\r") {
		var edits []edit
		for i := 0; i < len(body); i++ {
			if body[i] != '\r' {
				continue
			}
			if i+1 < len(body) && body[i+1] == '\n' {
				edits = append(edits, edit{i, i + 1, ""})
			} else {
				edits = append(edits, edit{i, i + 1, "\n"})
			}
		}
		norm = norm.apply(edits)
	}
	toks, _ := lexArch(string(norm.b) + "\n")
	st, _, ok := parseArchStmt(toks, 0)
	if !ok {
		return nil, false
	}
	at := func(i int) int {
		if i >= len(norm.o) {
			return len(indent) + len(body)
		}
		return len(indent) + norm.o[i]
	}
	return &archPiece{st: st, toks: toks, at: at}, true
}

func (p *archPiece) start(tok int) int { return p.at(p.toks[tok].start) }
func (p *archPiece) end(tok int) int {
	if p.toks[tok].end <= p.toks[tok].start {
		return p.start(tok)
	}
	return p.at(p.toks[tok].end-1) + 1
}

// archEdit replaces text[a:b] with repl.
type archEdit struct {
	a, b int
	repl string
}

// archApply applies non-overlapping edits to text, those at one place in the
// order they were given.
func archApply(text string, edits []archEdit) string {
	sort.SliceStable(edits, func(i, j int) bool { return edits[i].a < edits[j].a })
	var b strings.Builder
	pos := 0
	for _, e := range edits {
		b.WriteString(text[pos:e.a])
		b.WriteString(e.repl)
		pos = e.b
	}
	b.WriteString(text[pos:])
	return b.String()
}

// archCutFrom is where a part that is removed starts: it takes the blanks before it.
func archCutFrom(text string, a, floor int) int {
	for a > floor && (text[a-1] == ' ' || text[a-1] == '\t') {
		a--
	}
	return a
}

// --- the plan -----------------------------------------------------------------

type archPlan struct {
	w        *writer
	d        *diagram.Doc
	stmts    []diagram.Stmt
	groups   map[string]*diagram.Group
	nodes    map[string]*diagram.Node
	edges    map[string]*diagram.Edge
	aligns   map[string]*diagram.ArchAlign
	seen     map[string]bool
	covered  map[string]bool
	headerAt int
	cache    map[int]*archPiece
}

func newArchPlan(w *writer) kindPlan {
	p := &archPlan{w: w, d: w.d, stmts: w.src.Stmts, groups: map[string]*diagram.Group{}, nodes: map[string]*diagram.Node{},
		edges: map[string]*diagram.Edge{}, aligns: map[string]*diagram.ArchAlign{}, seen: map[string]bool{}, covered: map[string]bool{},
		headerAt: -1, cache: map[int]*archPiece{}}
	if g := w.d.Graph; g != nil {
		for _, gr := range g.Groups {
			p.groups[gr.ID] = gr
		}
		for _, n := range g.Nodes {
			p.nodes[n.ID] = n
		}
		for _, e := range g.Edges {
			if e.Key != "" {
				p.edges[e.Key] = e
			}
		}
		for i := range g.Aligns {
			if g.Aligns[i].Key != "" {
				p.aligns[g.Aligns[i].Key] = &g.Aligns[i]
			}
		}
	}
	for i, st := range p.stmts {
		if st.Kind == "header" {
			p.headerAt = i
			break
		}
	}
	return p
}

// archElem is the element a statement declares, as its refs name it
// (`group:ID`, `node:ID`, `edge:KEY` or `align:KEY`), or "" for a title statement.
func archElem(st diagram.Stmt) string {
	for _, r := range st.Refs {
		if strings.HasPrefix(r.Elem, "group:") || strings.HasPrefix(r.Elem, "node:") || strings.HasPrefix(r.Elem, "edge:") || strings.HasPrefix(r.Elem, "align:") {
			return r.Elem
		}
	}
	return ""
}

func (p *archPlan) editable(st diagram.Stmt) bool {
	switch st.Kind {
	case "title", "accTitle", "accDescr", "group", "service", "junction", "edge", "align":
		return true
	}
	return false
}

func (p *archPlan) piece(i int) *archPiece {
	if c, ok := p.cache[i]; ok {
		return c
	}
	st := p.stmts[i]
	c, ok := archReparse(p.w.src.Text[st.Start:st.End])
	if !ok {
		c = nil
	}
	p.cache[i] = c
	return c
}

func (p *archPlan) dirty(i int, byRefs bool) bool {
	st := p.stmts[i]
	if !p.editable(st) {
		return false
	}
	if byRefs {
		return true
	}
	switch st.Kind {
	case "edge":
		e := p.edges[strings.TrimPrefix(archElem(st), "edge:")]
		return e == nil || p.nodes[e.From] == nil || p.nodes[e.To] == nil
	case "align":
		if pc := p.piece(i); pc != nil {
			for _, m := range pc.st.members {
				if p.nodes[m] == nil {
					return true
				}
			}
		}
	}
	return false
}

func (p *archPlan) keep(i int) {
	st := p.stmts[i]
	if el := archElem(st); el != "" {
		p.seen[el] = true
	}
	switch st.Kind {
	case "title", "accTitle", "accDescr":
		for _, r := range st.Refs {
			if r.Elem == "doc" {
				p.covered[r.Part] = true
			}
		}
	}
}

// dropped is what a removed statement leaves: nothing, or its line break when
// another statement came before it on its line.
func (p *archPlan) dropped(st diagram.Stmt) string {
	text := p.w.src.Text[st.Start:st.End]
	if st.Start > 0 && p.w.src.Text[st.Start-1] != '\n' && p.w.src.Text[st.Start-1] != '\r' {
		switch {
		case strings.HasSuffix(text, "\r\n"):
			return "\r\n"
		case strings.HasSuffix(text, "\n"):
			return "\n"
		}
	}
	return ""
}

func (p *archPlan) changed(elem, part string) bool {
	return p.w.changed[diagram.Ref{Elem: elem, Part: part}]
}

func (p *archPlan) restate(i int) string {
	st := p.stmts[i]
	text := p.w.src.Text[st.Start:st.End]
	indent, _, term := archSplit(text)
	nl := p.w.nl
	switch st.Kind {
	case "title", "accTitle", "accDescr":
		p.keep(i)
		var v, line string
		switch st.Kind {
		case "title":
			v = p.d.Title
			line = "title " + chartOneLine(v)
		case "accTitle":
			v = p.d.AccTitle
			line = "accTitle: " + chartOneLine(v)
		default:
			v = p.d.AccDescr
			if strings.Contains(v, "\n") {
				lines := strings.Split(v, "\n")
				for k := range lines {
					lines[k] = indent + "    " + strings.TrimSpace(lines[k])
				}
				line = "accDescr {" + nl + strings.Join(lines, nl) + nl + indent + "}"
			} else {
				line = "accDescr: " + chartOneLine(v)
			}
		}
		if v == "" {
			return p.dropped(st)
		}
		return indent + line + term
	case "group", "service", "junction":
		el := archElem(st)
		p.seen[el] = true
		return p.restateDecl(i, st, text, el)
	case "edge":
		el := archElem(st)
		p.seen[el] = true
		e := p.edges[strings.TrimPrefix(el, "edge:")]
		if e == nil || p.nodes[e.From] == nil || p.nodes[e.To] == nil {
			return p.dropped(st)
		}
		return p.restateEdge(i, st, text, e, el, indent, term)
	case "align":
		el := archElem(st)
		p.seen[el] = true
		a := p.aligns[strings.TrimPrefix(el, "align:")]
		pc := p.piece(i)
		if a == nil || pc == nil {
			return p.dropped(st)
		}
		var members []string
		for _, m := range a.Members {
			if p.nodes[m] != nil {
				members = append(members, m)
			}
		}
		if len(members) < 2 {
			return p.dropped(st)
		}
		first, last := pc.st.memberAt[0], pc.st.memberAt[len(pc.st.memberAt)-1]
		edits := []archEdit{{pc.start(first), pc.end(last), strings.Join(members, " ")}}
		if a.Dir != pc.st.dir {
			edits = append(edits, archEdit{pc.start(pc.st.dirAt), pc.end(pc.st.dirAt), a.Dir})
		}
		return archApply(text, edits)
	}
	return text
}

// restateDecl patches a group, a service or a junction: the icon or icon text, the
// title and the parent, each at its own token.
func (p *archPlan) restateDecl(i int, st diagram.Stmt, text, el string) string {
	pc := p.piece(i)
	id := strings.TrimPrefix(strings.TrimPrefix(el, "group:"), "node:")
	kind := st.Kind
	var icon, itext, title, in string
	if kind == "group" {
		g := p.groups[id]
		if g == nil {
			return p.dropped(st)
		}
		title, in = g.Label.Raw, g.Parent
		if g.Arch != nil {
			icon = g.Arch.Icon
		}
	} else {
		n := p.nodes[id]
		if n == nil {
			return p.dropped(st)
		}
		title, in = n.Label.Raw, n.Group
		if n.Arch != nil {
			icon, itext = n.Arch.Icon, n.Arch.IconText
		}
		if kind == "junction" {
			title = ""
		}
	}
	if pc == nil {
		return archBlankIndent(text) + archDeclSrc(kind, id, icon, itext, title, in) + p.termOf(text)
	}
	s := pc.st
	var edits []archEdit
	idEnd := pc.end(s.idAt)
	frontAt := s.iconAt
	if frontAt < 0 {
		frontAt = s.textAt
	}
	frontEnd := idEnd
	if frontAt >= 0 {
		frontEnd = pc.end(frontAt)
	}
	titleEnd := frontEnd
	if s.titleAt >= 0 {
		titleEnd = pc.end(s.titleAt)
	}
	if kind != "junction" {
		// The front: an icon in parentheses, or an icon text in quotes.
		frontAfter := ""
		if frontAt >= 0 {
			frontAfter = pc.toks[frontAt].text
		}
		if p.changed(el, "icon") || p.changed(el, "icontext") {
			frontAfter = archFront(icon, itext)
			if kind == "group" {
				frontAfter = archFront(icon, "")
			}
			switch {
			case frontAt >= 0 && frontAfter == "":
				edits = append(edits, archEdit{archCutFrom(text, pc.start(frontAt), idEnd), frontEnd, ""})
			case frontAt >= 0:
				ins := frontAfter
				if ins[0] == '"' && pc.start(frontAt) > 0 && text[pc.start(frontAt)-1] != ' ' && text[pc.start(frontAt)-1] != '\t' {
					ins = " " + ins
				}
				edits = append(edits, archEdit{pc.start(frontAt), frontEnd, ins})
			case frontAfter != "":
				ins := frontAfter
				if ins[0] == '"' {
					ins = " " + ins
				}
				edits = append(edits, archEdit{idEnd, idEnd, ins})
			}
		}
		if p.changed(el, "label") {
			bs := ""
			if title != "" {
				bs, _ = archBracketSrc(title)
			}
			switch {
			case s.titleAt >= 0 && bs == "":
				edits = append(edits, archEdit{archCutFrom(text, pc.start(s.titleAt), frontEnd), titleEnd, ""})
			case s.titleAt >= 0:
				edits = append(edits, archEdit{pc.start(s.titleAt), titleEnd, bs})
			case bs != "":
				if strings.HasPrefix(frontAfter, `"`) {
					bs = " " + bs
				}
				edits = append(edits, archEdit{titleEnd, titleEnd, bs})
			}
		}
	}
	if p.changed(el, "parent") || p.changed(el, "group") {
		switch {
		case s.inAt >= 0 && in == "":
			edits = append(edits, archEdit{archCutFrom(text, pc.start(s.inAt), pc.end(s.inAt-1)), pc.end(s.parentAt), ""})
		case s.inAt >= 0:
			edits = append(edits, archEdit{pc.start(s.parentAt), pc.end(s.parentAt), in})
		case in != "":
			at := pc.end(s.last)
			edits = append(edits, archEdit{at, at, " in " + in})
		}
	}
	return archApply(text, edits)
}

func (p *archPlan) termOf(text string) string {
	_, _, t := archSplit(text)
	return t
}

func archBlankIndent(text string) string {
	i, _, _ := archSplit(text)
	return i
}

// restateEdge patches an edge: the ends, the sides, the arrowheads, the title and
// the `{group}` marks.
func (p *archPlan) restateEdge(i int, st diagram.Stmt, text string, e *diagram.Edge, el, indent, term string) string {
	pc := p.piece(i)
	if pc == nil {
		return indent + archEdgeSrc(e) + term
	}
	s := pc.st
	var edits []archEdit
	if p.changed(el, "decl") {
		edits = append(edits, archEdit{pc.start(s.lhsAt), pc.end(s.lhsAt), e.From}, archEdit{pc.start(s.rhsAt), pc.end(s.rhsAt), e.To})
	}
	if p.changed(el, "from-side") {
		edits = append(edits, archEdit{pc.start(s.lhsDirAt), pc.end(s.lhsDirAt), archSideLetter(e.FromSide)})
	}
	if p.changed(el, "to-side") {
		edits = append(edits, archEdit{pc.start(s.rhsDirAt), pc.end(s.rhsDirAt), archSideLetter(e.ToSide)})
	}
	if p.changed(el, "from-head") {
		switch {
		case e.FromMarker == diagram.MarkerNone && s.lhsIntoAt >= 0:
			edits = append(edits, archEdit{pc.start(s.lhsIntoAt), pc.end(s.lhsIntoAt), ""})
		case e.FromMarker != diagram.MarkerNone && s.lhsIntoAt < 0:
			at := pc.start(s.dashAt)
			edits = append(edits, archEdit{at, at, "<"})
		}
	}
	if p.changed(el, "to-head") {
		switch {
		case e.ToMarker == diagram.MarkerNone && s.rhsIntoAt >= 0:
			edits = append(edits, archEdit{pc.start(s.rhsIntoAt), pc.end(s.rhsIntoAt), ""})
		case e.ToMarker != diagram.MarkerNone && s.rhsIntoAt < 0:
			at := pc.end(s.dash2At)
			edits = append(edits, archEdit{at, at, ">"})
		}
	}
	if p.changed(el, "label") {
		want := e.Label.Raw
		bs := ""
		if want != "" {
			bs, _ = archBracketSrc(want)
		}
		switch {
		case s.labelAt >= 0 && want == "":
			edits = append(edits, archEdit{pc.start(s.dashAt), pc.end(s.dash2At), "--"})
		case s.labelAt >= 0:
			edits = append(edits, archEdit{pc.start(s.labelAt), pc.end(s.labelAt), bs})
		case want != "":
			edits = append(edits, archEdit{pc.start(s.dashAt), pc.end(s.dashAt), "-" + bs + "-"})
		}
	}
	if p.changed(el, "from-group") {
		switch {
		case !e.FromGroup && s.lhsGroupAt >= 0:
			edits = append(edits, archEdit{archCutFrom(text, pc.start(s.lhsGroupAt), pc.end(s.lhsAt)), pc.end(s.lhsGroupAt), ""})
		case e.FromGroup && s.lhsGroupAt < 0:
			at := pc.end(s.lhsAt)
			edits = append(edits, archEdit{at, at, "{group}"})
		}
	}
	if p.changed(el, "to-group") {
		switch {
		case !e.ToGroup && s.rhsGroupAt >= 0:
			edits = append(edits, archEdit{archCutFrom(text, pc.start(s.rhsGroupAt), pc.end(s.rhsAt)), pc.end(s.rhsGroupAt), ""})
		case e.ToGroup && s.rhsGroupAt < 0:
			at := pc.end(s.rhsAt)
			edits = append(edits, archEdit{at, at, "{group}"})
		}
	}
	return archApply(text, edits)
}

func (p *archPlan) adds() []addition {
	var out []addition
	d := p.d
	at := p.afterHeader()
	for _, part := range []string{"title", "accTitle", "accDescr"} {
		r := diagram.Ref{Elem: "doc", Part: part}
		if !p.w.changed[r] || p.covered[part] {
			continue
		}
		var text string
		switch {
		case part == "title" && d.Title != "":
			text = "title " + chartOneLine(d.Title)
		case part == "accTitle" && d.AccTitle != "":
			text = "accTitle: " + chartOneLine(d.AccTitle)
		case part == "accDescr" && d.AccDescr != "":
			if strings.Contains(d.AccDescr, "\n") {
				lines := strings.Split(d.AccDescr, "\n")
				for k := range lines {
					lines[k] = "    " + strings.TrimSpace(lines[k])
				}
				text = "accDescr {\x00" + strings.Join(lines, "\x00") + "\x00}"
			} else {
				text = "accDescr: " + chartOneLine(d.AccDescr)
			}
		}
		switch {
		case text == "":
		case p.headerAt >= 0 && at < len(p.stmts):
			out = append(out, addition{text: text, before: at})
		default:
			out = append(out, addition{text: text})
		}
	}
	g := d.Graph
	if g == nil {
		return out
	}
	// A group goes after the group it is in: the parent is a statement the database
	// reads first.
	placed := map[string]bool{}
	for _, gr := range g.Groups {
		if p.seen["group:"+gr.ID] {
			placed[gr.ID] = true
		}
	}
	pending := append([]*diagram.Group(nil), g.Groups...)
	for len(pending) > 0 {
		var rest []*diagram.Group
		progress := false
		for _, gr := range pending {
			if p.seen["group:"+gr.ID] {
				continue
			}
			if gr.Parent != "" && !placed[gr.Parent] && p.groups[gr.Parent] != nil {
				rest = append(rest, gr)
				continue
			}
			icon := ""
			if gr.Arch != nil {
				icon = gr.Arch.Icon
			}
			out = append(out, addition{text: archDeclSrc("group", gr.ID, icon, "", gr.Label.Raw, gr.Parent)})
			placed[gr.ID] = true
			progress = true
		}
		if !progress {
			for _, gr := range rest {
				icon := ""
				if gr.Arch != nil {
					icon = gr.Arch.Icon
				}
				out = append(out, addition{text: archDeclSrc("group", gr.ID, icon, "", gr.Label.Raw, gr.Parent)})
			}
			break
		}
		pending = rest
	}
	for _, n := range g.Nodes {
		if p.seen["node:"+n.ID] {
			continue
		}
		a := n.Arch
		if a == nil {
			a = &diagram.ArchData{}
		}
		kind := "service"
		if a.Junction {
			kind = "junction"
		}
		out = append(out, addition{text: archDeclSrc(kind, n.ID, a.Icon, a.IconText, n.Label.Raw, n.Group)})
	}
	for _, e := range g.Edges {
		if e.Key != "" && p.seen["edge:"+e.Key] {
			continue
		}
		out = append(out, addition{text: archEdgeSrc(e)})
	}
	for _, a := range g.Aligns {
		if a.Key != "" && p.seen["align:"+a.Key] {
			continue
		}
		out = append(out, addition{text: "align " + a.Dir + " " + strings.Join(a.Members, " ")})
	}
	return out
}

// afterHeader is the index of the first statement that starts a line after the
// header, where a title added to the document goes: not into the header's own line.
func (p *archPlan) afterHeader() int {
	if p.headerAt < 0 {
		return 0
	}
	for i := p.headerAt + 1; i < len(p.stmts); i++ {
		if st := p.stmts[i]; st.Start == 0 || p.w.src.Text[st.Start-1] == '\n' || p.w.src.Text[st.Start-1] == '\r' {
			return i
		}
	}
	return len(p.stmts)
}
