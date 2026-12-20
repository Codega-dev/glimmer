package canvas

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
)

// EncodedImage is the optional extension of an image that still holds the
// file it was read from. The PDF surface embeds a JPEG file as it is, with no
// second loss, and reads any other file when its page is written and drops the
// pixels right after, so a long document never holds more than one page's
// pictures.
//
// A file that does not decode, or holds more than 128 million pixels, is not
// drawn.
//
// **invariant:** EncodedData returns the whole file in a format the program
// has a decoder registered for, and Bounds agrees with it.
type EncodedImage interface {
	image.Image
	EncodedData() []byte
}

// pdfImage is one image object of a document: compressed samples and, for a
// picture with transparency, a mask.
type pdfImage struct {
	w, h   int
	space  string // /DeviceRGB or /DeviceGray
	filter string // the /Filter and /DecodeParms entries
	data   []byte
	mask   *pdfImage
}

// maxImagePixels bounds a picture: a file of a few bytes can ask for more memory
// than the machine has, and no sheet shows this many.
const maxImagePixels = 1 << 27

// checkImageSize refuses a picture with no area or too many pixels.
func checkImageSize(w, h int) error {
	if w <= 0 || h <= 0 || w > maxImagePixels/h {
		return fmt.Errorf("canvas: a picture of %d by %d pixels cannot be embedded", w, h)
	}
	return nil
}

// photoGain is how much smaller the lossy form must be before a picture is
// stored with loss: a screenshot or a drawing stays exact, a photograph does
// not cost megabytes.
const photoGain = 2.5

// photoQuality is the JPEG quality of a picture stored with loss.
const photoQuality = 88

// tintKey names one recoloured glyph of a document.
type tintKey struct {
	src  *image.RGBA
	tint color.RGBA
}

// tinted is src recoloured by tint. An icon set hands out one image per glyph
// and size, so a glyph used on every line of a document is recoloured once.
func (d *PDFDocument) tinted(src image.Image, tint color.Color) image.Image {
	glyph, ok := src.(*image.RGBA)
	if !ok {
		return pdfTint(src, tint)
	}
	key := tintKey{src: glyph, tint: Premultiply(tint)}
	if out, ok := d.tints[key]; ok {
		return out
	}
	out := pdfTint(src, tint)
	d.tints[key] = out
	d.shared[out] = -1
	return out
}

// imageIndex returns the document index of img, encoding it on first sight.
// The same picture drawn on many pages is stored once.
func (d *PDFDocument) imageIndex(img image.Image) (int, bool) {
	glyph, _ := img.(*image.RGBA)
	if i, ok := d.shared[glyph]; ok && i >= 0 {
		return i, true
	}
	i, ok := d.encodeImage(img)
	if _, shared := d.shared[glyph]; shared && ok {
		d.shared[glyph] = i
	}
	return i, ok
}

// encodeImage is imageIndex for a picture not drawn from the tint cache: it
// finds the same content by its hash, or stores it.
func (d *PDFDocument) encodeImage(img image.Image) (int, bool) {
	if enc, ok := img.(EncodedImage); ok {
		data := enc.EncodedData()
		key := sha256.Sum256(data)
		if i, ok := d.imageByKey[key]; ok {
			return i, i >= 0
		}
		pi, err := filePDFImage(data)
		if err != nil {
			d.imageByKey[key] = -1 // asked again on every sheet it is on
			return 0, false
		}
		return d.addImage(key, pi), true
	}
	px, err := pixelsOf(img)
	if err != nil {
		return 0, false
	}
	key := px.key()
	if i, ok := d.imageByKey[key]; ok {
		return i, true
	}
	pi, err := px.encode()
	if err != nil {
		return 0, false
	}
	return d.addImage(key, pi), true
}

// filePDFImage turns an image file into an image object.
func filePDFImage(data []byte) (*pdfImage, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if err := checkImageSize(cfg.Width, cfg.Height); err != nil {
		return nil, err
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if pi := jpegFile(data); pi != nil {
		return pi, nil
	}
	px, err := pixelsOf(img)
	if err != nil {
		return nil, err
	}
	return px.encode()
}

func (d *PDFDocument) addImage(key [sha256.Size]byte, pi *pdfImage) int {
	d.images = append(d.images, pi)
	d.imageByKey[key] = len(d.images) - 1
	return len(d.images) - 1
}

// jpegFile wraps a gray or colour JPEG file unchanged, or returns nil for
// anything else (a CMYK JPEG is re-encoded: its polarity is a guess).
func jpegFile(data []byte) *pdfImage {
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	pi := &pdfImage{w: cfg.Width, h: cfg.Height, filter: "/Filter /DCTDecode", data: data}
	switch cfg.ColorModel {
	case color.GrayModel:
		pi.space = "/DeviceGray"
	case color.YCbCrModel:
		pi.space = "/DeviceRGB"
	case color.RGBAModel:
		// The components are red, green and blue as they are. Without an Adobe
		// marker that says so, a reader would take them for luma and chroma.
		pi.space = "/DeviceRGB"
		pi.filter += " /DecodeParms << /ColorTransform 0 >>"
	default:
		return nil
	}
	return pi
}

// pdfPixels is a picture as a PDF stores it: opaque colour, and the
// transparency beside it (nil when there is none).
type pdfPixels struct {
	rgb   *image.NRGBA
	alpha *image.Gray
}

// pixelsOf separates img's colour from its transparency. A pixel nobody sees
// takes the colour of the one before it: a reader that shrinks a picture mixes
// neighbours, and black there would draw a dark edge.
func pixelsOf(img image.Image) (pdfPixels, error) {
	b := img.Bounds()
	if err := checkImageSize(b.Dx(), b.Dy()); err != nil {
		return pdfPixels{}, err
	}
	px := pdfPixels{rgb: image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))}
	px.alpha = image.NewGray(px.rgb.Rect)
	opaque, seen := true, false
	var ink color.NRGBA
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			c := color.NRGBAModel.Convert(img.At(b.Min.X+x, b.Min.Y+y)).(color.NRGBA)
			px.alpha.Pix[px.alpha.PixOffset(x, y)] = c.A
			if c.A != 0xff {
				opaque = false
			}
			if c.A != 0 {
				ink = color.NRGBA{R: c.R, G: c.G, B: c.B, A: 0xff}
				if !seen {
					seen = true
					for i := range y*b.Dx() + x {
						px.rgb.SetNRGBA(i%b.Dx(), i/b.Dx(), ink)
					}
				}
			}
			px.rgb.SetNRGBA(x, y, color.NRGBA{R: ink.R, G: ink.G, B: ink.B, A: 0xff})
		}
	}
	if opaque {
		px.alpha = nil
	}
	return px, nil
}

// key identifies the picture by its content.
func (px pdfPixels) key() (key [sha256.Size]byte) {
	h := sha256.New()
	fmt.Fprint(h, px.rgb.Rect)
	h.Write(px.rgb.Pix)
	if px.alpha != nil {
		h.Write(px.alpha.Pix)
	}
	h.Sum(key[:0])
	return key
}

// encode stores the picture without loss, or as a JPEG when that is photoGain
// times smaller. Transparency goes into a mask without loss.
func (px pdfPixels) encode() (*pdfImage, error) {
	rgb := px.rgb
	out, err := flatePDFImage(rgb, 3, "/DeviceRGB")
	if err != nil {
		return nil, err
	}
	var jpg bytes.Buffer
	if err := jpeg.Encode(&jpg, rgb, &jpeg.Options{Quality: photoQuality}); err != nil {
		return nil, err
	}
	if float64(jpg.Len())*photoGain < float64(len(out.data)) {
		out.filter, out.data = "/Filter /DCTDecode", jpg.Bytes()
	}
	if px.alpha != nil {
		if out.mask, err = flatePDFImage(px.alpha, 1, "/DeviceGray"); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// flatePDFImage compresses img's samples without loss. A PNG's image data is
// exactly a PDF Flate stream with the PNG row predictors, so the standard
// library's encoder does the work.
func flatePDFImage(img image.Image, channels int, space string) (*pdfImage, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	b := img.Bounds()
	out := &pdfImage{w: b.Dx(), h: b.Dy(), space: space,
		filter: fmt.Sprintf("/Filter /FlateDecode /DecodeParms << /Predictor 15 /Colors %d /Columns %d >>", channels, b.Dx())}
	const signature, chunkHead, chunkTail = 8, 8, 4
	for raw := buf.Bytes()[signature:]; len(raw) >= chunkHead; {
		n := int(binary.BigEndian.Uint32(raw))
		if string(raw[4:chunkHead]) == "IDAT" {
			out.data = append(out.data, raw[chunkHead:chunkHead+n]...)
		}
		raw = raw[chunkHead+n+chunkTail:]
	}
	return out, nil
}

// dict is the image's stream dictionary without /Length.
func (pi *pdfImage) dict(maskID int) string {
	mask := ""
	if maskID != 0 {
		mask = fmt.Sprintf(" /SMask %d 0 R", maskID)
	}
	return fmt.Sprintf("/Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace %s /BitsPerComponent 8 %s%s",
		pi.w, pi.h, pi.space, pi.filter, mask)
}
