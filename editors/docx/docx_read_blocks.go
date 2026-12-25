package docx

import (
	"github.com/ricochet2200/glimmer/editors"
	"sort"
	"strconv"
	"strings"
)

// dropSnapshotPreviews removes save-time preview drawings whose live
// fence follows immediately: Word showed the pixels, the host re-queries
// the binding, so the drawing would only duplicate the live embed.
// A preview whose fence did not materialize (no builder registered —
// the fence reads as a code block) is kept as the reader's only visual.
func dropSnapshotPreviews(blocks []editors.Node) []editors.Node {
	out := blocks[:0]
	for i, b := range blocks {
		alt, ok := loneSnapshotAlt(b)
		if !ok {
			out = append(out, b)
			continue
		}
		if i+1 < len(blocks) && isLiveFenceFor(blocks[i+1], alt) {
			continue
		}
		out = append(out, b)
	}
	return out
}

// loneSnapshotAlt reports the live-fence marker when b is a paragraph
// holding exactly one image embed painted from a fence snapshot.
func loneSnapshotAlt(b editors.Node) (string, bool) {
	para, ok := b.(*editors.ParagraphNode)
	if !ok {
		return "", false
	}
	kids := para.Children()
	if len(kids) != 1 {
		return "", false
	}
	eb, ok := kids[0].(*editors.EmbedNode)
	if !ok || eb.Kind() != "image" {
		return "", false
	}
	alt, _ := eb.Attr("alt").(string)
	if !strings.HasPrefix(alt, "live-fence:") {
		return "", false
	}
	return alt, true
}

// isLiveFenceFor reports whether b is a paragraph holding exactly one
// live fence embed whose registry key matches the snapshot marker.
func isLiveFenceFor(b editors.Node, marker string) bool {
	para, ok := b.(*editors.ParagraphNode)
	if !ok {
		return false
	}
	kids := para.Children()
	if len(kids) != 1 {
		return false
	}
	eb, ok := kids[0].(*editors.EmbedNode)
	if !ok || eb.Kind() != "fence" || eb.Renderer == nil {
		return false
	}
	info, _ := eb.Attr(editors.FenceInfoAttr).(string)
	return liveFenceMarker(info) == marker
}

// commentThreads builds the comment store: one thread per comments.xml
// entry with range marks, anchored by quotes against the finished tree;
// entries without ranges become orphan threads (text retained, location
// unknown). IDs sort numerically when possible for deterministic order.
// Nil when the file has no comment entries.
func (d *docxRead) commentThreads(entries map[string]docxComment, doc editors.Node) *editors.CommentStore {
	if len(entries) == 0 {
		return nil
	}
	ids := make([]string, 0, len(entries))
	for id := range entries {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		ai, aerr := strconv.Atoi(ids[i])
		bi, berr := strconv.Atoi(ids[j])
		if aerr == nil && berr == nil {
			return ai < bi
		}
		return ids[i] < ids[j]
	})
	store := editors.NewCommentStore()
	for _, id := range ids {
		e := entries[id]
		anchor := editors.CommentAnchor{}
		if leaves := d.commentLeaves[id]; len(leaves) > 0 {
			first, last := leaves[0], leaves[len(leaves)-1]
			end := editors.Position{NodeID: last, Offset: 0}
			if n := editors.FindNode(doc, last); n != nil {
				end.Offset = n.RuneCount()
			}
			anchor = editors.AnchorForRange(doc, editors.Range{
				Anchor: editors.Position{NodeID: first, Offset: 0},
				Focus:  end,
			})
		}
		th := store.Add(anchor, e.author, e.text)
		th.At = e.at
	}
	return store
}

// blocksOf groups a paragraph run into blocks: lists become a forest,
// consecutive Quote/Code styles group, the rest map one-to-one.
func (w *docxWalker) blocksOf(paras []*docxPara) []editors.Node {
	var out []editors.Node
	flush := func(group []*docxPara, kind string) {
		switch {
		case kind == "list":
			out = append(out, w.listForest(group)...)
		case kind == "quote":
			bq := editors.NewBlockquoteNode()
			for _, p := range group {
				bq.AppendChild(w.textPara(p))
			}
			out = append(out, bq)
		case kind == "code" || strings.HasPrefix(kind, "code\x00"):
			info := strings.TrimPrefix(kind, "code\x00")
			var lines []string
			for _, p := range group {
				lines = append(lines, w.plainText(p))
			}
			body := strings.Join(lines, "\n")
			// A fenced block whose info names a registered embed reads
			// back as that live embed — the same rule the markdown
			// front-end applies — so docx carries bindings, not just
			// source text. Unregistered infos stay code blocks.
			if eb := editors.NewFenceEmbed(info, body); eb != nil {
				para := editors.NewParagraphNode()
				para.AppendChild(eb)
				out = append(out, para)
				break
			}
			out = append(out, editors.NewCodeBlockNode(body, info))
		default:
			for _, p := range group {
				out = append(out, w.textPara(p))
			}
		}
	}
	var group []*docxPara
	kind := ""
	groupKind := func(p *docxPara) string {
		if p.table != nil {
			return "table"
		}
		if p.hasNum {
			return "list"
		}
		switch w.d.styleRole(p.style) {
		case "quote":
			return "quote"
		case "code":
			// Adjacent code in different languages stays split.
			return "code\x00" + w.d.styleCodeInfo(p.style)
		}
		return "para"
	}
	for _, p := range paras {
		k := groupKind(p)
		// A list run breaks when numbering changes identity: same-ilvl
		// items with a different numId start a sibling list.
		if len(group) > 0 && (k != kind || (k == "list" && p.numID != group[len(group)-1].numID && p.ilvl == group[len(group)-1].ilvl)) {
			flush(group, kind)
			group = nil
		}
		kind = k
		group = append(group, p)
	}
	if len(group) > 0 {
		flush(group, kind)
	}
	return out
}

// textPara maps one parsed paragraph to a tree node: headings, thematic
// breaks, tables pass through, everything else is prose.
func (w *docxWalker) textPara(p *docxPara) editors.Node {
	if p.table != nil {
		return w.tableNode(p.table)
	}
	if role := w.d.styleRole(p.style); strings.HasPrefix(role, "h") && len(role) == 2 {
		para := editors.NewParagraphNode()
		para.SetAttr("headerLevel", int(role[1]-'0'))
		w.appendRuns(para, p.runs)
		editors.EnsureNonEmptyPara(para)
		return para
	}
	if len(p.runs) == 0 && p.borderedBottom {
		return editors.NewThematicBreakNode()
	}
	para := editors.NewParagraphNode()
	w.appendRuns(para, p.runs)
	editors.EnsureNonEmptyPara(para)
	return para
}

// appendRuns converts walked runs to tree leaves, recording leaf IDs per
// open comment range for anchor building once the tree completes.
func (w *docxWalker) appendRuns(para *editors.ParagraphNode, runs []docxRun) {
	for _, r := range runs {
		if r.imageURL != "" {
			eb := w.d.flav.NewImageEmbed(r.imageURL, r.imageAlt)
			if r.suggest == editors.SuggestIns || r.suggest == editors.SuggestDel {
				eb.SetAttr(editors.SuggestAttr, r.suggest)
				if r.suggestBy != "" {
					eb.SetAttr(editors.SuggestByAttr, r.suggestBy)
				}
				if r.suggestAt != 0 {
					eb.SetAttr(editors.SuggestAtAttr, r.suggestAt)
				}
			}
			para.AppendChild(eb)
			w.markCommentLeaves(r.comments, eb.NodeID())
			continue
		}
		if r.brk {
			// A break leaf carries suggestion stamps and comment marks
			// like any other leaf, but never link or mark attrs: it has
			// no text of its own to carry them.
			hb := editors.NewHardBreakNode()
			if r.suggest == editors.SuggestIns || r.suggest == editors.SuggestDel {
				hb.SetAttr(editors.SuggestAttr, r.suggest)
				if r.suggestBy != "" {
					hb.SetAttr(editors.SuggestByAttr, r.suggestBy)
				}
				if r.suggestAt != 0 {
					hb.SetAttr(editors.SuggestAtAttr, r.suggestAt)
				}
			}
			para.AppendChild(hb)
			w.markCommentLeaves(r.comments, hb.NodeID())
			continue
		}
		if r.text == "" {
			continue
		}
		leaf := editors.NewTextRunNode(r.text)
		if r.bold {
			leaf.SetAttr("bold", true)
		}
		if r.italic {
			leaf.SetAttr("italic", true)
		}
		if r.strike {
			leaf.SetAttr("strike", true)
		}
		if r.underline {
			leaf.SetAttr("underline", true)
		}
		if r.code {
			leaf.SetAttr("code", true)
		}
		if r.link != "" {
			leaf.SetAttr("linkURL", r.link)
			leaf.SetAttr("underline", true)
		}
		if r.suggest == editors.SuggestIns || r.suggest == editors.SuggestDel {
			leaf.SetAttr(editors.SuggestAttr, r.suggest)
			if r.suggestBy != "" {
				leaf.SetAttr(editors.SuggestByAttr, r.suggestBy)
			}
			if r.suggestAt != 0 {
				leaf.SetAttr(editors.SuggestAtAttr, r.suggestAt)
			}
		}
		para.AppendChild(leaf)
		w.markCommentLeaves(r.comments, leaf.NodeID())
	}
	// Every break needs a text run on each side; empty runs pad breaks at
	// the paragraph edges and between adjacent breaks.
	editors.EnsureHardBreakRuns(para)
}

// markCommentLeaves records a leaf under every open comment range ID.
func (w *docxWalker) markCommentLeaves(ids []string, leafID string) {
	if len(ids) == 0 {
		return
	}
	if w.d.commentLeaves == nil {
		w.d.commentLeaves = map[string][]string{}
	}
	for _, id := range ids {
		w.d.commentLeaves[id] = append(w.d.commentLeaves[id], leafID)
	}
}

// plainText concatenates a paragraph's run texts (links included, images
// dropped — code lines are text).
func (w *docxWalker) plainText(p *docxPara) string {
	var b strings.Builder
	for _, r := range p.runs {
		b.WriteString(r.text)
	}
	return b.String()
}

// stripTaskPrefix lifts the writer's checklist glyphs back to task state.
func stripTaskPrefix(runs []docxRun) (task string, rest []docxRun) {
	if len(runs) == 0 {
		return "", runs
	}
	for _, glyph := range []struct {
		mark, state string
	}{{docxTaskChecked, "checked"}, {docxTaskUnchecked, "unchecked"}} {
		if strings.HasPrefix(runs[0].text, glyph.mark) {
			runs[0].text = strings.TrimPrefix(runs[0].text, glyph.mark)
			if runs[0].text == "" && runs[0].link == "" && runs[0].imageURL == "" {
				runs = runs[1:]
			}
			return glyph.state, runs
		}
	}
	return "", runs
}

// listForest builds nested ListNodes from consecutive numbered paragraphs.
// A numId change at the landing level starts a sibling list — without
// this, a list after a nested sublist would merge into the outer list
// (renumbering ordered items across the boundary).
func (w *docxWalker) listForest(items []*docxPara) []editors.Node {
	type frame struct {
		list  *editors.ListNode
		ilvl  int
		numID int
	}
	var out []editors.Node
	var stack []frame
	lastItem := func() *editors.ListItemNode {
		if len(stack) == 0 {
			return nil
		}
		kids := stack[len(stack)-1].list.Children()
		if len(kids) == 0 {
			return nil
		}
		li, _ := kids[len(kids)-1].(*editors.ListItemNode)
		return li
	}
	for _, p := range items {
		ordered, start := w.d.docxNumOrdered(p.numID, p.ilvl)
		for len(stack) > 0 && stack[len(stack)-1].ilvl > p.ilvl {
			stack = stack[:len(stack)-1]
		}
		// Same level, different list: close the old one first. The
		// ordered check is belt-and-braces (one num implies one
		// format, but foreign numbering is only heuristically read).
		if len(stack) > 0 && stack[len(stack)-1].ilvl == p.ilvl &&
			(stack[len(stack)-1].numID != p.numID || stack[len(stack)-1].list.Ordered() != ordered) {
			stack = stack[:len(stack)-1]
		}
		if len(stack) == 0 || stack[len(stack)-1].ilvl < p.ilvl {
			l := editors.NewListNode(ordered)
			if ordered {
				l.SetAttr("start", start)
			}
			l.SetAttr("tight", true)
			if len(stack) == 0 {
				out = append(out, l)
			} else if li := lastItem(); li != nil {
				li.AppendChild(l)
			} else {
				out = append(out, l)
			}
			stack = append(stack, frame{list: l, ilvl: p.ilvl, numID: p.numID})
		}
		li := editors.NewListItemNode()
		task, rest := stripTaskPrefix(append([]docxRun(nil), p.runs...))
		if task != "" {
			li.SetAttr("task", task)
		}
		para := editors.NewParagraphNode()
		w.appendRuns(para, rest)
		editors.EnsureNonEmptyPara(para)
		li.AppendChild(para)
		stack[len(stack)-1].list.AppendChild(li)
	}
	return out
}

// tableNode converts a walked table into a table embed paragraph.
// Merge-away (vMerge continuation) cells fold their text into the nearest
// primary cell above in the same cell index (vertical merges only —
// gridSpan needs no continuation cells); spanned columns pad to the max
// width; nested tables never reach here (flattened at walk time).
func (w *docxWalker) tableNode(tbl *docxTable) editors.Node {
	type rawCell struct {
		plain, md string
		away      bool
	}
	para := editors.NewParagraphNode()
	var rawRows [][]rawCell
	for _, row := range tbl.rows {
		var cells []rawCell
		for _, c := range row {
			plain, md := w.cellContent(c)
			if md == plain {
				md = ""
			}
			cells = append(cells, rawCell{plain: plain, md: md, away: c.mergeAway})
		}
		rawRows = append(rawRows, cells)
	}
	maxCols := 0
	for _, cells := range rawRows {
		n := 0
		for _, c := range cells {
			if !c.away {
				n++
			}
		}
		if n > maxCols {
			maxCols = n
		}
	}
	if maxCols == 0 {
		para.AppendChild(editors.NewTextRunNode(""))
		return para
	}
	// Resolve rows top-down so primaries exist before continuations fold.
	// Word tables mark no header row: the first row reads as headers,
	// matching what the writer emits. A continuation folds into its row's
	// running cell when one precedes it, else into the nearest primary
	// above in the same cell index, else keeps its text in its own cell
	// rather than losing it.
	var headers []editors.TableCell
	var rows [][]editors.TableCell
	above := [][]editors.TableCell{} // resolved primary rows above (headers first)
	resolve := func(cells []rawCell) []editors.TableCell {
		out := []editors.TableCell{}
		for i, c := range cells {
			if c.away {
				if len(out) > 0 {
					last := len(out) - 1
					out[last] = editors.TableCell{Plain: joinCellText(out[last].Plain, c.plain)}
					continue
				}
				folded := false
				for r := len(above) - 1; r >= 0 && !folded; r-- {
					if i < len(above[r]) {
						above[r][i] = editors.TableCell{Plain: joinCellText(above[r][i].Plain, c.plain)}
						folded = true
					}
				}
				if !folded && c.plain != "" {
					out = append(out, editors.TableCell{Plain: c.plain})
				}
				continue
			}
			out = append(out, editors.TableCell{Plain: c.plain, MD: c.md})
		}
		for len(out) < maxCols {
			out = append(out, editors.TableCell{})
		}
		return out
	}
	for ri, cells := range rawRows {
		resolved := resolve(cells)
		if ri == 0 {
			headers = resolved
		} else {
			rows = append(rows, resolved)
		}
		above = append(above, resolved)
	}
	para.AppendChild(editors.NewTableEmbedCells(headers, rows))
	return para
}

// joinCellText folds merged-away text onto a cell with a space when both
// sides are non-empty.
func joinCellText(a, b string) string {
	if a == "" {
		return b
	}
	if b == "" {
		return a
	}
	return a + " " + b
}

// cellContent renders one cell's paragraphs to plain text and markdown.
func (w *docxWalker) cellContent(c *docxCell) (plain, md string) {
	tmp := editors.NewDocNode()
	for _, b := range w.blocksOf(c.paras) {
		tmp.AppendChild(b)
	}
	var pb strings.Builder
	for _, leaf := range editors.LeavesInOrder(tmp) {
		if _, ok := leaf.(*editors.EmbedNode); !ok {
			pb.WriteString(leaf.Text())
		}
	}
	plain = pb.String()
	// A cell's markdown marks a line break <br>, the grid's cell line
	// marker: serialising the HardBreakNode would write the markdown hard
	// break (`\` + newline), which normalizeCell turns into a literal
	// backslash plus <br>. The raw embed is the leaf a cell's <br> parses
	// to, so the cell's source round-trips through the grid unchanged.
	replaceBreaksWithCellBreaks(tmp)
	// The grid cannot hold a tracked change, so a cell takes the text of both
	// sides; markdown on its own would leave the insertions out.
	for _, leaf := range editors.LeavesInOrder(tmp) {
		if leaf.Attr(editors.SuggestAttr) != nil {
			leaf.SetAttr(editors.SuggestAttr, nil)
		}
	}
	md = editors.MarkdownFlavor{}.Serialize(tmp)
	if md == plain {
		md = ""
	}
	// A blank markdown cell still needs its plain text (whitespace-only
	// cells serialize empty).
	if md == "" {
		return plain, ""
	}
	return plain, md
}

// replaceBreaksWithCellBreaks swaps every HardBreakNode in n for the raw
// <br> embed a cell's markdown line break parses to: cell source carries
// <br>, never the paragraph hard-break spelling.
func replaceBreaksWithCellBreaks(n editors.Node) {
	kids := n.Children()
	changed := false
	for i, kid := range kids {
		if _, ok := kid.(*editors.HardBreakNode); ok {
			kids[i] = editors.NewRawEmbed("html", "<br>")
			changed = true
			continue
		}
		replaceBreaksWithCellBreaks(kid)
	}
	if changed {
		n.SetChildren(kids)
	}
}
