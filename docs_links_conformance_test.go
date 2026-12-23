package glimmer_test

import (
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"unicode"
)

// docsNotesBrokenLinks is the exact, shrink-only backlog of broken relative
// links under docs/notes. Every key is a repository-relative path; the value
// is how many broken links that file currently has. Fixing links lowers the
// number (or removes the entry); adding links that break the gate fails.
var docsNotesBrokenLinks = map[string]int{
	"docs/notes/autocomplete-verification.md":      26,
	"docs/notes/editor-verification.md":            1,
	"docs/notes/m3-audit.md":                       1,
	"docs/notes/mui-audit.md":                      45,
	"docs/notes/speeddial-verification.md":         8,
	"docs/notes/theme-token-normalization-plan.md": 2,
}

// docsNotesBrokenTotal is the total number of links in docsNotesBrokenLinks,
// recorded in docs/kb/conformance/rules.md so the backlog's size is visible
// there. The gate below keeps the two in step.
const docsNotesBrokenTotal = 83

type brokenDocLink struct {
	line   int
	target string
	reason string
	detail string
}

type rawDocLink struct {
	line   int
	target string
}

type docFS interface {
	readFile(rel string) ([]byte, error)
	isFile(rel string) bool
}

type repoDocFS struct{}

func (repoDocFS) readFile(rel string) ([]byte, error) {
	return os.ReadFile(filepath.FromSlash(rel))
}

func (repoDocFS) isFile(rel string) bool {
	info, err := os.Stat(filepath.FromSlash(rel))
	return err == nil && !info.IsDir()
}

// TestDocsLinksResolve fails on any relative markdown link in docs/, README.md
// or CLAUDE.md that does not resolve to an existing file inside the
// repository, or whose #anchor does not match a heading in the target. It
// skips absolute URLs, mailto: and fenced or inline code, and runs under
// -short. Under docs/notes the remaining broken links are tracked exactly by
// docsNotesBrokenLinks: a file with more than listed, fewer than listed, or
// with broken links and no entry fails.
func TestDocsLinksResolve(t *testing.T) {
	files := docsMarkdownFiles(t)
	fs := repoDocFS{}
	headingCache := map[string]map[string]bool{}

	broken := map[string][]brokenDocLink{}
	for _, f := range files {
		data, err := os.ReadFile(filepath.FromSlash(f))
		if err != nil {
			t.Fatalf("reading %s: %v", f, err)
		}
		if problems := checkDocLinks(f, string(data), fs, headingCache); len(problems) > 0 {
			broken[f] = problems
		}
	}

	// Everything outside docs/notes must have zero broken links.
	for _, f := range files {
		if strings.HasPrefix(f, "docs/notes/") {
			continue
		}
		for _, p := range broken[f] {
			t.Errorf("%s:%d: broken link %q: %s%s", f, p.line, p.target, p.reason, p.detail)
		}
	}

	// docs/notes is historical working notes, held to the exact backlog.
	seen := map[string]bool{}
	for _, f := range files {
		if !strings.HasPrefix(f, "docs/notes/") {
			continue
		}
		seen[f] = true
		got := broken[f]
		want, listed := docsNotesBrokenLinks[f]
		switch {
		case listed && len(got) > want:
			t.Errorf("%s: %d broken links, backlog lists %d — fix the new one(s), do not add to the backlog", f, len(got), want)
			for _, p := range got {
				t.Errorf("  %s:%d: broken link %q: %s%s", f, p.line, p.target, p.reason, p.detail)
			}
		case listed && len(got) < want:
			t.Errorf("%s: %d broken links, backlog lists %d — lower the backlog entry", f, len(got), want)
			for _, p := range got {
				t.Errorf("  %s:%d: broken link %q: %s%s", f, p.line, p.target, p.reason, p.detail)
			}
		case !listed && len(got) > 0:
			t.Errorf("%s: %d broken links and no backlog entry", f, len(got))
			for _, p := range got {
				t.Errorf("  %s:%d: broken link %q: %s%s", f, p.line, p.target, p.reason, p.detail)
			}
		}
	}
	for f, want := range docsNotesBrokenLinks {
		if !seen[f] && want > 0 {
			t.Errorf("%s: backlog lists %d broken links but the file no longer exists", f, want)
		}
	}

	total := 0
	for _, n := range docsNotesBrokenLinks {
		total += n
	}
	if total != docsNotesBrokenTotal {
		t.Errorf("docsNotesBrokenLinks sums to %d, docsNotesBrokenTotal is %d", total, docsNotesBrokenTotal)
	}
	rules, err := os.ReadFile("docs/kb/conformance/rules.md")
	if err != nil {
		t.Fatalf("reading docs/kb/conformance/rules.md: %v", err)
	}
	if want := fmt.Sprintf("docs/notes backlog: %d broken links", total); !strings.Contains(string(rules), want) {
		t.Errorf("docs/kb/conformance/rules.md does not record the backlog total %q", want)
	}
}

// TestDocsLinksResolveDetectsBroken is the self-test for the link checker: it
// shows a missing file and a missing anchor are both reported, while absolute
// URLs, mailto: and links in fenced code are ignored.
func TestDocsLinksResolveDetectsBroken(t *testing.T) {
	mem := memDocFS{
		"docs/ok.md":             {content: "# A heading\n\n## Another heading\n"},
		"docs/links.md":          {content: "# Links\n\n[ok](ok.md)\n[bad](missing.md)\n[bad anchor](ok.md#no-such-heading)\n[good anchor](ok.md#another-heading)\n[web](https://example.com/x)\n[mail](mailto:a@b.test)\n\n```\n[in fence](missing-too.md)\n```\n"},
		"docs/with-reference.md": {content: "# Reference\n\n[ref]: missing-ref.md \"title\"\n"},
	}
	fs := mem

	problems := checkDocLinks("docs/links.md", mem["docs/links.md"].content, fs, map[string]map[string]bool{})
	var missingFile, missingAnchor bool
	for _, p := range problems {
		if p.target == "missing.md" && p.reason == "missing file" {
			missingFile = true
		}
		if p.target == "ok.md#no-such-heading" && p.reason == "missing anchor" {
			missingAnchor = true
		}
	}
	if !missingFile {
		t.Errorf("checker did not report broken file link missing.md; problems: %+v", problems)
	}
	if !missingAnchor {
		t.Errorf("checker did not report broken anchor ok.md#no-such-heading; problems: %+v", problems)
	}
	if len(problems) != 2 {
		t.Errorf("expected exactly 2 problems, got %d: %+v", len(problems), problems)
	}

	refProblems := checkDocLinks("docs/with-reference.md", mem["docs/with-reference.md"].content, fs, map[string]map[string]bool{})
	if len(refProblems) != 1 || refProblems[0].target != "missing-ref.md" || refProblems[0].reason != "missing file" {
		t.Errorf("reference-style definition was not checked: %+v", refProblems)
	}
}

func docsMarkdownFiles(t *testing.T) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir("docs", func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".md") {
			files = append(files, filepath.ToSlash(p))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking docs: %v", err)
	}
	files = append(files, "README.md", "CLAUDE.md")
	sort.Strings(files)
	return files
}

func checkDocLinks(file, content string, fs docFS, headingCache map[string]map[string]bool) []brokenDocLink {
	var broken []brokenDocLink
	if _, ok := headingCache[file]; !ok {
		headingCache[file] = headingSlugs(content)
	}
	for _, raw := range extractMarkdownLinks(content) {
		target := strings.TrimSpace(raw.target)
		if target == "" {
			continue
		}
		if isExternalOrAbsoluteURL(target) {
			continue
		}
		// Split the anchor from the file part.
		pathPart, anchor := target, ""
		if i := strings.IndexByte(target, '#'); i >= 0 {
			pathPart, anchor = target[:i], target[i+1:]
		}
		targetFile := file
		if pathPart != "" {
			if decoded, err := url.PathUnescape(pathPart); err == nil {
				pathPart = decoded
			}
			if strings.HasPrefix(pathPart, "/") {
				broken = append(broken, brokenDocLink{raw.line, target, "not relative", ""})
				continue
			}
			clean := path.Clean(path.Join(path.Dir(file), pathPart))
			if clean == ".." || strings.HasPrefix(clean, "../") || path.IsAbs(clean) {
				broken = append(broken, brokenDocLink{raw.line, target, "outside repository", ""})
				continue
			}
			targetFile = clean
			if !fs.isFile(targetFile) {
				broken = append(broken, brokenDocLink{raw.line, target, "missing file", fmt.Sprintf(" (%s)", targetFile)})
				continue
			}
		}
		if anchor == "" {
			continue
		}
		if decoded, err := url.PathUnescape(anchor); err == nil {
			anchor = decoded
		}
		if !strings.HasSuffix(targetFile, ".md") {
			continue
		}
		slugs, ok := headingCache[targetFile]
		if !ok {
			data, err := fs.readFile(targetFile)
			if err != nil {
				slugs = map[string]bool{}
			} else {
				slugs = headingSlugs(string(data))
			}
			headingCache[targetFile] = slugs
		}
		if !slugs[anchor] {
			broken = append(broken, brokenDocLink{raw.line, target, "missing anchor", fmt.Sprintf(" (no heading in %s)", targetFile)})
		}
	}
	return broken
}

func isExternalOrAbsoluteURL(target string) bool {
	if strings.HasPrefix(target, "//") {
		return true
	}
	if i := strings.IndexByte(target, ':'); i > 0 {
		scheme := target[:i]
		ok := len(scheme) > 0 && unicode.IsLetter(rune(scheme[0]))
		for _, r := range scheme[1:] {
			if !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '+' || r == '-' || r == '.') {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}

var refDefRe = regexp.MustCompile(`^\s{0,3}\[([^\]]+)\]:\s*(.*)$`)

func extractMarkdownLinks(content string) []rawDocLink {
	var links []rawDocLink
	lines := strings.Split(content, "\n")
	fenceChar := byte(0)
	fenceLen := 0
	for i, line := range lines {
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

		if m := refDefRe.FindStringSubmatch(line); m != nil && !strings.HasPrefix(m[1], "^") {
			rest := strings.TrimSpace(m[2])
			if target := parseLinkDestination(rest); target != "" {
				links = append(links, rawDocLink{lineNo, target})
			}
			continue
		}

		masked := maskInlineCode(line)
		for pos := 0; pos < len(masked); pos++ {
			if masked[pos] != '[' {
				continue
			}
			if pos > 0 && masked[pos-1] == '\\' {
				continue
			}
			// Find the matching closing bracket, allowing nested brackets in text.
			depth := 0
			j := pos
			for ; j < len(masked); j++ {
				if masked[j] == '\\' {
					j++
					continue
				}
				if masked[j] == '[' {
					depth++
				} else if masked[j] == ']' {
					depth--
					if depth == 0 {
						break
					}
				}
			}
			if j >= len(masked)-1 || masked[j+1] != '(' {
				continue
			}
			k := j + 2
			parens := 1
			for ; k < len(masked); k++ {
				if masked[k] == '\\' {
					k++
					continue
				}
				if masked[k] == '(' {
					parens++
				} else if masked[k] == ')' {
					parens--
					if parens == 0 {
						break
					}
				}
			}
			if parens != 0 {
				continue
			}
			target := parseLinkDestination(strings.TrimSpace(masked[j+2 : k]))
			if target != "" {
				links = append(links, rawDocLink{lineNo, target})
			}
			pos = k
		}
	}
	return links
}

// parseLinkDestination pulls the destination out of "(dest \"title\")" or
// "<dest with spaces>". The angle-bracket form keeps spaces; the bare form
// ends at the first unescaped whitespace.
func parseLinkDestination(s string) string {
	if s == "" {
		return ""
	}
	if strings.HasPrefix(s, "<") {
		for i := 1; i < len(s); i++ {
			if s[i] == '\\' {
				i++
				continue
			}
			if s[i] == '>' {
				return unescapeMarkdown(s[1:i])
			}
		}
		return ""
	}
	end := len(s)
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' {
			i++
			continue
		}
		if s[i] == ' ' || s[i] == '\t' {
			end = i
			break
		}
	}
	return unescapeMarkdown(strings.TrimSpace(s[:end]))
}

func unescapeMarkdown(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
			b.WriteByte(s[i])
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func maskInlineCode(line string) string {
	out := []byte(line)
	for i := 0; i < len(out); {
		if out[i] != '`' {
			i++
			continue
		}
		j := i
		for j < len(out) && out[j] == '`' {
			j++
		}
		ticks := j - i
		k := j
		found := -1
		for k < len(out) {
			if out[k] == '`' {
				m := k
				for m < len(out) && out[m] == '`' {
					m++
				}
				if m-k == ticks {
					found = m
					break
				}
				k = m
			} else {
				k++
			}
		}
		if found >= 0 {
			for x := i; x < found; x++ {
				out[x] = ' '
			}
			i = found
		} else {
			i = j
		}
	}
	return string(out)
}

var atxHeadingRe = regexp.MustCompile(`^\s{0,3}(#{1,6})\s+(.*?)\s*#*\s*$`)
var mdLinkInlineRe = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)

func headingSlugs(content string) map[string]bool {
	slugs := map[string]bool{}
	counts := map[string]int{}
	for _, line := range strings.Split(content, "\n") {
		m := atxHeadingRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		slug := githubHeadingSlug(m[2])
		if n, seen := counts[slug]; seen {
			counts[slug] = n + 1
			slug = fmt.Sprintf("%s-%d", slug, n)
		} else {
			counts[slug] = 1
		}
		slugs[slug] = true
	}
	return slugs
}

func githubHeadingSlug(heading string) string {
	text := mdLinkInlineRe.ReplaceAllString(heading, "$1")
	text = strings.ReplaceAll(text, "`", "")
	// Drop HTML tags and markdown emphasis markers; GitHub slugs the rendered
	// heading text, where those are not literal characters.
	text = regexp.MustCompile(`<[^>]*>`).ReplaceAllString(text, "")
	text = regexp.MustCompile(`\*\*|__|~~|[*_]`).ReplaceAllString(text, "")
	text = strings.ToLower(text)
	var b strings.Builder
	for _, r := range text {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
		case r == ' ':
			b.WriteByte('-')
		case r == '-' || r == '_':
			b.WriteRune(r)
		}
	}
	return b.String()
}

type memDocFile struct {
	content string
}

type memDocFS map[string]memDocFile

func (m memDocFS) readFile(rel string) ([]byte, error) {
	f, ok := m[rel]
	if !ok {
		return nil, os.ErrNotExist
	}
	return []byte(f.content), nil
}

func (m memDocFS) isFile(rel string) bool {
	_, ok := m[rel]
	return ok
}
