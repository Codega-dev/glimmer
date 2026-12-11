package conformance

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Severity says how a finding weighs against the gate.
type Severity int

const (
	// Blocking fails the gate.
	Blocking Severity = iota
	// Advisory is reported but never fails the gate.
	Advisory
)

// String returns the lower-case name of the severity.
func (s Severity) String() string {
	switch s {
	case Blocking:
		return "blocking"
	case Advisory:
		return "advisory"
	}
	return "unknown"
}

// Tier says whose code a file belongs to.
type Tier int

const (
	// Framework is the framework's own code.
	Framework Tier = iota
	// Consumer is a consumer's code.
	Consumer
)

// String returns the lower-case name of the tier.
func (t Tier) String() string {
	switch t {
	case Framework:
		return "framework"
	case Consumer:
		return "consumer"
	}
	return "unknown"
}

// Root is one directory tree the scan walks.
type Root struct {
	// Dir is the directory to walk.
	Dir string
	// RepoRoot is the repository root the walk belongs to; a SourceFile's
	// Key is its file's path relative to RepoRoot, in slash form.
	RepoRoot string
	// Repo is a free label used only in messages.
	Repo string
	// Tier says whether the tree holds framework code or consumer code.
	Tier Tier
}

// Finding is one violation a rule reports.
type Finding struct {
	// File is the path the finding is about, in slash form relative to the
	// root's RepoRoot.
	File string
	// Line is the 1-based line the finding is about; 0 when no line applies.
	Line int
	// Rule is the name of the rule that reported the finding.
	Rule string
	// Severity says how the finding weighs against the gate.
	Severity Severity
	// Message explains the finding.
	Message string
}

// Config is what a scan runs over.
type Config struct {
	// Roots are the directory trees to walk.
	Roots []Root
	// Exemptions maps a rule name to the keys — file paths in slash form —
	// that the rule does not report.
	Exemptions map[string][]string
	// Enabled maps a rule name to whether it runs; a nil map, or a name
	// absent from the map, means the rule is on.
	Enabled map[string]bool
}

// Rule is one named check over a Config.
type Rule struct {
	// Name identifies the rule; Config.Enabled and Config.Exemptions key
	// on it.
	Name string
	// Severity is stamped on every finding the rule reports.
	Severity Severity
	// Check runs the rule and returns its findings.
	Check func(Config) []Finding
}

// RuleScan names the pseudo-rule that reports walk, read and parse errors.
const RuleScan = "scan"

// Run runs each rule for which cfg.RuleEnabled(rule.Name) is true, in the
// order given, and returns the findings sorted by file, then line, then rule.
func Run(cfg Config, rules []Rule) []Finding {
	var findings []Finding
	for _, rule := range rules {
		if !cfg.RuleEnabled(rule.Name) {
			continue
		}
		findings = append(findings, rule.Check(cfg)...)
	}
	sort.SliceStable(findings, func(i, j int) bool {
		a, b := findings[i], findings[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Rule < b.Rule
	})
	return findings
}

// BlockingFindings returns the findings whose severity is Blocking.
func BlockingFindings(findings []Finding) []Finding {
	var out []Finding
	for _, f := range findings {
		if f.Severity == Blocking {
			out = append(out, f)
		}
	}
	return out
}

// Exempt reports whether key is exempted for rule.
func (c Config) Exempt(rule, key string) bool {
	for _, k := range c.Exemptions[rule] {
		if k == key {
			return true
		}
	}
	return false
}

// RuleEnabled reports whether rule runs: a nil Enabled map, or a name absent
// from it, means on.
func (c Config) RuleEnabled(rule string) bool {
	if c.Enabled == nil {
		return true
	}
	on, ok := c.Enabled[rule]
	return !ok || on
}

// WithoutExemptions returns a copy of cfg carrying no exemptions. It never
// mutates cfg's map.
func (c Config) WithoutExemptions() Config {
	c.Exemptions = nil
	return c
}

// WithoutOneExemption returns a copy of cfg with one exemption removed. It
// never mutates cfg's map.
func (c Config) WithoutOneExemption(rule, key string) Config {
	keys := c.Exemptions[rule]
	found := false
	kept := make([]string, 0, len(keys))
	for _, k := range keys {
		if k == key {
			found = true
			continue
		}
		kept = append(kept, k)
	}
	if !found {
		return c
	}
	exemptions := make(map[string][]string, len(c.Exemptions))
	for r, ks := range c.Exemptions {
		exemptions[r] = ks
	}
	if len(kept) == 0 {
		delete(exemptions, rule)
	} else {
		exemptions[rule] = kept
	}
	c.Exemptions = exemptions
	return c
}

// StaleExemptions returns the exemption entries that no longer do any work,
// sorted: an entry whose file does not exist, and an entry whose removal
// adds no finding (the rule fires the same without it). An entry that still
// excuses a finding is not reported.
func StaleExemptions(cfg Config, rules []Rule) []string {
	var stale []string
	seen := map[string]bool{}
	report := func(entry string) {
		if seen[entry] {
			return
		}
		seen[entry] = true
		stale = append(stale, entry)
	}
	for _, rule := range rules {
		if !cfg.RuleEnabled(rule.Name) {
			continue
		}
		for _, key := range cfg.Exemptions[rule.Name] {
			if strings.HasSuffix(key, ".go") && !strings.Contains(key, "#") {
				if !exemptionPathExists(cfg, key) {
					report(fmt.Sprintf("%s: %s (missing file)", rule.Name, key))
					continue
				}
			}
			with := rule.Check(cfg)
			without := rule.Check(cfg.WithoutOneExemption(rule.Name, key))
			if !addsFinding(with, without) {
				report(fmt.Sprintf("%s: %s (no longer fires)", rule.Name, key))
			}
		}
	}
	sort.Strings(stale)
	return stale
}

// exemptionPathExists reports whether any root's repository holds the
// exemption's path.
func exemptionPathExists(cfg Config, key string) bool {
	for _, root := range cfg.Roots {
		candidate := key
		if root.RepoRoot != "" {
			candidate = filepath.Join(root.RepoRoot, filepath.FromSlash(key))
		}
		if _, err := os.Stat(candidate); err == nil {
			return true
		}
	}
	return false
}

// addsFinding reports whether after carries a finding that before does not.
func addsFinding(before, after []Finding) bool {
	for _, f := range after {
		found := false
		for _, g := range before {
			if f == g {
				found = true
				break
			}
		}
		if !found {
			return true
		}
	}
	return false
}
