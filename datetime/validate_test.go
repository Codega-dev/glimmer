package datetime

import (
	"fmt"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
)

var _ inputs.Validator = (*DateField)(nil)
var _ inputs.Validator = (*TimeField)(nil)
var _ inputs.Validator = (*DateTimeField)(nil)

func TestDateFieldValidateRequired(t *testing.T) {
	d := NewDateField("d")
	d.SetLabel("Due")
	d.SetRequired(true)
	if d.Validate() {
		t.Fatal("empty required DateField passed")
	}
	if !d.Error() || d.ErrorText() != "Due is required" {
		t.Fatalf("error=%v text=%q", d.Error(), d.ErrorText())
	}

	// An incomplete date (every required segment but one filled) is not empty,
	// so it fails with the temporal message, not the required one. LayoutShort
	// is "1/2/2006": segments [month, /, day, /, year]; leave the day unset.
	f := NewDateField("f")
	f.segmentedField.val[0] = 2
	f.segmentedField.val[4] = 2026
	if f.Validate() {
		t.Fatal("incomplete required DateField passed")
	}
	if !f.Error() || f.ErrorText() != "Incomplete date" {
		t.Fatalf("error=%v text=%q", f.Error(), f.ErrorText())
	}

	// A full date passes.
	f.SetValue(time.Date(2026, time.March, 2, 0, 0, 0, 0, time.Local))
	if !f.Validate() || f.Error() {
		t.Fatalf("full date: validate=%v error=%v", f.Validate(), f.Error())
	}

	d.SetRequired(false)
	if !d.Validate() || d.Error() {
		t.Fatalf("non-required empty DateField: validate=%v error=%v", d.Validate(), d.Error())
	}
}

func TestDateFieldValidateCustomMessage(t *testing.T) {
	d := NewDateField("d")
	d.SetLabel("Due")
	d.SetRequired(true)
	d.SetValidationMessage("Pick a due date")
	if d.Validate() {
		t.Fatal("empty required DateField passed")
	}
	if d.ErrorText() != "Pick a due date" {
		t.Fatalf("ErrorText = %q, want the custom message", d.ErrorText())
	}
}

func TestDateFieldValidateProxies(t *testing.T) {
	d := NewDateField("d")
	d.SetValidateOn(inputs.ValidateOnBlur)
	d.SetValidationMessage("Pick a due date")
	if d.ValidateOn() != inputs.ValidateOnBlur || d.ValidationMessage() != "Pick a due date" {
		t.Fatalf("trigger=%v message=%q", d.ValidateOn(), d.ValidationMessage())
	}
}

func TestTimeFieldValidateIncomplete(t *testing.T) {
	f := NewTimeField("t")
	f.SetRequired(false)
	f.Validate() // empty and not required: passes
	if f.Error() {
		t.Fatal("empty non-required TimeField showed an error")
	}

	// A partially filled clock (only the hour) is not empty, so Validate
	// fails with the temporal message. LayoutTime12 is "3:04 PM": segments
	// [hour, :, minute, ' ', ampm]; fill only the hour.
	f2 := NewTimeField("t2")
	f2.segmentedField.val[0] = 5
	if f2.Validate() {
		t.Fatal("incomplete TimeField passed")
	}
	if !f2.Error() || f2.ErrorText() != "Incomplete time" {
		t.Fatalf("error=%v text=%q", f2.Error(), f2.ErrorText())
	}

	// A full time passes.
	f2.SetValue(time.Date(2006, 1, 2, 5, 4, 0, 0, time.UTC))
	if !f2.Validate() || f2.Error() {
		t.Fatalf("full time: validate=%v error=%v", f2.Validate(), f2.Error())
	}
}

func TestSegmentedFieldValidateBlursWhenValidateOnBlur(t *testing.T) {
	blur := func(f *segmentedField) {
		f.OnFocus(&core.FocusEvent{Gained: true})
		f.OnFocus(&core.FocusEvent{Gained: false})
	}
	d := NewDateField("d")
	d.SetRequired(true)
	d.SetValidateOn(inputs.ValidateOnBlur)
	blur(d.segmentedField)
	if !d.Error() {
		t.Fatal("ValidateOnBlur: blur showed no error")
	}
	g := NewDateField("g")
	g.SetRequired(true)
	g.SetValidateOn(inputs.ValidateOnSave)
	blur(g.segmentedField)
	if g.Error() {
		t.Fatal("ValidateOnSave: blur showed an error")
	}
}

// TestFieldSpecsCarryValidation covers the three segmented date/time fields:
// each catalog entry carries ValidationMessage (Label "Error message",
// FieldString) and ValidateOn (Label "Validate on", FieldEnum, the Save /
// "Blur and save" options, Default ValidateOnSave) listed right after
// Required, and writing both through the catalog changes what Validate shows.
// The companion inputs test covers the other six field widgets; it cannot be
// merged into one binary because importing datetime there would register its
// date editor, which the inputs condition test asserts is absent.
func TestFieldSpecsCarryValidation(t *testing.T) {
	for _, name := range []string{"DateField", "TimeField", "DateTimeField"} {
		t.Run(name, func(t *testing.T) {
			w, ok := catalog.Get(name)
			if !ok {
				t.Fatalf("catalog has no entry %q", name)
			}
			// Structural: ValidationMessage and ValidateOn sit right after
			// Required, with the shared labels, types, defaults and options.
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
			// catalog, check the empty field fails showing the written message.
			// A new segmented field is empty (every segment unset).
			inst := w.New("cv_" + name)
			if err := catalogSpecSet(w, inst, "Required", true); err != nil {
				t.Fatalf("%s: set Required: %v", name, err)
			}
			if err := catalogSpecSet(w, inst, "ValidationMessage", "Pick something"); err != nil {
				t.Fatalf("%s: set ValidationMessage: %v", name, err)
			}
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
// an instance, so the test can read the error uniformly.
func catalogSpecGet(w catalog.Widget, inst core.Widget, name string) any {
	for _, f := range append(append([]catalog.FieldSpec{}, w.Fields...), w.Features...) {
		if f.Name == name {
			return f.Get(inst)
		}
	}
	return nil
}
