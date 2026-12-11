package docx

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"github.com/ricochet2200/glimmer/editors"
	"io"
	"strings"
)

// docxPara is one parsed paragraph: style, numbering, and runs. table
// carries a whole table (emitted at </w:tbl>); runs is nil then.
type docxPara struct {
	style          string
	numID, ilvl    int
	hasNum         bool
	borderedBottom bool
	runs           []docxRun
	table          *docxTable
}

// docxCell accumulates one table cell's paragraphs plus merge markers.
type docxCell struct {
	paras     []*docxPara
	span      int
	mergeAway bool
}

// docxTable accumulates rows of cells; nested tables flatten into the
// parent cell (see nestedDepth).
type docxTable struct {
	rows [][]*docxCell
}

// docxWalker holds the walk state for document.xml. Paragraph and cell
// contexts stack: floating content (textboxes, content controls) nests
// w:p inside w:p, and nested tables flatten their paragraphs into the
// parent cell.
type docxWalker struct {
	d *docxRead

	body  []*docxPara
	paras []*docxPara // open paragraph stack; top collects runs
	// pSkip counts <w:p> starts swallowed by a skip guard (del/sectPr/
	// pict): their ends must not pop a real paragraph.
	pSkip int

	run     *docxRun
	inText  int  // inside w:t/m:t: only then is character data content
	runSkip bool // inside vanish/webHidden: drop the run

	links []string // hyperlink target stack

	// commentIDs is the stack of open comment-range IDs; runs inherit a
	// copy. End markers pop the most recent matching start, so nesting
	// and (degenerate) crossing stay balanced.
	commentIDs []string
	// commentLeaves records tree leaf IDs per comment ID for anchor
	// building after the tree completes.
	commentLeaves map[string][]string

	sectDepth int // inside w:sectPr: skip everything
	pictDepth int // inside w:pict (VML): skip everything

	// revStack tracks open w:ins/w:del revision markers; runs inherit the
	// top as suggestion marks (deleted text is kept, not dropped).
	revStack []docxRevision

	tables      []*docxTable
	cells       []*docxCell // open cell stack; top collects paragraphs
	nestedDepth int         // nested w:tbl inside a cell: flatten

	inRun     int
	inDrawing int
	// drawingBlip/drawingAlt collect the image reference while walking a
	// drawing subtree; attached to the open run at </w:drawing>.
	drawingBlip string
	drawingAlt  string
}

// monoFonts maps a run to code when Word's theme fonts name monospace.
func docxMonoFace(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "consolas", "courier", "courier new", "couriernew", "monospace",
		"menlo", "monaco", "roboto mono", "cascadia mono", "firacode",
		"firacode nerd font", "jetbrains mono", "sourcemixed", "ui-monospace":
		return true
	}
	return false
}
func (d *docxRead) parseDocument(data []byte) (editors.Node, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = false
	w := &docxWalker{d: d}
	if err := w.walk(dec); err != nil {
		return nil, err
	}
	return w.finish(), nil
}
func (w *docxWalker) walk(dec *xml.Decoder) error {
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("docx: document.xml: %v", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			w.start(t)
		case xml.EndElement:
			w.end(t)
		case xml.CharData:
			w.chars(string(t))
		}
	}
}

// container returns the paragraph list the next <w:p> belongs to: the
// innermost open cell's, or the body.
func (w *docxWalker) container() *[]*docxPara {
	if len(w.cells) > 0 {
		return &w.cells[len(w.cells)-1].paras
	}
	return &w.body
}

// topPara is the paragraph currently collecting runs, or nil.
func (w *docxWalker) topPara() *docxPara {
	if len(w.paras) == 0 {
		return nil
	}
	return w.paras[len(w.paras)-1]
}
