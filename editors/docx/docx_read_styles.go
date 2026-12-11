package docx

import (
	"bytes"
	"encoding/xml"
	"strings"
	"time"
)

func (d *docxRead) parseNumbering(data []byte) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = false
	var curAbstract = -1
	var curNum *docxNum
	var curNumID = -1
	var curIlvl = 0
	for {
		tok, err := dec.Token()
		if err != nil {
			return
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "abstractNum":
				curAbstract = xmlAttrInt(t, "abstractNumId")
				if _, ok := d.abstracts[curAbstract]; !ok {
					d.abstracts[curAbstract] = map[int]string{}
				}
			case "lvl":
				if curAbstract >= 0 {
					curIlvl = xmlAttrInt(t, "ilvl")
				}
			case "numFmt":
				if curAbstract >= 0 {
					if v, ok := xmlAttr(t, "val"); ok {
						d.abstracts[curAbstract][curIlvl] = v
					}
				}
			case "num":
				curNumID = xmlAttrInt(t, "numId")
				curNum = &docxNum{starts: map[int]int{}}
				d.nums[curNumID] = curNum
			case "abstractNumId":
				if curNum != nil {
					curNum.abstract = xmlAttrInt(t, "val")
				}
			case "lvlOverride":
				if curNum != nil {
					curIlvl = xmlAttrInt(t, "ilvl")
				}
			case "startOverride":
				if curNum != nil {
					curNum.starts[curIlvl] = xmlAttrInt(t, "val")
				}
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "abstractNum":
				curAbstract = -1
			case "num":
				curNum = nil
				curNumID = -1
			}
		}
	}
}

// docxNumOrdered resolves whether numId counts (vs bullets) and its start
// override at ilvl. Synthetic style-list nums resolve through synOrder;
// unknown numbering degrades to bullets.
func (d *docxRead) docxNumOrdered(numID, ilvl int) (ordered bool, start int) {
	start = 1
	if ordered, ok := d.synOrder[numID]; ok {
		return ordered, start
	}
	n, ok := d.nums[numID]
	if !ok {
		return false, start
	}
	if s, ok := n.starts[ilvl]; ok && s > 0 {
		start = s
	}
	fmts := d.abstracts[n.abstract]
	// A level without its own format inherits ilvl 0's.
	fmtVal := fmts[ilvl]
	if fmtVal == "" {
		fmtVal = fmts[0]
	}
	switch fmtVal {
	case "bullet", "none", "":
		return false, start
	}
	return true, start
}

// docxSynBulletNum / docxSynOrderedNum are synthetic numIds for paragraphs
// carrying a list style but no numPr (python-docx and friends tag the
// style without numbering). Negative, so they never collide with real
// numbering; docxNumOrdered resolves them through synOrder below.
const (
	docxSynBulletNum  = -1
	docxSynOrderedNum = -2
)

// styleListInfo maps list paragraph styles (List Bullet[ 2/3],
// List Number[ 2/3], by ID or display name) to their kind and nesting
// level. Word numbers the deeper variants: "List Bullet 2" is ilvl 1.
// List Paragraph (a continuation style, not a list) is deliberately not
// matched: without numPr it reads as plain prose.
func styleListInfo(id, name string) (ordered bool, ilvl int, ok bool) {
	norm := func(s string) string {
		return strings.ToLower(strings.ReplaceAll(s, " ", ""))
	}
	level := func(rest string) int {
		switch rest {
		case "2":
			return 1
		case "3":
			return 2
		}
		return 0
	}
	for _, s := range []string{norm(id), norm(name)} {
		if rest, found := strings.CutPrefix(s, "listbullet"); found {
			return false, level(rest), true
		}
		if rest, found := strings.CutPrefix(s, "listnumber"); found {
			return true, level(rest), true
		}
	}
	return false, 0, false
}

// docxStyleRole normalizes a styleId/style name to a block role:
// "h1".."h6", "quote", "code", or "".
func docxStyleRole(id, name string) string {
	norm := func(s string) string {
		return strings.ToLower(strings.ReplaceAll(s, " ", ""))
	}
	for _, s := range []string{norm(id), norm(name)} {
		if strings.HasPrefix(s, "heading") {
			if len(s) == len("heading")+1 {
				if c := s[len(s)-1]; c >= '1' && c <= '6' {
					return "h" + string(c)
				}
			}
			continue
		}
		switch s {
		case "title":
			return "h1"
		case "quote":
			return "quote"
		case "code":
			return "code"
		}
		// Writer-emitted per-language styles (Code_go, …): the exact
		// language rides w:name, matched by the caller.
		if strings.HasPrefix(s, "code_") {
			return "code"
		}
	}
	return ""
}
func (d *docxRead) parseStyles(data []byte) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = false
	var curID string
	var curName string
	inStyle := false
	for {
		tok, err := dec.Token()
		if err != nil {
			return
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "style":
				inStyle = true
				curID, _ = xmlAttr(t, "styleId")
				curName = ""
			case "name":
				if inStyle {
					if v, ok := xmlAttr(t, "val"); ok && curName == "" {
						curName = v
					}
				}
			}
		case xml.EndElement:
			if t.Name.Local == "style" && inStyle {
				inStyle = false
				if role := docxStyleRole(curID, curName); role != "" && curID != "" {
					key := strings.ToLower(curID)
					d.styles[key] = role
					d.styleName[key] = curName
					// Per-language style: the raw info rode w:name. A
					// name that merely repeats the generic Code name
					// carries no language.
					if role == "code" && !strings.EqualFold(curID, "Code") &&
						!strings.EqualFold(curName, "Code") {
						d.codeInfo[key] = curName
					}
				} else if curID != "" {
					// No block role, but the display name may still mark
					// a list style (List Bullet/Number without numPr).
					d.styleName[strings.ToLower(curID)] = curName
				}
			}
		}
	}
}

// parseDocxComments reads word/comments.xml into entries keyed by comment
// ID: authorship plus concatenated paragraph text. Absent part → no
// entries (comments simply don't exist in the file).
func parseDocxComments(data []byte) map[string]docxComment {
	out := map[string]docxComment{}
	if data == nil {
		return out
	}
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = false
	var cur docxComment
	var curID string
	var text strings.Builder
	inComment := false
	inText := 0
	for {
		tok, err := dec.Token()
		if err != nil {
			return out
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "comment":
				inComment = true
				text.Reset()
				cur = docxComment{}
				curID, _ = xmlAttr(t, "id")
				cur.author, _ = xmlAttr(t, "author")
				if ds, ok := xmlAttr(t, "date"); ok {
					if ts, err := time.Parse(time.RFC3339, ds); err == nil {
						cur.at = ts.Unix()
					}
				}
			case "t":
				if inComment {
					inText++
				}
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "t":
				if inText > 0 {
					inText--
				}
			case "p":
				// Comment paragraphs join with a newline (trimmed at the
				// end), so multi-paragraph comments keep their breaks.
				if inComment {
					text.WriteString("\n")
				}
			case "comment":
				if inComment {
					inComment = false
					cur.text = strings.TrimRight(text.String(), "\n")
					if curID != "" {
						out[curID] = cur
					}
					curID = ""
				}
			}
		case xml.CharData:
			if inComment && inText > 0 {
				text.WriteString(string(t))
			}
		}
	}
}
func (d *docxRead) styleRole(id string) string {
	if role, ok := d.styles[strings.ToLower(id)]; ok {
		return role
	}
	// IDs are stable across locales; still try the generic spelling so
	// hand-built documents without styles.xml resolve.
	return docxStyleRole(id, "")
}

// styleCodeInfo returns the fenced-code language for a Code-derived style
// ("go" for Code_go), or "" for the bare style and unknown IDs.
func (d *docxRead) styleCodeInfo(id string) string {
	if info, ok := d.codeInfo[strings.ToLower(id)]; ok {
		return info
	}
	return ""
}

// --- document walk ---
