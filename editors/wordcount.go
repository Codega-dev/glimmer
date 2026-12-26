package editors

import "unicode"

// CountWords returns the number of words in root's text leaves. A word is a
// maximal run of letters and digits, so punctuation and whitespace break
// words ("don't" counts as two). Embed leaves (images, tables, widgets)
// contribute nothing; code-block and code-span text counts like prose.
func CountWords(root Node) int {
	n := 0
	for _, t := range joinedTexts(root) {
		if _, isEmbed := t.runs[0].(*EmbedNode); isEmbed {
			continue
		}
		n += countWordsIn(string(t.text))
	}
	return n
}

// countWordsIn counts letter/digit runs in s.
func countWordsIn(s string) int {
	n := 0
	inWord := false
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			if !inWord {
				n++
				inWord = true
			}
			continue
		}
		inWord = false
	}
	return n
}

// WordCount reports the number of words in the editor's current document.
// A nil editor or document counts as zero.
func (e *Editor) WordCount() int {
	if e == nil || e.Doc == nil {
		return 0
	}
	return CountWords(e.Doc)
}
