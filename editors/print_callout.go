package editors

import (
	"image/color"
	"regexp"
	"strings"
	"unicode"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// CalloutLabels are the words printed at the top of a callout, one for each
// kind. An empty field takes its English default: Note, Tip, Important,
// Warning, Caution. A caller translating a document sets all five.
//
// An author makes a callout with the English word or with the caller's label.
type CalloutLabels struct {
	Note, Tip, Important, Warning, Caution string
}

// calloutKind is what a callout means, which sets its colour and its label.
type calloutKind int

const (
	calloutNote calloutKind = iota
	calloutTip
	calloutImportant
	calloutWarning
	calloutCaution
)

// calloutWords are the spellings of each kind, in kind order.
var calloutWords = [...]string{"note", "tip", "important", "warning", "caution"}

// calloutMark reads the start of a callout: GitHub's "[!NOTE]", alone or before
// text.
var calloutMark = regexp.MustCompile(`(?i)^\s*\[!(note|tip|important|warning|caution)\]\s*`)

// label is the word printed for k: the caller's, else the English one.
func (l CalloutLabels) label(k calloutKind) string {
	got := [...]string{l.Note, l.Tip, l.Important, l.Warning, l.Caution}[k]
	if strings.TrimSpace(got) != "" {
		return got
	}
	return strings.ToUpper(calloutWords[k][:1]) + calloutWords[k][1:]
}

// calloutLabelAttr marks the paragraph that holds a callout's label.
const calloutLabelAttr = "printCalloutLabel"

// Geometry of a callout box, in grid units: the inset on every side, the
// corner radius and, as a share of a theme's colour, the outline.
const (
	calloutInsetMult  = 2.5
	calloutRadiusMult = 1.5
	calloutEdgeShare  = 0.35
	calloutTintShare  = 0.12
)

// calloutChrome paints a callout's rounded box.
//
// **invariant:** fill and ink are the colours the box was made with, and ink
// reads on fill.
type calloutChrome struct {
	fill, edge, ink color.RGBA
}

func (calloutChrome) Kind() string { return "callout" }

func (calloutChrome) Inset() render.Box {
	pad := theme.Active().Tokens.Space(calloutInsetMult)
	return render.Box{Left: pad, Right: pad, Top: pad, Bottom: pad}
}

func (c calloutChrome) Paint(layer canvas.Surface, bounds render.Rect) {
	r := theme.Active().Tokens.Space(calloutRadiusMult)
	render.DrawRoundedFilled(layer, bounds, r, c.fill)
	render.DrawRoundedOutline(layer, bounds, r, hairline(), c.edge)
}

// calloutNode is a blockquote that paper draws as a box: a container whose
// text is set in the box's ink and whose width is the sheet's.
//
// **invariant:** Chrome is a calloutChrome.
type calloutNode struct {
	ContainerNode
}

func (n *calloutNode) Type() string { return "print_callout" }

func (n *calloutNode) ink() color.RGBA { return n.Chrome.(calloutChrome).ink }

// Measure is the container's height at the full width the sheet gives it.
func (n *calloutNode) Measure(c render.Constraints, ctx *RenderCtx) render.Size {
	sz := n.ContainerNode.Measure(c, ctx)
	if c.MaxW > 0 {
		sz.W = c.MaxW
	}
	return sz
}

// Paint draws the box, then its blocks in its ink.
func (n *calloutNode) Paint(layer canvas.Surface, origin render.Point, ctx *RenderCtx) {
	sz := n.Measure(render.Constraints{MaxW: ctx.MaxW}, ctx)
	n.Chrome.Paint(layer, render.Rect{X: origin.X, Y: origin.Y, W: sz.W, H: sz.H})
	in, _ := insideOf(n, ctx)
	ink := *in
	ink.TextColor = n.ink()
	box := n.Chrome.Inset()
	y := origin.Y + box.Top
	for i, ch := range n.kids {
		y += printGap(n.kids, i, ctx)
		h := ch.Measure(render.Constraints{MaxW: ink.MaxW}, &ink).H
		ch.Paint(layer, render.Point{X: origin.X + box.Left, Y: y}, &ink)
		y += h
	}
}

func (n *calloutNode) Clone() Node {
	out := &calloutNode{ContainerNode{BaseNode: n.cloneBase(), Chrome: n.Chrome}}
	out.kids = cloneChildren(n.kids)
	return out
}

func (n *calloutNode) CloneFresh() Node {
	out := &calloutNode{ContainerNode{BaseNode: n.cloneBaseFresh(), Chrome: n.Chrome}}
	out.kids = cloneChildrenFresh(n.kids)
	return out
}

// containerOf is the container n is, or is made of.
func containerOf(n Node) (*ContainerNode, bool) {
	switch v := n.(type) {
	case *ContainerNode:
		return v, true
	case *calloutNode:
		return &v.ContainerNode, true
	}
	return nil, false
}

// newCallout is the box paper draws for the blockquote q, or nil when q is not
// a callout. A callout's first paragraph starts, after an icon or without one,
// with [!NOTE], [!TIP], [!IMPORTANT], [!WARNING] or [!CAUTION], or with that
// word or the caller's label for it in bold, in any case: "**Note:**",
// "**WARNING (Power supply)**". After a warning icon any short bold text is the
// label of a warning, so a document in another language needs no list of words.
// q is not changed; the box shares none of its nodes.
//
// The label takes the place of the word and goes in bold at the top, after the
// icon, and what follows the word stays.
func newCallout(q *ContainerNode, labels CalloutLabels) *calloutNode {
	if q.ChromeKind() != "blockquote" || len(q.Children()) == 0 {
		return nil
	}
	first, ok := q.Children()[0].(*ParagraphNode)
	if !ok {
		return nil
	}
	if lvl, _ := first.Attr("headerLevel").(int); lvl > 0 {
		return nil
	}
	lead, ok := calloutStart(first, labels)
	if !ok {
		return nil
	}
	kind, skip := lead.kind, lead.skip
	label := NewParagraphNode()
	label.SetAttr(calloutLabelAttr, true)
	text := lead.label
	if text == "" {
		text = labels.label(kind)
	}
	if lead.icon != nil {
		label.AppendChild(lead.icon.Clone())
		text = " " + text
	}
	run := NewTextRunNode(text)
	run.SetAttr("bold", true)
	label.AppendChild(run)
	kids := []Node{label}
	if rest := first.runes(skip, blockRuneCount(first)); blockRuneCount(rest) > 0 {
		kids = append(kids, rest)
	}
	for _, ch := range q.Children()[1:] {
		kids = append(kids, ch.Clone())
	}
	tk := theme.Active().Tokens
	fill, accent, ink := calloutColours(tk, kind)
	out := &calloutNode{ContainerNode{BaseNode: newBaseNode(true, false),
		Chrome: calloutChrome{fill: fill, ink: ink, edge: render.MixRGB(fill, accent, calloutEdgeShare)}}}
	out.SetChildren(kids)
	return out
}

// calloutLead is how a callout starts.
type calloutLead struct {
	kind  calloutKind
	icon  Node   // before the word, or nil
	label string // what the author wrote, when it says more than the kind
	skip  int    // runes of the paragraph the label takes the place of
}

// calloutLabelMax is the most runes of bold text after a warning icon that are
// its label and not a sentence.
const calloutLabelMax = 60

// calloutStart reads the start of p: the icon, the word with its colon, and the
// spaces after it.
func calloutStart(p *ParagraphNode, labels CalloutLabels) (lead calloutLead, ok bool) {
	kids := p.Children()
	for ; len(kids) > 0; kids = kids[1:] {
		if iconNameOf(kids[0]) != "" && lead.icon == nil {
			lead.icon = kids[0]
		} else if _, isText := kids[0].(*TextRunNode); !isText || strings.TrimSpace(kids[0].Text()) != "" {
			break
		}
		lead.skip += kids[0].RuneCount()
	}
	var all, bold strings.Builder
	inBold := true
	for _, leaf := range kids {
		if _, isText := leaf.(*TextRunNode); !isText || isCodeRun(leaf) {
			break
		}
		all.WriteString(leaf.Text())
		if b, _ := leaf.Attr("bold").(bool); b && inBold {
			bold.WriteString(leaf.Text())
		} else {
			inBold = false
		}
	}
	text := all.String()
	if m := calloutMark.FindStringSubmatchIndex(text); m != nil {
		lead.kind = calloutKindOf(text[m[2]:m[3]], labels)
		lead.skip += len([]rune(text[:m[1]]))
		return lead, true
	}
	written := strings.TrimSpace(bold.String())
	name := strings.TrimSpace(strings.TrimSuffix(written, ":"))
	if name == "" {
		return lead, false
	}
	word, aside := name, ""
	if at := strings.Index(name, "("); at > 0 && strings.HasSuffix(name, ")") {
		word, aside = strings.TrimSpace(name[:at]), name[at:]
	}
	lead.kind = calloutKindOf(word, labels)
	switch {
	case lead.kind >= 0 && aside != "":
		lead.label = labels.label(lead.kind) + " " + aside
	case lead.kind >= 0:
	case strings.Contains(iconNameOf(lead.icon), "warning") && len([]rune(name)) <= calloutLabelMax:
		lead.kind, lead.label = calloutWarning, name
	default:
		return lead, false
	}
	after := []rune(text[bold.Len():])
	rest := afterSpaces(after)
	if written == name && len(rest) > 0 && rest[0] == ':' {
		rest = afterSpaces(rest[1:])
	}
	lead.skip += len([]rune(bold.String())) + len(after) - len(rest)
	return lead, true
}

func afterSpaces(text []rune) []rune {
	for len(text) > 0 && unicode.IsSpace(text[0]) {
		text = text[1:]
	}
	return text
}

// iconNameOf is the glyph an inline icon shows, "" for any other node.
func iconNameOf(n Node) string {
	if eb, ok := n.(*EmbedNode); ok {
		if r, ok := eb.Renderer.(*imageEmbedRenderer); ok {
			return r.iconName()
		}
	}
	return ""
}

// calloutKindOf is the kind a word names in any case, in English or as the
// caller's label, or -1.
func calloutKindOf(word string, labels CalloutLabels) calloutKind {
	for k, w := range calloutWords {
		if strings.EqualFold(word, w) || strings.EqualFold(word, labels.label(calloutKind(k))) {
			return calloutKind(k)
		}
	}
	return -1
}

// calloutColours are the fill of a kind's box, the colour its edge leans to,
// and the ink its text is set in. The fill is the theme's container colour of
// the kind's meaning (important: the raised surface). A theme whose containers
// are dark gets a light tint of the kind's colour on the page instead.
func calloutColours(tk theme.Tokens, k calloutKind) (fill, accent, ink color.RGBA) {
	switch k {
	case calloutNote:
		fill, accent, ink = tk.InfoContainer, tk.Info, tk.OnInfoContainer
	case calloutTip:
		fill, accent, ink = tk.SuccessContainer, tk.Success, tk.OnSuccessContainer
	case calloutWarning:
		fill, accent, ink = tk.WarningContainer, tk.Warning, tk.OnWarningContainer
	case calloutCaution:
		fill, accent, ink = tk.ErrorContainer, tk.Error, tk.OnErrorContainer
	default:
		fill, accent, ink = tk.SurfaceHigh, tk.Primary, tk.OnSurface
	}
	if render.RelLuminance(fill) < render.RelLuminance(tk.OnSurface) {
		fill, ink = render.MixRGB(tk.Surface, accent, calloutTintShare), tk.OnSurface
	}
	return fill, accent, render.EnsureContrast(ink, fill, render.TextContrastMin)
}
