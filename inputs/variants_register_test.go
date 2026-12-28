package inputs

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/internal/gatecheck"
)

// wantVariants is the recorded result of the built-in variant registrations:
// every base that carries built-ins, with the names catalog.Variants returns
// for it. Tree's list carries the names the Tree registrations hand out twice
// over ("Table", "Compact", "Actions" appear again inside "Table Compact
// Actions"), so the table records exactly what the registrations produce. The
// test below asserts the registry still matches it, so a base whose variants
// went missing, or a stray new one, fails here.
var wantVariants = map[string][]string{
	"Accordion":    {"Bare", "Rounded", "Square"},
	"Badge":        {"Count", "Dot"},
	"Button":       {"Close", "Elevated", "Filled", "Icon", "Nav", "Outlined", "Tab", "Text"},
	"ButtonGroup":  {"DialogActions", "Elevated", "Filled", "Navigation", "Outlined", "Segmented", "SegmentedMulti", "Split", "SplitOutlined", "StackedActions", "Switch", "Text", "ToolbarFloating"},
	"Card":         {"Elevated", "Filled", "Outlined"},
	"Checkbox":     {"Checkbox", "CheckboxTask"},
	"Chip":         {"Filled", "Filter", "Label", "Outlined", "Soft"},
	"ComboBox":     {"Bare", "Filled", "Outlined"},
	"Container":    {"Filled", "Outlined", "Plain"},
	"Drawer":       {"Permanent", "Persistent", "Temporary"},
	"Label":        {"Simple"},
	"NumberInput":  {"Bare", "Filled", "Outlined"},
	"RadioButton":  {"Card", "Ring"},
	"Stepper":      {"AlternativeLabel", "Horizontal", "NonLinear", "Vertical"},
	"TabView":      {"FullWidth", "Inline", "Standard", "Stepper"},
	"TextInput":    {"Bare", "Filled", "Outlined", "Password"},
	"Tree":         {"Embedded", "Gantt", "GanttCompact", "GanttFigure", "GanttPortfolio", "List", "Paginated", "Table", "Table Compact Actions", "Tree"},
	"ChipInput":    {"Bare", "Filled", "Outlined"},
	"ColorField":   {"Bare", "Filled", "Outlined"},
	"ColorWheel":   {"Default"},
	"PropertyGrid": {"Compact", "Standard"},
	"SpaceField":   {"Bare", "Filled", "Outlined"},
}

// TestVariantsRegisterWithTheirWidget asserts the registered built-in variants
// match the recorded table, and that no init in the package registers a
// variant for a base another file registers.
func TestVariantsRegisterWithTheirWidget(t *testing.T) {
	// The check takes a directory; point it at this package's own directory,
	// which is the test binary's working directory.
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd: %v", err)
	}
	if st, err := os.Stat(filepath.Join(dir, "variants_register_test.go")); err != nil || st.IsDir() {
		t.Fatalf("cannot locate this package's directory (%s): %v", dir, err)
	}
	for base, want := range wantVariants {
		got := catalog.Variants(base)
		if len(got) == 0 {
			t.Errorf("Variants(%q) is empty; the base or its variants are not registered", base)
			continue
		}
		if !equalVariantNames(got, want) {
			t.Errorf("Variants(%q) = %v, want %v", base, got, want)
		}
	}
	if err := gatecheck.CheckVariantsRegisterWithTheirWidget(dir); err != nil {
		t.Error(err)
	}
}

// equalVariantNames compares two ordered variant-name lists.
func equalVariantNames(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
