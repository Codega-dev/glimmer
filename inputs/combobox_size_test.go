package inputs

import (
	"image"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// SetSize(Small) seats a denser trigger: it measures shorter than Medium.
func TestComboBox_SetSizeSmallMeasuresShorter(t *testing.T) {
	applyDefaultTheme(t)
	opts := []string{"Alpha", "Beta"}
	med := NewComboBox("med", opts)
	small := NewComboBox("small", opts)
	small.SetSize(theme.TextInputSizeSmall)
	if got := small.Size(); got != theme.TextInputSizeSmall {
		t.Fatalf("Size() = %v, want Small", got)
	}
	if got := small.Trigger().Size(); got != theme.TextInputSizeSmall {
		t.Fatalf("trigger Size() = %v, want the forwarded Small", got)
	}
	medH := med.Measure(render.Constraints{}).H
	smallH := small.Measure(render.Constraints{}).H
	if smallH >= medH {
		t.Errorf("Small height %d should measure shorter than Medium %d", smallH, medH)
	}
}

// The catalog Size field mirrors TextInput's (same label, options, default)
// and round-trips through the widget.
func TestComboBox_SizeFieldRoundTrips(t *testing.T) {
	w, ok := catalog.Get("ComboBox")
	if !ok {
		t.Fatalf("ComboBox not registered")
	}
	f, ok := w.LookupField("Size")
	if !ok {
		t.Fatal("Size FieldSpec not found on ComboBox")
	}
	spec := f
	if spec.Label != "Size" || spec.Type != catalog.FieldEnum || spec.Default != theme.TextInputSizeMedium {
		t.Errorf("FieldSpec: Label=%q Type=%v Default=%v, want Size / FieldEnum / TextInputSizeMedium",
			spec.Label, spec.Type, spec.Default)
	}
	if len(spec.Options) != len(textInputSizeOptions) {
		t.Errorf("FieldSpec has %d options, want TextInput's %d", len(spec.Options), len(textInputSizeOptions))
	}
	inst := w.New("cb").(*ComboBox)
	if got := spec.Get(inst); got != theme.TextInputSizeMedium {
		t.Errorf("Get on a fresh combo: %v, want Medium (the constructor default)", got)
	}
	spec.Set(inst, theme.TextInputSizeSmall)
	if inst.Size() != theme.TextInputSizeSmall || spec.Get(inst) != theme.TextInputSizeSmall {
		t.Errorf("after Set(Small): Size=%v Get=%v", inst.Size(), spec.Get(inst))
	}
	if inst.Trigger().Size() != theme.TextInputSizeSmall {
		t.Errorf("after Set(Small): trigger Size=%v, want forwarded", inst.Trigger().Size())
	}
}

// A Small Select trigger keeps its chevron inside the field: the adornment
// is floored by the text-row height, so the centred chevron cannot overflow.
func TestComboBox_SmallTriggerChevronInsideBounds(t *testing.T) {
	applyDefaultTheme(t)
	cb := NewComboBox("cb", []string{"Alpha", "Beta"})
	cb.SetSize(theme.TextInputSizeSmall)
	sz := cb.Measure(render.Constraints{})
	cb.Layout(render.Rect{X: 0, Y: 0, W: sz.W, H: sz.H})
	ib := cb.input.Bounds()
	cr := cb.trailingAdorn.chevronRect()
	if cr.W == 0 || cr.H == 0 {
		t.Fatalf("chevron rect is empty: %+v", cr)
	}
	if cr.X < ib.X || cr.Y < ib.Y || cr.Right() > ib.Right() || cr.Bottom() > ib.Bottom() {
		t.Errorf("Small chevron %+v overflows trigger bounds %+v", cr, ib)
	}
}

// With ChipDisplay the chips clip at the content box as today, and hovering
// the trigger names the full selection joined with ", " through the seam.
func TestComboBox_ChipDisplayHoverShowsSelection(t *testing.T) {
	applyDefaultTheme(t)
	a := "conformance finding needs its denial message"
	b := "value chips that clip at the panel edge"
	cb := NewComboBox("cb", []string{a, b})
	cb.Multiple = true
	cb.ChipDisplay = true
	cb.SetValues([]string{a, b})
	cb.Layout(render.Rect{X: 0, Y: 0, W: 120, H: 60})
	s := canvas.NewCPUSurface(120, 60)
	s.FillRect(image.Rect(0, 0, 120, 60), theme.Active().Tokens.Surface)
	cb.Draw(s)
	joined := a + ", " + b
	if cb.input.overflowFull != joined {
		t.Fatalf("overflowFull = %q, want the joined %q", cb.input.overflowFull, joined)
	}
	if !cb.input.overflow.droppedNow() {
		t.Fatalf("chip strip should drop the joined selection at 120px")
	}
	tip := cb.input.overflow.tip
	if tip == nil {
		t.Fatalf("dropped chip trigger created no tooltip")
	}
	if tip.Text != joined {
		t.Errorf("tooltip text = %q, want %q", tip.Text, joined)
	}
	tip.HoverDelay = 1
	cb.input.OnHover(&core.HoverEvent{Entered: true})
	tip.Update()
	if !tip.Visible() {
		t.Fatalf("chip trigger's tooltip should be visible after hover")
	}
}
