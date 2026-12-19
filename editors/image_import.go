package editors

import "strings"

// isRemoteImageURL reports whether src names an image address that lives on
// another site and therefore must be imported by the host before it can be
// embedded.
func isRemoteImageURL(src string) bool {
	lower := strings.ToLower(src)
	return strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://")
}

// caretTopLevelBlockID returns the NodeID of the top-level block that holds
// the caret, or "" when the caret is not inside any top-level block.
func caretTopLevelBlockID(e *Editor) string {
	for _, b := range e.Doc.Children() {
		if FindNode(b, e.Selection.Focus.NodeID) != nil {
			return b.NodeID()
		}
	}
	return ""
}

// topLevelBlockIndex returns the index of the top-level block with the given
// NodeID, if it is still in the document.
func topLevelBlockIndex(e *Editor, id string) (int, bool) {
	for i, b := range e.Doc.Children() {
		if b.NodeID() == id {
			return i, true
		}
	}
	return -1, false
}

// ImageImporter is the host seam for importing an image that lives on
// another site: glimmer never fetches the address itself, it hands the
// address to the host and embeds whatever stored address the host answers
// with.
//
// **invariant:** ImportImage is called on the UI goroutine; the host calls
// done exactly once and on the UI goroutine (it may call it before
// ImportImage returns); glimmer never fetches the address itself.
type ImageImporter interface {
	ImportImage(src string, done func(url string, err error))
}
