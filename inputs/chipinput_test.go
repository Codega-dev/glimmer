package inputs

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func typeInto(c *ChipInput, s string) {
	for _, r := range s {
		c.entry.OnTextInput(r)
	}
}

func pressChipKey(c *ChipInput, k core.Key) *core.KeyEvent {
	ev := &core.KeyEvent{Key: k}
	c.entry.OnKeyDown(ev)
	return ev
}

func TestChipInputEnterAndCommaCommit(t *testing.T) {
	c := NewChipInput("ci")
	var published [][]string
	c.SubscribeChanged(func(v []string) { published = append(published, v) })

	typeInto(c, "a@x.com")
	pressChipKey(c, core.KeyEnter)
	typeInto(c, "b@x.com,")

	if got, want := c.Values(), []string{"a@x.com", "b@x.com"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Values = %v, want %v", got, want)
	}
	if len(published) != 2 {
		t.Fatalf("Changed published %d times, want 2", len(published))
	}
	if c.entry.Text() != "" {
		t.Errorf("entry not cleared: %q", c.entry.Text())
	}
	if len(c.chips) != 2 {
		t.Errorf("chip widgets = %d, want 2", len(c.chips))
	}
}

func TestChipInputBackspaceOnEmptyRemovesLastChip(t *testing.T) {
	c := NewChipInput("ci")
	c.SetValues([]string{"a", "b"})
	pressChipKey(c, core.KeyBackspace)
	if got := c.Values(); !reflect.DeepEqual(got, []string{"a"}) {
		t.Fatalf("Values = %v, want [a]", got)
	}
	typeInto(c, "xy")
	pressChipKey(c, core.KeyBackspace)
	if got := c.Values(); !reflect.DeepEqual(got, []string{"a"}) {
		t.Fatalf("Backspace with text must edit the text, Values = %v", got)
	}
	if c.entry.Text() != "x" {
		t.Errorf("entry = %q, want x", c.entry.Text())
	}
}

func TestChipInputValidatorRefusesAndMarks(t *testing.T) {
	c := NewChipInput("ci")
	c.SetValidator(func(s string) error {
		if !strings.Contains(s, "@") {
			return errors.New("Not an email address")
		}
		return nil
	})
	typeInto(c, "nope")
	pressChipKey(c, core.KeyEnter)
	if len(c.Values()) != 0 {
		t.Fatalf("invalid entry committed: %v", c.Values())
	}
	if !c.Invalid() || !c.field.Error() || c.field.ErrorText() != "Not an email address" {
		t.Errorf("invalid not marked: invalid=%v frame error=%v text=%q", c.Invalid(), c.field.Error(), c.field.ErrorText())
	}
	if c.entry.Text() != "nope" {
		t.Errorf("refused text must stay, got %q", c.entry.Text())
	}
	c.entry.SetText("ok@x.com")
	if c.Invalid() {
		t.Errorf("editing must clear the invalid mark")
	}
	pressChipKey(c, core.KeyEnter)
	if got := c.Values(); !reflect.DeepEqual(got, []string{"ok@x.com"}) {
		t.Fatalf("Values = %v", got)
	}
}

// TestChipInputPlaceholderRoundTrips: the placeholder the entry is given
// comes back through Placeholder.
func TestChipInputPlaceholderRoundTrips(t *testing.T) {
	c := NewChipInput("ci")
	c.SetPlaceholder("To")
	if got := c.Placeholder(); got != "To" {
		t.Fatalf("Placeholder = %q, want %q", got, "To")
	}
}

func TestChipInputChipsRemovable(t *testing.T) {
	c := NewChipInput("ci")
	c.SetValues([]string{"a", "b", "c"})
	var n int
	c.SubscribeChanged(func([]string) { n++ })
	c.chips[1].deleted.Publish(struct{}{})
	if got := c.Values(); !reflect.DeepEqual(got, []string{"a", "c"}) {
		t.Fatalf("Values = %v, want [a c]", got)
	}
	if n != 1 || len(c.chips) != 2 {
		t.Errorf("published %d, chips %d", n, len(c.chips))
	}
}

// TestChipInputValuesField pins the catalog Values field: a stamped row's
// chips bind through it, the SetValues invariant holds (blank and repeated
// values dropped, nothing published), and a user removal afterwards still
// publishes Changed.
func TestChipInputValuesField(t *testing.T) {
	spec, ok := catalog.FieldSpecFor("ChipInput", "Values")
	if !ok {
		t.Fatal("ChipInput has no Values field")
	}
	c := NewChipInput("ci")
	var published [][]string
	c.SubscribeChanged(func(v []string) { published = append(published, v) })
	spec.Set(c, []string{"a", "b", "a", " "})
	if got := c.Values(); !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Fatalf("Values = %v, want [a b]", got)
	}
	if len(published) != 0 {
		t.Fatalf("SetValues published %d times, want 0", len(published))
	}
	if got, _ := spec.Get(c).([]string); !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Fatalf("Get = %v, want [a b]", got)
	}
	c.chips[0].deleted.Publish(struct{}{})
	if len(published) != 1 {
		t.Fatalf("removal published %d times, want 1", len(published))
	}
	if got := published[0]; !reflect.DeepEqual(got, []string{"b"}) {
		t.Errorf("published = %v, want [b]", got)
	}
}

func TestChipInputIgnoresDuplicatesAndSetValuesIsSilent(t *testing.T) {
	c := NewChipInput("ci")
	var n int
	c.SubscribeChanged(func([]string) { n++ })
	c.SetValues([]string{"a", " a ", ""})
	if n != 0 || len(c.Values()) != 1 {
		t.Fatalf("SetValues: published %d, values %v", n, c.Values())
	}
	typeInto(c, "a")
	pressChipKey(c, core.KeyEnter)
	if n != 0 || len(c.Values()) != 1 {
		t.Errorf("duplicate commit changed state: %d %v", n, c.Values())
	}
}

// TestChipInputEntryPaintsNoRing: the entry inside the frame paints no ring
// of its own while focused — the frame's ring is the one focus signal, so no
// Primary (or Error) pixel appears inside the frame's border.
func TestChipInputEntryPaintsNoRing(t *testing.T) {
	applyDefaultTheme(t)
	c := NewChipInput("ci")
	c.entry.OnFocus(&core.FocusEvent{Gained: true})
	c.Layout(render.Rect{W: 380, H: 120})
	surf := canvas.NewCPUSurface(380, 120)
	c.Draw(surf)
	img := surf.Image()
	tk := theme.Active().Tokens

	if st := c.entry.chrome(); st.BorderWidth > 0 {
		t.Errorf("entry chrome BorderWidth = %d, want none (the frame shows focus)", st.BorderWidth)
	}
	fb := c.field.Bounds()
	st := c.field.themedStyle()
	top := fb.Y + c.field.labelRow()
	bw := st.BorderWidth
	for y := top + bw; y < top+c.field.bodyBoxHeight(st)-bw; y++ {
		for x := fb.X + bw; x < fb.X+fb.W-bw; x++ {
			px := img.RGBAAt(x, y)
			if px == tk.Primary {
				t.Fatalf("Primary pixel at (%d,%d) inside the frame: the entry paints its own ring", x, y)
			}
			if px == tk.Error {
				t.Fatalf("Error pixel at (%d,%d) inside the frame: the entry paints its own ring", x, y)
			}
		}
	}
}

// TestChipInputFrameShowsFocus: the entry's focus drives the frame's focused
// state — the frame's own 2px Primary ring — and blur returns the resting
// 1px outline.
func TestChipInputFrameShowsFocus(t *testing.T) {
	applyDefaultTheme(t)
	c := NewChipInput("ci")
	tk := theme.Active().Tokens
	if got := c.field.themedStyle().BorderWidth; got != 1 {
		t.Fatalf("rest frame BorderWidth %d, want 1 (Outlined)", got)
	}
	c.entry.OnFocus(&core.FocusEvent{Gained: true})
	if !c.entry.IsFocused() || !c.field.IsFocused() {
		t.Fatalf("entry focused=%v frame focused=%v after a focus-gained event, want both", c.entry.IsFocused(), c.field.IsFocused())
	}
	if st := c.field.themedStyle(); st.BorderColor == nil || *st.BorderColor != tk.Primary || st.BorderWidth != fieldActiveBorderWidth {
		t.Errorf("focused frame = %v / %d, want Primary %v at %d", st.BorderColor, st.BorderWidth, tk.Primary, fieldActiveBorderWidth)
	}
	c.entry.OnFocus(&core.FocusEvent{Gained: false})
	if c.field.IsFocused() {
		t.Error("frame still focused after the entry blurred")
	}
	if got := c.field.themedStyle().BorderWidth; got != 1 {
		t.Errorf("blurred frame BorderWidth %d, want 1", got)
	}
}

// TestChipInputInvalidShowsErrorOnce: a refused entry puts the frame in its
// error state (2px Error ring, the message in the error row) and the entry
// paints no error of its own; editing clears it, and the frame returns to
// Primary while focused.
func TestChipInputInvalidShowsErrorOnce(t *testing.T) {
	applyDefaultTheme(t)
	c := NewChipInput("ci")
	c.SetValidator(func(s string) error {
		if s != "ok@x.com" {
			return errors.New("Not an email address")
		}
		return nil
	})
	tk := theme.Active().Tokens
	typeInto(c, "nope")
	pressChipKey(c, core.KeyEnter)
	if !c.Invalid() {
		t.Fatalf("refused commit did not mark invalid")
	}
	if st := c.field.themedStyle(); st.BorderColor == nil || *st.BorderColor != tk.Error || st.BorderWidth != fieldActiveBorderWidth {
		t.Errorf("invalid frame = %v / %d, want Error %v at %d", st.BorderColor, st.BorderWidth, tk.Error, fieldActiveBorderWidth)
	}
	if c.field.ErrorText() != "Not an email address" {
		t.Errorf("frame error text = %q, want the message", c.field.ErrorText())
	}
	if c.entry.hasError {
		t.Errorf("entry hasError = true: the entry must not paint an error ring, the frame is the indication")
	}
	c.entry.OnFocus(&core.FocusEvent{Gained: true})
	c.entry.SetText("ok@x.com")
	if c.Invalid() || c.field.Error() {
		t.Fatalf("editing did not clear the invalid mark (invalid=%v frame error=%v)", c.Invalid(), c.field.Error())
	}
	if st := c.field.themedStyle(); st.BorderColor == nil || *st.BorderColor != tk.Primary {
		t.Errorf("after edit while focused, frame border = %v, want Primary", st.BorderColor)
	}
	c.entry.OnFocus(&core.FocusEvent{Gained: false})
	if got := c.field.themedStyle().BorderWidth; got != 1 {
		t.Errorf("after blur, frame BorderWidth %d, want 1", got)
	}
}

// TestChipInputFrameWidthMatchesTextInput: the frame IS a TextInput, so its
// focused ring is TextInput's outlined focused width.
func TestChipInputFrameWidthMatchesTextInput(t *testing.T) {
	applyDefaultTheme(t)
	c := NewChipInput("ci")
	c.entry.OnFocus(&core.FocusEvent{Gained: true})
	tok := theme.Active().Tokens
	got := c.field.themedStyle().BorderWidth
	want := textInputChrome(tok, theme.TextInputOutlined, textInputFocused).BorderWidth
	if got != want {
		t.Errorf("focused frame BorderWidth %d, want TextInput outlined focused %d", got, want)
	}
}

func TestChipInputContentDoesNotMoveOnFocus(t *testing.T) {
	applyDefaultTheme(t)
	c := NewChipInput("ci")
	c.SetValues([]string{"a@x.com"})
	c.Layout(render.Rect{W: 380, H: 120})
	if len(c.chips) == 0 {
		t.Fatal("no chips after SetValues")
	}
	entryBefore, chipBefore := c.entry.Bounds(), c.chips[0].Bounds()
	c.entry.OnFocus(&core.FocusEvent{Gained: true})
	c.Layout(render.Rect{W: 380, H: 120})
	entryAfter, chipAfter := c.entry.Bounds(), c.chips[0].Bounds()
	if entryBefore != entryAfter {
		t.Errorf("entry bounds moved on focus: before %+v after %+v", entryBefore, entryAfter)
	}
	if chipBefore != chipAfter {
		t.Errorf("chip bounds moved on focus: before %+v after %+v", chipBefore, chipAfter)
	}
}

func TestChipInputEntryTextHasInset(t *testing.T) {
	applyDefaultTheme(t)
	c := NewChipInput("ci")
	c.Layout(render.Rect{W: 380, H: 120})
	st := c.entry.themedStyle()
	left, _ := c.entry.textContentBounds(st)
	if got, want := left-st.Padding.Left, theme.Active().Tokens.Space(1); got < want {
		t.Errorf("entry text starts %dpx right of its padding, want at least Space(1) = %d", got, want)
	}
}

func TestChipInputFillsParentWidth(t *testing.T) {
	applyDefaultTheme(t)
	host := NewContainer("host")
	host.SetVariant(theme.ContainerPlain)
	host.SetLayout(layout.NewVerticalLayout(0))
	c := NewChipInput("ci")
	host.AddChild(c)
	host.Layout(render.Rect{W: 380, H: 200})
	if got := c.Bounds().W; got != 380 {
		t.Errorf("empty ChipInput W = %d, want 380", got)
	}
	if got := c.field.Bounds().W; got != c.Bounds().W {
		t.Errorf("empty frame W = %d, want the ChipInput width %d", got, c.Bounds().W)
	}
	c.SetValues([]string{"a@x.com", "b@x.com", "c@x.com"})
	host.Layout(render.Rect{W: 380, H: 200})
	if got := c.Bounds().W; got != 380 {
		t.Errorf("ChipInput with chips W = %d, want 380", got)
	}
	if got := c.field.Bounds().W; got != c.Bounds().W {
		t.Errorf("frame with chips W = %d, want the ChipInput width %d", got, c.Bounds().W)
	}
}

// TestChipInputRowsGrowTheBox: chips that wrap to a second row grow the
// frame's box on the first Measure (before any Layout — a static render
// measures once), and every chip lies inside the box. The frame measures its
// content unconstrained, so the row must wrap at the width ChipInput.Measure
// was offered; it used to measure one row and clip the second.
func TestChipInputRowsGrowTheBox(t *testing.T) {
	applyDefaultTheme(t)
	one := NewChipInput("one")
	one.SetValues([]string{"a@x.com"})
	oneH := one.Measure(render.Constraints{MaxW: 300}).H

	c := NewChipInput("ci")
	c.SetValues([]string{"jane@acme.com", "sales@example.com", "priya.s@example.com"})
	sz := c.Measure(render.Constraints{MaxW: 300})
	if sz.H <= oneH {
		t.Fatalf("three wrapping chips measure %d tall, want taller than one row's %d", sz.H, oneH)
	}
	c.Layout(render.Rect{W: 300, H: sz.H})
	st := c.field.themedStyle()
	boxTop := c.field.Bounds().Y + c.field.labelRow()
	boxBottom := boxTop + c.field.bodyBoxHeight(st)
	for _, ch := range c.chips {
		if b := ch.Bounds(); b.Y < boxTop || b.Y+b.H > boxBottom {
			t.Errorf("chip %q at rows %d..%d, outside the box %d..%d", ch.ID(), b.Y, b.Y+b.H, boxTop, boxBottom)
		}
	}
}
