package editors

// placeEmbed stands for each rune of a leaf that has no text of its own, and
// placeBlock for the start of a block, in the text a Place is found by.
const (
	placeEmbed = '\uFFFC'
	placeBlock = '\u2029'
)

// Place is a position that stays with the text around it while the document
// changes, whoever changes it: what goes in before it moves it along, also into
// another paragraph, and what goes in right at it is before it. When the text
// it was in is taken out, it is where that text was.
//
// It is for work that ends later than it starts, such as text that a server
// is still working out. Everything that has to do with the document runs on the
// UI goroutine, and so does this.
//
// **invariant:** Position is a position of the document as it is now, or
// not ok when the document holds none.
type Place struct {
	ed   *Editor
	text []rune // the document as last looked at
	at   int    // of the place in it
	doc  Node   // the document, and how often it had changed, then
	gen  int
}

// Track gives p a Place. The zero Position is the end of the document.
func (e *Editor) Track(p Position) *Place {
	pl := &Place{ed: e, doc: e.Doc, gen: e.validateGen}
	pl.text, pl.at = placeText(e.Doc, clampPos(e.Doc, p))
	return pl
}

// Position is where the place is now.
func (pl *Place) Position() (Position, bool) {
	pl.follow()
	return placePosition(pl.ed.Doc, pl.at)
}

// follow moves the place by what changed since it was last looked at.
func (pl *Place) follow() {
	if pl.doc == pl.ed.Doc && pl.gen == pl.ed.validateGen {
		return
	}
	pl.doc, pl.gen = pl.ed.Doc, pl.ed.validateGen
	now, _ := placeText(pl.ed.Doc, Position{})
	pl.at = placeAfter(pl.text, now, pl.at)
	pl.text = now
}

// placeAfter is where the rune offset at of was is in now.
func placeAfter(was, now []rune, at int) int {
	head := 0
	for head < len(was) && head < len(now) && was[head] == now[head] {
		head++
	}
	tail := 0
	for tail < len(was)-head && tail < len(now)-head && was[len(was)-1-tail] == now[len(now)-1-tail] {
		tail++
	}
	switch {
	case at >= len(was)-tail:
		return at + len(now) - len(was)
	case at <= head:
		return at
	}
	letters := func(r []rune) []string {
		out := make([]string, len(r))
		for i, c := range r {
			out[i] = string(c)
		}
		return out
	}
	// Several changes at once, with the place between them.
	shift := 0
	for _, d := range diffLines(letters(was[head:len(was)-tail]), letters(now[head:len(now)-tail])) {
		if from := head + d.start; from > at {
			break
		}
		if end := head + d.end; end > at {
			return head + d.bStart
		}
		shift += (d.bEnd - d.bStart) - (d.end - d.start)
	}
	return at + shift
}

// placeLeaves goes through the leaves of the document in order, each with the
// block that holds it, until fn answers false.
func placeLeaves(block Node, fn func(block, leaf Node) bool) bool {
	for _, c := range block.Children() {
		if c.IsLeaf() {
			if !fn(block, c) {
				return false
			}
		} else if !placeLeaves(c, fn) {
			return false
		}
	}
	return true
}

// placeText is the document as a Place reads it, and where p is in that.
func placeText(doc Node, p Position) (text []rune, at int) {
	var in Node
	placeLeaves(doc, func(block, l Node) bool {
		if block != in {
			text, in = append(text, placeBlock), block
		}
		if l.NodeID() == p.NodeID {
			at = len(text) + p.Offset
		}
		if isTextRun(l) {
			text = append(text, []rune(l.Text())...)
			return true
		}
		for range l.RuneCount() {
			text = append(text, placeEmbed)
		}
		return true
	})
	return text, at
}

// placePosition is the position at rune offset at of placeText. Between two
// leaves of a block it is the end of the first.
func placePosition(doc Node, at int) (Position, bool) {
	var in Node
	var last Position
	n := 0
	placeLeaves(doc, func(block, l Node) bool {
		if block != in {
			if n >= at && !last.IsZero() {
				return false
			}
			n, in = n+1, block
		}
		size := l.RuneCount()
		last = Position{NodeID: l.NodeID(), Offset: min(max(at-n, 0), size)}
		n += size
		return n < at
	})
	return last, !last.IsZero()
}
