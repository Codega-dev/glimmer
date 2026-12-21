package docx

import (
	"encoding/xml"
	"github.com/ricochet2200/glimmer/editors"
	"strings"
)

func (w *docxWalker) start(e xml.StartElement) {
	switch e.Name.Local {
	case "p", "oMathPara", "t":
		w.startPara(e)
	case "pStyle", "numId", "ilvl", "bottom":
		w.startParaProps(e)
	case "r", "rStyle", "b", "i", "strike", "dstrike", "u", "vertAlign", "rFonts", "vanish", "webHidden":
		w.startRun(e)
	case "hyperlink", "commentRangeStart", "commentRangeEnd", "br", "cr", "tab", "noBreakHyphen", "sym":
		w.startInline(e)
	case "drawing", "docPr", "blip":
		w.startDrawing(e)
	case "del", "ins", "sectPr", "pict":
		w.startRevision(e)
	case "tbl", "tr", "tc", "gridSpan", "vMerge":
		w.startTable(e)
	default:
		// Transparent elements: sectPr/pict/del subtrees are already
		// depth-guarded above; everything else (ins, fldSimple, sdt,
		// txbxContent, math internals, unknown future markup) walks its
		// children, so content degrades to text rather than vanishing.
		// Floating textboxes flatten into the flow (position lost).
	}
}

// startPara opens body paragraphs and tracks literal text spans.
func (w *docxWalker) startPara(e xml.StartElement) {
	switch e.Name.Local {
	case "p", "oMathPara":
		if w.sectDepth > 0 || w.pictDepth > 0 {
			w.pSkip++
			return
		}
		w.paras = append(w.paras, &docxPara{})
	case "t":
		w.inText++
	}
}

// startParaProps records paragraph properties: style, numbering and borders.
func (w *docxWalker) startParaProps(e xml.StartElement) {
	switch e.Name.Local {
	case "pStyle":
		if p := w.topPara(); p != nil {
			if v, ok := xmlAttr(e, "val"); ok && p.style == "" {
				p.style = v
				// List style without numbering: infer the list rather
				// than dropping to prose. Explicit numPr (parsed later
				// or earlier in the pPr) always wins.
				if !p.hasNum {
					if ordered, ilvl, ok := styleListInfo(v, w.d.styleName[strings.ToLower(v)]); ok {
						p.hasNum = true
						p.ilvl = ilvl
						if ordered {
							p.numID = docxSynOrderedNum
						} else {
							p.numID = docxSynBulletNum
						}
					}
				}
			}
		}
	case "numId":
		if p := w.topPara(); p != nil {
			p.numID = xmlAttrInt(e, "val")
			p.hasNum = true
		}
	case "ilvl":
		if p := w.topPara(); p != nil {
			p.ilvl = xmlAttrInt(e, "val")
		}
	case "bottom":
		// A bottom border on a body paragraph marks the writer's thematic
		// break. Table and cell borders never reach here: they sit under
		// w:tbl / w:tc, and len(cells) > 0 while inside one.
		if p := w.topPara(); p != nil && len(w.cells) == 0 && len(w.tables) == 0 {
			p.borderedBottom = true
		}
	}
}

// startRun opens runs and records run properties: bold, italic,
// strike, underline and code faces.
func (w *docxWalker) startRun(e xml.StartElement) {
	switch e.Name.Local {
	case "r":
		if w.sectDepth > 0 || w.pictDepth > 0 {
			return
		}
		if w.topPara() == nil {
			return
		}
		w.run = &docxRun{}
		if len(w.links) > 0 {
			w.run.link = w.links[len(w.links)-1]
		}
		if len(w.commentIDs) > 0 {
			w.run.comments = append([]string(nil), w.commentIDs...)
		}
		if len(w.revStack) > 0 {
			top := w.revStack[len(w.revStack)-1]
			w.run.suggest = top.kind
			w.run.suggestBy = top.author
			w.run.suggestAt = top.at
		}
		w.runSkip = false
		w.inRun++
	case "rStyle":
		// Word's Strong/Emphasis character styles carry semantics even
		// though paragraph-default run props are otherwise ignored.
		if w.run != nil {
			if v, ok := xmlAttr(e, "val"); ok {
				switch strings.ToLower(v) {
				case "strong":
					w.run.bold = true
				case "emphasis":
					w.run.italic = true
				}
			}
		}
	case "b":
		if w.run != nil && docxOnOff(e) {
			w.run.bold = true
		}
	case "i":
		if w.run != nil && docxOnOff(e) {
			w.run.italic = true
		}
	case "strike", "dstrike":
		if w.run != nil && docxOnOff(e) {
			w.run.strike = true
		}
	case "u":
		if w.run != nil {
			if v, ok := xmlAttr(e, "val"); !ok || !strings.EqualFold(v, "none") {
				w.run.underline = true
			}
		}
	case "vertAlign":
		// Subscript/superscript have no tree model: text kept, mark
		// dropped (no tree model).
	case "rFonts":
		if w.run != nil {
			if v, ok := xmlAttr(e, "ascii"); ok && docxMonoFace(v) {
				w.run.code = true
			} else if v, ok := xmlAttr(e, "hAnsi"); ok && docxMonoFace(v) {
				w.run.code = true
			}
		}
	case "vanish", "webHidden":
		w.runSkip = true
	}
}

// startInline tracks links, comment ranges and literal breaks, tabs and hyphens.
func (w *docxWalker) startInline(e xml.StartElement) {
	switch e.Name.Local {
	case "hyperlink":
		target := ""
		if id, ok := xmlAttr(e, "id"); ok {
			if rel, ok := w.d.rels[id]; ok && rel.external &&
				strings.HasSuffix(strings.ToLower(rel.typ), "/hyperlink") {
				target = rel.target
			}
		}
		w.links = append(w.links, target)
	case "commentRangeStart":
		if id, ok := xmlAttr(e, "id"); ok {
			w.commentIDs = append(w.commentIDs, id)
		}
	case "commentRangeEnd":
		if id, ok := xmlAttr(e, "id"); ok {
			for i := len(w.commentIDs) - 1; i >= 0; i-- {
				if w.commentIDs[i] == id {
					w.commentIDs = append(w.commentIDs[:i], w.commentIDs[i+1:]...)
					break
				}
			}
		}
	case "br":
		// Only a textWrapping break — the default when w:type is absent;
		// any w:clear value is ignored — has a line position. Page and
		// column breaks stay a space, matching the markdown front-end's
		// collapse (pinned normalization).
		if typ, ok := xmlAttr(e, "type"); ok && !strings.EqualFold(typ, "textWrapping") {
			if w.run != nil {
				w.run.text += " "
			}
			break
		}
		w.splitRunAtBreak()
	case "cr":
		// A carriage return is a line break with no type.
		w.splitRunAtBreak()
	case "tab":
		if w.run != nil {
			w.run.text += "\t"
		}
	case "noBreakHyphen":
		if w.run != nil {
			w.run.text += "‐"
		}
	case "sym":
		// Symbol-font glyphs have no portable spelling: dropped.
	}
}

// splitRunAtBreak ends the open run at a line break: the text before it
// stays one run, the break run carries the run's suggestion stamps and
// comment marks, and the text after continues in a run with the same
// properties. A break outside an open, visible run is ignored, and a
// vanished run drops its break with it (the run never reaches the tree).
func (w *docxWalker) splitRunAtBreak() {
	if w.run == nil || w.runSkip || w.topPara() == nil ||
		w.sectDepth > 0 || w.pictDepth > 0 {
		return
	}
	cur := w.run
	p := w.topPara()
	if cur.text != "" || cur.imageURL != "" {
		p.runs = append(p.runs, *cur)
	}
	p.runs = append(p.runs, docxRun{
		brk:       true,
		suggest:   cur.suggest,
		suggestBy: cur.suggestBy,
		suggestAt: cur.suggestAt,
		comments:  cur.comments,
	})
	next := *cur
	next.text = ""
	next.imageURL = ""
	next.imageAlt = ""
	w.run = &next
}

// startDrawing tracks drawing state: the blip reference and its alt text.
func (w *docxWalker) startDrawing(e xml.StartElement) {
	switch e.Name.Local {
	case "drawing":
		w.inDrawing++
		w.drawingBlip = ""
		w.drawingAlt = ""
	case "docPr":
		if w.inDrawing > 0 {
			if v, ok := xmlAttr(e, "descr"); ok && v != "" {
				w.drawingAlt = v
			} else if v, ok := xmlAttr(e, "name"); ok {
				w.drawingAlt = v
			}
		}
	case "blip":
		if w.inDrawing > 0 {
			if id, ok := xmlAttr(e, "embed"); ok {
				w.drawingBlip = id
			}
		}
	}
}

// startRevision tracks tracked changes and skips section properties and VML.
func (w *docxWalker) startRevision(e xml.StartElement) {
	switch e.Name.Local {
	case "del":
		w.revStack = append(w.revStack, docxRevisionMark(e, editors.SuggestDel))
	case "ins":
		w.revStack = append(w.revStack, docxRevisionMark(e, editors.SuggestIns))
	case "sectPr":
		w.sectDepth++
	case "pict":
		w.pictDepth++
	}
}

// startTable opens tables, rows and cells outside nested tables.
func (w *docxWalker) startTable(e xml.StartElement) {
	switch e.Name.Local {
	case "tbl":
		if w.sectDepth > 0 || w.pictDepth > 0 {
			return
		}
		if len(w.tables) > 0 {
			// Nested table: flatten its paragraphs into the parent cell.
			w.nestedDepth++
			return
		}
		w.tables = append(w.tables, &docxTable{})
	case "tr":
		if w.sectDepth > 0 || w.pictDepth > 0 {
			return
		}
		if len(w.tables) > 0 && w.nestedDepth == 0 {
			tbl := w.tables[len(w.tables)-1]
			tbl.rows = append(tbl.rows, nil)
		}
	case "tc":
		if w.sectDepth > 0 || w.pictDepth > 0 {
			return
		}
		if len(w.tables) > 0 && w.nestedDepth == 0 {
			tbl := w.tables[len(w.tables)-1]
			if len(tbl.rows) == 0 {
				tbl.rows = append(tbl.rows, nil)
			}
			cell := &docxCell{span: 1}
			row := tbl.rows[len(tbl.rows)-1]
			tbl.rows[len(tbl.rows)-1] = append(row, cell)
			w.cells = append(w.cells, cell)
		}
	case "gridSpan":
		if cell := w.curCell(); cell != nil {
			if v := xmlAttrInt(e, "val"); v > 1 {
				cell.span = v
			}
		}
	case "vMerge":
		if cell := w.curCell(); cell != nil {
			if v, ok := xmlAttr(e, "val"); !ok || !strings.EqualFold(v, "restart") {
				cell.mergeAway = true
			}
		}
	}
}
func (w *docxWalker) curCell() *docxCell {
	// Markers inside a nested (flattened) table must not leak onto the
	// outer cell: nested tables contribute paragraphs only.
	if len(w.cells) == 0 || w.nestedDepth > 0 {
		return nil
	}
	return w.cells[len(w.cells)-1]
}
func (w *docxWalker) end(e xml.EndElement) {
	switch e.Name.Local {
	case "p", "oMathPara":
		if w.pSkip > 0 {
			w.pSkip--
			break
		}
		if len(w.paras) > 0 {
			done := w.paras[len(w.paras)-1]
			w.paras = w.paras[:len(w.paras)-1]
			*w.container() = append(*w.container(), done)
		}
	case "t":
		if w.inText > 0 {
			w.inText--
		}
	case "r":
		if w.inRun > 0 {
			w.inRun--
			if w.run != nil && !w.runSkip {
				if (w.run.text != "" || w.run.imageURL != "") && w.inDrawing == 0 {
					if p := w.topPara(); p != nil {
						p.runs = append(p.runs, *w.run)
					}
				}
			}
			w.run = nil
			w.runSkip = false
		}
	case "hyperlink":
		if len(w.links) > 0 {
			w.links = w.links[:len(w.links)-1]
		}
	case "drawing":
		if w.inDrawing > 0 {
			w.inDrawing--
			if w.inDrawing == 0 && w.drawingBlip != "" && w.run != nil {
				if rel, ok := w.d.rels[w.drawingBlip]; ok &&
					strings.HasSuffix(strings.ToLower(rel.typ), "/image") {
					// Rel targets resolve against word/ (the rels part
					// lives in word/_rels); bare filenames live in media/.
					target := rel.target
					if !strings.HasPrefix(target, "word/") && !strings.HasPrefix(target, "/") {
						if strings.Contains(target, "/") {
							target = "word/" + target
						} else {
							target = "word/media/" + target
						}
					}
					target = strings.TrimPrefix(target, "/")
					w.run.imageURL = target
					w.run.imageAlt = w.drawingAlt
				}
			}
		}
	case "del", "ins":
		want := editors.SuggestDel
		if e.Name.Local == "ins" {
			want = editors.SuggestIns
		}
		for i := len(w.revStack) - 1; i >= 0; i-- {
			if w.revStack[i].kind == want {
				w.revStack = append(w.revStack[:i], w.revStack[i+1:]...)
				break
			}
		}
	case "sectPr":
		if w.sectDepth > 0 {
			w.sectDepth--
		}
	case "pict":
		if w.pictDepth > 0 {
			w.pictDepth--
		}
	case "tbl":
		if len(w.tables) > 0 {
			if w.nestedDepth > 0 {
				w.nestedDepth--
				break
			}
			tbl := w.tables[len(w.tables)-1]
			w.tables = w.tables[:len(w.tables)-1]
			*w.container() = append(*w.container(), &docxPara{table: tbl})
		}
	case "tc":
		if len(w.cells) > 0 && w.nestedDepth == 0 {
			w.cells = w.cells[:len(w.cells)-1]
		}
	}
}
func (w *docxWalker) chars(s string) {
	// Only w:t/m:t content counts: inter-element whitespace (pretty
	// printers, hand edits) never becomes run text.
	if w.inText == 0 || w.run == nil {
		return
	}
	if w.sectDepth > 0 || w.pictDepth > 0 {
		return
	}
	w.run.text += s
}

// --- tree building ---
// finish converts walked paragraphs and tables into a DocNode.
func (w *docxWalker) finish() editors.Node {
	doc := editors.NewDocNode()
	for _, b := range dropSnapshotPreviews(w.blocksOf(w.body)) {
		doc.AppendChild(b)
	}
	if len(doc.Children()) == 0 {
		para := editors.NewParagraphNode()
		para.AppendChild(editors.NewTextRunNode(""))
		doc.AppendChild(para)
	}
	return doc
}
