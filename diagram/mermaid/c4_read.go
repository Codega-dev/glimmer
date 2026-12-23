package mermaid

import (
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

func init() { registerReader(diagram.KindC4, readC4) }

// readC4 reads a C4 document per c4Diagram.jison and c4Db.ts at Mermaid 12.4.1.
// The model follows what the database holds after parsing, not the statements:
//
//   - an element (Person, System, Container, Component, their Db, Queue and
//     _Ext forms) is a Node named by its alias, with its payload in Node.C4;
//   - a boundary and a deployment node are Groups (GroupC4Boundary), nested as
//     the statements nest, with their C4 facts in Extras;
//   - a relation is an Edge, joining the two aliases it names; the database keeps
//     one relation for each ordered pair, the last statement winning;
//   - UpdateElementStyle gives a node or group its Style (fill from the background
//     colour, stroke from the border, color from the font colour) and the
//     fields nothing draws; UpdateRelStyle gives an edge its Style and offsets;
//   - UpdateLayoutConfig sets the document's shapes and boundaries per row;
//   - the header word is Doc.Sub, the title and the accessibility texts are
//     Doc.Title, AccTitle and AccDescr.
//
// Mermaid's database has habits the reader keeps:
//   - a name written twice is one element, and what the later statement leaves out
//     (an optional argument) stays as the earlier one set it;
//   - a named argument (`$descr="x"`) sets the field it names, whichever place it
//     stands in, and a text in a place no field of that macro reads is dropped
//     (a deployment node has no sprite);
//   - a boundary macro other than `Boundary` puts its own word in the type
//     place, so a third argument of `System_Boundary` is its tags;
//   - `accTitle` is read as the accessibility title here; Mermaid's C4 grammar
//     hands it to the diagram title.
//
// Statements the grammar accepts and the database does nothing with are raw: a
// `Rel` with fewer than three arguments, an `UpdateElementStyle` for a name
// nothing declared, an empty `accDescr { }`, a relation to a name that is
// neither an element nor a boundary. So are the statements the model cannot say:
// a named argument that renames the alias or an end of a relation, an element
// and a boundary of one name, a boundary inside itself. And a boundary with no `}`.
func readC4(f *frame, d *diagram.Doc) []core {
	d.Graph = &diagram.GraphData{}
	p := newC4Parser(f)
	p.toks = c4Tokens(string(f.text.b))
	if p.toks[0].kind != c4kHeader {
		// Mermaid rejects a text that does not start with a header word.
		if body := f.bodyCore(); body != nil {
			return []core{*body}
		}
		return nil
	}
	hdr := p.next()
	hc := p.addCore(core{start: p.tokStart(hdr), end: p.stmtEnd(hdr), kind: "header"})
	d.Sub = c4Header[hdr.text]
	root := p.document(false)

	b := &c4Build{p: p, d: d, shapes: map[string]*c4El{}, bounds: map[string]*c4El{}, rels: map[string]*c4Rel{}, header: hc}
	b.run(root)
	return p.cores
}

// c4Owner remembers which statements an element, boundary or relation came
// from: all that declared it, and for each part the last that set it, which is
// the statement an edit of that part is written into.
type c4Owner struct {
	decl []int
	part map[string]int
}

func (o *c4Owner) set(part string, core int) {
	if o.part == nil {
		o.part = map[string]int{}
	}
	o.part[part] = core
}

// c4El is a shape or a boundary as the database holds it.
type c4El struct {
	c4Owner
	alias    string
	boundary bool
	// typ is a shape's typeC4Shape, or a deployment node's macro kind
	// ("node", "nodeL", "nodeR"); empty for a boundary.
	typ    string
	label  string
	props  map[string]string
	style  map[string]string
	parent string
	// order is the place in the database's list; closers are the cores of a boundary's `}`.
	closers    []int
	styleCores []int
	node       *c4Node
}

type c4Rel struct {
	c4Owner
	typ, from, to string
	label         string
	props         map[string]string
	style         map[string]string
	styleCores    []int
	index         string
	node          *c4Node
	idx           int
}

type c4Build struct {
	p      *c4Parser
	d      *diagram.Doc
	header int

	shapes     map[string]*c4El
	shapeOrder []*c4El
	bounds     map[string]*c4El
	boundOrder []*c4El
	rels       map[string]*c4Rel
	relOrder   []*c4Rel

	current string
	stack   []string

	title, accTitle, accDescr string
	titleCore, accTitleCore   int
	accDescrCore              int
	layoutCores               []int
	shapesPerRow, bndPerRow   int
	hasPerRow                 [2]bool
}

func (b *c4Build) run(root []*c4Node) {
	b.titleCore, b.accTitleCore, b.accDescrCore = -1, -1, -1
	b.current = "global"
	b.exec(root, "")
	b.finish()
}

// c4Key is the database's own key for a relation.
func c4Key(from, to string) string { return from + "\x00" + to }

// setCore assigns the group of a statement and of every core in its body.
func (b *c4Build) group(core int, g string) {
	if core >= 0 {
		b.p.cores[core].group = g
	}
}

func (b *c4Build) raw(n *c4Node) {
	b.p.cores[n.core].kind = kindRaw
}

// exec runs the statements in order, as the parser's actions run in the
// database.
func (b *c4Build) exec(doc []*c4Node, grp string) {
	for _, n := range doc {
		switch n.kind {
		case "title":
			b.title, b.titleCore = n.value, n.core
			b.group(n.core, grp)
		case "accTitle":
			b.accTitle, b.accTitleCore = n.value, n.core
			b.group(n.core, grp)
		case "accDescr":
			b.accDescr, b.accDescrCore = n.value, n.core
			b.group(n.core, grp)
		case "ignored":
			b.group(n.core, grp)
		case "unclosed":
			// Its header is raw and its statements stand where it stood.
			b.group(n.core, grp)
			b.exec(n.body, grp)
		case "boundary":
			b.group(n.core, grp)
			if !b.addBoundary(n) {
				b.raw(n)
				b.group(n.closer, grp)
				b.p.cores[n.closer].kind = kindRaw
				b.exec(n.body, grp)
				continue
			}
			id := n.args[0].val
			b.group(n.closer, id)
			b.exec(n.body, id)
			el := b.bounds[id]
			el.closers = append(el.closers, n.closer)
			b.current = b.stack[len(b.stack)-1]
			b.stack = b.stack[:len(b.stack)-1]
		case "macro":
			b.group(n.core, grp)
			if !b.macro(n) {
				b.raw(n)
			}
		}
	}
}

// arg returns argument i of a statement, and whether it is there.
func c4ArgAt(args []c4Arg, i int) (c4Arg, bool) {
	if i < len(args) {
		return args[i], true
	}
	return c4Arg{}, false
}

// text reads a positional text argument: a named one is not a text.
func c4Text(a c4Arg, ok bool) (string, bool) {
	if !ok || a.named {
		return "", false
	}
	return a.val, true
}

var c4StyleKeys = map[string]bool{"bgColor": true, "fontColor": true, "borderColor": true, "shadowing": true, "shape": true,
	"sprite": true, "techn": true, "legendText": true, "legendSprite": true}

var c4RelStyleKeys = map[string]bool{"textColor": true, "lineColor": true, "offsetX": true, "offsetY": true}

// partOf is the part a database field belongs to; "" for a field nothing models.
func c4PartOf(key string) string {
	switch key {
	case "label", "type", "descr", "sprite", "tags", "link":
		return key
	case "techn":
		return "tech"
	}
	return ""
}

// kv applies a named argument to a shape or boundary: the field it names takes
// the value, whichever place it stands in. It reports false for a key that
// would rename the element (`alias`).
func (el *c4El) kv(a c4Arg, core int) bool {
	switch a.key {
	case "label":
		el.label = a.val
	case "descr", "techn", "type", "sprite", "tags", "link":
		el.props[a.key] = a.val
	case "bgColor", "fontColor", "borderColor", "shadowing", "shape", "legendText", "legendSprite":
		el.style[a.key] = a.val
		return true
	default:
		return true
	}
	if part := c4PartOf(a.key); part != "" {
		el.set(part, core)
	}
	return true
}

// slots applies the optional arguments of a macro in order: for each place the
// field it holds, the database's default when the argument is absent.
type c4Slot struct {
	field string
	// def says what an absent argument does: "" nothing, "empty" sets the
	// field to empty when it has no value yet (`??=`), or a value that sets it
	// when the place is absent (a boundary's type).
	def string
	// plain is a place that is assigned only as a plain value (`assignAttributes`):
	// sprite, tags and link.
	skip bool
}

func (b *c4Build) ensure(el *c4El, args []c4Arg, first int, slots []c4Slot, core int) bool {
	for k, s := range slots {
		a, ok := c4ArgAt(args, first+k)
		if !ok {
			switch s.def {
			case "":
			case "empty":
				if _, has := el.props[s.field]; !has {
					el.props[s.field] = ""
				}
			default:
				el.props[s.field] = s.def
				el.set(c4PartOf(s.field), core)
			}
			continue
		}
		if s.skip {
			continue
		}
		if a.named {
			if !el.kv(a, core) {
				return false
			}
			continue
		}
		el.props[s.field] = a.val
		el.set(c4PartOf(s.field), core)
	}
	return true
}

// open finds or creates the element named by alias in the table of its sort.
// An empty alias has no ID in the model, so the statement is raw.
func (b *c4Build) open(alias string, boundary bool, core int) *c4El {
	if alias == "" {
		return nil
	}
	if boundary {
		if alias == "global" || b.shapes[alias] != nil {
			return nil
		}
		el := b.bounds[alias]
		if el == nil {
			el = &c4El{alias: alias, boundary: true, props: map[string]string{}, style: map[string]string{}}
			b.bounds[alias] = el
			b.boundOrder = append(b.boundOrder, el)
		}
		el.decl = append(el.decl, core)
		return el
	}
	if b.bounds[alias] != nil {
		return nil
	}
	el := b.shapes[alias]
	if el == nil {
		el = &c4El{alias: alias, props: map[string]string{}, style: map[string]string{}}
		b.shapes[alias] = el
		b.shapeOrder = append(b.shapeOrder, el)
	}
	el.decl = append(el.decl, core)
	return el
}

// renames reports whether an argument is named for a field that identifies the
// element or an end of a relation, which the model cannot hold.
func c4Renames(args []c4Arg, keys ...string) bool {
	for _, a := range args {
		if a.named {
			for _, k := range keys {
				if a.key == k {
					return true
				}
			}
		}
	}
	return false
}

// macro runs one element, relation, update or layout statement; false means
// the database does nothing with it or the model cannot hold it.
func (b *c4Build) macro(n *c4Node) bool {
	args := n.args
	switch n.m.cat {
	case "person", "container":
		a0, _ := c4ArgAt(args, 0)
		if a0.named || c4Renames(args, "alias") {
			return false
		}
		a1, has1 := c4ArgAt(args, 1)
		el := b.open(a0.val, false, n.core)
		if el == nil {
			return false
		}
		// A named argument in the label's place makes Mermaid's label an object
		// that draws as `[object Object]`, and the argument sets nothing: the
		// label is empty here.
		label := ""
		if has1 && !a1.named {
			label = a1.val
		}
		el.label = label
		el.set("label", n.core)
		var slots []c4Slot
		if n.m.cat == "person" {
			slots = []c4Slot{{field: "descr", def: "empty"}, {field: "sprite"}, {field: "tags"}, {field: "link"}}
		} else {
			slots = []c4Slot{{field: "techn", def: "empty"}, {field: "descr", def: "empty"}, {field: "sprite"}, {field: "tags"}, {field: "link"}}
		}
		if !b.ensure(el, args, 2, slots, n.core) {
			return false
		}
		el.typ = n.m.typ
		el.parent = b.current
		el.node = n
		return true
	case "rel", "relindex":
		return b.addRel(n)
	case "updel":
		return b.updateElement(n)
	case "updrel":
		return b.updateRel(n)
	case "layout":
		return b.layout(n)
	}
	return false
}

// addBoundary runs a boundary or deployment-node header and pushes it.
func (b *c4Build) addBoundary(n *c4Node) bool {
	args := append([]c4Arg(nil), n.args...)
	if n.m.splice != "" {
		at := min(2, len(args))
		args = append(args[:at], append([]c4Arg{{val: n.m.splice}}, args[at:]...)...)
	}
	a0, _ := c4ArgAt(args, 0)
	if a0.named || c4Renames(args, "alias") {
		return false
	}
	// A boundary inside itself would loop in the model.
	for g := b.current; g != "global" && g != "" && b.bounds[g] != nil; g = b.bounds[g].parent {
		if g == a0.val {
			return false
		}
	}
	el := b.open(a0.val, true, n.core)
	if el == nil {
		return false
	}
	a1, has1 := c4ArgAt(args, 1)
	label := ""
	if has1 && !a1.named {
		label = a1.val
	}
	el.label = label
	el.set("label", n.core)
	if n.m.cat == "boundary" {
		def := "system"
		if n.m.splice == "CONTAINER" {
			def = "container"
		}
		if !b.ensure(el, args, 2, []c4Slot{{field: "type", def: def}, {field: "tags"}, {field: "link"}}, n.core) {
			return false
		}
		el.typ = ""
	} else {
		if !b.ensure(el, args, 2, []c4Slot{{field: "type", def: "node"}, {field: "descr", def: "empty"}, {field: "sprite", skip: true}, {field: "tags"}, {field: "link"}}, n.core) {
			return false
		}
		el.typ = n.m.typ
	}
	el.parent = b.current
	el.node = n
	b.stack = append(b.stack, b.current)
	b.current = el.alias
	return true
}

// addRel is addRel of c4Db.ts.
func (b *c4Build) addRel(n *c4Node) bool {
	args := n.args
	index := ""
	if n.m.cat == "relindex" {
		if len(args) > 0 && !args[0].named {
			index = args[0].val
		}
		if len(args) > 0 {
			args = args[1:]
		}
	}
	from, ok1 := c4Text(c4ArgAt(args, 0))
	to, ok2 := c4Text(c4ArgAt(args, 1))
	label, ok3 := c4Text(c4ArgAt(args, 2))
	if !ok1 || !ok2 || !ok3 || c4Renames(args, "from", "to", "type") {
		return false
	}
	key := c4Key(from, to)
	r := b.rels[key]
	if r == nil {
		r = &c4Rel{from: from, to: to, props: map[string]string{}, style: map[string]string{}, idx: len(b.relOrder)}
		b.rels[key] = r
		b.relOrder = append(b.relOrder, r)
	}
	r.decl = append(r.decl, n.core)
	r.typ = n.m.typ
	r.label = label
	r.set("label", n.core)
	if n.m.cat == "relindex" {
		r.index = index
	}
	slots := []c4Slot{{field: "techn", def: "empty"}, {field: "descr", def: "empty"}, {field: "sprite"}, {field: "tags"}, {field: "link"}}
	for k, s := range slots {
		a, ok := c4ArgAt(args, 3+k)
		if !ok {
			if s.def == "empty" {
				if _, has := r.props[s.field]; !has {
					r.props[s.field] = ""
				}
			}
			continue
		}
		if a.named {
			switch a.key {
			case "label":
				r.label = a.val
				r.set("label", n.core)
			case "descr", "techn", "sprite", "tags", "link":
				r.props[a.key] = a.val
				r.set(c4PartOf(a.key), n.core)
			}
			continue
		}
		r.props[s.field] = a.val
		r.set(c4PartOf(s.field), n.core)
	}
	r.node = n
	return true
}

// updateElement is updateElStyle: the fields the named element takes.
func (b *c4Build) updateElement(n *c4Node) bool {
	name, ok := c4Text(c4ArgAt(n.args, 0))
	if !ok {
		return false
	}
	el := b.shapes[name]
	if el == nil {
		el = b.bounds[name]
	}
	if el == nil {
		return false
	}
	fields := []string{"bgColor", "fontColor", "borderColor", "shadowing", "shape", "sprite", "techn", "legendText", "legendSprite"}
	for k, f := range fields {
		a, ok := c4ArgAt(n.args, 1+k)
		if !ok {
			continue
		}
		if a.named {
			// `old[key] = value`: any field of the element, whichever place it is in.
			switch {
			case c4StyleKeys[a.key]:
				el.style[a.key] = a.val
			case a.key == "label":
				el.label = a.val
				el.set("label", n.core)
			case a.key == "descr" || a.key == "tags" || a.key == "link" || a.key == "type":
				el.props[a.key] = a.val
				el.set(a.key, n.core)
			}
			continue
		}
		el.style[f] = a.val
	}
	el.styleCores = append(el.styleCores, n.core)
	return true
}

// c4ParseInt is JavaScript's parseInt(s): an integer prefix, a `0x` prefix
// read as hexadecimal; ok is false for NaN.
func c4ParseInt(s string) (int, bool) {
	s = strings.TrimLeftFunc(s, isJSSpace)
	neg := false
	if s != "" && (s[0] == '+' || s[0] == '-') {
		neg = s[0] == '-'
		s = s[1:]
	}
	base := 10
	if len(s) > 1 && s[0] == '0' && (s[1] == 'x' || s[1] == 'X') {
		base, s = 16, s[2:]
	}
	end := 0
	for end < len(s) && (s[end] >= '0' && s[end] <= '9' || base == 16 && (s[end] >= 'a' && s[end] <= 'f' || s[end] >= 'A' && s[end] <= 'F')) {
		end++
	}
	if end == 0 {
		return 0, false
	}
	v, err := strconv.ParseInt(s[:end], base, 64)
	if err != nil {
		return 0, false
	}
	if neg {
		v = -v
	}
	return int(v), true
}

// updateRel is updateRelStyle.
func (b *c4Build) updateRel(n *c4Node) bool {
	from, ok1 := c4Text(c4ArgAt(n.args, 0))
	to, ok2 := c4Text(c4ArgAt(n.args, 1))
	if !ok1 || !ok2 {
		return false
	}
	r := b.rels[c4Key(from, to)]
	if r == nil {
		return false
	}
	fields := []string{"textColor", "lineColor", "offsetX", "offsetY"}
	for k, f := range fields {
		a, ok := c4ArgAt(n.args, 2+k)
		if !ok {
			continue
		}
		key := f
		if a.named {
			switch {
			case c4RelStyleKeys[a.key]:
			case a.key == "label":
				r.label = a.val
				r.set("label", n.core)
				continue
			case a.key == "descr" || a.key == "techn" || a.key == "sprite" || a.key == "tags" || a.key == "link":
				r.props[a.key] = a.val
				r.set(c4PartOf(a.key), n.core)
				continue
			default:
				continue
			}
			key = a.key
		}
		v := a.val
		if key == "offsetX" || key == "offsetY" {
			if i, ok := c4ParseInt(v); ok {
				v = strconv.Itoa(i)
			} else {
				v = "NaN"
			}
		}
		r.style[key] = v
	}
	r.styleCores = append(r.styleCores, n.core)
	return true
}

// layout is updateLayoutConfig: a value of one or more is taken, any other is not.
func (b *c4Build) layout(n *c4Node) bool {
	changed := false
	for k := 0; k < 2; k++ {
		a, ok := c4ArgAt(n.args, k)
		if !ok {
			continue
		}
		if v, ok := c4ParseInt(a.val); ok && v >= 1 {
			if k == 0 {
				b.shapesPerRow, b.hasPerRow[0] = v, true
			} else {
				b.bndPerRow, b.hasPerRow[1] = v, true
			}
			changed = true
		}
	}
	if changed {
		b.layoutCores = append(b.layoutCores, n.core)
	}
	return changed
}

// finish builds the model.
func (b *c4Build) finish() {
	d := b.d
	g := d.Graph
	p := b.p

	// A relation to a name that is neither an element nor a boundary is raw.
	for _, r := range b.relOrder {
		if (b.shapes[r.from] == nil && b.bounds[r.from] == nil) || (b.shapes[r.to] == nil && b.bounds[r.to] == nil) {
			for _, c := range r.decl {
				p.cores[c].kind = kindRaw
			}
			r.decl = nil
			delete(b.rels, c4Key(r.from, r.to))
			for _, c := range r.styleCores {
				p.cores[c].kind = kindRaw
			}
		}
	}
	var rels []*c4Rel
	for _, r := range b.relOrder {
		if len(r.decl) > 0 {
			r.idx = len(rels)
			rels = append(rels, r)
		}
	}

	refs := map[int][]diagram.Ref{}
	ref := func(core int, elem, part string) {
		if core >= 0 {
			refs[core] = append(refs[core], diagram.Ref{Elem: elem, Part: part})
		}
	}
	ref(b.header, "doc", "sub")
	ref(b.titleCore, "doc", "title")
	ref(b.accTitleCore, "doc", "accTitle")
	ref(b.accDescrCore, "doc", "accDescr")
	for _, c := range b.layoutCores {
		ref(c, "doc", "layout")
	}
	d.Title, d.AccTitle, d.AccDescr = b.title, b.accTitle, b.accDescr
	if b.hasPerRow[0] {
		d.Extras = d.Extras.Set(diagram.C4Namespace, diagram.C4ShapesPerRowKey, strconv.Itoa(b.shapesPerRow))
	}
	if b.hasPerRow[1] {
		d.Extras = d.Extras.Set(diagram.C4Namespace, diagram.C4BoundariesPerRowKey, strconv.Itoa(b.bndPerRow))
	}

	// own attaches an element's parts to the statements that set them; a part
	// no statement set goes to the last statement that declared the element,
	// so an edit of it has a statement to land in.
	own := func(elem string, o *c4Owner, parts ...string) {
		for _, c := range o.decl {
			ref(c, elem, "decl")
		}
		last := o.decl[len(o.decl)-1]
		for _, part := range parts {
			c, ok := o.part[part]
			if !ok {
				c = last
			}
			ref(c, elem, part)
		}
	}

	parentOf := func(s string) string {
		if s == "global" {
			return ""
		}
		return s
	}

	for _, el := range b.boundOrder {
		id := "group:" + el.alias
		if len(el.decl) == 0 {
			continue
		}
		own(id, &el.c4Owner, "label", "type", "descr", "tags", "link", "sprite")
		for _, c := range el.closers {
			ref(c, id, "end")
		}
		for _, c := range el.styleCores {
			ref(c, id, "style")
			ref(c, id, "decl")
		}
		gr := &diagram.Group{ID: el.alias, Parent: parentOf(el.parent), Label: diagram.Text{Raw: el.label}, Role: diagram.GroupC4Boundary}
		set := func(key, v string) {
			if v != "" {
				gr.Extras = gr.Extras.Set(diagram.C4Namespace, key, v)
			}
		}
		set(diagram.C4TypeKey, el.props["type"])
		set(diagram.C4DescrKey, el.props["descr"])
		set(diagram.C4TechnKey, el.props["techn"])
		set(diagram.C4SpriteKey, el.props["sprite"])
		set(diagram.C4TagsKey, el.props["tags"])
		set(diagram.C4LinkKey, el.props["link"])
		set(diagram.C4NodeKey, el.typ)
		set(diagram.C4ShadowingKey, el.style["shadowing"])
		set(diagram.C4ShapeKey, el.style["shape"])
		set(diagram.C4LegendTextKey, el.style["legendText"])
		set(diagram.C4LegendSpriteKey, el.style["legendSprite"])
		set(diagram.C4StyleSpriteKey, el.style["sprite"])
		set(diagram.C4StyleTechnKey, el.style["techn"])
		gr.Style = c4StyleOf(el.style["bgColor"], el.style["borderColor"], el.style["fontColor"])
		g.Groups = append(g.Groups, gr)
	}
	for _, el := range b.shapeOrder {
		if len(el.decl) == 0 {
			continue
		}
		id := "node:" + el.alias
		own(id, &el.c4Owner, "label", "tech", "descr", "sprite", "tags", "link")
		for _, c := range el.styleCores {
			ref(c, id, "style")
			ref(c, id, "decl")
		}
		n := &diagram.Node{ID: el.alias, Label: diagram.Text{Raw: el.label}, Group: parentOf(el.parent), Shape: c4ShapeOf(el.typ)}
		n.C4 = &diagram.C4Data{Type: el.typ, Technology: diagram.Text{Raw: el.props["techn"]}, Description: diagram.Text{Raw: el.props["descr"]},
			Sprite: el.props["sprite"], Tags: el.props["tags"], Shadowing: el.style["shadowing"], Shape: el.style["shape"],
			LegendText: el.style["legendText"], LegendSprite: el.style["legendSprite"], StyleSprite: el.style["sprite"], StyleTechn: el.style["techn"]}
		if l := el.props["link"]; l != "" {
			n.Link = &diagram.NodeLink{Href: l}
		}
		n.Style = c4StyleOf(el.style["bgColor"], el.style["borderColor"], el.style["fontColor"])
		g.Nodes = append(g.Nodes, n)
	}
	for _, r := range rels {
		id := "edge:e" + strconv.Itoa(r.idx)
		own(id, &r.c4Owner, "label", "tech", "descr", "sprite", "tags", "link")
		for _, c := range r.styleCores {
			ref(c, id, "style")
			ref(c, id, "decl")
		}
		e := &diagram.Edge{Key: "e" + strconv.Itoa(r.idx), From: r.from, To: r.to, MinLen: 1, Label: diagram.Text{Raw: r.label}}
		e.FromMarker, e.ToMarker = c4Markers(r.typ)
		set := func(key, v string) {
			if v != "" {
				e.Extras = e.Extras.Set(diagram.C4Namespace, key, v)
			}
		}
		set(diagram.C4TypeKey, r.typ)
		set(diagram.C4TechnKey, r.props["techn"])
		set(diagram.C4DescrKey, r.props["descr"])
		set(diagram.C4SpriteKey, r.props["sprite"])
		set(diagram.C4TagsKey, r.props["tags"])
		set(diagram.C4LinkKey, r.props["link"])
		set(diagram.C4IndexKey, r.index)
		set(diagram.C4OffsetXKey, r.style["offsetX"])
		set(diagram.C4OffsetYKey, r.style["offsetY"])
		e.Style = c4StyleOf("", r.style["lineColor"], r.style["textColor"])
		g.Edges = append(g.Edges, e)
	}
	for i := range p.cores {
		if rs := refs[i]; len(rs) > 0 && p.cores[i].kind != kindRaw {
			p.cores[i].refs = rs
		}
	}
}

// c4ShapeOf is the outline a type is drawn with.
func c4ShapeOf(typ string) diagram.Shape {
	switch {
	case diagram.C4Level(typ) == "person":
		return diagram.ShapeC4Person
	case diagram.C4Queue(typ):
		return diagram.ShapeQueue
	case diagram.C4Database(typ):
		return diagram.ShapeCylinder
	}
	return diagram.ShapeRect
}

// c4Markers are the ends a relation kind has: `Rel` and its directions point at
// the target, `BiRel` at both, `Rel_Back` at the source.
func c4Markers(typ string) (from, to diagram.Marker) {
	switch typ {
	case "birel":
		return diagram.MarkerArrow, diagram.MarkerArrow
	case "rel_b":
		return diagram.MarkerArrow, diagram.MarkerNone
	}
	return diagram.MarkerNone, diagram.MarkerArrow
}

// c4StyleOf is the style a background, border and text colour make, in that
// order of properties; a colour that is not written is left out. Each value is
// kept as written (it may hold a `;` or `,` the style list would split at) and
// parsed for its colour with those taken out.
func c4StyleOf(fill, stroke, color string) diagram.Style {
	var s diagram.Style
	for _, kv := range [][2]string{{"fill", fill}, {"stroke", stroke}, {"color", color}} {
		if kv[1] == "" {
			continue
		}
		one := diagram.ParseStyle(kv[0] + ":" + strings.NewReplacer(";", " ", ",", " ").Replace(kv[1]))
		one.Decls = []diagram.Decl{{Prop: kv[0], Value: kv[1]}}
		s = one.Over(s)
	}
	return s
}

// c4StyleParts reads a style's background, border and font colours back.
func c4StyleParts(s diagram.Style) (bg, border, font string) {
	for _, d := range s.Decls {
		switch d.Prop {
		case "fill":
			bg = d.Value
		case "stroke":
			border = d.Value
		case "color":
			font = d.Value
		}
	}
	return
}

func c4Extra(e diagram.Extras, key string) string {
	v, _ := e.Get(diagram.C4Namespace, key)
	return v
}
