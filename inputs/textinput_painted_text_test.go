package inputs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
)

func layoutField(t *testing.T, ti *TextInput) {
	t.Helper()
	nat := ti.Measure(render.Constraints{MaxW: 320, MaxH: 400})
	ti.Layout(render.Rect{X: 0, Y: 0, W: 320, H: nat.H})
}

func runTexts(runs []core.TextRun) []string {
	var out []string
	for _, r := range runs {
		out = append(out, r.Text)
	}
	return out
}

func checkRunsInside(t *testing.T, w core.Widget, runs []core.TextRun) {
	t.Helper()
	for _, r := range runs {
		if !boxInside(r.Box, w.Bounds()) {
			t.Errorf("run %q box %+v outside bounds %+v", r.Text, r.Box, w.Bounds())
		}
	}
}

func TestTextInputReportsValue(t *testing.T) {
	installLookTheme(t, false)
	ti := NewTextInput("ti")
	ti.SetText("hello world")
	layoutField(t, ti)
	runs := ti.PaintedText()
	if len(runs) != 1 || runs[0].Text != "hello world" {
		t.Fatalf("runs = %v, want [hello world]", runTexts(runs))
	}
	if want := render.MeasureUITextWidth("hello world"); runs[0].NaturalW != want {
		t.Fatalf("NaturalW %d, want %d", runs[0].NaturalW, want)
	}
	checkRunsInside(t, ti, runs)
	testutil.AssertRunsInked(t, ti)
}

func TestTextInputReportsPlaceholderWhenEmpty(t *testing.T) {
	installLookTheme(t, false)
	ti := NewTextInput("ti")
	ti.SetPlaceholder("Search")
	layoutField(t, ti)
	runs := ti.PaintedText()
	if len(runs) != 1 || runs[0].Text != "Search" {
		t.Fatalf("runs = %v, want [Search]", runTexts(runs))
	}
	checkRunsInside(t, ti, runs)
	testutil.AssertRunsInked(t, ti)
}

func TestPasswordInputReportsMaskNotSecret(t *testing.T) {
	installLookTheme(t, false)
	ti := NewTextInput("pw")
	ti.SetType(theme.TextInputTypePassword)
	ti.SetText("hunter2")
	layoutField(t, ti)
	runs := ti.PaintedText()
	if len(runs) != 1 {
		t.Fatalf("runs = %v, want one", runTexts(runs))
	}
	if strings.ContainsAny(runs[0].Text, "hunter2") {
		t.Fatalf("run text %q holds a character of the secret", runs[0].Text)
	}
	if len([]rune(runs[0].Text)) != len("hunter2") {
		t.Fatalf("run text %q, want one mask character per secret rune", runs[0].Text)
	}
	checkRunsInside(t, ti, runs)
	testutil.AssertRunsInked(t, ti)
}

func TestTextInputReportsLabelHelperAndCounter(t *testing.T) {
	installLookTheme(t, false)
	ti := NewTextInput("ti")
	ti.SetLabel("Name")
	ti.SetRequired(true)
	ti.SetHelperText("As on your passport")
	ti.ShowCounter = true
	ti.SetText("Ada")
	layoutField(t, ti)
	runs := ti.PaintedText()
	got := runTexts(runs)
	want := []string{"Ada", "Name *", "As on your passport", ti.counterText()}
	if len(got) != len(want) {
		t.Fatalf("runs = %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("run %d = %q, want %q", i, got[i], want[i])
		}
	}
	checkRunsInside(t, ti, runs)
	testutil.AssertRunsInked(t, ti)
}
