package editors

import (
	"image"
	"image/color"
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

func TestSplitOnNewline(t *testing.T) {
	cases := map[string][]string{
		"":           {""},
		"a":          {"a"},
		"a\nb":       {"a", "b"},
		"a\r\nb\r\n": {"a", "b", ""},
		"\n\n":       {"", "", ""},
	}
	for in, want := range cases {
		if got := splitOnNewline(in); !reflect.DeepEqual(got, want) {
			t.Errorf("splitOnNewline(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestEmbedCallbacksWiredOnce: an embed's host callbacks are installed once —
// when the editor first lays the embed out, or when RebuildEmbedRenderer
// installs a renderer — and a relayout leaves them alone. Re-wiring on every
// layout pass allocated a closure per embed per pass.
func TestEmbedCallbacksWiredOnce(t *testing.T) {
	r := NewCheckboxEmbedRenderer()
	e, embed := editorWithSingleEmbed(t, r)
	if r.OnToggle == nil {
		t.Fatal("laying the embed out did not wire the checkbox")
	}
	kept := false
	r.OnToggle = func(bool) { kept = true }
	e.invalidateLayout()
	r.OnToggle(true)
	if !kept {
		t.Fatal("a relayout re-wired an embed that was already wired")
	}

	r2 := NewCheckboxEmbedRenderer()
	e.RebuildEmbedRenderer(embed.NodeID(), r2)
	if r2.OnToggle == nil {
		t.Fatal("RebuildEmbedRenderer did not wire the renderer it installed")
	}
	r2.OnToggle(true)
	if got, _ := embed.Attr("checked").(bool); !got {
		t.Error("the rebuilt renderer's toggle did not reach the document")
	}
}

func TestDrawCodeLineSortedSpansDoNotPanic(t *testing.T) {
	layer := canvas.NewCPUSurface(200, 30)
	spans := []HighlightSpan{{Start: 12, End: 14, Kind: "keyword"}, {Start: 15, End: 18, Kind: "string"}, {Start: 40, End: 50, Kind: "comment"}}
	drawCodeLine(layer, "func main() {}", 10, spans, 0, 0, color.RGBA{A: 255}, codeAttr(render.BaseEm()))
	_ = image.Point{}
}
