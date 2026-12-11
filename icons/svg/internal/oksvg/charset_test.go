package oksvg

import (
	"bytes"
	"strings"
	"testing"
)

func svgWithDecl(decl, title string) []byte {
	return []byte(decl + `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><title>` + title +
		`</title><rect x="2" y="2" width="20" height="20"/></svg>`)
}

func TestCharsetReaderLatin1(t *testing.T) {
	data := svgWithDecl(`<?xml version="1.0" encoding="ISO-8859-1"?>`, "caf\xe9")
	icon, err := ReadIconStream(bytes.NewReader(data), IgnoreErrorMode)
	if err != nil {
		t.Fatalf("ReadIconStream: %v", err)
	}
	if len(icon.Titles) == 0 || icon.Titles[0] != "café" {
		t.Fatalf("Titles = %q, want [\"café\"]", icon.Titles)
	}
}

func TestCharsetReaderASCII(t *testing.T) {
	data := svgWithDecl(`<?xml version="1.0" encoding="US-ASCII"?>`, "square")
	icon, err := ReadIconStream(bytes.NewReader(data), IgnoreErrorMode)
	if err != nil {
		t.Fatalf("ReadIconStream: %v", err)
	}
	if len(icon.SVGPaths) == 0 {
		t.Fatal("US-ASCII SVG parsed to no paths")
	}
}

func TestCharsetReaderRefusesOthers(t *testing.T) {
	data := svgWithDecl(`<?xml version="1.0" encoding="Shift_JIS"?>`, "square")
	_, err := ReadIconStream(bytes.NewReader(data), IgnoreErrorMode)
	if err == nil {
		t.Fatal("Shift_JIS SVG parsed; want an unsupported-encoding error")
	}
	if !strings.Contains(err.Error(), "Shift_JIS") {
		t.Fatalf("error %q does not name Shift_JIS", err)
	}
}

func TestUTF8Parses(t *testing.T) {
	for name, decl := range map[string]string{
		"declared UTF-8": `<?xml version="1.0" encoding="UTF-8"?>`,
		"no declaration": ``,
	} {
		icon, err := ReadIconStream(bytes.NewReader(svgWithDecl(decl, "café")), IgnoreErrorMode)
		if err != nil {
			t.Fatalf("%s: ReadIconStream: %v", name, err)
		}
		if len(icon.Titles) == 0 || icon.Titles[0] != "café" {
			t.Fatalf("%s: Titles = %q, want [\"café\"]", name, icon.Titles)
		}
	}
}
