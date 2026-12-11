package testutil

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/go-text/typesetting/font"
	"github.com/ricochet2200/glimmer/canvas"
)

// GlyphHit is one string literal holding one rune the bundled UI font has no
// glyph for. Path is slash-relative to the scan root.
//
// **invariant:** none — pure data; see UnsupportedGlyphLiterals.
type GlyphHit struct {
	Path    string
	Line    int
	Rune    rune
	Literal string
}

// UnsupportedGlyphLiterals scans root for non-test .go files (including
// .glimmer.go) holding a rune above U+007F the bundled UI (Geist Sans) face
// has no glyph for. Directories named in skipDirs (slash-relative, e.g. "cmd"
// or "editors/docx") are not walked, and neither are hidden directories.
// Results sort by path, line, rune.
//
// The helper loads the Sans face itself (canvas.BundledFont with
// canvas.FamilySans, parsed via font.ParseTTF) so test gates in this repo and
// in consumers share one face and one walk.
//
// **invariant:** none — test support only; it reports hits, it never draws.
func UnsupportedGlyphLiterals(root string, skipDirs []string) ([]GlyphHit, error) {
	_, ttf := canvas.BundledFont(canvas.FamilySans, false)
	parsed, err := font.ParseTTF(bytes.NewReader(ttf))
	if err != nil {
		return nil, fmt.Errorf("parse bundled UI font: %w", err)
	}
	face := *parsed
	skip := map[string]bool{}
	for _, d := range skipDirs {
		skip[filepath.ToSlash(d)] = true
	}
	var out []GlyphHit
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		relSlash := filepath.ToSlash(rel)
		if d.IsDir() {
			if relSlash != "." && (skip[relSlash] || strings.HasPrefix(d.Name(), ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}
		hits, err := glyphFileHits(&face, path, relSlash)
		if err != nil {
			return err
		}
		out = append(out, hits...)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Path != out[j].Path {
			return out[i].Path < out[j].Path
		}
		if out[i].Line != out[j].Line {
			return out[i].Line < out[j].Line
		}
		return out[i].Rune < out[j].Rune
	})
	return out, nil
}

// glyphFileHits parses one file and reports every string literal holding a
// rune above U+007F the face has no glyph for.
func glyphFileHits(face *font.Face, path, relSlash string) ([]GlyphHit, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		return nil, err
	}
	var out []GlyphHit
	seen := map[GlyphHit]bool{}
	ast.Inspect(f, func(x ast.Node) bool {
		lit, ok := x.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		s, err := strconv.Unquote(lit.Value)
		if err != nil {
			return true
		}
		for _, r := range s {
			if r == '\n' || r == '\t' {
				continue
			}
			if r <= 0x7F {
				continue
			}
			if _, ok := face.NominalGlyph(r); ok {
				continue
			}
			h := GlyphHit{Path: relSlash, Line: fset.Position(lit.Pos()).Line, Rune: r, Literal: s}
			if !seen[h] {
				seen[h] = true
				out = append(out, h)
			}
		}
		return true
	})
	return out, nil
}
