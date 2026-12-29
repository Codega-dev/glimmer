package editors

import (
	"strings"

	"github.com/ricochet2200/glimmer/anchors"
)

// Heading is one heading of a document.
type Heading struct {
	// Node is the heading's paragraph.
	Node Node
	// Level is 1 to 6.
	Level int
	// Text is what the heading says, without markup.
	Text string
	// Anchor is the fragment that leads to it (see package anchors), "" for a
	// heading with nothing to name it by.
	Anchor string
}

// Headings lists the headings of a document tree in document order, at any
// depth: those in block quotes and list items too.
//
// **Ensures:** Anchor is what ScrollToAnchor finds the heading by and what a
// printed link to it uses.
func Headings(doc Node) []Heading {
	var out []Heading
	var names anchors.Namer
	walkNodes(doc, func(n Node) bool {
		para, ok := n.(*ParagraphNode)
		if !ok {
			return !n.IsLeaf()
		}
		if level, _ := para.Attr("headerLevel").(int); level > 0 {
			// The text is in the paragraph's runs, not on the paragraph. A picture
			// or an icon says nothing.
			text := strings.TrimSpace(strings.ReplaceAll(blockSourceText(para), embedReplacementChar, ""))
			out = append(out, Heading{Node: para, Level: level, Text: text, Anchor: names.Name(text)})
		}
		return !para.IsLeaf()
	})
	return out
}
