package canvas

import (
	"bytes"
	"fmt"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// PDFInfo is the document metadata a PDF carries: the four standard /Info
// entries, mirrored in an XMP packet. Every field is optional; the zero value
// means "write nothing".
//
// **invariant:** an empty PDFInfo changes no byte of a written document: no
// /Info entry, no /Metadata entry and no extra object.
type PDFInfo struct {
	Title    string
	Author   string // several authors joined by "; "
	Subject  string
	Keywords string
}

// IsZero reports whether no field is set.
func (i PDFInfo) IsZero() bool {
	return i.Title == "" && i.Author == "" && i.Subject == "" && i.Keywords == ""
}

// SetInfo sets the metadata Write emits. A zero PDFInfo clears it.
func (d *PDFDocument) SetInfo(info PDFInfo) { d.info = info }

// Dict returns the body of the /Info dictionary: only the fields that are
// set, each as a PDF text string. The caller wraps it in an indirect object.
func (i PDFInfo) Dict() string {
	var b strings.Builder
	b.WriteString("<<")
	for _, f := range []struct{ key, val string }{
		{"Title", i.Title}, {"Author", i.Author}, {"Subject", i.Subject}, {"Keywords", i.Keywords},
	} {
		if f.val != "" {
			b.WriteString(" /" + f.key + " " + PDFTextString(f.val))
		}
	}
	b.WriteString(" >>\n")
	return b.String()
}

// PDFTextString encodes s as a PDF text string. Printable ASCII becomes a
// literal string with "(", ")" and "\" escaped; anything else becomes
// UTF-16BE in a hex string led by the FEFF byte-order mark. Invalid UTF-8
// becomes U+FFFD.
func PDFTextString(s string) string {
	ascii := true
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] > 0x7e {
			ascii = false
			break
		}
	}
	if ascii {
		var b strings.Builder
		b.WriteByte('(')
		for i := 0; i < len(s); i++ {
			switch s[i] {
			case '(', ')', '\\':
				b.WriteByte('\\')
			}
			b.WriteByte(s[i])
		}
		b.WriteByte(')')
		return b.String()
	}
	var b strings.Builder
	b.WriteString("<FEFF")
	for _, u := range utf16.Encode([]rune(s)) {
		fmt.Fprintf(&b, "%04X", u)
	}
	b.WriteByte('>')
	return b.String()
}

// XMP returns the XMP packet for the info: dc:title and dc:description as
// language alternatives, dc:creator as an ordered list (authors split on
// ";") and pdf:Keywords. Unset fields are left out. The result is
// well-formed XML whatever the text holds.
func (i PDFInfo) XMP() []byte {
	var b bytes.Buffer
	b.WriteString("<?xpacket begin=\"" + string(rune(0xFEFF)) + "\" id=\"W5M0MpCehiHzreSzNTczkc9d\"?>\n")
	b.WriteString("<x:xmpmeta xmlns:x=\"adobe:ns:meta/\">\n")
	b.WriteString("<rdf:RDF xmlns:rdf=\"http://www.w3.org/1999/02/22-rdf-syntax-ns#\">\n")
	b.WriteString("<rdf:Description rdf:about=\"\" xmlns:dc=\"http://purl.org/dc/elements/1.1/\" xmlns:pdf=\"http://ns.adobe.com/pdf/1.3/\">\n")
	alt := func(tag, v string) {
		if v != "" {
			fmt.Fprintf(&b, "<dc:%s><rdf:Alt><rdf:li xml:lang=\"x-default\">%s</rdf:li></rdf:Alt></dc:%s>\n", tag, xmpText(v), tag)
		}
	}
	alt("title", i.Title)
	if i.Author != "" {
		var items strings.Builder
		for _, a := range strings.Split(i.Author, ";") {
			if a = strings.TrimSpace(a); a != "" {
				items.WriteString("<rdf:li>" + xmpText(a) + "</rdf:li>")
			}
		}
		if items.Len() > 0 {
			fmt.Fprintf(&b, "<dc:creator><rdf:Seq>%s</rdf:Seq></dc:creator>\n", items.String())
		}
	}
	alt("description", i.Subject)
	if i.Keywords != "" {
		fmt.Fprintf(&b, "<pdf:Keywords>%s</pdf:Keywords>\n", xmpText(i.Keywords))
	}
	b.WriteString("</rdf:Description>\n</rdf:RDF>\n</x:xmpmeta>\n<?xpacket end=\"r\"?>")
	return b.Bytes()
}

// xmpText escapes s for XML character data, dropping what XML 1.0 cannot
// hold (most control characters, U+FFFE, U+FFFF) and replacing invalid
// UTF-8 with U+FFFD.
func xmpText(s string) string {
	var b strings.Builder
	for len(s) > 0 {
		r, n := utf8.DecodeRuneInString(s)
		s = s[n:]
		if r == utf8.RuneError && n == 1 {
			r = '\uFFFD'
		}
		switch {
		case r == '&':
			b.WriteString("&amp;")
		case r == '<':
			b.WriteString("&lt;")
		case r == '>':
			b.WriteString("&gt;")
		case r == '"':
			b.WriteString("&quot;")
		case r == '\t' || r == '\n' || r == '\r' || (r >= 0x20 && r <= 0xD7FF) ||
			(r >= 0xE000 && r <= 0xFFFD) || r >= 0x10000:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// PDFInfoObjects returns the bodies of the two objects an info adds: the
// /Info dictionary and the XMP metadata stream (dictionary and data).
func (i PDFInfo) PDFInfoObjects() (infoDict string, xmpDict string, xmp []byte) {
	xmp = i.XMP()
	return i.Dict(), fmt.Sprintf("/Type /Metadata /Subtype /XML /Length %d", len(xmp)), xmp
}
