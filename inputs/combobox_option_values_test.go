package inputs

import (
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

// TestComboBoxOptionValuesField pins the catalog OptionValues field: bound in
// order Options, then OptionValues, then Value, a parallel list of machine
// values lets a combo show labels while committing ids. SetOptions clears the
// mapping, a wrong-length list leaves labels as values, and none of it
// publishes Changed.
func TestComboBoxOptionValuesField(t *testing.T) {
	ops, ok := catalog.FieldSpecFor("ComboBox", "Options")
	if !ok {
		t.Fatal("ComboBox has no Options field")
	}
	vals, ok := catalog.FieldSpecFor("ComboBox", "OptionValues")
	if !ok {
		t.Fatal("ComboBox has no OptionValues field")
	}
	value, ok := catalog.FieldSpecFor("ComboBox", "Value")
	if !ok {
		t.Fatal("ComboBox has no Value field")
	}
	c := NewComboBox("cb", nil)
	c.SetComboVariant(ComboAutocomplete)
	fires := 0
	c.SubscribeChanged(func(ComboChangeEvent) { fires++ })
	ops.Set(c, []string{"Applied", "Dead"})
	vals.Set(c, []string{"st-applied", "st-dead"})
	value.Set(c, "st-dead")
	if c.Value() != "st-dead" {
		t.Errorf("Value = %q, want st-dead", c.Value())
	}
	if c.Selected != 1 {
		t.Errorf("Selected = %d, want 1", c.Selected)
	}
	if got := c.Trigger().Text(); got != "Dead" {
		t.Errorf("trigger = %q, want Dead", got)
	}
	if got, _ := vals.Get(c).([]string); !reflect.DeepEqual(got, []string{"st-applied", "st-dead"}) {
		t.Errorf("OptionValues Get = %v, want the two ids", got)
	}
	c.SetOptions([]string{"Applied", "Dead", "Other"})
	if c.OptionValues() != nil {
		t.Errorf("OptionValues after SetOptions = %v, want nil", c.OptionValues())
	}
	vals.Set(c, []string{"st-applied"})
	if c.OptionValues() != nil {
		t.Errorf("OptionValues after a wrong-length Set = %v, want nil", c.OptionValues())
	}
	if fires != 1 {
		t.Errorf("Changed published %d times, want 0", fires)
	}
}
