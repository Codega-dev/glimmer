package diagram

import "testing"

func TestSourceCheck_Gaps(t *testing.T) {
	ok := &Source{Text: "ab\ncd", Stmts: []Stmt{{Start: 0, End: 3}, {Start: 3, End: 5}}}
	if err := ok.Check(); err != nil {
		t.Fatalf("covering source: %v", err)
	}
	if err := (&Source{}).Check(); err != nil {
		t.Errorf("empty source: %v", err)
	}
	if err := (*Source)(nil).Check(); err != nil {
		t.Errorf("nil source: %v", err)
	}
	for name, s := range map[string]*Source{
		"leading gap":    {Text: "abcd", Stmts: []Stmt{{Start: 1, End: 4}}},
		"middle gap":     {Text: "abcd", Stmts: []Stmt{{Start: 0, End: 1}, {Start: 2, End: 4}}},
		"overlap":        {Text: "abcd", Stmts: []Stmt{{Start: 0, End: 3}, {Start: 2, End: 4}}},
		"trailing gap":   {Text: "abcd", Stmts: []Stmt{{Start: 0, End: 3}}},
		"past the end":   {Text: "ab", Stmts: []Stmt{{Start: 0, End: 3}}},
		"empty span":     {Text: "ab", Stmts: []Stmt{{Start: 0, End: 0}, {Start: 0, End: 2}}},
		"text, no stmts": {Text: "ab"},
	} {
		if s.Check() == nil {
			t.Errorf("%s: Check accepted it", name)
		}
	}
}
