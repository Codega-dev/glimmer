package editors

import "strings"

// Compare is compare.
var Compare = compare

// DescribeComparison writes a document of compare out for the tests, a line
// for each block.
func DescribeComparison(doc Node) []string {
	leaves := func(kids []Node) string {
		var b strings.Builder
		for _, l := range kids {
			text := l.Text()
			if eb, ok := l.(*EmbedNode); ok {
				text = "(" + eb.Kind() + ")"
			}
			switch changeKind(l) {
			case suggestIns:
				text = "{+" + text + "+}"
			case suggestDel:
				text = "[-" + text + "-]"
			}
			b.WriteString(text)
		}
		return strings.NewReplacer("-][-", "", "+}{+", "").Replace(b.String())
	}
	var out []string
	for _, n := range doc.Children() {
		switch n := n.(type) {
		case *CodeBlockNode:
			out = append(out, "```\n"+n.CodeText()+"\n```")
		case *ListNode:
			for _, item := range n.Children() {
				for _, line := range DescribeComparison(item) {
					out = append(out, "- "+line)
				}
			}
		case *ContainerNode:
			if n.ChromeKind() == "gap" {
				out = append(out, "…")
				continue
			}
			what := n.Children()[0].Type()
			if kids := n.Children()[0].Children(); len(kids) > 0 {
				what = kids[0].(*EmbedNode).Kind()
			}
			sign := changeSigns[strings.TrimPrefix(n.ChromeKind(), "change-")][:1]
			out = append(out, "<"+sign+what+sign+">")
		default:
			if r := tableEmbedOf(n); r != nil {
				for i, row := range gridOf(n).rows {
					line := "|"
					for col, cell := range row {
						text := cell.md
						r.flavor = MarkdownFlavor{}
						if lines := r.cellLinesAt(tableRowKey(i), col, text); lines != nil {
							text = ""
							for _, l := range lines {
								text += leaves(l.Children())
							}
						}
						line += text + "|"
					}
					out = append(out, line)
				}
				continue
			}
			level, _ := n.Attr("headerLevel").(int)
			line := leaves(n.Children())
			if level > 0 {
				line = strings.Repeat("#", level) + " " + line
			}
			out = append(out, line)
		}
	}
	return out
}
