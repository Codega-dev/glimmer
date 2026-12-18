package mermaid

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
)

// TestSequenceConfig_Settings: the `sequence` settings that change what is drawn
// are read from the front matter's config and from init directives, a directive
// over the front matter and a later one over an earlier, and a value that is not
// a boolean, or a setting that is not known, changes nothing.
func TestSequenceConfig_Settings(t *testing.T) {
	const body = "sequenceDiagram\n    A->>B: x\n"
	on, off := diagram.SeqSettingOn, diagram.SeqSettingOff
	for _, c := range []struct {
		name, src string
		want      diagram.SeqSettings
	}{
		{"none", body, diagram.SeqSettings{}},
		{"front matter", "---\nconfig:\n  sequence:\n    wrap: true\n    mirrorActors: false\n    showSequenceNumbers: true\n    hideUnusedParticipants: true\n---\n" + body,
			diagram.SeqSettings{Wrap: on, MirrorActors: off, ShowSequenceNumbers: on, HideUnusedParticipants: on}},
		{"front matter with other keys, comments and quotes", "---\ntitle: T\ntheme: dark\nconfig:\n  theme: base\n  # a comment\n  sequence:\n    \"wrap\": true # why\n    actorMargin: 10\n  flowchart:\n    wrap: false\n---\n" + body,
			diagram.SeqSettings{Wrap: on}},
		{"another config section is not sequence", "---\nconfig:\n  flowchart:\n    wrap: true\n---\n" + body, diagram.SeqSettings{}},
		{"deeper than sequence", "---\nconfig:\n  sequence:\n    other:\n      wrap: true\n---\n" + body, diagram.SeqSettings{}},
		{"directive", "%%{init: {\"sequence\": {\"wrap\": true, \"mirrorActors\": false}}}%%\n" + body, diagram.SeqSettings{Wrap: on, MirrorActors: off}},
		{"directive with single quotes", "%%{init: {'sequence': {'wrap': true}}}%%\n" + body, diagram.SeqSettings{Wrap: on}},
		{"initialize", "%%{initialize: {\"sequence\": {\"showSequenceNumbers\": true}}}%%\n" + body, diagram.SeqSettings{ShowSequenceNumbers: on}},
		{"config key is the diagram's own", "%%{init: {\"config\": {\"hideUnusedParticipants\": true}}}%%\n" + body, diagram.SeqSettings{HideUnusedParticipants: on}},
		{"directive over front matter", "---\nconfig:\n  sequence:\n    wrap: true\n    mirrorActors: false\n---\n%%{init: {\"sequence\": {\"wrap\": false}}}%%\n" + body,
			diagram.SeqSettings{Wrap: off, MirrorActors: off}},
		{"later directive over earlier", "%%{init: {\"sequence\": {\"wrap\": true}}}%%\n%%{init: {\"sequence\": {\"wrap\": false}}}%%\n" + body, diagram.SeqSettings{Wrap: off}},
		{"not a boolean", "%%{init: {\"sequence\": {\"wrap\": \"yes\", \"mirrorActors\": 0}}}%%\n" + body, diagram.SeqSettings{}},
		{"unknown setting", "%%{init: {\"sequence\": {\"actorMargin\": 5}, \"theme\": \"dark\"}}%%\n" + body, diagram.SeqSettings{}},
		{"not JSON", "%%{init: {sequence: wrap}}%%\n" + body, diagram.SeqSettings{}},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := mustParse(t, c.src)
			if d.Kind != diagram.KindSequence || len(d.Raw) != 0 {
				t.Fatalf("kind %s raw %q", d.Kind, rawTexts(d))
			}
			if got := d.Sequence.Settings; got != c.want {
				t.Errorf("settings %+v, want %+v", got, c.want)
			}
			if got := d.Clone().Sequence.Settings; got != c.want {
				t.Errorf("a clone has %+v", got)
			}
		})
	}
}

// TestSequenceConfig_WriterUnchanged: reading the settings changes nothing the
// writer emits: a document with the front matter and the directive writes back
// byte for byte, and an edit keeps both as written.
func TestSequenceConfig_WriterUnchanged(t *testing.T) {
	src := "---\ntitle: Flow\nconfig:\n  sequence:\n    wrap: true   # keep\n    mirrorActors: false\n---\n%%{init: {'sequence': {'showSequenceNumbers': true}}}%%\nsequenceDiagram\n    A->>B: hello\n    B-->>A: hi\n"
	d := mustParse(t, src)
	if s := d.Sequence.Settings; s.Wrap != diagram.SeqSettingOn || s.MirrorActors != diagram.SeqSettingOff || s.ShowSequenceNumbers != diagram.SeqSettingOn {
		t.Fatalf("settings %+v", s)
	}
	seqFind(d, "hello").Text.Raw = "hello there"
	out := writeAndCheck(t, d)
	if want := strings.Replace(src, "A->>B: hello", "A->>B: hello there", 1); out != want {
		t.Errorf("edit output:\n%s\nwant:\n%s", out, want)
	}
	// Written without a Source the document carries its front matter and
	// directive from the extras, as before, once and not again from the settings.
	c := d.Clone()
	c.Source = nil
	if out := (codec{}).Write(c); strings.Count(out, "wrap: true") != 1 || strings.Count(out, "showSequenceNumbers") != 1 {
		t.Errorf("canonical output: %q", out)
	}
}
