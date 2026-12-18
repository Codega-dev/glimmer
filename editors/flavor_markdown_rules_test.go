package editors

import (
	"context"
	"strings"
	"testing"
)

var rulesFlavor = MarkdownFlavor{FrontMatter: true}

// ruleDiags returns only the format-rule findings for src under flavor f.
func ruleDiags(f MarkdownFlavor, src string) []Diagnostic {
	var out []Diagnostic
	for _, d := range f.Validate(context.Background(), f.Parse(src)) {
		if d.Source == FormatRuleSource {
			out = append(out, d)
		}
	}
	return out
}

// fixEditor opens src, validates it, and returns the editor with its rule findings.
func fixEditor(t *testing.T, f MarkdownFlavor, src string) (*Editor, []Diagnostic) {
	t.Helper()
	e := NewEditorFromSource("e", src, f)
	t.Cleanup(e.Close)
	e.ValidateNow()
	var out []Diagnostic
	for _, d := range e.Diagnostics {
		if d.Source == FormatRuleSource {
			out = append(out, d)
		}
	}
	return e, out
}

func TestFormatRules_HiddenHTML_Detects(t *testing.T) {
	d := ruleDiags(rulesFlavor, "Dear <your company>, hello")
	if len(d) != 1 {
		t.Fatalf("want 1 finding, got %+v", d)
	}
	if d[0].Severity != SeverityWarning {
		t.Errorf("severity = %v, want warning", d[0].Severity)
	}
	if want := "<your company> looks like an HTML tag, so the page does not show it"; d[0].Message != want {
		t.Errorf("message = %q, want %q", d[0].Message, want)
	}
	if len(d[0].Fixes) != 1 || d[0].Fixes[0].Label != "Show as text" {
		t.Errorf("fixes = %+v, want one Show as text", d[0].Fixes)
	}
}

func TestFormatRules_HiddenHTML_AlsoFindsNonRenderingAndClosingTags(t *testing.T) {
	for _, src := range []string{"see <link to TICKET-1> now", "a </your-tag> b", "a <First Name /> b"} {
		if d := ruleDiags(rulesFlavor, src); len(d) != 1 {
			t.Errorf("%q: want 1 finding, got %+v", src, d)
		}
	}
}

func TestFormatRules_HiddenHTML_ShowAsTextThroughOpLog(t *testing.T) {
	e, d := fixEditor(t, rulesFlavor, "Dear <your company>, hello")
	if len(d) != 1 {
		t.Fatalf("want 1 finding, got %+v", d)
	}
	d[0].Fixes[0].Apply(e)
	if got, want := e.Source(), "Dear `<your company>`, hello"; got != want {
		t.Fatalf("after fix: %q, want %q", got, want)
	}
	e.ValidateNow()
	for _, x := range e.Diagnostics {
		if x.Source == FormatRuleSource {
			t.Fatalf("finding survives the fix: %+v", x)
		}
	}
	if !e.Undo() {
		t.Fatal("fix was not undoable")
	}
	if got, want := e.Source(), "Dear <your company>, hello"; got != want {
		t.Fatalf("after undo: %q, want %q", got, want)
	}
}

func TestFormatRules_HiddenHTML_FixKeepsMarks(t *testing.T) {
	e, d := fixEditor(t, rulesFlavor, "**bold <your company>**")
	if len(d) != 1 {
		t.Fatalf("want 1 finding, got %+v", d)
	}
	d[0].Fixes[0].Apply(e)
	if got := e.Source(); !strings.Contains(got, "`<your company>`") {
		t.Fatalf("source = %q", got)
	}
}

func TestFormatRules_HiddenHTML_OwnLineBlock(t *testing.T) {
	e, d := fixEditor(t, rulesFlavor, "before\n\n<your company>\n\nafter")
	if len(d) != 1 {
		t.Fatalf("want 1 finding, got %+v", d)
	}
	d[0].Fixes[0].Apply(e)
	if got, want := e.Source(), "before\n\n`<your company>`\n\nafter"; got != want {
		t.Fatalf("source = %q, want %q", got, want)
	}
}

func TestFormatRules_HiddenHTML_NoFalsePositives(t *testing.T) {
	for _, src := range []string{
		"line<br>break",
		"press <kbd>Ctrl</kbd> now",
		"<div>\ntext\n</div>",
		"a \\<your company> b",
		"a `<your company>` b",
		"```\n<your company>\n```",
		"    <your company>\n",
		"<!-- <your company> -->",
		"<https://example.com/page>",
		"if a <b and c> d",
	} {
		if d := ruleDiags(rulesFlavor, src); len(d) != 0 {
			t.Errorf("%q: unexpected findings %+v", src, d)
		}
	}
}

func TestFormatRules_Backslash_Detects(t *testing.T) {
	d := ruleDiags(rulesFlavor, "A paragraph that ends here\\")
	if len(d) != 1 {
		t.Fatalf("want 1 finding, got %+v", d)
	}
	if d[0].Severity != SeverityWarning {
		t.Errorf("severity = %v, want warning", d[0].Severity)
	}
	if want := "the paragraph ends with a backslash, which the page prints"; d[0].Message != want {
		t.Errorf("message = %q, want %q", d[0].Message, want)
	}
	if len(d[0].Fixes) != 1 || d[0].Fixes[0].Label != "Remove backslash" {
		t.Errorf("fixes = %+v, want one Remove backslash", d[0].Fixes)
	}
}

func TestFormatRules_Backslash_RemoveThroughOpLog(t *testing.T) {
	e, d := fixEditor(t, rulesFlavor, "First\n\nends here \\\n\nLast")
	if len(d) != 1 {
		t.Fatalf("want 1 finding, got %+v", d)
	}
	d[0].Fixes[0].Apply(e)
	if got, want := e.Source(), "First\n\nends here\n\nLast"; got != want {
		t.Fatalf("after fix: %q, want %q", got, want)
	}
	if !e.Undo() {
		t.Fatal("fix was not undoable")
	}
	if got, want := e.Source(), "First\n\nends here \\\n\nLast"; got != want {
		t.Fatalf("after undo: %q, want %q", got, want)
	}
}

func TestFormatRules_Backslash_SpacerParagraph(t *testing.T) {
	e, d := fixEditor(t, rulesFlavor, "First\n\n\\\n\nLast")
	if len(d) != 1 {
		t.Fatalf("want 1 finding, got %+v", d)
	}
	if want := "a line holding only a backslash prints a stray \\ on the page"; d[0].Message != want {
		t.Errorf("message = %q, want %q", d[0].Message, want)
	}
	d[0].Fixes[0].Apply(e)
	if got, want := e.Source(), "First\n\nLast"; got != want {
		t.Fatalf("after fix: %q, want %q", got, want)
	}
	if !e.Undo() || e.Source() != "First\n\n\\\n\nLast" {
		t.Fatalf("undo did not restore the spacer: %q", e.Source())
	}
}

func TestFormatRules_Backslash_InListAndQuote(t *testing.T) {
	for _, src := range []string{"- item\\", "> quoted\\", "# Heading\\"} {
		if d := ruleDiags(rulesFlavor, src); len(d) != 1 {
			t.Errorf("%q: want 1 finding, got %+v", src, d)
		}
	}
}

func TestFormatRules_Backslash_NoFalsePositives(t *testing.T) {
	for _, src := range []string{
		"escaped \\\\",
		"line one\\\nline two",
		"a `code\\`",
		"```\ncode\\\n```",
		"    code\\\n",
		"mid \\* star",
		"no backslash",
		"a path C:\\dir\\ with more",
	} {
		if d := ruleDiags(rulesFlavor, src); len(d) != 0 {
			t.Errorf("%q: unexpected findings %+v", src, d)
		}
	}
}

// iconFor is a test icon lookup: addresses starting "icon:" are icons, and
// only "icon:home" and "icon:star" exist.
func iconFor(address string) (isIcon, known bool, suggestions []string) {
	if !strings.HasPrefix(address, "icon:") {
		return false, false, nil
	}
	switch address {
	case "icon:home", "icon:star":
		return true, true, nil
	}
	return true, false, []string{"icon:home", "icon:star", "icon:stop", "icon:extra"}
}

func TestFormatRules_Icon_OffByDefault(t *testing.T) {
	if d := ruleDiags(rulesFlavor, "![x](icon:nope)"); len(d) != 0 {
		t.Fatalf("rule must be off without IconLookup: %+v", d)
	}
}

func TestFormatRules_Icon_DetectsAndFixes(t *testing.T) {
	f := MarkdownFlavor{FrontMatter: true, IconLookup: iconFor}
	e, d := fixEditor(t, f, "Go ![home sign](icon:hom) now")
	if len(d) != 1 {
		t.Fatalf("want 1 finding, got %+v", d)
	}
	if d[0].Severity != SeverityError {
		t.Errorf("severity = %v, want error", d[0].Severity)
	}
	if want := "icon:hom is not an icon any icon set knows"; d[0].Message != want {
		t.Errorf("message = %q, want %q", d[0].Message, want)
	}
	if len(d[0].Fixes) != 3 || d[0].Fixes[0].Label != "Use icon:home" {
		t.Fatalf("fixes = %+v, want 3 starting Use icon:home", d[0].Fixes)
	}
	d[0].Fixes[0].Apply(e)
	if got, want := e.Source(), "Go ![home sign](icon:home) now"; got != want {
		t.Fatalf("after fix: %q, want %q", got, want)
	}
	if !e.Undo() || e.Source() != "Go ![home sign](icon:hom) now" {
		t.Fatalf("undo: %q", e.Source())
	}
}

func TestFormatRules_Icon_NoFalsePositives(t *testing.T) {
	f := MarkdownFlavor{FrontMatter: true, IconLookup: iconFor}
	for _, src := range []string{"![x](icon:home)", "![x](pics/a.png)", "`![x](icon:nope)`", "```\n![x](icon:nope)\n```", "[l](icon:nope)"} {
		if d := ruleDiags(f, src); len(d) != 0 {
			t.Errorf("%q: unexpected findings %+v", src, d)
		}
	}
}

func TestFormatRules_OnlyWhereFrontMatterIsOn(t *testing.T) {
	f := MarkdownFlavor{IconLookup: iconFor} // chat or ticket body: switch off
	if d := ruleDiags(f, "<your company> and\n\nend\\\n\n![x](icon:nope)"); len(d) != 0 {
		t.Fatalf("switch off, got %+v", d)
	}
}

func TestFormatRules_NotInOtherFlavors(t *testing.T) {
	src := "<your company> and end\\ ![x](icon:nope)"
	for _, fl := range []Flavor{PlainTextFlavor{}, RichTextFlavor{}} {
		for _, d := range fl.Validate(context.Background(), fl.Parse(src)) {
			if d.Source == FormatRuleSource {
				t.Errorf("%s flavor reported %+v", fl.Name(), d)
			}
		}
	}
}

func TestFormatRules_SeveralInOrder(t *testing.T) {
	d := ruleDiags(rulesFlavor, "go <x y> then <c d>\n\nend\\")
	if len(d) != 3 {
		t.Fatalf("want 3 findings, got %+v", d)
	}
}
