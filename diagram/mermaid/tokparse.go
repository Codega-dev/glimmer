package mermaid

import "strings"

// tokParser is what the recursive-descent parsers of the token-driven kinds (state,
// entity relationship, class) share: the token cursor, the offsets that tie a token to
// the source, the statement spans (cores) built so far, and the recovery that
// makes a raw statement of one the grammar rejects. A kind embeds it and adds its
// own statement parsing.
type tokParser struct {
	src   string
	text  *buf
	toks  []token
	i     int
	cores []core
	// nl is the kind of the newline token, and why names the kind in a parseFail.
	nl  int
	why string
	// delim, when set, names the tokens whose opening and closing characters
	// the lexer consumes without a token of their own (a quote, a backtick):
	// the token's span takes the closer in, and a statement that starts or ends
	// on one has no stray byte in front of or behind it.
	delim func(kind int) (closer byte, ok bool)
}

func newTokParser(f *frame, nl int, why string) tokParser {
	return tokParser{src: f.src, text: f.text, nl: nl, why: why}
}

func (p *tokParser) peek() token { return p.toks[p.i] }

func (p *tokParser) next() token {
	t := p.toks[p.i]
	if t.kind != tkEOF {
		p.i++
	}
	return t
}

// expect takes a token of the given kind or fails the statement.
func (p *tokParser) expect(kind int) token {
	if p.peek().kind != kind {
		panic(parseFail{p.why})
	}
	return p.next()
}

func (p *tokParser) tokStart(t token) int {
	if p.delim != nil && t.start > 0 {
		if _, ok := p.delim(t.kind); ok {
			return p.text.o[t.start-1]
		}
	}
	return p.text.o[t.start]
}

func (p *tokParser) tokEnd(t token) int {
	end := t.end
	if p.delim != nil {
		if c, ok := p.delim(t.kind); ok && end < len(p.text.b) && p.text.b[end] == c {
			end++
		}
	}
	if end <= t.start {
		return p.text.o[t.start]
	}
	return min(p.text.o[end-1]+1, len(p.src))
}

// lineEndAt is the source offset after the first line break at or after pos.
func (p *tokParser) lineEndAt(pos int) int {
	pos = min(max(pos, 0), len(p.src))
	if i := strings.IndexByte(p.src[pos:], '\n'); i >= 0 {
		return pos + i + 1
	}
	if i := strings.IndexByte(p.src[pos:], '\r'); i >= 0 {
		return pos + i + 1
	}
	return len(p.src)
}

// stmtEnd is where a statement whose last token is last ends: at the first
// line break between it and the next token, so a comment after it on its line
// goes with it; at its last token when the next statement is on the same line.
func (p *tokParser) stmtEnd(last token) int {
	end := p.tokEnd(last)
	next := p.toks[p.i]
	if next.kind == p.nl {
		// A line-break token may begin with spaces; the statement ends at
		// its first break.
		k := max(strings.IndexByte(next.text, '\n'), 0)
		return min(p.text.o[next.start+k]+1, len(p.src))
	}
	from, to := last.end, next.start
	if next.kind == tkEOF {
		to = len(p.text.b)
	}
	if from < to {
		if k := strings.IndexByte(string(p.text.b[from:to]), '\n'); k >= 0 {
			return min(p.text.o[from+k]+1, len(p.src))
		}
	}
	return end
}

// try runs f, reporting whether it parsed without a failure.
func (p *tokParser) try(f func()) (ok bool) {
	defer func() {
		if r := recover(); r != nil {
			if _, is := r.(parseFail); !is {
				panic(r)
			}
			ok = false
		}
	}()
	f()
	return true
}

// recoverRaw makes a raw statement of everything from token start to the end
// of the line the parser stopped on (the line of the token it could not take),
// and resumes after it. A statement that is still open at the end of the text
// (a composite with no `}`) takes only its first line, so what follows it is
// read as statements of its own.
func (p *tokParser) recoverRaw(start int) {
	first := p.toks[start]
	if first.kind == tkEOF {
		return
	}
	stop := p.toks[min(p.i, len(p.toks)-1)]
	var end int
	if stop.kind == tkEOF || p.i <= start {
		end = p.lineEndAt(max(p.tokStart(first), p.tokEnd(first)-1))
	} else {
		end = p.lineEndAt(max(p.tokStart(stop), p.tokEnd(stop)-1))
	}
	p.i = start + 1
	for p.peek().kind != tkEOF && p.tokStart(p.peek()) < end {
		end = max(end, p.lineEndAt(max(p.tokStart(p.peek()), p.tokEnd(p.peek())-1)))
		p.next()
	}
	p.cores = append(p.cores, core{start: p.tokStart(first), end: end, kind: kindRaw})
}

// addCore appends a statement's core and returns its index.
func (p *tokParser) addCore(c core) int {
	p.cores = append(p.cores, c)
	return len(p.cores) - 1
}

// finish adds the core of a statement that began at token first and ended at
// last, with the statement's kind.
func (p *tokParser) finish(first, last token, kind string) int {
	return p.addCore(core{start: p.tokStart(first), end: p.stmtEnd(last), kind: kind})
}
