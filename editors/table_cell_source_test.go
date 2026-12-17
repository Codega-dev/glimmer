package editors

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	east "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
)

func TestTableCell_DisplayText(t *testing.T) {
	if got, want := cellDisplayText("a<br>- *b*"), "a\n- b"; got != want {
		t.Fatalf("cellDisplayText(%q) = %q, want %q", "a<br>- *b*", got, want)
	}
	if got, want := cellDisplayText("`x<br>y`"), "x<br>y"; got != want {
		t.Fatalf("cellDisplayText(%q) = %q, want %q", "`x<br>y`", got, want)
	}
}

func TestTableCell_DisplayTextIsCached(t *testing.T) {
	const src = "cache probe: a<br>- *b*"
	first := cellDisplayText(src)

	cellDisplayMu.Lock()
	before := len(cellDisplayCache)
	cellDisplayMu.Unlock()

	second := cellDisplayText(src)

	cellDisplayMu.Lock()
	after := len(cellDisplayCache)
	cellDisplayMu.Unlock()

	if second != first {
		t.Fatalf("second call = %q, want %q", second, first)
	}
	if after != before {
		t.Fatalf("second call changed cache size: %d -> %d", before, after)
	}
}

func TestTableCell_EditCodecRoundTrips(t *testing.T) {
	rng := rand.New(rand.NewSource(1072))
	base := []string{"|", `\`, "`", "*", "a", "b", "\n"}
	withTags := append(append([]string{}, base...), "<br>", "<BR/>", "<")

	gen := func(alphabet []string) string {
		n := rng.Intn(32)
		var b strings.Builder
		for i := 0; i < n; i++ {
			b.WriteString(alphabet[rng.Intn(len(alphabet))])
		}
		return b.String()
	}

	md := goldmark.New(goldmark.WithExtensions(extension.GFM))
	assertOneColumn := func(v string) {
		src := "| h |\n| --- |\n| " + encodeCellEdit(v) + " |\n"
		root := md.Parser().Parse(text.NewReader([]byte(src)))
		table, ok := root.FirstChild().(*east.Table)
		if !ok {
			t.Fatalf("encoded %q did not parse as a table", v)
		}
		if len(table.Alignments) != 1 {
			t.Fatalf("encoded %q parsed %d columns, want 1", v, len(table.Alignments))
		}
		for row := table.FirstChild(); row != nil; row = row.NextSibling() {
			if got := row.ChildCount(); got != 1 {
				t.Fatalf("encoded %q: row has %d cells, want 1", v, got)
			}
		}
	}

	for i := 0; i < 2000; i++ {
		v := gen(base)
		if got := cellEditValue(encodeCellEdit(v)); got != v {
			t.Fatalf("cellEditValue(encodeCellEdit(%q)) = %q, want %q", v, got, v)
		}
		assertOneColumn(v)
	}
	for i := 0; i < 2000; i++ {
		v := gen(withTags)
		w := cellEditValue(encodeCellEdit(v))
		if got := cellEditValue(encodeCellEdit(w)); got != w {
			t.Fatalf("codec not stable for %q: first %q, second %q", v, w, got)
		}
		assertOneColumn(v)
	}
}

func TestTableCell_NormalizeEscapesPipes(t *testing.T) {
	if got := normalizeCell(gridCell{md: "a|b"}).md; got != "a\\|b" {
		t.Fatalf("normalize md a|b = %q, want %q", got, "a\\|b")
	}
	if got := normalizeCell(gridCell{md: "a\\|b"}).md; got != "a\\|b" {
		t.Fatalf("normalize md a\\|b = %q, want %q", got, "a\\|b")
	}
	if got := normalizeCell(gridCell{md: "a\\\\|b"}).md; got != "a\\\\\\|b" {
		t.Fatalf("normalize md a\\\\|b = %q, want %q", got, "a\\\\\\|b")
	}
	if got := normalizeCell(gridCell{plain: "x|y"}).md; got != "x\\|y" {
		t.Fatalf("normalize plain x|y md = %q, want %q", got, "x\\|y")
	}
}
