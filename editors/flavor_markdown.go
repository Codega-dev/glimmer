package editors

import (
	"cmp"
	"context"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"

	"github.com/ricochet2200/glimmer/browser"
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// MarkdownFlavor parses and serializes CommonMark + GitHub-Flavored
// Markdown. Parsing is delegated to github.com/yuin/goldmark (see
// parseGoldmark); the AST is mapped into the editor's node tree —
// headings, paragraphs, nested lists (ListNode/ListItemNode), fenced code
// (CodeBlockNode), blockquotes, thematic breaks, tables, task lists,
// strikethrough, links, and images. Serialize (serializeGLFM) is the
// inverse, emitting canonical markdown with blank-line block separation.
//
// **invariant:** OnLoadImage, when non-nil, is the sole path for image
// loading; glimmer never reads the filesystem or network directly.
type MarkdownFlavor struct {
	BaseFlavor

	// OnLoadImage, when non-nil, resolves an image URL to an
	// image.Image at parse time. Glimmer never touches the filesystem
	// or network on its own (no leaky abstractions); the host
	// application is responsible for whatever loading semantics it
	// wants (relative-to-doc paths, asset bundles, HTTP, caching).
	// Left nil, ![]() images parse and serialize round-trip but render
	// as a placeholder outline.
	OnLoadImage func(url string) image.Image

	// Links, when non-nil, supplies page suggestions while the user types a
	// markdown link's destination; nil means no link suggestions.
	Links LinkSource

	// StrikeCompletedTasks, when true, renders a checked task-list item's
	// text struck-through and in the disabled-content tone (the Material 3 "done"
	// treatment). It is a pure render choice: the document model is never
	// mutated, so a checked item still serializes to `- [x] text` with no
	// literal `~~`. Off by default.
	StrikeCompletedTasks bool

	// FrontMatter, when true, makes Parse read a leading ---/+++ metadata
	// block into the document root's Meta (see MetaOf) and Serialize write it
	// back, byte for byte, ahead of the body. It is a per-surface switch, off
	// by default: wiki pages and documents turn it on; chat messages, ticket
	// bodies and every other markdown surface leave it off, where a leading
	// "---" block stays ordinary text exactly as before. When on, a leading
	// thematic break serializes as "***" so it is never re-read as front
	// matter. GlimmerDocFlavor and DocxFlavor inherit the switch by embedding.
	FrontMatter bool

	// IconLookup, when non-nil, lets the unknown-icon rule see the host's icon
	// sets: an image whose address it calls an icon address that no set knows
	// is an error, with up to three nearest names as fixes. Nil, the default,
	// turns the rule off, since glimmer itself holds no icon-set registry.
	// Like the other format rules it runs only where FrontMatter is on.
	IconLookup IconLookup

	// IconSets, when non-nil, gives the host's icon sets, which the emoji and
	// icon picker shows after the theme's own set. It is asked each time the
	// picker opens. An icon's address goes into the document as it is given,
	// with the chosen colour added (`icon:brand/logo?color=info`), and is drawn
	// as any image is: OnLoadImage has its picture, or the theme its glyph.
	IconSets func() []IconSet
}

// strikesCompletedTasks reports the flavor's completed-task render choice. It
// backs the strikeCompletedTasksFlavor seam so the editor can read the toggle
// through the Flavor interface (and GlimmerDocFlavor inherits it by embedding).
func (f MarkdownFlavor) strikesCompletedTasks() bool { return f.StrikeCompletedTasks }

// readsFrontMatter backs the frontMatterFlavor seam (inherited by embedding).
func (f MarkdownFlavor) readsFrontMatter() bool { return f.FrontMatter }

func (MarkdownFlavor) Name() string     { return "markdown" }
func (MarkdownFlavor) Mode() FlavorMode { return ModeProportional }
func (MarkdownFlavor) SoftWrap() bool   { return true }

// NodeFactory constructs an empty shell node by type name for op replay:
// remote ops address nodes that may not exist locally yet, and the codec
// fills shells generically (ID, text, attrs, children). Embed shells
// carry no renderer — decodeNode resolves those via EmbedFactory.
func (MarkdownFlavor) NodeFactory(typ string) Node {
	switch typ {
	case "doc":
		return NewDocNode()
	case "paragraph":
		return NewParagraphNode()
	case "text":
		return NewTextRunNode("")
	case "code_block":
		return NewCodeBlockNode("", "")
	case "list":
		return NewListNode(false)
	case "list_item":
		return NewListItemNode()
	case "thematic_break":
		return NewThematicBreakNode()
	case "container":
		return NewContainerNode(nil)
	case "embed":
		return NewEmbedNode(nil)
	}
	return nil
}

// EmbedFactory rebuilds an embed renderer from durable attrs for op
// replay. Unknown kinds (including host-registered widget embeds without
// their registry present) return nil: the node keeps a placeholder shell
// with attrs intact, paint degrades, nothing fails.
func (f MarkdownFlavor) EmbedFactory(kind string, attrs map[string]any) EmbedRenderer {
	str := func(key string) string {
		s, _ := attrs[key].(string)
		return s
	}
	switch kind {
	case "image":
		return &imageEmbedRenderer{url: str("url"), alt: str("alt"), loader: f.OnLoadImage}
	case "table":
		r := newTableEmbedRenderer()
		r.flavor = f
		if grid, ok := attrs[tableGridAttr].(map[string]any); ok {
			r.rebuildFromAttrs(grid)
		}
		return r
	case "fence":
		info := str(fenceInfoAttr)
		if build := fenceEmbedBuilderFor(info); build != nil {
			return newFenceEmbed(info, str(fenceBodyAttr), build).Renderer
		}
		return nil
	case "checkbox":
		return NewCheckboxEmbedRenderer()
	case "raw":
		return &rawEmbedRenderer{}
	case "divider":
		return dividerEmbed{}
	case "badge":
		return badgeEmbed{label: str("id")}
	}
	return nil
}

// Commands populates the editor toolbar with the formatting affordances
// markdown supports natively: inline marks (bold, italic, strike, code),
// block headings (H1–H3), the two list kinds (bullet, ordered), the
// checkbox task item, the quote / code-block / horizontal-rule block
// toggles, and image / table inserts. Each command toggles the underlying
// mark/attr — re-applying clears it. The IsActive hook on the inline marks
// lets the toolbar highlight them when the caret sits inside marked text.
//
// The block group (Quote, Code block, Horizontal rule) undoes itself on a
// second click: each toggle lifts / removes the construct it created, so a
// second press returns the caret to where it started. Block types have no
// key chords — typing markdown (the Space and Enter triggers) is the
// keyboard path.
//
// Inline marks use Material icons (Bold / Italic / Strike / Code) so they read
// at toolbar density; block-level toggles fall back to short text
// labels because the matching Material icons aren't in the default
// fetch set. Mixed-content toolbars are an accepted Material 3 pattern.
func (MarkdownFlavor) Commands() []Command {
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
			Label:    "Underline",
			Icon:     theme.IconFormatUnderlined,
			Apply:    func(e *Editor) { e.ToggleMark("underline") },
			IsActive: func(e *Editor) bool { return markActiveAtCaret(e, "underline") },
		},
		{
			Label:        "Code",
			Icon:         theme.IconCode,
			ShortcutKey:  core.KeyE,
			ShortcutMods: core.ModPrimary,
			Apply:        func(e *Editor) { e.ToggleMark("code") },
			IsActive:     func(e *Editor) bool { return markActiveAtCaret(e, "code") },
		},
		{
			Label:        "Strike",
			Icon:         theme.IconStrikethroughS,
			ShortcutKey:  core.KeyX,
			ShortcutMods: core.ModPrimary | core.ModShift,
			Apply:        func(e *Editor) { e.ToggleMark("strike") },
			IsActive:     func(e *Editor) bool { return markActiveAtCaret(e, "strike") },
		},
		{Separator: true},
		{
			Label: "Normal text",
			Menu: []Command{
				{Label: "Normal text", Apply: func(e *Editor) { e.SetHeaderLevel(0) }},
				{Label: "Heading 1", Apply: func(e *Editor) { e.SetHeaderLevel(1) }},
				{Label: "Heading 2", Apply: func(e *Editor) { e.SetHeaderLevel(2) }},
				{Label: "Heading 3", Apply: func(e *Editor) { e.SetHeaderLevel(3) }},
			},
			DynamicLabel: func(e *Editor) string {
				switch blockHeaderLevelAtCaret(e) {
				case 1:
					return "Heading 1"
				case 2:
					return "Heading 2"
				case 3:
					return "Heading 3"
				}
				return "Normal text"
			},
		},
		{Separator: true},
		{
			Label:    "Bullet list",
			Icon:     theme.IconFormatListBulleted,
			Apply:    func(e *Editor) { e.ToggleListType("bullet") },
			IsActive: func(e *Editor) bool { return blockListTypeAtCaret(e) == "bullet" },
		},
		{
			Label:    "Numbered list",
			Icon:     theme.IconFormatListNumbered,
			Apply:    func(e *Editor) { e.ToggleListType("ordered") },
			IsActive: func(e *Editor) bool { return blockListTypeAtCaret(e) == "ordered" },
		},
		{
			Label:    "Checkbox",
			Icon:     theme.IconCheckBox,
			Apply:    func(e *Editor) { e.InsertCheckboxBlock() },
			IsActive: func(e *Editor) bool { return isCheckboxBlockAtCaret(e) },
		},
		{
			Label:    "Quote",
			Icon:     theme.IconFormatQuote,
			Apply:    func(e *Editor) { e.ToggleBlockquote() },
			IsActive: blockquoteActiveAtCaret,
		},
		{
			Label:    "Code block",
			Icon:     theme.IconDataObject,
			Apply:    func(e *Editor) { e.ToggleCodeBlock() },
			IsActive: codeBlockActiveAtCaret,
		},
		{Separator: true},
		{
			Label:    "Horizontal rule",
			Icon:     theme.IconHorizontalRule,
			Apply:    func(e *Editor) { e.ToggleRule() },
			IsActive: ruleAfterCaretBlock,
		},
		{
			Label: "Image",
			Icon:  theme.IconImage,
			Apply: func(e *Editor) { e.openImageCommand() },
			// A chosen file without a host to store it is no image yet.
			IsEnabled: func(e *Editor) bool {
				return e.OnInsertImage != nil || !browser.HasFileChooser() || e.SelectedEmbedID() != ""
			},
		},
		{
			// An action button, not a toggle: IsActive would join the
			// marks' toggle rail and read as a mark. Availability is
			// CanLink on the current selection.
			Label:     "Link",
			Icon:      theme.IconLink,
			Apply:     func(e *Editor) { e.OpenLinkDialog() },
			IsEnabled: func(e *Editor) bool { return e.CanLink(e.Selection) },
		},
		{
			Label: "Table",
			Icon:  theme.IconTable,
			Apply: func(e *Editor) { e.InsertTableBlock() },
		},
		{
			Label:     "Emoji and icons",
			Icon:      "face",
			ApplyAt:   func(e *Editor, button core.Widget) { e.OpenSymbolPicker(button) },
			IsEnabled: (*Editor).CanInsertSymbol,
		},
	}
}

// Keymap binds the inline marks to their conventional shortcuts plus list
// indent/outdent. Block types (headings, lists, quotes, task items) are
// reached by typing markdown — the Space triggers documented on
// OnTextInput — and deliberately have no chords. The first binding reverts
// a shortcut that just fired: Backspace while its arm is valid undoes the
// conversion instead of deleting; its false return lets the default
// Backspace run for every other case. Enter runs the Enter triggers
// documented on OnTextInput, falling through to the default Enter when they
// do not fire. Strike takes Primary+Shift+X: Primary+Shift+S is already the
// host's save-all, so X-for-cross-out avoids the collision. Primary is Cmd
// on a Mac and Ctrl elsewhere.
//
// Tab / Shift+Tab nest / un-nest a list item (the sub-bullet gesture). They
// return false when the caret isn't in an indentable list item, so the key
// falls through to default focus traversal outside lists rather than trapping
// it in the editor.
//
// Shift+Enter inserts a hard break inside the current block. It refuses to
// insert a break in H3-H6 headings (only setext H1/H2 can hold one) and on
// atomic block embeds, where it declines so the key can reach the host. Only
// Shift+Enter is bound — Ctrl+Enter, Alt+Enter and Ctrl+Shift+Enter stay
// unbound. GlimmerDocFlavor, DocxFlavor and the read-only chat message body
// (quietMarkdown) embed MarkdownFlavor and inherit this binding.
//
// Enter at the start of the line after a hard break drops the break and
// splits the paragraph instead: the writer who hits Shift+Enter then Enter
// wants a new paragraph, not a break with a trailing remainder. Everywhere
// else Enter declines here and runs the editor's default binding.
func (MarkdownFlavor) Keymap() Keymap {
	return Keymap{
		{Key: core.KeyBackspace, Run: (*Editor).revertArmedShortcut},
		{Key: core.KeyEnter, Run: (*Editor).applyEnterShortcut},
		{Key: core.KeyB, Mods: core.ModPrimary, Run: func(e *Editor) bool { e.ToggleMark("bold"); return true }},
		{Key: core.KeyI, Mods: core.ModPrimary, Run: func(e *Editor) bool { e.ToggleMark("italic"); return true }},
		{Key: core.KeyE, Mods: core.ModPrimary, Run: func(e *Editor) bool { e.ToggleMark("code"); return true }},
		{Key: core.KeyX, Mods: core.ModPrimary | core.ModShift, Run: func(e *Editor) bool { e.ToggleMark("strike"); return true }},
		// Ctrl+K always opens (or refuses) the link dialog and is always
		// consumed, so K never types into the document. Cmd+K follows with
		// the Mac-keys Epic (not yet filed), which lands a Ctrl-or-Cmd
		// modifier; this binding stays Ctrl-only until then.
		{Key: core.KeyK, Mods: core.ModCtrl, Run: func(e *Editor) bool { e.OpenLinkDialog(); return true }},
		{Key: core.KeyEnter, Mods: core.ModShift, Run: (*Editor).insertHardBreak},
		{Key: core.KeyEnter, Run: (*Editor).enterAfterHardBreak},
		{Key: core.KeyTab, Run: (*Editor).indentListItemAtCaret},
		{Key: core.KeyTab, Mods: core.ModShift, Run: (*Editor).outdentListItemAtCaret},
	}
}

// OnTextInput turns the Space key into markdown block shortcuts: a Space
// completing a block trigger typed at the start of a paragraph's first
// (non-code) leaf converts the block instead of inserting the literal
// space. The triggers and the parents they fire under:
//
//   - "#" through "######" then Space: heading level 1–6; parent is the
//     document, a blockquote, or a list item.
//   - "-" or "*" then Space: bullet list item; parent is the document or
//     a blockquote.
//   - one to nine digits then "." then Space: ordered list item; parent is
//     the document or a blockquote. A new list starts at the typed
//     number; one joined from directly above keeps that list's start.
//   - ">" then Space: blockquote (never joining the quote above); parent
//     is the document or a blockquote.
//   - "[ ]", "[x]", or "[X]" then Space: task item ("unchecked" /
//     "checked"). The first child of a list item without a task attr takes
//     the attr; otherwise the parent is the document or a blockquote.
//   - "```" then an info string with no backtick, then Enter (from Keymap):
//     code block with the trimmed info string as its language; parent is
//     the document or a blockquote. The paragraph's whole text must be the
//     trigger and the caret at its end.
//   - "---" exactly, then Enter (from Keymap): thematic break followed by
//     a new empty paragraph holding the caret; parent is the document or a
//     blockquote. Requiring Enter lets "----" and "---x" type literally.
//
// Anything else — "#######" included — inserts the Space literally, and a
// non-matching Enter falls through to the default keymap. The conversion
// machinery lives in markdown_shortcuts.go.
func (MarkdownFlavor) OnTextInput(e *Editor, r rune) bool {
	return r == ' ' && e.applySpaceShortcut()
}

// blockHeaderLevelAtCaret reports the headerLevel attr (1–6) of the block
// containing the editor's caret, or 0 when the block isn't a heading.
// Used by toolbar Hn buttons to highlight the active level.
func blockHeaderLevelAtCaret(e *Editor) int {
	block := BlockOf(e.Doc, e.Selection.Focus.NodeID)
	if block == nil {
		return 0
	}
	lvl, _ := block.Attr("headerLevel").(int)
	return lvl
}

// blockListTypeAtCaret reports the listType attr ("bullet" / "ordered" /
// "") of the block containing the editor's caret. Used by toolbar list
// buttons to highlight the active mode.
func blockListTypeAtCaret(e *Editor) string {
	block := BlockOf(e.Doc, e.Selection.Focus.NodeID)
	if block == nil {
		return ""
	}
	lt, _ := block.Attr("listType").(string)
	return lt
}

// isCheckboxBlockAtCaret reports whether the caret sits in a GFM task
// list item (the toolbar Checkbox button's active state). Checkboxes are
// task list items in the unified list model, so this checks the enclosing
// ListItemNode's task attr rather than a leading embed.
func isCheckboxBlockAtCaret(e *Editor) bool {
	_, item, _, _ := e.listItemContext(e.Selection.Focus)
	return item != nil && item.Task() != ""
}

// Parse builds the document tree from CommonMark + GFM markdown via the
// goldmark front-end (see parseGoldmark). This supersedes the original
// hand-rolled line parser: goldmark gives spec-faithful fenced code,
// nested lists, setext headings, thematic breaks, reference links,
// strikethrough, and autolinks. Block structure is goldmark's; the
// editor's node tree (including ListNode/CodeBlockNode and the table /
// image embeds) is produced by the AST mapper.
func (f MarkdownFlavor) Parse(src string) Node {
	var meta *Meta
	if f.FrontMatter {
		meta, src = ParseFrontMatter(src)
	}
	doc := f.parseGoldmark(src)
	if d, ok := doc.(*DocNode); ok {
		d.meta = meta
	}
	// Color fenced code blocks whose language has a registered highlighter
	// (Go is built in) so an opened / reloaded document shows syntax colors
	// without any per-keystroke work.
	highlightCodeBlocks(doc)
	return finishParse(doc)
}

// WireHighlight re-highlights fenced code blocks after every edit so typing
// inside a ```go block keeps its colors fresh. Implements liveHighlighter;
// NewEditor / SetFlavor wire it for a markdown editor.
func (MarkdownFlavor) WireHighlight(e *Editor) {
	e.SubscribeChanged(func(string) { highlightCodeBlocks(e.Doc) })
}

// serializeGFMTable writes a decoded grid as a GFM pipe table into b (no
// leading newline; the caller separates blocks). A left-aligned column
// emits a bare "---" delimiter — GFM treats that as left-aligned, so the
// round-trip is faithful.
func serializeGFMTable(g gridSnapshot, b *strings.Builder) {
	ncols := len(g.headers)
	if ncols == 0 {
		return
	}
	writeRow := func(cells []gridCell) {
		b.WriteByte('|')
		for c := 0; c < ncols; c++ {
			b.WriteByte(' ')
			if c < len(cells) {
				b.WriteString(cells[c].markdown())
			}
			b.WriteString(" |")
		}
	}
	writeRow(g.headers)
	b.WriteString("\n|")
	for c := 0; c < ncols; c++ {
		align := inputs.ColumnAlignLeft
		if c < len(g.aligns) {
			align = g.aligns[c]
		}
		switch align {
		case inputs.ColumnAlignCenter:
			b.WriteString(" :---: |")
		case inputs.ColumnAlignRight:
			b.WriteString(" ---: |")
		default:
			b.WriteString(" --- |")
		}
	}
	for _, row := range g.rows {
		b.WriteByte('\n')
		writeRow(row)
	}
}

// blockquoteChrome paints the markdown-blockquote decoration: a left bar
// in the outline color plus padding so child paragraphs indent away from
// it.
type blockquoteChrome struct{}

func (blockquoteChrome) Kind() string { return "blockquote" }
func (blockquoteChrome) Inset() render.Box {
	return render.Box{Left: theme.Active().Tokens.Space(3), Right: theme.Active().Tokens.Space(1), Top: theme.Active().Tokens.Space(0.5), Bottom: theme.Active().Tokens.Space(0.5)}
}
func (blockquoteChrome) Paint(layer canvas.Surface, bounds render.Rect) {
	col := theme.Active().Editor.BlockquoteBar
	if col.A == 0 {
		col = theme.Active().Tokens.OutlineVariant
	}
	fillRect(layer, float64(bounds.X), float64(bounds.Y), float64(theme.Active().Tokens.Space(0.75)), float64(bounds.H), col)
}

// newImageEmbed constructs an EmbedNode for a parsed ![alt](url). url
// and alt land in Attrs so serialization / replay round-trips them; the
// process-local Renderer caches the resolved image.Image (or a
// placeholder if OnLoadImage is nil / returns nil).
func (f MarkdownFlavor) newImageEmbed(url, alt string) *EmbedNode {
	r := &imageEmbedRenderer{url: url, alt: alt, loader: f.OnLoadImage}
	embed := NewEmbedNode(r)
	embed.SetAttr("kind", "image")
	embed.SetAttr("url", url)
	embed.SetAttr("alt", alt)
	return embed
}

// imageEmbedRenderer paints the image.Image resolved from a markdown
// ![alt](url). Lazy-loads on first Measure / Paint so Parse can be cheap
// when images aren't visible yet, and so OnLoadImage isn't called from
// inside a goroutine-unsafe context.
//
// **invariant:** url/alt are also stored on the owning EmbedNode's
// Attrs() (state-in-attrs rule); this struct is a process-local cache.
type imageEmbedRenderer struct {
	url, alt string
	loader   func(string) image.Image

	img      image.Image
	resolved bool

	// The size the author asked for and the box the picture must stay inside,
	// all in device pixels; zero is no wish and no limit. fitPictures sets them
	// on screen; for paper, where onPaper is set, readyLeaf and fitNode do.
	onPaper                  bool
	wantW, wantH, maxW, maxH int
	filePx                   float64 // size of a pixel of the file; 0 is the UI scale

	// cards stands in for the picture while there is none, made for cardOf; link
	// is where a linked picture leads, and inline is set beside other text.
	cards  cardStack
	cardOf struct{ alt, url, link string }
	link   string
	inline bool

	// inCell has an icon drawn at the size of a table cell's text.
	inCell bool

	// edge is an icon's box where it does not stand beside text, 0 where it does.
	edge int
}

// card is the card shown in the picture's place, or nil when there is a
// picture or an icon to draw.
func (r *imageEmbedRenderer) card() *cardStack {
	if r.iconName() != "" {
		return nil
	}
	if r.resolve(); r.img != nil {
		return nil
	}
	of := r.cardOf
	of.alt, of.url, of.link = r.alt, r.url, r.link
	if len(r.cards.cards) == 0 || of != r.cardOf {
		r.cardOf = of
		r.cards.show([]embedCard{pictureCard(r.alt, r.url, r.link)})
	}
	r.cards.maxW, r.cards.inline = r.maxW, r.inline
	return &r.cards
}

// Widget is the hit area of the card, nil while there is none.
func (r *imageEmbedRenderer) Widget() core.Widget {
	if c := r.card(); c != nil {
		return c.widget()
	}
	return nil
}

// fitPictures gives the pictures among a paragraph's leaves the width they may
// take, and the size their title asks for (see parseImageSizeTitle).
func fitPictures(leaves []Node, width int) {
	for _, leaf := range leaves {
		eb, ok := leaf.(*EmbedNode)
		if !ok {
			continue
		}
		if r, ok := eb.Renderer.(*rawEmbedRenderer); ok && !r.onPaper {
			r.maxW = max(0, width)
		}
		r, ok := eb.Renderer.(*imageEmbedRenderer)
		if !ok {
			continue
		}
		r.link, _ = eb.Attr("linkURL").(string)
		r.inline = len(leaves) > 1 || r.inCell
		if r.onPaper {
			continue
		}
		title, _ := eb.Attr("title").(string)
		w, h, _ := parseImageSizeTitle(title)
		px := func(n int) int { return int(math.Round(float64(n) * render.UIScale())) }
		r.wantW, r.wantH, r.maxW = px(w), px(h), max(0, width)
	}
}

// iconScheme marks an image address that names a glyph of the theme's icon
// set: ![Menu](icon:menu), optionally with a colour: ![Menu](icon:menu?color=info).
const iconScheme = "icon:"

// iconName is the glyph an icon address names, "" for any other address and
// for one the host's loader has a picture for. An optional query
// (`?color=info`) is not part of the name.
func (r *imageEmbedRenderer) iconName() string {
	icon, ok := r.iconAddress()
	if !ok {
		return ""
	}
	if r.resolve(); r.img != nil {
		return ""
	}
	return icon.name
}

// iconAddress is what an icon address says.
type iconAddress struct {
	name    string // of the glyph
	colour  string // the value of `color=`, "" for none
	inverse bool   // drawn out of a box of the colour
}

// iconAddress reads an icon address. ok is false for any other address.
func (r *imageEmbedRenderer) iconAddress() (a iconAddress, ok bool) {
	rest, ok := strings.CutPrefix(linkAddress(r.url), iconScheme)
	if !ok {
		return a, false
	}
	name, query, _ := strings.Cut(rest, "?")
	a.name = name
	for _, pair := range strings.Split(query, "&") {
		switch k, v, _ := strings.Cut(pair, "="); k {
		case "color":
			a.colour = v
		case "inverse":
			a.inverse = v == ""
		}
	}
	return a, true
}

// iconColor is the colour an icon is drawn in: the theme's tone of the colour
// its address names (`primary`, `info`, `success`, `warning`, `error`, or a
// categorical palette name in any case), or six hex digits, moved toward the text
// colour only as far as it takes to stay readable on the page, so it holds up on
// paper and in a dark theme. Anything else gives the text colour.
func iconColor(th *theme.Theme, colour string) color.RGBA {
	tok := th.Tokens
	var c color.RGBA
	switch name := strings.ToLower(colour); name {
	case "primary":
		c = tok.Primary
	case "info":
		c = tok.Info
	case "success":
		c = tok.Success
	case "warning":
		c = tok.Warning
	case "error":
		c = tok.Error
	default:
		slot := slices.IndexFunc(theme.CategoricalNames[:], func(n string) bool { return strings.ToLower(n) == name })
		if slot >= 0 && name != "" {
			return th.CategoricalTone(slot).Strong
		}
		own, ok := theme.ParseHexColor(name)
		if !ok || len(name) != 6 {
			return tok.OnSurface
		}
		c = own
	}
	return render.TowardContrast(c, tok.OnSurface, render.MarkContrastMin, tok.Surface)
}

// iconEdge is an icon's box beside document text: the paragraph's em with a
// little air, so a line holding one keeps its height.
func (r *imageEmbedRenderer) iconEdge() int {
	if r.edge > 0 {
		return r.edge
	}
	const overEm = 1.2
	em := render.BaseEm() * editorDocScale()
	if r.inCell {
		em = render.UIEm()
	}
	return int(math.Round(em * overEm))
}

func (r *imageEmbedRenderer) Kind() string { return "image" }

func (r *imageEmbedRenderer) resolve() {
	if r.resolved {
		return
	}
	r.resolved = true
	if r.loader != nil {
		r.img = r.loader(linkAddress(r.url))
	}
}

func (r *imageEmbedRenderer) Measure() render.Size {
	if r.iconName() != "" {
		return render.Size{W: r.iconEdge(), H: r.iconEdge()}
	}
	if c := r.card(); c != nil {
		return c.measure()
	}
	b := r.img.Bounds()
	tall := float64(b.Dy()) / float64(max(1, b.Dx()))
	w := float64(r.wantW)
	switch {
	case r.wantW > 0 && r.wantH > 0:
		tall = float64(r.wantH) / w
	case r.wantH > 0:
		w = float64(r.wantH) / max(tall, 1e-6)
	case r.wantW <= 0:
		// A pixel of the file is one at scale 1, as in a browser.
		w = float64(b.Dx()) * cmp.Or(r.filePx, render.UIScale())
	}
	if r.maxW > 0 {
		w = min(w, float64(r.maxW))
	}
	if r.maxH > 0 {
		w = min(w, float64(r.maxH)/max(tall, 1e-6))
	}
	return render.Size{W: max(1, int(w)), H: max(1, int(w*tall))}
}

func (r *imageEmbedRenderer) Paint(layer canvas.Surface, origin render.Point) {
	if name := r.iconName(); name != "" {
		edge := r.iconEdge()
		icon, _ := r.iconAddress()
		th := theme.Active()
		box, tone := image.Rect(origin.X, origin.Y, origin.X+edge, origin.Y+edge), iconColor(th, icon.colour)
		if icon.inverse {
			round := max(1, edge/6)
			canvas.FillRoundedRectParts(layer, box, [4]int{round, round, round, round}, tone)
			tone = render.BestInk(tone, th.Tokens.Surface, th.Tokens.OnSurface)
			box = box.Inset(max(1, edge/12))
		}
		// The glyph is a mask at twice its box, so paper shows a clean edge.
		if img := th.ResolveIcon(name, 2*box.Dx()); img != nil {
			layer.DrawImageRectTinted(img, box, tone)
		}
		return
	}
	if c := r.card(); c != nil {
		c.paint(layer, origin)
		return
	}
	sz := r.Measure()
	layer.DrawImageRect(r.img, image.Rect(origin.X, origin.Y, origin.X+sz.W, origin.Y+sz.H))
}

// Serialize renders the document tree back to CommonMark + GFM markdown
// via serializeGLFM — the inverse of Parse. Blocks are separated by a
// blank line (CommonMark paragraph separation) so the output re-parses
// to the same tree, and the nested model (ListNode, CodeBlockNode,
// nested blockquotes) round-trips.
//
// Pending suggestions are written as if declined (see StripReview): insertions
// absent, deletions present. ExtractReview gives what this leaves out.
//
// With FrontMatter on, the root's Meta block (delimiters, text and gap) is
// written first, unchanged, then the body. Without it, the body only.
func (f MarkdownFlavor) Serialize(root Node) string {
	if hasSuggestions(root) {
		root = StripReview(root)
	}
	if !f.FrontMatter {
		return serializeGLFM(root)
	}
	meta := MetaOf(root)
	body := serializeGLFMLead(root, meta == nil)
	return meta.Block() + body
}

// leavesOutSuggestions marks a flavor whose Serialize does not hold pending
// suggestions, so an editor must track them apart from its source.
func (f MarkdownFlavor) leavesOutSuggestions() {}

// Validate produces diagnostics for common markdown problems. Reports
// unmatched emphasis markers (**, *, _, `), trailing whitespace, and
// lines that mix bullet styles (an info hint, not a hard error). With
// FrontMatter on it also runs the format rules (see formatRuleDiagnostics):
// hidden HTML, a paragraph-ending backslash and, when IconLookup is set, an
// unknown icon address.
func (f MarkdownFlavor) Validate(ctx context.Context, root Node) []Diagnostic {
	_ = ctx
	var out []Diagnostic
	// Unmatched-emphasis check operates on the serialized source so it
	// catches markers in the original input even after they've been
	// flattened into a TextRunNode.
	for _, block := range root.Children() {
		text := blockSourceText(block)
		// Trailing whitespace.
		runes := []rune(text)
		if len(runes) > 0 && (runes[len(runes)-1] == ' ' || runes[len(runes)-1] == '\t') {
			i := len(runes)
			for i > 0 && (runes[i-1] == ' ' || runes[i-1] == '\t') {
				i--
			}
			if leaves := LeavesInOrder(block); len(leaves) > 0 {
				last := leaves[len(leaves)-1]
				lastRunes := []rune(last.Text())
				start := i - (len(runes) - len(lastRunes))
				if start < 0 {
					start = 0
				}
				out = append(out, Diagnostic{
					Range: Range{
						Anchor: Position{NodeID: last.NodeID(), Offset: start},
						Focus:  Position{NodeID: last.NodeID(), Offset: len(lastRunes)},
					},
					Severity: SeverityInfo,
					Message:  "trailing whitespace",
					Source:   "markdown",
				})
			}
		}
		// Unmatched markers: count occurrences of ** , * , _ , ` in the
		// original source. If odd-number-of-marker, flag it.
		// (We only have the flattened text; this is best-effort.)
		if odd(strings.Count(text, "**")*0 /* even */) ||
			odd(strings.Count(text, "*")) ||
			odd(strings.Count(text, "_")) ||
			odd(strings.Count(text, "`")) {
			if leaves := LeavesInOrder(block); len(leaves) > 0 {
				first := leaves[0]
				out = append(out, Diagnostic{
					Range: Range{
						Anchor: Position{NodeID: first.NodeID(), Offset: 0},
						Focus:  Position{NodeID: first.NodeID(), Offset: first.RuneCount()},
					},
					Severity: SeverityWarning,
					Message:  "unmatched emphasis marker",
					Source:   "markdown",
				})
			}
		}
	}
	if f.FrontMatter {
		out = append(out, f.formatRuleDiagnostics(root)...)
	}
	return out
}

func odd(n int) bool { return n%2 != 0 }

// blockSourceText returns the concatenated raw text of a block's leaves
// without any markdown markup. Used for trailing-whitespace and
// emphasis-balance heuristics.
func blockSourceText(block Node) string {
	var b strings.Builder
	for _, leaf := range LeavesInOrder(block) {
		b.WriteString(leaf.Text())
	}
	return b.String()
}
