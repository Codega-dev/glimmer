package mermaid

import (
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

func init() {
	registerWriter(diagram.KindC4, kindWriter{
		facets: c4Facets,
		plan:   newC4Plan,
		header: func(d *diagram.Doc) string { return c4HeaderWord(d.Sub) + "\n" },
		skeleton: func(d *diagram.Doc) *diagram.Doc {
			return &diagram.Doc{Kind: d.Kind, Sub: d.Sub, Graph: &diagram.GraphData{}}
		},
		signature: c4Signature,
		ownTitle:  true,
	})
}

// The refs a statement declares, by statement kind:
//
//	header        C4Context ...                doc/sub
//	title         title X                      doc/title
//	accTitle      accTitle: X                  doc/accTitle
//	accDescr      accDescr, accDescription     doc/accDescr
//	element       a Person, System, ...        node:ID/decl, and label, tech, descr, sprite, tags, link
//	subgraph      a boundary's header          group:ID/decl, and label, type, tech, descr, tags, link, sprite
//	subgraph-end  a boundary's `}`             group:ID/end
//	rel           a Rel, BiRel, ...            edge:eN/decl, and label, tech, descr, sprite, tags, link
//	update        UpdateElementStyle, ...      node:ID, group:ID or edge:eN /style
//	layout        UpdateLayoutConfig           doc/layout
//
// A part is on the last statement that set it, or, when none did, on the last
// that declared the element, so an edit of it has a statement to land in.

// --- facets -------------------------------------------------------------------

// c4StyleFields is the value of the fields of an element's style that no colour
// holds, in one string.
func c4StyleFields(vals ...string) string { return strings.Join(vals, "\x1f") }

func c4NodeParts(n *diagram.Node) map[string]string {
	c := n.C4
	if c == nil {
		c = &diagram.C4Data{}
	}
	pos := ""
	if n.Pos != nil {
		pos = strconv.Itoa(n.Pos.X) + "," + strconv.Itoa(n.Pos.Y)
	}
	link := ""
	if n.Link != nil {
		link = n.Link.Href
	}
	bg, border, font := c4StyleParts(n.Style)
	return map[string]string{
		"decl": c.Type + "\x1f" + n.Group, "label": n.Label.Raw, "tech": c.Technology.Raw, "descr": c.Description.Raw,
		"sprite": c.Sprite, "tags": c.Tags, "link": link, "pos": pos,
		"style": c4StyleFields(bg, border, font, c.Shadowing, c.Shape, c.LegendText, c.LegendSprite, c.StyleSprite, c.StyleTechn),
	}
}

func c4GroupParts(g *diagram.Group) map[string]string {
	x := func(k string) string { return c4Extra(g.Extras, k) }
	bg, border, font := c4StyleParts(g.Style)
	return map[string]string{
		"decl": g.Parent + "\x1f" + x(diagram.C4NodeKey), "label": g.Label.Raw, "type": x(diagram.C4TypeKey), "tech": x(diagram.C4TechnKey),
		"descr": x(diagram.C4DescrKey), "tags": x(diagram.C4TagsKey), "link": x(diagram.C4LinkKey), "sprite": x(diagram.C4SpriteKey),
		"end": "1",
		"style": c4StyleFields(bg, border, font, x(diagram.C4ShadowingKey), x(diagram.C4ShapeKey), x(diagram.C4LegendTextKey),
			x(diagram.C4LegendSpriteKey), x(diagram.C4StyleSpriteKey), x(diagram.C4StyleTechnKey)),
	}
}

func c4EdgeParts(e *diagram.Edge) map[string]string {
	x := func(k string) string { return c4Extra(e.Extras, k) }
	_, line, text := c4StyleParts(e.Style)
	return map[string]string{
		"decl": e.From + "\x1f" + e.To + "\x1f" + x(diagram.C4TypeKey) + "\x1f" + x(diagram.C4IndexKey), "label": e.Label.Raw,
		"tech": x(diagram.C4TechnKey), "descr": x(diagram.C4DescrKey), "sprite": x(diagram.C4SpriteKey), "tags": x(diagram.C4TagsKey),
		"link":  x(diagram.C4LinkKey),
		"style": c4StyleFields(line, text, x(diagram.C4OffsetXKey), x(diagram.C4OffsetYKey)),
	}
}

func c4DocParts(d *diagram.Doc) map[string]string {
	return map[string]string{
		"sub": d.Sub, "title": d.Title, "accTitle": d.AccTitle, "accDescr": d.AccDescr,
		"layout": c4Extra(d.Extras, diagram.C4ShapesPerRowKey) + "," + c4Extra(d.Extras, diagram.C4BoundariesPerRowKey),
	}
}

func c4Facets(d *diagram.Doc) map[diagram.Ref]string {
	f := map[diagram.Ref]string{}
	for part, v := range c4DocParts(d) {
		f[diagram.Ref{Elem: "doc", Part: part}] = v
	}
	if d.Graph == nil {
		return f
	}
	for _, n := range d.Graph.Nodes {
		for part, v := range c4NodeParts(n) {
			f[diagram.Ref{Elem: "node:" + n.ID, Part: part}] = v
		}
	}
	for _, g := range d.Graph.Groups {
		for part, v := range c4GroupParts(g) {
			f[diagram.Ref{Elem: "group:" + g.ID, Part: part}] = v
		}
	}
	// An edge with no key has no statement to refer to; the ones in the model
	// are a facet of the document, so adding one counts as a change and the
	// text written for it is read back and checked.
	var added []string
	for _, e := range d.Graph.Edges {
		if e.Key == "" {
			p := c4EdgeParts(e)
			added = append(added, p["decl"]+"\x1f"+p["label"])
			continue
		}
		for part, v := range c4EdgeParts(e) {
			f[diagram.Ref{Elem: "edge:" + e.Key, Part: part}] = v
		}
	}
	f[diagram.Ref{Elem: "doc", Part: "new-edges"}] = strings.Join(added, "\x1e")
	return f
}

// c4Signature is what a reparse must give back: the model without the keys the
// parser assigns, as a sorted list.
func c4Signature(d *diagram.Doc) []string {
	var out []string
	add := func(prefix string, parts map[string]string) {
		var b strings.Builder
		b.WriteString(prefix)
		for _, k := range sortedKeys(parts) {
			b.WriteString("\x1e" + k + "=" + parts[k])
		}
		out = append(out, b.String())
	}
	add("doc", c4DocParts(d))
	out = append(out, "raw\x1e"+strconv.Itoa(len(d.Raw)))
	if d.Graph == nil {
		return out
	}
	for _, n := range d.Graph.Nodes {
		add("node\x1e"+n.ID, c4NodeParts(n))
	}
	for _, g := range d.Graph.Groups {
		add("group\x1e"+g.ID, c4GroupParts(g))
	}
	for _, e := range d.Graph.Edges {
		p := c4EdgeParts(e)
		add("edge\x1e"+p["decl"], p)
	}
	sort.Strings(out)
	return out
}

// --- spelling -----------------------------------------------------------------

// c4Quote spells a text as an argument: quoted, a quote inside it as `#quot;`.
// An empty text is `""`.
func c4Quote(s string) string { return `"` + strings.ReplaceAll(s, `"`, "#quot;") + `"` }

var c4BareRe = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.\-]*$`)

// c4Alias spells an alias or an end of a relation: bare when it is plain.
func c4Alias(s string) string {
	if c4BareRe.MatchString(s) {
		return s
	}
	return c4Quote(s)
}

// c4Call joins a macro word and its arguments, dropping the empty ones from the
// end.
func c4Call(word string, args ...string) string {
	for len(args) > 0 && (args[len(args)-1] == "" || args[len(args)-1] == `""`) {
		args = args[:len(args)-1]
	}
	return word + "(" + strings.Join(args, ", ") + ")"
}

// c4TypeWords is the macro that makes an element of each type.
var c4TypeWords = func() map[string]string {
	m := map[string]string{}
	for _, mc := range c4Macros {
		if mc.cat == "person" || mc.cat == "container" {
			if _, ok := m[mc.typ]; !ok {
				m[mc.typ] = mc.word
			}
		}
	}
	return m
}()

// c4RelWords is the macro that makes a relation of each type.
var c4RelWords = map[string]string{"rel": "Rel", "birel": "BiRel", "rel_u": "Rel_U", "rel_d": "Rel_D", "rel_l": "Rel_L", "rel_r": "Rel_R", "rel_b": "Rel_Back"}

// c4NodeWords is the macro of each kind of deployment node.
var c4NodeWords = map[string]string{"node": "Node", "nodeL": "Node_L", "nodeR": "Node_R"}

// c4ElementSrc spells an element.
func c4ElementSrc(n *diagram.Node) string {
	c := n.C4
	if c == nil {
		c = &diagram.C4Data{Type: "system"}
	}
	link := ""
	if n.Link != nil {
		link = n.Link.Href
	}
	word := c4TypeWords[c.Type]
	if word == "" {
		word = "System"
	}
	var args []string
	if diagram.C4Level(c.Type) == "person" || diagram.C4Level(c.Type) == "system" {
		args = []string{c4Alias(n.ID), c4Quote(n.Label.Raw), c4Quote(c.Description.Raw), c4Quote(c.Sprite), c4Quote(c.Tags), c4Quote(link)}
	} else {
		args = []string{c4Alias(n.ID), c4Quote(n.Label.Raw), c4Quote(c.Technology.Raw), c4Quote(c.Description.Raw), c4Quote(c.Sprite), c4Quote(c.Tags), c4Quote(link)}
	}
	return c4Call(word, args...)
}

// c4GroupMacro is the macro word of a boundary or deployment node, and whether
// it splices its own type (so the third argument is the tags).
func c4GroupMacro(g *diagram.Group) (word string, spliced bool) {
	if k := c4Extra(g.Extras, diagram.C4NodeKey); k != "" {
		if w, ok := c4NodeWords[k]; ok {
			return w, false
		}
		return "Node", false
	}
	switch c4Extra(g.Extras, diagram.C4TypeKey) {
	case "SYSTEM":
		return "System_Boundary", true
	case "ENTERPRISE":
		return "Enterprise_Boundary", true
	case "CONTAINER":
		return "Container_Boundary", true
	}
	return "Boundary", false
}

// c4GroupSrc spells a boundary's header, without its brace.
func c4GroupSrc(g *diagram.Group) string {
	x := func(k string) string { return c4Extra(g.Extras, k) }
	word, spliced := c4GroupMacro(g)
	switch {
	case x(diagram.C4NodeKey) != "":
		return c4Call(word, c4Alias(g.ID), c4Quote(g.Label.Raw), c4Quote(x(diagram.C4TypeKey)), c4Quote(x(diagram.C4DescrKey)), `""`, c4Quote(x(diagram.C4TagsKey)), c4Quote(x(diagram.C4LinkKey)))
	case spliced:
		return c4Call(word, c4Alias(g.ID), c4Quote(g.Label.Raw), c4Quote(x(diagram.C4TagsKey)), c4Quote(x(diagram.C4LinkKey)))
	}
	typ := x(diagram.C4TypeKey)
	if typ == "system" && x(diagram.C4TagsKey) == "" && x(diagram.C4LinkKey) == "" {
		typ = ""
	}
	return c4Call(word, c4Alias(g.ID), c4Quote(g.Label.Raw), c4Quote(typ), c4Quote(x(diagram.C4TagsKey)), c4Quote(x(diagram.C4LinkKey)))
}

// c4RelSrc spells a relation.
func c4RelSrc(e *diagram.Edge) string {
	x := func(k string) string { return c4Extra(e.Extras, k) }
	word := c4RelWords[x(diagram.C4TypeKey)]
	if word == "" {
		word = "Rel"
	}
	args := []string{c4Alias(e.From), c4Alias(e.To), c4Quote(e.Label.Raw), c4Quote(x(diagram.C4TechnKey)), c4Quote(x(diagram.C4DescrKey)),
		c4Quote(x(diagram.C4SpriteKey)), c4Quote(x(diagram.C4TagsKey)), c4Quote(x(diagram.C4LinkKey))}
	if idx := x(diagram.C4IndexKey); idx != "" {
		word = "RelIndex"
		args = append([]string{c4Quote(idx)}, args...)
	}
	return c4Call(word, args...)
}

// c4Named spells the named arguments of an update statement: `$key="value"` for
// each value that is set, in the order given.
func c4Named(keys []string, vals []string) []string {
	var out []string
	for i, v := range vals {
		if v != "" {
			out = append(out, "$"+keys[i]+"="+c4Quote(v))
		}
	}
	return out
}

var c4ElStyleKeys = []string{"bgColor", "fontColor", "borderColor", "shadowing", "shape", "sprite", "techn", "legendText", "legendSprite"}

// c4ElementStyleSrc spells the UpdateElementStyle of an element: a named
// argument for each field it sets, which no place in the list can misplace.
func c4ElementStyleSrc(id string, bg, border, font string, other ...string) string {
	vals := append([]string{bg, font, border}, other...)
	return c4Call("UpdateElementStyle", append([]string{c4Alias(id)}, c4Named(c4ElStyleKeys, vals)...)...)
}

func c4NodeStyleSrc(n *diagram.Node) string {
	c := n.C4
	if c == nil {
		c = &diagram.C4Data{}
	}
	bg, border, font := c4StyleParts(n.Style)
	return c4ElementStyleSrc(n.ID, bg, border, font, c.Shadowing, c.Shape, c.StyleSprite, c.StyleTechn, c.LegendText, c.LegendSprite)
}

func c4GroupStyleSrc(g *diagram.Group) string {
	x := func(k string) string { return c4Extra(g.Extras, k) }
	bg, border, font := c4StyleParts(g.Style)
	return c4ElementStyleSrc(g.ID, bg, border, font, x(diagram.C4ShadowingKey), x(diagram.C4ShapeKey), x(diagram.C4StyleSpriteKey),
		x(diagram.C4StyleTechnKey), x(diagram.C4LegendTextKey), x(diagram.C4LegendSpriteKey))
}

func c4EdgeStyleSrc(e *diagram.Edge) string {
	_, line, text := c4StyleParts(e.Style)
	args := []string{c4Alias(e.From), c4Alias(e.To)}
	args = append(args, c4Named([]string{"textColor", "lineColor", "offsetX", "offsetY"},
		[]string{text, line, c4Extra(e.Extras, diagram.C4OffsetXKey), c4Extra(e.Extras, diagram.C4OffsetYKey)})...)
	return c4Call("UpdateRelStyle", args...)
}

func c4StyleEmpty(vals ...string) bool {
	for _, v := range vals {
		if v != "" {
			return false
		}
	}
	return true
}

// c4LayoutSrc spells UpdateLayoutConfig. The grammar's first argument is the
// shapes per row whatever its name, so an unset one is an empty argument.
func c4LayoutSrc(d *diagram.Doc) string {
	a, b := c4Extra(d.Extras, diagram.C4ShapesPerRowKey), c4Extra(d.Extras, diagram.C4BoundariesPerRowKey)
	first, second := `""`, ""
	if a != "" {
		first = "$c4ShapeInRow=" + c4Quote(a)
	}
	if b != "" {
		second = "$c4BoundaryInRow=" + c4Quote(b)
	}
	return c4Call("UpdateLayoutConfig", first, second)
}

// --- patching one statement ---------------------------------------------------

// c4Restructure reads one macro statement's text again, for where its
// arguments are. Offsets in the result are in body.
func c4Restructure(body string) (*c4Node, bool) {
	const head = "C4Context\n"
	f := newFrame(head + body + "\n")
	p := newC4Parser(f)
	p.toks = c4Tokens(string(f.text.b))
	if p.toks[0].kind != c4kHeader {
		return nil, false
	}
	p.next()
	if p.peek().kind == c4kNewline {
		p.next()
	}
	var n *c4Node
	ok := p.try(func() {
		if p.peek().kind != c4kMacro {
			p.fail()
		}
		n = p.macro()
	})
	if !ok {
		return nil, false
	}
	for i := range n.args {
		if a := &n.args[i]; a.sp != (eSpan{}) {
			a.sp = eSpan{a.sp.s - len(head), a.sp.e - len(head)}
		}
	}
	n.closeAt -= len(head)
	return n, true
}

// c4Part is one argument an edit changes: the place it takes, the name a named
// argument for it has, and the new text.
type c4Part struct {
	slot int
	key  string
	val  string
	// params is how many arguments the macro takes, and inert the place of the
	// label: a named argument there is read as the label and sets nothing.
	params, inert int
}

// c4Patch rewrites the arguments of one macro statement in place: each part's
// argument is replaced (or added, behind empty arguments that fill the places
// before it). It reports false when that cannot be done without changing
// what another argument means.
func c4Patch(body string, parts []c4Part) (string, bool) {
	n, ok := c4Restructure(body)
	if !ok || n.closeAt < 0 {
		return "", false
	}
	sort.Slice(parts, func(i, j int) bool { return parts[i].slot < parts[j].slot })
	var edits []chartEdit
	next := len(n.args)
	var tail strings.Builder
	for _, pt := range parts {
		var target *c4Arg
		if pt.slot < len(n.args) && !n.args[pt.slot].named {
			target = &n.args[pt.slot]
		} else {
			for i := range n.args {
				if n.args[i].named && n.args[i].key == pt.key && i != pt.inert {
					target = &n.args[i]
				}
			}
		}
		switch {
		case target != nil && target.sp == (eSpan{}):
			return "", false
		case target != nil && target.named:
			if pt.val == "" {
				return "", false
			}
			edits = append(edits, chartEdit{target.sp.s, target.sp.e, "$" + target.key + "=" + c4Quote(pt.val)})
		case target != nil && pt.val == "" && target == &n.args[len(n.args)-1] && len(n.args) > 1 && n.args[len(n.args)-2].sp != (eSpan{}):
			// The last argument is cleared: it goes, with its comma.
			edits = append(edits, chartEdit{n.args[len(n.args)-2].sp.e, target.sp.e, ""})
		case target != nil:
			edits = append(edits, chartEdit{target.sp.s, target.sp.e, c4Quote(pt.val)})
		case pt.val == "":
		case pt.slot == next:
			tail.WriteString(", " + c4Quote(pt.val))
			next++
		case pt.key != "label" && next < pt.params:
			// Another place is next: a named argument names its field wherever it
			// stands, and the places before it stay as they are.
			tail.WriteString(", $" + pt.key + "=" + c4Quote(pt.val))
			next++
		default:
			return "", false
		}
	}
	if tail.Len() > 0 {
		edits = append(edits, chartEdit{n.closeAt, n.closeAt, tail.String()})
	}
	return applyChartEdits(body, edits), true
}

// c4Slots are the places of the optional arguments of a macro, by part, and in
// "_n" how many arguments the macro takes. An absent entry means the macro has
// no place for that part.
func c4Slots(m *c4Macro) map[string]int {
	switch m.cat {
	case "person":
		return map[string]int{"label": 1, "descr": 2, "sprite": 3, "tags": 4, "link": 5, "_n": 6}
	case "container":
		return map[string]int{"label": 1, "tech": 2, "descr": 3, "sprite": 4, "tags": 5, "link": 6, "_n": 7}
	case "rel":
		return map[string]int{"label": 2, "tech": 3, "descr": 4, "sprite": 5, "tags": 6, "link": 7, "_n": 8}
	case "relindex":
		return map[string]int{"label": 3, "tech": 4, "descr": 5, "sprite": 6, "tags": 7, "link": 8, "_n": 9}
	case "boundary":
		if m.splice != "" {
			return map[string]int{"label": 1, "tags": 2, "link": 3, "_n": 4}
		}
		return map[string]int{"label": 1, "type": 2, "tags": 3, "link": 4, "_n": 5}
	case "deploy":
		return map[string]int{"label": 1, "type": 2, "descr": 3, "tags": 5, "link": 6, "_n": 7}
	}
	return nil
}

// c4PartKey is the name of the named argument for a part.
func c4PartKey(part string) string {
	if part == "tech" {
		return "techn"
	}
	return part
}

// --- the plan -----------------------------------------------------------------

type c4Plan struct {
	w     *writer
	d     *diagram.Doc
	stmts []diagram.Stmt

	nodes  map[string]*diagram.Node
	groups map[string]*diagram.Group
	edges  map[string]*diagram.Edge

	seenN, seenG, seenE map[string]bool
	// styled says an element's style has a statement that is kept or restated.
	styled map[string]bool
	// lastUpd is the last update statement of each element, and lastLayout the
	// last UpdateLayoutConfig.
	lastUpd    map[string]int
	lastLayout int
	has        map[string]bool
}

func newC4Plan(w *writer) kindPlan {
	p := &c4Plan{w: w, d: w.d, stmts: w.src.Stmts, nodes: map[string]*diagram.Node{}, groups: map[string]*diagram.Group{}, edges: map[string]*diagram.Edge{},
		seenN: map[string]bool{}, seenG: map[string]bool{}, seenE: map[string]bool{}, styled: map[string]bool{}, lastUpd: map[string]int{}, lastLayout: -1, has: map[string]bool{}}
	if g := w.d.Graph; g != nil {
		for _, n := range g.Nodes {
			p.nodes[n.ID] = n
		}
		for _, gr := range g.Groups {
			p.groups[gr.ID] = gr
		}
		for _, e := range g.Edges {
			if e.Key != "" {
				p.edges[e.Key] = e
			}
		}
	}
	for i, st := range p.stmts {
		switch st.Kind {
		case "update":
			for _, r := range st.Refs {
				if r.Part == "style" {
					p.lastUpd[r.Elem] = i
				}
			}
		case "layout":
			p.lastLayout = i
		case "title", "accTitle", "accDescr", "header":
			p.has[st.Kind] = true
		}
	}
	return p
}

// c4Elem is the element a statement is about: the id of its decl ref, or for an
// update statement of its style ref.
func c4Elem(st diagram.Stmt) string {
	for _, r := range st.Refs {
		if r.Part == "decl" || r.Part == "end" || r.Part == "style" {
			return r.Elem
		}
	}
	return ""
}

// declChanged reports whether an element is written again from the model: it was
// retyped or moved, so its old statement goes and a new one is added after its
// siblings (and a style statement for it must follow that, so it goes too).
func (p *c4Plan) declChanged(elem string) bool {
	return p.w.changed[diagram.Ref{Elem: elem, Part: "decl"}]
}

func (p *c4Plan) dirty(i int, byRefs bool) bool { return byRefs }

func (p *c4Plan) keep(i int) {
	st := p.stmts[i]
	elem := c4Elem(st)
	switch st.Kind {
	case "element":
		p.seenN[strings.TrimPrefix(elem, "node:")] = true
	case "subgraph":
		p.seenG[strings.TrimPrefix(elem, "group:")] = true
	case "rel":
		p.seenE[strings.TrimPrefix(elem, "edge:")] = true
	case "update":
		p.styled[elem] = true
	}
}

// changedParts lists the parts of elem, among names, whose facet changed.
func (p *c4Plan) changedParts(elem string, names ...string) []string {
	var out []string
	for _, n := range names {
		if p.w.changed[diagram.Ref{Elem: elem, Part: n}] {
			out = append(out, n)
		}
	}
	return out
}

// patch edits the macro of a statement for the changed parts, whose new texts
// val gives; it reports false when the statement has to be written again.
func (p *c4Plan) patch(body string, changed []string, val func(part string) string) (string, bool) {
	n, ok := c4Restructure(body)
	if !ok {
		return "", false
	}
	slots := c4Slots(n.m)
	var parts []c4Part
	for _, part := range changed {
		slot, ok := slots[part]
		if !ok {
			return "", false
		}
		parts = append(parts, c4Part{slot: slot, key: c4PartKey(part), val: val(part), params: slots["_n"], inert: slots["label"]})
	}
	return c4Patch(body, parts)
}

func (p *c4Plan) restate(i int) string {
	st := p.stmts[i]
	text := p.w.src.Text[st.Start:st.End]
	indent, body, term := splitStmt(text)
	elem := c4Elem(st)
	d := p.d
	switch st.Kind {
	case "header":
		return indent + c4HeaderWord(d.Sub) + term
	case "title":
		if strings.TrimSpace(d.Title) == "" {
			return ""
		}
		// The blanks after a title are part of it (`[^#\n;]+`): the model's
		// title holds them, so the terminator is only what follows them.
		return indent + "title " + d.Title + strings.TrimLeft(term, " \t")
	case "accTitle":
		if d.AccTitle == "" {
			return ""
		}
		return indent + "accTitle: " + d.AccTitle + term
	case "accDescr":
		if d.AccDescr == "" {
			return ""
		}
		if strings.Contains(d.AccDescr, "\n") {
			return indent + "accDescr {\n" + d.AccDescr + "\n}" + term
		}
		return indent + "accDescr: " + d.AccDescr + term
	case "layout":
		if i != p.lastLayout {
			return text
		}
		if c4Extra(d.Extras, diagram.C4ShapesPerRowKey) == "" && c4Extra(d.Extras, diagram.C4BoundariesPerRowKey) == "" {
			return ""
		}
		return indent + c4LayoutSrc(d) + term
	case "element":
		id := strings.TrimPrefix(elem, "node:")
		n := p.nodes[id]
		if n == nil || p.w.changed[diagram.Ref{Elem: elem, Part: "decl"}] {
			return ""
		}
		p.seenN[id] = true
		if changed := p.changedParts(elem, "label", "tech", "descr", "sprite", "tags", "link"); len(changed) > 0 {
			np := c4NodeParts(n)
			if out, ok := p.patch(body, changed, func(part string) string { return np[part] }); ok {
				return indent + out + term
			}
			return indent + c4ElementSrc(n) + term
		}
		return text
	case "rel":
		key := strings.TrimPrefix(elem, "edge:")
		e := p.edges[key]
		if e == nil || p.w.changed[diagram.Ref{Elem: elem, Part: "decl"}] {
			return ""
		}
		p.seenE[key] = true
		if changed := p.changedParts(elem, "label", "tech", "descr", "sprite", "tags", "link"); len(changed) > 0 {
			ep := c4EdgeParts(e)
			if out, ok := p.patch(body, changed, func(part string) string { return ep[part] }); ok {
				return indent + out + term
			}
			return indent + c4RelSrc(e) + term
		}
		return text
	case "subgraph":
		id := strings.TrimPrefix(elem, "group:")
		g := p.groups[id]
		if g == nil {
			return ""
		}
		p.seenG[id] = true
		if p.w.changed[diagram.Ref{Elem: elem, Part: "decl"}] {
			return text
		}
		changed := p.changedParts(elem, "label", "type", "descr", "tags", "link")
		if len(changed) == 0 {
			return text
		}
		gp := c4GroupParts(g)
		if out, ok := p.patch(body, changed, func(part string) string { return gp[part] }); ok {
			return indent + out + term
		}
		// The header is written again; its brace stays where it was.
		brace := ""
		if k := strings.LastIndexByte(body, ')'); k >= 0 {
			brace = body[k+1:]
		}
		if strings.TrimSpace(brace) == "" {
			brace = " {"
		}
		return indent + c4GroupSrc(g) + brace + term
	case "subgraph-end":
		if p.groups[strings.TrimPrefix(elem, "group:")] == nil {
			return ""
		}
		return text
	case "update":
		if i != p.lastUpd[elem] || p.declChanged(elem) {
			return ""
		}
		line := ""
		switch {
		case strings.HasPrefix(elem, "node:"):
			if n := p.nodes[strings.TrimPrefix(elem, "node:")]; n != nil {
				line = c4StyleLineOf(n)
			}
		case strings.HasPrefix(elem, "group:"):
			if g := p.groups[strings.TrimPrefix(elem, "group:")]; g != nil {
				line = c4GroupStyleLine(g)
			}
		case strings.HasPrefix(elem, "edge:"):
			if e := p.edges[strings.TrimPrefix(elem, "edge:")]; e != nil {
				line = c4EdgeStyleLine(e)
			}
		}
		if line == "" {
			return ""
		}
		p.styled[elem] = true
		return indent + line + term
	}
	return text
}

// c4StyleLineOf is the UpdateElementStyle of a node, or "" when it has no style.
func c4StyleLineOf(n *diagram.Node) string {
	parts := c4NodeParts(n)["style"]
	if c4StyleEmpty(strings.Split(parts, "\x1f")...) {
		return ""
	}
	return c4NodeStyleSrc(n)
}

func c4GroupStyleLine(g *diagram.Group) string {
	if c4StyleEmpty(strings.Split(c4GroupParts(g)["style"], "\x1f")...) {
		return ""
	}
	return c4GroupStyleSrc(g)
}

func c4EdgeStyleLine(e *diagram.Edge) string {
	if c4StyleEmpty(strings.Split(c4EdgeParts(e)["style"], "\x1f")...) {
		return ""
	}
	return c4EdgeStyleSrc(e)
}

// adds writes what no statement says: elements at the end of their boundary
// (a new boundary with its members), relations, styles and the document's own
// statements at the end of the document.
func (p *c4Plan) adds() []addition {
	d := p.d
	var out []addition
	g := d.Graph
	if g == nil {
		return nil
	}
	emitted := map[string]bool{}
	var block func(gr *diagram.Group, depth int) []string
	block = func(gr *diagram.Group, depth int) []string {
		ind := strings.Repeat("    ", depth)
		emitted[gr.ID] = true
		lines := []string{ind + c4GroupSrc(gr) + " {"}
		for _, n := range g.Nodes {
			if n.Group == gr.ID && !p.seenN[n.ID] {
				lines = append(lines, ind+"    "+c4ElementSrc(n))
				p.seenN[n.ID] = true
			}
		}
		for _, c := range g.Groups {
			if c.Parent == gr.ID && !p.seenG[c.ID] && !emitted[c.ID] {
				lines = append(lines, block(c, depth+1)...)
			}
		}
		return append(lines, ind+"}")
	}
	for _, gr := range g.Groups {
		if p.seenG[gr.ID] || emitted[gr.ID] {
			continue
		}
		// A group inside a group that is new is written with its parent.
		if parent := p.groups[gr.Parent]; parent != nil && !p.seenG[parent.ID] {
			continue
		}
		out = append(out, addition{group: gr.Parent, text: strings.Join(block(gr, 0), "\x00")})
	}
	for _, n := range g.Nodes {
		if !p.seenN[n.ID] {
			p.seenN[n.ID] = true
			out = append(out, addition{group: n.Group, text: c4ElementSrc(n)})
		}
	}
	for _, e := range g.Edges {
		if e.Key == "" || !p.seenE[e.Key] {
			if e.Key != "" {
				p.seenE[e.Key] = true
			}
			out = append(out, addition{text: c4RelSrc(e)})
		}
	}
	changed := func(elem string) bool {
		return p.w.changed[diagram.Ref{Elem: elem, Part: "style"}] || p.declChanged(elem)
	}
	for _, n := range g.Nodes {
		if elem := "node:" + n.ID; changed(elem) && !p.styled[elem] {
			if line := c4StyleLineOf(n); line != "" {
				out = append(out, addition{text: line})
			}
		}
	}
	for _, gr := range g.Groups {
		if elem := "group:" + gr.ID; changed(elem) && !p.styled[elem] {
			if line := c4GroupStyleLine(gr); line != "" {
				out = append(out, addition{text: line})
			}
		}
	}
	for _, e := range g.Edges {
		if e.Key == "" {
			if line := c4EdgeStyleLine(e); line != "" {
				out = append(out, addition{text: line})
			}
			continue
		}
		if elem := "edge:" + e.Key; changed(elem) && !p.styled[elem] {
			if line := c4EdgeStyleLine(e); line != "" {
				out = append(out, addition{text: line})
			}
		}
	}
	chg := func(part string) bool { return p.w.changed[diagram.Ref{Elem: "doc", Part: part}] }
	if chg("layout") && p.lastLayout < 0 && (c4Extra(d.Extras, diagram.C4ShapesPerRowKey) != "" || c4Extra(d.Extras, diagram.C4BoundariesPerRowKey) != "") {
		out = append(out, addition{text: c4LayoutSrc(d)})
	}
	if chg("title") && !p.has["title"] && strings.TrimSpace(d.Title) != "" {
		out = append(out, addition{text: "title " + d.Title})
	}
	if chg("accTitle") && !p.has["accTitle"] && d.AccTitle != "" {
		out = append(out, addition{text: "accTitle: " + d.AccTitle})
	}
	if chg("accDescr") && !p.has["accDescr"] && d.AccDescr != "" {
		if strings.Contains(d.AccDescr, "\n") {
			out = append(out, addition{text: "accDescr {\n" + d.AccDescr + "\n}"})
		} else {
			out = append(out, addition{text: "accDescr: " + d.AccDescr})
		}
	}
	return out
}
