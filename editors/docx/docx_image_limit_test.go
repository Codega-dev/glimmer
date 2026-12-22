package docx

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"testing"
)

// oversizedPNGHeader returns a PNG signature and IHDR chunk declaring
// 60000 x 60000 pixels, which no decoder may allocate.
func oversizedPNGHeader() []byte {
	var b bytes.Buffer
	b.Write([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:4], 60000)
	binary.BigEndian.PutUint32(ihdr[4:8], 60000)
	ihdr[8] = 8
	ihdr[9] = 6
	_ = binary.Write(&b, binary.BigEndian, uint32(len(ihdr)))
	b.WriteString("IHDR")
	b.Write(ihdr)
	_ = binary.Write(&b, binary.BigEndian, crc32.ChecksumIEEE(append([]byte("IHDR"), ihdr...)))
	return b.Bytes()
}

func TestDocxOversizedImageIsPlaceholder(t *testing.T) {
	f := &DocxFlavor{media: map[string][]byte{
		"word/media/oversized.png": oversizedPNGHeader(),
	}}
	if img := f.loadMedia("word/media/oversized.png"); img != nil {
		t.Fatalf("oversized media decoded to %v, want nil", img.Bounds())
	}
}
