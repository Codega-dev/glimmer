package inputs

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestTextInput_LongHelpersMeasureInAFrame is the regression for garnish's
// Plugins page freezing on a tab click (2026-11-21): mci's Configure tab is a
// form of 88 fields, each with a sentence of helper text. Wrapping that text
// shaped a fresh substring for every rune, the substrings overflowed the
// face's advance memo, so every Measure re-shaped all of them, and one layout
// pass of the page took minutes. The form here has the same shape; measuring
// it a few times, as nested layouts do in one frame, must stay well inside a
// frame budget. The deadline is generous: the fix measures this form in tens
// of milliseconds, the regression took seconds.
func TestTextInput_LongHelpersMeasureInAFrame(t *testing.T) {
	applyDefaultTheme(t)
	form := NewContainer("form")
	form.SetLayout(layout.NewVerticalLayout(8))
	for i := 0; i < 88; i++ {
		ti := NewTextInput(fmt.Sprintf("field%d", i))
		ti.SetLabel(fmt.Sprintf("Setting %d", i))
		ti.SetHelperText(fmt.Sprintf("Setting %d: %s", i, strings.Repeat("how long the executor waits before it retries ", 4)))
		ti.Base().SetStretch(1, 0)
		form.AddChild(ti)
	}
	done := make(chan time.Duration, 1)
	go func() {
		start := time.Now()
		for _, w := range []int{1150, 1100, 1150, 900} {
			form.Measure(render.Constraints{MaxW: w, MaxH: 100000})
		}
		done <- time.Since(start)
	}()
	select {
	case d := <-done:
		t.Logf("4 measures of 88 helper-text fields took %v", d)
	case <-time.After(2 * time.Second):
		t.Fatal("measuring a form of 88 fields with long helper text did not finish in 2s")
	}
}

// TestTextInput_HelperWrapFastPathMatchesMeasuring: the prefix-offsets fast
// path is an optimisation only — it breaks the helper text exactly where
// measuring each span would.
func TestTextInput_HelperWrapFastPathMatchesMeasuring(t *testing.T) {
	applyDefaultTheme(t)
	ti := NewTextInput("ti")
	text := "Setting 7: " + strings.Repeat("how long the executor waits before it retries ", 4)
	st := ti.themedStyle()
	// The supporting text wraps in the Caption role.
	caption := theme.UIText(theme.UITextStyleCaption)
	measure := func(s string) int { return render.MeasureRichText(s, caption) }
	for _, w := range []int{120, 200, 333, 640, 1150} {
		got := ti.supportingLines(text, w)
		want, _ := wrapRunes([]rune(text), w-st.Padding.Left-st.Padding.Right, measure, nil)
		if strings.Join(got, "|") != strings.Join(want, "|") {
			t.Errorf("at %dpx the helper wrapped to %q, measuring each span gives %q", w, got, want)
		}
	}
}
