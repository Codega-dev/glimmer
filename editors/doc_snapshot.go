package editors

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
)

// A live document as one message, for someone who opens it while others are
// writing in it.
//
// Peers name the places of their edits by node ids. Two people who load the same
// file start with the same ids, but someone who has been editing holds nodes
// that no file gives anybody: a paragraph that was split, the runs a suggestion
// cut. A newcomer who loads the file and is then sent the ops of the others
// cannot follow them, and names the wrong places in return.
//
// The document as it stands would not be enough either. An op that is on its way when
// the newcomer joins, or that undoes something later on, is about text that has gone
// or moved since, and what became of that only the ops say. So a newcomer gets the
// document as it was opened and every op since, and makes the rest from that like
// everybody else.

// docSnapshotVersion goes up as opCodecVersion does; see there. 2 was the tree with
// the runs of codec 3, and 3 is the opened document with its ops.
const docSnapshotVersion = 3

// docSnapshotMost bounds what a snapshot may unpack to: 256 MB, several million ops.
const docSnapshotMost = 256 << 20

type docSnapshot struct {
	V      int               `json:"v"`
	Epoch  uint64            `json:"epoch"`
	Origin uint64            `json:"origin"`
	Meta   *string           `json:"meta,omitempty"`
	Doc    json.RawMessage   `json:"doc"`
	Ops    []json.RawMessage `json:"ops,omitempty"`
}

// DocSnapshot is the document as it was opened, node ids, pending suggestions and
// front matter included, and all that has been done to it since, packed (gzip).
//
// **On an editor without a MergeOpLog:** an error; there is nobody to send it to.
func (e *Editor) DocSnapshot() ([]byte, error) {
	l, ok := e.OpLog.(*MergeOpLog)
	if !ok || e.Doc == nil {
		return nil, errors.New("editors: DocSnapshot needs a shared document")
	}
	base := e.Doc
	if l.state != nil {
		base = l.checkpoints[0].state.doc
	}
	doc, err := json.Marshal(encodeNode(base))
	if err != nil {
		return nil, err
	}
	s := docSnapshot{V: docSnapshotVersion, Epoch: l.epoch, Origin: l.Origin(), Doc: doc}
	if m := MetaOf(base); m != nil {
		block := m.Block()
		s.Meta = &block
	}
	for _, e := range l.ops {
		data, err := MarshalOp(e.op)
		if err != nil {
			return nil, err
		}
		s.Ops = append(s.Ops, data)
	}
	var out bytes.Buffer
	z := gzip.NewWriter(&out)
	if err := json.NewEncoder(z).Encode(s); err != nil {
		return nil, err
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// SourceAt is the text as it would be with no more than the ops in the version vector
// vv, of those that are here: what this editor and somebody who had vv both have.
//
// **On an editor without a MergeOpLog:** the text as it is.
func (e *Editor) SourceAt(vv map[string]uint64) string {
	l, ok := e.OpLog.(*MergeOpLog)
	if !ok || l.state == nil {
		return e.Source()
	}
	var ops []Op
	for _, e := range l.ops {
		if e.op.LTS() <= vv[e.op.Author()] {
			ops = append(ops, e.op)
		}
	}
	if len(ops) == len(l.ops) {
		return e.Source()
	}
	doc := l.checkpoints[0].state.doc.Clone()
	then := NewMergeOpLog(doc)
	then.origin = l.Origin()
	then.Converge(ops)
	return e.Flavor.Serialize(doc)
}

// AdoptSnapshot takes a peer's document in place of the one loaded here, so that ops
// from here on mean the same to both. Ops that have come in and that the peer had
// not seen are applied as well: those of the peer's document, that is, whichever this
// editor had until now.
//
// The caret, the comments and the saved baseline stay: what the peer has and the
// file does not is unsaved here too. When the document is the peer's already
// (MergeOpLog.Origin), this only adds the ops that were missing. When it is another,
// what was edited in it goes, and the undo steps with it: a host that lets somebody
// write before they have joined keeps the text and brings it back with ApplyIncoming.
// Suggestions that the peer has never heard of come along, and go out to everybody.
//
// **On a snapshot of another version:** ErrOtherVersion.
// **Requires:** the two documents came from the same saved text.
// **On error:** nothing changed.
func (e *Editor) AdoptSnapshot(data []byte, resolveEmbed func(kind string, attrs map[string]any) EmbedRenderer) error {
	l, ok := e.OpLog.(*MergeOpLog)
	if !ok {
		return errors.New("editors: AdoptSnapshot needs a shared document")
	}
	s, doc, ops, err := e.readSnapshot(data, resolveEmbed)
	if err != nil {
		return err
	}
	threads := newExtractor(e.Doc, e.heldReview).threads(e.Comments)
	anchor, focus := caretSpot(e.Doc.Children(), e.Selection.Anchor), caretSpot(e.Doc.Children(), e.Selection.Focus)
	meta, seen := e.metaState(), l.snapshotVV()
	other := l.Origin() != s.Origin
	var brought, opened []ReviewSuggestion
	if other {
		pending := func(doc Node) []ReviewSuggestion {
			return ExtractReview(doc, nil, Review{Suggestions: e.heldReview.Suggestions}).Suggestions
		}
		brought, opened = pending(e.Doc), pending(e.Doc)
		if l.state != nil {
			opened = pending(l.checkpoints[0].state.doc)
		}
		received := l.aside
		for _, e := range l.ops {
			received = append(received, e.op)
		}
		ops = append(append(ops, received...), l.held...)
		e.Doc = doc
		l.SetDoc(doc)
		l.begin()
		l.origin = s.Origin // as the peer worked it out: attributes may read differently here
		e.synced = syncedNodes{}
		e.History = NewEditorHistory()
	}
	l.AdoptEpoch(s.Epoch)
	l.Converge(ops)
	if other {
		blocks := e.Doc.Children()
		e.Selection = Range{Anchor: e.landCaret(Position{}, anchor, nil, blocks), Focus: e.landCaret(Position{}, focus, nil, blocks)}
		l.aside = nil // it was for the document that is gone
	} else {
		e.Selection = Range{Anchor: l.follow(e.Selection.Anchor, seen), Focus: l.follow(e.Selection.Focus, seen)}
	}
	if len(threads) > 0 {
		held := e.heldReview
		held.Comments = e.syncThreads(Review{Comments: threads, Removed: held.Removed}, nil, func(a ReviewAnchor) ReviewAnchor { return a }, true)
		e.heldReview = held
	}
	if len(brought) > 0 {
		e.bring(brought, opened, s)
	}
	e.refreshAfterMutation()
	if e.metaState() != meta {
		e.metaChanged.Publish(struct{}{})
	}
	return nil
}

// bring puts the suggestions that were in this editor, and that the peers whose
// document s is now have never heard of or know an older version of, into it. One that
// they have heard of and that is no more they have settled. When one was changed both
// here, since opened, and there, both versions stay, as two suggestions. For one that
// was made here nobody knows what the others opened: the version that has all of the
// other in it is the later one. The same goes for one that was not changed here.
func (e *Editor) bring(mine, opened []ReviewSuggestion, s docSnapshot) {
	was := map[string]string{}
	for _, o := range opened {
		was[o.ID] = suggestedText(o)
	}
	heard := func(id string) bool {
		name, _ := json.Marshal(id)
		return bytes.Contains(s.Doc, name) || slices.ContainsFunc(s.Ops, func(op json.RawMessage) bool { return bytes.Contains(op, name) })
	}
	want, news := e.SavePoint().Review, false
	for _, m := range mine {
		text, opened := was[m.ID]
		changed := opened && text != suggestedText(m)
		switch at := slices.IndexFunc(want.Suggestions, func(w ReviewSuggestion) bool { return w.ID == m.ID }); {
		case at >= 0 && suggestedText(want.Suggestions[at]) == suggestedText(m):
		case at >= 0 && !changed && withinText(m.Text, want.Suggestions[at].Text):
		case at >= 0 && !changed && (withinText(want.Suggestions[at].Text, m.Text) || m.Updated > want.Suggestions[at].Updated),
			at >= 0 && changed && suggestedText(want.Suggestions[at]) == text:
			want.Suggestions[at], news = m, true
		case at >= 0 && (changed || !opened), at < 0 && changed:
			m.ID = newReviewID("s")
			want.Suggestions, news = append(want.Suggestions, m), true
		case at < 0 && !heard(m.ID):
			want.Suggestions, news = append(want.Suggestions, m), true
		}
	}
	if news {
		e.SyncReview(want)
	}
}

// suggestedText is what a suggestion says, for telling two versions of it apart.
func suggestedText(s ReviewSuggestion) string {
	data, _ := json.Marshal([]any{s.Kind, s.Text, s.Runs, s.New})
	return string(data)
}

// withinText reports whether all of part is in text, in that order.
func withinText(part, text string) bool {
	rest := []rune(part)
	for _, r := range text {
		if len(rest) > 0 && rest[0] == r {
			rest = rest[1:]
		}
	}
	return len(rest) == 0
}

func (e *Editor) readSnapshot(data []byte, resolveEmbed func(kind string, attrs map[string]any) EmbedRenderer) (s docSnapshot, doc *DocNode, ops []Op, err error) {
	fail := func(err error) (docSnapshot, *DocNode, []Op, error) {
		return docSnapshot{}, nil, nil, fmt.Errorf("editors: snapshot: %w", err)
	}
	if bytes.HasPrefix(data, []byte("{")) {
		return fail(fmt.Errorf("%w (its snapshot is not packed, as before version 3)", ErrOtherVersion))
	}
	z, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return fail(err)
	}
	if err := json.NewDecoder(io.LimitReader(z, docSnapshotMost)).Decode(&s); err != nil {
		return fail(err)
	}
	if s.V != docSnapshotVersion {
		return fail(fmt.Errorf("%w (its snapshot is version %d, these are %d)", ErrOtherVersion, s.V, docSnapshotVersion))
	}
	var raw any
	if err := json.Unmarshal(s.Doc, &raw); err != nil {
		return fail(err)
	}
	n, err := decodeNode(raw, e.Flavor, resolveEmbed)
	if err != nil {
		return fail(err)
	}
	doc, ok := n.(*DocNode)
	if !ok || s.Origin == 0 {
		return fail(errors.New("no document"))
	}
	ids := map[string]bool{}
	walkNodes(doc, func(n Node) bool {
		if ids[n.NodeID()] {
			err = fmt.Errorf("two nodes %q", n.NodeID())
		}
		ids[n.NodeID()] = true
		for _, k := range n.Children() {
			if !fits(n, k) {
				err = fmt.Errorf("a %s in a %s", k.Type(), n.Type())
			}
		}
		return err == nil
	})
	if err != nil {
		return fail(err)
	}
	if s.Meta != nil {
		m, body := ParseFrontMatter(*s.Meta)
		if m == nil || body != "" {
			return fail(errors.New("the front matter cannot be read"))
		}
		doc.SetMeta(m)
	}
	for _, d := range s.Ops {
		op, err := UnmarshalOp(d, e.Flavor, resolveEmbed)
		if err != nil {
			return fail(err)
		}
		ops = append(ops, op)
	}
	return s, doc, ops, nil
}

// SavedSource is the text that counts as saved (MarkSavedAs).
func (e *Editor) SavedSource() string { return e.savedBaseline }
