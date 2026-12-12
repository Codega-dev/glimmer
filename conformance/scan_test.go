package conformance

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func writeSource(t *testing.T, dir, relPath, content string) string {
	t.Helper()
	path := filepath.Join(dir, filepath.FromSlash(relPath))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir for %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("writing %s: %v", path, err)
	}
	return path
}

func TestWalkFilesSkipsTestsTestdataAndMutants(t *testing.T) {
	dir := t.TempDir()
	writeSource(t, dir, "a.go", "package p\n")
	writeSource(t, dir, "pkg/a.go", "package p\n")
	writeSource(t, dir, "x_test.go", "package p\n")
	writeSource(t, dir, "testdata/c.go", "package p\n")
	writeSource(t, dir, "x_mut.go", "package p\n")
	writeSource(t, dir, "x_mut_swap.go", "package p\n")

	cfg := Config{Roots: []Root{{Dir: dir, RepoRoot: dir, Repo: "test", Tier: Framework}}}
	var keys []string
	findings := WalkFiles(cfg, func(_ Config, f SourceFile) []Finding {
		keys = append(keys, f.Key)
		return nil
	})
	if len(findings) != 0 {
		t.Errorf("WalkFiles returned %d findings, want 0: %+v", len(findings), findings)
	}
	sort.Strings(keys)
	want := []string{"a.go", "pkg/a.go"}
	if len(keys) != len(want) {
		t.Fatalf("WalkFiles handed %d files, want %d: %v", len(keys), len(want), keys)
	}
	for i := range want {
		if keys[i] != want[i] {
			t.Errorf("file %d: Key = %q, want %q", i, keys[i], want[i])
		}
	}
}

func TestWalkFilesReportsParseErrorAsScan(t *testing.T) {
	dir := t.TempDir()
	bad := writeSource(t, dir, "bad.go", "this is not go\n")
	writeSource(t, dir, "good.go", "package p\n")

	cfg := Config{Roots: []Root{{Dir: dir, RepoRoot: dir, Repo: "test", Tier: Framework}}}
	findings := WalkFiles(cfg, func(Config, SourceFile) []Finding { return nil })
	if len(findings) != 1 {
		t.Fatalf("got %d findings, want exactly 1: %+v", len(findings), findings)
	}
	f := findings[0]
	if f.Severity != Blocking {
		t.Errorf("Severity = %v, want Blocking", f.Severity)
	}
	if f.Rule != RuleScan {
		t.Errorf("Rule = %q, want %q", f.Rule, RuleScan)
	}
	if f.File != bad {
		t.Errorf("File = %q, want %q", f.File, bad)
	}
}

func TestIgnoredOnLine(t *testing.T) {
	const rule = "rule-a"
	cases := []struct {
		name string
		src  string
		line int
		want bool
	}{
		{
			name: "trailing directive on the finding's line",
			src:  "package p\n\nvar x = 1 // conformance:ignore rule-a\n",
			line: 3,
			want: true,
		},
		{
			name: "directive on the line above",
			src:  "package p\n\n// conformance:ignore rule-a\nvar x = 1\n",
			line: 4,
			want: true,
		},
		{
			name: "all",
			src:  "package p\n\nvar x = 1 // conformance:ignore all\n",
			line: 3,
			want: true,
		},
		{
			name: "comma-separated list including the rule",
			src:  "package p\n\nvar x = 1 // conformance:ignore rule-b, rule-a\n",
			line: 3,
			want: true,
		},
		{
			name: "directive naming only another rule",
			src:  "package p\n\nvar x = 1 // conformance:ignore rule-b\n",
			line: 3,
			want: false,
		},
		{
			name: "directive two lines above",
			src:  "package p\n\n// conformance:ignore rule-a\n\nvar x = 1\n",
			line: 5,
			want: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := parseFixtureSource(t, tc.src)
			if got := IgnoredOnLine(f, tc.line, rule); got != tc.want {
				t.Errorf("IgnoredOnLine(line %d, %q) = %v, want %v", tc.line, rule, got, tc.want)
			}
		})
	}
}

func parseFixtureSource(t *testing.T, src string) SourceFile {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "fixture.go", src, parser.ParseComments)
	if err != nil {
		t.Fatalf("parsing fixture source: %v", err)
	}
	return SourceFile{Key: "fixture.go", Src: []byte(src), Fset: fset, AST: file}
}

func TestStaleExemptions(t *testing.T) {
	dir := t.TempDir()
	writeSource(t, dir, "f.go", "package p\n")
	writeSource(t, dir, "g.go", "package p\n")
	writeSource(t, dir, "h.go", "package p\n")

	fixture := Rule{Name: "fixture", Severity: Blocking, Check: func(cfg Config) []Finding {
		var out []Finding
		if !cfg.Exempt("fixture", "f.go") {
			out = append(out, Finding{File: "f.go", Line: 1, Rule: "fixture", Severity: Blocking, Message: "f"})
		}
		if !cfg.Exempt("fixture", "g.go") {
			out = append(out, Finding{File: "g.go", Line: 1, Rule: "fixture", Severity: Blocking, Message: "g"})
		}
		return out
	}}
	cfg := Config{
		Roots:      []Root{{Dir: dir, RepoRoot: dir, Repo: "test", Tier: Framework}},
		Exemptions: map[string][]string{"fixture": {"g.go", "missing.go", "h.go"}},
	}
	stale := StaleExemptions(cfg, []Rule{fixture})
	want := []string{
		"fixture: h.go (no longer fires)",
		"fixture: missing.go (missing file)",
	}
	if len(stale) != len(want) {
		t.Fatalf("got %d stale entries, want %d: %v", len(stale), len(want), stale)
	}
	for i := range want {
		if stale[i] != want[i] {
			t.Errorf("stale entry %d: got %q, want %q", i, stale[i], want[i])
		}
	}
	for _, entry := range stale {
		key := entry[strings.Index(entry, ": ")+2:]
		if i := strings.Index(key, " ("); i >= 0 {
			key = key[:i]
		}
		if key == "g.go" {
			t.Errorf("stale list reports g.go, which still excuses a finding: %v", stale)
		}
	}
}

func TestTierForDir(t *testing.T) {
	base := t.TempDir()

	framework := filepath.Join(base, "framework")
	writeSource(t, framework, "go.mod", "module github.com/ricochet2200/glimmer\n")
	writeSource(t, framework, "core/widget.go", "package core\n")
	if got := TierForDir(framework); got != Framework {
		t.Errorf("TierForDir(framework) = %v, want Framework", got)
	}
	if got := TierForDir(filepath.Join(framework, "core")); got != Framework {
		t.Errorf("TierForDir(framework/core) = %v, want Framework", got)
	}

	other := filepath.Join(base, "other")
	writeSource(t, other, "go.mod", "module example.com/other\n")
	if got := TierForDir(other); got != Consumer {
		t.Errorf("TierForDir(other) = %v, want Consumer", got)
	}

	plain := filepath.Join(base, "plain")
	if err := os.MkdirAll(plain, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", plain, err)
	}
	if got := TierForDir(plain); got != Consumer {
		t.Errorf("TierForDir(plain) = %v, want Consumer", got)
	}

	unreadable := filepath.Join(base, "unreadable")
	if err := os.MkdirAll(filepath.Join(unreadable, "go.mod"), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", unreadable, err)
	}
	if got := TierForDir(unreadable); got != Consumer {
		t.Errorf("TierForDir(unreadable) = %v, want Consumer", got)
	}

	noDirective := filepath.Join(base, "nodirective")
	writeSource(t, noDirective, "go.mod", "go 1.24.0\n")
	if got := TierForDir(noDirective); got != Consumer {
		t.Errorf("TierForDir(nodirective) = %v, want Consumer", got)
	}
}
