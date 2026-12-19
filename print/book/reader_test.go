package book

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"image/color"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/print"
)

// This file reads back what a printed book says and where, from the file.
// Positions are in points from the top left of the sheet.

// sheetText is one run of text.
type sheetText struct {
	x, y float64 // of its baseline
	size float64
	text string
	col  color.RGBA
}

// sheetLink is a link to a named place.
type sheetLink struct {
	x0, y0, x1, y1 float64
	place          string
}

// sheetFill is a filled rectangle.
type sheetFill struct {
	x0, y0, x1, y1 float64
	col            color.RGBA
}

// readSheet is one sheet of the file.
type readSheet struct {
	w, h   float64
	texts  []sheetText
	links  []sheetLink
	fills  []sheetFill
	images int
}

// spot is a point on a sheet, numbered from 1.
type spot struct {
	sheet int
	y     float64
}

// mark is one bookmark.
type mark struct {
	title string
	at    spot
}

// readBook is a whole file.
type readBook struct {
	sheets []readSheet
	places map[string]spot
	marks  []mark
}

// all is the text of sheet n, runs apart by a space.
func (b readBook) all(n int) string {
	var out []string
	for _, t := range b.sheets[n-1].texts {
		out = append(out, t.text)
	}
	return strings.Join(out, " ")
}

// find is the first place sheet n says s on one line; a document's text is
// drawn word by word.
func (b readBook) find(t *testing.T, n int, s string) sheetText {
	t.Helper()
	if run, ok := b.sheets[n-1].line(s); ok {
		return run
	}
	t.Fatalf("sheet %d has no text %q in %q", n, s, b.all(n))
	return sheetText{}
}

func (sh readSheet) line(s string) (sheetText, bool) {
	for i, run := range sh.texts {
		said := run.text
		for j := i + 1; said != s && strings.HasPrefix(s, said) && j < len(sh.texts) && sh.texts[j].y == run.y; j++ {
			said = strings.TrimSpace(said + " " + sh.texts[j].text)
		}
		if said == s {
			return run, true
		}
	}
	return sheetText{}, false
}

var (
	streamLen  = regexp.MustCompile(`/Length (\d+) >>\nstream\n$`)
	objectHead = regexp.MustCompile(`^(\d+) 0 obj\n`)
	refs       = regexp.MustCompile(`(\d+) 0 R`)
	fontRef    = regexp.MustCompile(`/F(\d+) (\d+) 0 R`)
	unicodeRef = regexp.MustCompile(`/ToUnicode (\d+) 0 R`)
	mapLine    = regexp.MustCompile(`(?m)^<(....)> <(\w+)>$`)
	destLine   = regexp.MustCompile(`<([0-9A-F]+)> \[(\d+) 0 R /XYZ \S+ (\S+) null\]`)
	linkLine   = regexp.MustCompile(`/Rect \[(\S+) (\S+) (\S+) (\S+)\] /Dest <([0-9A-F]+)>`)
	markLine   = regexp.MustCompile(`/Title (\(.*\)|<\w+>) /Parent \d+ 0 R /Dest \[(\d+) 0 R /XYZ \S+ (\S+) null\]`)
)

// read prints the book on spec and reads the file.
func read(t *testing.T, b Book, spec print.PageSpec) readBook {
	t.Helper()
	doc, err := b.Render(spec)
	if err != nil {
		t.Fatal(err)
	}
	return readPDF(t, doc)
}

func readPDF(t *testing.T, doc *canvas.PDFDocument) readBook {
	t.Helper()
	var buf bytes.Buffer
	if err := print.WriteVectorPDF(&buf, doc); err != nil {
		t.Fatal(err)
	}
	objects, streams := map[int]string{}, map[int]string{}
	for raw := buf.Bytes()[bytes.Index(buf.Bytes(), []byte("1 0 obj")):]; ; {
		head := objectHead.FindSubmatch(raw)
		if head == nil {
			break
		}
		id, _ := strconv.Atoi(string(head[1]))
		raw = raw[len(head[0]):]
		end := bytes.Index(raw, []byte("endobj\n"))
		if at := bytes.Index(raw, []byte("stream\n")); at >= 0 && at < end {
			at += len("stream\n")
			n := streamLen.FindSubmatch(raw[:at])
			if n == nil {
				t.Fatalf("object %d is a stream with no length", id)
			}
			size := atoi(string(n[1]))
			streams[id] = inflate(raw[at : at+size])
			end = at + size + bytes.Index(raw[at+size:], []byte("endobj\n"))
			objects[id] = string(raw[:at])
		} else {
			objects[id] = string(raw[:end])
		}
		raw = raw[end+len("endobj\n"):]
	}

	out := readBook{places: map[string]spot{}}
	sheetOf := map[int]int{}
	pages := refs.FindAllStringSubmatch(objects[2], -1)
	for i, m := range pages {
		sheetOf[atoi(m[1])] = i + 1
	}
	for _, m := range pages {
		out.sheets = append(out.sheets, readSheetObject(t, objects, streams, atoi(m[1])))
	}
	high := out.sheets[0].h
	for _, body := range objects {
		for _, m := range destLine.FindAllStringSubmatch(body, -1) {
			out.places[unhex(m[1])] = spot{sheetOf[atoi(m[2])], high - atof(m[3])}
		}
	}
	for id := range len(objects) + 1 { // in order: the outline is written as it reads
		if m := markLine.FindStringSubmatch(objects[id]); m != nil {
			title := strings.Trim(m[1], "()")
			if m[1][0] == '<' {
				title = fromUTF16(m[1][len("<FEFF") : len(m[1])-1])
			}
			out.marks = append(out.marks, mark{title, spot{sheetOf[atoi(m[2])], high - atof(m[3])}})
		}
	}
	return out
}

func readSheetObject(t *testing.T, objects, streams map[int]string, id int) readSheet {
	t.Helper()
	var sh readSheet
	page := objects[id]
	if n, _ := fmt.Sscanf(page[strings.Index(page, "/MediaBox"):], "/MediaBox [0 0 %g %g]", &sh.w, &sh.h); n != 2 {
		t.Fatalf("no sheet size in %q", page)
	}
	if at := strings.Index(page, "/Annots ["); at >= 0 {
		list := page[at:]
		for _, m := range refs.FindAllStringSubmatch(list[:strings.Index(list, "]")], -1) {
			if l := linkLine.FindStringSubmatch(objects[atoi(m[1])]); l != nil {
				sh.links = append(sh.links, sheetLink{atof(l[1]), sh.h - atof(l[4]), atof(l[3]), sh.h - atof(l[2]), unhex(l[5])})
			}
		}
	}
	fonts := map[string]map[string]string{}
	for _, m := range fontRef.FindAllStringSubmatch(page, -1) {
		table := map[string]string{}
		for _, g := range mapLine.FindAllStringSubmatch(streams[atoi(unicodeRef.FindStringSubmatch(objects[atoi(m[2])])[1])], -1) {
			table[g[1]] = fromUTF16(g[2])
		}
		fonts["F"+m[1]] = table
	}
	contents := atoi(refs.FindStringSubmatch(page[strings.Index(page, "/Contents"):])[1])
	var run sheetText
	var col color.RGBA
	font := ""
	for _, line := range strings.Split(streams[contents], "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		switch f[len(f)-1] {
		case "rg":
			channel := func(s string) uint8 { return uint8(math.Round(atof(s) * 255)) }
			col = color.RGBA{R: channel(f[0]), G: channel(f[1]), B: channel(f[2]), A: 0xff}
		case "Tf":
			font, run.size = f[0][1:], atof(f[1])
		case "Td":
			run.x, run.y = atof(f[0]), sh.h-atof(f[1])
		case "TJ":
			var s strings.Builder
			for _, part := range strings.Split(line, "<")[1:] {
				for hex := part[:strings.Index(part, ">")]; len(hex) >= 4; hex = hex[4:] {
					s.WriteString(fonts[font][hex[:4]])
				}
			}
			run.text, run.col = strings.TrimSpace(s.String()), col
			sh.texts = append(sh.texts, run)
		case "f":
			if len(f) == 6 && f[4] == "re" {
				x, y, w, h := atof(f[0]), atof(f[1]), atof(f[2]), atof(f[3])
				sh.fills = append(sh.fills, sheetFill{x, sh.h - y - h, x + w, sh.h - y, col})
			}
		case "Q":
			if strings.Contains(line, " Do ") {
				sh.images++
			}
		}
	}
	return sh
}

func inflate(b []byte) string {
	if r, err := zlib.NewReader(bytes.NewReader(b)); err == nil {
		if plain, err := io.ReadAll(r); err == nil {
			return string(plain)
		}
	}
	return string(b)
}

func atoi(s string) int { n, _ := strconv.Atoi(s); return n }

func atof(s string) float64 { f, _ := strconv.ParseFloat(s, 64); return f }

func unhex(s string) string {
	var b []byte
	fmt.Sscanf(s, "%X", &b)
	return string(b)
}

func fromUTF16(hex string) string {
	var units []uint16
	for ; len(hex) >= 4; hex = hex[4:] {
		u, _ := strconv.ParseUint(hex[:4], 16, 16)
		units = append(units, uint16(u))
	}
	return string(utf16.Decode(units))
}
