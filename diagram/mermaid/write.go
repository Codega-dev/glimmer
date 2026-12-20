package mermaid

import (
	"sort"
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

// The writer. Write(Parse(s)) is s; an edited document changes only the
// statements whose facets changed.
//
// The engine here is the same for every kind. It compares the facets of the
// model with those of Source.Orig (a facet is one (element, part) pair, as the
// refs of a statement name them), copies every statement none of whose refs
// changed, and asks the kind's plan to re-emit the others. What the plan
// knows about a kind is how to value its facets, how to spell a statement
// from the model, and how to say what no statement says yet. A new kind
// registers a kindWriter from its own file's init.

// kindWriter is what a kind registers to be writable.
type kindWriter struct {
	// facets values every facet of d. Two documents agree on a facet when the
	// strings are equal; a facet missing from one differs from any value.
	facets func(d *diagram.Doc) map[diagram.Ref]string
	// plan starts the re-emission of one write.
	plan func(w *writer) kindPlan
	// header is the first line of a document of this kind, with its newline.
	header func(d *diagram.Doc) string
	// skeleton is d with every element removed: the Orig of a document
	// written from nothing.
	skeleton func(d *diagram.Doc) *diagram.Doc
	// signature lists what a parse of the written text must reproduce, as
	// strings that ignore identities the parser assigns (edge keys).
	signature func(d *diagram.Doc) []string
	// ownTitle says the kind writes the title as a statement of its own, so a
	// document written from nothing needs no front matter for it.
	ownTitle bool
}

// kindPlan is one write of one kind. It sees the statements in source order.
type kindPlan interface {
	// dirty reports whether statement i must be re-emitted. byRefs says that
	// one of its refs changed; a plan adds reasons of its own (a linkStyle
	// whose edge numbers moved).
	dirty(i int, byRefs bool) bool
	// keep is called for a statement that is copied, so the plan can note
	// what the text already says.
	keep(i int)
	// restate returns the statement's replacement: its own indentation,
	// terminator and all, one or several statements, or "" to drop it.
	restate(i int) string
	// adds returns canonical statements for whatever no statement says.
	adds() []addition
}

// addition is a statement (or a block of lines, split by NUL) to insert at
// the end of a group's body; group "" is the top level. A line break inside
// a label is not a line of the block, so lines are not split by "\n".
type addition struct {
	group string
	text  string
	// verbatim text carries its own indentation and line breaks.
	verbatim bool
	// before, when above zero, puts the statement ahead of statement number
	// before instead of at the end: a vertex has to exist before a `class` or
	// `click` that names it.
	before int
}

var kindWriters = map[diagram.Kind]kindWriter{}

func registerWriter(k diagram.Kind, w kindWriter) { kindWriters[k] = w }

// writer is the state of one Write.
type writer struct {
	d, orig *diagram.Doc
	src     *diagram.Source
	nl      string
	kw      kindWriter
	changed map[diagram.Ref]bool
}

// Write returns the text of d: the text it was parsed from for an untouched
// document, with the statements of a changed facet re-emitted otherwise, or the
// canonical text of a document with no source.
func (codec) Write(d *diagram.Doc) string {
	s, _ := write(d)
	return s
}

// write is Write; fellBack reports that the spliced text did not read back as
// the model, so the whole document was written canonically instead.
func write(d *diagram.Doc) (text string, fellBack bool) {
	if d == nil {
		return "", false
	}
	kw, writable := kindWriters[d.Kind]
	own := d.Source != nil && d.Source.Codec == "mermaid"
	switch {
	case own && !writable:
		return d.Source.Text, false
	case !writable:
		return "", false
	case !own || d.Source.Orig == nil:
		return canonical(d, kw), false
	}
	w := &writer{d: d, orig: d.Source.Orig, src: d.Source, kw: kw, nl: docNL(d.Source.Text)}
	text = w.splice()
	if len(w.changed) == 0 || sameModel(kw, d, text) {
		return text, false
	}
	return canonical(d, kw), true
}

// sameModel reports whether text reads back as d (in what the writer owns).
func sameModel(kw kindWriter, d *diagram.Doc, text string) bool {
	a, b := kw.signature(d), kw.signature(Parse(text))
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

// canonical writes d from nothing: its own front matter and directives where
// it has them, the header, and every element as a canonical statement. The
// statements a source kept that the model cannot say (raw ones, unknown
// `%% glimmer:` records) come along verbatim at the end.
func canonical(d *diagram.Doc, kw kindWriter) string {
	var text strings.Builder
	var stmts []diagram.Stmt
	put := func(s, kind string, refs ...diagram.Ref) {
		stmts = append(stmts, diagram.Stmt{Start: text.Len(), End: text.Len() + len(s), Kind: kind, Refs: refs})
		text.WriteString(s)
	}
	var tail []diagram.Stmt
	var tailText []string
	nl := "\n"
	if d.Source != nil && d.Source.Codec == "mermaid" {
		nl = docNL(d.Source.Text)
		for _, st := range d.Source.Stmts {
			s := d.Source.Text[st.Start:st.End]
			switch {
			case st.Kind == kindFrontmatter || st.Kind == kindDirective:
				put(s, st.Kind)
			case st.Kind == kindRaw, st.Kind == kindGlimmer && !isPosText(s):
				tail = append(tail, st)
				tailText = append(tailText, s)
			}
		}
	} else {
		pre := ""
		if fm, ok := d.Extras.Get("mermaid", "frontmatter"); ok {
			pre = "---" + nl + strings.ReplaceAll(strings.Trim(fm, "\r\n"), "\n", nl) + nl + "---" + nl
		} else if d.Title != "" && !kw.ownTitle {
			pre = "---" + nl + "title: " + yamlScalar(d.Title) + nl + "---" + nl
		}
		if pre != "" {
			put(pre, kindFrontmatter)
		}
		if init, ok := d.Extras.Get("mermaid", "init"); ok {
			put(strings.ReplaceAll(init, "\n", nl)+nl, kindDirective)
		}
		for _, r := range d.Raw {
			tail = append(tail, diagram.Stmt{Kind: kindRaw})
			tailText = append(tailText, r.Text)
		}
	}
	hdr := strings.ReplaceAll(kw.header(d), "\n", nl)
	put(hdr, "header", diagram.Ref{Elem: "doc", Part: "direction"})
	for i, s := range tailText {
		if !strings.HasSuffix(text.String(), "\n") {
			text.WriteString(nl)
		}
		put(s, tail[i].Kind)
	}
	skel := kw.skeleton(d)
	skel.Source = nil
	src := &diagram.Source{Codec: "mermaid", Text: text.String(), Stmts: stmts, Orig: skel}
	w := &writer{d: d, orig: skel, src: src, kw: kw, nl: nl}
	return w.splice()
}

// yamlScalar quotes a title for front matter when it needs it.
func yamlScalar(s string) string {
	if s != strings.TrimSpace(s) || strings.ContainsAny(s, ":#\"'\n[]{},&*!|>%@`") || s == "" {
		return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`).Replace(s) + `"`
	}
	return s
}

// diffFacets lists the refs whose value differs between two facet maps, a
// facet present in one only included.
func diffFacets(a, b map[diagram.Ref]string) map[diagram.Ref]bool {
	out := map[diagram.Ref]bool{}
	for r, v := range a {
		if w, ok := b[r]; !ok || w != v {
			out[r] = true
		}
	}
	for r := range b {
		if _, ok := a[r]; !ok {
			out[r] = true
		}
	}
	return out
}

// isPosText reports whether a statement is a `%% glimmer: pos` record.
func isPosText(s string) bool {
	_, ok := parseGlimmerPos(strings.TrimSpace(s))
	return ok
}

// splice builds the text: copy what did not change, re-emit what did, insert
// what is new, and rewrite the positions block when a position changed.
func (w *writer) splice() string {
	w.changed = diffFacets(w.kw.facets(w.orig), w.kw.facets(w.d))
	plan := w.kw.plan(w)
	stmts := w.src.Stmts
	n := len(stmts)
	piece := make([]string, n)
	posChanged := false
	for r := range w.changed {
		if r.Part == "pos" {
			posChanged = true
		}
	}
	blockAt := -1
	for i, st := range stmts {
		text := w.src.Text[st.Start:st.End]
		if posChanged && st.Kind == kindGlimmer && isPosText(text) {
			if blockAt < 0 {
				blockAt = i
			}
			continue
		}
		byRefs := false
		for _, r := range st.Refs {
			if w.changed[r] {
				byRefs = true
				break
			}
		}
		if plan.dirty(i, byRefs) {
			piece[i] = plan.restate(i)
		} else {
			plan.keep(i)
			piece[i] = text
		}
	}

	block := ""
	if posChanged {
		block = w.posBlock()
	}
	if blockAt >= 0 {
		// The block replaces the first record in place. Without a final line
		// break in the source, the last record does not get one either.
		if blockAt == n-1 && !strings.HasSuffix(w.src.Text, "\n") {
			block = strings.TrimSuffix(block, w.nl)
		}
		piece[blockAt] = block
		block = ""
	}

	// Where each group's additions go: before the group's `end`, or at the end
	// of the top level ahead of any trailing positions block.
	top := n
	for top > 0 && (stmts[top-1].Kind == kindGlimmer || stmts[top-1].Kind == kindBlank) {
		top--
	}
	endOf := map[string]int{}
	for i, st := range stmts {
		if st.Kind == "subgraph-end" {
			endOf[st.Group] = i
		}
	}
	ins := map[int][]addition{}
	for _, a := range plan.adds() {
		at, ok := top, true
		if a.group != "" {
			at, ok = endOf[a.group]
		}
		if !ok {
			at = top
		}
		if a.before > 0 {
			at = a.before
		}
		ins[at] = append(ins[at], a)
	}

	var out strings.Builder
	flush := func(at int) {
		adds := ins[at]
		if len(adds) == 0 {
			return
		}
		if out.Len() > 0 && !strings.HasSuffix(out.String(), "\n") {
			out.WriteString(w.nl)
		}
		var text strings.Builder
		for _, a := range adds {
			if a.verbatim {
				text.WriteString(a.text)
				continue
			}
			ind := w.indentFor(a.group)
			for _, line := range strings.Split(a.text, "\x00") {
				if line != "" {
					text.WriteString(ind)
				}
				text.WriteString(strings.ReplaceAll(line, "\n", w.nl))
				text.WriteString(w.nl)
			}
		}
		s := text.String()
		if at == n && block == "" && !strings.HasSuffix(w.src.Text, "\n") {
			s = strings.TrimSuffix(s, w.nl)
		}
		out.WriteString(s)
	}
	for i := 0; i < n; i++ {
		flush(i)
		out.WriteString(piece[i])
	}
	flush(n)
	if block != "" {
		if out.Len() > 0 && !strings.HasSuffix(out.String(), "\n") {
			out.WriteString(w.nl)
		}
		out.WriteString(block)
	}
	return out.String()
}

// indentFor is the indentation of statements in group g's body: that of the
// last statement already there, else the header's plus four spaces.
func (w *writer) indentFor(g string) string {
	stmts := w.src.Stmts
	content := func(st diagram.Stmt) bool {
		switch st.Kind {
		case kindBlank, kindComment, kindGlimmer, kindFrontmatter, kindDirective, "header", "subgraph-end", "branch":
			return false
		}
		return true
	}
	indentOf := func(st diagram.Stmt) string {
		ind, _, _ := splitStmt(w.src.Text[st.Start:st.End])
		return ind
	}
	for i := len(stmts) - 1; i >= 0; i-- {
		if stmts[i].Group == g && content(stmts[i]) {
			return indentOf(stmts[i])
		}
	}
	if g != "" {
		for _, st := range stmts {
			if st.Kind == "subgraph" {
				for _, r := range st.Refs {
					if r.Elem == "group:"+g && r.Part == "decl" {
						return indentOf(st) + "    "
					}
				}
			}
		}
	}
	return "    "
}

// sortedKeys is the keys of m in order.
func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
