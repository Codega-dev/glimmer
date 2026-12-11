package data

import "testing"

func collect(s *Strings) []string {
	var got []string
	s.Page("", 0, 0, func(p Page[string], _ error) { got = p.Items })
	return got
}

func eq(t *testing.T, name string, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s = %v, want %v", name, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%s = %v, want %v (index %d)", name, got, want, i)
		}
	}
}

func TestStrings_PageIsSynchronousAndWindowed(t *testing.T) {
	s := NewStrings("a", "b", "c", "d")
	ran := false
	s.Page("", 1, 2, func(p Page[string], _ error) {
		ran = true
		eq(t, "window", p.Items, []string{"b", "c"})
		if p.Total != 4 {
			t.Fatalf("Total = %d, want 4", p.Total)
		}
	})
	if !ran {
		t.Fatal("Page must invoke done synchronously")
	}
}

func TestStrings_MutatorsPublishAndReorder(t *testing.T) {
	s := NewStrings("a", "b")
	var kinds []ChangeKind
	s.Changes().Subscribe(func(c Change[string]) { kinds = append(kinds, c.Kind) })

	s.Append("c")
	s.Insert(0, "z")
	s.SetAt(1, "A")
	s.Move(0, 3) // z to the end
	s.Remove(0)

	// [a b] +c → [a b c]; ins0 z → [z a b c]; set1 A → [z A b c];
	// move0→3 → [A b c z]; rm0 → [b c z].
	eq(t, "items", collect(s), []string{"b", "c", "z"})
	want := []ChangeKind{ChangeInsert, ChangeInsert, ChangeUpdate, ChangeReload, ChangeRemove}
	if len(kinds) != len(want) {
		t.Fatalf("change kinds = %v, want %v", kinds, want)
	}
	for i := range want {
		if kinds[i] != want[i] {
			t.Fatalf("change[%d] = %v, want %v", i, kinds[i], want[i])
		}
	}
}

func TestStrings_AllIsACopy(t *testing.T) {
	s := NewStrings("a", "b")
	got := s.All()
	got[0] = "mutated"
	if s.At(0) != "a" {
		t.Fatal("All() must return a copy; backing slice was mutated")
	}
}

func TestStrings_SetAllReplaces(t *testing.T) {
	s := NewStrings("a", "b")
	s.SetAll([]string{"x", "y", "z"})
	eq(t, "items", collect(s), []string{"x", "y", "z"})
}
