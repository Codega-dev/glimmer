package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func TestFenceEmbedBuildsOnFirstUse(t *testing.T) {
	rec := registerFence(t, "fence-lazy")
	doc := MarkdownFlavor{}.Parse("```fence-lazy\nbody\n```")
	if len(rec.built) != 0 {
		t.Fatalf("builder calls after parse: got %d, want 0", len(rec.built))
	}
	blocks := doc.Children()
	if len(blocks) != 1 {
		t.Fatalf("blocks: got %d, want 1", len(blocks))
	}
	kids := blocks[0].Children()
	if len(kids) != 1 {
		t.Fatalf("embed paragraph children: got %d, want 1", len(kids))
	}
	eb, ok := kids[0].(*EmbedNode)
	if !ok {
		t.Fatalf("expected EmbedNode, got %T", kids[0])
	}
	_ = eb.Measure(render.Constraints{}, nil)
	if len(rec.built) != 1 {
		t.Fatalf("builder calls after Measure: got %d, want 1", len(rec.built))
	}
}

func TestSetSourceKeepsUnchangedFenceEmbed(t *testing.T) {
	rec := registerFence(t, "fence-keep")
	e := NewEditor("e", MarkdownFlavor{})
	src := "```fence-keep\nbody\n```\n"
	e.SetSource(src)
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	img := core.NewOffscreenSurface(600, 400)
	e.Draw(img)
	if len(rec.built) != 1 {
		t.Fatalf("builder calls after layout: got %d, want 1", len(rec.built))
	}
	embeds := collectFenceEmbeds(e.Doc)
	if len(embeds) != 1 {
		t.Fatalf("fence embeds: got %d, want 1", len(embeds))
	}
	oldWidget := embeds[0].Renderer.(*fenceEmbedRenderer).Widget()

	e.SetSource(src + "trailing text\n")
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	e.Draw(img)
	if len(rec.built) != 1 {
		t.Fatalf("builder calls after SetSource: got %d, want 1", len(rec.built))
	}
	newEmbeds := collectFenceEmbeds(e.Doc)
	if len(newEmbeds) != 1 {
		t.Fatalf("fence embeds after SetSource: got %d, want 1", len(newEmbeds))
	}
	if newEmbeds[0].Renderer.(*fenceEmbedRenderer).Widget() != oldWidget {
		t.Fatalf("Widget() changed across SetSource")
	}
}

func TestSetSourceRebuildsChangedFenceBody(t *testing.T) {
	rec := registerFence(t, "fence-rebuild")
	e := NewEditor("e", MarkdownFlavor{})
	src := "```fence-rebuild\nbody\n```\n"
	e.SetSource(src)
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	img := core.NewOffscreenSurface(600, 400)
	e.Draw(img)
	if len(rec.built) != 1 {
		t.Fatalf("builder calls after layout: got %d, want 1", len(rec.built))
	}

	e.SetSource("```fence-rebuild\nbody2\n```\n")
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	e.Draw(img)
	if len(rec.built) != 2 {
		t.Fatalf("builder calls after changed body: got %d, want 2", len(rec.built))
	}
}
