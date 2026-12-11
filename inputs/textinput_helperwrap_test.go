package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

const longHelper = "Syncs 2 templates into system; memberships are untouched by this sync"

// TestTextInput_HelperTextWrapsInsteadOfClipping pins the helper row: text
// wider than the field wraps to the field's width, no wrapped line is wider
// than the room beside the padding, and the row grows a line per wrapped
// line. It used to be one unbounded line, so a long helper under a ComboBox
// in a dialog ran past the field and was clipped.
func TestTextInput_HelperTextWrapsInsteadOfClipping(t *testing.T) {
	applyDefaultTheme(t)
	const width = 200
	measure := func(helper string) int {
		ti := NewTextInput("ti")
		ti.SetLabel("Group")
		ti.SetHelperText(helper)
		ti.Base().SetStretch(1, 0)
		return ti.Measure(render.Constraints{MaxW: width, MaxH: 1000}).H
	}
	short, long := measure("Syncs 2"), measure(longHelper)
	if long <= short {
		t.Fatalf("long helper at %dpx reserved %d, short %d: it should wrap onto more lines", width, long, short)
	}

	ti := NewTextInput("ti")
	lines := ti.supportingLines(longHelper, width)
	if len(lines) < 2 {
		t.Fatalf("wrapped into %d line(s), want at least 2", len(lines))
	}
	st := ti.themedStyle()
	avail := width - st.Padding.Left - st.Padding.Right
	for _, ln := range lines {
		if w := render.MeasureRichText(ln, theme.UIText(theme.UITextStyleCaption)); w > avail {
			t.Errorf("line %q is %dpx, wider than the %dpx the field leaves", ln, w, avail)
		}
	}
}

// TestComboBox_HelperTextWraps: the ComboBox trigger is a TextInput, so the
// same wrap reaches a Select's helper and error text.
func TestComboBox_HelperTextWraps(t *testing.T) {
	applyDefaultTheme(t)
	cb := NewComboBox("cb", []string{"system"})
	cb.SetLabel("Group")
	cb.Base().SetStretch(1, 0)
	c := render.Constraints{MaxW: 200, MaxH: 1000}
	before := cb.Measure(c).H
	cb.SetHelperText(longHelper)
	after := cb.Measure(c).H
	capH, _ := theme.UITextMetrics(theme.UITextStyleCaption)
	oneLine := capH + 2
	if after-before <= oneLine {
		t.Errorf("combo grew %d for a helper that wraps at 200px; want more than one line (%d)", after-before, oneLine)
	}
}
