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
// Geist and Geist Italic also carry the thirteen keyboard symbols shortcut
// text shows on a Mac (⌘ ⌥ ⌃ ⇧ ⌫ ⌦ ⎋ ↩ ⇥ ← → ↑ ↓), taken from Inter under
// OFL 1.1 (OFL-Inter.txt) and merged into both cuts. They are compile-time
// data like every embedded font: tools/add_key_symbols.py subsets Inter 4.1
// into the committed InterKeySymbols.ttf and merges that, so rerun
// `python3 tools/add_key_symbols.py subset` then `... merge` (fontTools
// required) only when the symbols change.
//
// **invariant:** the embedded bytes are immutable; callers must treat them as
// read-only.
package fonts
