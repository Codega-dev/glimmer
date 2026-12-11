package catalog

import "testing"

// TestDataShapeStringTableCoversAllShapes pins the DataShape <-> name table:
// every declared shape round-trips through String and ParseDataShape, so a
// new shape (e.g. DataShapeNotifications) cannot land without its
// serialized name.
func TestDataShapeStringTableCoversAllShapes(t *testing.T) {
	shapes := []DataShape{
		DataShapeNone,
		DataShapeRows,
		DataShapeBoard,
		DataShapeOptions,
		DataShapeValue,
		DataShapeSeries,
		DataShapeDiagram,
		DataShapeSchema,
		DataShapeNotifications,
	}
	seen := map[string]DataShape{}
	for _, s := range shapes {
		name := s.String()
		if name == "" {
			t.Errorf("DataShape(%d).String() is empty", int(s))
			continue
		}
		if prev, dup := seen[name]; dup {
			t.Errorf("DataShape name %q shared by %d and %d", name, int(prev), int(s))
			continue
		}
		seen[name] = s
		if got := ParseDataShape(name); got != s {
			t.Errorf("ParseDataShape(%q) = %d, want %d", name, int(got), int(s))
		}
	}
	if got := DataShapeNotifications.String(); got != "notifications" {
		t.Errorf("DataShapeNotifications.String() = %q, want %q", got, "notifications")
	}
	if got := ParseDataShape("notifications"); got != DataShapeNotifications {
		t.Errorf("ParseDataShape(%q) = %d, want DataShapeNotifications", "notifications", int(got))
	}
	// Unknown (and the retired "items") names stay unbound.
	if got := ParseDataShape("nope"); got != DataShapeNone {
		t.Errorf("ParseDataShape(%q) = %d, want DataShapeNone", "nope", int(got))
	}
}
