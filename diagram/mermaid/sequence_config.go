package mermaid

import (
	"encoding/json"
	"regexp"
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

// readSeqSettings reads the `sequence` settings that change what is drawn: from
// the front matter's `config:` block, then from the `%%{init}%%` directives in
// order, as Mermaid layers them (a directive overrides the front matter, a later
// directive an earlier one).
//
// **Ensures:** the result holds only what the text sets; a value that is not a
// boolean is ignored, as is a setting this reader does not know. The text is
// never changed: the front matter and the directives are kept as written for
// the writer.
func readSeqSettings(f *frame) diagram.SeqSettings {
	var st diagram.SeqSettings
	if f.hasFrontmatter {
		for key, val := range frontMatterSequence(f.frontmatter) {
			applySeqSetting(&st, key, val)
		}
	}
	for _, in := range f.inits {
		for key, val := range directiveSequence(in) {
			applySeqSetting(&st, key, val)
		}
	}
	return st
}

// applySeqSetting sets the field key names when val is a boolean.
func applySeqSetting(st *diagram.SeqSettings, key string, val any) {
	b, ok := val.(bool)
	if !ok {
		return
	}
	v := diagram.SeqSettingOff
	if b {
		v = diagram.SeqSettingOn
	}
	switch key {
	case "wrap":
		st.Wrap = v
	case "mirrorActors":
		st.MirrorActors = v
	case "showSequenceNumbers":
		st.ShowSequenceNumbers = v
	case "hideUnusedParticipants":
		st.HideUnusedParticipants = v
	}
}

// frontMatterSequence is the scalar entries of `config: sequence:` in the front
// matter's YAML, which is read by indentation as far as this one nested
// mapping needs: it is not a YAML parser, and a flow mapping (`sequence: {..}`)
// is not read.
func frontMatterSequence(body string) map[string]any {
	type level struct {
		key    string
		indent int
	}
	var stack []level
	out := map[string]any{}
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimRight(line, "\r \t")
		trim := strings.TrimLeft(line, " \t")
		if trim == "" || strings.HasPrefix(trim, "#") {
			continue
		}
		indent := len(line) - len(trim)
		key, rest, ok := strings.Cut(trim, ":")
		if !ok {
			continue
		}
		key = strings.Trim(strings.TrimSpace(key), `"'`)
		for len(stack) > 0 && stack[len(stack)-1].indent >= indent {
			stack = stack[:len(stack)-1]
		}
		if i := strings.Index(rest, " #"); i >= 0 {
			rest = rest[:i]
		}
		rest = strings.TrimSpace(rest)
		if rest == "" {
			stack = append(stack, level{key, indent})
			continue
		}
		if len(stack) == 2 && stack[0].key == "config" && stack[1].key == "sequence" {
			switch strings.ToLower(rest) {
			case "true":
				out[key] = true
			case "false":
				out[key] = false
			}
		}
	}
	return out
}

var initDirectiveRe = regexp.MustCompile(`(?s)^(?:init|initialize)\s*:\s*(.*)$`)

// directiveSequence is the entries of the `sequence` object of one `%%{init}%%`
// directive, or of its `config` object, which Mermaid files under the diagram's
// own type. The arguments are JSON read after Mermaid's one repair, single
// quotes to double.
func directiveSequence(directive string) map[string]any {
	d := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(directive), "%%{"), "}%%"))
	m := initDirectiveRe.FindStringSubmatch(d)
	if m == nil {
		return nil
	}
	var args map[string]any
	if err := json.Unmarshal([]byte(strings.ReplaceAll(m[1], "'", `"`)), &args); err != nil {
		return nil
	}
	seq, _ := args["sequence"].(map[string]any)
	if cfg, ok := args["config"].(map[string]any); ok {
		seq = cfg
	}
	return seq
}
