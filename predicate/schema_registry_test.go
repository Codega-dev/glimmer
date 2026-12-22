package predicate

import "testing"

func init() {
	RegisterSchema("test-reg", func() Schema {
		return SliceSchema([]Field{{Ref: "a", Label: "A", Kind: KindText}})
	})
}

// TestSchemaRegistry pins the name → schema table: a registered name looks
// up as a fresh Schema per call (two lookups never share their slices), an
// empty or unknown name reports false, and a duplicate registration panics.
func TestSchemaRegistry(t *testing.T) {
	s, ok := LookupSchema("test-reg")
	if !ok {
		t.Fatal(`LookupSchema("test-reg") = false, want true`)
	}
	fs := s.Fields()
	if len(fs) != 1 || fs[0].Ref != "a" || fs[0].Label != "A" {
		t.Fatalf("fields = %+v, want the one registered field", fs)
	}
	s1, ok1 := LookupSchema("test-reg")
	s2, ok2 := LookupSchema("test-reg")
	if !ok1 || !ok2 {
		t.Fatal("repeated lookups must report true")
	}
	a := s1.(SliceSchema)
	b := s2.(SliceSchema)
	a[0].Label = "mutated"
	if b[0].Label != "A" {
		t.Errorf("mutating one lookup changed the other: %q", b[0].Label)
	}
	if _, ok := LookupSchema(""); ok {
		t.Error(`LookupSchema("") = true, want false`)
	}
	if _, ok := LookupSchema("no-such-schema"); ok {
		t.Error("LookupSchema of an unknown name = true, want false")
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Error("registering test-reg again must panic")
			}
		}()
		RegisterSchema("test-reg", func() Schema { return SliceSchema(nil) })
	}()
}
