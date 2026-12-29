package editors

import (
	"context"
	"regexp"
	"unicode/utf8"
)

// LinkSuggestion is one page a host offers for a markdown link.
// Target is written between the parentheses; Title is shown beside it.
type LinkSuggestion struct{ Target, Title string }

// LinkSource supplies link targets when the user types a markdown link.
//
// **invariant:** SuggestLinks runs on the UI goroutine; it only reads memory
// the host already holds and never blocks on I/O; it returns at most limit
// suggestions in the order to show them.
type LinkSource interface {
	SuggestLinks(query string, limit int) []LinkSuggestion
}

// linkQueryRe matches the literal markdown link syntax typed so far, ending
// at the caret: `[text](query`. Brackets and newlines cannot appear in the
// link text; parentheses and whitespace cannot appear in the destination.
var linkQueryRe = regexp.MustCompile(`\[([^\[\]\n]+)\]\(([^()\s]*)$`)

// linkQueryAt reports whether the caret sits at the end of a markdown link
// prefix in a plain text run, returning the destination typed so far and the
// position of the opening bracket.
func linkQueryAt(root Node, pos Position) (query string, open Position, ok bool) {
	_, query, open, ok = linkQueryMatch(root, pos)
	return query, open, ok
}

// linkQueryMatch is linkQueryAt plus the link text, which accepting a
// suggestion needs to turn the literal syntax into a link.
func linkQueryMatch(root Node, pos Position) (text, query string, open Position, ok bool) {
	leaf, isText := FindNode(root, pos.NodeID).(*TextRunNode)
	if !isText {
		return "", "", Position{}, false
	}
	if v, _ := leaf.Attr("code").(bool); v {
		return "", "", Position{}, false
	}
	if u, _ := leaf.Attr("linkURL").(string); u != "" {
		return "", "", Position{}, false
	}
	runes := []rune(leaf.Text())
	off := pos.Offset
	if off < 0 {
		off = 0
	}
	if off > len(runes) {
		off = len(runes)
	}
	prefix := string(runes[:off])
	m := linkQueryRe.FindStringSubmatchIndex(prefix)
	if m == nil {
		return "", "", Position{}, false
	}
	openOff := utf8.RuneCountInString(prefix[:m[0]])
	return prefix[m[2]:m[3]], prefix[m[4]:m[5]],
		Position{NodeID: leaf.NodeID(), Offset: openOff}, true
}

// Complete satisfies Completer with the host's link suggestions while the
// caret sits at the end of a typed markdown link destination. The host
// answers synchronously from memory it already holds, so the 20-item cap is
// the only limit needed here.
func (f MarkdownFlavor) Complete(ctx context.Context, root Node, pos Position) []CompletionItem {
	if f.Links == nil {
		return nil
	}
	query, _, ok := linkQueryAt(root, pos)
	if !ok {
		return nil
	}
	suggestions := f.Links.SuggestLinks(query, 20)
	if len(suggestions) == 0 {
		return nil
	}
	items := make([]CompletionItem, 0, len(suggestions))
	for _, s := range suggestions {
		items = append(items, CompletionItem{
			Label:      s.Target,
			Detail:     s.Title,
			InsertText: s.Target,
		})
	}
	return items
}

// completionPrefix satisfies prefixCompleter with the link destination typed
// so far; an empty destination right after `](` is a valid trigger.
func (MarkdownFlavor) completionPrefix(root Node, pos Position) (string, bool) {
	query, _, ok := linkQueryAt(root, pos)
	return query, ok
}

// finishCompletion turns the just-inserted literal `[text](target` into a
// linked run so the writer emits `[text](target)`, inside completionAccept's
// undo group so one undo restores the typed prefix.
func (MarkdownFlavor) finishCompletion(e *Editor) {
	caret := e.Selection.Focus
	text, target, open, ok := linkQueryMatch(e.Doc, caret)
	if !ok {
		return
	}
	e.SetLink(Range{Anchor: open, Focus: caret}, text, target)
}

// LinkChecker is implemented by a LinkSource that can also say whether a
// target resolves to something. The link dialog shows the sentence beside the
// target field; a host that knows its pages implements it on the same value it
// passes as MarkdownFlavor.Links.
//
// **invariant:** CheckLink runs on the UI goroutine, on every key typed into the
// field, and only reads memory; it returns "" when the target is fine, else one
// short sentence to show.
type LinkChecker interface {
	CheckLink(target string) string
}

// linkSource is the optional Flavor seam the link dialog reads suggestions and
// target checks through. It is unexported so a flavor outside the package
// cannot claim it by accident, and it is declared as an interface value rather
// than a method on Flavor so PlainTextFlavor and the rest need no stub.
func (f MarkdownFlavor) linkSource() LinkSource { return f.Links }

// flavorLinkSource returns fl's link source, if any. GlimmerDocFlavor embeds
// MarkdownFlavor, so it answers through the embedded method.
func flavorLinkSource(fl Flavor) LinkSource {
	if s, ok := fl.(interface{ linkSource() LinkSource }); ok {
		return s.linkSource()
	}
	return nil
}
