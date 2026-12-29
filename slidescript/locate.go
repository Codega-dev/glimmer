package slidescript

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Kind is a kind of overlay fence.
type Kind string

// The overlay kinds.
const (
	KindNode      Kind = "node"
	KindRegion    Kind = "region"
	KindSpotlight Kind = "spotlight"
)

// TextRegion names an editable run of plain text on a slide.
type TextRegion string

// The text regions.
const (
	TitleText         TextRegion = "title"
	LeadText          TextRegion = "lead"
	ColumnHeadingText TextRegion = "colHeading"
	ColumnBodyText    TextRegion = "colBody"
	NodeBodyText      TextRegion = "nodeBody"
)

// Span is the byte range [Start, End) of a source.
type Span struct {
	Start, End int
}

// Attr is one key=value token of a fence line.
type Attr struct {
	Key, Value string
	ValueSpan  Span
	TokenSpan  Span
}

// Element is one overlay fence of a slide.
type Element struct {
	Kind     Kind
	Index    int  // among this kind on the slide, in Parse's order
	Span     Span // from the opening ":::" to the end of the closing line
	AttrSpan Span // the rest of the opening line, where attributes go
	Attrs    map[string]Attr
	BodySpan Span // a node's markdown; see HasBody
	HasBody  bool
}

// Text is one editable text region. Index is the column or node index, else 0.
type Text struct {
	Region TextRegion
	Index  int
	Span   Span
}

// ColumnLines says which lines of a slide body belong to one column, as indices
// from the body's first line. Lines are the unit because a fence can sit in the
// middle of a column and belongs to the slide, not to the column.
type ColumnLines struct {
	Index       int
	Lines       []int // the "||" line first
	HeadingLine int
}

// ImageRef is one "![alt](path)" of a slide body.
type ImageRef struct {
	Index     int
	Alt, Path string
	Width     int // from a "width=NNN" title; 0 when unset
	Span      Span
	AltSpan   Span
	PathSpan  Span
}

// SlideLayout is where one slide's parts are.
//
// **invariant:** it is valid only for the source [Locate] read it from.
type SlideLayout struct {
	Index    int
	Config   *Span // nil when the slide has no config block
	Body     Span
	Elements []Element // in source order
	Texts    []Text
	Columns  []ColumnLines
	Images   []ImageRef

	sep      int // offset of the "---" line that opens the slide
	bodyTurn bool
	lines    []line
}

// Layout is where every slide's parts are.
type Layout struct {
	Slides []SlideLayout
}

// Locate maps a source to the byte ranges of its slides' parts. It returns nil
// when there is no "---" line. Unlike [Parse] it does not check the deck block.
func Locate(src string) *Layout {
	blocks := splitBlocks(src)
	if len(blocks) < 2 {
		return nil
	}
	l := &Layout{}
	for i, raw := range walk(blocks) {
		s := SlideLayout{
			Index:    i,
			Body:     Span{raw.body.start, raw.body.end},
			sep:      raw.body.sep,
			bodyTurn: raw.bodyTurn,
			lines:    raw.body.lines,
		}
		if c := raw.config; c != nil {
			s.Config = &Span{c.start, c.end}
			s.sep = c.sep
			locateTitle(&s, c.lines)
		}
		locateBody(&s, src)
		locateImages(&s, src)
		l.Slides = append(l.Slides, s)
	}
	return l
}

var titleLine = regexp.MustCompile(`^(\s*title:[ \t]*)(.*)$`)

func locateTitle(s *SlideLayout, lines []line) {
	for _, l := range lines {
		if m := titleLine.FindStringSubmatch(l.content()); m != nil {
			start := l.start + len(m[1])
			s.Texts = append(s.Texts, Text{Region: TitleText, Span: Span{start, start + len(m[2])}})
			return
		}
	}
}

var headingMarks = regexp.MustCompile(`^[ \t]*#{1,6}([ \t]+|$)`)

// headingTextOffset is where a column heading's words start, counted from just
// after the "||": past the spaces and past any "#"s that set the level.
func headingTextOffset(after string) int {
	if m := headingMarks.FindString(after); m != "" {
		return len(m)
	}
	return len(after) - len(strings.TrimLeft(after, " \t"))
}

var imageOnlyLine = regexp.MustCompile(`^\s*!\[[^\]]*\]\([^)]*\)\s*$`)

// textRun is the first run of source-consecutive lines in idx that holds text,
// without the blank and picture-only lines at its ends, so that editing the
// words never replaces a picture with its markdown.
func textRun(lines []line, idx []int) (Span, bool) {
	skip := func(i int) bool {
		t := lines[idx[i]].text
		return strings.TrimSpace(t) == "" || imageOnlyLine.MatchString(t)
	}
	for first := 0; first < len(idx); {
		last := first
		for last+1 < len(idx) && idx[last+1] == idx[last]+1 {
			last++
		}
		a, b := first, last
		for a <= b && skip(a) {
			a++
		}
		for b >= a && skip(b) {
			b--
		}
		if a <= b {
			return Span{lines[idx[a]].start, lines[idx[b]].end()}, true
		}
		first = last + 1
	}
	return Span{}, false
}

func locateBody(s *SlideLayout, src string) {
	lines := s.lines
	fences, rest := scanBody(lines)
	slices.SortFunc(fences, func(a, b fence) int { return a.open - b.open })
	inFence := make([]bool, len(lines))
	counts := map[Kind]int{}
	for _, f := range fences {
		for i := f.open; i <= f.close; i++ {
			inFence[i] = true
		}
		open := lines[f.open]
		content := open.content()
		after := content[len(":::")+len(f.kind):]
		attrs := strings.TrimLeft(after, " \t")
		at := open.start + len(content) - len(attrs)
		e := Element{
			Kind:     f.kind,
			Index:    counts[f.kind],
			Span:     Span{open.start, lines[f.close].end()},
			AttrSpan: Span{at, open.end()},
			Attrs:    map[string]Attr{},
		}
		counts[f.kind]++
		attrFields(attrs, func(k, v string, start, valueStart, end int) {
			e.Attrs[k] = Attr{Key: k, Value: v, ValueSpan: Span{at + valueStart, at + end}, TokenSpan: Span{at + start, at + end}}
		})
		if f.kind == KindNode && f.close > f.open+1 {
			e.BodySpan, e.HasBody = Span{lines[f.open+1].start, lines[f.close-1].end()}, true
		}
		s.Elements = append(s.Elements, e)
	}

	var lead []int
	var cols [][]int
	for _, n := range rest {
		switch {
		case isColumnMarker(lines[n].text):
			cols = append(cols, []int{n})
		case len(cols) > 0:
			cols[len(cols)-1] = append(cols[len(cols)-1], n)
		default:
			lead = append(lead, n)
		}
	}
	if span, ok := textRun(lines, lead); ok {
		s.Texts = append(s.Texts, Text{Region: LeadText, Span: span})
	}
	fenceAt := func(i int) bool { return i >= 0 && i < len(lines) && inFence[i] }
	for i, c := range cols {
		marker := lines[c[0]]
		from := marker.start + 2 + headingTextOffset(marker.content()[2:])
		s.Texts = append(s.Texts, Text{Region: ColumnHeadingText, Index: i, Span: Span{from, marker.end()}})
		// A blank line that only separates a fence from its neighbours is not
		// the column's: the fence outlives the column.
		owned := []int{c[0]}
		for _, n := range c[1:] {
			if strings.TrimSpace(lines[n].text) != "" || (!fenceAt(n-1) && !fenceAt(n+1)) {
				owned = append(owned, n)
			}
		}
		s.Columns = append(s.Columns, ColumnLines{Index: i, Lines: owned, HeadingLine: c[0]})
		if span, ok := textRun(lines, c[1:]); ok {
			s.Texts = append(s.Texts, Text{Region: ColumnBodyText, Index: i, Span: span})
		}
	}
	for _, e := range s.Elements {
		if e.HasBody {
			s.Texts = append(s.Texts, Text{Region: NodeBodyText, Index: e.Index, Span: e.BodySpan})
		}
	}
}

var (
	imageMarkdown = regexp.MustCompile(`!\[([^\]]*)\]\(([^)]*)\)`)
	imageDest     = regexp.MustCompile(`^\s*(<[^>]*>|\S+)`)
	widthTitle    = regexp.MustCompile(`^width=(\d+)(?:px)?$`)
)

func locateImages(s *SlideLayout, src string) {
	body := src[s.Body.Start:s.Body.End]
	for _, m := range imageMarkdown.FindAllStringSubmatchIndex(body, -1) {
		inner := body[m[4]:m[5]]
		dest, rest := Span{0, len(inner)}, ""
		if d := imageDest.FindStringSubmatchIndex(inner); d != nil {
			dest, rest = Span{d[2], d[3]}, inner[d[1]:]
		}
		img := ImageRef{
			Index:    len(s.Images),
			Alt:      body[m[2]:m[3]],
			Path:     strings.TrimSuffix(strings.TrimPrefix(inner[dest.Start:dest.End], "<"), ">"),
			Span:     Span{s.Body.Start + m[0], s.Body.Start + m[1]},
			AltSpan:  Span{s.Body.Start + m[2], s.Body.Start + m[3]},
			PathSpan: Span{s.Body.Start + m[4] + dest.Start, s.Body.Start + m[4] + dest.End},
		}
		title := strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(rest), `"`), `"`)
		if w := widthTitle.FindStringSubmatch(title); w != nil {
			img.Width, _ = strconv.Atoi(w[1])
		}
		s.Images = append(s.Images, img)
	}
}

// Slide returns the slide at index i, or nil. It is safe on a nil Layout.
func (l *Layout) Slide(i int) *SlideLayout {
	if l == nil || i < 0 || i >= len(l.Slides) {
		return nil
	}
	return &l.Slides[i]
}

// SlideAt is the index of the slide the offset is in, or of the nearest one
// before it; -1 before the first.
func (l *Layout) SlideAt(offset int) int {
	best := -1
	if l == nil {
		return best
	}
	for _, s := range l.Slides {
		start := s.Body.Start
		if s.Config != nil {
			start = s.Config.Start
		}
		if offset >= start {
			best = s.Index
			if offset <= s.Body.End {
				return s.Index
			}
		}
	}
	return best
}

// Element returns the slide's element of that kind and index, or nil. It is
// safe on a nil SlideLayout.
func (s *SlideLayout) Element(kind Kind, index int) *Element {
	if s == nil {
		return nil
	}
	for i := range s.Elements {
		if e := &s.Elements[i]; e.Kind == kind && e.Index == index {
			return e
		}
	}
	return nil
}

// ElementAt returns the element whose fence holds the offset, or nil.
func (s *SlideLayout) ElementAt(offset int) *Element {
	if s == nil {
		return nil
	}
	for i := range s.Elements {
		if e := &s.Elements[i]; offset >= e.Span.Start && offset <= e.Span.End {
			return e
		}
	}
	return nil
}

// Text returns the slide's text region. It is safe on a nil SlideLayout.
func (s *SlideLayout) Text(region TextRegion, index int) (Text, bool) {
	if s != nil {
		for _, t := range s.Texts {
			if t.Region == region && t.Index == index {
				return t, true
			}
		}
	}
	return Text{}, false
}

// Image returns the slide's image at index i, or nil. It is safe on a nil
// SlideLayout.
func (s *SlideLayout) Image(i int) *ImageRef {
	if s == nil || i < 0 || i >= len(s.Images) {
		return nil
	}
	return &s.Images[i]
}
