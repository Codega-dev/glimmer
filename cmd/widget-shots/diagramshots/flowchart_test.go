package diagramshots

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/diagram/view"
)

// TestShotSources_MatchCorpus: each source copied from the wiki corpus is that
// file's text, byte for byte, so the shots show the anonymised corpus and
// nothing else.
func TestShotSources_MatchCorpus(t *testing.T) {
	for file, src := range map[string]string{
		"wiki-31.mmd": srcPipeline, "wiki-09.mmd": srcGroups, "wiki-18.mmd": srcNested,
		"wiki-16.mmd": srcLinks, "wiki-14.mmd": srcState, "wiki-32.mmd": srcSequenceWiki,
	} {
		b, err := os.ReadFile(filepath.Join("..", "..", "..", "diagram", "mermaid", "testdata", "corpus", "wiki", file))
		if err != nil {
			t.Fatal(err)
		}
		if string(b) != src {
			t.Errorf("%s: the shot's copy differs from the corpus file", file)
		}
	}
}

// TestFlowchartShots_DrawWhatTheyShow: every flowchart scene is a drawn
// flowchart, and only the unread scene has lines the reader could not take.
func TestFlowchartShots_DrawWhatTheyShow(t *testing.T) {
	for _, s := range flowchartShots() {
		d := mermaid.Parse(s.Source)
		if d.Kind != diagram.KindFlowchart || !view.Draws(d.Kind) {
			t.Errorf("%s: kind %v", s.Name, d.Kind)
		}
		if unread := s.Name == "flowchart-unread"; unread != (len(d.Raw) > 0) {
			t.Errorf("%s: %d raw statements", s.Name, len(d.Raw))
		}
	}
	if d := mermaid.Parse(srcUndrawn); view.Draws(d.Kind) {
		t.Errorf("the embed shot's second diagram is drawn (kind %v), so it no longer shows the note", d.Kind)
	}
}
