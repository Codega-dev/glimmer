// Package fonts embeds the typefaces glimmer renders with (SIL Open Font
// License) as raw bytes via go:embed, so no font files are needed at
// runtime. The shipped cuts are variable fonts (a `wght` axis), one upright
// + one italic file per family:
//
//   - Geist          (sans, body/UI)      Geist-Variable / Geist-Italic-Variable
//   - Geist Mono     (mono, code)         GeistMono-Variable / GeistMono-Italic-Variable
//   - Roboto Serif   (serif, headings)    RobotoSerif-Variable / RobotoSerif-Italic-Variable
//
// Roboto Serif is subset to Latin + punctuation and axis-pinned to wght.
// render (gotext_face.go) loads these via Optional and drives weight off
// the wght axis — so a theme dials thickness per role instead of bundling
// a file per weight.
//
// **invariant:** the embedded bytes are immutable; callers must treat them as
// read-only.
package fonts
