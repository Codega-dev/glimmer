package canvas

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"testing"
)

// pngHeader builds a PNG signature and IHDR chunk declaring w by h.
func pngHeader(w, h uint32) []byte {
	var b bytes.Buffer
	b.Write([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:4], w)
	binary.BigEndian.PutUint32(ihdr[4:8], h)
	ihdr[8] = 8 // bit depth
	ihdr[9] = 6 // RGBA
	_ = binary.Write(&b, binary.BigEndian, uint32(len(ihdr)))
	b.WriteString("IHDR")
	b.Write(ihdr)
	_ = binary.Write(&b, binary.BigEndian, crc32.ChecksumIEEE(append([]byte("IHDR"), ihdr...)))
	return b.Bytes()
}

// gifHeader builds a 13-byte GIF header declaring w by h.
func gifHeader(w, h uint16) []byte {
	b := []byte("GIF89a")
	var dims [4]byte
	binary.LittleEndian.PutUint16(dims[0:2], w)
	binary.LittleEndian.PutUint16(dims[2:4], h)
	b = append(b, dims[:]...)
	return append(b, 0, 0, 0) // packed, background, aspect
}

func TestDecodeImageLimits(t *testing.T) {
	// A valid small PNG decodes.
	var buf bytes.Buffer
	small := image.NewRGBA(image.Rect(0, 0, 4, 4))
	small.Set(0, 0, color.RGBA{R: 255, A: 255})
	if err := png.Encode(&buf, small); err != nil {
		t.Fatal(err)
	}
	img, err := DecodeImage(buf.Bytes())
	if err != nil {
		t.Fatalf("small PNG: %v", err)
	}
	if img.Bounds().Dx() != 4 || img.Bounds().Dy() != 4 {
		t.Errorf("bounds = %v, want 4x4", img.Bounds())
	}

	// Hand-built PNG and GIF headers declaring 60000 x 60000 are refused
	// before decoding the pixels.
	for name, data := range map[string][]byte{
		"png": pngHeader(60000, 60000),
		"gif": gifHeader(60000, 60000),
	} {
		if _, err := DecodeImage(data); !errors.Is(err, ErrImageTooLarge) {
			t.Errorf("%s oversized header: err = %v, want ErrImageTooLarge", name, err)
		}
	}

	// An image of 16384 x 1 passes the side limit.
	wide := image.NewRGBA(image.Rect(0, 0, MaxImageSide, 1))
	buf.Reset()
	if err := png.Encode(&buf, wide); err != nil {
		t.Fatal(err)
	}
	got, err := DecodeImage(buf.Bytes())
	if err != nil {
		t.Fatalf("16384x1: %v", err)
	}
	if got.Bounds().Dx() != MaxImageSide || got.Bounds().Dy() != 1 {
		t.Errorf("bounds = %v, want %dx1", got.Bounds(), MaxImageSide)
	}

	// Truncated data returns an ordinary error, not ErrImageTooLarge.
	if _, err := DecodeImage(buf.Bytes()[:16]); err == nil {
		t.Error("truncated PNG decoded")
	} else if errors.Is(err, ErrImageTooLarge) {
		t.Errorf("truncated PNG: err = %v, want ordinary error", err)
	}
}
