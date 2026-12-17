package render

import (
	"testing"
)

func TestStyledRunsSmoke(t *testing.T) {
	rls := LayoutStyledRuns([]StyledRun{{Text: "hi"}}, 100)
	if len(rls) != 1 {
		t.Fatal("expected one line")
	}
}
