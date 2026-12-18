package editors

import (
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TextAttr lives in render.

// RichTextFlavor implements rich-text editing. Block model: DocNode → ParagraphNode (with optional
// "headerLevel"/"listType" attrs) → TextRunNode (with "bold"/"italic"/
// "underline"/"colorKey"/"bgColorKey"/"fontSize" attrs).
//
// Parse treats input as plain text — rich-text has no canonical source
// format, so the doc is the truth and Parse is only meaningful for
// initializing from plain text. Serialize emits a markdown-ish dump.
//
// **invariant:** none — RichTextFlavor carries no mutable state; all
// editing state lives in the document tree.
type RichTextFlavor struct {
	BaseFlavor
}

func (RichTextFlavor) Name() string { return "richtext" }

func (RichTextFlavor) Parse(src string) Node {
	doc := NewDocNode()
	if src == "" {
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

func (RichTextFlavor) Serialize(root Node) string {
	if root == nil {
		return ""
	}
	var b strings.Builder
	for i, ch := range root.Children() {
		if i > 0 {
			b.WriteByte('\n')
		}
		// Heading prefix.
		if hl, ok := ch.Attr("headerLevel").(int); ok && hl > 0 {
			for k := 0; k < hl && k < 6; k++ {
				b.WriteByte('#')
			}
			b.WriteByte(' ')
		}
		// List bullet.
		if lt, ok := ch.Attr("listType").(string); ok {
			switch lt {
			case "bullet":
				b.WriteString("- ")
			case "ordered":
				b.WriteString("1. ")
			}
		}
		// Walk inline runs and emit minimal markdown for marks.
		// Boundary whitespace stays outside the delimiters (see
		// emitMarkedSpan in flavor_markdown.go): `**fancy,** ` re-parses,
		// `**fancy, **` does not. This dump is export-quality markdown
		// for the marks it covers; it is still not a full parseable
		// source — RichTextFlavor.Parse treats input as plain text, so
		// only a markdown-consuming host recovers the marks.
		//
		// Lossy by design: underline, colorKey, bgColorKey, fontSize, and
		// fontFamily have no markdown spelling and are dropped from the
		// dump — their text is always kept. The in-tree attrs remain the
		// truth; the dump is an export, not a persistence format.
		for _, leaf := range ch.Children() {
			text := leaf.Text()
			if text == "" {
				continue
			}
			pre, post := "", ""
			if v, _ := leaf.Attr("bold").(bool); v {
				pre += "**"
				post = "**" + post
			}
			if v, _ := leaf.Attr("italic").(bool); v {
				pre += "_"
				post = "_" + post
			}
			if pre == "" {
				b.WriteString(text)
				continue
			}
			lead := text[:len(text)-len(strings.TrimLeft(text, " \t"))]
			text = strings.TrimLeft(text, " \t")
			trail := text[len(strings.TrimRight(text, " \t")):]
			text = strings.TrimRight(text, " \t")
			if text == "" {
				b.WriteString(lead + trail)
				continue
			}
			b.WriteString(lead)
			b.WriteString(pre)
			b.WriteString(text)
			b.WriteString(post)
			b.WriteString(trail)
		}
	}
	return b.String()
}

func (RichTextFlavor) Mode() FlavorMode    { return ModeProportional }
func (RichTextFlavor) SoftWrap() bool      { return true }
func (RichTextFlavor) SupportsFonts() bool { return true }

func (RichTextFlavor) Commands() []Command {
	return []Command{
		{
			Label:        "Bold",
			Icon:         theme.IconFormatBold,
			ShortcutKey:  core.KeyB,
			ShortcutMods: core.ModPrimary,
			Apply:        func(e *Editor) { e.ToggleMark("bold") },
			IsActive:     func(e *Editor) bool { return markActiveAtCaret(e, "bold") },
		},
		{
			Label:        "Italic",
			Icon:         theme.IconFormatItalic,
			ShortcutKey:  core.KeyI,
			ShortcutMods: core.ModPrimary,
			Apply:        func(e *Editor) { e.ToggleMark("italic") },
			IsActive:     func(e *Editor) bool { return markActiveAtCaret(e, "italic") },
		},
		{
			Label:        "Underline",
			Icon:         theme.IconFormatUnderlined,
			ShortcutKey:  core.KeyU,
			ShortcutMods: core.ModPrimary,
			Apply:        func(e *Editor) { e.ToggleMark("underline") },
			IsActive:     func(e *Editor) bool { return markActiveAtCaret(e, "underline") },
		},
		{Label: "H1", Apply: func(e *Editor) { e.ToggleHeader(1) }},
		{Label: "H2", Apply: func(e *Editor) { e.ToggleHeader(2) }},
		{Label: "•", Apply: func(e *Editor) { e.ToggleListType("bullet") }},
		{Label: "1.", Apply: func(e *Editor) { e.ToggleListType("ordered") }},
	}
}

func (f RichTextFlavor) Keymap() Keymap {
	return Keymap{
		{Key: core.KeyB, Mods: core.ModPrimary, Run: func(e *Editor) bool { e.ToggleMark("bold"); return true }},
		{Key: core.KeyI, Mods: core.ModPrimary, Run: func(e *Editor) bool { e.ToggleMark("italic"); return true }},
		{Key: core.KeyU, Mods: core.ModPrimary, Run: func(e *Editor) bool { e.ToggleMark("underline"); return true }},
	}
}

// markActiveAtCaret reports whether the leaf at the current caret has the
// given mark set to true. Used by the toolbar to highlight active buttons.
func markActiveAtCaret(e *Editor, mark string) bool {
	leaf := FindNode(e.Doc, e.Selection.Focus.NodeID)
	if leaf == nil {
		return false
	}
	v, _ := leaf.Attr(mark).(bool)
	return v
}

// textAttrFromNode reads a TextRunNode's attrs into a render.TextAttr suitable
// for render.DrawRichStyledText. Used by ParagraphNode.Paint when the flavor
// supports rich runs.
func textAttrFromNode(n Node) render.TextAttr {
	attrs := n.Attrs()
	if attrs == nil {
		return render.TextAttr{FontSize: render.BasicTextHeight}
	}
	out := render.TextAttr{FontSize: render.BasicTextHeight}
	if v, ok := attrs["bold"].(bool); ok {
		out.Bold = v
	}
	if v, ok := attrs["italic"].(bool); ok {
		out.Italic = v
	}
	if v, ok := attrs["underline"].(bool); ok {
		out.Underline = v
	}
	if v, ok := attrs["strike"].(bool); ok {
		out.Strikethrough = v
	}
	if v, ok := attrs["colorKey"].(string); ok {
		out.ColorKey = v
	}
	if v, ok := attrs["bgColorKey"].(string); ok {
		out.BgColorKey = v
	}
	if v, ok := attrs["fontSize"].(int); ok && v > 0 {
		out.FontSize = v
	}
	if v, ok := attrs["fontFamily"].(string); ok && v != "" {
		out.FontFamily = v
		out.Proportional = true // custom faces are always proportional
	}
	return out
}
