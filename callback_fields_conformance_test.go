package glimmer_test

import (
	"fmt"
	"go/token"
	"sort"
	"strings"
	"testing"
)

// TestNoNewCallbackFields enforces the framework rule "pub/sub over callback
// fields" (docs/kb/contributing.md, docs/kb/signals-and-pubsub.md): a widget
// exposes an event as a Subscribe<Name> method over a private
// core.Publisher[T], never as a stored callback field, because a field holds
// exactly one listener and a second one silently clobbers the first.
//
// A finding is an exported struct field named On<Upper>... whose type is a
// func, on a type that embeds a widget base (core.BaseWidget directly or
// through another widget), in a non-test file outside package core.
// core.BaseWidget's own input hooks (OnClick, OnKeyDown, ...) are the
// framework's input seam and are not findings.
//
// Pre-existing debt is grandfathered by callbackFieldBacklog, a list of
// "<Type>.<Field>" that only shrinks: an unlisted finding and a stale entry
// both fail the gate.
func TestNoNewCallbackFields(t *testing.T) {
	found, where := callbackFieldFindings(trackedGoFiles(t))
	unlisted, stale := callbackFieldProblems(found, callbackFieldBacklog)
	for _, key := range unlisted {
		t.Errorf("%s (%s): exported On* func field; expose it as Subscribe<Name> over a private core.Publisher instead, or add to callbackFieldBacklog with a reason", key, where[key])
	}
	for _, key := range stale {
		t.Errorf("stale callbackFieldBacklog entry %q: remove it", key)
	}
}

// callbackFieldBacklog grandfathers the callback fields present when the gate
// landed, as "<Type>.<Field>". It only shrinks: replace the field with a
// Subscribe method (a private core.Publisher plus a subscription handle) and
// delete its line. Total: 15 entries.
var callbackFieldBacklog = []string{
	"Editor.OnClipboardImage",
	"Editor.OnGoToDefinition",
	"Editor.OnInsertImage",
	"Editor.OnSave",
	"Editor.OnValidatorError",
	"FileExplorer.OnDelete",
	"FileExplorer.OnMove",
	"FileExplorer.OnNewFile",
	"FileExplorer.OnNewFileRequested",
	"FileExplorer.OnNewFolder",
	"FileExplorer.OnRename",
	"Graph.OnEdgeCreated",
	"OpenFileDialog.OnAccept",
	"OpenFileDialog.OnCancel",
	"OpenFileDialog.OnCreateDir",
}

// callbackFieldFindings returns the "<Type>.<Field>" keys of every exported On*
// func field on a widget type outside package core, sorted, plus
// "<file>:<line>" for each key.
func callbackFieldFindings(files []trackedGoFile) (keys []string, where map[string]string) {
	where = map[string]string{}
	for _, rec := range widgetTypes(files) {
		if rec.Pkg == "core" {
			continue
		}
		for _, f := range rec.Fields {
			if !f.Exported || !f.IsFunc || !isOnField(f.Name) {
				continue
			}
			key := rec.Name + "." + f.Name
			keys = append(keys, key)
			where[key] = fmt.Sprintf("%s:%d", rec.File, f.Line)
		}
	}
	sort.Strings(keys)
	return keys, where
}

// isOnField reports whether name is an On<Upper>... callback field name.
func isOnField(name string) bool {
	if !strings.HasPrefix(name, "On") || len(name) < 3 {
		return false
	}
	c := rune(name[2])
	return c >= 'A' && c <= 'Z'
}

// packageOf returns a tracked file's package clause.
func packageOf(tf trackedGoFile) string {
	if tf.AST.Name == nil {
		return ""
	}
	return tf.AST.Name.Name
}

// callbackFieldProblems applies the backlog to the findings: unlisted keys are
// new debt and listed keys with no finding are stale entries. It is pure, so
// the gate and its fixture test share one implementation.
func callbackFieldProblems(found, backlog []string) (unlisted, stale []string) {
	listed := map[string]bool{}
	for _, key := range backlog {
		listed[key] = true
	}
	seen := map[string]bool{}
	for _, key := range found {
		seen[key] = true
		if !listed[key] {
			unlisted = append(unlisted, key)
		}
	}
	for _, key := range backlog {
		if !seen[key] {
			stale = append(stale, key)
		}
	}
	sort.Strings(unlisted)
	sort.Strings(stale)
	return unlisted, stale
}

// TestCallbackFieldBacklogCompare unit-tests the callback backlog comparison:
// an exact match passes silent, an unlisted finding reports, and an entry that
// no longer fires reports stale.
func TestCallbackFieldBacklogCompare(t *testing.T) {
	backlog := []string{"A.OnOne", "B.OnTwo"}
	if unlisted, stale := callbackFieldProblems([]string{"A.OnOne", "B.OnTwo"}, backlog); len(unlisted)+len(stale) != 0 {
		t.Fatalf("exact match: unlisted %q stale %q, want none", unlisted, stale)
	}
	unlisted, stale := callbackFieldProblems([]string{"A.OnOne", "C.OnNew"}, backlog)
	if got := strings.Join(unlisted, ","); got != "C.OnNew" {
		t.Errorf("new finding: unlisted = %q, want C.OnNew", got)
	}
	if got := strings.Join(stale, ","); got != "B.OnTwo" {
		t.Errorf("dead entry: stale = %q, want B.OnTwo", got)
	}
}

// TestNoNewCallbackFieldsFlags unit-tests the callback-field scan over
// in-memory sources: an exported On* func field on a widget is a finding, while
// a private field, a non-func field, a non-On name and a field on a type that
// embeds no widget base are not.
func TestNoNewCallbackFieldsFlags(t *testing.T) {
	src := `package p

import "github.com/ricochet2200/glimmer/core"

type Host struct {
	*core.BaseWidget
	OnClick func()
}

type W struct {
	*core.BaseWidget
	OnPress func()
	onHover func()
	OnCount int
	Onward  func()
}

type Plain struct {
	OnClick func()
}
`
	files := parseFixtures(t, map[string]string{"p/w.go": src})
	keys, _ := callbackFieldFindings(files)
	want := []string{"Host.OnClick", "W.OnPress"}
	if strings.Join(keys, ",") != strings.Join(want, ",") {
		t.Fatalf("callbackFieldFindings = %q, want %q", keys, want)
	}
}

// parseFixtures parses in-memory sources into trackedGoFile records, keyed by
// repo-relative slash path, for the fixture tests of the source gates.
func parseFixtures(t *testing.T, srcs map[string]string) []trackedGoFile {
	t.Helper()
	paths := make([]string, 0, len(srcs))
	for p := range srcs {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	fset := token.NewFileSet()
	var out []trackedGoFile
	for _, p := range paths {
		f, err := parseSource(fset, p, srcs[p])
		if err != nil {
			t.Fatalf("parse %s: %v", p, err)
		}
		out = append(out, trackedGoFile{Path: p, Src: []byte(srcs[p]), AST: f, Fset: fset})
	}
	return out
}
