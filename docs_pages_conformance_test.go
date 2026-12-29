package glimmer_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode"

	"github.com/ricochet2200/glimmer/catalog"

	// The packages that register catalog widgets. The registry is only as
	// complete as this list (same list as variant_conformance_test.go).
	_ "github.com/ricochet2200/glimmer/charts"
	_ "github.com/ricochet2200/glimmer/datetime"
	_ "github.com/ricochet2200/glimmer/dialogs"
	_ "github.com/ricochet2200/glimmer/dock"
	_ "github.com/ricochet2200/glimmer/editors"
	_ "github.com/ricochet2200/glimmer/files"
	_ "github.com/ricochet2200/glimmer/graphs"
	_ "github.com/ricochet2200/glimmer/inputs"
	_ "github.com/ricochet2200/glimmer/slides"
	_ "github.com/ricochet2200/glimmer/slides/slideedit"
	_ "github.com/ricochet2200/glimmer/uml"
)

// widgetPageRoot is where the widget reference lives: one directory per widget
// (its kebab-case name), each holding an index.md and the variant pages the
// variant-shots generator writes.
const widgetPageRoot = "docs/kb/widgets"

// widgetPageNames maps a catalog widget Name to the page directory the naming
// convention cannot derive. kebab-case covers every shipped widget except
// Notice, the item inside NotificationList: it is documented in that widget's
// page under the "The item: `Notice`" heading rather than as a standalone
// widget, so it maps to the NotificationList directory. BaseWidget is the
// structural base every widget embeds, with an empty Category, and is
// documented in the core widget model rather than the widget reference.
var widgetPageNames = map[string]string{
	"Notice": "notification-list",
}

// widgetKebab converts a catalog widget Name to its page directory:
// "BadgeOverlay" → "badge-overlay", "FAB" → "fab". It mirrors the kebab helper
// in cmd/variant-shots so the page the generator writes and the page this gate
// demands are the same directory.
func widgetKebab(name string) string {
	var b strings.Builder
	runes := []rune(name)
	for i, r := range runes {
		if unicode.IsUpper(r) {
			prevLower := i > 0 && unicode.IsLower(runes[i-1])
			nextLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
			if i > 0 && (prevLower || nextLower) {
				b.WriteRune('-')
			}
			b.WriteRune(unicode.ToLower(r))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// TestEveryCatalogWidgetHasAPage enforces docs/kb/conformance/rules.md
// "every catalog widget has a real page":
//
//  1. every widget in catalog.All() has a page under docs/kb/widgets/,
//     matched by the kebab-case directory convention (widgetPageNames lists
//     the exceptions the convention cannot derive); and
//  2. no index page under docs/kb/widgets/ is a stub: each one carries at
//     least three sentences of prose, or a field/variant table, so a title
//     and a one-liner seeded from the catalog summary does not count as a page.
//
// It runs under -short (it reads the checked-in docs, nothing else).
func TestEveryCatalogWidgetHasAPage(t *testing.T) {
	dirs := map[string]string{} // page directory -> its index path
	err := filepath.WalkDir(widgetPageRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || d.Name() != "index.md" {
			return nil
		}
		dir := filepath.Base(filepath.Dir(path))
		dirs[dir] = filepath.ToSlash(path)
		return nil
	})
	if err != nil {
		t.Fatalf("walking %s: %v", widgetPageRoot, err)
	}

	for _, w := range catalog.All() {
		if w.Category == "" {
			// Not a designer-addressable widget: an empty Category is what
			// keeps it out of the palette, so the widget reference does not
			// list it either (BaseWidget has the core widget model page).
			continue
		}
		dir, ok := widgetPageNames[w.Name]
		if !ok {
			dir = widgetKebab(w.Name)
		}
		if _, ok := dirs[dir]; !ok {
			t.Errorf("catalog widget %q has no page: %s/%s/index.md is missing", w.Name, widgetPageRoot, dir)
		}
	}

	for dir, path := range dirs {
		data, err := os.ReadFile(filepath.FromSlash(path))
		if err != nil {
			t.Fatalf("reading %s: %v", path, err)
		}
		if pageIsStub(string(data)) {
			t.Errorf("%s (%s) is a stub: fewer than three sentences of prose and no field or variant table", path, dir)
		}
	}
}

// proseSentenceCount counts the sentences of prose in a markdown page: it drops
// headings, table rows, list items, images, links and inline code, then counts
// the sentences left in what remains.
var proseStrip = []struct {
	re *regexp.Regexp
	to string
}{
	{regexp.MustCompile("(?s)```.*?```"), ""},           // fenced code
	{regexp.MustCompile("(?s)<!--.*?-->"), ""},          // html comments
	{regexp.MustCompile("`[^`]*`"), ""},                 // inline code
	{regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`), "$1"}, // links keep their text
	{regexp.MustCompile(`\*\*[^*]*\*\*`), ""},           // bold markers and their text
}

func proseSentenceCount(page string) int {
	body := page
	for _, s := range proseStrip {
		body = s.re.ReplaceAllString(body, s.to)
	}
	var prose []string
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case line == "",
			strings.HasPrefix(line, "#"),
			strings.HasPrefix(line, "|"),
			strings.HasPrefix(line, "-"),
			strings.HasPrefix(line, "!"),
			strings.HasPrefix(line, "<"),
			strings.HasPrefix(line, ">"),
			strings.HasPrefix(line, "*"),
			strings.HasPrefix(line, "Part of "),
			strings.HasPrefix(line, "Widget overview:"),
			strings.HasPrefix(line, "Package overview:"),
			strings.HasPrefix(line, "Page chrome:"):
			continue
		}
		prose = append(prose, line)
	}
	n := 0
	for _, s := range splitSentences(strings.Join(prose, " ")) {
		if len(strings.Fields(s)) >= 3 {
			n++
		}
	}
	return n
}

// splitSentences breaks text after a ., ! or ? that ends a word, keeping the
// punctuation with the sentence it closes.
func splitSentences(text string) []string {
	var out []string
	start := 0
	runes := []rune(text)
	for i, r := range runes {
		if r != '.' && r != '!' && r != '?' {
			continue
		}
		if i+1 < len(runes) && runes[i+1] != ' ' {
			continue
		}
		out = append(out, string(runes[start:i+1]))
		start = i + 1
	}
	if rest := strings.TrimSpace(string(runes[start:])); rest != "" {
		out = append(out, rest)
	}
	return out
}

// pageIsStub reports whether a page says nothing useful: fewer than three
// sentences of prose and no field or variant table (a markdown table row
// counts; a "Variants" heading with no list under it does not).
func pageIsStub(page string) bool {
	if proseSentenceCount(page) >= 3 {
		return false
	}
	hasTable := false
	for _, line := range strings.Split(page, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "|") {
			hasTable = true
			break
		}
	}
	return !hasTable
}

// TestWidgetPageStubRule is the self-test for pageIsStub: a title and one
// seeded sentence is a stub, a page with three sentences of prose is not, and a
// short page with a field or variant table is not either.
func TestWidgetPageStubRule(t *testing.T) {
	seeded := "# Drawer\n\nPart of `inputs` (catalog category `containers`) — category overview: [../index.md](../index.md).\n\nSlide-in side panel. MUI Drawer.\n\n<!-- seeded from the catalog summary; not yet written up -->\n"
	if !pageIsStub(seeded) {
		t.Error("seeded one-liner reported as a real page")
	}
	threeSentences := seeded + "\nA drawer slides in from one edge. It overlays the page or pushes it aside. Reach for it for navigation that keeps its context.\n"
	if pageIsStub(threeSentences) {
		t.Error("three sentences of prose reported as a stub")
	}
	table := "# Drawer\n\nSlide-in side panel.\n\n| Group | Name | Default |\n|---|---|---|\n| Features | `Anchor` | `DrawerLeft` |\n"
	if pageIsStub(table) {
		t.Error("a field table reported as a stub")
	}
	if !pageIsStub("# Drawer\n") {
		t.Error("a bare title reported as a real page")
	}
}

// TestWidgetPageKebab pins the naming convention the gate above derives page
// directories with, so a change to one kebab helper without the other is
// caught here rather than as a mysteriously missing page.
func TestWidgetPageKebab(t *testing.T) {
	for name, want := range map[string]string{
		"BadgeOverlay":  "badge-overlay",
		"FAB":           "fab",
		"TabView":       "tab-view",
		"GoEditor":      "go-editor",
		"EditorToolbar": "editor-toolbar",
	} {
		if got := widgetKebab(name); got != want {
			t.Errorf("widgetKebab(%q) = %q, want %q", name, got, want)
		}
	}
}
