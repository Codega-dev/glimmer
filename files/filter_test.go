package files

import "testing"

// TestFilterEntries: Filter hides files it rejects but always keeps
// directories (navigation), and nil Filter passes everything through.
func TestFilterEntries(t *testing.T) {
	in := []FileEntry{
		{Name: "src", IsDir: true},
		{Name: "notes.md"},
		{Name: "logo.png"},
		{Name: "build", IsDir: true}, // a dir named like it could be filtered
	}

	fe := &FileExplorer{}
	// nil filter → unchanged.
	if got := fe.filterEntries(in); len(got) != len(in) {
		t.Fatalf("nil filter dropped entries: got %d want %d", len(got), len(in))
	}

	// Hide .png files; dirs must survive regardless.
	fe.Filter = func(e FileEntry) bool { return e.Name != "logo.png" }
	got := fe.filterEntries(in)
	names := map[string]bool{}
	for _, e := range got {
		names[e.Name] = true
	}
	if names["logo.png"] {
		t.Error("logo.png should be filtered out")
	}
	if !names["notes.md"] {
		t.Error("notes.md should remain")
	}
	if !names["src"] || !names["build"] {
		t.Error("directories must always remain even if the filter would reject them")
	}
}

// TestFilterEntries_DirAlwaysKept: a Filter that rejects everything still
// keeps directories so the user can navigate into them.
func TestFilterEntries_DirAlwaysKept(t *testing.T) {
	fe := &FileExplorer{Filter: func(FileEntry) bool { return false }}
	in := []FileEntry{{Name: "a", IsDir: true}, {Name: "b.bin"}}
	got := fe.filterEntries(in)
	if len(got) != 1 || got[0].Name != "a" {
		t.Fatalf("expected only the directory kept, got %+v", got)
	}
}
