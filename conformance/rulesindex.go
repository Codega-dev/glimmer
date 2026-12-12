package conformance

import (
	"fmt"
	"strings"
)

// IndexRow is one row of a rule index table.
type IndexRow struct {
	// Rule is the rule's name.
	Rule string
	// Severity is the severity as written in the table.
	Severity string
	// Scope holds the table's scope patterns.
	Scope []string
	// Check is the gate test the rule is checked by, as written.
	Check string
	// Backlog is the table's backlog cell: "listed" or "empty".
	Backlog string
	// Page is the table's page cell, as written.
	Page string
}

// ParseRuleIndex parses the rule index table out of doc: the first markdown
// table whose header names all of Rule, Severity, Scope, Check, Backlog and
// Page. Extra columns are ignored. It fails when doc holds no such table,
// when a row is too short, or when a Backlog cell is neither "listed" nor
// "empty".
func ParseRuleIndex(doc string) ([]IndexRow, error) {
	lines := strings.Split(doc, "\n")
	header := -1
	cols := map[string]int{}
	for i, line := range lines {
		if !strings.HasPrefix(strings.TrimSpace(line), "|") {
			continue
		}
		cells := tableRowCells(line)
		found := true
		for _, want := range []string{"Rule", "Severity", "Scope", "Check", "Backlog", "Page"} {
			idx := -1
			for c, name := range cells {
				if name == want {
					idx = c
					break
				}
			}
			if idx < 0 {
				found = false
				break
			}
			cols[want] = idx
		}
		if found {
			header = i
			break
		}
	}
	if header < 0 {
		return nil, fmt.Errorf("no rule index table found")
	}
	width := 0
	for _, idx := range cols {
		if idx+1 > width {
			width = idx + 1
		}
	}
	var rows []IndexRow
	for i := header + 1; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(line, "|") {
			break
		}
		cells := tableRowCells(lines[i])
		if isTableSeparator(cells) {
			continue
		}
		if len(cells) < width {
			return nil, fmt.Errorf("rule index row %d has %d cells, want at least %d", i+1, len(cells), width)
		}
		row, err := parseIndexRow(cells, cols)
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// parseIndexRow builds one IndexRow from a table row's cells.
func parseIndexRow(cells []string, cols map[string]int) (IndexRow, error) {
	cell := func(name string) string {
		if idx := cols[name]; idx < len(cells) {
			return cells[idx]
		}
		return ""
	}
	rule := unbacktick(cell("Rule"))
	if rule == "" {
		return IndexRow{}, fmt.Errorf("rule index row %q names no rule", strings.Join(cells, "|"))
	}
	backlog := strings.TrimSpace(cell("Backlog"))
	if backlog != "listed" && backlog != "empty" {
		return IndexRow{}, fmt.Errorf("rule %s: Backlog is %q, want \"listed\" or \"empty\"", rule, backlog)
	}
	var scope []string
	for _, part := range strings.Split(cell("Scope"), ",") {
		part = strings.TrimSpace(strings.Trim(strings.TrimSpace(part), "`"))
		if part != "" {
			scope = append(scope, part)
		}
	}
	return IndexRow{
		Rule:     rule,
		Severity: strings.TrimSpace(cell("Severity")),
		Scope:    scope,
		Check:    unbacktick(cell("Check")),
		Backlog:  backlog,
		Page:     strings.TrimSpace(cell("Page")),
	}, nil
}

// tableRowCells splits a markdown table row into trimmed cells.
func tableRowCells(line string) []string {
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "|")
	line = strings.TrimSuffix(line, "|")
	cells := strings.Split(line, "|")
	for i, c := range cells {
		cells[i] = strings.TrimSpace(c)
	}
	return cells
}

// isTableSeparator reports whether the cells are the header's |---|---| row.
func isTableSeparator(cells []string) bool {
	for _, c := range cells {
		if c == "" {
			return false
		}
		for _, r := range c {
			if r != '-' && r != ':' {
				return false
			}
		}
	}
	return true
}

// unbacktick strips surrounding backticks and spaces from a table cell.
func unbacktick(cell string) string {
	return strings.TrimSpace(strings.Trim(strings.TrimSpace(cell), "`"))
}
