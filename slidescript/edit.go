package slidescript

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Every edit takes the whole source and returns the new one, so each is one undo
// step. A slide, column, element or image that is not there leaves the source
// unchanged. New lines take the source's line ending.

// eol is the line ending of the source's first line.
func eol(src string) string {
	if i := strings.IndexByte(src, '\n'); i > 0 && src[i-1] == '\r' {
		return "\r\n"
	}
	return "\n"
}

// withEOL rewrites the line ends of new text to the source's.
func withEOL(src, text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	return strings.ReplaceAll(text, "\n", eol(src))
}

func replace(src string, s Span, text string) string {
	return src[:s.Start] + text + src[s.End:]
}

func insert(src string, at int, text string) string { return replace(src, Span{at, at}, text) }

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

func slideAt(src string, i int) *SlideLayout { return Locate(src).Slide(i) }

// keepSlides refuses an edit that would make a slide disappear: the parser drops
// a slide whose body is blank, so writing one back deletes it.
func keepSlides(src, out string) string {
	before, after := Locate(src), Locate(out)
	if before == nil || after == nil || len(after.Slides) < len(before.Slides) {
		return src
	}
	return out
}

var elementTemplates = map[Kind]string{
	KindNode:      ":::node x=40% y=42% width=22%\nNew node\n:::",
	KindRegion:    ":::region x=35% y=33% w=30% h=30% grow=1.1\n:::",
	KindSpotlight: ":::spotlight x=35% y=33% w=30% h=30%\n:::",
}

// InsertElement appends a new overlay to a slide and returns its index among
// that kind, -1 when nothing was added.
func InsertElement(src string, slide int, kind Kind) (string, int) {
	s := slideAt(src, slide)
	tmpl, ok := elementTemplates[kind]
	if s == nil || !ok {
		return src, -1
	}
	index := 0
	for _, e := range s.Elements {
		if e.Kind == kind {
			index++
		}
	}
	return insert(src, s.Body.End, withEOL(src, "\n\n"+tmpl)), index
}

// AttrPatch is one attribute to set on a fence line.
type AttrPatch struct {
	Key, Value string
}

// SetElementAttrs sets attributes on an element's opening line: in place where
// present, else appended in the order given.
func SetElementAttrs(src string, slide int, kind Kind, index int, patches ...AttrPatch) string {
	e := slideAt(src, slide).Element(kind, index)
	if e == nil {
		return src
	}
	type edit struct {
		span Span
		text string
	}
	var edits []edit
	var added strings.Builder
	for _, p := range patches {
		if a, ok := e.Attrs[strings.ToLower(p.Key)]; ok {
			edits = append(edits, edit{a.ValueSpan, p.Value})
		} else {
			added.WriteString(" " + p.Key + "=" + p.Value)
		}
	}
	edits = append(edits, edit{Span{e.AttrSpan.End, e.AttrSpan.End}, added.String()})
	// Right to left, so earlier offsets stay valid.
	slices.SortStableFunc(edits, func(a, b edit) int { return b.span.Start - a.span.Start })
	for _, ed := range edits {
		src = replace(src, ed.span, ed.text)
	}
	return src
}

// DeleteElement removes an overlay's fence and one adjacent blank line. It
// refuses when the overlay is all the slide has.
func DeleteElement(src string, slide int, kind Kind, index int) string {
	e := slideAt(src, slide).Element(kind, index)
	if e == nil {
		return src
	}
	start, end := e.Span.Start, e.Span.End
	if strings.HasPrefix(src[end:], "\r\n") {
		end += 2
	} else if strings.HasPrefix(src[end:], "\n") {
		end++
	}
	for {
		head := src[:start]
		if strings.HasSuffix(head, "\n\r\n") {
			start -= 2
		} else if strings.HasSuffix(head, "\n\n") {
			start--
		} else {
			break
		}
	}
	return keepSlides(src, replace(src, Span{start, end}, ""))
}

// InsertColumn appends a column with a level-3 heading and placeholder text.
func InsertColumn(src string, slide int) string {
	s := slideAt(src, slide)
	if s == nil {
		return src
	}
	return insert(src, s.Body.End, withEOL(src, "\n\n|| ### New column\n\nText."))
}

// InsertSlideHeading writes a "#" heading above the slide's text, and so above
// its columns. The heading reads "Heading" when text is blank.
func InsertSlideHeading(src string, slide int, text string) string {
	s := slideAt(src, slide)
	if s == nil {
		return src
	}
	heading := oneLine(text)
	if heading == "" {
		heading = "Heading"
	}
	return insert(src, s.Body.Start, withEOL(src, "# "+heading+"\n\n"))
}

var markerLevel = regexp.MustCompile(`^[ \t]*(#{1,6})(?:[ \t]|$)`)

// setColumnMarker rewrites a column's "||" line. level 0 keeps the column's
// level; text is asked for the new words given the old.
func setColumnMarker(src string, slide, column, level int, text func(old string) string) string {
	t, ok := slideAt(src, slide).Text(ColumnHeadingText, column)
	if !ok {
		return src
	}
	start := strings.LastIndexByte(src[:t.Span.Start], '\n') + 1
	old := strings.TrimSpace(src[t.Span.Start:t.Span.End])
	if level == 0 {
		level = DefaultColumnLevel
		if m := markerLevel.FindStringSubmatch(src[start+2 : t.Span.Start]); m != nil && old != "" {
			level = len(m[1])
		}
	}
	level = min(max(level, 1), 6)
	line, end := "||", t.Span.End
	if words := oneLine(text(old)); words != "" {
		line = "|| " + strings.Repeat("#", level) + " " + words
		if src[start:end] == "||" && strings.HasPrefix(src[end:], "\n") && eol(src) == "\r\n" {
			line += "\r" // the lone "\n" was only there for the bare marker
		}
	} else if strings.HasPrefix(src[end:], "\r\n") {
		// The parser reads a bare "||" only when "\n" follows it directly.
		end++
	}
	return replace(src, Span{start, end}, line)
}

// SetColumnHeading gives a column a heading, keeping its level, or with a blank
// heading takes it away. Only the "||" line changes.
func SetColumnHeading(src string, slide, column int, heading string) string {
	return setColumnMarker(src, slide, column, 0, func(string) string { return heading })
}

// SetColumnHeadingLevel sets the level of a column's heading. Level 0 takes the
// heading away; a column without one gets "Heading".
func SetColumnHeadingLevel(src string, slide, column, level int) string {
	return setColumnMarker(src, slide, column, level, func(old string) string {
		switch {
		case level <= 0:
			return ""
		case old == "":
			return "Heading"
		}
		return old
	})
}

// rewriteBody puts the slide's body lines back in the order given. Each line
// keeps its own ending.
func rewriteBody(src string, s *SlideLayout, order []int) string {
	var b strings.Builder
	last := ""
	for i, n := range order {
		l := s.lines[n]
		if i == len(order)-1 {
			last = l.content()
			b.WriteString(last)
			break
		}
		b.WriteString(l.text)
		// The body's own last line has no ending of its own in the block.
		if n == len(s.lines)-1 && !strings.HasSuffix(l.text, "\r") {
			b.WriteString(strings.TrimSuffix(eol(src), "\n"))
		}
		b.WriteString("\n")
	}
	tail := src[s.Body.End:]
	if last == "||" {
		if rest, ok := strings.CutPrefix(tail, "\r\n"); ok {
			tail = "\n" + rest
		}
	}
	return src[:s.Body.Start] + b.String() + tail
}

// DeleteColumn removes a column's "||" line and its own lines; fences inside it
// stay. It refuses when the column is all the slide has.
func DeleteColumn(src string, slide, column int) string {
	s := slideAt(src, slide)
	if s == nil || column < 0 || column >= len(s.Columns) {
		return src
	}
	var order []int
	for i := range s.lines {
		if !slices.Contains(s.Columns[column].Lines, i) {
			order = append(order, i)
		}
	}
	return keepSlides(src, rewriteBody(src, s, order))
}

// MoveColumn moves column from to where column to is. Fences keep their place.
func MoveColumn(src string, slide, from, to int) string {
	s := slideAt(src, slide)
	if s == nil || from == to || min(from, to) < 0 || max(from, to) >= len(s.Columns) {
		return src
	}
	a, b := s.Columns[from].Lines, s.Columns[to].Lines
	up := to < from
	anchor := b[len(b)-1]
	if up {
		anchor = b[0]
	}
	var order []int
	for i := range s.lines {
		if slices.Contains(a, i) {
			continue
		}
		if i == anchor && up {
			order = append(order, a...)
		}
		order = append(order, i)
		if i == anchor && !up {
			order = append(order, a...)
		}
	}
	return rewriteBody(src, s, order)
}

// SetImagePath points an image at a different file.
func SetImagePath(src string, slide, image int, path string) string {
	img := slideAt(src, slide).Image(image)
	if img == nil {
		return src
	}
	return replace(src, img.PathSpan, strings.TrimSpace(path))
}

var altBreakers = strings.NewReplacer("]", "", "\n", "", "\r", "")

// SetImageAlt rewrites an image's alt text, without the characters that would
// end it.
func SetImageAlt(src string, slide, image int, alt string) string {
	img := slideAt(src, slide).Image(image)
	if img == nil {
		return src
	}
	return replace(src, img.AltSpan, strings.TrimSpace(altBreakers.Replace(alt)))
}

var imageWidthParts = regexp.MustCompile(`^(!\[[^\]]*\]\([^)]*?)(\s+"width=\d+(?:px)?")?(\))$`)

// SetImageWidth sets an image's manual width in pixels, written as a
// "width=NNN" title; 0 or less removes it. An image with another title is left
// as it is, since it has no room for a second.
func SetImageWidth(src string, slide, image, width int) string {
	img := slideAt(src, slide).Image(image)
	if img == nil {
		return src
	}
	m := imageWidthParts.FindStringSubmatch(src[img.Span.Start:img.Span.End])
	if m == nil {
		return src
	}
	head := img.Span.Start + len(m[1])
	// A missing path, or another title after it.
	if img.PathSpan.End > head || strings.ContainsAny(src[img.PathSpan.End:head], `"'`) {
		return src
	}
	title := ""
	if width > 0 {
		title = ` "width=` + strconv.Itoa(width) + `"`
	}
	return replace(src, img.Span, m[1]+title+m[3])
}

// DeleteImage removes an image reference, with its line when it was alone on it.
// It refuses when the image is all the slide has.
func DeleteImage(src string, slide, image int) string {
	img := slideAt(src, slide).Image(image)
	if img == nil {
		return src
	}
	start := strings.LastIndexByte(src[:img.Span.Start], '\n') + 1
	end := len(src)
	if i := strings.IndexByte(src[img.Span.End:], '\n'); i >= 0 {
		end = img.Span.End + i
	}
	if strings.TrimSpace(src[start:img.Span.Start]) != "" || strings.TrimSpace(src[img.Span.End:end]) != "" {
		return keepSlides(src, replace(src, img.Span, ""))
	}
	if end < len(src) {
		end++
	}
	// Do not leave a blank line at the top of the body or two in a row.
	above := ""
	if start > 0 {
		above = strings.TrimSpace(src[strings.LastIndexByte(src[:start-1], '\n')+1 : start])
	}
	if above == "" || above == "---" {
		if strings.HasPrefix(src[end:], "\r\n") {
			end += 2
		} else if strings.HasPrefix(src[end:], "\n") {
			end++
		}
	}
	return keepSlides(src, replace(src, Span{start, end}, ""))
}

// InsertImage adds image markdown on its own line at the end of a slide, so in
// its last column when it has columns. It returns the new image's index, -1
// when nothing was added.
func InsertImage(src string, slide int, markdown string) (string, int) {
	s := slideAt(src, slide)
	md := strings.TrimSpace(markdown)
	if s == nil || md == "" {
		return src, -1
	}
	body := strings.ReplaceAll(src[s.Body.Start:s.Body.End], "\r\n", "\n")
	sep := "\n\n"
	if strings.HasSuffix(body, "\n\n") {
		sep = ""
	} else if strings.HasSuffix(body, "\n") {
		sep = "\n"
	}
	if s.Body.End < len(src) {
		md += "\n" // an empty line before the next slide, as before
	}
	return insert(src, s.Body.End, withEOL(src, sep+md)), len(s.Images)
}

// SlideText returns the source of a text region with "\n" line ends, to seed an
// editor.
func SlideText(src string, slide int, region TextRegion, index int) (string, bool) {
	t, ok := slideAt(src, slide).Text(region, index)
	if !ok {
		return "", false
	}
	return strings.ReplaceAll(src[t.Span.Start:t.Span.End], "\r\n", "\n"), true
}

// SetText replaces a text region with what was typed. Titles and headings are
// kept to one line. A lead, column or callout without text gets it where its text
// belongs.
func SetText(src string, slide int, region TextRegion, index int, value string) string {
	s := slideAt(src, slide)
	t, ok := s.Text(region, index)
	if !ok {
		return addText(src, s, region, index, value)
	}
	switch region {
	case TitleText, ColumnHeadingText:
		value = strings.NewReplacer("\r\n", " ", "\n", " ").Replace(value)
	}
	if region == ColumnHeadingText && value != "" && strings.HasSuffix(src[:t.Span.Start], "||") {
		value = " " + value // a bare "||" needs the space to stay a marker
	}
	return replace(src, t.Span, withEOL(src, value))
}

// addText gives a region that has no text its first.
func addText(src string, s *SlideLayout, region TextRegion, index int, value string) string {
	if s == nil || strings.TrimSpace(value) == "" {
		return src
	}
	switch region {
	case LeadText:
		return insert(src, s.Body.Start, withEOL(src, value+"\n\n"))
	case ColumnBodyText:
		if index >= 0 && index < len(s.Columns) {
			return insert(src, s.lines[s.Columns[index].HeadingLine].end(), withEOL(src, "\n\n"+value))
		}
	case NodeBodyText:
		if e := s.Element(KindNode, index); e != nil {
			return insert(src, e.AttrSpan.End, withEOL(src, "\n"+value))
		}
	}
	return src
}

// yamlValue is v as a YAML scalar on one line: bare where that reads back as v,
// else double-quoted.
func yamlValue(v string) string {
	var m map[string]string
	if !strings.ContainsAny(v, "\r\n") && yaml.Unmarshal([]byte("k: "+v), &m) == nil && m["k"] == v {
		return v
	}
	// Every escape Quote writes is one YAML's double-quoted style reads.
	return strconv.Quote(v)
}

func indent(s string) int { return len(s) - len(strings.TrimLeft(s, " \t")) }

// yamlEntry finds the first "key:" line of the block and the end of its entry,
// which takes in the deeper-indented lines that continue it.
func yamlEntry(src string, block Span, key string) (entry Span, valueStart int, ok bool) {
	re := regexp.MustCompile(`^\s*` + regexp.QuoteMeta(key) + `:[ \t]*`)
	lines := strings.Split(src[block.Start:block.End], "\n")
	off := block.Start
	for i, text := range lines {
		content := strings.TrimSuffix(text, "\r")
		if m := re.FindString(content); m != "" {
			entry = Span{off, off + len(content)}
			next := off + len(text) + 1
			for _, l := range lines[i+1:] {
				c := strings.TrimSuffix(l, "\r")
				if strings.TrimSpace(c) != "" {
					if indent(c) <= indent(content) {
						break
					}
					entry.End = next + len(c)
				}
				next += len(l) + 1
			}
			return entry, off + len(m), true
		}
		off += len(text) + 1
	}
	return Span{}, 0, false
}

// removeEntry takes out an entry and one newline next to it.
func removeEntry(src string, block, entry Span) string {
	for _, nl := range []string{"\r\n", "\n"} {
		if strings.HasPrefix(src[entry.End:], nl) {
			return replace(src, Span{entry.Start, entry.End + len(nl)}, "")
		}
	}
	for _, nl := range []string{"\r\n", "\n"} {
		if entry.Start-len(nl) >= block.Start && strings.HasSuffix(src[:entry.Start], nl) {
			return replace(src, Span{entry.Start - len(nl), entry.End}, "")
		}
	}
	return replace(src, entry, "")
}

func appendEntry(src string, block Span, text string) string {
	if block.End > block.Start && src[block.End-1] != '\n' {
		text = eol(src) + text
	}
	return insert(src, block.End, text)
}

// patchKey sets, replaces or (with a blank value) removes one key of the YAML
// block at span, leaving the other lines as they are.
func patchKey(src string, block Span, key, value string) string {
	v := strings.TrimSpace(value)
	entry, at, ok := yamlEntry(src, block, key)
	switch {
	case !ok && v == "":
		return src
	case !ok:
		return appendEntry(src, block, key+": "+yamlValue(v))
	case v == "":
		return removeEntry(src, block, entry)
	}
	text := yamlValue(v)
	if src[at-1] == ':' {
		text = " " + text
	}
	return replace(src, Span{at, entry.End}, text)
}

// PatchFrontmatter sets or (with a blank value) removes one key of a YAML block
// given without its "---" lines.
func PatchFrontmatter(block, key, value string) string {
	return patchKey(block, Span{0, len(block)}, key, value)
}

// SetDeckKey sets or removes one key of the deck's YAML block.
func SetDeckKey(src, key, value string) string {
	blocks := splitBlocks(src)
	if len(blocks) < 2 {
		return src
	}
	return patchKey(src, Span{blocks[1].start, blocks[1].end}, key, value)
}

// addConfig gives a slide that has no config block one holding entry.
func addConfig(src string, s *SlideLayout, entry string) string {
	text := entry + "\n---\n"
	if s.bodyTurn {
		// An empty block first, or the config would be read as a slide.
		text = "---\n" + text
	}
	return insert(src, s.Body.Start, withEOL(src, text))
}

// SetSlideConfig sets one key of a slide's config, adding the block when the
// slide has none. A blank value removes the key.
func SetSlideConfig(src string, slide int, key, value string) string {
	s := slideAt(src, slide)
	switch {
	case s == nil:
		return src
	case s.Config != nil:
		return patchKey(src, *s.Config, key, value)
	case strings.TrimSpace(value) == "":
		return src
	}
	return addConfig(src, s, key+": "+yamlValue(strings.TrimSpace(value)))
}

// SetSpeakerNotes sets or (with blank notes) removes the slide's speaker notes.
// Notes of several lines are written as a block scalar.
func SetSpeakerNotes(src string, slide int, notes string) string {
	s := slideAt(src, slide)
	if s == nil {
		return src
	}
	v := strings.TrimSpace(strings.ReplaceAll(notes, "\r\n", "\n"))
	entry := ""
	switch {
	case strings.Contains(v, "\n"):
		entry = withEOL(src, "speaker: |\n  "+strings.ReplaceAll(v, "\n", "\n  "))
	case v != "":
		entry = "speaker: " + yamlValue(v)
	}
	if s.Config != nil {
		if old, _, ok := yamlEntry(src, *s.Config, "speaker"); ok {
			if entry == "" {
				return removeEntry(src, *s.Config, old)
			}
			return replace(src, old, entry)
		}
	}
	switch {
	case entry == "":
		return src
	case s.Config != nil:
		return appendEntry(src, *s.Config, entry)
	}
	return addConfig(src, s, entry)
}

// SetSlideCrop writes a slide's crop as an override of the deck's.
func SetSlideCrop(src string, slide int, crop *Crop) string {
	blocks := splitBlocks(src)
	if len(blocks) < 2 {
		return src
	}
	var cfg DeckConfig
	if unmarshal(blocks[1].text(), &cfg) != nil {
		return src
	}
	return SetSlideConfig(src, slide, "crop", FormatCropOverride(crop, ResolveCrop(cfg.Crop, "")))
}

// ApplyCropToDeck makes crop the deck's default and removes the slide's own, so
// it inherits like the others. A nil crop only removes the deck's.
func ApplyCropToDeck(src string, slide int, crop *Crop) string {
	src = SetDeckKey(src, "crop", FormatCrop(crop))
	if crop != nil {
		src = SetSlideConfig(src, slide, "crop", "")
	}
	return src
}

// SlideSpans is the whole source of each slide, from the "---" line that opens
// it to the next slide's.
func SlideSpans(src string) []Span {
	l := Locate(src)
	if l == nil {
		return nil
	}
	spans := make([]Span, len(l.Slides))
	for i, s := range l.Slides {
		spans[i] = Span{s.sep, len(src)}
		if i > 0 {
			spans[i-1].End = s.sep
		}
	}
	return spans
}

// movable gives a slide that shares its "---" line with the deck block one of
// its own, so that it can be moved or removed.
func movable(src string) string {
	s := slideAt(src, 0)
	if s == nil || !s.bodyTurn {
		return src
	}
	text := "---\n"
	if isConfig(src[s.Body.Start:s.Body.End]) {
		text = "---\ntitle: \"\"\n---\n" // or its text would become a config
	}
	return insert(src, s.Body.Start, withEOL(src, text))
}

// onWholeLines runs a slide edit with the last line ended, and puts the source
// back without a final newline if it had none.
func onWholeLines(src string, edit func(string, []Span) string) string {
	open := !strings.HasSuffix(src, "\n")
	in := src
	if open {
		in += eol(src)
	}
	out := edit(in, SlideSpans(in))
	if out == in {
		return src
	}
	if open {
		out = strings.TrimSuffix(strings.TrimSuffix(out, "\n"), "\r")
	}
	return out
}

// DeleteSlide removes slide i. The last slide of a deck is not removed.
func DeleteSlide(src string, i int) string {
	if n := len(SlideSpans(src)); n <= 1 || i < 0 || i >= n {
		return src
	}
	return onWholeLines(movable(src), func(src string, spans []Span) string {
		return replace(src, spans[i], "")
	})
}

// DuplicateSlide inserts a copy of slide i after it.
func DuplicateSlide(src string, i int) string {
	if n := len(SlideSpans(src)); i < 0 || i >= n {
		return src
	}
	return onWholeLines(movable(src), func(src string, spans []Span) string {
		return insert(src, spans[i].End, src[spans[i].Start:spans[i].End])
	})
}

// MoveSlide moves slide from so that it becomes slide to.
func MoveSlide(src string, from, to int) string {
	if n := len(SlideSpans(src)); from == to || min(from, to) < 0 || max(from, to) >= n {
		return src
	}
	return onWholeLines(movable(src), func(src string, spans []Span) string {
		chunk := src[spans[from].Start:spans[from].End]
		at := spans[to].Start
		if to > from {
			at = spans[to].End - len(chunk)
		}
		return insert(replace(src, spans[from], ""), at, chunk)
	})
}

// InsertSlide inserts a new slide after slide i, or the first one into a deck
// that has none.
func InsertSlide(src string, i int) string {
	if len(SlideSpans(src)) == 0 && len(splitBlocks(src)) > 1 {
		return strings.TrimRight(src, "\r\n") + withEOL(src, "\n\n---\ntitle: New Slide\n---\nNew slide content.\n")
	}
	return onWholeLines(src, func(src string, spans []Span) string {
		if i < 0 || i >= len(spans) {
			return src
		}
		return insert(src, spans[i].End, withEOL(src, "---\ntitle: New Slide\n---\nNew slide content.\n"))
	})
}
