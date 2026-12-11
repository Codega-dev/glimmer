package conformance

import "testing"

func TestParseRuleIndex(t *testing.T) {
	doc := "# Rules\n\n" +
		"## Rule index\n\n" +
		"| Rule | Severity | Scope | Check | Backlog | Page |\n" +
		"|---|---|---|---|---|---|\n" +
		"| `package-doc` | Blocking | `glimmer/...` | `.:TestDocConformance` | empty | [page](page.md#s) |\n" +
		"| `other-rule` | Blocking | `glimmer/...`, `glimmer/x` | `.:TestOther` | listed | [p2](p2.md) |\n"

	rows, err := ParseRuleIndex(doc)
	if err != nil {
		t.Fatalf("ParseRuleIndex: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2: %+v", len(rows), rows)
	}
	want0 := IndexRow{
		Rule:     "package-doc",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Check:    ".:TestDocConformance",
		Backlog:  "empty",
		Page:     "[page](page.md#s)",
	}
	assertRowEqual(t, rows[0], want0)
	want1 := IndexRow{
		Rule:     "other-rule",
		Severity: "Blocking",
		Scope:    []string{"glimmer/...", "glimmer/x"},
		Check:    ".:TestOther",
		Backlog:  "listed",
		Page:     "[p2](p2.md)",
	}
	assertRowEqual(t, rows[1], want1)

	docExtra := "# Rules\n\n" +
		"| Rule | Severity | Scope | Check | Backlog | Page | Notes |\n" +
		"|---|---|---|---|---|---|---|\n" +
		"| `package-doc` | Blocking | `glimmer/...` | `.:TestDocConformance` | empty | [page](page.md#s) | extra |\n"
	rows, err = ParseRuleIndex(docExtra)
	if err != nil {
		t.Fatalf("ParseRuleIndex with an extra column: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want 1: %+v", len(rows), rows)
	}
	assertRowEqual(t, rows[0], want0)

	docBadBacklog := "# Rules\n\n" +
		"| Rule | Severity | Scope | Check | Backlog | Page |\n" +
		"|---|---|---|---|---|---|\n" +
		"| `package-doc` | Blocking | `glimmer/...` | `.:TestDocConformance` | maybe | [page](page.md#s) |\n"
	if _, err := ParseRuleIndex(docBadBacklog); err == nil {
		t.Errorf("ParseRuleIndex with Backlog %q: want an error, got nil", "maybe")
	}

	if _, err := ParseRuleIndex("# Rules\n\nno table here\n"); err == nil {
		t.Errorf("ParseRuleIndex on a doc with no table: want an error, got nil")
	}
}

func assertRowEqual(t *testing.T, got, want IndexRow) {
	t.Helper()
	if got.Rule != want.Rule || got.Severity != want.Severity ||
		got.Check != want.Check || got.Backlog != want.Backlog || got.Page != want.Page {
		t.Errorf("row: got %+v, want %+v", got, want)
	}
	if len(got.Scope) != len(want.Scope) {
		t.Errorf("row scope: got %v, want %v", got.Scope, want.Scope)
		return
	}
	for i := range want.Scope {
		if got.Scope[i] != want.Scope[i] {
			t.Errorf("row scope %d: got %v, want %v", i, got.Scope, want.Scope)
		}
	}
}
