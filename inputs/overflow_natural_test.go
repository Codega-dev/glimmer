package inputs

import (
	"fmt"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// layoutAtNatural lays w out at exactly its unconstrained natural size — what
// a content-sized host (a Popover, a hugging row) grants — and draws it, so
// every resting ellipsis decision has run.
func layoutAtNatural(w core.Widget) render.Size {
	nat := w.Measure(render.Constraints{})
	for pass := 0; pass < 3; pass++ {
		w.Layout(render.Rect{W: nat.W, H: nat.H})
	}
	w.Draw(canvas.NewCPUSurface(nat.W+8, nat.H+8))
	return nat
}

// droppedText walks w and reports the full string of every text surface that
// ellipsized (or noted hidden content) on its last draw. A single-line field
// is also checked against its laid-out text box directly: the overflow seam
// reads a box with no width as "no width yet" and reports nothing, so a field
// squeezed to a zero-width box would otherwise paint past its chrome unseen.
func droppedText(w core.Widget) []string {
	var out []string
	field := func(id string, t *TextInput) {
		if t.overflow.droppedNow() {
			out = append(out, id+": "+t.overflow.full)
			return
		}
		if t.Multiline {
			return
		}
		shown := t.displayText()
		if shown == "" && t.overflowFull == "" {
			shown = t.placeholder
		}
		left, right := t.textContentBounds(t.themedStyle())
		if need := render.MeasureUITextWidth(shown); right-left < need {
			out = append(out, fmt.Sprintf("%s: %q needs %dpx, text box is %dpx", id, shown, need, right-left))
		}
	}
	var walk func(core.Widget)
	walk = func(w core.Widget) {
		switch v := w.(type) {
		case *ComboBox:
			field(v.ID(), v.input)
			return // the trigger is checked through its combo
		case *TextInput:
			field(v.ID(), v)
		case *Label:
			if v.overflow.droppedNow() {
				out = append(out, v.ID()+": "+v.overflow.full)
			}
		}
		for _, ch := range w.Children() {
			walk(ch)
		}
	}
	walk(w)
	return out
}

// A single-line text surface laid out at its own natural width shows all of
// its text: Measure and the draw path's content box come from one function
// (TextInput.chromeWidth), so natural width can never be a few pixels short
// of what the ellipsis fitter sees. Covers each adornment shape the draw path
// reserves for — the regression was a hand-summed Measure that kept fewer
// pixels than the draw path beside a chevron or a leading glyph.
func TestNaturalWidthNeverEllipsizes(t *testing.T) {
	installCardTheme(t)
	cases := map[string]func() core.Widget{
		"bare small text": func() core.Widget {
			ed := bareText("t")
			ed.SetText("is any of these")
			return ed
		},
		"bare placeholder only": func() core.Widget {
			ed := bareText("t")
			ed.SetPlaceholder("message if blocked")
			return ed
		},
		"outlined with icons and long text": func() core.Widget {
			ed := NewTextInput("t")
			ed.SetVariant(theme.TextInputOutlined)
			ed.SetLeadingIcon(theme.IconSearch)
			ed.SetTrailingIcon(theme.IconClose)
			ed.SetText("a value long enough to pass the two hundred and twenty pixel default")
			return ed
		},
		"columns capacity": func() core.Widget {
			ed := NewTextInput("t")
			ed.Columns = 6
			ed.SetText("000000")
			return ed
		},
		"compact combo with glyph and clear": func() core.Widget {
			cb := bareCombo("cb", ComboAutocomplete)
			cb.SetOptions([]string{"Type", "Title"})
			cb.SetValue("Type")
			cb.Clearable = true
			cb.Trigger().SetLeadingIcon(theme.IconCheckBox)
			return cb
		},
		"compact combo prompt only": func() core.Widget {
			// No options, so nothing is selected and the prompt is all
			// the trigger shows.
			cb := bareCombo("cb", ComboAutocomplete)
			cb.SetPlaceholder("pick a field")
			return cb
		},
		"compact combo operator": func() core.Widget {
			cb := bareCombo("cb", ComboSelect)
			cb.SetOptions([]string{"is", "is any of"})
			cb.SetValue("is any of")
			return cb
		},
		"standalone combo": func() core.Widget {
			cb := NewComboBox("cb", []string{"bugs", "a much longer workflow kind name than the floor"})
			cb.SetValue("bugs")
			return cb
		},
		"chip multi combo": func() core.Widget {
			cb := bareCombo("cb", ComboAutocomplete)
			cb.Multiple = true
			cb.SetOptions([]string{"Dev", "Task", "Bug"})
			cb.SetValues([]string{"Dev", "Task"})
			return cb
		},
		"ellipsis label with icons": func() core.Widget {
			l := NewLabel("l", "needs a written description")
			l.Truncate = TruncateEllipsis
			l.IconName = theme.IconWarning
			l.EndIconName = theme.IconClose
			return l
		},
	}
	for name, build := range cases {
		t.Run(name, func(t *testing.T) {
			w := build()
			nat := layoutAtNatural(w)
			if got := droppedText(w); len(got) > 0 {
				t.Errorf("laid out at natural %v, still ellipsized: %v", nat, got)
			}
		})
	}
}

// The filter popover sizes to the Panel rule editor's natural width, so the
// whole sentence — field glyph, operator, value chips — must read in full
// there. Reproduces the "T… / is an…" report on the funnel and FilterBar.
func TestRuleEditorPanelAtNaturalWidthShowsWholeSentence(t *testing.T) {
	installCardTheme(t)
	schema := predicate.SliceSchema([]predicate.Field{
		{Ref: "type", Label: "Type", Kind: predicate.KindChoice, Options: []predicate.Option{{Value: "Dev", Label: "Dev"}, {Value: "Task", Label: "Task"}}},
		{Ref: "title", Label: "Title", Kind: predicate.KindText},
	})
	for name, n := range map[string]predicate.Node{
		"is any of":  {Op: predicate.OpIn, Ref: "type", Val: []string{"Dev", "Task"}},
		"blank leaf": {Op: predicate.OpEq},
		"text value": {Op: predicate.OpEq, Ref: "title", Val: "auth"},
	} {
		t.Run(name, func(t *testing.T) {
			ed := NewRuleEditor("re", schema, n)
			nat := layoutAtNatural(ed)
			if got := droppedText(ed); len(got) > 0 {
				t.Errorf("editor at natural %v ellipsized: %v", nat, got)
			}
		})
	}
}

// Chips that all show hide nothing, so the trigger offers no hover tooltip;
// once the box is too narrow for them the joined selection is noted hidden.
func TestChipComboDroppedOnlyWhenChipsOverflow(t *testing.T) {
	installCardTheme(t)
	cb := bareCombo("cb", ComboAutocomplete)
	cb.Multiple = true
	cb.SetOptions([]string{"Dev", "Task"})
	cb.SetValues([]string{"Dev", "Task"})
	nat := layoutAtNatural(cb)
	if cb.input.overflow.droppedNow() {
		t.Fatalf("chips fit at natural %v but trigger noted them hidden", nat)
	}
	narrow := render.Rect{W: nat.W / 2, H: nat.H}
	cb.Layout(narrow)
	cb.Draw(canvas.NewCPUSurface(nat.W, nat.H))
	if !cb.input.overflow.droppedNow() || cb.input.overflow.full != "Dev, Task" {
		t.Errorf("chips overflowing a half-width box: dropped=%v full=%q, want true and %q",
			cb.input.overflow.droppedNow(), cb.input.overflow.full, "Dev, Task")
	}
}
