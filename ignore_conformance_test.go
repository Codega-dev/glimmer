package glimmer_test

import (
	"sort"
	"strconv"
	"strings"
	"testing"
)

// garnishRules are the rule names garnish's conformance scan reads in
// glimmer's widget packages. They belong to garnish's scan (mentionsRule in
// garnish's conformance/scan.go matches them by name), not to glimmer's rules
// index, and they keep exactly these names so garnish's suppression keeps
// working.
var garnishRules = []string{"custom-spacing", "magic-geometry"}

// ignoreBudget is the most directives one rule may carry in the tree. It
// equals today's count and only goes down: a new exception needs the finding
// fixed or an existing directive removed first.
var ignoreBudget = map[string]int{
	"custom-spacing": 30,
	"magic-geometry": 2,
}

// TestIgnoreDirectivesHaveReasonAndBudget requires every `conformance:ignore`
// directive in the tree to read `conformance:ignore <rule-name> -- <reason>`
// with a known rule name and a non-empty reason, and the count per rule to be
// at most its budget in ignoreBudget.
func TestIgnoreDirectivesHaveReasonAndBudget(t *testing.T) {
	known := knownIgnoreRules(t)
	counts := map[string]int{}
	for _, tf := range trackedGoFiles(t) {
		skipped := false
		for _, dir := range slashAncestors(tf.Path) {
			base := trackedBaseDir(dir)
			if strings.HasPrefix(base, ".") || strings.HasPrefix(base, "_") ||
				base == "testdata" || base == "vendor" || base == "node_modules" {
				skipped = true
				break
			}
		}
		if skipped {
			continue
		}
		directives, bad := ignoreDirectivesOf(tf.Fset, tf.AST)
		for _, b := range bad {
			t.Errorf("%s: %s", tf.Path, b)
		}
		for _, list := range directives {
			for _, d := range list {
				if !known[d.Rule] {
					t.Errorf("%s:%d: unknown rule %q: name a rule in docs/kb/conformance/rules.md, or one of garnish's (%s)",
						tf.Path, d.Line, d.Rule, strings.Join(garnishRules, ", "))
				}
				counts[d.Rule]++
			}
		}
	}
	for rule, n := range counts {
		if problems := checkIgnoreBudgets(map[string]int{rule: n}, ignoreBudget); len(problems) > 0 {
			t.Errorf("%s", problems[0])
		}
	}
	for rule, budget := range ignoreBudget {
		if counts[rule] == 0 && budget != 0 {
			t.Errorf("rule %q has no directives, budget is %d: remove the budget", rule, budget)
		}
	}
}

// TestIgnoreDirectiveParsing is the self-test of parseIgnoreDirective: it
// accepts the full form and rejects a directive without a rule name, without a
// reason, or without the `--`.
func TestIgnoreDirectiveParsing(t *testing.T) {
	cases := []struct {
		text   string
		rule   string
		reason string
		ok     bool
		bad    bool
	}{
		{text: "// conformance:ignore custom-spacing -- hairline by design", rule: "custom-spacing", reason: "hairline by design", ok: true},
		{text: "// conformance:ignore scaled-text -- fixture", rule: "scaled-text", reason: "fixture", ok: true},
		{text: "// conformance:ignore scaled-text", ok: true, bad: true},
		{text: "// conformance:ignore scaled-text --", ok: true, bad: true},
		{text: "// conformance:ignore -- a reason", ok: true, bad: true},
		{text: "// conformance:ignore a b -- two words", ok: true, bad: true},
		{text: "// not a directive"},
		{text: "// conformance:ignored"},
	}
	for _, tc := range cases {
		d, ok, err := parseIgnoreDirective(tc.text)
		if ok != tc.ok || (err != nil) != tc.bad {
			t.Errorf("parseIgnoreDirective(%q) = ok=%v err=%v, want ok=%v bad=%v", tc.text, ok, err, tc.ok, tc.bad)
			continue
		}
		if !ok || err != nil {
			continue
		}
		if d.Rule != tc.rule || d.Reason != tc.reason {
			t.Errorf("parseIgnoreDirective(%q) = %q/%q, want %q/%q", tc.text, d.Rule, d.Reason, tc.rule, tc.reason)
		}
	}
}

// TestIgnoreBudgetFailsAboveAndBelow is the self-test of the budget check: it
// fails a count above the budget and reports a count below it.
func TestIgnoreBudgetFailsAboveAndBelow(t *testing.T) {
	budget := map[string]int{"custom-spacing": 30}
	if problems := checkIgnoreBudgets(map[string]int{"custom-spacing": 31}, budget); len(problems) == 0 || !strings.Contains(problems[0], "budget is 30") {
		t.Errorf("count above budget: problems = %v, want one naming the budget", problems)
	}
	if problems := checkIgnoreBudgets(map[string]int{"custom-spacing": 29}, budget); len(problems) == 0 || !strings.Contains(problems[0], "lower the budget to 29") {
		t.Errorf("count below budget: problems = %v, want one saying to lower the budget", problems)
	}
	if problems := checkIgnoreBudgets(map[string]int{"custom-spacing": 30}, budget); len(problems) != 0 {
		t.Errorf("count at budget: problems = %v, want none", problems)
	}
}

// checkIgnoreBudgets compares per-rule directive counts with their budgets.
func checkIgnoreBudgets(counts, budget map[string]int) []string {
	var problems []string
	rules := make([]string, 0, len(counts))
	for rule := range counts {
		rules = append(rules, rule)
	}
	sort.Strings(rules)
	for _, rule := range rules {
		n := counts[rule]
		b, ok := budget[rule]
		switch {
		case !ok:
			problems = append(problems, rule+": no budget: add a budget equal to today's count")
		case n > b:
			problems = append(problems, rule+": "+strconv.Itoa(n)+" directives, budget is "+strconv.Itoa(b))
		case n < b:
			problems = append(problems, rule+": "+strconv.Itoa(n)+" directives, lower the budget to "+strconv.Itoa(n))
		}
	}
	return problems
}

// knownIgnoreRules returns the rule names a directive may name: every rule in
// glimmer's rules index (gateRules) plus garnish's rules.
func knownIgnoreRules(t *testing.T) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	for _, r := range gateRules {
		out[r.Name] = true
	}
	for _, r := range garnishRules {
		out[r] = true
	}
	return out
}
