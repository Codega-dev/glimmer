package htmlmd

import (
	"html"
	"regexp"
	"strings"
)

// tag is one open or close tag, or a comment (name "!").
type tag struct {
	name    string // lower case
	closing bool
	closed  bool // <br/>
	attrs   map[string]string
	valued  bool // an attribute has a value
	raw     string
}

// CommonMark's grammar of raw HTML.
const attrPattern = `[ \t\r\n]+[A-Za-z_:][A-Za-z0-9_.:-]*(?:[ \t\r\n]*=[ \t\r\n]*(?:[^ \t\r\n"'=<>` + "`" + `]+|'[^']*'|"[^"]*"))?`

var (
	tagRe     = regexp.MustCompile(`<!--(?:>|->|(?s:.*?)-->)|</[A-Za-z][A-Za-z0-9-]*[ \t\r\n]*>|<[A-Za-z][A-Za-z0-9-]*(?:` + attrPattern + `)*[ \t\r\n]*/?>`)
	tagNameRe = regexp.MustCompile(`^</?([A-Za-z][A-Za-z0-9-]*)`)
	// looseTagRe also takes what a browser forgives: attributes that no space parts, and
	// what is no attribute at all, as the second quote in <table width="100%"">, and a
	// comment without its end.
	// It is for blocks of HTML: elsewhere markdown says what a tag is.
	looseTagRe = regexp.MustCompile(strings.ReplaceAll(tagRe.String(), "[ \\t\\r\\n]+[A-Za-z_:]", "[ \\t\\r\\n]*[A-Za-z_:]") + `|</?[A-Za-z][A-Za-z0-9-]*[^<>]*>|<!--(?s:.*)$`)
	attrRe     = regexp.MustCompile(`[ \t\r\n]*([A-Za-z_:][A-Za-z0-9_.:-]*)(?:[ \t\r\n]*(=)[ \t\r\n]*([^ \t\r\n"'=<>` + "`" + `]+|'[^']*'|"[^"]*"))?`)
)

// readTag reads raw, which tagRe matched or the markdown parser took for a tag. ok is false
// for a declaration, a processing instruction and CDATA.
func readTag(raw string) (t tag, ok bool) {
	t.raw = raw
	if strings.HasPrefix(raw, "<!--") {
		t.name = "!"
		return t, true
	}
	m := tagNameRe.FindStringSubmatch(raw)
	if m == nil {
		return t, false
	}
	t.name = strings.ToLower(m[1])
	t.closing = strings.HasPrefix(raw, "</")
	t.closed = strings.HasSuffix(raw, "/>")
	t.attrs = map[string]string{}
	for _, a := range attrRe.FindAllStringSubmatch(raw[len(m[0]):], -1) {
		name, value := strings.ToLower(a[1]), a[3]
		if a[2] != "" {
			t.valued = true
		}
		if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') {
			value = value[1 : len(value)-1]
		}
		if _, twice := t.attrs[name]; !twice { // the first counts, as in a browser
			t.attrs[name] = html.UnescapeString(value)
		}
	}
	return t, true
}

func words(list string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.Fields(list) {
		out[w] = true
	}
	return out
}

var (
	// known are the elements that mean something here. Another name in angle brackets is
	// text somebody typed, as <your name> is.
	known = words(`! a abbr address article aside audio b big blockquote br button caption center cite code col
		colgroup dd del details dfn div dl dt em embed figcaption figure font footer h1 h2 h3 h4 h5 h6 header hr i
		iframe img ins kbd label li main mark nav noscript ol p picture pre q s samp script section small source span strike
		strong style sub summary sup svg table tbody td template tfoot th thead tr tt u ul var video wbr`)
	// void elements have no content and no close tag.
	void = words(`! br col embed hr img source wbr`)
	// blocks start on a line of their own.
	blocks = words(`address article aside blockquote center dd details div dl dt figcaption figure footer h1 h2 h3 h4
		h5 h6 header hr iframe li main nav ol p pre section summary table tbody td tfoot th thead tr ul video audio`)
	// holders keep the blocks after them until they are closed: what is between is theirs.
	holders = words(`blockquote details dl ol pre table ul`)
	// unseen elements show nothing of what they hold.
	unseen = words(`script style template svg`)
	// closedBy says which open element an open tag ends, as a browser does.
	closedBy = map[string]map[string]bool{
		"li": words("li"), "dt": words("dt dd"), "dd": words("dt dd"),
		"tr": words("tr td th"), "td": words("td th"), "th": words("td th"),
		"thead": words("tr td th thead tbody tfoot"), "tbody": words("tr td th thead tbody tfoot"), "tfoot": words("tr td th thead tbody tfoot"),
	}
	// bounds are where closedBy stops looking: an <li> in a list in an <li> does not end that.
	bounds = words("ul ol dl table details blockquote")
)

// isText reports whether t is no tag but text in angle brackets.
func (t tag) isText() bool {
	if !known[t.name] {
		return !t.valued
	}
	// <a link to the list> has attributes, and none with a value.
	return !t.closing && !t.valued && len(t.attrs) > 1 && t.name != "iframe" && t.name != "video" && t.name != "audio" && t.name != "details"
}
