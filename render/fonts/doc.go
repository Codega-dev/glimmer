// Package fonts embeds the typefaces glimmer renders with (SIL Open Font
// License) as raw bytes via go:embed, so no font files are needed at
// runtime. The three families are variable fonts (a `wght` axis), one upright
// + one italic file each:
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
<<<<<<< 5ce589e16fb1a2b05b19d09eaae64607a67c1455
=======
// InterFallback-*.ttf is the fallback font: Greek and common technical signs for
// text whose own face lacks them (canvas.SplitFallback). It is Inter 4.001 under
// OFL 1.1 (OFL-Inter.txt), in Medium, SemiBold, Bold and Medium Italic, each file
// cut from the static Inter-<style>.ttf with HarfBuzz's hb-subset:
//
//	hb-subset --no-hinting --layout-features=kern,mark,mkmk,ccmp,locl \
//	  --unicodes=0020,0300-0304,0306-0308,030A-030C,0313,0314,0331,0342,0345,0370-03FF,2070-209F,2190-21FF,2200-22FF,2300,2103,2109,2113,211E,25A0-25FF,2605,2606,2610-2612,26A0,2713-2718 \
//	  --output-file=InterFallback-<style>.ttf Inter-<style>.ttf
//
// Inter has no glyph for some code points in those ranges, such as ∇ ∈ ∪ ✔.
//
>>>>>>> 97d8f12b2dbd4f2e5ff61172727a818d388046de
// **invariant:** the embedded bytes are immutable; callers must treat them as
// read-only.
package fonts
