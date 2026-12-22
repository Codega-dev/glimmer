package glimmer_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// TestDocsNameRealIdentifiers enforces the documentation identifier rule:
// every inline-code span under docs/kb of the form pkg.Name, where pkg is a
// glimmer package name, must name an exported identifier of that package; and
// every repository-relative path in inline code ending in .go or .md must
// exist. Bare identifiers with no package qualifier are not checked, and
// fenced code blocks are skipped. There is no docs/kb backlog: the pages are
// kept true, not grandfathered.
func TestDocsNameRealIdentifiers(t *testing.T) {
	repoRoot, err := filepath.Abs(".")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	idents, err := glimmerPackageIdents(repoRoot)
	if err != nil {
		t.Fatalf("collect glimmer package identifiers: %v", err)
	}
	files, err := kbMarkdownFiles(repoRoot)
	if err != nil {
		t.Fatalf("walk docs/kb: %v", err)
	}
	exists := func(rel string) bool {
		info, err := os.Stat(filepath.Join(repoRoot, filepath.FromSlash(rel)))
		return err == nil && !info.IsDir()
	}
	for _, rel := range files {
		data, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("reading %s: %v", rel, err)
		}
		for _, problem := range checkDocsIdentifiers(rel, string(data), idents, exists) {
			t.Error(problem)
		}
	}
}

// TestDocsNameRealIdentifiersDetectsBroken is the self-test for the rule: it
// shows a missing exported identifier (pkg.Missing) and a missing
// repository-relative path are both reported, while a real identifier and an
// existing file are accepted.
func TestDocsNameRealIdentifiersDetectsBroken(t *testing.T) {
	idents := map[string]map[string]bool{
		"pkg": {"Real": true},
	}
	exists := func(rel string) bool { return rel == "docs/kb/present.md" }
	content := strings.Join([]string{
		"# Fixture",
		"",
		"`pkg.Real` and `pkg.Missing`.",
		"`docs/kb/present.md` and `docs/kb/missing.go`.",
		"",
		"```go",
		"`pkg.Missing` and `docs/kb/ignored.md`",
		"```",
		"",
		"Bare `Missing` is not checked.",
	}, "\n")

	problems := checkDocsIdentifiers("docs/kb/fixture.md", content, idents, exists)
	var foundMissingIdent, foundMissingFile bool
	for _, p := range problems {
		if strings.Contains(p, "pkg.Missing") {
			foundMissingIdent = true
		}
		if strings.Contains(p, "docs/kb/missing.go") {
			foundMissingFile = true
		}
		if strings.Contains(p, "pkg.Real") || strings.Contains(p, "docs/kb/present.md") {
			t.Errorf("valid reference reported: %s", p)
		}
		if strings.Contains(p, "ignored.md") {
			t.Errorf("fenced code was checked: %s", p)
		}
	}
	if !foundMissingIdent {
		t.Errorf("checker did not report pkg.Missing; problems: %v", problems)
	}
	if !foundMissingFile {
		t.Errorf("checker did not report docs/kb/missing.go; problems: %v", problems)
	}
	if len(problems) != 2 {
		t.Errorf("expected exactly 2 problems, got %d: %v", len(problems), problems)
	}
}

func kbMarkdownFiles(repoRoot string) ([]string, error) {
	var files []string
	root := filepath.Join(repoRoot, "docs", "kb")
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() != "kb" && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".md") {
			return nil
		}
		rel, err := filepath.Rel(repoRoot, path)
		if err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	return files, nil
}

// glimmerPackageIdents parses every non-test Go file in the repository and
// maps each package name to its exported package-level identifiers: types,
// functions, vars and constants. Package names that occur in more than one
// directory share one identifier set.
func glimmerPackageIdents(repoRoot string) (map[string]map[string]bool, error) {
	fset := token.NewFileSet()
	idents := map[string]map[string]bool{}
	err := filepath.WalkDir(repoRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if path != repoRoot && (strings.HasPrefix(name, ".") || name == "testdata" || name == "vendor" || name == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		if f.Name == nil || f.Name.Name == "" || strings.HasSuffix(f.Name.Name, "_test") {
			return nil
		}
		set := idents[f.Name.Name]
		if set == nil {
			set = map[string]bool{}
			idents[f.Name.Name] = set
		}
		for _, decl := range f.Decls {
			switch decl := decl.(type) {
			case *ast.FuncDecl:
				if decl.Recv == nil && decl.Name.IsExported() {
					set[decl.Name.Name] = true
				}
			case *ast.GenDecl:
				for _, spec := range decl.Specs {
					switch spec := spec.(type) {
					case *ast.TypeSpec:
						if spec.Name.IsExported() {
							set[spec.Name.Name] = true
						}
					case *ast.ValueSpec:
						for _, name := range spec.Names {
							if name.IsExported() {
								set[name.Name] = true
							}
						}
					}
				}
			}
		}
		return nil
	})
	return idents, err
}

var qualifiedInlineIdentRe = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)\.([A-Za-z_][A-Za-z0-9_]*)$`)

func checkDocsIdentifiers(file, content string, idents map[string]map[string]bool, fileExists func(string) bool) []string {
	var problems []string
	for _, span := range extractInlineCodeSpans(content) {
		text := span.text
		if m := qualifiedInlineIdentRe.FindStringSubmatch(text); m != nil && !looksLikeFileName(text) {
			pkg, name := m[1], m[2]
			if set, ok := idents[pkg]; ok {
				if !ast.IsExported(name) || !set[name] {
					problems = append(problems, file+":"+itoa(span.line)+": `"+text+"` names "+pkg+"."+name+", but package "+pkg+" has no exported identifier "+name)
				}
			}
		}
		if isRepoRelativeDocPath(text) && !fileExists(text) {
			problems = append(problems, file+":"+itoa(span.line)+": inline code path `"+text+"` does not exist")
		}
	}
	return problems
}

// looksLikeFileName reports whether an inline-code span is a filename such as
// layout.md or theme.go, which matches pkg.Name syntactically when the first
// segment happens to be a package name but is not a package identifier.
func looksLikeFileName(s string) bool {
	i := strings.LastIndexByte(s, '.')
	if i <= 0 || i == len(s)-1 {
		return false
	}
	switch s[i+1:] {
	case "go", "md", "ts", "tsx", "js", "mjs", "json", "xml", "yaml", "yml",
		"jison", "langium", "tsv", "csv", "png", "svg", "html", "css", "wasm", "txt":
		return true
	}
	return false
}

func isRepoRelativeDocPath(s string) bool {
	if !strings.HasSuffix(s, ".go") && !strings.HasSuffix(s, ".md") {
		return false
	}
	if !strings.Contains(s, "/") || strings.HasPrefix(s, "/") {
		return false
	}
	for _, seg := range strings.Split(s, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return false
		}
		for _, r := range seg {
			if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-' || r == '.') {
				return false
			}
		}
	}
	return true
}

type inlineCodeSpan struct {
	line int
	text string
}

func extractInlineCodeSpans(content string) []inlineCodeSpan {
	var spans []inlineCodeSpan
	fenceChar := byte(0)
	fenceLen := 0
	for i, line := range strings.Split(content, "\n") {
		lineNo := i + 1
		trimmedLeft := strings.TrimLeft(line, " ")
		if fenceChar == 0 {
			if len(line)-len(trimmedLeft) <= 3 && (strings.HasPrefix(trimmedLeft, "```") || strings.HasPrefix(trimmedLeft, "~~~")) {
				fenceChar = trimmedLeft[0]
				fenceLen = 0
				for fenceLen < len(trimmedLeft) && trimmedLeft[fenceLen] == fenceChar {
					fenceLen++
				}
				continue
			}
		} else {
			if len(line)-len(trimmedLeft) <= 3 && len(trimmedLeft) >= fenceLen && strings.Trim(trimmedLeft, string(fenceChar)) == "" {
				fenceChar = 0
			}
			continue
		}
		for _, text := range inlineCodeSpansInLine(line) {
			spans = append(spans, inlineCodeSpan{line: lineNo, text: text})
		}
	}
	return spans
}

func inlineCodeSpansInLine(line string) []string {
	var out []string
	for i := 0; i < len(line); {
		if line[i] != '`' {
			i++
			continue
		}
		j := i
		for j < len(line) && line[j] == '`' {
			j++
		}
		ticks := j - i
		k := j
		found, closeEnd := -1, -1
		for k < len(line) {
			if line[k] != '`' {
				k++
				continue
			}
			m := k
			for m < len(line) && line[m] == '`' {
				m++
			}
			if m-k == ticks {
				found, closeEnd = k, m
				break
			}
			k = m
		}
		if found < 0 {
			i = j
			continue
		}
		out = append(out, strings.TrimSpace(line[j:found]))
		i = closeEnd
	}
	return out
}
