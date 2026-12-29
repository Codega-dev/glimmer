package slidetext

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/theme"
)

const deck = "---\ntitle: Tour\n---\n\n---\ntitle: One\n---\n\n# Hé llo\n\n:::node x=1%\nhi\n:::\n"

func TestKindAndVariant(t *testing.T) {
	f := editors.FlavorForKind(editors.FlavorKindSlides)
	if _, ok := f.(Flavor); !ok || editors.FlavorKindFromFlavor(f) != editors.FlavorKindSlides {
		t.Fatalf("the kind builds %T", f)
	}
	e := editors.NewEditor("e", nil)
	defer e.Close()
	if err := catalog.ApplyVariant(e, "Editor", "Slides Source"); err != nil {
		t.Fatal(err)
	}
	if e.FlavorKind() != editors.FlavorKindSlides || e.Variant() != theme.EditorPage {
		t.Errorf("the variant gives kind %v, chrome %v", e.FlavorKind(), e.Variant())
	}
}

func TestSourceIsKept(t *testing.T) {
	decks := []string{"", "\n", deck, strings.ReplaceAll(deck, "\n", "\r\n"), strings.TrimSuffix(deck, "\n"), "\t|| \n\n\n"}
	files, _ := filepath.Glob("../../slides/testdata/*.ss")
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		decks = append(decks, string(b))
	}
	if len(files) == 0 {
		t.Error("no sample decks")
	}
	for _, src := range decks {
		if got := (Flavor{}).Serialize((Flavor{}).Parse(src)); got != src {
			t.Errorf("%q came back as %q", src, got)
		}
	}
}

// colored lists the coloured parts of the lines that have any.
func colored(root editors.Node) string {
	var out []string
	for _, l := range linesOf(root) {
		spans, _ := l.leaf.Attr("spans").([]editors.HighlightSpan)
		for _, s := range spans {
			out = append(out, s.Kind+" "+string([]rune(l.text)[s.Start:s.End]))
		}
	}
	return strings.Join(out, "|")
}

func TestColorsFollowTheEdit(t *testing.T) {
	e := editors.NewEditor("e", Flavor{})
	defer e.Close()
	e.SetSource(deck)
	const all = "punctuation ---|typename title:|string Tour|punctuation ---|punctuation ---|typename title:|string One|punctuation ---|" +
		"keyword # Hé llo|function :::node|typename x=|string 1%|function :::"
	if got := colored(e.Doc); got != all {
		t.Errorf("got  %s\nwant %s", got, all)
	}
	// Two backquote fences more turn the heading into code.
	line := linesOf(e.Doc)[7]
	e.InsertText(editors.Position{NodeID: line.leaf.NodeID()}, "```")
	if got := colored(e.Doc); strings.Contains(got, "keyword") || !strings.Contains(got, "string One") {
		t.Errorf("after opening a code block: %s", got)
	}
}

func TestDiagnosticsAreOnTheirLine(t *testing.T) {
	f := Flavor{}
	doc := f.Parse(deck + "\né :::\n\n:::node y=2%\nq\n")
	got := f.Validate(context.Background(), doc)
	if len(got) != 1 || got[0].Severity != editors.SeverityWarning {
		t.Fatalf("diagnostics %+v", got)
	}
	leaf := editors.FindNode(doc, got[0].Range.Anchor.NodeID)
	if leaf == nil || leaf.Text() != ":::node y=2%" || got[0].Range.Focus.Offset != 12 {
		t.Errorf("on %+v", got[0].Range)
	}
	if got := f.Validate(context.Background(), f.Parse("hello")); len(got) != 1 || got[0].Severity != editors.SeverityError {
		t.Errorf("no deck: %+v", got)
	}
	if got := f.Validate(context.Background(), f.Parse("")); got != nil {
		t.Errorf("an empty document: %+v", got)
	}
}
