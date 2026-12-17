package mermaid

import "unicode/utf8"

// buf is a byte string that remembers, for every byte, where in the original
// text it came from. Mermaid rewrites its input in several passes before the
// lexer sees it (CRLF, front matter, directives, comments, entity codes); the
// reader runs the same passes so it lexes what Mermaid lexes, and uses o to
// turn a position in the rewritten text back into one in the source.
type buf struct {
	b []byte
	// o[i] is the source offset of b[i]; o has one extra element holding the
	// source length so an end position always has an origin.
	o []int
}

func newBuf(src string) *buf {
	b := &buf{b: []byte(src), o: make([]int, len(src)+1)}
	for i := range b.o {
		b.o[i] = i
	}
	return b
}

// edit replaces b[from:to] with repl. Replacement bytes take the source offset
// of the first replaced byte (the last takes that of the last replaced byte),
// which keeps o non-decreasing.
type edit struct {
	from, to int
	repl     string
}

// apply returns the buffer with the edits applied. The edits must be sorted
// and must not overlap.
func (x *buf) apply(edits []edit) *buf {
	if len(edits) == 0 {
		return x
	}
	out := &buf{b: make([]byte, 0, len(x.b)), o: make([]int, 0, len(x.o))}
	pos := 0
	for _, e := range edits {
		out.b = append(out.b, x.b[pos:e.from]...)
		out.o = append(out.o, x.o[pos:e.from]...)
		for i := 0; i < len(e.repl); i++ {
			out.b = append(out.b, e.repl[i])
			// The last byte of a replacement points at the last byte it
			// replaced, so "origin of the last byte, plus one" is the end of
			// the replaced span.
			if i == len(e.repl)-1 && e.to > e.from {
				out.o = append(out.o, x.o[e.to-1])
			} else {
				out.o = append(out.o, x.o[e.from])
			}
		}
		pos = e.to
	}
	out.b = append(out.b, x.b[pos:]...)
	out.o = append(out.o, x.o[pos:]...)
	return out
}

func (x *buf) String() string { return string(x.b) }

// isJSSpace reports whether r is in JavaScript's \s class, the one Mermaid's
// regular expressions mean.
func isJSSpace(r rune) bool {
	switch r {
	case ' ', '\t', '\n', '\v', '\f', '\r', 0xa0, 0x1680, 0x2028, 0x2029, 0x202f, 0x205f, 0x3000, 0xfeff:
		return true
	}
	return r >= 0x2000 && r <= 0x200a
}

// spaceRunEnd returns the end of the run of \s characters starting at i.
func spaceRunEnd(s string, i int) int {
	for i < len(s) {
		r, n := utf8.DecodeRuneInString(s[i:])
		if !isJSSpace(r) {
			break
		}
		i += n
	}
	return i
}

// spaceRunStart returns the start of the run of \s characters that ends at i.
func spaceRunStart(s string, i int) int {
	for i > 0 {
		r, n := utf8.DecodeLastRuneInString(s[:i])
		if !isJSSpace(r) {
			break
		}
		i -= n
	}
	return i
}
