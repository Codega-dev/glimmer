package htmlmd

import "strings"

// piece is one part of the text that a tree is made of, in the order of the document.
type piece struct {
	kind pieceKind
	text string
	tag  tag
	line int  // of the document, from 1
	deep bool // inside of emphasis or a link that markdown wrote
}

type pieceKind int

const (
	tagPiece  pieceKind = iota
	textPiece           // text in a block of HTML, where markdown is not read
	markPiece           // markdown inside a paragraph
	restPiece           // whole blocks of markdown
)

// node is an element or a part of the text.
type node struct {
	piece
	kids   []*node
	parent *node
	open   bool // it never got its close tag
	depth  int
}

func (n *node) is(names ...string) bool {
	if n.kind != tagPiece {
		return false
	}
	for _, name := range names {
		if n.tag.name == name {
			return true
		}
	}
	return false
}

// deepest is how deep elements stand in each other. One further in is taken for empty, with
// what it holds after it: every level is written through all the levels around it. Browsers
// have such a limit too.
const deepest = 100

// build makes the tree of pieces, closing what a browser closes. The root has no name.
func build(pieces []piece) *node {
	root := &node{}
	at := root
	add := func(p piece) *node {
		n := &node{piece: p, parent: at, depth: at.depth + 1}
		at.kids = append(at.kids, n)
		return n
	}
	for _, p := range pieces {
		switch {
		case p.kind != tagPiece:
			add(p)
		case p.tag.closing:
			n := at
			for n != root && !n.is(p.tag.name) && !(n.is("table") && !p.tag.is("table")) {
				n = n.parent
			}
			if n != root && n.is(p.tag.name) {
				n.open = false
				at = n.parent
			} else if !known[p.tag.name] {
				add(piece{kind: textPiece, text: p.tag.raw, line: p.line, tag: tag{name: typed}})
			}
		case p.tag.isText():
			add(piece{kind: textPiece, text: p.tag.raw, line: p.line, tag: tag{name: typed}})
		default:
			if ends := closedBy[p.tag.name]; ends != nil {
				for n := at; n != root && !bounds[n.tag.name]; n = n.parent {
					if ends[n.tag.name] {
						at = n.parent
					}
				}
			}
			if at.is("p") && blocks[p.tag.name] {
				at = at.parent
			}
			n := add(p)
			if !void[p.tag.name] && !p.tag.closed && n.depth < deepest {
				n.open = true
				at = n
			}
		}
	}
	return root
}

// typed is the name of a piece of text that looks like a tag and is none.
const typed = "<>"

func (t tag) is(name string) bool { return t.name == name }

// plain is the text of n as a reader sees it, without markdown's marks where it is HTML's.
func (n *node) plain() string {
	var b strings.Builder
	var walk func(*node)
	walk = func(n *node) {
		if n.kind == tagPiece && (unseen[n.tag.name] || n.tag.name == "!") {
			return
		}
		if n.kind != tagPiece {
			b.WriteString(n.text)
		} else if blocks[n.tag.name] || n.tag.name == "br" {
			b.WriteByte(' ')
		}
		for _, k := range n.kids {
			walk(k)
		}
	}
	walk(n)
	return strings.Join(strings.Fields(b.String()), " ")
}
