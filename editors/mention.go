package editors

import (
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// mentionScheme is the GLFM link scheme of a mention: `[@Name](user:<id>)`.
const mentionScheme = "user:"

// mentionEmbed paints a mention as an inline pill with the "@Name" label.
// It is atomic (one rune slot), so the pill is selected and copied as a
// unit; the id and name live in the EmbedNode's attrs.
type mentionEmbed struct{ label string }

func (mentionEmbed) Kind() string { return "mention" }

func (m mentionEmbed) Measure() render.Size {
	tk := theme.Active().Tokens
	return render.Size{
		W: render.MeasureTextWidth(m.label) + 2*tk.Space(2),
		H: render.BasicTextHeight + tk.Space(1),
	}
}

func (m mentionEmbed) Paint(layer canvas.Surface, origin render.Point) {
	tk := theme.Active().Tokens
	sz := m.Measure()
	render.DrawRoundedFilled(layer, render.Rect{X: origin.X, Y: origin.Y, W: sz.W, H: sz.H}, sz.H/2,
		render.MixRGB(tk.Surface, tk.Primary, render.SoftContainerOpacity*2))
	render.DrawBasicText(layer, m.label, origin.X+tk.Space(2), origin.Y+render.BasicTextBaseline+tk.Space(1)/2, tk.Primary)
}

// expandMentions replaces every `user:` link run in the tree with a mention
// chip embed. Idempotent. Read-only rendering only: the embed does not
// serialize back to the link form, so an editable glimmer-doc body must not
// round-trip through it.
func (f *GlimmerDocFlavor) expandMentions(parent Node) {
	for _, ch := range parent.Children() {
		if c, ok := ch.(*ContainerNode); ok {
			f.expandMentions(c)
			continue
		}
		if !ch.IsBlock() {
			continue
		}
		var kids []Node
		changed := false
		for _, leaf := range ch.Children() {
			url, _ := leaf.Attr("linkURL").(string)
			if _, isEmbed := leaf.(*EmbedNode); isEmbed || !leaf.IsLeaf() || !strings.HasPrefix(url, mentionScheme) {
				kids = append(kids, leaf)
				continue
			}
			label := leaf.Text()
			if !strings.HasPrefix(label, "@") {
				label = "@" + label
			}
			e := NewEmbedNode(mentionEmbed{label: label})
			e.SetAttr("kind", "mention")
			e.SetAttr("id", strings.TrimPrefix(url, mentionScheme))
			e.SetAttr("name", strings.TrimPrefix(label, "@"))
			kids = append(kids, e)
			changed = true
		}
		if changed {
			ch.SetChildren(kids)
		}
	}
}
