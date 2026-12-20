package mermaid

import (
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

// Statements every kind accepts: accTitle, accDescr (one line or a braced
// block), title where the grammar has one, and direction. The flowchart's own
// lexer reads them as tokens; the line-based kinds use these helpers on one
// line (or, for a braced accDescr, a run of lines).

// cutKeyword reads `keyword` then `:` after optional spaces at the start of a
// line, returning the value with its surrounding space trimmed.
func cutKeyword(line, keyword string) (string, bool) {
	t := strings.TrimLeft(line, " \t")
	rest, ok := strings.CutPrefix(t, keyword)
	if !ok {
		return "", false
	}
	rest = strings.TrimLeft(rest, " \t")
	rest, ok = strings.CutPrefix(rest, ":")
	if !ok {
		return "", false
	}
	return strings.TrimSpace(rest), true
}

// accTitleLine reads `accTitle: value`.
func accTitleLine(line string) (string, bool) { return cutKeyword(line, "accTitle") }

// accDescrLine reads the one-line form `accDescr: value`.
func accDescrLine(line string) (string, bool) { return cutKeyword(line, "accDescr") }

// accDescrBlockStart reports whether the line opens `accDescr {`, and returns
// what follows the brace on that line.
func accDescrBlockStart(line string) (string, bool) {
	t := strings.TrimLeft(line, " \t")
	rest, ok := strings.CutPrefix(t, "accDescr")
	if !ok {
		return "", false
	}
	rest, ok = strings.CutPrefix(strings.TrimLeft(rest, " \t"), "{")
	if !ok {
		return "", false
	}
	return rest, true
}

// titleLine reads `title value` (the form most grammars use).
func titleLine(line string) (string, bool) {
	t := strings.TrimLeft(line, " \t")
	rest, ok := strings.CutPrefix(t, "title")
	if !ok || rest != "" && rest[0] != ' ' && rest[0] != '\t' && rest[0] != ':' {
		return "", false
	}
	return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(rest), ":")), true
}

// directionOf maps a direction word as setDirection in flowDb.ts reads it:
// any `<` means RL, `^` BT, `>` LR, a `v` TB, and TD is TB. Anything else
// (the grammar lexes `BR`) is DirUnset.
func directionOf(word string) diagram.Direction {
	w := strings.TrimSpace(word)
	d := diagram.DirUnset
	switch w {
	case "LR":
		d = diagram.DirLR
	case "RL":
		d = diagram.DirRL
	case "TB", "TD":
		d = diagram.DirTB
	case "BT":
		d = diagram.DirBT
	}
	// setDirection tests these in turn and the last that applies wins.
	if strings.Contains(w, "<") {
		d = diagram.DirRL
	}
	if strings.Contains(w, "^") {
		d = diagram.DirBT
	}
	if strings.Contains(w, ">") {
		d = diagram.DirLR
	}
	if strings.Contains(w, "v") {
		d = diagram.DirTB
	}
	return d
}
