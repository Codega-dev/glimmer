package editors

import (
	"net/url"
	"strings"
	"unicode"
)

// The address of a link or picture. The attrs (linkURL, url) hold it as the
// markdown source spells it, which is what a save writes and a checker is told.
// Whatever opens an address, loads it or tells the reader where it leads takes
// it through linkAddress first.

// linkAddress is the address that source, the spelling of a destination, names:
// its escapes and character references read.
func linkAddress(source string) string {
	if isDataAddress(source) || !strings.ContainsAny(source, `\&`) {
		return source
	}
	var b strings.Builder
	for _, p := range readSpellings(source) {
		b.WriteString(p.shown)
	}
	return b.String()
}

// autolinkSource is linkAddress the other way round for an address between
// angle brackets or bare in the text. A backslash there is a backslash, so as a
// destination it needs one more; a character reference is one in both.
func autolinkSource(label string) string {
	if !strings.Contains(label, `\`) {
		return label
	}
	var b strings.Builder
	for i := 0; i < len(label); i++ {
		if label[i] == '\\' && (i+1 == len(label) || isASCIIPunctuation(label[i+1])) {
			b.WriteByte('\\')
		}
		b.WriteByte(label[i])
	}
	return b.String()
}

// isDataAddress reports an address that is its content, and may be megabytes.
func isDataAddress(address string) bool {
	return len(address) >= 5 && strings.EqualFold(address[:5], "data:")
}

// addressText is how a reader is told where address leads: host and path when
// it has them, or all of it. A character that would show as nothing, or turn
// round the text beside it, shows as the address has to spell it.
func addressText(address string) string {
	text := cutText(address)
	if !isDataAddress(address) {
		u, err := url.Parse(strings.TrimSpace(address))
		if err == nil && (u.Host != "" || u.Scheme == "" && u.Path != "") {
			text = cutText(strings.TrimSuffix(u.Host+u.Path, "/"))
		}
	}
	var b strings.Builder
	for _, r := range text {
		if s := string(r); unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r != ' ' && unicode.IsSpace(r) {
			b.WriteString(url.PathEscape(s))
		} else {
			b.WriteString(s)
		}
	}
	return b.String()
}

// plainText is text by someone else on one line, without the characters that
// have no shape but change how what is beside them reads.
func plainText(text string) string {
	text = strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Bidi_Control, r) || unicode.IsControl(r) && !unicode.IsSpace(r) {
			return -1
		}
		return r
	}, cutText(text))
	return strings.Join(strings.Fields(text), " ")
}

// cutText is the start of text, more than any line of a card holds.
func cutText(text string) string {
	const most = 400
	n := 0
	for i := range text {
		if n++; n > most {
			return text[:i] + "…"
		}
	}
	return text
}
