package editors

import (
	"regexp"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// GlimmerDocFlavor extends MarkdownFlavor with a widget-embed sentinel:
//
//	{{kind:id}}
//
// Each `kind` is a renderer registered in EmbedRegistry; `id` lets the
// host distinguish multiple embeds of the same kind (e.g. two buttons in
// the same doc). The sentinel parses to an EmbedNode whose Attrs carry
// {kind, id} (state-in-attrs rule, so future serialization / multi-user
// replay round-trips cleanly) and whose Renderer is the registry's
// factory output.
//
// Inherits MarkdownFlavor's Parse/Serialize for headings, lists, links,
// images, blockquotes, etc. — the embed pass runs over the markdown-parsed
// tree, replacing sentinel-bearing text leaves with embed leaves in
// place. Serialization piggybacks on MarkdownFlavor's `{{kind:id}}`
// fallback emit for non-image embed kinds.
//
// **invariant:** EmbedRegistry's factory functions must populate only
// process-local state on the returned EmbedRenderer; durable state
// (id, future params) lives in EmbedNode.Attrs.
type GlimmerDocFlavor struct {
	MarkdownFlavor

	// EmbedRegistry maps kind names to factory functions that build a
	// renderer for a parsed sentinel. Unknown kinds round-trip as
	// literal text (no data loss).
	//
	// The factory receives the embed's id plus its attrs map. attrs is
	// the durable state of the embed — host-seeded for kinds like
	// "widget" that need to know typeName/props at construction time.
	// Anything stored on the returned renderer alone is process-local
	// and will not survive serialization or peer replay; durable state
	// must round-trip through attrs (state-in-attrs rule).
	EmbedRegistry map[string]func(id string, attrs map[string]any) EmbedRenderer

	// seededAttrs holds host-pre-populated attrs keyed by embed id.
	// The host calls SeedEmbedAttrs before Parse so the factory can
	// see typeName / props for widget-class embeds whose sentinel
	// `{{widget:id}}` carries only the id. These don't round-trip
	// through the markdown source — the host owns persistence externally.
	seededAttrs map[string]map[string]any
}

// SeedEmbedAttrs registers durable attrs for the embed identified by id.
// Must be called before Parse; the factory receives these attrs alongside
// kind/id when the sentinel is expanded. Replaces any prior seed for the
// same id. Pass attrs=nil to drop a seed.
func (f *GlimmerDocFlavor) SeedEmbedAttrs(id string, attrs map[string]any) {
	if f.seededAttrs == nil {
		f.seededAttrs = map[string]map[string]any{}
	}
	if attrs == nil {
		delete(f.seededAttrs, id)
		return
	}
	cp := make(map[string]any, len(attrs))
	for k, v := range attrs {
		cp[k] = v
	}
	f.seededAttrs[id] = cp
}

// attrsFor returns a fresh attrs map for the embed identified by id —
// a copy of any seeded attrs (so the factory and EmbedNode can mutate
// without aliasing the host's seed) or an empty map. Always non-nil.
func (f *GlimmerDocFlavor) attrsFor(id string) map[string]any {
	out := map[string]any{}
	if seed, ok := f.seededAttrs[id]; ok {
		for k, v := range seed {
			out[k] = v
		}
	}
	return out
}

// NewGlimmerDocFlavor returns a flavor pre-populated with the stock
// static embed kinds: "divider" (a horizontal rule) and "badge" (a small
// pill labeled with its id). The host can extend EmbedRegistry with
// additional kinds — interactive widget embeds register a "widget" kind
// whose factory consults attrs["typeName"] / attrs["props"] to
// materialize a live glimmer widget.
func NewGlimmerDocFlavor() *GlimmerDocFlavor {
	f := &GlimmerDocFlavor{
		EmbedRegistry: map[string]func(id string, attrs map[string]any) EmbedRenderer{
			"divider": func(id string, _ map[string]any) EmbedRenderer { return dividerEmbed{} },
			"badge":   func(id string, _ map[string]any) EmbedRenderer { return badgeEmbed{label: id} },
		},
	}
	return f
}

func (f *GlimmerDocFlavor) Name() string { return "glimmerdoc" }

// EmbedFactory extends the markdown embed set with the registry: widget
// embeds rebuild through their registered factory (with the node's attrs),
// so replayed remote ops rematerialize live widgets. Kinds unknown here
// fall back to the markdown set; widget kinds without a registered
// factory keep a placeholder shell.
func (f *GlimmerDocFlavor) EmbedFactory(kind string, attrs map[string]any) EmbedRenderer {
	if kind == "widget" {
		id, _ := attrs["id"].(string)
		if factory, ok := f.EmbedRegistry[kind]; ok && factory != nil {
			return factory(id, attrs)
		}
		return nil
	}
	return f.MarkdownFlavor.EmbedFactory(kind, attrs)
}

// sentinelPattern matches {{kind:id}} where kind is an identifier and id
// is any non-empty run of non-brace characters. Deliberately greedy on
// id so single-token ids like "main-button" or "value=3" parse intact.
var sentinelPattern = regexp.MustCompile(`\{\{([A-Za-z_][A-Za-z0-9_]*):([^{}]*)\}\}`)

func (f *GlimmerDocFlavor) Parse(src string) Node {
	doc := f.MarkdownFlavor.Parse(src)
	f.ExpandSentinels(doc)
	f.expandMentions(doc)
	return finishParse(doc)
}

// ExpandSentinels walks the doc tree and replaces TextRunNode children
// that contain `{{kind:id}}` substrings with an interleaved sequence of
// text + EmbedNode leaves. Idempotent on docs that already have only
// non-sentinel text. Recurses into ContainerNodes (blockquotes, etc.).
//
// Parse calls this internally; hosts that insert a sentinel into a live
// doc (e.g. via Editor.InsertText) call it directly to materialise the
// new sentinel as an EmbedNode without re-parsing the whole document.
func (f *GlimmerDocFlavor) ExpandSentinels(parent Node) {
	for _, ch := range parent.Children() {
		if c, ok := ch.(*ContainerNode); ok {
			f.ExpandSentinels(c)
			continue
		}
		if !ch.IsBlock() {
			continue
		}
		f.expandSentinelsInBlock(ch)
	}
}

func (f *GlimmerDocFlavor) expandSentinelsInBlock(block Node) {
	var newKids []Node
	changed := false
	for _, leaf := range block.Children() {
		if !leaf.IsLeaf() {
			newKids = append(newKids, leaf)
			continue
		}
		if _, isEmbed := leaf.(*EmbedNode); isEmbed {
			newKids = append(newKids, leaf)
			continue
		}
		text := leaf.Text()
		matches := sentinelPattern.FindAllStringSubmatchIndex(text, -1)
		if len(matches) == 0 {
			newKids = append(newKids, leaf)
			continue
		}
		changed = true
		pos := 0
		for _, m := range matches {
			if m[0] > pos {
				newKids = append(newKids, cloneTextSlice(leaf, text[pos:m[0]]))
			}
			kind := text[m[2]:m[3]]
			id := text[m[4]:m[5]]
			factory, ok := f.EmbedRegistry[kind]
			if !ok {
				// Unknown kind: keep as literal text so it round-trips.
				newKids = append(newKids, cloneTextSlice(leaf, text[m[0]:m[1]]))
				pos = m[1]
				continue
			}
			// Seed the attrs map the factory sees with kind/id plus any
			// host-pre-populated attrs (e.g. for "widget" embeds the
			// host stashes typeName/props before Parse). The factory
			// reads attrs to build its renderer; the same attrs land
			// on the resulting EmbedNode so durable state is consistent.
			attrs := f.attrsFor(id)
			attrs["kind"] = kind
			attrs["id"] = id
			embed := NewEmbedNode(factory(id, attrs))
			for k, v := range attrs {
				embed.SetAttr(k, v)
			}
			newKids = append(newKids, embed)
			pos = m[1]
		}
		if pos < len(text) {
			newKids = append(newKids, cloneTextSlice(leaf, text[pos:]))
		}
	}
	if changed {
		block.SetChildren(newKids)
	}
}

// cloneTextSlice returns a copy of src as a TextRunNode whose Text is
// the supplied slice. Marker attrs (bold/italic/code/linkURL) on src are
// preserved so a sentinel that splits a bold run leaves the surrounding
// halves bold.
func cloneTextSlice(src Node, text string) Node {
	cl := src.CloneFresh()
	cl.SetText(text)
	return cl
}

// dividerEmbed renders a horizontal rule. Block-shaped: typically used
// on its own line as `{{divider:}}` or `{{divider:full}}`.
type dividerEmbed struct{}

func (dividerEmbed) Kind() string         { return "divider" }
func (dividerEmbed) Measure() render.Size { return render.Size{W: 80, H: 2} }
func (dividerEmbed) Paint(layer canvas.Surface, origin render.Point) {
	sz := dividerEmbed{}.Measure()
	fillRect(layer, float64(origin.X), float64(origin.Y), float64(sz.W), float64(sz.H), theme.Active().Tokens.OutlineVariant)
}

// badgeEmbed renders a small filled pill with the id as its label. Inline
// embed — sized to the label plus padding.
type badgeEmbed struct{ label string }

func (b badgeEmbed) Kind() string { return "badge" }
func (b badgeEmbed) Measure() render.Size {
	return render.Size{
		W: render.MeasureTextWidth(b.label) + 12,
		H: render.BasicTextHeight + 4,
	}
}
func (b badgeEmbed) Paint(layer canvas.Surface, origin render.Point) {
	sz := b.Measure()
	tk := theme.Active().Tokens
	fillRect(layer, float64(origin.X), float64(origin.Y), float64(sz.W), float64(sz.H), tk.Primary)
	render.DrawBasicText(layer, b.label, origin.X+6, origin.Y+render.BasicTextBaseline+2, tk.OnPrimary)
}
