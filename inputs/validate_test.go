package inputs_test

import (
	"fmt"
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// TestFieldSpecsCarryValidation proves the shared field specs reach every
// field-like widget, both structurally and behaviourally. For each catalog
// entry that registers FieldSpecs the entry carries ValidationMessage (Label
// "Error message", FieldString) and ValidateOn (Label "Validate on", FieldEnum,
// the Save / "Blur and save" options, Default ValidateOnSave) listed right
// after Required, and writing both through the catalog changes what Validate
// shows when the check fails. This test covers the six inputs fields; the
// three datetime fields are covered by the same-named test in the datetime
// package — importing datetime here would register its date editor, which the
// condition test in this package asserts is absent.
func TestFieldSpecsCarryValidation(t *testing.T) {
	validateLight(t)
	names := []string{
		"TextInput", "NumberInput", "ComboBox", "ColorField", "SpaceField",
		"ChipInput",
	}
	// empty brings a widget to its failing (empty) state. Most catalog New
	// factories build the field empty already; the ones that ship a default
	// value (NumberInput "0", the ColorField's "000000ff", the ChipInput's
	// preset chips, the SpaceField's rung-3 selection) are cleared here.
	empty := func(w core.Widget) {
		switch f := w.(type) {
		case *inputs.ComboBox:
			f.ClearSelection()
		case *inputs.NumberInput:
			f.Input().SetText("")
		case *inputs.ColorField:
			core.FindByID(f, f.ID()+"_field").(*inputs.TextInput).SetText("")
		case *inputs.ChipInput:
			f.SetValues(nil)
		case *inputs.SpaceField:
			core.FindByID(f, f.ID()+"_combo").(*inputs.ComboBox).ClearSelection()
		}
	}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			w, ok := catalog.Get(name)
			if !ok {
				t.Fatalf("catalog has no entry %q", name)
			}
			// Structural: ValidationMessage and ValidateOn sit right after
			// Required, and carry the shared labels, types, defaults and options.
			idx := -1
			for i, f := range w.Features {
				if f.Name == "Required" {
					idx = i
					break
				}
			}
			if idx < 0 || idx+2 >= len(w.Features) {
				t.Fatalf("%s: Required not found with two specs after it", name)
			}
			vm := w.Features[idx+1]
			vo := w.Features[idx+2]
			if vm.Name != "ValidationMessage" || vm.Label != "Error message" || vm.Type != catalog.FieldString || vm.Default != "" {
				t.Fatalf("%s: ValidationMessage = %+v, want Name/Label/Type/Default", name, vm)
			}
			if vo.Name != "ValidateOn" || vo.Label != "Validate on" || vo.Type != catalog.FieldEnum || vo.Default != inputs.ValidateOnSave {
				t.Fatalf("%s: ValidateOn = %+v, want Name/Label/Type/Default", name, vo)
			}
			if len(vo.Options) != 2 ||
				vo.Options[0].Value != inputs.ValidateOnSave || vo.Options[0].Label != "Save" ||
				vo.Options[1].Value != inputs.ValidateOnBlur || vo.Options[1].Label != "Blur and save" {
				t.Fatalf("%s: ValidateOn options = %+v", name, vo.Options)
			}

			// Behavioural: write Required and ValidationMessage through the
			// catalog, drive the widget to an empty value, and check that
			// Validate shows the message the catalog wrote.
			inst := w.New("cv_" + name)
			if err := catalogSpecSet(w, inst, "Required", true); err != nil {
				t.Fatalf("%s: set Required: %v", name, err)
			}
			if err := catalogSpecSet(w, inst, "ValidationMessage", "Pick something"); err != nil {
				t.Fatalf("%s: set ValidationMessage: %v", name, err)
			}
			empty(inst)
			if inst.(inputs.Validator).Validate() {
				t.Fatalf("%s: Validate passed on an empty required field", name)
			}
			if got := catalogSpecGet(w, inst, "ErrorText"); got != "Pick something" {
				t.Fatalf("%s: error text after Validate = %q, want the catalog-set message", name, got)
			}
		})
	}
}

// catalogSpecSet finds a field spec by name across a widget's Fields and
// Features and writes v to the instance.
func catalogSpecSet(w catalog.Widget, inst core.Widget, name string, v any) error {
	for _, f := range append(append([]catalog.FieldSpec{}, w.Fields...), w.Features...) {
		if f.Name == name {
			f.Set(inst, v)
			return nil
		}
	}
	return fmt.Errorf("no field spec %q", name)
}

// catalogSpecGet reads a field spec (ErrorText is a Field, not a Feature) from
// an instance, so the test can read the error uniformly regardless of which
// frame the widget draws through.
func catalogSpecGet(w catalog.Widget, inst core.Widget, name string) any {
	for _, f := range append(append([]catalog.FieldSpec{}, w.Fields...), w.Features...) {
		if f.Name == name {
			return f.Get(inst)
		}
	}
	return nil
}

// TestNumberInputValidate proves NumberInput's checks: an empty required field
// fails with the required message, an out-of-range value fails with the range
// message, and an in-range value passes.
func TestNumberInputValidate(t *testing.T) {
	validateLight(t)
	// Empty required fails with the required message.
	n := inputs.NewNumberInput("n")
	n.SetLabel("Qty")
	n.SetRequired(true)
	n.Input().SetText("") // NewNumberInput ships "0"; clear it to test the empty path
	if n.Validate() {
		t.Fatal("empty required NumberInput passed")
	}
	if !n.Error() || n.Input().ErrorText() != "Qty is required" {
		t.Fatalf("error=%v text=%q", n.Error(), n.Input().ErrorText())
	}
	// Out of range fails with the range message.
	n.SetRange(1, 10)
	n.Input().SetText("50")
	if n.Validate() {
		t.Fatal("out-of-range NumberInput passed")
	}
	if n.Input().ErrorText() != "Must be between 1 and 10" {
		t.Fatalf("range error text = %q", n.Input().ErrorText())
	}
	// In range passes.
	n.Input().SetText("5")
	if !n.Validate() || n.Error() {
		t.Fatalf("in-range NumberInput: validate=%v error=%v", n.Validate(), n.Error())
	}
}

var _ inputs.Validator = (*inputs.TextInput)(nil)
var _ inputs.Validator = (*inputs.ComboBox)(nil)
var _ inputs.Validator = (*inputs.NumberInput)(nil)
var _ inputs.Validator = (*inputs.ChipInput)(nil)
var _ inputs.Validator = (*inputs.ColorField)(nil)
var _ inputs.Validator = (*inputs.SpaceField)(nil)

func validateLight(t *testing.T) theme.Tokens {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })
	return theme.Active().Tokens
}

func reqField(id, label string) *inputs.TextInput {
	f := inputs.NewTextInput(id)
	f.SetLabel(label)
	f.SetRequired(true)
	return f
}

// supportingRowHas reports whether a pixel within tol of want sits in the
// bottom rows of img (the supporting-text row).
func supportingRowHas(img *image.RGBA, want color.RGBA, tol int) bool {
	b := img.Bounds()
	for y := b.Max.Y - 16; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if withinPx(img.RGBAAt(x, y), want, tol) {
				return true
			}
		}
	}
	return false
}

// supportingRowsEqual reports whether the bottom rows of a and b (the
// supporting-text row) are identical pixel for pixel.
func supportingRowsEqual(a, b *image.RGBA) bool {
	ab, bb := a.Bounds(), b.Bounds()
	if ab.Dx() != bb.Dx() || ab.Dy() != bb.Dy() {
		return false
	}
	for dy := 1; dy <= 16; dy++ {
		for x := 0; x < ab.Dx(); x++ {
			if a.RGBAAt(ab.Min.X+x, ab.Max.Y-dy) != b.RGBAAt(bb.Min.X+x, bb.Max.Y-dy) {
				return false
			}
		}
	}
	return true
}

func TestValidateRequiredText(t *testing.T) {
	tok := validateLight(t)
	f := reqField("c", "Customer")
	f.SetHelperText("Pick one")
	if f.Validate() {
		t.Fatal("empty required field passed")
	}
	if !f.Error() || f.ErrorText() != "Customer is required" {
		t.Fatalf("error=%v text=%q", f.Error(), f.ErrorText())
	}
	img, _ := paintField(f, tok, 240)
	if !supportingRowHas(img, tok.Error, 3) {
		t.Error("supporting row has no Error-colour pixel while failing")
	}

	f.SetValidationMessage("Pick a customer")
	f.Validate()
	if f.ErrorText() != "Pick a customer" {
		t.Errorf("ErrorText = %q, want the custom message", f.ErrorText())
	}

	f.SetText("a") // live re-check
	if f.Error() {
		t.Error("error still showing after the value was fixed")
	}
	img, _ = paintField(f, tok, 240)
	if supportingRowHas(img, tok.Error, 3) {
		t.Error("Error-colour pixel in the supporting row after the fix")
	}
	// Caption glyphs are anti-aliased, so no pixel lands within 3 of the
	// helper colour even for a field that never failed (the nearest is 4
	// away). The helper text is checked two ways: a pixel near the colour
	// (tolerance 8), and the supporting row matching, pixel for pixel, a
	// field with the same helper text that was never validated.
	if !supportingRowHas(img, tok.OnSurfaceVariant, 8) {
		t.Error("no helper-colour pixel in the supporting row after the fix")
	}
	fresh := inputs.NewTextInput("fresh")
	fresh.SetLabel("Customer")
	fresh.SetRequired(true)
	fresh.SetHelperText("Pick one")
	fresh.SetText("a")
	want, _ := paintField(fresh, tok, 240)
	if !supportingRowsEqual(img, want) {
		t.Error("supporting row after the fix differs from a field that never failed")
	}

	u := inputs.NewTextInput("u")
	u.SetRequired(true)
	u.Validate()
	if u.ErrorText() != "Required" {
		t.Errorf("unlabelled default = %q, want Required", u.ErrorText())
	}
}

func TestValidateAllShowsEveryError(t *testing.T) {
	validateLight(t)
	root := inputs.NewContainer("root")
	a, b, c := reqField("a", "A"), reqField("b", "B"), reqField("c", "C")
	c.SetText("x")
	root.AddChild(a)
	root.AddChild(b)
	root.AddChild(c)
	if inputs.ValidateAll(root) {
		t.Fatal("ValidateAll true with empty required fields")
	}
	if !a.Error() || !b.Error() || c.Error() {
		t.Errorf("errors a=%v b=%v c=%v, want true true false", a.Error(), b.Error(), c.Error())
	}
}

func TestValidateAllSkipsHidden(t *testing.T) {
	validateLight(t)
	root := inputs.NewContainer("root")
	direct := reqField("d", "D")
	inner := reqField("i", "I")
	box := inputs.NewContainer("box")
	box.AddChild(inner)
	root.AddChild(direct)
	root.AddChild(box)
	direct.SetVisible(false)
	box.SetVisible(false)
	if !inputs.ValidateAll(root) {
		t.Fatal("hidden fields blocked ValidateAll")
	}
	if direct.Error() || inner.Error() {
		t.Error("a hidden field showed an error")
	}
	direct.SetVisible(true)
	box.SetVisible(true)
	if inputs.ValidateAll(root) {
		t.Error("ValidateAll true once the fields are shown again")
	}
}

func TestValidateAllSkipsDisabledAndReadOnly(t *testing.T) {
	validateLight(t)
	root := inputs.NewContainer("root")
	dis, ro := reqField("d", "D"), reqField("r", "R")
	dis.SetEnabled(false)
	ro.SetReadOnly(true)
	root.AddChild(dis)
	root.AddChild(ro)
	if !inputs.ValidateAll(root) {
		t.Fatal("disabled / read-only fields blocked ValidateAll")
	}
	if dis.Error() || ro.Error() {
		t.Error("a skipped field showed an error")
	}
}

func TestValidateOnBlur(t *testing.T) {
	validateLight(t)
	blur := func(f *inputs.TextInput) {
		f.OnFocus(&core.FocusEvent{Gained: true})
		f.OnFocus(&core.FocusEvent{Gained: false})
	}
	f := reqField("f", "F")
	f.SetValidateOn(inputs.ValidateOnBlur)
	blur(f)
	if !f.Error() {
		t.Error("ValidateOnBlur: blur showed no error")
	}
	g := reqField("g", "G")
	g.SetValidateOn(inputs.ValidateOnSave)
	blur(g)
	if g.Error() {
		t.Error("ValidateOnSave: blur showed an error")
	}
}

func TestValidateKeepsHostError(t *testing.T) {
	validateLight(t)
	f := reqField("f", "F")
	f.SetText("x")
	f.SetErrorText("Server refused")
	f.SetError(true)
	if !f.Validate() {
		t.Fatal("filled field failed")
	}
	if !f.Error() || f.ErrorText() != "Server refused" {
		t.Errorf("host error lost: %v %q", f.Error(), f.ErrorText())
	}

	f.SetText("")
	if f.Validate() {
		t.Fatal("empty field passed")
	}
	if f.ErrorText() != "F is required" || !f.Error() {
		t.Errorf("validation error not showing: %v %q", f.Error(), f.ErrorText())
	}
	f.SetText("y")
	if !f.Error() || f.ErrorText() != "Server refused" {
		t.Errorf("host error not restored: %v %q", f.Error(), f.ErrorText())
	}
}

func TestTextInputCatalogCarriesValidation(t *testing.T) {
	validateLight(t)
	w, ok := catalog.Get("TextInput")
	if !ok {
		t.Fatal("TextInput not registered")
	}
	var all []catalog.FieldSpec
	all = append(all, w.Features...)
	idx := -1
	for i, s := range all {
		if s.Name == "Required" {
			idx = i
		}
	}
	if idx < 0 || idx+2 >= len(all) {
		t.Fatal("Required not found with two specs after it")
	}
	msg, on := all[idx+1], all[idx+2]
	if msg.Name != "ValidationMessage" || msg.Label != "Error message" || msg.Type != catalog.FieldString {
		t.Errorf("message spec = %+v", msg)
	}
	if on.Name != "ValidateOn" || on.Label != "Validate on" || on.Type != catalog.FieldEnum || on.Default != inputs.ValidateOnSave {
		t.Errorf("trigger spec = %+v", on)
	}
	if len(on.Options) != 2 || on.Options[0].Value != inputs.ValidateOnSave || on.Options[0].Label != "Save" ||
		on.Options[1].Value != inputs.ValidateOnBlur || on.Options[1].Label != "Blur and save" {
		t.Errorf("options = %+v", on.Options)
	}

	f := inputs.NewTextInput("f")
	f.SetRequired(true)
	msg.Set(f, "Fill me")
	on.Set(f, inputs.ValidateOnBlur)
	if f.ValidateOn() != inputs.ValidateOnBlur || f.ValidationMessage() != "Fill me" {
		t.Fatal("catalog Set did not reach the field")
	}
	f.Validate()
	if f.ErrorText() != "Fill me" {
		t.Errorf("ErrorText = %q", f.ErrorText())
	}
}

func TestComboBoxValidateRequired(t *testing.T) {
	validateLight(t)
	c := inputs.NewComboBox("c", []string{"a", "b"})
	c.ClearSelection() // start with no selection
	c.SetLabel("Pick")
	c.SetRequired(true)
	if c.Validate() {
		t.Fatal("empty required ComboBox passed")
	}
	if !c.Error() || c.ErrorText() != "Pick is required" {
		t.Fatalf("error=%v text=%q", c.Error(), c.ErrorText())
	}
	c.SetValue("a")
	if !c.Validate() || c.Error() {
		t.Fatalf("filled ComboBox: validate=%v error=%v", c.Validate(), c.Error())
	}

	// A Multiple ComboBox is valid once it holds at least one value.
	m := inputs.NewComboBox("m", []string{"a", "b"})
	m.Multiple = true
	m.SetLabel("Tags")
	m.SetRequired(true)
	if m.Validate() {
		t.Fatal("empty required Multiple ComboBox passed")
	}
	if !m.Error() || m.ErrorText() != "Tags is required" {
		t.Fatalf("error=%v text=%q", m.Error(), m.ErrorText())
	}
	m.SetValues([]string{"a", "b"})
	if !m.Validate() || m.Error() {
		t.Fatalf("Multiple ComboBox with values: validate=%v error=%v", m.Validate(), m.Error())
	}
}

func TestChipInputValidateRequired(t *testing.T) {
	validateLight(t)
	c := inputs.NewChipInput("c")
	c.SetLabel("Tags")
	c.SetRequired(true)
	if c.Validate() {
		t.Fatal("empty required ChipInput passed")
	}
	if !c.Error() {
		t.Fatal("empty required ChipInput showed no error")
	}
	c.SetValues([]string{"x"})
	if !c.Validate() || c.Error() {
		t.Fatalf("chipped ChipInput: validate=%v error=%v", c.Validate(), c.Error())
	}
}

func TestNumberInputValidateProxies(t *testing.T) {
	validateLight(t)
	n := inputs.NewNumberInput("n")
	n.SetLabel("Qty")
	n.SetRequired(true)
	n.SetValidateOn(inputs.ValidateOnBlur)
	n.SetValidationMessage("Enter a quantity")
	if n.ValidateOn() != inputs.ValidateOnBlur || n.ValidationMessage() != "Enter a quantity" {
		t.Fatalf("trigger=%v message=%q", n.ValidateOn(), n.ValidationMessage())
	}
}
