package inputs

import "testing"

// TestCellValueStringJoinsLists pins the list join that lets a row field
// holding several values feed a string prop through a CellTemplate
// (AvatarGroup.Names): a []string or []any value renders its elements, each
// through cellValueString, joined with ", ". Scalars render as before.
func TestCellValueStringJoinsLists(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   any
		want string
	}{
		{"strings", []string{"a", "b"}, "a, b"},
		{"any", []any{"a", 2}, "a, 2"},
		{"any-nested-scalars", []any{"Ada Byron", true, nil, 2.5}, "Ada Byron, true, , 2.5"},
		{"empty-strings", []string{}, ""},
		{"empty-any", []any{}, ""},
		{"nil", nil, ""},
		{"string", "a, b", "a, b"},
		{"bool", false, "false"},
		{"int", 42, "42"},
		{"float", 2.5, "2.5"},
		{"int-slice-unchanged", []int{1, 2}, "[1 2]"},
	} {
		if got := cellValueString(tc.in); got != tc.want {
			t.Errorf("%s: cellValueString(%#v) = %q, want %q", tc.name, tc.in, got, tc.want)
		}
	}
}
