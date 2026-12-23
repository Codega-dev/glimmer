package print

// The DPI guard lives on PageSpec (spec.go), shared by every entry point that
// turns a spec into geometry; TestWritePDFRejectsZeroDPI in the external test
// package covers it through WritePDF, and RenderSections and
// RenderVectorDocument reach it through the same helper.

import (
	"strings"
	"testing"
)

func TestCheckPageNamesTheBadField(t *testing.T) {
	ok := PageSpec{PageW: 8, PageH: 8, DPI: 96}
	if err := ok.checkPage("Test"); err != nil {
		t.Fatalf("usable spec rejected: %v", err)
	}
	for name, c := range map[string]struct {
		spec  PageSpec
		field string
	}{
		"dpi":          {PageSpec{PageW: 8, PageH: 8}, "spec.DPI"},
		"width":        {PageSpec{PageH: 8, DPI: 96}, "spec.PageW"},
		"height":       {PageSpec{PageW: 8, DPI: 96}, "spec.PageH"},
		"negative w":   {PageSpec{PageW: -8, PageH: 8, DPI: 96}, "spec.PageW"},
		"negative dpi": {PageSpec{PageW: 8, PageH: 8, DPI: -96}, "spec.DPI"},
	} {
		err := c.spec.checkPage("Fn")
		if err == nil {
			t.Errorf("%s: %+v accepted, want an error", name, c.spec)
			continue
		}
		if got := err.Error(); !strings.Contains(got, c.field) || !strings.Contains(got, "print.Fn") {
			t.Errorf("%s: error %q lacks %q and its entry point", name, got, c.field)
		}
	}
}
