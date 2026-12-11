package oksvg

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

// latin1Labels are the encoding labels charsetReader decodes. US-ASCII is a
// subset of ISO-8859-1, and ISO-8859-1 is the first 256 Unicode code
// points, so one byte-to-rune reader serves them all.
var latin1Labels = []string{"us-ascii", "ascii", "iso-8859-1", "iso_8859-1", "latin1", "l1"}

// charsetReader is the xml.Decoder CharsetReader. It replaces upstream's
// charset.NewReaderLabel, which links every legacy text encoding. encoding/xml
// decodes UTF-8 itself and never calls this for it.
func charsetReader(label string, input io.Reader) (io.Reader, error) {
	for _, l := range latin1Labels {
		if strings.EqualFold(label, l) {
			return &latin1Reader{src: bufio.NewReader(input)}, nil
		}
	}
	return nil, fmt.Errorf("svg: XML encoding %q is not supported (UTF-8, US-ASCII and ISO-8859-1 are)", label)
}

// latin1Reader turns each source byte into the UTF-8 encoding of the rune
// with that value.
type latin1Reader struct {
	src     *bufio.Reader
	pending [utf8.UTFMax]byte
	npend   int
}

func (r *latin1Reader) Read(p []byte) (int, error) {
	n := 0
	for n < len(p) {
		if r.npend > 0 {
			c := copy(p[n:], r.pending[:r.npend])
			copy(r.pending[:], r.pending[c:r.npend])
			r.npend -= c
			n += c
			continue
		}
		if n > 0 && r.src.Buffered() == 0 {
			// Return what we have rather than block on the source.
			return n, nil
		}
		b, err := r.src.ReadByte()
		if err != nil {
			return n, err
		}
		if b < utf8.RuneSelf {
			p[n] = b
			n++
			continue
		}
		r.npend = utf8.EncodeRune(r.pending[:], rune(b))
	}
	return n, nil
}
