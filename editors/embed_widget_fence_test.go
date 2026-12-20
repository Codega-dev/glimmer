package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func TestWidgetFenceBuildsWidgetFromBody(t *testing.T) {
	w := core.NewBaseWidget("wf-" + nextNodeID())
	var got string
	RegisterWidgetFence("widget-fence-build", func(body string) core.Widget {
		got = body
		return w
	})
	t.Cleanup(func() { RegisterWidgetFence("widget-fence-build", nil) })

	doc := MarkdownFlavor{}.Parse("```widget-fence-build\nhello body\n```\n")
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
	fe, ok := eb.Renderer.(*fenceEmbedRenderer)
	if !ok {
		t.Fatalf("renderer: got %T, want *fenceEmbedRenderer", eb.Renderer)
	}
	if fe.Widget() != w {
		t.Errorf("Widget(): got %v, want %v", fe.Widget(), w)
	}
	if got != "hello body" {
		t.Errorf("build body: got %q, want %q", got, "hello body")
	}
	_ = canvas.NewCPUSurface(1, 1)
}

func TestWidgetFenceRoundTrips(t *testing.T) {
	RegisterWidgetFence("widget-fence-rt", func(body string) core.Widget {
		return core.NewBaseWidget("wf-rt")
	})
	t.Cleanup(func() { RegisterWidgetFence("widget-fence-rt", nil) })

	src := "```widget-fence-rt\nbody\n```"
	e := NewEditor("e", MarkdownFlavor{})
	e.SetSource(src)
	if got := e.Source(); got != src {
		t.Errorf("Source(): got %q, want %q", got, src)
	}
	e.Close()
}

func TestWidgetFenceNilWidgetIsSafe(t *testing.T) {
	RegisterWidgetFence("widget-fence-nil", func(body string) core.Widget { return nil })
	t.Cleanup(func() { RegisterWidgetFence("widget-fence-nil", nil) })

	doc := MarkdownFlavor{}.Parse("```widget-fence-nil\nbody\n```\n")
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
	sz := eb.Measure(render.Constraints{}, nil)
	if sz.H != render.BasicTextHeight {
		t.Errorf("Measure height: got %d, want %d", sz.H, render.BasicTextHeight)
	}
	surf := canvas.NewCPUSurface(10, 10)
	eb.Paint(surf, render.Point{}, nil)
	fe, ok := eb.Renderer.(*fenceEmbedRenderer)
	if !ok {
		t.Fatalf("renderer: got %T", eb.Renderer)
	}
	_ = fe.Measure()
	fe.Paint(surf, render.Point{})
}

func TestRegisterWidgetFenceNilRemoves(t *testing.T) {
	RegisterWidgetFence("widget-fence-remove", func(body string) core.Widget {
		return core.NewBaseWidget("wf-remove")
	})
	RegisterWidgetFence("widget-fence-remove", nil)

	doc := MarkdownFlavor{}.Parse("```widget-fence-remove\nbody\n```\n")
	blocks := doc.Children()
	if len(blocks) != 1 {
		t.Fatalf("blocks: got %d, want 1", len(blocks))
	}
	if _, ok := blocks[0].(*CodeBlockNode); !ok {
		t.Fatalf("expected CodeBlockNode, got %T", blocks[0])
	}
}
