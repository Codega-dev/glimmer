package mermaid

import (
	"sort"
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

// core is a statement a kind's reader found, in source offsets. Its span runs
// from the first byte of the statement to and including its terminator; the
// indentation before it is added by partition.
type core struct {
	start, end int
	kind       string
	refs       []diagram.Ref
	group      string
}

// Statement kinds the framing itself produces, beside each reader's own.
const (
	kindFrontmatter = "frontmatter"
	kindDirective   = "directive"
	kindComment     = "comment"
	kindBlank       = "blank"
	kindGlimmer     = "glimmer"
	kindRaw         = "raw"
)

// partition turns a reader's statements into the source map: contiguous spans
// covering the whole text. What lies between two statements (front matter,
// directives, comment lines, blank lines, indentation) becomes statements of
// its own, so no byte of the source belongs to nothing.
func (f *frame) partition(cores []core) []diagram.Stmt {
	sort.SliceStable(f.regions, func(i, j int) bool { return f.regions[i].start < f.regions[j].start })
	var out []diagram.Stmt
	add := func(a, b int, kind string, refs []diagram.Ref, group string) {
		if kind == kindBlank && len(out) > 0 {
			if last := &out[len(out)-1]; last.Kind == kindBlank && last.End == a {
				last.End = b
				return
			}
		}
		out = append(out, diagram.Stmt{Start: a, End: b, Kind: kind, Refs: refs, Group: group})
	}
	gap := func(a, b int) { f.fillGap(a, b, add) }

	cursor := 0
	for _, c := range cores {
		s := c.start
		for s > cursor && (f.src[s-1] == ' ' || f.src[s-1] == '\t') {
			s--
		}
		if s < cursor {
			s = cursor
		}
		gap(cursor, s)
		cursor = s
		if c.end > s {
			add(s, c.end, c.kind, c.refs, c.group)
			cursor = c.end
		}
	}
	gap(cursor, len(f.src))
	return out
}

func (f *frame) regionAt(a int) *region {
	for i := range f.regions {
		if r := &f.regions[i]; r.start <= a && a < r.end {
			return r
		}
	}
	return nil
}

// nextRegionStart is the start of the first region after a, or -1.
func (f *frame) nextRegionStart(a int) int {
	for i := range f.regions {
		if f.regions[i].start > a {
			return f.regions[i].start
		}
	}
	return -1
}

func (f *frame) fillGap(a, b int, add func(a, b int, kind string, refs []diagram.Ref, group string)) {
	for a < b {
		if r := f.regionAt(a); r != nil {
			e := r.end
			if e > b {
				e = b
			}
			// A directive often sits alone on a line; take the rest of the
			// line with it when nothing but blanks follows.
			if nl := strings.IndexByte(f.src[e:b], '\n'); nl >= 0 && strings.TrimSpace(f.src[e:e+nl]) == "" {
				e += nl + 1
			}
			if r.kind == kindFrontmatter {
				add(a, e, kindFrontmatter, []diagram.Ref{{Elem: "doc", Part: "title"}, {Elem: "doc", Part: "frontmatter"}}, "")
			} else {
				add(a, e, kindDirective, []diagram.Ref{{Elem: "doc", Part: "init"}}, "")
			}
			a = e
			continue
		}
		limit := b
		if ns := f.nextRegionStart(a); ns >= 0 && ns < limit {
			limit = ns
		}
		e := limit
		if nl := strings.IndexByte(f.src[a:limit], '\n'); nl >= 0 {
			e = a + nl + 1
		}
		trimmed := strings.TrimSpace(f.src[a:e])
		switch {
		case trimmed == "" || strings.Trim(trimmed, ";") == "":
			add(a, e, kindBlank, nil, "")
		case strings.HasPrefix(trimmed, "%%"):
			kind := kindComment
			if isGlimmerLine(trimmed) {
				kind = kindGlimmer
			}
			add(a, e, kind, nil, "")
		default:
			add(a, e, kindRaw, nil, "")
		}
		a = e
	}
}
