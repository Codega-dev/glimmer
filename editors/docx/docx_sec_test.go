package docx

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"github.com/ricochet2200/glimmer/editors"
	"strings"
	"testing"
	"time"
)

// Security gates for hostile .docx input. Archives arrive from files,
// mail, and downloads: the reader must fail fast without wild
// allocations, network fetches, or filesystem effects.

func TestDocxSec_LyingHeaderBombRejected(t *testing.T) {
	// A zip whose headers claim 4GB for document.xml must be rejected on
	// declared sizes — before any decompression or allocation. Stored
	// (uncompressed) framing keeps the patch targets exact.
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	fh := &zip.FileHeader{Name: "word/document.xml", Method: zip.Store}
	fw, err := zw.CreateHeader(fh)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw.Write([]byte("<w:document/>")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	patched := inflateDeclaredSizes(buf.Bytes(), 0xFFFFFFFE)
	start := time.Now()
	_, _, err = OpenDocx(patched)
	if err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("bomb not rejected on declared sizes: err=%v", err)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("bomb took %v (should fail fast)", elapsed)
	}
}

// inflateDeclaredSizes patches every central-directory uncompressed-size
// field (+24) to size, simulating a lying archive header. Compressed
// sizes and framing stay intact; the reader trusts central uncompressed
// sizes, which is exactly what the cap checks.
func inflateDeclaredSizes(data []byte, size uint32) []byte {
	out := append([]byte(nil), data...)
	for i := 0; i+4 < len(out); i++ {
		if binary.LittleEndian.Uint32(out[i:]) == 0x02014b50 {
			binary.LittleEndian.PutUint32(out[i+24:], size)
		}
	}
	return out
}

func TestDocxSec_OversizeArchiveRejected(t *testing.T) {
	// 70MB of zeros compresses to kilobytes but declares honestly: the
	// total cap must reject it without materializing the bytes.
	big := bytes.Repeat([]byte{0}, 70<<20)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	fw, err := zw.Create("word/media/big.bin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw.Write(big); err != nil {
		t.Fatal(err)
	}
	fw2, err := zw.Create("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw2.Write([]byte("<w:document/>")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	_, _, err = OpenDocx(buf.Bytes())
	if err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("oversize not rejected on declared sizes: err=%v", err)
	}
	if elapsed := time.Since(start); elapsed > 10*time.Second {
		t.Fatalf("oversize took %v (should fail fast)", elapsed)
	}
}

func TestDocxSec_ExternalEntityNotFetched(t *testing.T) {
	// An external entity must never touch the filesystem or network:
	// Go's decoder rejects it. Either an error or a doc without the
	// file's content passes; hanging or leaking fails.
	doc := `<?xml version="1.0"?>` +
		`<!DOCTYPE r [<!ENTITY xxe SYSTEM "file:///etc/passwd">]>` +
		`<w:document xmlns:w="x"><w:body><w:p><w:r><w:t>&xxe;</w:t></w:r></w:p></w:body></w:document>`
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, doc, err := OpenDocx(zippedPart(t, "word/document.xml", doc))
		if err == nil {
			for _, leaf := range editors.LeavesInOrder(doc) {
				if strings.Contains(leaf.Text(), "root:") {
					t.Errorf("external entity leaked: %q", leaf.Text())
				}
			}
		}
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("external entity hung the parse")
	}
}

func TestDocxSec_BillionLaughsFailsFast(t *testing.T) {
	// Nested entity expansion must not blow up: fail fast, no hang.
	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0"?><!DOCTYPE lolz [`)
	sb.WriteString(`<!ENTITY lol "lollollollollollollollol">`)
	sb.WriteString(`<!ENTITY lol2 "&lol;&lol;&lol;&lol;&lol;&lol;&lol;&lol;&lol;&lol;">`)
	sb.WriteString(`<!ENTITY lol3 "&lol2;&lol2;&lol2;&lol2;&lol2;&lol2;&lol2;&lol2;&lol2;&lol2;">`)
	sb.WriteString(`]>`)
	sb.WriteString(`<w:document xmlns:w="x"><w:body><w:p><w:r><w:t>&lol3;</w:t></w:r></w:p></w:body></w:document>`)
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _, _ = OpenDocx(zippedPart(t, "word/document.xml", sb.String()))
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("entity expansion hung the parse")
	}
}

func TestDocxSec_MediaNamesStayInMap(t *testing.T) {
	// Traversal-ish media names are map keys only: the reader never
	// writes to disk, so there is nothing to escape. Pin that odd names
	// neither crash nor collide with real parts.
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range []string{
		"word/document.xml",
		"word/media/../../evil.png",
		"word/media/sub/../../ok.png",
	} {
		fw, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		body := `<w:document xmlns:w="x"><w:body><w:p/></w:body></w:document>`
		if name != "word/document.xml" {
			body = "x"
		}
		if _, err := fw.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	f := &DocxFlavor{}
	doc, err := f.parseDocx(buf.Bytes())
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if doc == nil {
		t.Fatal("nil doc")
	}
	if len(f.media) != 2 {
		t.Fatalf("media entries: %d, want 2 (exact keys, no resolution)", len(f.media))
	}
}
