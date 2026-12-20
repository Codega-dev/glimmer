package editors

import (
	"testing"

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

func TestReadyForPaperUnlaidFenceEmbed(t *testing.T) {
	rec := registerFence(t, "fence-print")
	fl := MarkdownFlavor{}
	doc := fl.Parse("```fence-print\nbody\n```")
	copyNode := doc.Children()[0].Clone()
	readyForPaper(copyNode, 400, fl, CalloutLabels{}, 0)
	if len(rec.built) != 1 {
		t.Fatalf("paper copy builds: got %d, want 1", len(rec.built))
	}
	if rec.built[0].body != "body" {
		t.Fatalf("paper copy body: got %q", rec.built[0].body)
	}
}
