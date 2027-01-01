package editors

import (
	"math/rand"
	"strings"
	"testing"
)

// TestApplyIncoming_PlainTextBlankLines proves that a merge in plain text gives exactly the
// other side's text, blank lines included, and is one undo step.
func TestApplyIncoming_PlainTextBlankLines(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	lines := []string{"", "", "one", "two", "three", "four"}
	text := func() string {
		l := make([]string, rng.Intn(9))
		for i := range l {
			l[i] = lines[rng.Intn(len(lines))]
		}
		return strings.Join(l, "\n")
	}
	for range shortCount(1000, incomingPlainTextShort) {
		base, theirs := text(), text()
		ed := NewEditorFromSource("ed", base, PlainTextFlavor{})
		if _, err := ed.ApplyIncoming(base, theirs, ""); err != nil {
			t.Fatalf("%q to %q: %v", base, theirs, err)
		}
		if got := ed.Source(); got != theirs {
			t.Fatalf("%q to %q gives %q", base, theirs, got)
		}
		if base != theirs {
			ed.Undo()
		}
		if got := ed.Source(); got != base {
			t.Fatalf("%q to %q and back is %q", base, theirs, got)
		}
		ed.Close()
	}
}
