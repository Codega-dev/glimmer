package canvas

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"testing"
)

// This file is a PDF reader for the tests, and a strict one: it goes through
// the cross-reference table to every object, as a real reader does, and forgives
// nothing. A check that only searches a file for a string passes on files no
// reader can show.

type (
	pdfName  string
	pdfRef   int
	pdfBytes []byte
	pdfDict  map[pdfName]any
	pdfArray []any
)

// readObject is one indirect object of a parsed file.
type readObject struct {
	val    any
	stream []byte // as stored; nil when the object has none
}

func (o readObject) dict() pdfDict { d, _ := o.val.(pdfDict); return d }

// readPDF is a parsed file.
type readPDF struct {
	t       *testing.T
	objects map[int]readObject
	trailer pdfDict
}

var (
	xrefTail  = regexp.MustCompile(`startxref\n(\d+)\n%%EOF\n$`)
	xrefHead  = regexp.MustCompile(`^xref\n0 (\d+)\n`)
	xrefEntry = regexp.MustCompile(`^(\d{10}) (\d{5}) ([nf]) \n$`)
)

// parsePDF reads raw, failing the test at the first thing a strict reader
// would refuse.
func parsePDF(t *testing.T, raw []byte) *readPDF {
	t.Helper()
	if !bytes.HasPrefix(raw, []byte("%PDF-1.")) {
		t.Fatal("no PDF header")
	}
	m := xrefTail.FindSubmatch(raw)
	if m == nil {
		t.Fatal("no startxref at the end of the file")
	}
	at, _ := strconv.Atoi(string(m[1]))
	if at >= len(raw) {
		t.Fatalf("startxref %d is past the end of the file", at)
	}
	h := xrefHead.FindSubmatch(raw[at:])
	if h == nil {
		t.Fatalf("no cross-reference table at %d", at)
	}
	size, _ := strconv.Atoi(string(h[1]))
	f := &readPDF{t: t, objects: map[int]readObject{}}
	const entryLen = 20
	table := raw[at+len(h[0]):]
	starts := map[int]int{}
	for id := range size {
		e := xrefEntry.FindSubmatch(table[id*entryLen : (id+1)*entryLen])
		if e == nil {
			t.Fatalf("cross-reference entry %d is %q", id, table[id*entryLen:(id+1)*entryLen])
		}
		if (id == 0) != (string(e[3]) == "f") {
			t.Fatalf("cross-reference entry %d is of type %s", id, e[3])
		}
		starts[id], _ = strconv.Atoi(string(e[1]))
	}
	rest := &pdfLexer{t: t, b: table[size*entryLen:]}
	rest.word("trailer")
	f.trailer = rest.value().(pdfDict)
	if got := f.trailer["Size"]; got != float64(size) {
		t.Errorf("trailer /Size = %v, want %d", got, size)
	}
	for id := 1; id < size; id++ {
		lx := &pdfLexer{t: t, b: raw, at: starts[id]}
		lx.word(fmt.Sprintf("%d 0 obj\n", id))
		o := readObject{val: lx.value()}
		lx.space()
		if bytes.HasPrefix(lx.b[lx.at:], []byte("stream\n")) {
			lx.word("stream\n")
			n, ok := o.dict()["Length"].(float64)
			if !ok || lx.at+int(n) > len(raw) {
				t.Fatalf("object %d: stream length %v", id, o.dict()["Length"])
			}
			o.stream = raw[lx.at : lx.at+int(n)]
			lx.at += int(n)
			lx.word("\nendstream\n")
		}
		lx.word("endobj\n")
		f.objects[id] = o
	}
	for id, o := range f.objects {
		f.checkRefs(id, o.val)
	}
	return f
}

// checkRefs reports every reference under v to an object the file lacks.
func (f *readPDF) checkRefs(id int, v any) {
	switch v := v.(type) {
	case pdfRef:
		if _, ok := f.objects[int(v)]; !ok {
			f.t.Errorf("object %d refers to %d, which the file does not have", id, int(v))
		}
	case pdfDict:
		for _, x := range v {
			f.checkRefs(id, x)
		}
	case pdfArray:
		for _, x := range v {
			f.checkRefs(id, x)
		}
	}
}

// get is the object v refers to, or v itself as one.
func (f *readPDF) get(v any) readObject {
	if r, ok := v.(pdfRef); ok {
		return f.objects[int(r)]
	}
	return readObject{val: v}
}

// data is o's stream with Flate undone; any other filter fails.
func (f *readPDF) data(o readObject) []byte {
	f.t.Helper()
	if o.dict()["Filter"] != pdfName("FlateDecode") {
		f.t.Fatalf("stream filter %v, want FlateDecode", o.dict()["Filter"])
	}
	r, err := zlib.NewReader(bytes.NewReader(o.stream))
	if err != nil {
		f.t.Fatal(err)
	}
	out, err := io.ReadAll(r)
	if err != nil {
		f.t.Fatalf("a stream does not inflate: %v", err)
	}
	return out
}

// pages returns the page objects' ids in order.
func (f *readPDF) pages() []int {
	root := f.get(f.trailer["Root"]).dict()
	tree := f.get(root["Pages"]).dict()
	var out []int
	for _, k := range tree["Kids"].(pdfArray) {
		out = append(out, int(k.(pdfRef)))
		if page := f.get(k).dict(); page["Type"] != pdfName("Page") || page["Parent"] != root["Pages"] {
			f.t.Errorf("page tree kid %v is %v", k, page)
		}
	}
	if tree["Count"] != float64(len(out)) {
		f.t.Errorf("page count = %v, want %d", tree["Count"], len(out))
	}
	return out
}

// pdfLexer reads PDF syntax from b at at. Numbers are float64.
type pdfLexer struct {
	t  *testing.T
	b  []byte
	at int
}

func (l *pdfLexer) fail(what string) {
	l.t.Helper()
	l.t.Fatalf("at %d: %s, got %q", l.at, what, l.b[min(l.at, len(l.b)):min(l.at+40, len(l.b))])
}

func (l *pdfLexer) word(w string) {
	l.t.Helper()
	if !bytes.HasPrefix(l.b[min(l.at, len(l.b)):], []byte(w)) {
		l.fail("want " + strconv.Quote(w))
	}
	l.at += len(w)
}

func (l *pdfLexer) space() {
	for l.at < len(l.b) && bytes.IndexByte([]byte(" \n\r\t"), l.b[l.at]) >= 0 {
		l.at++
	}
}

// token reads up to a delimiter or a space.
func (l *pdfLexer) token() string {
	from := l.at
	for l.at < len(l.b) && bytes.IndexByte([]byte(" \n\r\t/<>[]()"), l.b[l.at]) < 0 {
		l.at++
	}
	return string(l.b[from:l.at])
}

var pdfRefAhead = regexp.MustCompile(`^(\d+) 0 R\b`)

func (l *pdfLexer) value() any {
	l.t.Helper()
	l.space()
	if l.at >= len(l.b) {
		l.fail("want a value")
	}
	switch c := l.b[l.at]; {
	case bytes.HasPrefix(l.b[l.at:], []byte("<<")):
		l.at += 2
		d := pdfDict{}
		for l.space(); !bytes.HasPrefix(l.b[l.at:], []byte(">>")); l.space() {
			l.word("/")
			key := pdfName(l.token())
			if _, twice := d[key]; twice {
				l.fail("a second /" + string(key))
			}
			d[key] = l.value()
		}
		l.at += 2
		return d
	case c == '[':
		l.at++
		a := pdfArray{}
		for l.space(); l.b[l.at] != ']'; l.space() {
			a = append(a, l.value())
		}
		l.at++
		return a
	case c == '/':
		l.at++
		return pdfName(l.token())
	case c == '(':
		return l.literal()
	case c == '<':
		end := bytes.IndexByte(l.b[l.at:], '>')
		out := make([]byte, 0, end/2)
		for hex := l.b[l.at+1 : l.at+end]; len(hex) > 0; hex = hex[2:] {
			v, err := strconv.ParseUint(string(hex[:2]), 16, 8)
			if err != nil {
				l.fail("want hex")
			}
			out = append(out, byte(v))
		}
		l.at += end + 1
		return pdfBytes(out)
	}
	if m := pdfRefAhead.FindSubmatch(l.b[l.at:]); m != nil {
		l.at += len(m[0])
		id, _ := strconv.Atoi(string(m[1]))
		return pdfRef(id)
	}
	tok := l.token()
	if tok == "null" {
		return nil
	}
	n, err := strconv.ParseFloat(tok, 64)
	if err != nil {
		l.fail("want a number")
	}
	return n
}

// literal reads a string in brackets.
func (l *pdfLexer) literal() pdfBytes {
	l.at++
	out := pdfBytes{}
	for depth := 1; ; l.at++ {
		c := l.b[l.at]
		switch c {
		case '\\':
			l.at++
			c = l.b[l.at]
		case '(':
			depth++
		case ')':
			if depth--; depth == 0 {
				l.at++
				return out
			}
		}
		out = append(out, c)
	}
}

// pdfOperation is one operator of a content stream with its operands.
type pdfOperation struct {
	name string
	args []any
}

// operations reads a content stream.
func (f *readPDF) operations(content []byte) []pdfOperation {
	l := &pdfLexer{t: f.t, b: content}
	var out []pdfOperation
	var args []any
	for l.space(); l.at < len(l.b); l.space() {
		if c := l.b[l.at]; (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') {
			out = append(out, pdfOperation{name: l.token(), args: args})
			args = nil
			continue
		}
		args = append(args, l.value())
	}
	if len(args) > 0 {
		f.t.Errorf("a content stream ends in operands %v", args)
	}
	return out
}
