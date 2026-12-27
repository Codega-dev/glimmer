package editors

import (
	"fmt"
	"slices"
)

// What one person changed in a review: DiffReview reads it off two copies, and
// RebaseReview does the same change again on a copy somebody else has changed.
// A host that stores reviews where several people write needs both: it sends the
// difference, and folds the answer into an editor that has moved on.

// DiffReview is what changed from base, the copy a store holds, to mine: the
// threads and suggestions of mine that are new or differ, each whole, and in
// Removed the ids of base that mine no longer has. any is false when there is
// nothing to send.
//
// The replies of a removed thread are not listed: they go with it. With anchors
// false an item whose place alone differs is left out, and one that differs
// otherwise keeps base's place. Places are measured in the text, so editing the
// text changes them; a host sends them only with that text.
//
// Neither argument is changed.
func DiffReview(base, mine Review, anchors bool) (change Review, any bool) {
	change.Removed = map[string]int64{}
	threads, sugs := reviewIndex(mine)
	was, wasSugs := reviewIndex(base)
	for _, t := range base.Comments {
		now, ok := threads[t.ID]
		if !ok {
			change.Removed[t.ID] = max(t.Updated, t.At)
			continue
		}
		for _, rp := range t.Replies {
			if findReply(now, rp.ID) < 0 {
				change.Removed[rp.ID] = rp.At
			}
		}
	}
	for _, s := range base.Suggestions {
		if _, ok := sugs[s.ID]; !ok {
			change.Removed[s.ID] = max(s.Updated, s.At)
		}
	}
	for id, at := range mine.Removed {
		if _, known := base.Removed[id]; !known {
			change.Removed[id] = at
		}
	}
	for _, t := range mine.Comments {
		old, known := was[t.ID]
		if known && !anchors {
			t.Anchor = old.Anchor
		}
		if !known || !sameThread(old, t) {
			change.Comments = append(change.Comments, t)
		}
	}
	for _, s := range mine.Suggestions {
		old, known := wasSugs[s.ID]
		if known && sameSuggested(old, s) && (!anchors || old.Anchor == s.Anchor) {
			continue
		}
		change.Suggestions = append(change.Suggestions, s)
	}
	change.sort()
	return change, len(change.Comments)+len(change.Suggestions)+len(change.Removed) > 0
}

// RebaseReview does what changed from base to mine again on theirs, the copy a
// store answered with. What mine left as it was in base is as theirs has it, so
// nobody's change is undone; what both changed is as mine has it. An id theirs
// lists as removed stays removed. A suggestion of mine under such an id that base
// does not have was brought back by undo after its removal was sent: it is kept
// under a derived id, as ExtractReview writes one whose removal it knew. Authors and times are theirs, whose store
// decides them.
//
// lost is what mine wrote in a thread that theirs removed, for a host to give
// back to the person who typed it.
//
// No argument is changed.
func RebaseReview(base, mine, theirs Review) (out Review, lost []ReviewReply) {
	change, _ := DiffReview(base, mine, false)
	out.Removed = map[string]int64{}
	for _, m := range []map[string]int64{theirs.Removed, change.Removed} {
		for id, at := range m {
			out.Removed[id] = max(out.Removed[id], at)
		}
	}
	wasT, wasS := reviewIndex(base)
	myT, myS := reviewIndex(mine)
	gone := func(id string) bool { _, ok := out.Removed[id]; return ok }

	theirT, theirS := reviewIndex(theirs)
	renamed := map[string]string{}
	for _, m := range mine.Suggestions {
		if _, known := wasS[m.ID]; known || !gone(m.ID) {
			continue
		}
		for n := 2; ; n++ {
			id := fmt.Sprintf("%s.%d", m.ID, n)
			_, a := myS[id]
			_, b := theirS[id]
			if !a && !b && !gone(id) {
				renamed[m.ID] = id
				break
			}
		}
	}

	for _, t := range theirs.Comments {
		if gone(t.ID) {
			continue
		}
		m, have := myT[t.ID]
		if !have {
			m = t
		}
		b, known := wasT[t.ID]
		if !known {
			b = m // both have it and base does not: nothing here tells who is newer
		}
		t.Text = pick3(b.Text, m.Text, t.Text)
		t.Open = pick3(b.Open, m.Open, t.Open)
		t.Anchor = pick3(b.Anchor, m.Anchor, t.Anchor)
		replies := make([]ReviewReply, 0, len(t.Replies))
		for _, rp := range t.Replies {
			if gone(rp.ID) {
				continue
			}
			if i := findReply(m, rp.ID); i >= 0 {
				old := m.Replies[i]
				if j := findReply(b, rp.ID); j >= 0 {
					old = b.Replies[j]
				}
				rp.Text = pick3(old.Text, m.Replies[i].Text, rp.Text)
			}
			replies = append(replies, rp)
		}
		for _, rp := range m.Replies {
			if !gone(rp.ID) && findReply(t, rp.ID) < 0 {
				replies = append(replies, rp)
				t.Updated = max(t.Updated, rp.At)
			}
		}
		t.Replies = replies
		out.Comments = append(out.Comments, t)
	}
	for _, m := range mine.Comments {
		if _, ok := theirT[m.ID]; ok {
			continue
		}
		if !gone(m.ID) {
			out.Comments = append(out.Comments, m)
			continue
		}
		b := wasT[m.ID]
		for _, rp := range m.Replies {
			if findReply(b, rp.ID) < 0 && !gone(rp.ID) {
				lost = append(lost, rp)
			}
		}
	}

	for _, s := range theirs.Suggestions {
		if gone(s.ID) {
			continue
		}
		if m, have := myS[s.ID]; have {
			b, known := wasS[s.ID]
			if !known && m.Updated >= s.Updated {
				b, known = s, true // it came by another way, a co-editor's, and was changed here since
			}
			if known && !sameSuggested(b, m) {
				m.By, m.At, m.Updated = s.By, s.At, s.Updated
				s = m
			}
		}
		out.Suggestions = append(out.Suggestions, s)
	}
	for _, m := range mine.Suggestions {
		if id, ok := renamed[m.ID]; ok {
			m.ID = id
		}
		if _, ok := theirS[m.ID]; !ok && !gone(m.ID) {
			out.Suggestions = append(out.Suggestions, m)
		}
	}
	out.sort()
	return out, lost
}

// pick3 is mine when it differs from base, and theirs otherwise.
func pick3[T comparable](base, mine, theirs T) T {
	if mine == base {
		return theirs
	}
	return mine
}

func reviewIndex(r Review) (map[string]ReviewThread, map[string]ReviewSuggestion) {
	threads := make(map[string]ReviewThread, len(r.Comments))
	for _, t := range r.Comments {
		threads[t.ID] = t
	}
	sugs := make(map[string]ReviewSuggestion, len(r.Suggestions))
	for _, s := range r.Suggestions {
		sugs[s.ID] = s
	}
	return threads, sugs
}

func findReply(t ReviewThread, id string) int {
	return slices.IndexFunc(t.Replies, func(rp ReviewReply) bool { return rp.ID == id })
}

// sameThread compares what a person may change of a thread, its replies
// included.
func sameThread(a, b ReviewThread) bool {
	if a.Text != b.Text || a.Open != b.Open || a.Anchor != b.Anchor || len(a.Replies) != len(b.Replies) {
		return false
	}
	for _, rp := range b.Replies {
		if i := findReply(a, rp.ID); i < 0 || a.Replies[i].Text != rp.Text {
			return false
		}
	}
	return true
}

// sameSuggested compares what two copies of a suggestion do, leaving out where,
// by whom and when. Its order among others at the same point is where.
func sameSuggested(a, b ReviewSuggestion) bool {
	if a.Kind != b.Kind || (a.New == nil) != (b.New == nil) {
		return false
	}
	if a.Kind == ReviewDelete {
		return a.Anchor.Quote == b.Anchor.Quote
	}
	return a.Text == b.Text && slices.EqualFunc(a.Runs, b.Runs, func(x, y ReviewRun) bool {
		return x.Text == y.Text && x.Break == y.Break && sameAttrs(x.Marks, y.Marks)
	})
}
