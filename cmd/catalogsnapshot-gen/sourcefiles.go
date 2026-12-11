package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"log"
	"path"
	"path/filepath"
	"strings"
)

// ambiguous marks a type name declared in more than one file. Such a name
// resolves to no single source file, and recording one of them would be worse
// than recording none: a consumer would confidently attribute a finding to the
// wrong widget.
// Recorded paths are repo-relative so a consumer can match them against a
// path it got from git, which is always repo-relative.
const ambiguous = "\x00ambiguous"

// sourceFiles indexes every type declared under root (the repository root)
// by name, mapping it to the repo-relative path of the file that declares it.
// Root's non-widget top-level directories (cmd, docs, web, hidden ones like
// .git) hold no widget packages and are not walked.
//
// Only type declarations count, and a name declared twice resolves to nothing.
// Test files are skipped: a fixture type sharing a widget's name would
// otherwise shadow the real declaration.
func sourceFiles(root string) map[string]string {
	// Clean once: WalkDir joins (and so cleans) every path it hands back,
	// and the top-level test below compares those against root, so an
	// uncleaned spelling ("./../..", "../../", or "../.." on Windows where
	// Dir yields backslashes) would never match.
	root = filepath.Clean(root)
	found := map[string]string{}
	fset := token.NewFileSet()

	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "catalogsnapshot" || d.Name() == "testdata" {
				return fs.SkipDir
			}
			if p != root && strings.HasPrefix(d.Name(), ".") {
				return fs.SkipDir
			}
			if parent := filepath.Dir(p); p != root && parent == root &&
				(d.Name() == "cmd" || d.Name() == "docs" || d.Name() == "web") {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(fset, p, nil, parser.SkipObjectResolution)
		if err != nil {
			return nil // an unparseable file names no widget; the build catches it
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return nil
		}
		// Repo-relative, not root-relative: root is spelled differently by
		// each caller (".." under go generate, "../.." from the drift
		// test) and the recorded path must come out identical either way,
		// because it is the form consumers already hold — mci's Fix.Path is
		// "datetime/range_pickers.go".
		rel = path.Clean(filepath.ToSlash(rel))
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}
			for _, spec := range gen.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok || !ts.Name.IsExported() {
					continue
				}
				switch prev, seen := found[ts.Name.Name]; {
				case !seen:
					found[ts.Name.Name] = rel
				case prev != rel:
					found[ts.Name.Name] = ambiguous
				}
			}
		}
		return nil
	})
	if err != nil {
		log.Fatalf("indexing %s for widget source files: %v", root, err)
	}

	for name, file := range found {
		if file == ambiguous {
			delete(found, name)
		}
	}
	return found
}
