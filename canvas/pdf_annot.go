package canvas

import (
	"bytes"
	"fmt"
	"image"
	"sort"
	"strings"
)

// Annotator is the optional extension of a Surface that can carry document
// structure beside the pixels: links, named places and an outline. Only the
// PDF surface implements it, so a widget asks for it with a type assertion
// and draws the same everywhere else.
//
// Every position is in the surface's own coordinates, as a draw is, and moves
// with the content when a layer is composited or scaled.
//
// **invariant:** an annotation paints nothing.
type Annotator interface {
	// LinkURL makes r follow a web address. A character an address cannot hold
	// is percent-encoded; the caller decides which schemes to allow.
	LinkURL(r image.Rectangle, url string)
	// LinkDest makes r go to the place named by a Dest call on any page. A
	// name no page declares makes no link.
	LinkDest(r image.Rectangle, name string)
	// Dest names the place at p. The first page to use a name keeps it.
	Dest(name string, p image.Point)
	// Bookmark adds an outline entry that goes to p. level 1 is the top; a
	// level deeper than its predecessor's child becomes that child.
	Bookmark(level int, title string, p image.Point)
}

var _ Annotator = (*PDFSurface)(nil)

// LinkURL implements Annotator.
func (s *PDFSurface) LinkURL(r image.Rectangle, url string) {
	if r = r.Intersect(s.clip); !r.Empty() && strings.TrimSpace(url) != "" {
		s.add(pdfOp{kind: opLinkURL, rect: r, text: asciiURL(url)})
	}
}

// LinkDest implements Annotator.
func (s *PDFSurface) LinkDest(r image.Rectangle, name string) {
	if r = r.Intersect(s.clip); !r.Empty() && name != "" {
		s.add(pdfOp{kind: opLinkDest, rect: r, text: name})
	}
}

// Dest implements Annotator.
func (s *PDFSurface) Dest(name string, p image.Point) {
	if name != "" {
		s.add(pdfOp{kind: opDest, atX: float64(p.X), atY: float64(p.Y), text: name})
	}
}

// Bookmark implements Annotator.
func (s *PDFSurface) Bookmark(level int, title string, p image.Point) {
	if title = strings.Join(strings.Fields(title), " "); title != "" {
		s.add(pdfOp{kind: opBookmark, atX: float64(p.X), atY: float64(p.Y), text: title, level: max(level, 1)})
	}
}

// pdfLink is one link of a finished page, in points.
type pdfLink struct {
	x0, y0, x1, y1 float64
	target         string
	web            bool
}

// pdfPlace is a point on a page, in points.
type pdfPlace struct {
	page int
	x, y float64
}

// pdfBookmark is one outline entry in document order.
type pdfBookmark struct {
	level int
	title string
	at    pdfPlace
}

// annotate files one annotation op of page under the document.
func (s *pdfSerializer) annotate(out *pdfPage, page int, op pdfOp) {
	place := pdfPlace{page: page, x: s.X(op.atX), y: s.Y(op.atY)}
	switch op.kind {
	case opDest:
		if _, taken := s.doc.dests[op.text]; !taken {
			s.doc.dests[op.text] = place
		}
	case opBookmark:
		s.doc.outline = append(s.doc.outline, pdfBookmark{level: op.level, title: op.text, at: place})
	case opLinkURL, opLinkDest:
		r := op.rect
		for _, c := range op.clips {
			if c.path == nil {
				r = r.Intersect(c.rect)
			}
		}
		if r.Empty() {
			return
		}
		out.links = append(out.links, pdfLink{
			x0: s.X(float64(r.Min.X)), y0: s.Y(float64(r.Max.Y)),
			x1: s.X(float64(r.Max.X)), y1: s.Y(float64(r.Min.Y)),
			target: op.text, web: op.kind == opLinkURL,
		})
	}
}

// asciiURL is url as the format wants a web address, in 7-bit ASCII: a space,
// a control character, a character RFC 3986 leaves out or a byte above 127 is
// percent-encoded. What is already encoded stays.
func asciiURL(url string) string {
	var b strings.Builder
	for _, c := range []byte(strings.TrimSpace(url)) {
		if c <= ' ' || c > '~' || strings.IndexByte("\"<>\\^`{|}", c) >= 0 {
			fmt.Fprintf(&b, "%%%02X", c)
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}

// linkObjects returns the annotation dictionary of each usable link of a
// sheet.
func (d *PDFDocument) linkObjects(sh *pdfPage) []string {
	var out []string
	for _, l := range sh.links {
		action := ""
		if l.web {
			action = "/A << /S /URI /URI " + PDFTextString(l.target) + " >>"
		} else if _, ok := d.dests[l.target]; ok {
			action = "/Dest " + pdfNameString(l.target)
		} else {
			continue
		}
		out = append(out, fmt.Sprintf("<< /Type /Annot /Subtype /Link /Border [0 0 0] /F 4 /Rect [%s %s %s %s] %s >>\n",
			pdfNum(l.x0), pdfNum(l.y0), pdfNum(l.x1), pdfNum(l.y1), action))
	}
	return out
}

// pdfNameString writes a destination name as a byte string: hex, so any
// name is safe and the name tree sorts by the bytes it shows.
func pdfNameString(name string) string { return fmt.Sprintf("<%X>", name) }

// namesObject is the catalog's name tree of places, sorted by name as the
// format requires.
func (d *PDFDocument) namesObject(pageIDs []int) string {
	names := make([]string, 0, len(d.dests))
	for n := range d.dests {
		names = append(names, n)
	}
	sort.Strings(names)
	var b strings.Builder
	b.WriteString("<< /Dests << /Names [")
	for _, n := range names {
		fmt.Fprintf(&b, "%s [%s] ", pdfNameString(n), d.dests[n].xyz(pageIDs))
	}
	b.WriteString("] >> >>\n")
	return b.String()
}

// xyz is the place as the body of an explicit destination that keeps the
// reader's zoom.
func (p pdfPlace) xyz(pageIDs []int) string {
	return fmt.Sprintf("%d 0 R /XYZ %s %s null", pageIDs[p.page], pdfNum(p.x), pdfNum(p.y))
}

// outlineNode is one entry of the outline tree under construction; index 0
// is the root.
type outlineNode struct {
	mark     pdfBookmark
	parent   int
	children []int
}

// outlineTree nests the bookmarks by level.
func (d *PDFDocument) outlineTree() []outlineNode {
	nodes := []outlineNode{{}}
	path := []int{0} // the open entry at each depth
	for _, m := range d.outline {
		depth := min(m.level, len(path))
		path = path[:depth]
		parent := path[depth-1]
		id := len(nodes)
		nodes = append(nodes, outlineNode{mark: m, parent: parent})
		nodes[parent].children = append(nodes[parent].children, id)
		path = append(path, id)
	}
	return nodes
}

// writeOutline emits the outline objects, the root at firstID. Only the top
// level starts open, so a long document's outline reads as its chapters.
func (d *PDFDocument) writeOutline(nodes []outlineNode, firstID int, pageIDs []int, writeObj func(int, string)) {
	for i, n := range nodes {
		var b bytes.Buffer
		b.WriteString("<< ")
		if i == 0 {
			fmt.Fprintf(&b, "/Type /Outlines /Count %d ", len(n.children))
		} else {
			sib := nodes[n.parent].children
			at := sort.SearchInts(sib, i)
			fmt.Fprintf(&b, "/Title %s /Parent %d 0 R /Dest [%s] ", PDFTextString(n.mark.title), firstID+n.parent, n.mark.at.xyz(pageIDs))
			if at > 0 {
				fmt.Fprintf(&b, "/Prev %d 0 R ", firstID+sib[at-1])
			}
			if at < len(sib)-1 {
				fmt.Fprintf(&b, "/Next %d 0 R ", firstID+sib[at+1])
			}
			if k := len(n.children); k > 0 {
				fmt.Fprintf(&b, "/Count %d ", -k)
			}
		}
		if k := len(n.children); k > 0 {
			fmt.Fprintf(&b, "/First %d 0 R /Last %d 0 R ", firstID+n.children[0], firstID+n.children[k-1])
		}
		b.WriteString(">>\n")
		writeObj(firstID+i, b.String())
	}
}
