package render

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
)

// drawBundled draws s at baseline (x, y) in a bundled family/size/weight/slant,
// through the surface's own backend face (ebiten honours weight; CPU is regular).
func drawBundled(dst canvas.Surface, s string, x, y int, col color.Color, fam Family, em float64, weight int, italic bool) {
	if s == "" {
		return
	}
	dst.DrawText(s, dst.NewFace(fam, em, weight, italic), image.Pt(x, y), col)
}

// TabVisualWidth is how many monospace cells a tab character occupies
// when measured / rendered. Held as a single global so caret math and
// glyph rendering agree.
const TabVisualWidth = 4

// ExpandTabs replaces each `\t` in s with TabVisualWidth spaces. Used
// at paint time so monospace fonts render tabs as visible whitespace
// instead of the missing-glyph box.
func ExpandTabs(s string) string {
	if s == "" {
		return s
	}
	hasTab := false
	for _, r := range s {
		if r == '\t' {
			hasTab = true
			break
		}
	}
	if !hasTab {
		return s
	}
	out := make([]rune, 0, len(s)+TabVisualWidth)
	for _, r := range s {
		if r == '\t' {
			for i := 0; i < TabVisualWidth; i++ {
				out = append(out, ' ')
			}
			continue
		}
		out = append(out, r)
	}
	return string(out)
}

// weightForAttr resolves a run's weight: an explicit Weight wins, else
// Bold maps to 700 and the default is 400.
func weightForAttr(attr TextAttr) int {
	if attr.Weight > 0 {
		return attr.Weight
	}
	if attr.Bold {
		return WeightBold
	}
	return WeightRegular
}

// MeasureTextWidth is the fixed-cell monospace width (tabs = TabVisualWidth
// cells). The editor's code caret relies on this constant-advance model.
func MeasureTextWidth(value string) int {
	cells := 0
	for _, r := range value {
		if r == '\t' {
			cells += TabVisualWidth
			continue
		}
		cells++
	}
	return cells * BasicGlyphAdvance
}

func MeasureTextWidthScaled(value string, scale float64) int {
	if scale <= 0 {
		scale = 1
	}
	if scale == 1 {
		return MeasureTextWidth(value)
	}
	adv := MainGlyphAdvanceAtScale(scale)
	cells := 0
	for _, r := range value {
		if r == '\t' {
			cells += TabVisualWidth
			continue
		}
		cells++
	}
	return cells * adv
}

// MeasureUITextWidth measures s in the default UI (sans) face — the bound Body
// role's size (see SetUITextSizes).
func MeasureUITextWidth(value string) int {
	return faceAdvanceWidth(gotextFace(FamilySans, uiEmPx, WeightRegular, false), value)
}

// MeasureUITextWidthSmall measures s in the small sans face — the bound Label
// role's size.
func MeasureUITextWidthSmall(value string) int {
	return faceAdvanceWidth(gotextFace(FamilySans, uiEmSmallPx, WeightRegular, false), value)
}

// MeasureUITextWidthBold measures s in the bold sans face at body size — the
// measure that pairs with DrawUITextBold so bold labels centre exactly.
func MeasureUITextWidthBold(value string) int {
	return faceAdvanceWidth(gotextFace(FamilySans, uiEmPx, WeightBold, false), value)
}

// UITextPrefixOffsets returns len([]rune(value))+1 cumulative pen offsets for
// value in the body-size UI face — the same numbers MeasureUITextWidth would
// report for each prefix, from ONE shaping pass.
//
// Word-wrapping asks for a prefix width once per candidate break. Answering
// each with MeasureUITextWidth re-shapes a fresh substring, so wrapping an
// n-rune paragraph costs n shapings of average length n/2, and every substring
// is a distinct key that misses the advance memo and evicts the entries other
// widgets rely on. One offsets array answers all of them by subtraction.
func UITextPrefixOffsets(value string) []int {
	return gotextFace(FamilySans, uiEmPx, WeightRegular, false).CaretOffsets(value)
}

// RichTextPrefixOffsets is UITextPrefixOffsets for a TextAttr-styled run,
// resolved through the same face MeasureRichText and DrawRichStyledText use.
//
// Returns nil when the attr's face expands tabs, because expansion changes the
// rune count: the offsets would no longer be indexable by the caller's own rune
// positions, which is the entire contract. A nil result means "no fast path" —
// callers fall back to measuring each prefix.
func RichTextPrefixOffsets(s string, attr TextAttr) []int {
	if s == "" {
		return []int{0}
	}
	attr = EnsureAttrDefaults(attr)
	fam := FamilyMono
	if attr.Proportional {
		fam = attr.Family
	}
	if fam == FamilyMono && attr.FontFamily == "" && ExpandTabs(s) != s {
		return nil
	}
	return faceForAttr(attr).CaretOffsets(s)
}

// DrawBasicText draws monospace text with y as the baseline.
func DrawBasicText(dst canvas.Surface, value string, x, y int, col color.Color) {
	drawBundled(dst, ExpandTabs(value), x, y, col, FamilyMono, baseEmPx, WeightRegular, false)
}

// DrawUIText draws proportional sans text with y as the baseline, in the
// default UI face — the bound Body role's size (see SetUITextSizes).
func DrawUIText(dst canvas.Surface, value string, x, y int, col color.Color) {
	drawBundled(dst, value, x, y, col, FamilySans, uiEmPx, WeightRegular, false)
}

// DrawUITextStruck draws proportional sans text with a strikethrough line
// through its x-height — the "done" treatment for a completed checkbox task
// label. y is the baseline; the strike geometry matches DrawRichStyledText's
// so a struck run and a struck label read identically.
func DrawUITextStruck(dst canvas.Surface, value string, x, y int, col color.Color) {
	face := dst.NewFace(canvas.FamilySans, uiEmPx, WeightRegular, false)
	dst.DrawText(value, face, image.Pt(x, y), col)
	if w := face.Advance(value); w > 0 {
		strikeY := y - face.Ascent()/3
		dst.FillRect(image.Rect(x, strikeY, x+w, strikeY+1), col)
	}
}

// DrawUITextSmall draws the small sans face (badge counts, etc.) — the bound
// Label role's size.
func DrawUITextSmall(dst canvas.Surface, value string, x, y int, col color.Color) {
	drawBundled(dst, value, x, y, col, FamilySans, uiEmSmallPx, WeightRegular, false)
}

// DrawUITextBold draws bold sans via the wght axis (no overstrike), at the
// default UI face's size.
func DrawUITextBold(dst canvas.Surface, value string, x, y int, col color.Color) {
	drawBundled(dst, value, x, y, col, FamilySans, uiEmPx, WeightBold, false)
}

// UITextSmallAttr is the TextAttr DrawUITextSmall paints with — the small
// (Label-role) sans face at regular weight. Hand it to DrawTextHalo (or the
// measuring functions) so a halo or a measure sits exactly behind the small
// text, whatever em the bound Label role currently resolves to.
func UITextSmallAttr() TextAttr {
	return TextAttr{Proportional: true, Family: FamilySans, EmPx: uiEmSmallPx}
}

// UITextBoldAttr is the TextAttr DrawUITextBold paints with — the default UI
// (Body-role) sans face at bold weight. Hand it to DrawTextHalo (or the
// measuring functions) so a halo or a measure sits exactly behind bold body
// text, whatever em the bound Body role currently resolves to.
func UITextBoldAttr() TextAttr {
	return TextAttr{Proportional: true, Family: FamilySans, EmPx: uiEmPx, Bold: true}
}

// DrawTextHalo strokes value's glyph outlines at width in colour c, behind
// where the matching draw (DrawRichStyledText, or a DrawUIText* with the same
// attr) fills them. A halo is drawn BEFORE its text, in the colour of the
// ground the text sits on, so a crossing mark is cut back around the glyphs —
// one helper for Sankey, funnel and chart labels that sit on marks. Strokes
// are round-joined and capped, the fixed Surface.Stroke style.
//
// The face resolves through attr exactly like the paint path (faceForAttr,
// weight applied); y is the baseline, as every draw here takes it. A face
// whose outlines cannot be read (a custom resolver's non-CPU face) draws no
// halo rather than a wrong one.
func DrawTextHalo(dst canvas.Surface, value string, x, y int, attr TextAttr, width int, c color.Color) {
	if dst == nil || value == "" || width <= 0 {
		return
	}
	p := canvas.TextPath(faceForAttr(attr), value, image.Pt(x, y))
	if p == nil {
		return
	}
	dst.Stroke(p, float64(width), c)
}

func DrawUITextScaled(dst canvas.Surface, value string, x, y int, col color.Color, scale float64) {
	drawBundled(dst, value, x, y, col, FamilySans, emForScale(scale), WeightRegular, false)
}

func DrawUITextBoldScaled(dst canvas.Surface, value string, x, y int, col color.Color, scale float64) {
	drawBundled(dst, value, x, y, col, FamilySans, emForScale(scale), WeightBold, false)
}

// MeasureUITextScaled returns the advance of value in family fam at the
// given scale, weight, and slant — measured in the same face the paint path
// uses so caret/wrap and rendering never diverge.
func MeasureUITextScaled(value string, scale float64, fam Family, weight int, italic bool) int {
	if value == "" {
		return 0
	}
	return faceAdvanceWidth(gotextFace(fam, emForScale(scale), weight, italic), value)
}

// UITextCaretOffsets returns rune-boundary X offsets for s in the default UI
// face (kerning-aware, rune-accurate). Used by single-line inputs.
func UITextCaretOffsets(s string) []int {
	return faceCaretOffsets(gotextFace(FamilySans, uiEmPx, WeightRegular, false), s)
}

// UITextColumnAt is the inverse of UITextCaretOffsets: the rune column whose
// caret X is nearest to x pixels from the string start.
func UITextColumnAt(s string, x int) int {
	offs := UITextCaretOffsets(s)
	if x <= 0 {
		return 0
	}
	for i := 1; i < len(offs); i++ {
		if x < (offs[i-1]+offs[i])/2 {
			return SnapGrapheme([]rune(s), i-1)
		}
	}
	return len(offs) - 1
}

// RichTextCaretOffsets returns rune-boundary X offsets for s in the exact face
// MeasureRichText / DrawRichStyledText paint attr with — the variant-aware
// companion to UITextCaretOffsets. An editable label rendered in a text style
// variant (custom family / weight / em) must place its caret and map its
// clicks through these; the default UI face used by UITextCaretOffsets has a
// different advance, so the caret would drift ahead of the styled glyphs.
func RichTextCaretOffsets(s string, attr TextAttr) []int {
	return faceCaretOffsets(faceForAttr(EnsureAttrDefaults(attr)), s)
}

// RichTextColumnAt is the inverse of RichTextCaretOffsets: the rune column
// whose caret X is nearest to x pixels from the start, measured in attr's face.
func RichTextColumnAt(s string, x int, attr TextAttr) int {
	if x <= 0 {
		return 0
	}
	offs := RichTextCaretOffsets(s, attr)
	for i := 1; i < len(offs); i++ {
		if x < (offs[i-1]+offs[i])/2 {
			return SnapGrapheme([]rune(s), i-1)
		}
	}
	return len(offs) - 1
}

// UICaretOffsets returns len([]rune(s))+1 cumulative pixel X offsets for s
// in family fam at the given scale/weight/slant. Rune-accurate (ligatures
// disabled in the engine) and kerning-aware, so caret and selection
// geometry line up exactly with the drawn glyphs. The variable-width caret
// primitive for proportional editor flavors.
func UICaretOffsets(s string, scale float64, fam Family, weight int, italic bool) []int {
	return faceCaretOffsets(gotextFace(fam, emForScale(scale), weight, italic), s)
}

// FitTextWithEllipsis returns s when it fits within maxW at the monospace
// advance, else the longest prefix + "…" that fits.
func FitTextWithEllipsis(s string, maxW int) string {
	if maxW <= 0 {
		return ""
	}
	if MeasureTextWidth(s) <= maxW {
		return s
	}
	const ellipsis = "…"
	ellW := MeasureTextWidth(ellipsis)
	if maxW < ellW {
		return ""
	}
	advance := BasicGlyphAdvance
	if advance <= 0 {
		return ellipsis
	}
	runes := []rune(s)
	n := (maxW - ellW) / advance
	if n < 0 {
		n = 0
	}
	if n > len(runes) {
		n = len(runes)
	}
	return string(runes[:n]) + ellipsis
}

// FitRichTextWithEllipsis is FitUITextWithEllipsis measured in the face attr
// resolves to. Fitting against a lighter face than the one that paints lets the
// "fitted" string overflow anyway, so styled text must fit through its own attr.
func FitRichTextWithEllipsis(s string, maxW int, attr TextAttr) string {
	if maxW <= 0 {
		return ""
	}
	attr = EnsureAttrDefaults(attr)
	if MeasureRichText(s, attr) <= maxW {
		return s
	}
	const ellipsis = "…"
	ellW := MeasureRichText(ellipsis, attr)
	if maxW < ellW {
		return ""
	}
	runes := []rune(s)
	lo, hi := 0, len(runes)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if MeasureRichText(string(runes[:mid]), attr)+ellW <= maxW {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return string(runes[:SnapGrapheme(runes, lo)]) + ellipsis
}

// FitUITextWithEllipsis is FitTextWithEllipsis for the proportional sans face.
func FitUITextWithEllipsis(s string, maxW int) string {
	if maxW <= 0 {
		return ""
	}
	if MeasureUITextWidth(s) <= maxW {
		return s
	}
	const ellipsis = "…"
	ellW := MeasureUITextWidth(ellipsis)
	if maxW < ellW {
		return ""
	}
	runes := []rune(s)
	lo, hi := 0, len(runes)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if MeasureUITextWidth(string(runes[:mid]))+ellW <= maxW {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return string(runes[:SnapGrapheme(runes, lo)]) + ellipsis
}

// EnsureAttrDefaults fills an unset FontSize with the bound Body role's size
// (SetUITextSizes), so a run with no size paints as Body, the same as the
// default UI face; with nothing bound it is basicTextHeightLogical, which
// converts to exactly the reference em.
func EnsureAttrDefaults(attr TextAttr) TextAttr {
	if attr.FontSize <= 0 {
		// FontSize is in logical (basicTextHeightLogical) units — emForHeight
		// applies the UI scale. Defaulting to the physical BasicTextHeight here
		// would double-scale on high-DPI displays.
		attr.FontSize = basicTextHeightLogical
		if uiBodyFontSize > 0 {
			attr.FontSize = uiBodyFontSize
		}
	}
	return attr
}

// RichTextMetrics returns the line height and ascent of the face attr resolves
// to. A caller placing styled text inside a row box needs both to sit the
// baseline correctly: y = box.Y + (box.H-height)/2 + ascent centres it for
// whatever size and weight the style token currently carries. Reaching for a
// hand-tuned nudge instead is what silently unpicks a retuned type scale.
func RichTextMetrics(attr TextAttr) (height, ascent int) {
	f := faceForAttr(EnsureAttrDefaults(attr))
	return faceTextHeight(f), faceAscentPx(f)
}

// MeasureRichText returns the pixel advance DrawRichStyledText paints s at
// for attr — resolved through the same family / weight / em / tab handling
// the draw uses. A widget that measures with this and draws with
// DrawRichStyledText can't clip: the two agree by construction. (The older
// MeasureTextWidthScaled assumed a fixed monospace cell, which drifts from
// the real shaped advance and clipped the tail of variant-styled labels.)
func MeasureRichText(s string, attr TextAttr) int {
	if s == "" {
		return 0
	}
	attr = EnsureAttrDefaults(attr)
	fam := FamilyMono
	if attr.Proportional {
		fam = attr.Family
	}
	str := s
	if fam == FamilyMono && attr.FontFamily == "" {
		str = ExpandTabs(s)
	}
	return faceAdvanceWidth(faceForAttr(attr), str)
}

// attrEm resolves the em size (px) a run paints at: an explicit EmPx wins
// (exact, fractional-scale safe), else the FontSize→em conversion. Paint
// and the editor's measurement must agree on this or inline runs misalign.
func attrEm(attr TextAttr) float64 {
	if attr.EmPx > 0 {
		return attr.EmPx
	}
	return emForHeight(attr.FontSize)
}

func resolveColorKey(key string, fallback color.Color) color.Color {
	switch key {
	case "blue":
		return color.RGBA{R: 0x7f, G: 0xbf, B: 0xff, A: 0xff}
	case "red":
		return color.RGBA{R: 0xff, G: 0x7f, B: 0x7f, A: 0xff}
	case "green":
		return color.RGBA{R: 0x89, G: 0xdc, B: 0x8e, A: 0xff}
	case "yellow":
		return color.RGBA{R: 0xff, G: 0xe4, B: 0x7a, A: 0xff}
	default:
		return fallback
	}
}

// effectiveBg returns the background to paint behind a run: an explicit
// attr.Bg (theme-derived) wins over the fixed BgColorKey palette.
func effectiveBg(attr TextAttr) color.Color {
	if attr.Bg != nil {
		return attr.Bg
	}
	if bg := resolveBackgroundColorKey(attr.BgColorKey); bg != nil {
		return *bg
	}
	return nil
}

func resolveBackgroundColorKey(key string) *color.RGBA {
	switch key {
	case "yellow":
		col := color.RGBA{R: 0x70, G: 0x66, B: 0x1b, A: 0xff}
		return &col
	case "blue":
		col := color.RGBA{R: 0x1c, G: 0x3f, B: 0x70, A: 0xff}
		return &col
	case "green":
		col := color.RGBA{R: 0x1a, G: 0x58, B: 0x2c, A: 0xff}
		return &col
	case "red":
		col := color.RGBA{R: 0x70, G: 0x22, B: 0x22, A: 0xff}
		return &col
	default:
		return nil
	}
}

// DrawRichStyledText draws value at (x, y) — y is the baseline — applying
// family / weight / italic / underline / colour / size, and returns the
// painted advance width.
//
// attr.Proportional selects the family: false renders monospace (code);
// true uses attr.Family (Sans default, Serif for headings). attr.Weight (or
// Bold) drives the variable wght axis — bold is a real heavier cut, not an
// overstrike. An explicit attr.ColorKey (richtext) still wins over baseColor.
func DrawRichStyledText(dst canvas.Surface, value string, x int, y int, baseColor color.Color, attr TextAttr) int {
	attr = EnsureAttrDefaults(attr)
	fam := FamilyMono
	if attr.Proportional {
		fam = attr.Family
	}
	s := value
	if fam == FamilyMono && attr.FontFamily == "" {
		s = ExpandTabs(value)
	}
	drawColor := resolveColorKey(attr.ColorKey, baseColor)

	// Resolve the face: a custom FontFamily resolves through the host resolver
	// (a GPU-drawable face); if it isn't available yet, fall back to the bundled
	// family so the run still measures and draws. Metrics come from this face —
	// the same one faceForAttr/MeasureRichText use — so the returned width matches
	// exactly, and a nil dst is a pure measure (the old *ebiten.Image contract
	// allowed a nil target).
	var customFace canvas.Face
	if attr.FontFamily != "" && CustomFaceResolver != nil {
		customFace = CustomFaceResolver(canvas.FaceSpec{
			Family: attr.FontFamily,
			Fam:    fam,
			SizePx: attrEm(attr),
			Weight: weightForAttr(attr),
			Italic: attr.Italic,
		})
	}
	gf := customFace
	if gf == nil {
		gf = gotextFace(fam, attrEm(attr), weightForAttr(attr), attr.Italic)
	}
	width, asc, h := faceAdvanceWidth(gf, s), faceAscentPx(gf), faceTextHeight(gf)
	if dst == nil {
		return width
	}

	if bg := effectiveBg(attr); bg != nil {
		dst.FillRect(image.Rect(x, y-asc, x+width, y-asc+h), bg)
	}
	if customFace != nil {
		// The resolved custom face is a canvas.DualFace (host registry pairs a GPU
		// face with a go-text CPU face built from the same bytes), so one draw
		// renders the real custom face on whichever backend dst is — the live GPU
		// app or a headless CPU surface. A resolver that returns a GPU-only face
		// still draws on GPU and no-ops on CPU.
		dst.DrawText(s, customFace, image.Pt(x, y), drawColor)
	} else {
		// Bundled family: the surface's own face renders on either backend, at the
		// requested weight.
		face := dst.NewFace(fam, attrEm(attr), weightForAttr(attr), attr.Italic)
		dst.DrawText(s, face, image.Pt(x, y), drawColor)
	}
	if attr.Underline && width > 0 {
		dst.FillRect(image.Rect(x, y+2, x+width, y+3), drawColor)
	}
	if attr.Strikethrough && width > 0 {
		// A third of the ascent above the baseline — roughly the x-height centre.
		strikeY := y - asc/3
		dst.FillRect(image.Rect(x, strikeY, x+width, strikeY+1), drawColor)
	}
	return width
}

func MaxOptionWidth(options []string) int {
	width := 0
	for _, option := range options {
		optionWidth := MeasureTextWidth(option)
		if optionWidth > width {
			width = optionWidth
		}
	}
	return width
}

// WrapLine is a single visual line produced by WrapTextWidths.
type WrapLine struct {
	RuneStart int
	RuneEnd   int
	Width     int
}

// WrapTextWidths splits text into visual lines: each rune has
// its own pixel width supplied via runeWidths (same length as runes).
//
// maxW <= 0 disables wrapping. Returned RuneStart/RuneEnd are rune indices
// and Width is the summed runeWidths for the line. A word wider than maxW is cut
// between two characters, never inside a grapheme cluster.
func WrapTextWidths(runes []rune, runeWidths []int, maxW int) []WrapLine {
	if len(runes) == 0 {
		return []WrapLine{{}}
	}
	if len(runeWidths) != len(runes) {
		runeWidths = make([]int, len(runes))
		for i := range runeWidths {
			runeWidths[i] = BasicGlyphAdvance
		}
	}
	if maxW <= 0 {
		total := 0
		for _, w := range runeWidths {
			total += w
		}
		return []WrapLine{{RuneStart: 0, RuneEnd: len(runes), Width: total}}
	}
	var out []WrapLine
	start := 0
	for start < len(runes) {
		w := 0
		end := start
		for end < len(runes) {
			nw := w + runeWidths[end]
			if nw > maxW && end > start {
				break
			}
			w = nw
			end++
		}
		// A space or tab at the very end hangs over the edge: it needs no line,
		// and a caret after it still has one.
		if end >= len(runes) || end == len(runes)-1 && (runes[end] == ' ' || runes[end] == '\t') {
			out = append(out, WrapLine{RuneStart: start, RuneEnd: len(runes), Width: w})
			break
		}
		breakAt := -1
		// From end itself: a word that just fits stays, and the space after it
		// is the one dropped.
		for i := end; i > start; i-- {
			if runes[i] == ' ' || runes[i] == '\t' {
				breakAt = i
				break
			}
		}
		if breakAt > start {
			w2 := 0
			for i := start; i < breakAt; i++ {
				w2 += runeWidths[i]
			}
			out = append(out, WrapLine{RuneStart: start, RuneEnd: breakAt, Width: w2})
			start = breakAt + 1
		} else {
			// The width of a character of several code points sits on its last
			// one, so the line can run full in the middle of it.
			cut := clusterCut(runes, start, end)
			for ; end > cut; end-- {
				w -= runeWidths[end-1]
			}
			for ; end < cut; end++ {
				w += runeWidths[end]
			}
			out = append(out, WrapLine{RuneStart: start, RuneEnd: end, Width: w})
			start = end
		}
	}
	if len(out) == 0 {
		out = append(out, WrapLine{})
	}
	return out
}

// DrawSquiggle paints a stair-step wavy underline for error/warning diagnostics.
func DrawSquiggle(dst canvas.Surface, x1, y, x2 int, c color.RGBA) {
	if x2 <= x1 {
		return
	}
	for x := x1; x < x2; x++ {
		offset := ((x - x1) % 4) / 2
		dst.FillRect(image.Rect(x, y+offset, x+1, y+offset+1), c)
	}
}

// DrawDottedUnderline paints a dotted line for info/hint diagnostics.
func DrawDottedUnderline(dst canvas.Surface, x1, y, x2 int, c color.RGBA) {
	if x2 <= x1 {
		return
	}
	for x := x1; x < x2; x += 2 {
		dst.FillRect(image.Rect(x, y, x+1, y+1), c)
	}
}
