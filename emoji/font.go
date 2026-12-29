//go:build !js

package emoji

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"io"
	"math"
	"slices"

	"github.com/go-text/typesetting/di"
	"github.com/go-text/typesetting/font"
	ot "github.com/go-text/typesetting/font/opentype"
	"github.com/go-text/typesetting/language"
	"github.com/go-text/typesetting/shaping"
	"golang.org/x/image/draw"
	"golang.org/x/image/math/fixed"

	"github.com/ricochet2200/glimmer/canvas"
)

// This file reads the pictures of a bitmap emoji font: the sbix table of Apple's
// and the CBDT table of Noto's. The shaper turns a sequence into the font's one
// glyph for it, as it does for letters.

// neededTables are the tables a cluster's glyphs and their pictures come from.
// Apple's file is 190 MB, nearly all of it the sbix table, which pictureFont
// reads glyph by glyph instead.
var neededTables = []string{"CBDT", "CBLC", "GDEF", "GPOS", "GSUB", "OS/2", "cmap", "head", "hhea", "hmtx", "maxp", "morx"}

// pictureFont is an emoji font.
//
// **invariant:** it is used by one goroutine at a time, as canvas uses an
// EmojiSource: the shaper and the face keep scratch space.
type pictureFont struct {
	face   *font.Face
	sbix   *sbixStrike // nil when the pictures are in CBDT
	shaper shaping.HarfbuzzShaper
}

// placedGlyph is a glyph of a cluster at its pen position, in ems.
type placedGlyph struct {
	gid  font.GID
	x, y float64
}

// placedPicture is a glyph's picture and the box it fills, in ems with y
// downwards from the baseline.
type placedPicture struct {
	img            image.Image
	x0, y0, x1, y1 float64
}

var errNoPictures = errors.New("emoji: the font holds no pictures this package reads")

// openPictureFont reads the font in r, the first of a collection. r stays in use
// as long as the font.
func openPictureFont(r io.ReaderAt) (*pictureFont, error) {
	dir, err := fontTables(r)
	if err != nil {
		return nil, err
	}
	var tables []ot.Table
	for _, tag := range neededTables {
		if t, ok := dir[tag]; ok {
			data := make([]byte, t.Size())
			if _, err := io.ReadFull(t, data); err != nil {
				return nil, err
			}
			tables = append(tables, ot.Table{Tag: ot.MustNewTag(tag), Content: data})
		}
	}
	face, err := font.ParseTTF(bytes.NewReader(ot.WriteTTF(tables)))
	if err != nil {
		return nil, err
	}
	f := &pictureFont{face: face}
	face.SetPpem(canvas.EmojiPictureSize, canvas.EmojiPictureSize)
	if t, ok := dir["sbix"]; ok {
		if f.sbix, err = largestStrike(t); err != nil {
			return nil, err
		}
	} else if _, ok := dir["CBDT"]; !ok {
		return nil, errNoPictures
	}
	return f, nil
}

// fontTables is the table directory of the font in r, or of the first one when
// it is a collection.
func fontTables(r io.ReaderAt) (map[string]*io.SectionReader, error) {
	var head [16]byte
	if _, err := r.ReadAt(head[:], 0); err != nil {
		return nil, err
	}
	start := int64(0)
	if string(head[:4]) == "ttcf" {
		start = int64(binary.BigEndian.Uint32(head[12:]))
		if _, err := r.ReadAt(head[:12], start); err != nil {
			return nil, err
		}
	}
	const headSize, recordSize = 12, 16
	records := make([]byte, recordSize*int(binary.BigEndian.Uint16(head[4:])))
	if _, err := r.ReadAt(records, start+headSize); err != nil {
		return nil, err
	}
	dir := map[string]*io.SectionReader{}
	for ; len(records) > 0; records = records[recordSize:] {
		offset, size := binary.BigEndian.Uint32(records[8:]), binary.BigEndian.Uint32(records[12:])
		dir[string(records[:4])] = io.NewSectionReader(r, int64(offset), int64(size))
	}
	return dir, nil
}

// shape returns the glyphs that draw cluster, or nil when the font has no
// picture for some of it.
func (f *pictureFont) shape(cluster string) []placedGlyph {
	const size = 100 // pixels; positions are handed on in ems
	text := []rune(cluster)
	out := f.shaper.Shape(shaping.Input{
		Text: text, RunEnd: len(text),
		Direction: di.DirectionLTR,
		Face:      f.face,
		Size:      fixed.I(size),
		Script:    language.Common,
	})
	em := func(v fixed.Int26_6) float64 { return float64(v) / 64 / size }
	var glyphs []placedGlyph
	pen := 0.0
	for _, g := range out.Glyphs {
		switch {
		case f.hasPicture(g.GlyphID):
			glyphs = append(glyphs, placedGlyph{gid: g.GlyphID, x: pen + em(g.XOffset), y: -em(g.YOffset)})
		case g.XAdvance != 0:
			return nil // a letter, or the box for a character the font lacks
		}
		pen += em(g.XAdvance)
	}
	return glyphs
}

func (f *pictureFont) hasPicture(gid font.GID) bool {
	if f.sbix != nil {
		_, data := f.sbix.glyph(gid, false)
		return data != nil
	}
	_, ok := f.face.GlyphData(gid).(font.GlyphBitmap)
	return ok
}

// glyphPicture reads the picture of g.
func (f *pictureFont) glyphPicture(g placedGlyph) (placedPicture, bool) {
	if f.sbix != nil {
		return f.sbix.picture(g)
	}
	data, ok := f.face.GlyphData(g.gid).(font.GlyphBitmap)
	if !ok || data.Format != font.PNG {
		return placedPicture{}, false
	}
	ext, ok := f.face.GlyphExtents(g.gid)
	if !ok {
		return placedPicture{}, false
	}
	img, err := canvas.DecodeImage(data.Data)
	if err != nil {
		return placedPicture{}, false
	}
	upem := float64(f.face.Upem())
	x0, y0 := g.x+float64(ext.XBearing)/upem, g.y-float64(ext.YBearing)/upem
	return placedPicture{img: img, x0: x0, y0: y0, x1: x0 + float64(ext.Width)/upem, y1: y0 - float64(ext.Height)/upem}, true
}

// picture draws the glyphs of cluster into one square picture. Most clusters are
// one glyph; two people of different skin tones are two halves, and a sequence
// the font has no glyph for is its members side by side.
func (f *pictureFont) picture(cluster string) image.Image {
	var pics []placedPicture
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, g := range f.shape(cluster) {
		p, ok := f.glyphPicture(g)
		if !ok {
			return nil
		}
		pics = append(pics, p)
		x0, y0, x1, y1 = min(x0, p.x0), min(y0, p.y0), max(x1, p.x1), max(y1, p.y1)
	}
	if len(pics) == 0 {
		return nil
	}
	if len(pics) == 1 {
		return pics[0].img
	}
	const side = canvas.EmojiPictureSize
	scale := side / max(x1-x0, y1-y0)
	left, top := (side-scale*(x1-x0))/2, (side-scale*(y1-y0))/2
	out := image.NewRGBA(image.Rect(0, 0, side, side))
	px := func(v float64) int { return int(math.Round(v)) }
	for _, p := range pics {
		at := image.Rect(px(left+scale*(p.x0-x0)), px(top+scale*(p.y0-y0)), px(left+scale*(p.x1-x0)), px(top+scale*(p.y1-y0)))
		draw.CatmullRom.Scale(out, at, p.img, p.img.Bounds(), draw.Over, nil)
	}
	return out
}

// sbixStrike is the largest set of pictures in an sbix table, read from the file
// one glyph at a time.
type sbixStrike struct {
	table   *io.SectionReader
	start   int64
	ppem    float64
	glyphs  int      // how many the offsets cover
	offsets []uint32 // glyph → its record, from start; one more than glyphs
}

// largestStrike finds the strike of the most pixels per em in table.
func largestStrike(table *io.SectionReader) (*sbixStrike, error) {
	var head [8]byte
	if _, err := table.ReadAt(head[:], 0); err != nil {
		return nil, err
	}
	count := int64(binary.BigEndian.Uint32(head[4:]))
	if count == 0 || count > table.Size()/4 {
		return nil, errNoPictures
	}
	starts := make([]byte, 4*count)
	if _, err := table.ReadAt(starts, 8); err != nil {
		return nil, err
	}
	s := &sbixStrike{table: table}
	for ; len(starts) > 0; starts = starts[4:] {
		start := int64(binary.BigEndian.Uint32(starts))
		var ppem [2]byte
		if _, err := table.ReadAt(ppem[:], start); err != nil {
			return nil, err
		}
		if v := float64(binary.BigEndian.Uint16(ppem[:])); v > s.ppem {
			s.start, s.ppem = start, v
		}
	}
	if s.ppem == 0 {
		return nil, errNoPictures
	}
	// The table does not say how many glyphs there are, but the first record
	// starts where the offsets end.
	var first [4]byte
	if _, err := table.ReadAt(first[:], s.start+4); err != nil {
		return nil, err
	}
	raw := int64(binary.BigEndian.Uint32(first[:])) - 4
	if raw < 8 || raw > 4*(math.MaxUint16+2) {
		return nil, errNoPictures
	}
	offsets := make([]byte, raw)
	if _, err := table.ReadAt(offsets, s.start+4); err != nil {
		return nil, err
	}
	for b := range slices.Chunk(offsets[:raw/4*4], 4) {
		s.offsets = append(s.offsets, binary.BigEndian.Uint32(b))
	}
	s.glyphs = len(s.offsets) - 1
	return s, nil
}

// sbixRecord is the head of a glyph's record.
type sbixRecord struct {
	x, y    float64 // the picture's lower left corner from the origin, in pixels
	flipped bool    // the picture is mirrored
}

// maxPictureBytes bounds the record of one glyph; Apple's largest are under a
// tenth of it.
const maxPictureBytes = 1 << 20

// glyph reads the record of gid, following references to another glyph's. data
// is nil when there is no picture, and only the first byte when whole is false.
func (s *sbixStrike) glyph(gid font.GID, whole bool) (rec sbixRecord, data []byte) {
	for range 4 { // references do not chain further
		if int64(gid) >= int64(s.glyphs) {
			return sbixRecord{}, nil
		}
		from, to := s.offsets[gid], s.offsets[gid+1]
		const headSize = 8
		if to <= from+headSize || to-from > maxPictureBytes {
			return sbixRecord{}, nil
		}
		size := to - from
		if !whole {
			size = headSize + 2 // enough for a reference
		}
		if size > to-from {
			size = to - from
		}
		raw := make([]byte, size)
		if _, err := s.table.ReadAt(raw, s.start+int64(from)); err != nil {
			return sbixRecord{}, nil
		}
		switch kind := string(raw[4:headSize]); kind {
		case "dupe", "flip": // flip is Apple's own: the glyph seen in a mirror
			if len(raw) < headSize+2 {
				return sbixRecord{}, nil
			}
			gid = font.GID(binary.BigEndian.Uint16(raw[headSize:]))
			rec.flipped = rec.flipped != (kind == "flip")
			continue
		case "png ", "jpg ", "tiff":
			rec.x = float64(int16(binary.BigEndian.Uint16(raw)))
			rec.y = float64(int16(binary.BigEndian.Uint16(raw[2:])))
			return rec, raw[headSize:]
		}
		return sbixRecord{}, nil
	}
	return sbixRecord{}, nil
}

// picture decodes the picture of g.
func (s *sbixStrike) picture(g placedGlyph) (placedPicture, bool) {
	rec, data := s.glyph(g.gid, true)
	if data == nil {
		return placedPicture{}, false
	}
	img, err := canvas.DecodeImage(data)
	if err != nil {
		return placedPicture{}, false
	}
	if rec.flipped {
		img = mirrored(img)
	}
	w, h := float64(img.Bounds().Dx())/s.ppem, float64(img.Bounds().Dy())/s.ppem
	x0, y1 := g.x+rec.x/s.ppem, g.y-rec.y/s.ppem
	return placedPicture{img: img, x0: x0, y0: y1 - h, x1: x0 + w, y1: y1}, true
}

// mirrored is img with left and right exchanged.
func mirrored(img image.Image) image.Image {
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := range b.Dy() {
		for x := range b.Dx() {
			out.Set(b.Dx()-1-x, y, img.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return out
}
