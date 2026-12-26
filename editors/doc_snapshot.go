package editors

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
)

// A live document as one message, for someone who opens it while others are
// writing in it.
//
// Peers name the places of their edits by node ids. Two people who load the same
// file start with the same ids, but someone who has been editing holds nodes
// that no file gives anybody: a paragraph that was split, the runs a suggestion
// cut. A newcomer who loads the file and is then sent the ops of the others
// cannot follow them, and names the wrong places in return. So a newcomer takes
// the tree of somebody who is there.

// docSnapshotVersion goes up as opCodecVersion does; see there.
const docSnapshotVersion = 2

type docSnapshot struct {
	V     int               `json:"v"`
	Epoch uint64            `json:"epoch"`
	VV    map[string]uint64 `json:"vv"`
	Meta  *string           `json:"meta,omitempty"`
	Doc   json.RawMessage   `json:"doc"`
}

// DocSnapshot is the document as it stands, node ids, pending suggestions and
// front matter included, with the epoch and version vector of the merge log.
//
// **On an editor without a MergeOpLog:** an error; there is nobody to send it to.
func (e *Editor) DocSnapshot() ([]byte, error) {
	l, ok := e.OpLog.(*MergeOpLog)
	if !ok || e.Doc == nil {
		return nil, errors.New("editors: DocSnapshot needs a shared document")
	}
	doc, err := json.Marshal(encodeNode(e.Doc))
	if err != nil {
		return nil, err
	}
	s := docSnapshot{V: docSnapshotVersion, Epoch: l.epoch, VV: l.snapshotVV(), Doc: doc}
	if m := MetaOf(e.Doc); m != nil {
		block := m.Block()
		s.Meta = &block
	}
	return json.Marshal(s)
}

// AdoptSnapshot takes a peer's document in place of the one just loaded, with
// its epoch and version vector, so that ops from here on mean the same to both.
// The caret, the comments and the saved baseline stay: what the peer has and the
// file does not is unsaved here too. Ops received since this document was loaded
// that the peer had not seen are applied again.
//
// **Requires:** nothing has been edited here since the document was loaded, and
// the peer's document came from the same saved text.
// **On a snapshot of another version:** ErrOtherVersion.
// **On error:** nothing changed.
func (e *Editor) AdoptSnapshot(data []byte, resolveEmbed func(kind string, attrs map[string]any) EmbedRenderer) error {
	l, ok := e.OpLog.(*MergeOpLog)
	if !ok {
		return errors.New("editors: AdoptSnapshot needs a shared document")
	}
	var s docSnapshot
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("editors: snapshot: %w", err)
	}
	if s.V != docSnapshotVersion {
		return fmt.Errorf("%w (its snapshot is version %d, these are %d)", ErrOtherVersion, s.V, docSnapshotVersion)
	}
	var raw any
	if err := json.Unmarshal(s.Doc, &raw); err != nil {
		return fmt.Errorf("editors: snapshot: %w", err)
	}
	n, err := decodeNode(raw, e.Flavor, resolveEmbed)
	if err != nil {
		return err
	}
	doc, ok := n.(*DocNode)
	if !ok || len(LeavesInOrder(doc)) == 0 {
		return errors.New("editors: the snapshot is no document")
	}
	if s.Meta != nil {
		m, body := ParseFrontMatter(*s.Meta)
		if m == nil || body != "" {
			return errors.New("editors: the snapshot's front matter cannot be read")
		}
		doc.SetMeta(m)
	}

	threads := newExtractor(e.Doc, e.heldReview).threads(e.Comments)
	anchor, focus := e.caretSpot(e.Selection.Anchor), e.caretSpot(e.Selection.Focus)
	meta := e.metaState()
	received := l.ops
	e.Doc = doc
	l.SetDoc(doc)
	l.epoch, l.vv = s.Epoch, maps.Clone(s.VV)
	if l.vv == nil {
		l.vv = map[string]uint64{}
	}
	for _, at := range l.vv {
		ObserveLTS(at)
	}
	for _, e := range received {
		if e.op.LTS() > l.vv[e.op.Author()] {
			l.Receive(e.op)
		}
	}
	e.synced = syncedNodes{}
	e.Selection = Range{Anchor: e.landCaret(Position{}, anchor, nil, doc.Children()), Focus: e.landCaret(Position{}, focus, nil, doc.Children())}
	if len(threads) > 0 {
		held := e.heldReview
		held.Comments = e.syncThreads(Review{Comments: threads, Removed: held.Removed}, nil, func(a ReviewAnchor) ReviewAnchor { return a }, true)
		e.heldReview = held
	}
	e.refreshAfterMutation()
	if e.metaState() != meta {
		e.metaChanged.Publish(struct{}{})
	}
	return nil
}

// SavedSource is the text that counts as saved (MarkSavedAs).
func (e *Editor) SavedSource() string { return e.savedBaseline }
