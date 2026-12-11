package inputs

import "github.com/ricochet2200/glimmer/undo"

// opSetText is a single TextInput state transition. Apply sets the
// target's (Text, caretPos, selAnchor, scrollLine) to the captured
// values; Inverse snapshots the target's current state into a fresh
// opSetText so undoing reverses the change.
//
// Local-only Op: nothing outside this package constructs one. The
// only caller is replaceSelection (and its coalescer, runStart).
type opSetText struct {
	target     *TextInput
	text       string
	caret      int
	anchor     int
	scrollLine int
}

func (o *opSetText) Apply(_ any) error {
	o.target.text = o.text
	o.target.caretPos = o.caret
	o.target.selAnchor = o.anchor
	o.target.scrollLine = o.scrollLine
	o.target.caretBlink = 0
	o.target.syncRevealToggle()
	o.target.clampScrollLine()
	o.target.Repaint()
	o.target.changed.Publish(o.target.text)
	return nil
}

func (o *opSetText) Inverse(_ any) undo.Op {
	return &opSetText{
		target:     o.target,
		text:       o.target.text,
		caret:      o.target.caretPos,
		anchor:     o.target.selAnchor,
		scrollLine: o.target.scrollLine,
	}
}

func (o *opSetText) Label() string { return "Edit text" }

// breakCoalesce forces the next replaceSelection to push a fresh undo
// entry rather than coalescing into the prior typing run. Called on
// caret jumps (arrow keys, mouse click, Home/End), selection changes,
// focus loss, paste, cut, and explicit SetText calls — any boundary
// where the user's "typing run" should logically end.
func (t *TextInput) breakCoalesce() {
	t.runActive = false
}
