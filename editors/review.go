package editors

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"sort"
)

// The review state of a document: its comment threads and pending suggested
// edits, in a form a host stores beside the document's text. ExtractReview
// reads it off a live tree, ApplyReview puts it back on a freshly parsed one,
// and MergeReview folds two copies together. docs/kb/widgets/editors/review.md
// is the specification.
//
// The review*.go files and comments.go use only the data half of Node (no
// measuring, painting, Editor or RenderCtx) and import no glimmer package, so
// they can move to a package without a UI. TestReviewFilesAreHeadless holds
// them to it.

// reviewVersion is the "v" of the JSON form.
const reviewVersion = 1

// The two kinds of ReviewSuggestion.
const (
	ReviewInsert = suggestIns
	ReviewDelete = suggestDel
)

// Review is the saved review state of one document. The order of Comments and
// Suggestions carries no meaning; ExtractReview and MergeReview write both
// sorted by time, then id. Removed maps the id of a thread, reply or
// suggestion that is gone (resolved away, accepted, declined, deleted) to when
// that happened, so a stale copy cannot bring it back.
type Review struct {
	Comments    []ReviewThread
	Suggestions []ReviewSuggestion
	Removed     map[string]int64
}

// ReviewAnchor says where an item sits, as quotes of the document's stripped
// text (see StripReview) rather than offsets.
//
// Block is a hint: "doc" for the whole document, or an opaque string
// ExtractReview writes (see blockHint). A reader that cannot use it still has
// the quotes. Before and After are up to 40 characters of context each and
// Quote is the anchored text, whole. A thread with a hint and no quotes is on
// its whole block.
//
// In is set on a thread whose text is all inside one pending insertion, which
// the stripped text does not hold: it names the suggestion, and the quotes are
// then of that suggestion's text.
type ReviewAnchor struct {
	Block  string `json:"block"`
	Before string `json:"before,omitempty"`
	Quote  string `json:"quote,omitempty"`
	After  string `json:"after,omitempty"`
	In     string `json:"in,omitempty"`
}

// ReviewReply is one follow-up post on a thread.
type ReviewReply struct {
	ID     string `json:"id"`
	Author string `json:"author"`
	At     int64  `json:"at"`
	Text   string `json:"text"`
}

// ReviewThread is one comment thread. Updated is when the thread, its open
// state or its replies last changed; MergeReview's later-wins rule reads it.
type ReviewThread struct {
	ID      string        `json:"id"`
	Anchor  ReviewAnchor  `json:"anchor"`
	Author  string        `json:"author"`
	At      int64         `json:"at"`
	Text    string        `json:"text"`
	Open    bool          `json:"open"`
	Replies []ReviewReply `json:"replies"`
	Updated int64         `json:"updated"`
}

// ReviewSuggestion is one pending suggested edit: an insertion of Text at the
// anchor's point, or a deletion of the anchor's Quote.
//
// Runs is present only when an insertion's text is not plain: it holds the
// same text cut into formatted runs. Order places insertions that share one
// point, lowest first. New is present on an insertion that brings its own
// block, which the stripped text does not hold.
type ReviewSuggestion struct {
	ID      string          `json:"id"`
	Kind    string          `json:"kind"`
	Anchor  ReviewAnchor    `json:"anchor"`
	Text    string          `json:"text,omitempty"`
	Runs    []ReviewRun     `json:"runs,omitempty"`
	Order   int             `json:"order,omitempty"`
	New     *ReviewNewBlock `json:"new,omitempty"`
	By      string          `json:"by"`
	At      int64           `json:"at"`
	Updated int64           `json:"updated"`
}

// ReviewRun is a stretch of inserted text with one set of marks, keyed as the
// document's runs are ("bold", "linkURL", …). Break is a hard line break,
// whose text is "\n".
type ReviewRun struct {
	Text  string      `json:"text"`
	Break bool        `json:"break,omitempty"`
	Marks ReviewAttrs `json:"marks,omitempty"`
}

// ReviewNewBlock places a paragraph that only pending insertions made. The
// suggestion's anchor names an existing block; Up counts steps from it to the
// ancestor the new block goes next to (0 is the block itself), and Before puts
// it ahead of that ancestor instead of behind. Line orders the new blocks of
// one place. Path is the new nodes from the outermost in, ending with the
// paragraph.
type ReviewNewBlock struct {
	Before bool            `json:"before,omitempty"`
	Up     int             `json:"up,omitempty"`
	Line   int             `json:"line,omitempty"`
	Path   []ReviewNewNode `json:"path"`
}

// ReviewNewNode is one node a pending insertion brings. Suggestions whose
// paths name the same Key share the node, which is how three new items make
// one list.
type ReviewNewNode struct {
	Type   string      `json:"type"`
	Key    string      `json:"key"`
	Chrome string      `json:"chrome,omitempty"`
	Attrs  ReviewAttrs `json:"attrs,omitempty"`
}

// ReviewAttrs is a set of node attributes: strings, bools and numbers. Whole
// numbers decode as int, the type the document tree uses.
type ReviewAttrs map[string]any

// UnmarshalJSON decodes the attributes, turning whole numbers into ints and
// refusing nested values.
func (a *ReviewAttrs) UnmarshalJSON(data []byte) error {
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if raw == nil {
		*a = nil
		return nil
	}
	out := make(ReviewAttrs, len(raw))
	for k, v := range raw {
		switch t := v.(type) {
		case string, bool:
			out[k] = t
		case float64:
			if t == math.Trunc(t) && math.Abs(t) < 1<<53 {
				out[k] = int(t)
			} else {
				out[k] = t
			}
		default:
			return fmt.Errorf("review: attribute %q is not a string, bool or number", k)
		}
	}
	*a = out
	return nil
}

type reviewWire struct {
	V           int                `json:"v"`
	Comments    []ReviewThread     `json:"comments"`
	Suggestions []ReviewSuggestion `json:"suggestions"`
	Removed     map[string]int64   `json:"removed"`
}

// MarshalJSON writes the versioned form, with empty lists rather than nulls.
func (r Review) MarshalJSON() ([]byte, error) {
	w := reviewWire{V: reviewVersion, Comments: []ReviewThread{}, Suggestions: []ReviewSuggestion{}, Removed: r.Removed}
	for _, t := range r.Comments {
		if t.Replies == nil {
			t.Replies = []ReviewReply{}
		}
		w.Comments = append(w.Comments, t)
	}
	w.Suggestions = append(w.Suggestions, r.Suggestions...)
	if w.Removed == nil {
		w.Removed = map[string]int64{}
	}
	return json.Marshal(w)
}

// UnmarshalJSON reads the versioned form. A version newer than this code knows
// is an error, because writing it back would drop what was not understood.
func (r *Review) UnmarshalJSON(data []byte) error {
	var w reviewWire
	if err := json.Unmarshal(data, &w); err != nil {
		return err
	}
	if w.V > reviewVersion {
		return fmt.Errorf("review: version %d is newer than %d", w.V, reviewVersion)
	}
	*r = Review{Comments: w.Comments, Suggestions: w.Suggestions, Removed: w.Removed}
	return nil
}

// MergeReview folds two copies of a document's review state into one. It is
// commutative, associative and idempotent, so copies can be merged in any
// order and any number of times:
//
//   - an id in either Removed is dropped, whatever the other side holds;
//   - an item on one side only is kept;
//   - an item on both sides is taken from the side with the later Updated, and
//     on a tie from the side whose JSON sorts last, which is arbitrary but the
//     same everywhere;
//   - a thread's replies merge by their own ids, whichever side the thread's
//     own fields come from;
//   - Removed is the union, with the later time for an id on both sides.
//
// The arguments are not changed.
func MergeReview(a, b Review) Review {
	out := Review{Removed: map[string]int64{}}
	for _, m := range []map[string]int64{a.Removed, b.Removed} {
		for id, at := range m {
			if old, ok := out.Removed[id]; !ok || at > old {
				out.Removed[id] = at
			}
		}
	}
	gone := func(id string) bool { _, ok := out.Removed[id]; return ok }

	threads := map[string]ReviewThread{}
	replies := map[string]map[string]ReviewReply{}
	for _, side := range [][]ReviewThread{a.Comments, b.Comments} {
		for _, t := range side {
			if gone(t.ID) {
				continue
			}
			if replies[t.ID] == nil {
				replies[t.ID] = map[string]ReviewReply{}
			}
			for _, rp := range t.Replies {
				if gone(rp.ID) {
					continue
				}
				old, ok := replies[t.ID][rp.ID]
				if !ok || laterItem(rp.At, rp, old.At, old) {
					replies[t.ID][rp.ID] = rp
				}
			}
			t.Replies = nil
			if old, ok := threads[t.ID]; !ok || laterItem(t.Updated, t, old.Updated, old) {
				threads[t.ID] = t
			}
		}
	}
	for id, t := range threads {
		for _, rp := range replies[id] {
			t.Replies = append(t.Replies, rp)
		}
		out.Comments = append(out.Comments, t)
	}

	sugs := map[string]ReviewSuggestion{}
	for _, side := range [][]ReviewSuggestion{a.Suggestions, b.Suggestions} {
		for _, s := range side {
			if gone(s.ID) {
				continue
			}
			if old, ok := sugs[s.ID]; !ok || laterItem(s.Updated, s, old.Updated, old) {
				sugs[s.ID] = s
			}
		}
	}
	for _, s := range sugs {
		out.Suggestions = append(out.Suggestions, s)
	}
	out.sort()
	return out
}

// laterItem reports whether item x at time xt wins over y at yt.
func laterItem(xt int64, x any, yt int64, y any) bool {
	if xt != yt {
		return xt > yt
	}
	xj, _ := json.Marshal(x)
	yj, _ := json.Marshal(y)
	return bytes.Compare(xj, yj) > 0
}

// sort puts every list in the order the saved form uses: time, then id.
func (r *Review) sort() {
	less := func(at1 int64, id1 string, at2 int64, id2 string) bool {
		if at1 != at2 {
			return at1 < at2
		}
		return id1 < id2
	}
	sort.SliceStable(r.Comments, func(i, j int) bool {
		a, b := r.Comments[i], r.Comments[j]
		return less(a.At, a.ID, b.At, b.ID)
	})
	for _, t := range r.Comments {
		sort.SliceStable(t.Replies, func(i, j int) bool {
			a, b := t.Replies[i], t.Replies[j]
			return less(a.At, a.ID, b.At, b.ID)
		})
	}
	sort.SliceStable(r.Suggestions, func(i, j int) bool {
		a, b := r.Suggestions[i], r.Suggestions[j]
		return less(a.At, a.ID, b.At, b.ID)
	})
}
