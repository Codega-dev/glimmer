package conformance

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// SourceFile is one Go file, parsed once, handed to the rules.
type SourceFile struct {
	// Abs is the file's absolute path.
	Abs string
	// Key is the file's path relative to its root's RepoRoot, in slash form.
	Key string
	// Repo is the root's Repo label.
	Repo string
	// Tier is the root's Tier.
	Tier Tier
	// Src is the file's source bytes.
	Src []byte
	// Fset is the file set the AST was parsed with.
	Fset *token.FileSet
	// AST is the parsed file.
	AST *ast.File
}

// Line returns the 1-based line the position is on.
func (f SourceFile) Line(pos token.Pos) int {
	return f.Fset.Position(pos).Line
}

// WalkFiles walks every root in cfg and hands each Go file it reaches to fn,
// concatenating fn's findings. It skips testdata directories, _test.go files,
// files that are not .go, and review mutants (*_mut.go, *_mut_<op>.go). A
// walk, read or parse error becomes one Blocking finding with rule RuleScan.
func WalkFiles(cfg Config, fn func(Config, SourceFile) []Finding) []Finding {
	var findings []Finding
	for _, root := range cfg.Roots {
		err := filepath.Walk(root.Dir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				findings = append(findings, scanError(path, err))
				return nil
			}
			if info.IsDir() {
				if info.Name() == "testdata" {
					return filepath.SkipDir
				}
				return nil
			}
			name := info.Name()
			if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				return nil
			}
			if isMutantFile(name) {
				return nil
			}
			src, err := os.ReadFile(path)
			if err != nil {
				findings = append(findings, scanError(path, err))
				return nil
			}
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, path, src, parser.ParseComments)
			if err != nil {
				findings = append(findings, scanError(path, err))
				return nil
			}
			sf := SourceFile{
				Abs:  path,
				Key:  fileKey(root.RepoRoot, path),
				Repo: root.Repo,
				Tier: root.Tier,
				Src:  src,
				Fset: fset,
				AST:  file,
			}
			findings = append(findings, fn(cfg, sf)...)
			return nil
		})
		if err != nil {
			findings = append(findings, scanError(root.Dir, err))
		}
	}
	return findings
}

// LineCheck runs match over every line of every file WalkFiles reaches and
// stamps each hit with rule and sev. A file whose Key is exempt for rule is
// skipped wholesale, and a hit on a line where IgnoredOnLine is true is not
// reported.
func LineCheck(cfg Config, rule string, sev Severity, match func(line string) (msg string, hit bool)) []Finding {
	return WalkFiles(cfg, func(cfg Config, f SourceFile) []Finding {
		if cfg.Exempt(rule, f.Key) {
			return nil
		}
		var findings []Finding
		for i, line := range strings.Split(string(f.Src), "\n") {
			msg, hit := match(line)
			if !hit {
				continue
			}
			if IgnoredOnLine(f, i+1, rule) {
				continue
			}
			findings = append(findings, Finding{
				File:     f.Key,
				Line:     i + 1,
				Rule:     rule,
				Severity: sev,
				Message:  msg,
			})
		}
		return findings
	})
}

// ImportsPkg reports the local name f gives importPath, and whether f
// imports it at all. Without an import alias the local name is the last
// element of the path.
func ImportsPkg(f SourceFile, importPath string) (local string, ok bool) {
	if f.AST == nil {
		return "", false
	}
	for _, imp := range f.AST.Imports {
		parsed, err := strconv.Unquote(imp.Path.Value)
		if err != nil || parsed != importPath {
			continue
		}
		if imp.Name != nil {
			return imp.Name.Name, true
		}
		if i := strings.LastIndex(parsed, "/"); i >= 0 {
			return parsed[i+1:], true
		}
		return parsed, true
	}
	return "", false
}

// IgnoreDirective is the comment text that suppresses a finding.
const IgnoreDirective = "conformance:ignore"

// IgnoredOnLine reports whether a conformance:ignore directive suppresses
// rule for the finding on line. The directive counts when it is a trailing
// comment on that line, or a comment ending on the line immediately above.
// It matches when it names rule or all, with names separated by commas,
// spaces, tabs or colons.
func IgnoredOnLine(f SourceFile, line int, rule string) bool {
	if f.AST == nil {
		return false
	}
	for _, cg := range f.AST.Comments {
		for _, c := range cg.List {
			if !strings.Contains(c.Text, IgnoreDirective) {
				continue
			}
			end := f.Line(c.End())
			if end != line && end != line-1 {
				continue
			}
			for _, name := range directiveNames(c.Text) {
				if name == rule || name == "all" {
					return true
				}
			}
		}
	}
	return false
}

// directiveNames returns the name tokens of an ignore directive's comment.
func directiveNames(text string) []string {
	rest := text[strings.Index(text, IgnoreDirective)+len(IgnoreDirective):]
	return strings.FieldsFunc(rest, func(r rune) bool {
		switch r {
		case ',', ' ', '\t', ':':
			return true
		}
		return false
	})
}

// frameworkModule is the module path whose directories are framework code.
const frameworkModule = "github.com/ricochet2200/glimmer"

// TierForDir reports the tier of dir: Framework when the nearest go.mod's
// module path is the framework's own, Consumer in every other case — another
// module, no go.mod, or a go.mod that is unreadable or has no module
// directive.
func TierForDir(dir string) Tier {
	cur, err := filepath.Abs(dir)
	if err != nil {
		return Consumer
	}
	for {
		data, err := os.ReadFile(filepath.Join(cur, "go.mod"))
		if err == nil {
			mod, ok := modulePath(data)
			if ok && mod == frameworkModule {
				return Framework
			}
			return Consumer
		}
		if !os.IsNotExist(err) {
			return Consumer
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return Consumer
		}
		cur = parent
	}
}

// modulePath returns the module path a go.mod declares, if any.
func modulePath(data []byte) (string, bool) {
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[0] != "module" {
			continue
		}
		mod := strings.Trim(fields[1], `"'`)
		if mod == "" {
			return "", false
		}
		return mod, true
	}
	return "", false
}

// scanError turns a walk, read or parse error into one Blocking finding.
func scanError(path string, err error) Finding {
	return Finding{
		File:     path,
		Line:     0,
		Rule:     RuleScan,
		Severity: Blocking,
		Message:  err.Error(),
	}
}

// isMutantFile reports whether name is a review mutant: *_mut.go or
// *_mut_<op>.go.
func isMutantFile(name string) bool {
	stem := strings.TrimSuffix(name, ".go")
	return strings.HasSuffix(stem, "_mut") || strings.Contains(stem, "_mut_")
}

// fileKey returns path relative to repoRoot, in slash form.
func fileKey(repoRoot, path string) string {
	if repoRoot != "" {
		if rel, err := filepath.Rel(repoRoot, path); err == nil {
			return filepath.ToSlash(rel)
		}
	}
	return filepath.ToSlash(path)
}
