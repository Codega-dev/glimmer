package mermaid

import (
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

// glimmer's own metadata lives in `%% glimmer:` comment lines, which Mermaid
// reads as comments and ignores. One record per line, each starting with a
// keyword so a node named like a record cannot collide with it:
//
//	%% glimmer: pos A 120,40
//	%% glimmer: pos "Idle (no scan)" 300,40
//
// An id that is not a bare Mermaid id is double-quoted, with `\"` and `\\`
// escaped. A record the reader does not know (`via`, `size` and so on, which
// the editing plan will add) is left in the text and written back unchanged.

const glimmerKey = "glimmer:"

// isGlimmerLine reports whether a trimmed comment line is a `%% glimmer:` line.
func isGlimmerLine(trimmed string) bool {
	rest := strings.TrimSpace(strings.TrimPrefix(trimmed, "%%"))
	return strings.HasPrefix(rest, glimmerKey)
}

// glimmerPos is a parsed `pos` record.
type glimmerPos struct {
	id string
	at diagram.Point
}

// parseGlimmerPos reads a `pos` record from a trimmed `%% glimmer:` line. ok
// is false for any other record or a malformed one.
func parseGlimmerPos(trimmed string) (glimmerPos, bool) {
	rest := strings.TrimSpace(strings.TrimPrefix(trimmed, "%%"))
	rest = strings.TrimSpace(strings.TrimPrefix(rest, glimmerKey))
	word, rest, _ := strings.Cut(rest, " ")
	if word != "pos" {
		return glimmerPos{}, false
	}
	rest = strings.TrimSpace(rest)
	var id string
	if strings.HasPrefix(rest, `"`) {
		var b strings.Builder
		i := 1
		closed := false
		for ; i < len(rest); i++ {
			c := rest[i]
			if c == '\\' && i+1 < len(rest) {
				i++
				b.WriteByte(rest[i])
				continue
			}
			if c == '"' {
				closed = true
				i++
				break
			}
			b.WriteByte(c)
		}
		if !closed {
			return glimmerPos{}, false
		}
		id, rest = b.String(), rest[i:]
	} else {
		id, rest, _ = strings.Cut(rest, " ")
	}
	xs, ys, ok := strings.Cut(strings.TrimSpace(rest), ",")
	if !ok || id == "" {
		return glimmerPos{}, false
	}
	x, errX := strconv.Atoi(strings.TrimSpace(xs))
	y, errY := strconv.Atoi(strings.TrimSpace(ys))
	if errX != nil || errY != nil {
		return glimmerPos{}, false
	}
	return glimmerPos{id: id, at: diagram.Point{X: x, Y: y}}, true
}

// posLine formats a `pos` record, the inverse of parseGlimmerPos. An id that
// is not a plain run of non-space, non-quote characters is quoted.
func posLine(id string, at diagram.Point) string {
	q := id
	if id == "" || strings.ContainsAny(id, " \t\"\\,") {
		q = `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(id) + `"`
	}
	return "%% glimmer: pos " + q + " " + strconv.Itoa(at.X) + "," + strconv.Itoa(at.Y)
}

// readMeta applies the `%% glimmer:` lines of the source map to the model and
// gives each one its refs. A position for an id the diagram does not have is
// ignored (it is dropped the next time the block is written); the last record
// for an id wins.
func readMeta(d *diagram.Doc, src string, stmts []diagram.Stmt) {
	for i := range stmts {
		st := &stmts[i]
		if st.Kind != kindGlimmer {
			continue
		}
		st.Refs = []diagram.Ref{{Elem: "doc", Part: "glimmer"}}
		rec, ok := parseGlimmerPos(strings.TrimSpace(src[st.Start:st.End]))
		if !ok || d.Graph == nil {
			continue
		}
		for _, n := range d.Graph.Nodes {
			if n.ID == rec.id {
				at := rec.at
				n.Pos = &at
				st.Refs = []diagram.Ref{{Elem: "node:" + n.ID, Part: "pos"}}
				break
			}
		}
	}
}

// posBlock is the `%% glimmer: pos` lines of the current model, one per
// positioned node in declaration order, each ending in a line break.
func (w *writer) posBlock() string {
	if w.d.Graph == nil {
		return ""
	}
	var b strings.Builder
	for _, n := range w.d.Graph.Nodes {
		if n.Pos != nil {
			b.WriteString(posLine(n.ID, *n.Pos))
			b.WriteString(w.nl)
		}
	}
	return b.String()
}
