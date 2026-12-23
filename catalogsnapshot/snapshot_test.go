package catalogsnapshot_test

import (
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/ricochet2200/glimmer/catalogsnapshot"
)

// This is an external test package on purpose: the snapshot exists so headless
// consumers can enumerate widgets without importing the catalog and the widget
// packages (and with them Ebiten's cgo). A test that imported the catalog to
// compare against the live entries would defeat that, and the comparison is
// already cmd/catalogsnapshot-gen's drift test's job. What is checked here is
// the data's own shape: unique, sorted, named, and — when it names a source
// file — a file that exists.

const repoRoot = ".."

func TestEntriesHaveUniqueNames(t *testing.T) {
	seen := map[string]int{}
	for i, e := range catalogsnapshot.Entries {
		if e.Name == "" {
			t.Errorf("Entries[%d]: empty Name", i)
			continue
		}
		if first, dup := seen[e.Name]; dup {
			t.Errorf("Entries[%d]: %q repeats the name of Entries[%d]; every catalog widget has one canonical name", i, e.Name, first)
			continue
		}
		seen[e.Name] = i
	}
	if len(catalogsnapshot.Entries) == 0 {
		t.Fatal("Entries: the snapshot is empty")
	}
}

func TestEntriesAreSortedByName(t *testing.T) {
	// The generated file documents its order as Name-sorted, matching
	// catalog.All(). A consumer that binary-searches or diffs the list relies
	// on it.
	names := make([]string, 0, len(catalogsnapshot.Entries))
	for _, e := range catalogsnapshot.Entries {
		names = append(names, e.Name)
	}
	sorted := append([]string(nil), names...)
	sort.Strings(sorted)
	for i := range names {
		if names[i] != sorted[i] {
			t.Fatalf("Entries are not sorted by Name: position %d holds %q, want %q", i, names[i], sorted[i])
		}
	}
}

func TestEntriesAreNamed(t *testing.T) {
	for i, e := range catalogsnapshot.Entries {
		if e.Name == "" {
			t.Errorf("Entries[%d]: empty Name; a snapshot entry without a name cannot be looked up", i)
			continue
		}
		// A canonical identifier, not a sentence: no spaces.
		if containsSpace(e.Name) {
			t.Errorf("Entries[%d]: Name %q contains a space; a widget's canonical identifier does not", i, e.Name)
		}
	}
}

func TestEntriesSourceFileExistsWhenSet(t *testing.T) {
	// SourceFile is "" when no single file declares the widget (the type is
	// declared in several, or is a constructor-only shell). When it is set it
	// names a repo-relative path that must exist — a generated path that does
	// not resolve sends a consumer holding a source path nowhere.
	checked := 0
	for i, e := range catalogsnapshot.Entries {
		if e.SourceFile == "" {
			continue
		}
		checked++
		path := filepath.Join(repoRoot, filepath.FromSlash(e.SourceFile))
		if fi, err := os.Stat(path); err != nil {
			t.Errorf("Entries[%d] (%s): SourceFile %q does not resolve (%v)", i, e.Name, e.SourceFile, err)
			continue
		} else if fi.IsDir() {
			t.Errorf("Entries[%d] (%s): SourceFile %q names a directory, want a file", i, e.Name, e.SourceFile)
		}
		// The path is repo-relative and slash-separated, as documented.
		if filepath.Base(e.SourceFile) != filepath.Base(path) {
			t.Errorf("Entries[%d] (%s): SourceFile %q is not a plain relative path", i, e.Name, e.SourceFile)
		}
	}
	if checked == 0 {
		t.Errorf("no entry carries a SourceFile; the field would be untested")
	}
}

func TestEntriesCategoryIsOptional(t *testing.T) {
	// Category groups entries and is empty for uncategorized ones, so an
	// empty Category is legal and must not be read as a mistake.
	empty := 0
	for i, e := range catalogsnapshot.Entries {
		if e.Category == "" {
			empty++
			continue
		}
		if containsSpace(e.Category) {
			t.Errorf("Entries[%d] (%s): Category %q contains a space; categories match package directory names", i, e.Name, e.Category)
		}
	}
	// Every entry still carries a Summary: it is the one-line description
	// documentation generators print.
	for i, e := range catalogsnapshot.Entries {
		if e.Summary == "" {
			t.Errorf("Entries[%d] (%s): empty Summary", i, e.Name)
		}
	}
	if empty > len(catalogsnapshot.Entries) {
		t.Errorf("Category: %d of %d entries are uncategorized", empty, len(catalogsnapshot.Entries))
	}
}

func containsSpace(s string) bool {
	for _, r := range s {
		if r == ' ' || r == '\t' {
			return true
		}
	}
	return false
}
