package mermaid

import (
	"reflect"
	"testing"
)

// TestSettings_OneReaderForEveryKind: the same setting, written the same way,
// reads the same under every diagram kind. Each case is a template whose %S is
// the kind's own section name; the section reached is compared with the one
// the pie chart reads, so a second reader that drifts (a flow mapping, a
// comment, the `config` key rule) fails here.
func TestSettings_OneReaderForEveryKind(t *testing.T) {
	kinds := []struct{ typ, section, header string }{
		{"pie", "pie", "pie\n"},
		{"xychart", "xyChart", "xychart-beta\n"},
		{"sankey", "sankey", "sankey-beta\n"},
		{"sequence", "sequence", "sequenceDiagram\n"},
	}
	cases := []struct {
		name, tmpl string
		// viaConfig is true where the setting arrives under the directive's
		// `config` key, which Mermaid files under the diagram's type id, not
		// its section name.
		viaConfig bool
	}{
		{"block mapping", "---\nconfig:\n  %S:\n    a: true\n    b: 0.5 # why\n    c: 'x'\n---\n", false},
		{"flow mapping", "---\nconfig:\n  %S: {a: true, b: 0.5, c: \"x\"}\n---\n", false},
		{"directive", "%%{init: {\"%S\": {\"a\": true, \"b\": 0.5, \"c\": \"x\"}}}%%\n", false},
		{"directive, single quotes", "%%{init: {'%S': {'a': true, 'b': 0.5, 'c': 'x'}}}%%\n", false},
		{"directive over front matter", "---\nconfig:\n  %S:\n    a: false\n    b: 0.5\n    c: 'x'\n---\n%%{init: {\"%S\": {\"a\": true}}}%%\n", false},
		{"later directive over earlier", "%%{init: {\"%S\": {\"a\": false, \"b\": 0.5, \"c\": \"x\"}}}%%\n%%{initialize: {\"%S\": {\"a\": true}}}%%\n", false},
		{"config key", "%%{init: {\"config\": {\"a\": true, \"b\": 0.5, \"c\": \"x\"}}}%%\n", true},
	}
	want := map[string]any{"a": true, "b": 0.5, "c": "x"}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for _, k := range kinds {
				src := expandSection(c.tmpl, k.section) + k.header
				f := newFrame(src)
				cfg := frameConfig(f, k.typ)
				got := cfgMap(cfg, k.section)
				if c.viaConfig {
					// The directive's `config` is the diagram's own section,
					// under its type id.
					got = cfgMap(cfg, k.typ)
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("%s: read %v, want %v", k.typ, got, want)
				}
			}
		})
	}
}

// expandSection fills every %S of tmpl with section.
func expandSection(tmpl, section string) string {
	out := ""
	for i := 0; i < len(tmpl); i++ {
		if tmpl[i] == '%' && i+1 < len(tmpl) && tmpl[i+1] == 'S' {
			out += section
			i++
			continue
		}
		out += string(tmpl[i])
	}
	return out
}
