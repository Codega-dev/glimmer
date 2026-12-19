package diagram

import "fmt"

// Source is a codec's record of the text a Doc was parsed from. It exists so a
// codec can write an untouched statement back byte for byte: the spans of
// Stmts partition Text exactly.
type Source struct {
	// Codec is the registered name of the codec that built this map.
	Codec string
	// Text is the parsed bytes, verbatim.
	Text  string
	Stmts []Stmt
	// Orig is a deep copy of the model as parsed (its own Source is nil). The
	// writer compares the live model against it to find changed facets.
	Orig *Doc
}

// Stmt is one statement, comment or blank run of Source.Text.
type Stmt struct {
	// Start and End are a byte span in Text, from the first byte of the
	// line's indentation to and including the terminator.
	Start, End int
	// Kind is the codec's statement kind ("node", "edge-chain", "comment", "raw", ...).
	Kind string
	// Refs are the model facets this statement declares.
	Refs []Ref
	// Group is the group whose body holds the statement; empty is top level.
	Group string
}

// Ref names one facet of the model: Elem is "node:A", "edge:e3",
// "group:sg1", "class:hot" or "doc"; Part is "decl", "label", "shape",
// "style", "classes", "link", "pos", ...
type Ref struct{ Elem, Part string }

// Check asserts that Stmts cover Text contiguously: the first starts at 0,
// each starts where the previous ended, none is empty or inverted, and the last
// ends at len(Text). Empty Text has no statements.
func (s *Source) Check() error {
	if s == nil {
		return nil
	}
	pos := 0
	for i, st := range s.Stmts {
		switch {
		case st.Start != pos:
			return fmt.Errorf("diagram: source stmt %d starts at %d, want %d (gap or overlap)", i, st.Start, pos)
		case st.End <= st.Start:
			return fmt.Errorf("diagram: source stmt %d has empty or inverted span [%d,%d)", i, st.Start, st.End)
		case st.End > len(s.Text):
			return fmt.Errorf("diagram: source stmt %d ends at %d, past text length %d", i, st.End, len(s.Text))
		}
		pos = st.End
	}
	if pos != len(s.Text) {
		return fmt.Errorf("diagram: source stmts end at %d, text is %d bytes", pos, len(s.Text))
	}
	return nil
}

func (s *Source) clone() *Source {
	if s == nil {
		return nil
	}
	c := *s
	if s.Stmts != nil {
		c.Stmts = make([]Stmt, len(s.Stmts))
		for i, st := range s.Stmts {
			c.Stmts[i] = st
			if st.Refs != nil {
				c.Stmts[i].Refs = append([]Ref{}, st.Refs...)
			}
		}
	}
	c.Orig = s.Orig.Clone()
	return &c
}
