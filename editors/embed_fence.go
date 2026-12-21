package editors

import (
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// Fence embeds let a host application render fenced code blocks with a
// registered info string (e.g. "table") as live widget embeds instead
// of code blocks. The mechanism is generic: glimmer only matches the fence's
// info string against the registry and delegates rendering to the host's
// builder — it never interprets the info string or the fence body itself.
//
// Durable state lives in the EmbedNode's attrs:
//
//	"kind" = "fence"
//	"info" = the fence's full info string (first word is the registry key)
//	"body" = the literal fence body
//
// so a document round-trips (serialize → parse) byte-for-byte even when no
// builder is registered in the current process — the renderer is then nil
// and the embed paints the standard placeholder outline.
//
// docs/kb/glfm.md specifies the format and when minting a new fence kind
// is warranted.

// EmbedNode attr keys for fence embeds. "info"/"body" mirror the fence's
// serialized form (```<info>\n<body>\n```).
const (
	fenceInfoAttr = "info"
	fenceBodyAttr = "body"
)

// FenceEmbedHost is the handle a FenceEmbedBuilder receives for persisting
// changes back into the document. It is implemented by the editor; hosts
// only call it.
//
// **invariant:** CommitBody routes through the editor's op log (one
// undoable OpSetAttr on the embed's "body" attr) once the embed is wired
// into an editor; before that (e.g. during Parse) calls are dropped, never
// panic.
//
// **invariant:** FollowLink follows href exactly as a clicked text link in
// the same editor is followed (Editor.activateLink), in read-only and
// editable editors alike; before the embed is wired into an editor, or for
// a nil host, the call is dropped, never panics.
type FenceEmbedHost interface {
	// CommitBody persists a new fence body (config change) as one
	// undoable attr update on the embed's node.
	CommitBody(body string)

	// FollowLink asks the editor to follow href the way a clicked link is
	// followed: a same-page "#anchor" scrolls to the matching heading, an
	// app URL ("#/...") is published and opened, and every other target is
	// published to Editor.SubscribeLinkActivated subscribers, which resolve
	// it. A widget inside the embed (a diagram node with a link) calls it on
	// click. It never edits the document and is not undoable.
	FollowLink(href string)
}

// FenceEmbed is what a host's builder returns: an EmbedRenderer for one
// fence instance. Implement InteractiveEmbed as well to have the returned
// widget wired into the dispatcher (mouse / focus / keys) exactly like the
// built-in table embed.
//
// **invariant:** Body returns the fence body the renderer currently
// reflects — the initial body it was built with, updated after each
// CommitBody the host itself issued. The editor compares Body against the
// durable "body" attr to decide when an undo/redo must rebuild the
// renderer, so a stale Body causes a spurious (but safe) rebuild.
type FenceEmbed interface {
	EmbedRenderer
	// Body returns the current fence body for serialization.
	Body() string
}

// FenceEmbedBuilder constructs the host-side renderer for one fence with
// the given info string and body. host.CommitBody is the (only) way a
// config change inside the widget becomes a document edit.
type FenceEmbedBuilder func(info, body string, host FenceEmbedHost) FenceEmbed

// fenceEmbedBuilders maps a fence info string's first word to the host's
// builder. Plain map, no lock — mirror of inputs.RegisterChatMessageView:
// hosts register from init funcs / startup, before documents parse.
var fenceEmbedBuilders = map[string]FenceEmbedBuilder{}

// RegisterFenceEmbed installs build as the renderer factory for fenced code
// blocks whose info string's first word equals info. Last registration
// wins; registering nil removes the entry (subsequent parses fall back to
// the plain code-block path). Register at startup, before parsing —
// documents parsed earlier keep their code blocks.
func RegisterFenceEmbed(info string, build FenceEmbedBuilder) {
	if build == nil {
		delete(fenceEmbedBuilders, info)
		return
	}
	fenceEmbedBuilders[info] = build
}

// fenceEmbedBuilderFor returns the registered builder for an info string
// (matched on its first whitespace-separated word), or nil.
func fenceEmbedBuilderFor(info string) FenceEmbedBuilder {
	fields := strings.Fields(info)
	if len(fields) == 0 {
		return nil
	}
	return fenceEmbedBuilders[fields[0]]
}

// fenceHost is the editor-side FenceEmbedHost. commit stays nil until
// Editor.wireEmbedCallbacks binds it to SetEmbedAttr, so a CommitBody
// issued before the embed is in an editor (or after removal) is a safe
// no-op rather than a panic.
//
// follow is bound the same way, to Editor.activateLink: the single seam
// through which anchors resolve, so embeds track any change to heading
// anchor matching with no edit of their own.
type fenceHost struct {
	commit func(body string)
	follow func(href string)
}

func (h *fenceHost) CommitBody(body string) {
	if h.commit != nil {
		h.commit(body)
	}
}

// FollowLink forwards href to the editor's link path; a no-op until the
// embed is wired into an editor, and on a nil receiver.
func (h *fenceHost) FollowLink(href string) {
	if h != nil && h.follow != nil {
		h.follow(href)
	}
}

// fenceEmbedRenderer wraps the host's FenceEmbed so the editor keeps its
// own concerns — content-width fill (maxW), the host handle for commit
// wiring, rebuild-from-attrs after undo/redo — without the host having to
// know any of them. The wrapped fe is built lazily on first use (Kind,
// Measure, Paint, Widget or syncFromAttrs) and is swapped by syncFromAttrs
// when an undo/redo changes the "body" attr; the wrapper pointer itself is
// stable for the EmbedNode's lifetime.
//
// **invariant:** host, info, body and build are set at construction and
// host is non-nil for the wrapper's lifetime; fe is never nil — until the
// first use triggers the builder it is an inert pendingFence carrying the
// construction body (so readers such as the print path can call fe.Body()
// on a never-laid-out document). A fence without a registered builder gets
// no wrapper — the EmbedNode's Renderer stays nil and paints the
// placeholder.
type fenceEmbedRenderer struct {
	info  string
	body  string
	build FenceEmbedBuilder

	fe    FenceEmbed
	built bool
	host  *fenceHost

	// maxW is the editor content width the embed fills, set each layout
	// pass by Editor.populateLayoutCache (same pattern as the table
	// embed). 0 (pre-layout) reports the host renderer's natural width.
	maxW int
}

// ensure builds the wrapped host renderer on first use, if a builder is
// registered. Subsequent calls are no-ops.
func (r *fenceEmbedRenderer) ensure() {
	if r.built {
		return
	}
	if r.build == nil {
		r.build = fenceEmbedBuilderFor(r.info)
	}
	if r.build == nil {
		return
	}
	r.built = true
	r.fe = r.build(r.info, r.body, r.host)
}

// pendingFence stands in for fe until the builder first runs: inert, and
// it reports the body the renderer was constructed with.
type pendingFence struct{ body string }

func (pendingFence) Kind() string                       { return "fence" }
func (pendingFence) Measure() render.Size               { return render.Size{} }
func (pendingFence) Paint(canvas.Surface, render.Point) {}
func (p pendingFence) Body() string                     { return p.body }

func (r *fenceEmbedRenderer) Kind() string {
	r.ensure()
	if r.fe == nil {
		return "fence"
	}
	return r.fe.Kind()
}

// Measure reports the host renderer's size, widened to fill the editor
// content width once a layout pass has set maxW — the table-embed fill
// behaviour, so a fence widget spans the editor rather than opening at a
// cramped natural width.
func (r *fenceEmbedRenderer) Measure() render.Size {
	r.ensure()
	if r.fe == nil {
		return render.Size{}
	}
	var sz render.Size
	if wa, ok := r.fe.(widthAwareFence); ok && r.maxW > 0 {
		sz = wa.measureAt(r.maxW)
	} else {
		sz = r.fe.Measure()
	}
	if r.maxW > 0 {
		sz.W = r.maxW
	}
	return sz
}

// widthAwareFence is the optional extension of a FenceEmbed whose height
// depends on the width it is given (a diagram's does): the wrapper asks it for
// its size at the editor's content width instead of calling Measure, which
// has no width to offer.
type widthAwareFence interface {
	measureAt(maxW int) render.Size
}

// layoutFence is the optional extension of a FenceEmbed whose widget must be
// laid out at its place, not only given bounds.
type layoutFence interface {
	laysOut() bool
}

// laysOut reports whether the editor must Layout the embed's widget at its
// place; see layoutFence.
func (r *fenceEmbedRenderer) laysOut() bool {
	r.ensure()
	if r.fe == nil {
		return false
	}
	lf, ok := r.fe.(layoutFence)
	return ok && lf.laysOut()
}

func (r *fenceEmbedRenderer) Paint(layer canvas.Surface, origin render.Point) {
	r.ensure()
	if r.fe == nil {
		return
	}
	r.fe.Paint(layer, origin)
}

// Widget forwards the InteractiveEmbed extension when the host's renderer
// implements it, else nil (Editor.Children skips nil widgets).
func (r *fenceEmbedRenderer) Widget() core.Widget {
	r.ensure()
	if r.fe == nil {
		return nil
	}
	if ie, ok := r.fe.(InteractiveEmbed); ok {
		return ie.Widget()
	}
	return nil
}

// syncFromAttrs rebuilds the wrapped host renderer when the durable "body"
// attr no longer matches what the renderer reflects — the after-effect of
// an undo/redo that swapped the attr. A renderer already in sync (e.g. the
// op was its own CommitBody) is left untouched so widget state (scroll,
// expansion) survives. Called from Editor.syncEmbedRenderers.
func (r *fenceEmbedRenderer) syncFromAttrs(eb *EmbedNode) {
	body, _ := eb.Attr(fenceBodyAttr).(string)
	info, _ := eb.Attr(fenceInfoAttr).(string)
	if r.built && r.fe.Body() == body {
		return
	}
	build := fenceEmbedBuilderFor(info)
	if build == nil {
		return
	}
	r.info = info
	r.body = body
	r.build = build
	r.built = true
	r.fe = build(info, body, r.host)
}

// newFenceEmbed builds a fence-embed leaf: a paragraph-ready EmbedNode
// whose renderer wraps build's FenceEmbed and whose info/body attrs hold
// the durable state.
func newFenceEmbed(info, body string, build FenceEmbedBuilder) *EmbedNode {
	host := &fenceHost{}
	r := &fenceEmbedRenderer{info: info, body: body, build: build, host: host, fe: pendingFence{body: body}}
	n := NewEmbedNode(r)
	n.SetAttr("kind", "fence")
	n.SetAttr(fenceInfoAttr, info)
	n.SetAttr(fenceBodyAttr, body)
	return n
}

// fenceEmbedOf returns the fenceEmbedRenderer when block is a paragraph
// whose sole child is a fence embed, else nil. Mirror of tableEmbedOf —
// used by populateLayoutCache to hand the embed the content width.
func fenceEmbedOf(block Node) *fenceEmbedRenderer {
	kids := block.Children()
	if len(kids) != 1 {
		return nil
	}
	eb, ok := kids[0].(*EmbedNode)
	if !ok || eb.Renderer == nil {
		return nil
	}
	fer, _ := eb.Renderer.(*fenceEmbedRenderer)
	return fer
}

// collectFenceEmbeds returns the fence embeds (*EmbedNode whose Renderer is a
// *fenceEmbedRenderer) in e's document, in document order.
func collectFenceEmbeds(doc Node) []*EmbedNode {
	if doc == nil {
		return nil
	}
	var out []*EmbedNode
	for _, l := range LeavesInOrder(doc) {
		eb, ok := l.(*EmbedNode)
		if !ok {
			continue
		}
		if _, ok := eb.Renderer.(*fenceEmbedRenderer); ok {
			out = append(out, eb)
		}
	}
	return out
}

// fenceEmbedAttrsEqual reports whether two fence embeds carry the same info
// and body attrs.
func fenceEmbedAttrsEqual(a, b *EmbedNode) bool {
	if a == nil || b == nil {
		return false
	}
	infoA, _ := a.Attr(fenceInfoAttr).(string)
	infoB, _ := b.Attr(fenceInfoAttr).(string)
	bodyA, _ := a.Attr(fenceBodyAttr).(string)
	bodyB, _ := b.Attr(fenceBodyAttr).(string)
	return infoA == infoB && bodyA == bodyB
}
