package editors

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Format rules of the markdown flavor. They are properties of the format, not
// of any one app: raw text that no renderer draws as typed, a backslash that
// ends a paragraph, and an icon address no icon set knows. They run from
// MarkdownFlavor.Validate on surfaces that turn FrontMatter on (pages and
// documents) and nowhere else, so chat and ticket bodies, plain-text and code
// flavors never get them. Each finding is advisory text for the author with
// quick fixes that edit through the OpLog, so one Undo reverts a fix.

// FormatRuleSource is the Diagnostic.Source of the format rules.
const FormatRuleSource = "markdown.format"

// IconLookup is the host's view of its icon sets. For an image address it
// reports whether the address is an icon address at all (isIcon), and if so
// whether some set knows it (known). suggestions are up to three full
// replacement addresses nearest to an unknown one; the rule offers one fix for
// each. A plain image address answers isIcon false and is never examined.
type IconLookup func(address string) (isIcon, known bool, suggestions []string)

// htmlElementNames lists the HTML element names that count as real raw HTML: the
// living standard's elements, the foreign roots svg and math, and the obsolete
// elements browsers still recognise. A tag with any other name is not an
// element, so a renderer draws nothing for it.
var htmlElementNames = map[string]bool{
	"a": true, "abbr": true, "acronym": true, "address": true, "applet": true, "area": true,
	"article": true, "aside": true, "audio": true, "b": true, "base": true, "basefont": true,
	"bdi": true, "bdo": true, "bgsound": true, "big": true, "blink": true, "blockquote": true,
	"body": true, "br": true, "button": true, "canvas": true, "caption": true, "center": true,
	"cite": true, "code": true, "col": true, "colgroup": true, "data": true, "datalist": true,
	"dd": true, "del": true, "details": true, "dfn": true, "dialog": true, "dir": true,
	"div": true, "dl": true, "dt": true, "em": true, "embed": true, "fieldset": true,
	"figcaption": true, "figure": true, "font": true, "footer": true, "form": true, "frame": true,
	"frameset": true, "h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true,
	"head": true, "header": true, "hgroup": true, "hr": true, "html": true, "i": true,
	"iframe": true, "img": true, "input": true, "ins": true, "kbd": true, "label": true,
	"legend": true, "li": true, "link": true, "main": true, "map": true, "mark": true,
	"marquee": true, "math": true, "menu": true, "meta": true, "meter": true, "nav": true,
	"nobr": true, "noembed": true, "noframes": true, "noscript": true, "object": true, "ol": true,
	"optgroup": true, "option": true, "output": true, "p": true, "param": true, "picture": true,
	"plaintext": true, "pre": true, "progress": true, "q": true, "rp": true, "rt": true,
	"ruby": true, "s": true, "samp": true, "script": true, "search": true, "section": true,
	"select": true, "slot": true, "small": true, "source": true, "span": true, "strike": true,
	"strong": true, "style": true, "sub": true, "summary": true, "sup": true, "svg": true,
	"table": true, "tbody": true, "td": true, "template": true, "textarea": true, "tfoot": true,
	"th": true, "thead": true, "time": true, "title": true, "tr": true, "track": true, "tt": true,
	"u": true, "ul": true, "var": true, "video": true, "wbr": true, "xmp": true,
}

// htmlNonRenderingNames are real elements that draw nothing, so a placeholder
// using one vanishes just like an unknown tag.
var htmlNonRenderingNames = map[string]bool{
	"base": true, "head": true, "link": true, "meta": true, "noscript": true,
	"script": true, "style": true, "template": true, "title": true,
}

// rawTagRE matches one raw-HTML open, self-closing or closing tag as CommonMark
// defines it (group 2 is the name). Anything else, such as `<First Name, Last Name>`,
// is shown as text by every renderer.
var rawTagRE = regexp.MustCompile(`<(/?)([A-Za-z][A-Za-z0-9-]*)(?:\s+[A-Za-z_:][A-Za-z0-9_.:-]*(?:\s*=\s*(?:[^\s"'=<>\x60]+|'[^']*'|"[^"]*"))?)*\s*/?>`)

// rawCommentRE matches an HTML comment, which draws nothing by design.
var rawCommentRE = regexp.MustCompile(`(?s)<!--.*?-->`)

// hiddenHTMLTag reports whether a tag name is one the page hides: not an HTML
// element, or one that draws nothing.
func hiddenHTMLTag(name string) bool {
	name = strings.ToLower(name)
	return !htmlElementNames[name] || htmlNonRenderingNames[name]
}

// FirstHiddenTag returns the first tag in raw-HTML source that a renderer hides:
// one whose name is no HTML element, or an element that draws nothing. Comments
// are ignored. ok is false when every tag is a drawn element.
//
// It is the hidden-HTML rule of MarkdownFlavor.Validate, for a program that
// checks files no editor has open.
func FirstHiddenTag(data string) (tag string, ok bool) {
	data = rawCommentRE.ReplaceAllString(data, "")
	for _, loc := range rawTagRE.FindAllStringSubmatchIndex(data, -1) {
		if hiddenHTMLTag(data[loc[4]:loc[5]]) {
			return data[loc[0]:loc[1]], true
		}
	}
	return "", false
}

// clipForMessage shortens s to at most 60 runes, ending in an ellipsis when cut.
func clipForMessage(s string) string {
	if utf8.RuneCountInString(s) <= 60 {
		return s
	}
	return string([]rune(s)[:57]) + "…"
}

// formatRuleDiagnostics runs the three format rules over root.
//
// **Requires:** root is a document tree the flavor parsed; it is not mutated.
// **Ensures:** one diagnostic per finding, in document order, each Source FormatRuleSource.
// Raw HTML is examined only as a raw leaf (code spans, fenced and indented code, escaped
// `\<` and table cells never are). The icon rule runs only when f.IconLookup is set.
func (f MarkdownFlavor) formatRuleDiagnostics(root Node) []Diagnostic {
	var out []Diagnostic
	var walk func(n Node)
	walk = func(n Node) {
		switch v := n.(type) {
		case *ParagraphNode:
			out = append(out, f.paragraphRules(v)...)
			return
		case *EmbedNode, *CodeBlockNode:
			return
		}
		for _, c := range n.Children() {
			walk(c)
		}
	}
	walk(root)
	return out
}

// paragraphRules applies the three rules to one paragraph or heading.
func (f MarkdownFlavor) paragraphRules(p *ParagraphNode) []Diagnostic {
	var out []Diagnostic
	leaves := LeavesInOrder(p)
	for _, leaf := range leaves {
		eb, ok := leaf.(*EmbedNode)
		if !ok {
			continue
		}
		whole := Range{
			Anchor: Position{NodeID: eb.NodeID(), Offset: 0},
			Focus:  Position{NodeID: eb.NodeID(), Offset: 1},
		}
		switch eb.Kind() {
		case "raw":
			if d, ok := hiddenHTMLDiagnostic(eb, whole); ok {
				out = append(out, d)
			}
		case "image":
			if d, ok := f.unknownIconDiagnostic(eb, whole); ok {
				out = append(out, d)
			}
		}
	}
	if d, ok := trailingBackslashDiagnostic(p, leaves); ok {
		out = append(out, d)
	}
	return out
}

// hiddenHTMLDiagnostic reports a raw leaf holding a tag that is not a drawn
// element. The "Show as text" fix, offered when the source is one line, swaps
// the leaf for the same characters as inline code, keeping bold, italic,
// strike and link marks.
func hiddenHTMLDiagnostic(eb *EmbedNode, r Range) (Diagnostic, bool) {
	data, _ := eb.Attr(rawDataAttr).(string)
	tag, ok := FirstHiddenTag(data)
	if !ok {
		return Diagnostic{}, false
	}
	d := Diagnostic{
		Range:    r,
		Severity: SeverityWarning,
		Message:  fmt.Sprintf("%s looks like an HTML tag, so the page does not show it", clipForMessage(tag)),
		Source:   FormatRuleSource,
	}
	text := strings.TrimRight(data, "\r\n")
	if !strings.ContainsAny(text, "\r\n") {
		id := eb.NodeID()
		marks := markSet{code: true}
		marks.bold, _ = eb.Attr("bold").(bool)
		marks.italic, _ = eb.Attr("italic").(bool)
		marks.strike, _ = eb.Attr("strike").(bool)
		marks.linkURL, _ = eb.Attr("linkURL").(string)
		marks.linkTitle, _ = eb.Attr("linkTitle").(string)
		d.Fixes = []Fix{{
			Label: "Show as text",
			Apply: func(e *Editor) {
				replaceLeaf(e, id, runWithMarks(text, marks))
			},
		}}
	}
	return d, true
}

// unknownIconDiagnostic reports an image whose address the host's IconLookup
// calls an icon address no set knows. It is an error, with one fix per suggested
// address that swaps in an image embed pointing there.
func (f MarkdownFlavor) unknownIconDiagnostic(eb *EmbedNode, r Range) (Diagnostic, bool) {
	if f.IconLookup == nil {
		return Diagnostic{}, false
	}
	url, _ := eb.Attr("url").(string)
	isIcon, known, suggestions := f.IconLookup(url)
	if !isIcon || known {
		return Diagnostic{}, false
	}
	d := Diagnostic{
		Range:    r,
		Severity: SeverityError,
		Message:  fmt.Sprintf("%s is not an icon any icon set knows", clipForMessage(url)),
		Source:   FormatRuleSource,
	}
	if len(suggestions) > 3 {
		suggestions = suggestions[:3]
	}
	id := eb.NodeID()
	alt, _ := eb.Attr("alt").(string)
	title, _ := eb.Attr("title").(string)
	for _, s := range suggestions {
		s := s
		d.Fixes = append(d.Fixes, Fix{
			Label: "Use " + s,
			Apply: func(e *Editor) {
				next := f.newImageEmbed(s, alt)
				if title != "" {
					next.SetAttr("title", title)
				}
				replaceLeaf(e, id, next)
			},
		})
	}
	return d, true
}

// trailingBackslashDiagnostic reports a paragraph whose last text ends in an
// unescaped backslash. A backslash before a line break inside a paragraph is a
// line break and is left alone; at the end of a paragraph it is printed as typed.
// Code runs and paragraphs ending in a leaf that is not text never report. The
// "Remove backslash" fix deletes it with the whitespace before it, or removes a
// paragraph that holds only the backslash.
func trailingBackslashDiagnostic(p *ParagraphNode, leaves []Node) (Diagnostic, bool) {
	var last Node
	for i := len(leaves) - 1; i >= 0; i-- {
		if leaves[i].Text() != "" {
			last = leaves[i]
			break
		}
	}
	run, ok := last.(*TextRunNode)
	if !ok {
		return Diagnostic{}, false
	}
	if code, _ := run.Attr("code").(bool); code {
		return Diagnostic{}, false
	}
	runes := []rune(run.Text())
	pieces := spelledPieces(run)
	if runes[len(runes)-1] != '\\' || pieces[len(pieces)-1].source != "" {
		return Diagnostic{}, false
	}
	at := len(runes) - 1
	msg := "the paragraph ends with a backslash, which the page prints"
	spacer := len(runes) == 1
	if spacer {
		for _, l := range leaves {
			if l != last && l.Text() != "" {
				spacer = false
			}
		}
	}
	if spacer {
		msg = "a line holding only a backslash prints a stray \\ on the page"
	}
	runID, paraID := run.NodeID(), p.NodeID()
	return Diagnostic{
		Range: Range{
			Anchor: Position{NodeID: runID, Offset: at},
			Focus:  Position{NodeID: runID, Offset: at + 1},
		},
		Severity: SeverityWarning,
		Message:  msg,
		Source:   FormatRuleSource,
		Fixes: []Fix{{
			Label: "Remove backslash",
			Apply: func(e *Editor) { removeTrailingBackslash(e, runID, paraID, spacer) },
		}},
	}, true
}

// removeTrailingBackslash deletes the paragraph-ending backslash in run runID
// and the whitespace before it, in one undo step. A spacer paragraph (only the
// backslash) is removed whole when the document keeps another block.
func removeTrailingBackslash(e *Editor, runID, paraID string, spacer bool) {
	run := FindNode(e.Doc, runID)
	if run == nil || !e.effectiveEditable() {
		return
	}
	runes := []rune(run.Text())
	if len(runes) == 0 || runes[len(runes)-1] != '\\' {
		return
	}
	if spacer {
		if parent, _ := FindParent(e.Doc, paraID); parent != nil && len(parent.Children()) > 1 {
			e.beginUndoGroup()
			defer e.endUndoGroup()
			_ = e.applyOp(&OpRemoveNode{NodeID: paraID, AuthorID: e.Author, Stamp: nextLamportTS()})
			return
		}
	}
	from := len(runes) - 1
	for from > 0 && (runes[from-1] == ' ' || runes[from-1] == '\t') {
		from--
	}
	e.DeleteRange(Range{
		Anchor: Position{NodeID: runID, Offset: from},
		Focus:  Position{NodeID: runID, Offset: len(runes)},
	})
}

// replaceLeaf swaps the leaf id for next in its parent as one undo step.
// Nothing happens when the leaf is gone or the editor is read-only.
func replaceLeaf(e *Editor, id string, next Node) {
	if !e.effectiveEditable() {
		return
	}
	parent, idx := FindParent(e.Doc, id)
	if parent == nil {
		return
	}
	e.beginUndoGroup()
	defer e.endUndoGroup()
	_ = e.applyOp(&OpInsertNode{ParentID: parent.NodeID(), Index: idx, Inserted: next, AuthorID: e.Author, Stamp: nextLamportTS()})
	_ = e.applyOp(&OpRemoveNode{NodeID: id, AuthorID: e.Author, Stamp: nextLamportTS()})
}
