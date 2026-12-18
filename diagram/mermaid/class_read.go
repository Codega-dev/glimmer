package mermaid

import (
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

func init() { registerReader(diagram.KindClass, readClass) }

// readClass reads a `classDiagram` or `classDiagram-v2` document per
// classDiagram.jison, classDb.ts and classTypes.ts at Mermaid 12.4.1. Both
// headers draw with the same code in that release, so they read the same.
//
// The model follows what the renderer is given (classDb.getData), not the
// statements:
//
//   - a class is a Node named by its name without `~T~` (the generic is
//     ClassData.Generic), its label the name unless `class A["label"]` gave
//     another, its namespace Node.Group;
//   - a member is a ClassData.Members entry that keeps its text and the parts
//     read from it; a `<<x>>` member, and every other spelling of an
//     annotation, is ClassData.Annotations;
//   - a namespace, written `namespace A.B {` or nested, is a Group with
//     GroupNamespace; `A` is made too when only `A.B` is declared, with the
//     extra "implicit";
//   - a relation is an Edge in the order Mermaid lists them; a lollipop end
//     is a ShapeInterface node named as Mermaid names it (`interface0`);
//   - a note is a ShapeNote node (`note0`, ...), with the extra "note-of"
//     naming its class, and a dotted edge when that class exists.
//
// Mermaid's database has habits the reader keeps: a class is made by its
// first mention and keeps that mention's generic; `class A:::c`, `cssClass`,
// `style`, `click` and `link` do nothing for a class that does not exist yet;
// a name that starts with a digit takes no `cssClass`, `:::` or link; a
// classDef is looked up by the view whatever its place, where Mermaid applies
// it only to classes that already carry its name.
//
// Statements the grammar accepts and the database does nothing with are raw:
// a bare class name, a stray member line, and the ones above that find no
// class. A statement Mermaid rejects, which includes an annotation on a class
// that is not there yet, is raw too.
func readClass(f *frame, d *diagram.Doc) []core {
	d.Graph = &diagram.GraphData{}
	p := &clParser{f: f, src: f.src, text: f.text}
	sc := newScanner(string(f.text.b), classRules)
	sc.eofErr = classEOFErr
	p.toks = sc.tokens()
	if p.toks[0].kind != ckClassDiagram {
		// Mermaid rejects a text that does not start with the keyword.
		if body := f.bodyCore(); body != nil {
			return []core{*body}
		}
		return nil
	}
	hdr := p.next()
	p.cores = append(p.cores, core{start: p.tokStart(hdr), end: p.stmtEnd(hdr), kind: "header"})
	if k := p.peek().kind; k != ckNL && k != tkEOF {
		// The grammar wants a line break after the keyword: what follows it
		// on the line is an error.
		p.cores[0].end = p.tokEnd(hdr)
		p.recoverRaw(p.i)
	}
	root := p.document()

	b := &clBuild{p: p, d: d, refs: map[int][]diagram.Ref{}, group: map[int]string{},
		classes: map[string]*clClass{}, namespaces: map[string]*clNS{}, styleClasses: map[string]*clDef{}}
	b.walk(root, "")
	b.finish()
	for i := range p.cores {
		if p.cores[i].kind == kindRaw {
			continue
		}
		p.cores[i].refs = b.resolveRefs(b.refs[i])
		p.cores[i].group = b.groupOf(i)
	}
	return p.cores
}

// clClass is a class as classDb's `classes` map holds it.
type clClass struct {
	id, generic, label string
	css                []string
	anns               []string
	members            []diagram.ClassMember
	styles             []string
	hasLink            bool
	link, target       string
	hasTarget          bool
	callback           string
	hasCallback        bool
	tooltip            string
	hasTooltip         bool
	parent             string
	// the statements that win the last-wins facets
	labelCore, genericCore, linkCore, cbCore, tipCore int
	// declCore is the last `class X` statement, which says the label when no
	// statement does.
	declCore int
}

type clNS struct {
	id, label, parent string
	explicit          bool
}

type clDef struct {
	styles []string
}

type clNote struct {
	id, class, text, parent string
	core                    int
}

type clIface struct{ id, label string }

type clRel struct {
	id1, id2       string
	type1, type2   int
	dotted         bool
	title1, title2 string
	label          string
	core           int
	iface1, iface2 bool
}

type clBuild struct {
	p    *clParser
	d    *diagram.Doc
	refs map[int][]diagram.Ref
	// group is the scope (a qualified namespace id, or a class body's pseudo
	// group) of each core.
	group map[int]string

	classes    map[string]*clClass
	classOrder []string
	namespaces map[string]*clNS
	nsOrder    []string
	nsStack    []string
	notes      []*clNote
	ifaces     []*clIface
	rels       []*clRel

	styleClasses map[string]*clDef
	defOrder     []string

	memberKey int

	dirCore, accTitleCore, accDescrCore int
	direction                           string
	accTitle, accDescr                  string
	// layout ids of namespaces, once the walk is done
	layoutID map[string]string
}

func (b *clBuild) ref(core int, elem, part string) {
	if core < 0 {
		return
	}
	b.refs[core] = append(b.refs[core], diagram.Ref{Elem: elem, Part: part})
}

// markRaw makes a statement raw: the ones the grammar takes and the database
// does nothing with, and the ones that raise an error there.
func (b *clBuild) markRaw(n *cNode) {
	cores := []int{n.core}
	if n.closer >= 0 {
		cores = append(cores, n.closer)
	}
	for _, m := range n.body {
		cores = append(cores, m.core)
	}
	for _, c := range cores {
		b.p.cores[c].kind = kindRaw
		b.refs[c] = nil
	}
}

func (b *clBuild) setGroup(n *cNode, scope string) {
	b.group[n.core] = scope
	if n.closer >= 0 {
		b.group[n.closer] = scope
	}
	for _, m := range n.body {
		b.group[m.core] = scope
	}
}

// clBodyGroup is the pseudo group of a class's body: its member lines and its
// `}` belong to it, so a member added to the class goes before that `}`.
func clBodyGroup(id string) string { return "class\x1f" + id }

// clSplitName is classDb.splitClassNameAndType.
func clSplitName(id string) (name, generic string) {
	if i := strings.IndexByte(id, '~'); i > 0 {
		parts := strings.Split(id, "~")
		name = parts[0]
		if len(parts) > 1 {
			generic = parts[1]
		}
		return name, generic
	}
	return id, ""
}

// addClass is classDb.addClass; the class's first mention makes it.
func (b *clBuild) addClass(id string, core int) *clClass {
	name, generic := clSplitName(id)
	b.ref(core, "node:"+name, "decl")
	if c := b.classes[name]; c != nil {
		return c
	}
	c := &clClass{id: name, generic: generic, label: name, labelCore: -1, declCore: -1, genericCore: core, linkCore: -1, cbCore: -1, tipCore: -1}
	b.classes[name] = c
	b.classOrder = append(b.classOrder, name)
	b.ref(core, "node:"+name, "generic")
	return c
}

func (b *clBuild) walk(doc []*cNode, scope string) (classNames []string, noteIDs []string) {
	for _, n := range doc {
		b.setGroup(n, scope)
		switch n.kind {
		case "class":
			b.classStmt(n)
			classNames = append(classNames, n.cname)
		case "note":
			noteIDs = append(noteIDs, b.noteStmt(n))
		case "namespace":
			b.namespaceStmt(n, scope)
		case "member":
			b.memberStmt(n)
		case "relation":
			b.relationStmt(n)
		case "annotation":
			b.annotationStmt(n)
		case "click":
			b.clickStmt(n)
		case "style":
			b.styleStmt(n)
		case "cssClass":
			b.cssClassStmt(n)
		case "classDef":
			b.classDefStmt(n)
		case "dir":
			b.dirCore, b.direction = n.core, n.value
		case "accTitle":
			b.accTitleCore, b.accTitle = n.core, n.value
		case "accDescr":
			b.accDescrCore, b.accDescr = n.core, n.value
		case "bare", "ignored":
			// valid, and nothing to the database; already raw
		}
	}
	return
}

// clMemberOf is classDb.addMember for text already trimmed: an annotation, a
// method (a `)` after the first character), or an attribute. ok is false for
// a method with no `(...)`, an error in classTypes.ts.
func clMemberOf(text string) (m diagram.ClassMember, annotation string, isAnnotation, ok bool) {
	switch {
	case strings.HasPrefix(text, "<<") && strings.HasSuffix(text, ">>") && len(text) >= 4:
		return m, text[2 : len(text)-2], true, true
	case strings.Index(text, ")") > 0:
		m, ok = diagram.ParseClassMember(text, true)
		return m, "", false, ok
	case text != "":
		m, ok = diagram.ParseClassMember(text, false)
		return m, "", false, ok
	}
	return m, "", false, true
}

func (b *clBuild) addAnnotation(c *clClass, text string, core int) {
	k := 0
	for _, a := range c.anns {
		if a == text {
			k++
		}
	}
	c.anns = append(c.anns, text)
	b.ref(core, "node:"+c.id, "ann:"+text+"#"+strconv.Itoa(k))
}

// addMember is classDb.addMember after the class exists.
func (b *clBuild) addMember(c *clClass, text string, core int) {
	b.addMemberText(c, text, core, true)
}

func (b *clBuild) addMemberText(c *clClass, text string, core int, annotationOK bool) {
	m, ann, isAnn, _ := clMemberOf(text)
	if isAnn && !annotationOK {
		m, _ = diagram.ParseClassMember(text, strings.Index(text, ")") > 0)
		isAnn = false
	}
	switch {
	case isAnn:
		b.addAnnotation(c, ann, core)
	case m.Text != "":
		m.Key = "m" + strconv.Itoa(b.memberKey)
		b.memberKey++
		c.members = append(c.members, m)
		b.ref(core, "node:"+c.id, "member:"+m.Key)
	}
}

// clMembersOK reports whether every member text parses.
func clMembersOK(texts []string) bool {
	for _, t := range texts {
		if _, _, _, ok := clMemberOf(t); !ok {
			return false
		}
	}
	return true
}

func (b *clBuild) setCssClass(ids, name string, core int) (effective bool) {
	for _, id := range strings.Split(ids, ",") {
		if id != "" && id[0] >= '0' && id[0] <= '9' {
			continue
		}
		cn, _ := clSplitName(id)
		if c := b.classes[cn]; c != nil {
			c.css = append(c.css, name)
			b.ref(core, "node:"+cn, "classes")
			effective = true
		}
	}
	return effective
}

func (b *clBuild) classStmt(n *cNode) {
	texts := make([]string, len(n.body))
	for i, m := range n.body {
		texts[i] = strings.TrimSpace(decodeEntities(m.text))
	}
	if !clMembersOK(texts) {
		b.markRaw(n)
		return
	}
	c := b.addClass(n.cname, n.core)
	c.declCore = n.core
	if n.hasLabel {
		c.label, c.labelCore = decodeEntities(n.label), n.core
	}
	if n.hasSep {
		b.setCssClass(n.cname, decodeEntities(n.sep), n.core)
	}
	if n.hasAnnot {
		b.addAnnotation(c, decodeEntities(n.annot), n.core)
	}
	for i, m := range n.body {
		b.group[m.core] = clBodyGroup(c.id)
		b.addMember(c, texts[i], m.core)
	}
	if n.hasBlock {
		b.group[n.closer] = clBodyGroup(c.id)
		b.ref(n.core, "group:"+clBodyGroup(c.id), "decl")
		// The `}` goes when the class does.
		b.ref(n.closer, "node:"+c.id, "decl")
	}
}

func (b *clBuild) memberStmt(n *cNode) {
	text := decodeEntities(n.text)
	if !clMembersOK([]string{text}) {
		b.markRaw(n)
		return
	}
	c := b.addClass(n.cname, n.core)
	// A member written `Class : text` goes through clCleanupLabel's sanitiser
	// first, which leaves no `<<` at its start: `Class : <<x>>` is an
	// attribute, not an annotation.
	b.addMemberText(c, text, n.core, false)
}

func (b *clBuild) annotationStmt(n *cNode) {
	name, _ := clSplitName(n.cname)
	c := b.classes[name]
	if c == nil {
		// Mermaid reads the missing class's annotations and fails.
		b.markRaw(n)
		return
	}
	b.addAnnotation(c, decodeEntities(n.annot), n.core)
}

func (b *clBuild) noteStmt(n *cNode) string {
	id := "note" + strconv.Itoa(len(b.notes))
	nt := &clNote{id: id, text: decodeEntities(n.text), core: n.core}
	if n.hasFor {
		nt.class = n.cname
	}
	b.notes = append(b.notes, nt)
	b.ref(n.core, "node:"+id, "decl")
	b.ref(n.core, "node:"+id, "label")
	return id
}

func (b *clBuild) relationStmt(n *cNode) {
	r := &clRel{id1: n.id1, id2: n.id2, type1: n.type1, type2: n.type2, dotted: n.dotted,
		title1: strings.TrimSpace(decodeEntities(n.title1)), title2: strings.TrimSpace(decodeEntities(n.title2)),
		label: decodeEntities(n.label2), core: n.core}
	switch {
	case n.type1 == clRelLollipop && n.type2 == clRelNone:
		b.addClass(n.id2, n.core)
		b.ifaces = append(b.ifaces, &clIface{id: "interface" + strconv.Itoa(len(b.ifaces)), label: decodeEntities(n.id1)})
		r.iface1 = true
		r.id1 = b.ifaces[len(b.ifaces)-1].id
	case n.type2 == clRelLollipop && n.type1 == clRelNone:
		b.addClass(n.id1, n.core)
		b.ifaces = append(b.ifaces, &clIface{id: "interface" + strconv.Itoa(len(b.ifaces)), label: decodeEntities(n.id2)})
		r.iface2 = true
		r.id2 = b.ifaces[len(b.ifaces)-1].id
	default:
		b.addClass(n.id1, n.core)
		b.addClass(n.id2, n.core)
	}
	for _, id := range []string{r.id1, r.id2} {
		if strings.HasPrefix(id, "interface") && (r.iface1 && id == r.id1 || r.iface2 && id == r.id2) {
			b.ref(n.core, "node:"+id, "decl")
			b.ref(n.core, "node:"+id, "label")
		}
	}
	r.id1, _ = clSplitName(r.id1)
	r.id2, _ = clSplitName(r.id2)
	b.rels = append(b.rels, r)
	k := "edge:e" + strconv.Itoa(len(b.rels)-1)
	b.ref(n.core, k, "decl")
	b.ref(n.core, k, "label")
}

func (b *clBuild) clickStmt(n *cNode) {
	effective := false
	for _, id := range strings.Split(n.cname, ",") {
		cn, _ := clSplitName(id)
		c := b.classes[cn]
		if c == nil {
			continue
		}
		switch n.form {
		case "callback", "call":
			effective = true
			c.hasCallback = true
			c.callback = n.fn
			if n.hasArgs {
				c.callback = n.fn + "(" + n.args + ")"
			}
			c.cbCore = n.core
		default:
			if id != "" && id[0] >= '0' && id[0] <= '9' {
				continue
			}
			effective = true
			c.hasLink, c.link = true, decodeEntities(n.href)
			c.hasTarget, c.target = n.hasTarget, n.target
			c.linkCore = n.core
		}
		if n.hasTooltip {
			c.hasTooltip, c.tooltip, c.tipCore = true, decodeEntities(n.tooltip), n.core
		}
	}
	if !effective {
		b.markRaw(n)
	}
}

func (b *clBuild) styleStmt(n *cNode) {
	c := b.classes[n.ids[0]]
	if c == nil {
		b.markRaw(n)
		return
	}
	for _, s := range n.styles {
		c.styles = append(c.styles, strings.Split(decodeEntities(s), ",")...)
	}
	b.ref(n.core, "node:"+c.id, "style")
}

func (b *clBuild) cssClassStmt(n *cNode) {
	effective := false
	for _, id := range n.ids {
		if b.setCssClass(id, decodeEntities(n.value), n.core) {
			effective = true
		}
	}
	if !effective {
		b.markRaw(n)
	}
}

func (b *clBuild) classDefStmt(n *cNode) {
	for _, id := range n.ids {
		def := b.styleClasses[id]
		if def == nil {
			def = &clDef{}
			b.styleClasses[id] = def
			b.defOrder = append(b.defOrder, id)
		}
		for _, s := range n.styles {
			def.styles = append(def.styles, decodeEntities(s))
		}
		b.ref(n.core, "class:"+id, "style")
	}
}

// addNamespace is classDb.addNamespace: the qualified name, every ancestor of
// it, and the stack the statement's body is read under.
func (b *clBuild) addNamespace(id, label string) string {
	qualified := id
	if len(b.nsStack) > 0 {
		qualified = b.nsStack[len(b.nsStack)-1] + "." + id
	}
	b.nsStack = append(b.nsStack, qualified)
	if ns := b.namespaces[qualified]; ns != nil {
		ns.explicit = true
		if label != "" {
			ns.label = label
		}
		return qualified
	}
	parts := strings.Split(qualified, ".")
	var anc []string
	for i := range parts {
		anc = append(anc, strings.Join(parts[:i+1], "."))
	}
	for i, cur := range anc {
		leaf := i == len(anc)-1
		nl := parts[i]
		if leaf && label != "" {
			nl = label
		}
		parent := ""
		if i > 0 {
			parent = anc[i-1]
		}
		if ns := b.namespaces[cur]; ns == nil {
			b.namespaces[cur] = &clNS{id: cur, label: nl, parent: parent, explicit: leaf}
			b.nsOrder = append(b.nsOrder, cur)
		} else if leaf {
			ns.explicit = true
		}
	}
	return qualified
}

func (b *clBuild) namespaceStmt(n *cNode, scope string) {
	label := ""
	if n.hasLabel {
		label = decodeEntities(n.label)
	}
	q := b.addNamespace(decodeEntities(n.cname), label)
	b.ref(n.core, "ns:"+q, "decl")
	b.ref(n.core, "ns:"+q, "label")
	b.ref(n.closer, "ns:"+q, "end")
	b.group[n.core] = scope
	b.group[n.closer] = q
	classes, notes := b.walk(n.children, q)
	for _, name := range classes {
		cn, _ := clSplitName(name)
		if c := b.classes[cn]; c != nil {
			c.parent = q
		}
	}
	for _, id := range notes {
		for _, nt := range b.notes {
			if nt.id == id {
				nt.parent = q
			}
		}
	}
	b.nsStack = b.nsStack[:len(b.nsStack)-1]
}

// layoutIDs is classDb.getNamespaceLayoutIds: a namespace named like a class,
// note or interface gets `-namespace` after its name, so every id of the model
// is its own.
func (b *clBuild) layoutIDs() map[string]string {
	out := map[string]string{}
	taken := map[string]bool{}
	for id := range b.classes {
		taken[id] = true
	}
	for id := range b.namespaces {
		taken[id] = true
	}
	for _, nt := range b.notes {
		taken[nt.id] = true
	}
	for _, i := range b.ifaces {
		taken[i.id] = true
	}
	for _, q := range b.nsOrder {
		if b.classes[q] == nil && !b.isNote(q) && !b.isIface(q) {
			continue
		}
		id := q + "-namespace"
		for k := 1; taken[id]; k++ {
			id = q + "-namespace-" + strconv.Itoa(k)
		}
		taken[id] = true
		out[q] = id
	}
	return out
}

func (b *clBuild) isNote(id string) bool {
	for _, n := range b.notes {
		if n.id == id {
			return true
		}
	}
	return false
}

func (b *clBuild) isIface(id string) bool {
	for _, i := range b.ifaces {
		if i.id == id {
			return true
		}
	}
	return false
}

// nsID is the model id of a qualified namespace name.
func (b *clBuild) nsID(q string) string {
	if q == "" {
		return ""
	}
	if id, ok := b.layoutID[q]; ok {
		return id
	}
	return q
}

// groupOf is the Stmt.Group of a core.
func (b *clBuild) groupOf(core int) string {
	g := b.group[core]
	if strings.HasPrefix(g, "class\x1f") {
		return g
	}
	return b.nsID(g)
}

// resolveRefs turns the ns: placeholders into the group ids the model has.
func (b *clBuild) resolveRefs(rs []diagram.Ref) []diagram.Ref {
	var out []diagram.Ref
	seen := map[diagram.Ref]bool{}
	for _, r := range rs {
		if q, ok := strings.CutPrefix(r.Elem, "ns:"); ok {
			r.Elem = "group:" + b.nsID(q)
		}
		if !seen[r] {
			seen[r] = true
			out = append(out, r)
		}
	}
	return out
}

// finish builds the model from what the walk found.
func (b *clBuild) finish() {
	d := b.d
	g := d.Graph
	b.layoutID = b.layoutIDs()

	for _, name := range b.defOrder {
		if d.Classes == nil {
			d.Classes = map[string]*diagram.ClassDef{}
		}
		d.Classes[name] = &diagram.ClassDef{Name: name, Style: diagram.ParseStyle(strings.Join(b.styleClasses[name].styles, ","))}
		d.ClassOrder = append(d.ClassOrder, name)
	}
	if b.direction != "" {
		d.Direction = directionOf(b.direction)
		b.ref(b.dirCore, "doc", "direction")
	}
	if b.accTitleCore > 0 || b.accTitle != "" {
		d.AccTitle = b.accTitle
		b.ref(b.accTitleCore, "doc", "accTitle")
	}
	if b.accDescrCore > 0 || b.accDescr != "" {
		d.AccDescr = b.accDescr
		b.ref(b.accDescrCore, "doc", "accDescr")
	}

	for _, q := range b.nsOrder {
		ns := b.namespaces[q]
		gr := &diagram.Group{ID: b.nsID(q), Parent: b.nsID(ns.parent), Label: diagram.Text{Raw: ns.label}, Role: diagram.GroupNamespace}
		if !ns.explicit {
			gr.Extras = gr.Extras.Set("mermaid", "implicit", "1")
		}
		if gr.ID != q {
			gr.Extras = gr.Extras.Set("mermaid", "ns", q)
		}
		g.Groups = append(g.Groups, gr)
	}

	for _, name := range b.classOrder {
		c := b.classes[name]
		n := &diagram.Node{ID: c.id, Label: diagram.Text{Raw: decodeEntities(c.label)}, Group: b.nsID(c.parent), Classes: c.css,
			Class: &diagram.ClassData{Generic: decodeEntities(c.generic), Annotations: c.anns, Members: c.members}}
		if len(c.styles) > 0 {
			n.Style = diagram.ParseStyle(strings.Join(c.styles, ","))
		}
		if c.hasLink || c.hasCallback {
			n.Link = &diagram.NodeLink{Href: c.link, Target: c.target, Callback: c.callback}
		}
		if c.hasTooltip {
			n.Tooltip = c.tooltip
		}
		if c.labelCore >= 0 {
			b.ref(c.labelCore, "node:"+c.id, "label")
		} else {
			b.ref(c.declCore, "node:"+c.id, "label")
		}
		b.ref(c.linkCore, "node:"+c.id, "link")
		b.ref(c.cbCore, "node:"+c.id, "callback")
		// A tooltip with no statement of its own rides on the last link or
		// callback statement.
		tip := c.tipCore
		if tip < 0 {
			tip = max(c.linkCore, c.cbCore)
		}
		b.ref(tip, "node:"+c.id, "tooltip")
		g.Nodes = append(g.Nodes, n)
	}
	for _, nt := range b.notes {
		n := &diagram.Node{ID: nt.id, Shape: diagram.ShapeNote, Label: diagram.Text{Raw: nt.text}, Group: b.nsID(nt.parent)}
		if nt.class != "" {
			n.Extras = n.Extras.Set("mermaid", "note-of", nt.class)
		}
		g.Nodes = append(g.Nodes, n)
	}
	for _, i := range b.ifaces {
		g.Nodes = append(g.Nodes, &diagram.Node{ID: i.id, Shape: diagram.ShapeInterface, Label: diagram.Text{Raw: i.label}})
	}

	for i, r := range b.rels {
		e := &diagram.Edge{Key: "e" + strconv.Itoa(i), From: r.id1, To: r.id2, MinLen: 1,
			Label:     diagram.Text{Raw: r.label},
			FromLabel: diagram.Text{Raw: clNoneText(r.title1)}, ToLabel: diagram.Text{Raw: clNoneText(r.title2)},
			FromMarker: clRelMarker(r.type1), ToMarker: clRelMarker(r.type2)}
		if r.dotted {
			e.Line = diagram.LineDotted
		}
		g.Edges = append(g.Edges, e)
	}
	for i, nt := range b.notes {
		if nt.class == "" || b.classes[nt.class] == nil {
			continue
		}
		e := &diagram.Edge{Key: "n" + strconv.Itoa(i), From: nt.id, To: nt.class, MinLen: 1, Line: diagram.LineDotted}
		e.Extras = e.Extras.Set("mermaid", "note", nt.class)
		g.Edges = append(g.Edges, e)
	}
}

// clNoneText is classDb's reading of a cardinality: the word none is no text.
func clNoneText(s string) string {
	if s == "none" {
		return ""
	}
	return s
}

// clRelMarker is the end decoration of one of classDb's relation types.
func clRelMarker(t int) diagram.Marker {
	switch t {
	case clRelAggregation:
		return diagram.MarkerDiamondOpen
	case clRelExtension:
		return diagram.MarkerTriangleOpen
	case clRelComposition:
		return diagram.MarkerDiamondFilled
	case clRelDependency:
		return diagram.MarkerArrow
	case clRelLollipop:
		return diagram.MarkerLollipop
	}
	return diagram.MarkerNone
}
