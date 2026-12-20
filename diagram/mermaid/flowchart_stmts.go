package mermaid

import (
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

// Token classes of flow.jison's grammar.
func isIDToken(k int) bool {
	switch k {
	case tNum, tNodeString, tDown, tMinus, tDefault, tComma, tColon, tAmp, tBrkt, tMult, tUnicode:
		return true
	}
	return false
}

func isStyleToken(k int) bool {
	switch k {
	case tNum, tNodeString, tColon, tSpace, tBrkt, tStyle:
		return true
	}
	return false
}

func isTextNoTagsToken(k int) bool {
	switch k {
	case tNum, tNodeString, tSpace, tMinus, tAmp, tUnicode, tColon, tMult, tBrkt, tStartLink,
		tStyle, tLinkStyle, tClassDef, tClass, tClick, tGraph, tDir, tSubgraph, tEnd, tDown, tUp:
		return true
	}
	return false
}

func isAlphaNumToken(k int) bool {
	switch k {
	case tNum, tUnicode, tNodeString, tDir, tDown, tMinus, tComma, tColon, tAmp, tBrkt, tMult:
		return true
	}
	return false
}

// run collects consecutive tokens of one class.
func (p *parser) run1(is func(int) bool, what string) string {
	var sb strings.Builder
	n := 0
	for is(p.peek().kind) {
		sb.WriteString(p.next().text)
		n++
	}
	if n == 0 {
		p.fail("expected " + what)
	}
	return decodeEntities(sb.String())
}

func (p *parser) idString() string  { return p.run1(isIDToken, "an id") }
func (p *parser) alphaNum() string  { return p.run1(isAlphaNumToken, "a name") }
func (p *parser) styleText() string { return p.run1(isStyleToken, "a style") }
func (p *parser) plainTokens() string {
	return p.run1(func(k int) bool { return k == tText || k == tTagStart || k == tTagEnd || k == tUnicode }, "text")
}

// quoted reads a STR or MD_STR token, if one is next.
func (p *parser) quoted() (label, bool) {
	switch p.peek().kind {
	case tStr:
		return label{decodeEntities(p.next().text), "string"}, true
	case tMdStr:
		return label{decodeEntities(p.next().text), "markdown"}, true
	}
	return label{}, false
}

// text is the grammar's `text`: one quoted string, or a run of text tokens.
func (p *parser) labelText() label {
	if l, ok := p.quoted(); ok {
		return l
	}
	return label{p.plainTokens(), "text"}
}

// textNoTags is a subgraph's id: like text but over the id-ish tokens, and a
// quoted string there is plain text.
func (p *parser) textNoTags() label {
	if l, ok := p.quoted(); ok {
		if l.typ == "string" {
			l.typ = "text"
		}
		return l
	}
	return label{p.run1(isTextNoTagsToken, "a subgraph name"), "text"}
}

func (p *parser) edgeText() label {
	if l, ok := p.quoted(); ok {
		return l
	}
	return label{p.run1(func(k int) bool { return k == tEdgeText || k == tUnicode }, "link text"), "text"}
}

// dispatch parses the statement that starts at the next token.
func (p *parser) dispatch() (string, bool) {
	switch k := p.peek().kind; k {
	case tStyle:
		return p.styleStmt(), false
	case tLinkStyle:
		return p.linkStyleStmt(), false
	case tClassDef:
		return p.classDefStmt(), false
	case tClass:
		return p.classStmt(), false
	case tClickKw:
		return p.clickStmt(), false
	case tDirTB, tDirBT, tDirRL, tDirLR, tDirTD:
		return p.directionStmt(), true
	case tAccTitle, tAccDescr, tAccDescrMLStart:
		return p.accStmt(), true
	case tGraph, tError, tSubgraph, tEnd, tNoDir, tDir:
		p.fail("unexpected keyword")
	}
	return p.vertexStmt(), false
}

// vertexStmt is vertexStatement: nodes joined by links, `&`-groups, shape data.
func (p *parser) vertexStmt() string {
	kind := "node"
	cur := p.nodeSet()
	p.members = append(p.members, cur...)
	for {
		t, _ := p.peekAfterSpaces()
		if t.kind != tLink && t.kind != tStartLink && t.kind != tLinkID {
			break
		}
		p.skipSpaces()
		li := p.link()
		p.rs.links = append(p.rs.links, li)
		nxt := p.nodeSet()
		starts, ends := cur, nxt
		p.op(func(b *builder) { b.addLink(starts, ends, li) })
		p.members = append(p.members, nxt...)
		cur = nxt
		kind = "edge-chain"
	}
	p.skipSpaces()
	return kind
}

// nodeSet is the grammar's `node` with its shape data: one or more
// `&`-joined vertices.
func (p *parser) nodeSet() []string {
	items := []rvtx{p.styledItem()}
	ids := []string{items[0].id}
	hadData := false
	for {
		t, j := p.peekAfterSpaces()
		switch t.kind {
		case tAmp:
			if j == p.i {
				p.fail("& needs a space before it")
			}
			p.i = j + 1
			if p.peek().kind != tSpace {
				p.fail("& needs a space after it")
			}
			p.skipSpaces()
			it := p.styledItem()
			items, ids = append(items, it), append(ids, it.id)
			hadData = false
		case tShapeData:
			if hadData {
				p.fail("second shape data")
			}
			hadData = true
			p.i = j
			data, doc := p.shapeData()
			last := ids[len(ids)-1]
			items[len(items)-1].data = true
			p.op(func(b *builder) { b.addVertex(vtxArgs{id: last, doc: doc, data: &data}) })
		default:
			p.rs.sets = append(p.rs.sets, items)
			return ids
		}
	}
}

// shapeData reads the SHAPE_DATA tokens of one `@{ ... }` and checks them the
// way flowDb.ts does: a malformed block or an unknown shape is an error.
func (p *parser) shapeData() (string, shapeDoc) {
	var sb strings.Builder
	for p.peek().kind == tShapeData {
		sb.WriteString(p.next().text)
	}
	data := decodeEntities(sb.String())
	doc, err := parseShapeData(data)
	if err != nil {
		p.fail(err.Error())
	}
	if v, ok := doc.get("shape"); ok && v != nil && v != "" && v != false {
		s, isStr := v.(string)
		switch {
		case !isStr:
			p.fail("shape is not a name")
		case s != strings.ToLower(s) || strings.Contains(s, "_"):
			p.fail("shape names are lowercase")
		case !validShapes[s]:
			p.fail("no such shape " + s)
		}
	}
	return data, doc
}

// styledItem is `vertex` or `vertex ::: class`, with what the writer needs to
// know about how it was spelled.
func (p *parser) styledItem() rvtx {
	p.vtxBracket = false
	id := p.vertex()
	it := rvtx{id: id, bracket: p.vtxBracket}
	if p.peek().kind == tStyleSep {
		p.next()
		cls := p.idString()
		it.class = cls
		p.op(func(b *builder) { b.setClass(id, cls) })
	}
	return it
}

// vertex is the grammar's `vertex`: an id and, optionally, a bracketed shape.
func (p *parser) vertex() string {
	id := p.idString()
	add := func(l label, typ string) {
		p.vtxBracket = true
		p.op(func(b *builder) { b.addVertex(vtxArgs{id: id, text: &l, typ: typ}) })
	}
	switch p.peek().kind {
	case tSQS:
		p.next()
		l := p.labelText()
		p.expect(tSQE)
		add(l, "square")
	case tDoubleCircleStart:
		p.next()
		l := p.labelText()
		p.expect(tDoubleCircleEnd)
		add(l, "doublecircle")
	case tPS:
		p.next()
		if p.peek().kind == tPS {
			p.next()
			l := p.labelText()
			p.expect(tPE)
			p.expect(tPE)
			add(l, "circle")
		} else {
			l := p.labelText()
			p.expect(tPE)
			add(l, "round")
		}
	case tEllipseStart:
		p.next()
		l := label{p.run1(func(k int) bool { return k == tText }, "text"), "text"}
		p.expect(tEllipseEnd)
		add(l, "ellipse")
	case tStadiumStart:
		p.next()
		l := p.labelText()
		p.expect(tStadiumEnd)
		add(l, "stadium")
	case tSubroutineStart:
		p.next()
		l := p.labelText()
		p.expect(tSubroutineEnd)
		add(l, "subroutine")
	case tVertexWithProps:
		p.next()
		field := p.expect(tNodeString).text
		p.expect(tColon)
		value := p.expect(tNodeString).text
		p.expect(tPipe)
		l := p.labelText()
		p.expect(tSQE)
		p.vtxBracket = true
		p.op(func(b *builder) {
			b.addVertex(vtxArgs{id: id, text: &l, typ: "rect", props: map[string]string{field: value}})
		})
	case tCylinderStart:
		p.next()
		l := p.labelText()
		p.expect(tCylinderEnd)
		add(l, "cylinder")
	case tDiamondStart:
		p.next()
		if p.peek().kind == tDiamondStart {
			p.next()
			l := p.labelText()
			p.expect(tDiamondStop)
			p.expect(tDiamondStop)
			add(l, "hexagon")
		} else {
			l := p.labelText()
			p.expect(tDiamondStop)
			add(l, "diamond")
		}
	case tTagEnd:
		p.next()
		l := p.labelText()
		p.expect(tSQE)
		add(l, "odd")
	case tTrapStart:
		p.next()
		l := p.labelText()
		switch p.next().kind {
		case tTrapEnd:
			add(l, "trapezoid")
		case tInvTrapEnd:
			add(l, "lean_right")
		default:
			p.fail("unclosed trapezoid")
		}
	case tInvTrapStart:
		p.next()
		l := p.labelText()
		switch p.next().kind {
		case tInvTrapEnd:
			add(l, "inv_trapezoid")
		case tTrapEnd:
			add(l, "lean_left")
		default:
			p.fail("unclosed trapezoid")
		}
	default:
		p.op(func(b *builder) { b.addVertex(vtxArgs{id: id}) })
	}
	return id
}

// link reads one link, with its id and text.
func (p *parser) link() linkInfo {
	var li linkInfo
	if p.peek().kind == tLinkID {
		li.id = p.next().text
	}
	switch p.peek().kind {
	case tStartLink:
		st := p.next()
		l := p.edgeText()
		lk := p.expect(tLink)
		var ok bool
		if li.typ, li.stroke, li.length, ok = destructLink(lk.text, st.text); !ok {
			p.fail("link ends do not match")
		}
		li.text = &l
	case tLink:
		lk := p.next()
		li.typ, li.stroke, li.length, _ = destructLink(lk.text, "")
		if p.peek().kind == tPipe {
			p.next()
			l := p.labelText()
			p.expect(tPipe)
			li.text = &l
			if p.peek().kind == tSpace {
				p.next()
			}
		}
	default:
		p.fail("expected a link")
	}
	return li
}

func (p *parser) styleStmt() string {
	p.expect(tStyle)
	p.expect(tSpace)
	id := p.idString()
	p.expect(tSpace)
	styles := p.stylesOpt()
	p.rs.ids, p.rs.styles = []string{id}, styles
	p.op(func(b *builder) { b.addVertex(vtxArgs{id: id, styles: styles}) })
	return "style"
}

func (p *parser) stylesOpt() []string {
	out := []string{p.styleText()}
	for p.peek().kind == tComma {
		p.next()
		out = append(out, p.styleText())
	}
	return out
}

func (p *parser) classDefStmt() string {
	p.expect(tClassDef)
	p.expect(tSpace)
	ids := p.idString()
	p.expect(tSpace)
	styles := p.stylesOpt()
	p.rs.ids, p.rs.styles = strings.Split(ids, ","), styles
	p.op(func(b *builder) { b.addClass(ids, styles) })
	return "classDef"
}

func (p *parser) classStmt() string {
	p.expect(tClass)
	p.expect(tSpace)
	ids := p.idString()
	p.expect(tSpace)
	cls := p.idString()
	p.rs.ids, p.rs.cls = strings.Split(ids, ","), cls
	p.op(func(b *builder) { b.setClass(ids, cls) })
	return "class"
}

func (p *parser) linkStyleStmt() string {
	p.expect(tLinkStyle)
	p.expect(tSpace)
	var pos []string
	if p.peek().kind == tDefault {
		p.next()
		pos = []string{"default"}
	} else {
		pos = []string{p.expect(tNum).text}
		for p.peek().kind == tComma {
			p.next()
			pos = append(pos, p.expect(tNum).text)
		}
		// Mermaid throws for an index past the last edge.
		for _, s := range pos {
			if i, _ := strconv.Atoi(s); !p.loose && i >= len(p.b.edges) {
				p.fail("linkStyle index out of range")
			}
		}
	}
	p.expect(tSpace)
	var interp string
	var styles []string
	hasInterp := false
	if p.peek().kind == tInterpolate {
		p.next()
		p.expect(tSpace)
		interp, hasInterp = p.alphaNum(), true
		if p.peek().kind == tSpace {
			p.next()
			styles = p.stylesOpt()
		}
	} else {
		styles = p.stylesOpt()
	}
	p.rs.pos, p.rs.interp, p.rs.hasInterp, p.rs.styles = pos, interp, hasInterp, styles
	p.op(func(b *builder) {
		if hasInterp {
			b.updateLinkInterpolate(pos, interp)
		}
		if styles != nil {
			b.updateLink(pos, styles)
		}
	})
	return "linkStyle"
}

func (p *parser) clickStmt() string {
	p.expect(tClickKw)
	ids := p.expect(tClick).text
	p.rs.ids = strings.Split(ids, ",")
	var tip *string
	tooltip := func() {
		if p.peek().kind == tSpace && p.toks[p.i+1].kind == tStr {
			p.next()
			s := decodeEntities(p.next().text)
			tip = &s
		}
	}
	var apply func(b *builder)
	switch p.peek().kind {
	case tCallbackName:
		name := strings.TrimSpace(p.next().text)
		args, hasArgs := "", false
		if p.peek().kind == tCallbackArgs {
			args, hasArgs = p.next().text, true
		}
		tooltip()
		apply = func(b *builder) { b.setClickEvent(ids, name, args, hasArgs) }
	case tHref, tStr:
		if p.peek().kind == tHref {
			p.next()
		}
		href := decodeEntities(p.expect(tStr).text)
		target := ""
		tooltip()
		if p.peek().kind == tSpace && p.toks[p.i+1].kind == tLinkTarget {
			p.next()
			target = p.next().text
		}
		apply = func(b *builder) { b.setLink(ids, href, target) }
	default:
		name := p.alphaNum()
		tooltip()
		apply = func(b *builder) { b.setClickEvent(ids, name, "", false) }
	}
	p.op(func(b *builder) {
		apply(b)
		if tip != nil {
			b.setTooltip(ids, *tip)
		}
	})
	return "click"
}

func (p *parser) directionStmt() string {
	t := p.next()
	word := map[int]string{tDirTB: "TB", tDirBT: "BT", tDirRL: "RL", tDirLR: "LR", tDirTD: "TD"}[t.kind]
	p.dirSet, p.dirValue = true, word
	p.op(func(b *builder) { b.ref("cur-group", "direction") })
	return "direction"
}

func (p *parser) accStmt() string {
	switch t := p.next(); t.kind {
	case tAccTitle:
		v := strings.TrimSpace(decodeEntities(p.expect(tAccTitleValue).text))
		p.op(func(b *builder) { b.accTitle = v; b.ref("doc", "accTitle") })
		return "accTitle"
	case tAccDescr:
		v := strings.TrimSpace(decodeEntities(p.expect(tAccDescrValue).text))
		p.op(func(b *builder) { b.accDescr = v; b.ref("doc", "accDescr") })
		return "accDescr"
	default:
		v := strings.TrimSpace(decodeEntities(p.expect(tAccDescrML).text))
		p.expect(tAccDescrMLEnd)
		p.op(func(b *builder) { b.accDescr = v; b.ref("doc", "accDescr") })
		return "accDescr"
	}
}

// subgraphStmt reads `subgraph ... end` as the header statement, the body's
// statements, and the end statement. The subgraph registers when it closes.
func (p *parser) subgraphStmt() {
	start := p.i
	var fr sgFrame
	var hdrEnd int
	ok := p.try(func() {
		p.expect(tSubgraph)
		// 12.4.1 reads `_id.text` of an anonymous subgraph and throws.
		p.expect(tSpace)
		fr.id = p.textNoTags()
		if p.peek().kind == tSQS {
			p.next()
			fr.title = p.labelText()
			p.expect(tSQE)
		} else {
			fr.title, fr.same = fr.id, true
		}
		switch s := p.peek(); s.kind {
		case tNewline:
			p.next()
			hdrEnd = p.firstLineEnd(s)
		case tSemi:
			p.next()
			hdrEnd = p.tokEnd(s)
		case tEOF:
			hdrEnd = p.tokEnd(p.toks[p.i-1])
		default:
			p.fail("subgraph header must end the line")
		}
	})
	if !ok {
		p.recoverRaw(start)
		return
	}
	p.seq++
	fr.seq = p.seq
	fr.headerCore = p.addCore(core{start: p.tokStart(p.toks[start]), end: hdrEnd, kind: "subgraph"})
	p.stack = append(p.stack, &fr)
	p.document(true)
	p.stack = p.stack[:len(p.stack)-1]

	if p.peek().kind != tEnd {
		// Mermaid rejects a subgraph with no `end`. Its header is the
		// statement that cannot be read; what the body declared stands, as
		// if the header were not there.
		p.cores[fr.headerCore].kind = kindRaw
		if n := len(p.stack); n > 0 {
			parent := p.stack[n-1]
			parent.members = append(parent.members, fr.members...)
			parent.body = append(parent.body, fr.body...)
		}
		return
	}
	t := p.next()
	endCore := len(p.cores)
	p.cores = append(p.cores, core{start: p.tokStart(t), end: p.firstLineEnd(t), kind: "subgraph-end"})
	p.b.refs = nil
	id := p.b.addSubGraph(subArgs{id: fr.id, title: fr.title, sameTxt: fr.same, members: fr.members, dir: fr.dir, seq: fr.seq})
	g := "group:" + id
	p.cores[fr.headerCore].refs = []diagram.Ref{{Elem: g, Part: "decl"}, {Elem: g, Part: "label"}}
	p.cores[endCore].refs = []diagram.Ref{{Elem: g, Part: "end"}}
	p.cores[endCore].group = id
	for _, idx := range fr.body {
		p.cores[idx].group = id
		for k, r := range p.cores[idx].refs {
			if r.Elem == "cur-group" {
				p.cores[idx].refs[k].Elem = g
			}
		}
	}
	if n := len(p.stack); n > 0 {
		p.stack[n-1].members = append(p.stack[n-1].members, id)
	}
}
