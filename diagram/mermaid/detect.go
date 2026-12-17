package mermaid

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/ricochet2200/glimmer/diagram"
)

// detector is one entry of Mermaid's detector list.
type detector struct {
	id   string
	kind diagram.Kind
	test func(text string) bool
}

// prefix is `^\s*word` on text that has had its leading whitespace trimmed.
func prefix(words ...string) func(string) bool {
	return func(t string) bool {
		t = t[spaceRunEnd(t, 0):]
		for _, w := range words {
			if strings.HasPrefix(t, w) {
				return true
			}
		}
		return false
	}
}

// prefixFold is the case-insensitive form.
func prefixFold(w string) func(string) bool {
	return func(t string) bool {
		t = t[spaceRunEnd(t, 0):]
		return len(t) >= len(w) && strings.EqualFold(t[:len(w)], w)
	}
}

// wordAfter is `^\s*word(?:-beta)?` followed by the end of a word, as
// `\b` or a given lookahead requires.
func prefixThen(w string, next func(byte) bool) func(string) bool {
	return func(t string) bool {
		t = t[spaceRunEnd(t, 0):]
		if !strings.HasPrefix(t, w) {
			return false
		}
		return len(t) == len(w) || next(t[len(w)])
	}
}

func notWord(c byte) bool { return !isWordByte(c) }

// c4Re is C4's detector, `/^\s*C4Context|C4Container|C4Component|C4Dynamic|C4Deployment/`.
// Only the first alternative is anchored: a diagram that mentions C4Container
// anywhere is a C4 diagram to Mermaid, and the reader follows.
var c4Re = regexp.MustCompile(`C4Container|C4Component|C4Dynamic|C4Deployment`)

// detectors lists Mermaid 12.4.1's detectors in registration order (the first
// to match wins): the two special entries and the large-feature ones from
// diagram-orchestration.ts, then the main list. Kinds without a drawing in
// glimmer are KindUnsupported.
var detectors = []detector{
	{"error", diagram.KindUnsupported, func(t string) bool { return strings.ToLower(strings.TrimSpace(t)) == "error" }},
	{"---", diagram.KindUnsupported, func(t string) bool {
		return strings.HasPrefix(strings.ToLower(t[spaceRunEnd(t, 0):]), "---")
	}},
	{"flowchart-elk", diagram.KindFlowchart, prefix("flowchart-elk")},
	{"mindmap", diagram.KindMindmap, prefix("mindmap")},
	{"architecture", diagram.KindArchitecture, prefix("architecture")},
	{"agentflow", diagram.KindUnsupported, func(t string) bool {
		t = t[spaceRunEnd(t, 0):]
		for _, w := range []string{"agentflow-beta", "agentflow"} {
			if rest, ok := strings.CutPrefix(t, w); ok && (rest == "" || isJSSpace([]rune(rest)[0]) || rest[0] == ';') {
				return true
			}
		}
		return false
	}},
	{"c4", diagram.KindC4, func(t string) bool { return prefix("C4Context")(t) || c4Re.MatchString(t) }},
	{"kanban", diagram.KindUnsupported, prefix("kanban")},
	{"classDiagram", diagram.KindClass, prefix("classDiagram")},
	{"er", diagram.KindER, prefix("erDiagram")},
	{"gantt", diagram.KindGantt, prefix("gantt")},
	{"info", diagram.KindUnsupported, prefix("info")},
	{"pie", diagram.KindPie, prefix("pie")},
	{"requirement", diagram.KindUnsupported, prefix("requirement")},
	{"sequence", diagram.KindSequence, prefix("sequenceDiagram")},
	{"swimlanes", diagram.KindUnsupported, prefixThen("swimlane-beta", notWord)},
	{"flowchart-v2", diagram.KindFlowchart, prefix("graph", "flowchart")},
	{"timeline", diagram.KindUnsupported, prefix("timeline")},
	{"git", diagram.KindUnsupported, prefix("gitGraph")},
	{"stateDiagram", diagram.KindState, prefix("stateDiagram")},
	{"journey", diagram.KindUnsupported, prefix("journey")},
	{"quadrantChart", diagram.KindUnsupported, prefix("quadrantChart")},
	{"sankey", diagram.KindSankey, prefix("sankey")},
	{"packet", diagram.KindUnsupported, prefix("packet")},
	{"xychart", diagram.KindXYChart, prefix("xychart")},
	{"block", diagram.KindBlock, prefix("block")},
	{"eventmodeling", diagram.KindUnsupported, prefix("eventmodeling")},
	{"treeView", diagram.KindUnsupported, prefix("treeView-beta")},
	{"radar", diagram.KindUnsupported, prefix("radar-beta")},
	{"ishikawa", diagram.KindUnsupported, func(t string) bool {
		t = t[spaceRunEnd(t, 0):]
		for _, w := range []string{"ishikawa-beta", "ishikawa"} {
			if len(t) >= len(w) && strings.EqualFold(t[:len(w)], w) && (len(t) == len(w) || notWord(t[len(w)])) {
				return true
			}
		}
		return false
	}},
	{"treemap", diagram.KindUnsupported, prefix("treemap")},
	{"railroad", diagram.KindUnsupported, prefixFold("railroad-beta")},
	{"railroadEbnf", diagram.KindUnsupported, prefixFold("railroad-ebnf-beta")},
	{"railroadAbnf", diagram.KindUnsupported, prefixFold("railroad-abnf-beta")},
	{"railroadPeg", diagram.KindUnsupported, prefixFold("railroad-peg-beta")},
	{"venn", diagram.KindUnsupported, prefix("venn-beta")},
	{"wardley", diagram.KindUnsupported, prefixFold("wardley-beta")},
	{"cynefin", diagram.KindUnsupported, func(t string) bool {
		t = t[spaceRunEnd(t, 0):]
		rest, ok := strings.CutPrefix(t, "cynefin-beta")
		return ok && (rest == "" || isJSSpace([]rune(rest)[0]) || rest[0] == ':')
	}},
	{"usecase", diagram.KindUnsupported, func(t string) bool {
		t = t[spaceRunEnd(t, 0):]
		rest, ok := strings.CutPrefix(t, "usecase-beta")
		return ok && (rest == "" || isJSSpace([]rune(rest)[0]))
	}},
}

var keywordRe = regexp.MustCompile(`^[A-Za-z0-9_-]+`)

// Detect reports which kind of diagram src is, and the header word as written
// ("graph", "stateDiagram-v2", "timeline", ...). It follows Mermaid 12.4.1's
// detectType: the text has its front matter, directives and comments removed
// (the last by a different rule from the reader's, so a trailing `%%` comment
// counts here), and the detectors run in registration order.
//
// The kind is the diagram's real kind even where this package has no reader
// for it yet; [diagram.KindUnsupported] means Mermaid draws it and glimmer does
// not, or that no detector matches. Parse gives KindUnsupported for a kind it
// cannot read.
func Detect(src string) (diagram.Kind, string) {
	f := newFrame(src)
	return detectText(f.pre)
}

// Header reports the header word of src as written ("stateDiagram-v2",
// "timeline", ...) when a Mermaid detector accepts the text as a diagram, drawn
// by glimmer or not, and false for text no detector accepts. A host uses it to
// name a diagram it cannot draw.
func Header(src string) (string, bool) {
	id, _, kw := detectID(newFrame(src).pre)
	return kw, id != "" && id != "error" && id != "---"
}

func detectText(pre string) (diagram.Kind, string) {
	_, kind, kw := detectID(pre)
	return kind, kw
}

// detectID is detectText plus the id of the detector that matched ("" when none).
func detectID(pre string) (string, diagram.Kind, string) {
	t := pre
	if _, _, n, ok := matchFrontMatter(t); ok {
		t = t[n:]
	}
	t = stripAnyComments(removeDirectives(t))
	kw := keywordRe.FindString(strings.TrimLeftFunc(t, func(r rune) bool { return isJSSpace(r) }))
	for _, d := range detectors {
		if d.test(t) {
			return d.id, d.kind, kw
		}
	}
	return "", diagram.KindUnsupported, kw
}

// removeDirectives is Mermaid's directive removal, as the detector sees it.
func removeDirectives(s string) string {
	var b strings.Builder
	for {
		a := strings.Index(s, "%%{")
		if a < 0 {
			break
		}
		k := spaceRunEnd(s, a+3)
		e := strings.Index(s[min(k, len(s)):], "}%%")
		if k >= len(s) || !isWordByte(s[k]) || e < 0 {
			b.WriteString(s[:a+3])
			s = s[a+3:]
			continue
		}
		b.WriteString(s[:a])
		s = s[k+e+3:]
	}
	b.WriteString(s)
	return b.String()
}

// stripAnyComments is Mermaid's stripAnyComments: `\s*%%.*\n` becomes "\n",
// anywhere in a line. A `%%` with no newline after it stays.
func stripAnyComments(text string) string {
	var out strings.Builder
	consumed, from := 0, 0
	for from < len(text) {
		m := strings.Index(text[from:], "%%")
		if m < 0 {
			break
		}
		m += from
		nl := strings.IndexByte(text[m:], '\n')
		if nl < 0 {
			break
		}
		nl += m
		start := m
		for start > consumed {
			r, n := lastRune(text[:start])
			if !isJSSpace(r) {
				break
			}
			start -= n
		}
		out.WriteString(text[consumed:start])
		out.WriteByte('\n')
		consumed = nl + 1
		from = consumed
	}
	out.WriteString(text[consumed:])
	return out.String()
}

func lastRune(s string) (rune, int) { return utf8.DecodeLastRuneInString(s) }
