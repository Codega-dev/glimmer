package render

import (
	"encoding/json"
	"testing"
)

func TestInnerRadius(t *testing.T) {
	cases := []struct {
		outer, inset, want int
	}{
		{20, 4, 16},  // typical concentric inset
		{3, 10, 0},   // inset deeper than the radius floors at 0
		{0, 0, 0},    // degenerate
		{16, 16, 0},  // inset exactly equals outer
		{28, 12, 16}, // card radius minus padding
	}
	for _, c := range cases {
		if got := InnerRadius(c.outer, c.inset); got != c.want {
			t.Errorf("InnerRadius(%d, %d) = %d, want %d", c.outer, c.inset, got, c.want)
		}
	}
}

func TestShapeRoleZeroValueIsInherit(t *testing.T) {
	var r ShapeRole
	if r != ShapeInherit {
		t.Fatalf("zero ShapeRole = %d, want ShapeInherit (%d)", r, ShapeInherit)
	}
}

func TestShapeRoleJSONByName(t *testing.T) {
	for _, role := range []ShapeRole{ShapeInherit, Sharp, Soft, Pill} {
		b, err := json.Marshal(role)
		if err != nil {
			t.Fatalf("marshal %v: %v", role, err)
		}
		// Encodes by name, not integer.
		if string(b) != `"`+role.String()+`"` {
			t.Errorf("marshal %v = %s, want %q", role, b, role.String())
		}
		var got ShapeRole
		if err := json.Unmarshal(b, &got); err != nil {
			t.Fatalf("unmarshal %s: %v", b, err)
		}
		if got != role {
			t.Errorf("round-trip %v -> %s -> %v", role, b, got)
		}
	}
	// Tolerates a bare integer (legacy / hand-written).
	var got ShapeRole
	if err := json.Unmarshal([]byte("2"), &got); err != nil || got != Soft {
		t.Errorf("unmarshal int 2 = %v (err %v), want Soft", got, err)
	}
}
