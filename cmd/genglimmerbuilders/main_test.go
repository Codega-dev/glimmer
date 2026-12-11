package main

import (
	"bytes"
	"errors"
	"fmt"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"

	"go/ast"

	"golang.org/x/tools/go/packages"
)

func moduleRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// generated is one cached generate result, computed at most once per test
// binary and read-only afterwards.
type generated struct {
	once   sync.Once
	out    map[string][]byte
	stderr string
	err    error
}

func (g *generated) get(t *testing.T, root string, dirs []string) (map[string][]byte, string) {
	t.Helper()
	g.once.Do(func() {
		var stderr bytes.Buffer
		g.out, g.err = generate(root, dirs, &stderr)
		g.stderr = stderr.String()
	})
	if g.err != nil {
		t.Fatal(g.err)
	}
	return g.out, g.stderr
}

var allGen, fixtureGen generated

func fixtureDir(root string) string {
	return filepath.Join(root, "cmd", "genglimmerbuilders", "testdata", "fixture")
}

// allTables is generate over every glimmer directory under the module root.
func allTables(t *testing.T) (map[string][]byte, string) {
	t.Helper()
	return allGen.get(t, moduleRoot(t), nil)
}

// fixtureTables is generate over the fixture directory alone.
func fixtureTables(t *testing.T) (map[string][]byte, string) {
	t.Helper()
	root := moduleRoot(t)
	return fixtureGen.get(t, root, []string{fixtureDir(root)})
}

func TestFixture(t *testing.T) {
	t.Parallel()
	root := moduleRoot(t)
	dir := fixtureDir(root)
	out, stderr := fixtureTables(t)
	genPath := filepath.Join(dir, generatedFile)
	body := out[genPath]
	if body == nil {
		t.Fatal("no file generated for fixture")
	}
	src := string(body)

	for _, want := range []string{
		`func(recvID string) core.Widget { return newBox("a", 8, defaultTag) }`,
		`func(recvID string) core.Widget { return NewOpenBox("b") }`,
		`"newBox(\"a\", 8, defaultTag)":`,
		`"NewOpenBox(\"b\")":`,
		`"newBox(\"e\", int(core.AlignStart), \"x\")"`,
		"func GlimmerFileBuilders() map[string]func(recvID string) core.Widget",
		"DO NOT EDIT",
		// A receiver-id call becomes a parameterised builder: the key keeps
		// the receiver spelling, the body substitutes the recvID parameter.
		`func(recvID string) core.Widget { return newBox(recvID+".a", 8, defaultTag) }`,
		`"newBox(recHost.ID()+\".a\", 8, defaultTag)":`,
		`func(recvID string) core.Widget { return newBox("lit", 8, defaultTag) }`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated source missing %q:\n%s", want, src)
		}
	}
	for _, bad := range []string{"NewListed", `newBox(\"d\"`, "NewVerticalLayout", "recHost.Title"} {
		if strings.Contains(src, bad) {
			t.Errorf("generated source must not contain %q:\n%s", bad, src)
		}
	}
	// Skips are listed on stderr: the local-argument call, the receiver-field
	// call and the non-widget helper.
	for _, want := range []string{`newBox: argument uses local "a"`, `newBox: argument uses local "recHost"`, "spacing: result is not a core.Widget"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr missing %q:\n%s", want, stderr)
		}
	}

	// The output compiles: type-check the fixture with the generated file overlaid.
	if err := compiles(t, dir); err != nil {
		t.Fatalf("generated file does not compile: %v\n%s", err, src)
	}
}

// TestNoCallsNoFile: a package whose glimmer files hold no opaque calls gets
// no generated file (files holds only catalogued calls today).
func TestNoCallsNoFile(t *testing.T) {
	t.Parallel()
	root := moduleRoot(t)
	dirs, err := findDirs(root)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, d := range dirs {
		if d == filepath.Join(root, "files") {
			found = true
		}
	}
	if !found {
		t.Fatalf("files is not among the scanned directories %v", dirs)
	}
	out, _ := allTables(t)
	if b, ok := out[filepath.Join(root, "files", generatedFile)]; ok && b != nil {
		t.Fatalf("expected no file for files/, got:\n%s", b)
	}
}

// TestCallKeyAgreement: the generator's keys equal the keys goread computes —
// parse with parser.SkipObjectResolution (as goread does) and render the
// call with go/format.Node. Covers both literal calls and receiver-id calls:
// the key keeps the receiver spelling (`recHost.ID()`), only the body substitutes
// the recvID parameter.
func TestCallKeyAgreement(t *testing.T) {
	t.Parallel()
	root := moduleRoot(t)
	dir := fixtureDir(root)
	out, _ := fixtureTables(t)
	src := string(out[filepath.Join(dir, generatedFile)])

	checked := 0
	for _, name := range []string{"host.glimmer.go", "rec.glimmer.go"} {
		file := filepath.Join(dir, name)
		text, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, file, text, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			as, ok := n.(*ast.AssignStmt)
			if !ok || len(as.Rhs) != 1 {
				return true
			}
			call, ok := as.Rhs[0].(*ast.CallExpr)
			if !ok {
				return true
			}
			id, ok := call.Fun.(*ast.Ident)
			if !ok || (id.Name != "newBox" && id.Name != "NewOpenBox") {
				return true
			}
			var buf bytes.Buffer
			if err := format.Node(&buf, fset, call); err != nil {
				t.Fatal(err)
			}
			key := buf.String()
			if strings.Contains(key, `"d"`) { // skipped: local argument
				return true
			}
			if strings.Contains(key, "recHost.Title") { // skipped: receiver field
				return true
			}
			if !strings.Contains(src, "\""+strings.ReplaceAll(key, `"`, `\"`)+"\":") {
				t.Errorf("generator has no key %q", key)
			}
			checked++
			return true
		})
	}
	if checked != 5 {
		t.Fatalf("checked %d keys, want 5", checked)
	}
}

// TestCommittedTablesCurrent fails when a committed
// glimmerfile_builders_generated.go (or its absence) is out of date.
func TestCommittedTablesCurrent(t *testing.T) {
	t.Parallel()
	out, _ := allTables(t)
	for path, want := range out {
		got, rerr := os.ReadFile(path)
		switch {
		case want == nil:
			t.Errorf("%s is committed but no longer generated: run go generate ./...", path)
		case rerr != nil:
			t.Errorf("%s is missing: run go generate ./...", path)
		case !bytes.Equal(got, want):
			t.Errorf("%s is out of date: run go generate ./...", path)
		}
	}
}

// TestGenerateLoadsOnce: every requested directory is type-checked by a
// single packages.Load, so the shared dependency closure is checked once.
func TestGenerateLoadsOnce(t *testing.T) {
	t.Parallel()
	root := moduleRoot(t)
	fixture := fixtureDir(root)
	files := filepath.Join(root, "files")
	var calls int
	var patterns []string
	counting := func(cfg *packages.Config, pats ...string) ([]*packages.Package, error) {
		calls++
		patterns = append(patterns, pats...)
		return packages.Load(cfg, pats...)
	}
	out, err := generateWith(root, []string{fixture, files}, &bytes.Buffer{}, counting)
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("loader called %d times, want 1", calls)
	}
	sort.Strings(patterns)
	want := []string{files, fixture}
	sort.Strings(want)
	if strings.Join(patterns, "\n") != strings.Join(want, "\n") {
		t.Fatalf("loader patterns = %v, want %v", patterns, want)
	}
	if out[filepath.Join(fixture, generatedFile)] == nil {
		t.Fatal("no file generated for fixture")
	}
}

// TestStaleTableDoesNotBlockRegeneration: an existing generated file is
// overlaid with the declaring stub (package clause first) in the single
// load's config, so a stale table can never stop its own regeneration.
func TestStaleTableDoesNotBlockRegeneration(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	gen := filepath.Join(dir, generatedFile)
	for name, body := range map[string]string{
		"x.glimmer.go": "package stale\n",
		generatedFile:  "package stale\n\nthis does not compile\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	errStop := errors.New("stop after recording")
	var got *packages.Config
	recording := func(cfg *packages.Config, pats ...string) ([]*packages.Package, error) {
		got = cfg
		return nil, errStop
	}
	if _, err := generateWith(dir, []string{dir}, &bytes.Buffer{}, recording); !errors.Is(err, errStop) {
		t.Fatalf("err = %v, want the recording loader's error", err)
	}
	if got == nil {
		t.Fatal("loader was not called")
	}
	want := "package stale\n\nimport \"" + corePath + "\"\n\n" +
		"func GlimmerFileBuilders() map[string]func(recvID string) core.Widget { return nil }\n"
	if stub := string(got.Overlay[gen]); stub != want {
		t.Fatalf("overlay for %s = %q, want %q", gen, stub, want)
	}
}

func callerDir(root, name string) string {
	return filepath.Join(root, "cmd", "genglimmerbuilders", "testdata", name)
}

// callerCheck is the caller fixtures' generate, computed at most once per
// test binary: one generate over both directories.
type callerCheck struct {
	once sync.Once
	out  map[string][]byte
	err  error
}

var callers callerCheck

func (c *callerCheck) generated(t *testing.T) map[string][]byte {
	t.Helper()
	c.once.Do(func() {
		root := moduleRoot(t)
		c.out, c.err = generate(root, []string{callerDir(root, "caller"), callerDir(root, "calleronly")}, &bytes.Buffer{})
	})
	if c.err != nil {
		t.Fatalf("regression: undefined: GlimmerFileBuilders stops generation for a package that calls it: %v", c.err)
	}
	return c.out
}

// compiled is the one load that type-checks the fixture and both caller
// directories with their generated files overlaid, computed at most once per
// test binary; errs holds each directory's own result.
var compiled struct {
	once sync.Once
	errs map[string]error // by directory
	err  error
}

// compiles reports whether dir type-checks with its generated file overlaid.
// The fixture and caller directories share one load, so the dependency
// closure is checked once; each directory's errors are still its own.
func compiles(t *testing.T, dir string) error {
	t.Helper()
	root := moduleRoot(t)
	fixture, _ := fixtureTables(t)
	caller := callers.generated(t)
	compiled.once.Do(func() {
		dirs := []string{fixtureDir(root), callerDir(root, "caller"), callerDir(root, "calleronly")}
		cfg := &packages.Config{
			Mode:    packages.NeedName | packages.NeedFiles | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo | packages.NeedImports | packages.NeedDeps,
			Dir:     root,
			Overlay: map[string][]byte{},
		}
		for _, d := range dirs {
			gen := filepath.Join(d, generatedFile)
			if body := fixture[gen]; body != nil {
				cfg.Overlay[gen] = body
			} else {
				cfg.Overlay[gen] = caller[gen]
			}
		}
		pkgs, err := packages.Load(cfg, dirs...)
		if err != nil {
			compiled.err = err
			return
		}
		compiled.errs = map[string]error{}
		for _, d := range dirs {
			compiled.errs[d] = fmt.Errorf("%s: no package loaded", d)
		}
		for _, p := range pkgs {
			if len(p.GoFiles) == 0 {
				continue
			}
			d := filepath.Dir(p.GoFiles[0])
			if len(p.Errors) > 0 {
				compiled.errs[d] = p.Errors[0]
			} else {
				compiled.errs[d] = nil
			}
		}
	})
	if compiled.err != nil {
		return compiled.err
	}
	return compiled.errs[dir]
}

// typeChecks asserts that dir type-checks with its generated body overlaid.
func typeChecks(t *testing.T, dir string, body []byte) {
	t.Helper()
	if err := compiles(t, dir); err != nil {
		t.Fatalf("generated file does not compile with its caller: %v\n%s", err, body)
	}
}

// TestCallerOfBuildersWithoutGeneratedFile: a package whose other file calls
// GlimmerFileBuilders before the table exists still regenerates.
func TestCallerOfBuildersWithoutGeneratedFile(t *testing.T) {
	t.Parallel()
	root := moduleRoot(t)
	dir := callerDir(root, "caller")
	genPath := filepath.Join(dir, generatedFile)
	if _, err := os.Stat(genPath); err == nil {
		t.Fatalf("%s must not exist on disk", genPath)
	}
	out := callers.generated(t)
	body := out[genPath]
	if body == nil {
		t.Fatal("no file generated for caller fixture")
	}
	src := string(body)
	for _, want := range []string{`"newBox(\"a\")":`, "func GlimmerFileBuilders() map[string]func(recvID string) core.Widget"} {
		if !strings.Contains(src, want) {
			t.Errorf("generated source missing %q:\n%s", want, src)
		}
	}
	typeChecks(t, dir, body)
}

// TestCallerWithNoCallsGetsEmptyTable: a caller with nothing to collect still
// gets a table, so the caller's build does not break.
func TestCallerWithNoCallsGetsEmptyTable(t *testing.T) {
	t.Parallel()
	root := moduleRoot(t)
	dir := callerDir(root, "calleronly")
	genPath := filepath.Join(dir, generatedFile)
	out := callers.generated(t)
	body := out[genPath]
	if body == nil {
		t.Fatal("no empty table generated for a package that calls GlimmerFileBuilders")
	}
	src := string(body)
	if !strings.Contains(src, "func GlimmerFileBuilders() map[string]func(recvID string) core.Widget") {
		t.Errorf("missing signature:\n%s", src)
	}
	if !strings.Contains(src, "core.Widget{}") {
		t.Errorf("table must be an empty map literal:\n%s", src)
	}
	if strings.Contains(src, "\": ") || strings.Contains(src, "return recv") {
		t.Errorf("table must have no entries:\n%s", src)
	}
	typeChecks(t, dir, body)
}
