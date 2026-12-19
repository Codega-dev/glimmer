package editors

import (
	"fmt"
	"sort"
	"strings"
)

// MergeClashSource is the Diagnostic.Source of the findings that stand for
// merge clashes ApplyIncoming left unresolved.
const MergeClashSource = "merge"

// clashAttr marks a run as part of a clash ApplyIncoming made, valued with the
// clash's id. It rides the same runs as the suggestion marks, so it splits,
// undoes and clones with them, and counts only while the run is still a
// suggestion.
const clashAttr = "suggestClash"

// holdMetaClashes remembers front-matter clashes from a merge, replacing any
// held for the same key.
func (e *Editor) holdMetaClashes(cs []Clash) {
	for _, c := range cs {
		if e.metaClashes == nil {
			e.metaClashes = map[string]Clash{}
		}
		e.metaClashes[c.Key] = c
	}
}

// bodyClashes lists the ids of unresolved body clashes in document order, with
// the first leaf of each.
func bodyClashes(doc Node) (ids []string, first Node) {
	seen := map[string]bool{}
	for _, l := range LeavesInOrder(doc) {
		id, _ := l.Attr(clashAttr).(string)
		if id == "" || l.RuneCount() == 0 {
			// An empty run is what accepting a deletion leaves behind.
			continue
		}
		if k, _ := l.Attr(suggestAttr).(string); k == "" || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
		if first == nil {
			first = l
		}
	}
	return ids, first
}

// UnresolvedClashes counts the merge clashes ApplyIncoming left that nobody
// has settled: each body clash whose suggestion is still pending, and each
// front-matter key in IncomingResult.MetaClashes not yet set or resolved.
// While it is above zero, Source() holds both sides' text for the body
// clashes, so a host must not save. A validation run reports them as errors
// (see MergeClashSource); this is the same count, available at once.
func (e *Editor) UnresolvedClashes() int {
	ids, _ := bodyClashes(e.Doc)
	return len(ids) + len(e.metaClashes)
}

// ResolveMetaClash marks the front-matter clash on key settled, for a host
// that has shown the user both values and let them choose. Setting or removing
// the key through the editor does the same. It reports whether there was one.
func (e *Editor) ResolveMetaClash(key string) bool {
	if _, ok := e.metaClashes[key]; !ok {
		return false
	}
	delete(e.metaClashes, key)
	return true
}

// clashDiagnostics reports unresolved merge clashes in doc (the live document
// or a clone of it): one whole-file error counting the body clashes, whose
// range sits at the first of them, and one error on each front-matter key.
func (e *Editor) clashDiagnostics(doc Node) []Diagnostic {
	var out []Diagnostic
	if ids, first := bodyClashes(doc); len(ids) > 0 {
		at := Position{NodeID: first.NodeID(), Offset: 0}
		msg := fmt.Sprintf("%d merge clashes to resolve", len(ids))
		if len(ids) == 1 {
			msg = "1 merge clash to resolve"
		}
		out = append(out, Diagnostic{
			Severity: SeverityError, Source: MergeClashSource, WholeFile: true,
			Message: msg, Range: Range{Anchor: at, Focus: at},
		})
	}
	keys := make([]string, 0, len(e.metaClashes))
	for k := range e.metaClashes {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		c := e.metaClashes[k]
		theirs := strings.TrimSpace(c.Theirs)
		if theirs == "" {
			theirs = "(removed)"
		}
		out = append(out, Diagnostic{
			Severity: SeverityError, Source: MergeClashSource, MetaKey: k, WholeFile: k == "",
			Message: "Changed on both sides. Yours was kept; the other side has: " + theirs,
		})
	}
	return out
}
