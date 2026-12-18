package mermaid

import (
	"github.com/ricochet2200/glimmer/diagram"
)

// readSeqSettings reads the `sequence` settings that change what is drawn,
// through the one reader every kind uses (frameConfig): the front matter's
// `config:` block, then the `%%{init}%%` directives in order, as Mermaid layers
// them (a directive overrides the front matter, a later directive an earlier
// one).
//
// **Ensures:** the result holds only what the text sets; a value that is not a
// boolean is ignored, as is a setting this reader does not know. The text is
// never changed: the front matter and the directives are kept as written for
// the writer.
func readSeqSettings(f *frame) diagram.SeqSettings {
	var st diagram.SeqSettings
	for key, val := range cfgMap(frameConfig(f, "sequence"), "sequence") {
		applySeqSetting(&st, key, val)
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
