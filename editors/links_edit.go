package editors

import (
	"regexp"
	"strings"
)

// RemoveLinks removes every link whose destination match accepts and keeps
// its text, with the text's marks. It returns how many links it removed.
//
// The destination handed to match is the one the document holds: the target
// as written for an inline link, the resolved target of a reference link, the
// address of an autolink (an email address gains "mailto:"). Links inside
// table cells are matched the same way, read from the cell's source: inline
// links and autolinks; a reference link in a cell has no definition there to
// resolve. match is called once per link, in document order, so a closure can
// choose one occurrence among several that share a target. A link built of
// several runs (bold inside it, say) is still one call.
//
// Nothing happens in a read-only editor. The whole call is one undo entry.
//
// **Requires:** match is non-nil and does not edit the editor.
// **Ensures:** the document keeps every character it had; only link
// attributes and the link syntax of table cells change; one Undo restores all.
// **On a document with no matching link:** returns 0 and records no undo entry.
func (e *Editor) RemoveLinks(match func(href string) bool) int {
	if !e.effectiveEditable() || match == nil || e.Doc == nil {
		return 0
	}
	type cellEdit struct {
		embed *EmbedNode
		grid  map[string]any
	}
	var runs [][]Node
	var tables []cellEdit
	removed := 0

	var visit func(n Node)
	visit = func(n Node) {
		if eb, ok := n.(*EmbedNode); ok {
			grid, _ := eb.Attr(tableGridAttr).(map[string]any)
			if grid == nil {
				return
			}
			if next, k := stripGridLinks(grid, match); k > 0 {
				tables = append(tables, cellEdit{eb, next})
				removed += k
			}
			return
		}
		kids := n.Children()
		for i := 0; i < len(kids); {
			if _, isEmbed := kids[i].(*EmbedNode); isEmbed || !kids[i].IsLeaf() {
				visit(kids[i])
				i++
				continue
			}
			end := linkGroupEnd(kids, i)
			if end == i {
				i++
				continue
			}
			url, _ := kids[i].Attr("linkURL").(string)
			if match(url) {
				runs = append(runs, kids[i:end])
				removed++
			}
			i = end
		}
	}
	visit(e.Doc)
	if removed == 0 {
		return 0
	}

	e.beginUndoGroup()
	defer e.endUndoGroup()
	for _, group := range runs {
		for _, leaf := range group {
			for _, key := range []string{"linkURL", "linkTitle"} {
				if _, has := leaf.Attrs()[key]; !has {
					continue
				}
				_ = e.applyOp(&OpSetAttr{NodeID: leaf.NodeID(), Key: key, Value: "", AuthorID: e.Author, Stamp: nextLamportTS()})
			}
		}
	}
	for _, t := range tables {
		_ = e.SetEmbedAttr(t.embed.NodeID(), tableGridAttr, t.grid)
	}
	return removed
}

// linkGroupEnd returns the index just past the link that starts at kids[i]: the
// consecutive leaves that share its destination and title, skipping empty
// runs as the Markdown writer does. It returns i when kids[i] is no link.
func linkGroupEnd(kids []Node, i int) int {
	url, _ := kids[i].Attr("linkURL").(string)
	if url == "" {
		return i
	}
	title, _ := kids[i].Attr("linkTitle").(string)
	end := i + 1
	for end < len(kids) && kids[end].IsLeaf() && !isEmbedNode(kids[end]) {
		if kids[end].Text() != "" {
			u, _ := kids[end].Attr("linkURL").(string)
			t, _ := kids[end].Attr("linkTitle").(string)
			if u != url || t != title {
				break
			}
		}
		end++
	}
	return end
}

// stripGridLinks removes the matching links from the cells of a table's grid
// attr and returns the new attr and the count; the input is left alone.
func stripGridLinks(grid map[string]any, match func(string) bool) (map[string]any, int) {
	g := decodeGrid(grid)
	n := 0
	cell := func(c *gridCell) {
		next, k := stripCellLinks(c.md, match)
		if k == 0 {
			return
		}
		n += k
		*c = normalizeCell(gridCell{md: next})
	}
	for i := range g.headers {
		cell(&g.headers[i])
	}
	for r := range g.rows {
		for i := range g.rows[r] {
			cell(&g.rows[r][i])
		}
	}
	if n == 0 {
		return nil, 0
	}
	return encodeGrid(g), n
}

var (
	cellInlineLink = regexp.MustCompile(`(!?)\[((?:[^\[\]\\]|\\.|\[[^\[\]]*\])*)\]\(\s*(<[^>]*>|[^)\s]*)(?:\s+(?:"[^"]*"|'[^']*'))?\s*\)`)
	cellAutoLink   = regexp.MustCompile(`<([A-Za-z][A-Za-z0-9+.\-]*:[^\s<>]*|[^\s<>@]+@[^\s<>]+)>`)
)

// stripCellLinks removes the matching inline links and autolinks from one
// table cell's markdown source, keeping their text, and returns the new
// source and the count. Code spans and images are left alone.
func stripCellLinks(src string, match func(string) bool) (string, int) {
	if !strings.ContainsAny(src, "[<") {
		return src, 0
	}
	masked := maskCodeSpans(src)
	type edit struct {
		from, to int
		with     string
		href     string
	}
	var edits []edit
	for _, m := range cellInlineLink.FindAllStringSubmatchIndex(masked, -1) {
		if m[3] > m[2] { // an image: "!" matched
			continue
		}
		dest := strings.TrimSuffix(strings.TrimPrefix(masked[m[6]:m[7]], "<"), ">")
		edits = append(edits, edit{m[0], m[1], src[m[4]:m[5]], dest})
	}
	for _, m := range cellAutoLink.FindAllStringSubmatchIndex(masked, -1) {
		href, label := src[m[2]:m[3]], src[m[2]:m[3]]
		if !strings.Contains(href, ":") {
			href = "mailto:" + href
		}
		edits = append(edits, edit{m[0], m[1], label, href})
	}
	// Document order, and a link inside another link's text is not a second
	// link: drop edits nested in an earlier one.
	sortEdits := func() {
		for i := 1; i < len(edits); i++ {
			for j := i; j > 0 && edits[j].from < edits[j-1].from; j-- {
				edits[j], edits[j-1] = edits[j-1], edits[j]
			}
		}
	}
	sortEdits()
	var b strings.Builder
	pos, n := 0, 0
	for _, ed := range edits {
		if ed.from < pos || !match(ed.href) {
			continue
		}
		b.WriteString(src[pos:ed.from])
		b.WriteString(ed.with)
		pos = ed.to
		n++
	}
	if n == 0 {
		return src, 0
	}
	b.WriteString(src[pos:])
	return b.String(), n
}

// maskCodeSpans returns src with the bytes inside code spans (and their
// backticks) replaced by NUL, so a link pattern never matches inside code
// but byte offsets still agree with src.
func maskCodeSpans(src string) string {
	out := []byte(src)
	for i := 0; i < len(src); {
		if src[i] != '`' {
			i++
			continue
		}
		j := i
		for j < len(src) && src[j] == '`' {
			j++
		}
		run := j - i
		closeAt := -1
		for k := j; k < len(src); {
			if src[k] != '`' {
				k++
				continue
			}
			l := k
			for l < len(src) && src[l] == '`' {
				l++
			}
			if l-k == run {
				closeAt = l
				break
			}
			k = l
		}
		if closeAt < 0 {
			i = j
			continue
		}
		for k := i; k < closeAt; k++ {
			out[k] = 0
		}
		i = closeAt
	}
	return string(out)
}

func isEmbedNode(n Node) bool { _, ok := n.(*EmbedNode); return ok }
