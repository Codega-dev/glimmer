// Package docx provides the Word .docx flavor for the glimmer editor:
// the markdown node model with a binary side channel (OpenDocx in,
// SaveDocx out) plus comment threads, tracked-change marks, and carried
// foreign parts.
//
// It is a leaf package: importing it registers the FlavorKindDocx
// default flavor (via editors.RegisterFlavorKind) and the Editor "Word
// Document" variant, and pulls archive/zip, encoding/xml and the x/image
// BMP/TIFF/WebP codecs into the binary. Consumers that want none of that
// (wasm, TinyGo, minimal CLIs) simply do not import it: the base editors
// package degrades FlavorKindDocx to plain text.
//
// **invariant:** the registered default flavor carries no host state; a
// flavor belongs to one open document — parsing another archive replaces
// its images, comments and carried parts, so open each file with OpenDocx;
// media resolve from that archive with an optional host OnLoadImage
// fallback wired before OpenDocx/ParseDocx.
package docx
