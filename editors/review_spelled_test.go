package editors

import (
	"encoding/json"
	"math/rand/v2"
	"strings"
	"testing"
)

// The anchors below were written by the version before spelledAttr, whose runs
// held the source: quotes, offsets and hashes are of the text as it is spelled.

// TestReviewsOfTheSpelledTextKeepTheirPlaces — **invariant:** comments and
// suggestions stored when a run held an escape as written find their words.
func TestReviewsOfTheSpelledTextKeepTheirPlaces(t *testing.T) {
	for _, tc := range []struct{ src, review, commented, suggested string }{
		{
			src: `Moor the boat low\-tide at pier 4\. Then rest.`,
			review: `{"v":1,"comments":[{"id":"c","anchor":{"block":"","before":"Moor the ","quote":"boat","after":" low\\-tide at pier 4\\. Then rest."},"author":"ann","text":"which?","open":true}],
				"suggestions":[{"id":"i","kind":"ins","anchor":{"block":"b0+4:f19f4187b5:::bulr","before":"Moor","after":" the boat low\\-tide at pier 4\\. Then"},"text":" NOW","by":"ann","at":1},
				{"id":"d","kind":"del","anchor":{"block":"b0+9:f19f4187b5:::bulr","before":"Moor the ","quote":"boat","after":" low\\-tide at pier 4\\. Then rest."},"by":"ann","at":1}]}`,
			commented: "boat", suggested: "Moor[+ NOW] the [-boat] low-tide at pier 4. Then rest.",
		},
		{
			src: "1\\. Moor the boat\n\n2\\. Cast off\n\n3\\. Moor the boat",
			review: `{"v":1,"comments":[{"id":"c","anchor":{"block":"","before":"1\\. Moor the ","quote":"boat"},"author":"ann","text":"which?","open":true}],
				"suggestions":[{"id":"i","kind":"ins","anchor":{"block":"b0+8:4b29f702a9::4fa1583023:bulR","before":"1\\. Moor","after":" the boat"},"text":" NOW","by":"ann","at":1},
				{"id":"d","kind":"del","anchor":{"block":"b0+13:4b29f702a9::4fa1583023:bulR","before":"1\\. Moor the ","quote":"boat"},"by":"ann","at":1}]}`,
			commented: "boat", suggested: "1. Moor[+ NOW] the [-boat]",
		},
		{
			src:       `Low&nbsp;tide is at 4 R\&D time, 5\*3 boats wait.`,
			review:    `{"v":1,"comments":[{"id":"c","anchor":{"block":"","before":" at 4 R","quote":"\\&D time, 5\\*3","after":" boats"},"author":"ann","text":"which?","open":true}]}`,
			commented: "&D time, 5*3", suggested: "Low\u00a0tide is at 4 R&D time, 5*3 boats wait.",
		},
		{ // the context was cut inside an escape and inside a reference
			src:       `Low\-tide is near the quay&nbsp;wall.`,
			review:    `{"v":1,"comments":[{"id":"c","anchor":{"block":"","before":"-tide is near the ","quote":"quay","after":"&nb"},"author":"ann","text":"which?","open":true}]}`,
			commented: "quay", suggested: "Low-tide is near the quay\u00a0wall.",
		},
	} {
		var r Review
		if err := json.Unmarshal([]byte(tc.review), &r); err != nil {
			t.Fatal(err)
		}
		e := NewEditorFromSource("e", tc.src, MarkdownFlavor{})
		store, held := ApplyReview(e.Doc, r)
		if len(held.Comments)+len(held.Suggestions) > 0 {
			t.Errorf("%s: %d comments and %d suggestions have no place", tc.src, len(held.Comments), len(held.Suggestions))
		}
		hs := store.Highlights(e.Doc)
		if len(hs) != 1 {
			t.Errorf("%s: %d comments are shown, want 1", tc.src, len(hs))
		} else if got := e.textIn(hs[0].Range); got != tc.commented {
			t.Errorf("%s: the comment is on %q, want %q", tc.src, got, tc.commented)
		}
		var got strings.Builder
		for _, l := range e.Doc.Children()[0].Children() {
			switch text := l.Text(); suggestKind(l) {
			case suggestIns:
				got.WriteString("[+" + text + "]")
			case suggestDel:
				got.WriteString("[-" + text + "]")
			default:
				got.WriteString(text)
			}
		}
		if got.String() != tc.suggested {
			t.Errorf("%s: the paragraph reads %q, want %q", tc.src, got.String(), tc.suggested)
		}
		if saved := e.Source(); saved != tc.src {
			t.Errorf("%s: is saved as %s", tc.src, saved)
		}
	}
}

// TestSpelledAnchorsAreFoundAgain — **invariant:** an anchor written on the text
// as it is spelled is found on the text as it is shown, at the same words; one
// that starts or ends inside a spelling takes in what it stands for.
func TestSpelledAnchorsAreFoundAgain(t *testing.T) {
	bits := []string{"low", "tide", " ", " ", `\-`, `\*`, "&amp;", "&nbsp;", "quay", "`a\\-b`", "**4**", "![p](p.png)", "\\\\", "ü"}
	placed := 0
	for seed := range uint64(400) {
		r := rand.New(rand.NewPCG(seed, 3))
		var src strings.Builder
		for p := range 3 {
			if p > 0 {
				src.WriteString("\n\n")
			}
			src.WriteString("x")
			for range 2 + r.IntN(12) {
				src.WriteString(bits[r.IntN(len(bits))])
			}
			src.WriteString("x")
		}
		now := readReviewText(MarkdownFlavor{}.Parse(src.String()))
		old := now.asSpelled()
		if old == nil {
			continue
		}
		bi := r.IntN(len(old.blocks))
		b := old.blocks[bi]
		from := r.IntN(len(b.cells))
		to := from + 1 + r.IntN(len(b.cells)-from)
		got, ok := now.locate(old.anchorAt(bi, from, to))
		if !ok {
			continue // the words are there twice
		}
		placed++
		cells := now.blocks[bi].cells
		first, last := cells[got.from], cells[got.to-1]
		if a, z := b.cells[from], b.cells[to-1]; got.block != bi || first.leaf != a.leaf || first.off != a.off || last.leaf != z.leaf || last.off != z.off {
			t.Fatalf("seed %d: %q of block %d of\n%s\nis found at %v, %q", seed, string(b.text[from:to]), bi, src.String(), got, string(now.blocks[got.block].text[got.from:got.to]))
		}
	}
	if placed < 300 {
		t.Errorf("only %d anchors have a place", placed)
	}
}
