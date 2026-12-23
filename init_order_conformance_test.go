package glimmer_test

import (
	"path"
	"sort"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/internal/gatecheck"
)

// TestInitOrderIndependentOfFileNames enforces the contributing rule that
// package init order must not depend on file-name order: an init may not
// register a variant for a base whose registration is in another file's init
// of the same package. It runs the source check over every package of the
// module (skipping test files and testdata fixtures). A variant registered
// from a package that imports the base's package is correct and is not a
// finding. Pre-existing debt sits in initOrderBacklog, shrink-only: an
// unlisted finding and a stale entry both fail.
func TestInitOrderIndependentOfFileNames(t *testing.T) {
	files := trackedGoFiles(t)
	if len(files) == 0 {
		t.Fatal("loaded no Go files from the repository tree")
	}
	found := initOrderFindings(files)
	dirs := make([]string, 0, len(found))
	for dir := range found {
		dirs = append(dirs, dir)
	}
	sort.Strings(dirs)
	for _, dir := range dirs {
		if _, ok := initOrderBacklog[dir]; !ok {
			t.Errorf("%s: %s; register base and variants from the same init, or add to initOrderBacklog with a reason", dir, found[dir])
		}
	}
	entries := make([]string, 0, len(initOrderBacklog))
	for dir := range initOrderBacklog {
		entries = append(entries, dir)
	}
	sort.Strings(entries)
	for _, dir := range entries {
		if _, ok := found[dir]; !ok {
			t.Errorf("stale initOrderBacklog entry %q (%s): remove it", dir, initOrderBacklog[dir])
		}
	}
}

// initOrderBacklog grandfathers the init-order debt present when the gate
// landed. It only shrinks: move the variants into the file whose init
// registers the base and delete the entry. A stale entry fails the gate.
var initOrderBacklog = map[string]string{
	"uml": "pre-existing: variants.go registers Diagram's variants from its own init relying on catalog_register.go running first (file-name order); move them into catalog_register.go's init",
}

// initOrderFindings runs the init-order source check once per non-test
// package in files (grouped by directory and package clause) and returns one
// finding reason per directory with a violation.
func initOrderFindings(files []trackedGoFile) map[string]string {
	type groupKey struct {
		dir string
		pkg string
	}
	groups := map[groupKey]map[string]string{}
	for _, tf := range files {
		if tf.IsTest || strings.Contains(tf.Path, "testdata/") {
			continue
		}
		pkg := ""
		if tf.AST.Name != nil {
			pkg = tf.AST.Name.Name
		}
		key := groupKey{dir: path.Dir(tf.Path), pkg: pkg}
		if groups[key] == nil {
			groups[key] = map[string]string{}
		}
		groups[key][path.Base(tf.Path)] = string(tf.Src)
	}
	keys := make([]groupKey, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].dir != keys[j].dir {
			return keys[i].dir < keys[j].dir
		}
		return keys[i].pkg < keys[j].pkg
	})
	out := map[string]string{}
	for _, k := range keys {
		if err := gatecheck.CheckVariantRegistrations(groups[k]); err != nil {
			out[k.dir] = err.Error()
		}
	}
	return out
}

// TestInitOrderFixtures feeds the init-order scan in-memory sources: base and
// variants in one init pass; base and variant in different files of one
// package fail; a variant-only package that imports the base's package passes;
// enum variants and the root package grouping follow the same rule.
func TestInitOrderFixtures(t *testing.T) {
	base := `package p

import "github.com/ricochet2200/glimmer/catalog"

func init() {
	catalog.Register(catalog.Widget{Name: "Button"})
}
`
	variants := `package p

import "github.com/ricochet2200/glimmer/catalog"

func init() {
	catalog.RegisterBuiltinVariant(catalog.Variant{Name: "Outlined", Base: "Button"})
}
`
	together := `package p

import "github.com/ricochet2200/glimmer/catalog"

func init() {
	catalog.Register(catalog.Widget{Name: "Button"})
	catalog.RegisterBuiltinVariant(catalog.Variant{Name: "Outlined", Base: "Button"})
}
`
	if err := gatecheck.CheckVariantRegistrations(map[string]string{"a.go": together}); err != nil {
		t.Errorf("base and variants in one init passed through: %v", err)
	}
	err := gatecheck.CheckVariantRegistrations(map[string]string{"a.go": base, "b.go": variants})
	if err == nil || !strings.Contains(err.Error(), `variants of "Button" are registered in b.go`) {
		t.Errorf("split base/variant files = %v, want a finding naming b.go", err)
	}
	// A package that only registers variants for a base another package
	// registers is correct: import order decides, not file-name order.
	if err := gatecheck.CheckVariantRegistrations(map[string]string{"only.go": variants}); err != nil {
		t.Errorf("variant-only package importing the base package = %v, want nil", err)
	}
	enums := `package p

import "github.com/ricochet2200/glimmer/catalog"

func init() {
	catalog.RegisterEnumVariants("Button", "Outlined", "Filled")
}
`
	if err := gatecheck.CheckVariantRegistrations(map[string]string{"a.go": base, "b.go": enums}); err == nil {
		t.Error("enum variants in another file passed, want a finding")
	}

	// The root gate groups by directory and package, skips test files and
	// testdata fixtures, and reports the finding once per package.
	if found := initOrderFindings([]trackedGoFile{
		fixtureGoFile(t, "p/a.go", base),
		fixtureGoFile(t, "p/b.go", variants),
	}); len(found) != 1 || found["p"] == "" {
		t.Errorf("initOrderFindings split files = %v, want one p finding", found)
	}
	if found := initOrderFindings([]trackedGoFile{
		fixtureGoFile(t, "p/a.go", base),
		fixtureGoFile(t, "p/b_test.go", variants),
		fixtureGoFile(t, "testdata/fixture/c.go", variants),
	}); len(found) != 0 {
		t.Errorf("initOrderFindings skipped test/testdata files still reported %v", found)
	}
}
