package editors

import (
	"strings"
)

// Clash is one region that both sides changed, and changed differently.
// Merge3 keeps Mine in the merged text and hands Theirs back here, so nothing
// either side wrote is dropped.
//
// A body clash has Key == "" and Front == false. A front-matter clash has
// Front set: Key names the top-level key (Key == "" when the whole block is
// compared as one unit, because a block is TOML, is not valid YAML, or changed
// its comments). Base, Mine and Theirs hold the region's exact lines, line
// terminators included; a side that deleted the region has "".
//
// Line is the zero-based line of the merged text where Mine starts (-1 for a
// front-matter clash).
type Clash struct {
	Front  bool
	Key    string
	Line   int
	Base   string
	Mine   string
	Theirs string
}

// mergeSeg is a run of the merged body: plain text both sides agree on, or a
// clash (text unused).
type mergeSeg struct {
	text  string
	clash *Clash
}

// merged3 is a merge before it is flattened: the front-matter block as it
// stands, its clashes, and the body as plain text and clash segments.
type merged3 struct {
	meta        string
	metaClashes []Clash
	segs        []mergeSeg
}

// Merge3 merges two descendants of base, line by line, the way git's diff3
// does. mine is the side the caller is editing; theirs is the other.
//
//   - A region only one side changed takes that side's text.
//   - A region both sides changed to the same text is taken once.
//   - A region they changed differently is a Clash: merged keeps mine's text
//     and the clash carries theirs. Edits on neighbouring lines count as one
//     region, as in git, so two edits that touch are a clash unless they agree.
//   - Rows of a markdown table that both sides edited merge cell by cell; only
//     a cell changed on both sides to different text is a clash.
//   - Front matter merges per top-level key (see Meta); a key changed on both
//     sides to different values is a clash with Front set.
//
// Text is kept byte for byte, so a final line without a newline and CRLF line
// endings survive.
//
// **Ensures:** when mine == base the result is theirs, and when theirs == base
// or theirs == mine the result is mine, each with no clashes.
// **Ensures:** every line of mine and of theirs that is not in base is in merged
// or in a clash's Theirs. Lines are only lost by one side deleting them while
// the other left them alone.
func Merge3(base, mine, theirs string) (merged string, clashes []Clash) {
	switch {
	case mine == base:
		return theirs, nil
	case theirs == base || theirs == mine:
		return mine, nil
	}
	p := merge3Parts(base, mine, theirs, true)
	var sb strings.Builder
	sb.WriteString(p.meta)
	clashes = append(clashes, p.metaClashes...)
	for _, s := range p.segs {
		if s.clash == nil {
			sb.WriteString(s.text)
			continue
		}
		c := *s.clash
		c.Line = strings.Count(sb.String(), "\n")
		clashes = append(clashes, c)
		sb.WriteString(c.Mine)
	}
	return sb.String(), clashes
}

// merge3Parts is Merge3 before flattening. frontMatter says whether to cut a
// metadata block off each text first; without it the whole text is body.
func merge3Parts(base, mine, theirs string, frontMatter bool) merged3 {
	var out merged3
	bb, mb, tb := base, mine, theirs
	if frontMatter {
		bm, b1 := ParseFrontMatter(base)
		mm, b2 := ParseFrontMatter(mine)
		tm, b3 := ParseFrontMatter(theirs)
		out.meta, out.metaClashes = mergeFront(bm, mm, tm)
		bb, mb, tb = b1, b2, b3
	}
	out.segs = mergeBody(bb, mb, tb)
	if out.meta != "" && !strings.HasSuffix(out.meta, "\n") && len(out.segs) > 0 {
		// A closing delimiter with no terminator was the end of a file.
		out.meta += "\n"
	}
	return out
}

// splitKeepLines cuts text into lines that each keep their terminator, so
// strings.Join(lines, "") == text and a last line without one stays distinct.
func splitKeepLines(text string) []string {
	if text == "" {
		return nil
	}
	lines := strings.SplitAfter(text, "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func sameLines(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// mergeBody is the diff3 over lines. The loop follows git: edits of both sides
// that overlap or touch are grouped into one region, which then resolves.
func mergeBody(base, mine, theirs string) []mergeSeg {
	b, m, t := splitKeepLines(base), splitKeepLines(mine), splitKeepLines(theirs)
	me, te := diffLines(b, m), diffLines(b, t)
	var segs []mergeSeg
	var clean strings.Builder
	flush := func() {
		if clean.Len() > 0 {
			segs = append(segs, mergeSeg{text: clean.String()})
			clean.Reset()
		}
	}
	emit := func(lines []string) {
		for _, l := range lines {
			// A line with no terminator was the end of its file; text that
			// follows it starts a new line rather than joining it.
			if s := clean.String(); s != "" && !strings.HasSuffix(s, "\n") {
				clean.WriteString("\n")
			}
			clean.WriteString(l)
		}
	}
	copied, i, j := 0, 0, 0
	for i < len(me) || j < len(te) {
		var start, end int
		if j >= len(te) || (i < len(me) && me[i].start <= te[j].start) {
			start, end = me[i].start, me[i].end
		} else {
			start, end = te[j].start, te[j].end
		}
		var mEdits, tEdits []lineEdit
		for grew := true; grew; {
			grew = false
			for i < len(me) && me[i].start <= end {
				start, end = min(start, me[i].start), max(end, me[i].end)
				mEdits = append(mEdits, me[i])
				i++
				grew = true
			}
			for j < len(te) && te[j].start <= end {
				start, end = min(start, te[j].start), max(end, te[j].end)
				tEdits = append(tEdits, te[j])
				j++
				grew = true
			}
		}
		emit(b[copied:start])
		copied = end
		mr := applyWithin(b, start, end, mEdits)
		tr := applyWithin(b, start, end, tEdits)
		// An edit both sides made, to the same lines, is no dispute.
		mOnly, tOnly := editsNotIn(mEdits, tEdits), editsNotIn(tEdits, mEdits)
		switch {
		case len(tOnly) == 0 || sameLines(mr, tr):
			emit(mr)
		case len(mOnly) == 0:
			emit(tr)
		default:
			if cells, ok := mergeTableRows(b[start:end], mr, tr); ok {
				emit(cells)
				continue
			}
			// Lines both sides left alone at the region's edges are not in
			// dispute.
			pre := 0
			for pre < len(mr) && pre < len(tr) && mr[pre] == tr[pre] {
				pre++
			}
			suf := 0
			for suf < len(mr)-pre && suf < len(tr)-pre && mr[len(mr)-1-suf] == tr[len(tr)-1-suf] {
				suf++
			}
			emit(mr[:pre])
			flush()
			segs = append(segs, mergeSeg{clash: &Clash{
				Base:   strings.Join(b[start:end], ""),
				Mine:   strings.Join(mr[pre:len(mr)-suf], ""),
				Theirs: strings.Join(tr[pre:len(tr)-suf], ""),
			}})
			emit(mr[len(mr)-suf:])
		}
	}
	emit(b[copied:])
	flush()
	return segs
}

// editsNotIn returns the edits of a that b does not also contain, identical
// in range and lines.
func editsNotIn(a, b []lineEdit) []lineEdit {
	var out []lineEdit
	for _, x := range a {
		dup := false
		for _, y := range b {
			if x.start == y.start && x.end == y.end && sameLines(x.lines, y.lines) {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, x)
		}
	}
	return out
}

// applyWithin is base[start:end] with edits (all inside that range, in order)
// applied.
func applyWithin(base []string, start, end int, edits []lineEdit) []string {
	var out []string
	at := start
	for _, e := range edits {
		out = append(out, base[at:e.start]...)
		out = append(out, e.lines...)
		at = e.end
	}
	return append(out, base[at:end]...)
}

// mergeTableRows merges a region made only of table rows cell by cell. It
// reports false when the region is not table rows of one shape on all three
// sides, or a cell was changed on both sides to different text.
func mergeTableRows(b, m, t []string) ([]string, bool) {
	if len(b) == 0 || len(m) != len(b) || len(t) != len(b) {
		return nil, false
	}
	for i := range b {
		_, ok1 := splitRow(b[i])
		_, ok2 := splitRow(m[i])
		_, ok3 := splitRow(t[i])
		if !ok1 || !ok2 || !ok3 {
			return nil, false
		}
	}
	out := make([]string, len(b))
	for i := range b {
		switch {
		case m[i] == t[i] || t[i] == b[i]:
			out[i] = m[i]
			continue
		case m[i] == b[i]:
			out[i] = t[i]
			continue
		}
		bc, ok1 := splitRow(b[i])
		mc, ok2 := splitRow(m[i])
		tc, ok3 := splitRow(t[i])
		if !ok1 || !ok2 || !ok3 || len(mc) != len(bc) || len(tc) != len(bc) {
			return nil, false
		}
		cells := make([]string, len(bc))
		for k := range bc {
			switch {
			case mc[k] == tc[k] || tc[k] == bc[k]:
				cells[k] = mc[k]
			case mc[k] == bc[k]:
				cells[k] = tc[k]
			default:
				return nil, false
			}
		}
		eol := rowEOL(m[i])
		out[i] = "|" + strings.Join(cells, "|") + "|" + eol
	}
	return out, true
}

// rowEOL is the line terminator of line ("" when it has none).
func rowEOL(line string) string {
	switch {
	case strings.HasSuffix(line, "\r\n"):
		return "\r\n"
	case strings.HasSuffix(line, "\n"):
		return "\n"
	}
	return ""
}

// splitRow cuts a pipe-delimited table row into its raw cells, spaces kept. A
// row must open and close with a pipe; a pipe escaped with a backslash is
// part of its cell.
func splitRow(line string) ([]string, bool) {
	s := strings.TrimRight(strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r"), " \t")
	if len(s) < 2 || s[0] != '|' || s[len(s)-1] != '|' || strings.HasSuffix(s, "\\|") {
		return nil, false
	}
	var cells []string
	from := 1
	for i := 1; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '|':
			cells = append(cells, s[from:i])
			from = i + 1
		}
	}
	return cells, true
}

// mergeFront merges the front-matter blocks and returns the block text.
//
// When every block present is valid YAML and theirs has the comments and blank
// lines base had, keys merge one by one: a key changed by one side takes that
// side, and a key changed by both to different text is a clash that keeps
// mine. Otherwise the block is one unit, as a body region would be.
func mergeFront(bm, mm, tm *Meta) (string, []Clash) {
	block := func(m *Meta) string { return m.Block() }
	atomic := func() (string, []Clash) {
		b, m, t := block(bm), block(mm), block(tm)
		switch {
		case m == t || t == b:
			return m, nil
		case m == b:
			return t, nil
		}
		return m, []Clash{{Front: true, Line: -1, Base: b, Mine: m, Theirs: t}}
	}
	for _, x := range []*Meta{bm, mm, tm} {
		if x != nil && !x.Valid() {
			return atomic()
		}
	}
	if mm == nil && tm == nil {
		return "", nil
	}
	if trivia(tm) != trivia(bm) {
		return atomic()
	}

	var out *Meta
	switch {
	case mm != nil:
		out = mm.Clone()
	default:
		out = tm.Clone()
		out.segs = nil
	}
	type side struct {
		seg metaSeg
		ok  bool
	}
	get := func(m *Meta, k string) side {
		if m == nil {
			return side{}
		}
		if i := m.find(k); i >= 0 {
			return side{m.segs[i], true}
		}
		return side{}
	}
	same := func(x, y side) bool { return x.ok == y.ok && (!x.ok || x.seg.raw == y.seg.raw) }

	var keys []string
	seen := map[string]bool{}
	for _, m := range []*Meta{mm, tm, bm} {
		for _, k := range m.Keys() {
			if !seen[k] {
				seen[k] = true
				keys = append(keys, k)
			}
		}
	}
	var clashes []Clash
	for _, k := range keys {
		b, m, t := get(bm, k), get(mm, k), get(tm, k)
		switch {
		case same(t, b) || same(m, t):
			// Theirs left it alone, or both agree: mine stands.
		case same(m, b):
			if t.ok {
				out.putSeg(metaSeg{key: k, raw: t.seg.raw, val: cloneMetaValue(t.seg.val)}, -1)
			} else {
				out.Remove(k)
			}
		default:
			clashes = append(clashes, Clash{
				Front: true, Key: k, Line: -1,
				Base: b.seg.raw, Mine: m.seg.raw, Theirs: t.seg.raw,
			})
		}
	}
	if mm == nil && len(out.Keys()) == 0 && (bm != nil || tm == nil) {
		return "", clashes
	}
	return out.Block(), clashes
}

// trivia is the comment and blank lines of a valid block, in order.
func trivia(m *Meta) string {
	if m == nil {
		return ""
	}
	var sb strings.Builder
	for _, s := range m.segs {
		if s.key == "" {
			sb.WriteString(s.raw)
		}
	}
	return sb.String()
}
