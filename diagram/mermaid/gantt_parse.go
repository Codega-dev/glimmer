package mermaid

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// The gantt parser is gantt.jison's grammar as recursive descent over the
// scanner's tokens. It builds one node per statement (what the database walks
// to build the model, gantt_read.go) and one core per statement, in source
// order. The grammar has no statement separator: a statement ends where its
// last token does, and what follows it on its line (a comment, white space)
// goes with it.
//
// The writer runs the same parser on the text of one statement to find the
// spans of its parts, so every span here is an offset in the text the parser
// was given (the source of a document, or of one statement).

// gSpan is a stretch of the source. The zero value means the part is not there.
type gSpan struct{ a, b int }

func (s gSpan) ok() bool { return s.b > s.a }

// gField is one comma-separated field of a task's data.
type gField struct {
	// text is the field trimmed, with entity codes decoded.
	text string
	// sp is the trimmed text; for an empty field a zero-width span where the
	// text would be. raw is everything between the commas.
	sp, raw gSpan
}

// gNode is one statement of the grammar's `document`.
type gNode struct {
	// kind is "header", "dateFormat", "inclusiveEndDates",
	// "axisFormat", "tickInterval", "includes", "excludes", "todayMarker",
	// "weekday", "weekend", "title", "accTitle", "accDescr", "section", "task",
	// "click" or "ignored" (valid, but Mermaid's database does nothing with it).
	kind string
	core int

	// kwSp is the keyword and valSp the value after it: for the statements
	// that hold a text (dateFormat, title, section, accTitle, ...). val is the
	// database's value: the text after the keyword and its one separator.
	kwSp, valSp gSpan
	val         string

	// task: the name, the data after the colon, its tags and its other fields.
	name   string
	nameSp gSpan
	dataSp gSpan
	tags   []gTag
	rest   []gField

	// click: the ids, the address, the callback and its arguments.
	ids     string
	idsSp   gSpan
	hasHref bool
	href    string
	hrefSp  gSpan
	hasCall bool
	call    string
	callSp  gSpan
	args    string
	argsSp  gSpan
	// openForm says the arguments are in `(` and `)` tokens of their own,
	// argsSp their span (zero width when there are none).
	openForm  bool
	parenOpen int // offset of the `(` after the callback name, or -1
	parenEnd  int // offset after its `)`, or -1
	// endSp is the last token of the statement, where a part is added.
	endSp gSpan
}

// gTag is a leading field of a task's data that is a tag.
type gTag struct {
	name  string
	field gField
}

type ganttParser struct {
	tokParser
}

func newGanttParser(f *frame) *ganttParser {
	p := &ganttParser{tokParser: newTokParser(f, gtNL, "gantt")}
	sc := newScanner(string(f.text.b), ganttRules)
	p.toks = sc.tokens()
	return p
}

func (p *ganttParser) fail() { panic(parseFail{"gantt"}) }

func (p *ganttParser) span(first, last token) gSpan {
	return gSpan{p.tokStart(first), p.tokEnd(last)}
}

// textSpan is the source span of the text bytes [from, to).
func (p *ganttParser) textSpan(from, to int) gSpan {
	if to <= from {
		return gSpan{p.text.o[from], p.text.o[from]}
	}
	return gSpan{p.text.o[from], min(p.text.o[to-1]+1, len(p.src))}
}

// finish adds the core of a statement that began at token first and ended at last.
func (p *ganttParser) finish(first, last token, kind string) int {
	return p.addCore(core{start: p.tokStart(first), end: p.stmtEnd(last), kind: kind})
}

// header reads the keyword. False when the text does not start with it.
func (p *ganttParser) header() (*gNode, bool) {
	first := p.peek()
	if first.kind != gtGantt {
		return nil, false
	}
	p.next()
	n := &gNode{kind: "header", kwSp: p.span(first, first)}
	n.core = p.addCore(core{start: p.tokStart(first), end: p.stmtEnd(first), kind: "header"})
	return n, true
}

// stmtEnd is where a statement whose last token is last ends: at the first
// line break after it, so a comment line after it on its line goes with it (a
// comment rule of the lexer takes the line break before it, and no newline
// token follows); at the token itself when the next statement is on its line.
func (p *ganttParser) stmtEnd(last token) int {
	end := p.tokEnd(last)
	next := p.toks[p.i]
	from, to := last.end, next.start
	if next.kind == tkEOF {
		to = len(p.text.b)
	}
	if from < to {
		if k := strings.IndexByte(string(p.text.b[from:to]), '\n'); k >= 0 {
			return min(p.text.o[from+k]+1, len(p.src))
		}
	}
	if next.kind == gtNL {
		return min(p.text.o[next.start]+1, len(p.src))
	}
	return end
}

// document reads statements until the end of the text.
func (p *ganttParser) document() []*gNode {
	var out []*gNode
	for {
		t := p.peek()
		switch t.kind {
		case tkEOF:
			return out
		case gtNL:
			p.next()
			continue
		}
		start := p.i
		var n *gNode
		coresBefore := len(p.cores)
		if ok := p.try(func() { n = p.statement() }); !ok {
			p.cores = p.cores[:coresBefore]
			p.recoverRaw(start)
			continue
		}
		if n != nil {
			out = append(out, n)
		}
	}
}

// statement reads one statement at the cursor.
func (p *ganttParser) statement() *gNode {
	first := p.peek()
	switch first.kind {
	case gtDateFormat, gtAxisFormat, gtTickInterval, gtIncludes, gtExcludes, gtTodayMarker, gtTitle, gtSection:
		p.next()
		return p.valued(first)
	case gtInclusiveEndDates:
		p.next()
		n := &gNode{kind: "inclusiveEndDates", kwSp: p.span(first, first)}
		n.core = p.finish(first, first, "inclusiveEndDates")
		return n
	case gtTopAxis:
		// The grammar's action calls yy.TopAxis, which Mermaid 12.4.1's database
		// does not have: the statement is an error there, and is raw here.
		p.fail()
	case gtWeekday, gtWeekend:
		p.next()
		kind := "weekday"
		if first.kind == gtWeekend {
			kind = "weekend"
		}
		n := &gNode{kind: kind, kwSp: p.span(first, first), val: gWeekdayValue(first.text)}
		n.core = p.finish(first, first, kind)
		return n
	case gtAccTitle:
		p.next()
		v := p.expect(gtAccTitleVal)
		n := &gNode{kind: "accTitle", kwSp: p.span(first, first), valSp: p.span(v, v), val: strings.TrimFunc(decodeEntities(v.text), isJSSpace)}
		n.core = p.finish(first, v, "accTitle")
		return n
	case gtAccDescr:
		p.next()
		v := p.expect(gtAccDescrVal)
		n := &gNode{kind: "accDescr", kwSp: p.span(first, first), valSp: p.span(v, v), val: strings.TrimFunc(decodeEntities(v.text), isJSSpace)}
		n.core = p.finish(first, v, "accDescr")
		return n
	case gtAccOpen:
		p.next()
		n := &gNode{kind: "accDescr", kwSp: p.span(first, first)}
		if p.peek().kind == gtAccDescrML {
			v := p.next()
			n.valSp = p.span(v, v)
			n.val = strings.TrimFunc(decodeEntities(v.text), isJSSpace)
		} else {
			// `accDescr {}`: the grammar sees no token and the database no call.
			n.kind = "ignored"
		}
		closer := p.expect(gtAccClose)
		n.endSp = p.span(closer, closer)
		kind := n.kind
		if kind == "ignored" {
			kind = kindRaw
		}
		n.core = p.finish(first, closer, kind)
		return n
	case gtClickKw:
		return p.click()
	case gtTaskTxt:
		return p.task()
	}
	p.fail()
	return nil
}

// valued is a statement of one token that holds a text after its keyword and
// the keyword's separator, as the grammar's `$1.substr(n)` takes it.
func (p *ganttParser) valued(first token) *gNode {
	kw := map[int]struct {
		kind string
		n    int
	}{
		gtDateFormat: {"dateFormat", 11}, gtAxisFormat: {"axisFormat", 11}, gtTickInterval: {"tickInterval", 13},
		gtIncludes: {"includes", 9}, gtExcludes: {"excludes", 9}, gtTodayMarker: {"todayMarker", 12},
		gtTitle: {"title", 6}, gtSection: {"section", 8},
	}[first.kind]
	n := &gNode{kind: kw.kind}
	// The separator is one character, which JavaScript counts as one unit.
	_, sep := utf8.DecodeRuneInString(first.text[kw.n-1:])
	cut := kw.n - 1 + sep
	n.kwSp = p.textSpan(first.start, first.start+kw.n-1)
	n.valSp = p.textSpan(first.start+cut, first.end)
	n.val = decodeEntities(first.text[cut:])
	n.core = p.finish(first, first, kw.kind)
	return n
}

var gTagRe = regexp.MustCompile(`^(active|done|crit|milestone|vert)$`)

// task reads `taskTxt taskData`.
func (p *ganttParser) task() *gNode {
	txt := p.next()
	data := p.expect(gtTaskData)
	n := &gNode{kind: "task", parenOpen: -1, parenEnd: -1}
	name := strings.TrimFunc(txt.text, isJSSpace)
	lead := len(txt.text) - len(strings.TrimLeftFunc(txt.text, isJSSpace))
	n.name = decodeEntities(name)
	n.nameSp = p.textSpan(txt.start+lead, txt.start+lead+len(name))
	n.dataSp = p.textSpan(data.start+1, data.end)

	// Split the data after the colon at its commas.
	body := data.text[1:]
	from := 0
	var fields []gField
	for {
		i := strings.IndexByte(body[from:], ',')
		end := len(body)
		if i >= 0 {
			end = from + i
		}
		raw := body[from:end]
		trimmed := strings.TrimFunc(raw, isJSSpace)
		lead := len(raw) - len(strings.TrimLeftFunc(raw, isJSSpace))
		base := data.start + 1 + from
		f := gField{text: decodeEntities(trimmed), raw: p.textSpan(base, base+len(raw))}
		f.sp = p.textSpan(base+lead, base+lead+len(trimmed))
		fields = append(fields, f)
		if i < 0 {
			break
		}
		from = end + 1
	}
	// getTaskTags: leading fields that are only a tag.
	for len(fields) > 0 && gTagRe.MatchString(fields[0].text) {
		n.tags = append(n.tags, gTag{name: fields[0].text, field: fields[0]})
		fields = fields[1:]
	}
	// Only tags is an error in the database; so is a task with more than
	// three fields once it is scheduled, and nothing here can say it.
	if len(fields) == 0 || len(fields) > 3 {
		p.fail()
	}
	n.rest = fields
	n.core = p.finish(txt, data, "task")
	return n
}

// click reads a `click` statement in the combinations of the grammar.
func (p *ganttParser) click() *gNode {
	kw := p.next()
	n := &gNode{kind: "click", parenOpen: -1, parenEnd: -1}
	if p.peek().kind != gtClick {
		// `click` and white space with no id after it: the grammar sees nothing.
		n.kind = "ignored"
		n.core = p.finish(kw, kw, kindRaw)
		return n
	}
	first := p.next()
	n.ids, n.idsSp = first.text, p.span(first, first)
	last := first
	callback := func() {
		p.expect(gtCallKw)
		nameTok := p.expect(gtCallbackName)
		n.hasCall = true
		n.call = strings.TrimFunc(decodeEntities(nameTok.text), isJSSpace)
		n.callSp = p.span(nameTok, nameTok)
		last = nameTok
		switch p.peek().kind {
		case gtCallEmpty:
			t := p.next()
			n.parenOpen, n.parenEnd = p.tokStart(t), p.tokEnd(t)
			last = t
		case gtCallOpen:
			o := p.next()
			n.openForm = true
			n.parenOpen = p.tokStart(o)
			n.argsSp = gSpan{p.tokEnd(o), p.tokEnd(o)}
			if p.peek().kind == gtCallbackArgs {
				a := p.next()
				n.args = a.text
				n.argsSp = p.span(a, a)
			}
			c := p.expect(gtCallClose)
			n.parenEnd = p.tokEnd(c)
			last = c
		}
	}
	href := func() {
		p.expect(gtHrefKw)
		h := p.expect(gtHref)
		n.hasHref = true
		n.href = decodeEntities(h.text)
		n.hrefSp = p.span(h, h)
		c := p.expect(gtHrefClose)
		last = c
	}
	switch p.peek().kind {
	case gtCallKw:
		callback()
		if p.peek().kind == gtHrefKw {
			href()
		}
	case gtHrefKw:
		href()
		if p.peek().kind == gtCallKw {
			callback()
		}
	default:
		p.fail()
	}
	n.endSp = p.span(last, last)
	n.core = p.finish(kw, last, "click")
	return n
}
