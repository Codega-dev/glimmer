package editors

import "strings"

// PlainTextFlavor is the trivial flavor: source is split on '\n' into
// paragraphs; each paragraph holds a single TextRunNode. Round-trips
// losslessly. No syntax, no validation, no toolbar.
//
// **invariant:** none — PlainTextFlavor carries no state; all behavior
// is stateless and derived from the document tree.
type PlainTextFlavor struct {
	BaseFlavor
}

func (PlainTextFlavor) Name() string { return "plaintext" }

func (PlainTextFlavor) Parse(src string) Node {
	doc := NewDocNode()
	if src == "" {
		// Empty doc still needs one paragraph + one leaf so the caret has a
		// valid position.
		para := NewParagraphNode()
		para.AppendChild(NewTextRunNode(""))
		doc.AppendChild(para)
		return finishParse(doc)
	}
	for _, line := range strings.Split(src, "\n") {
		para := NewParagraphNode()
		para.AppendChild(NewTextRunNode(line))
		doc.AppendChild(para)
	}
	return finishParse(doc)
}

func (PlainTextFlavor) Serialize(root Node) string {
	if root == nil {
		return ""
	}
	var b strings.Builder
	for i, ch := range root.Children() {
		if i > 0 {
			b.WriteByte('\n')
		}
		// Walk inline children of this paragraph and concat text.
		for _, leaf := range LeavesInOrder(ch) {
			b.WriteString(leaf.Text())
		}
	}
	return b.String()
}
