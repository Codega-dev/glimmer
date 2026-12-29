package inputs

import (
	"image/color"
	"strconv"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// swatch grid metrics.
const (
	// Compact (unnamed) mode: small square tiles, tooltip on hover.
	swatchSizeMult = 5
	swatchMaxCols  = 10 // natural (unconstrained) wrap width when unnamed

	// Named mode: a wider pill with the swatch's role name captioned beneath
	// it, so the palette reads like the mockup's token grid rather than a bare
	// colour ramp.
	swatchPillWMult   = 15
	swatchPillHMult   = 7
	swatchNameHMult   = 7 // caption block under a named pill (two caption lines: long role names wrap)
	swatchNameGapMult = 1 // pill → caption gap
	swatchCols        = 4 // natural (unconstrained) column count when named

	swatchGapMult       = 1.5 // horizontal gap between cells
	swatchRowGapMult    = 2.5 // vertical gap between named rows (they need room for a caption)
	swatchPadMult       = 1
	swatchHeaderHMult   = 4 // caption line above a named section
	swatchHeaderGapMult = 0.5
)

// SwatchPicker is a grid of clickable color swatches, grouped into one labeled
// section per [theme.Palette], that publishes the picked color. Wire
// SubscribeChanged into a [ColorWheel] (or any color sink) to make the swatches
// set a working color. Feed it [theme.Palettes] for the active theme's role
// colors plus any registered custom palettes (e.g. a chart palette), or set an
// explicit list. Swatches wrap to as many rows as the width needs; a section
// header is shown only when more than one palette (or a grouped palette) is
// present.
//
// SetShowNames(true) switches the picker to the labeled "token grid" the color
// picker's Themes tab shows: each swatch renders as a wide pill with its role
// name captioned beneath it (long two-word names wrap to two centred lines),
// and the selected swatch is outlined for contrast (OnSurface, or Surface
// against a near-OnSurface fill) with its caption recoloured to Primary. The
// default (false) is the compact presentation — small square tiles with the
// name in a hover tooltip — used where the names would be noise.
//
// The picker is one stop in the tab order. The arrow keys move the pick from
// swatch to swatch, up and down by rows, Home and End go to the ends, and Enter
// or Space picks the ringed swatch when none is picked yet. A ring marks the
// swatch the keys act on while the picker has the focus.
//
// **invariant:** tiles and the flattened swatch list stay parallel — tiles[i]
// paints swatch i; when ShowNames is set labels[i] captions the same swatch.
// SetSelectedRef restyles by matching ref.
type SwatchPicker struct {
	*core.BaseWidget

	palettes    []theme.Palette
	showHeaders bool
	showNames   bool

	changed    core.Publisher[color.RGBA]
	refChanged core.Publisher[string]

	// selectedRef outlines the swatch matching this token ref (the dialog's
	// "Link to token" mode); "" highlights nothing.
	selectedRef string

	// focused is whether the picker has the keyboard focus.
	focused bool

	tiles    []*swatchTile   // one per swatch, flattened in palette order
	labels   []*Label        // one per swatch in named mode, parallel to tiles; nil when unnamed
	nameHs   []int           // measured caption height per swatch (named mode), parallel to tiles
	headers  []*Label        // one per titled section, in order
	sections []swatchSection // labelled runs over the flattened tile list
}

// swatchSection is one labelled run of adjacent swatches: a palette name when
// several palettes are shown, or a [theme.Swatch] Group heading inside one
// palette. count tiles follow the header, in tiles order.
type swatchSection struct {
	title     string
	hasHeader bool
	count     int
}

// swatchTile is one clickable colour cell: a fixed-size styled BaseWidget the
// framework paints (background + border). In named mode it is a wide pill (its
// name is captioned by a sibling label); otherwise a compact square with a
// name tooltip.
type swatchTile struct {
	*core.BaseWidget
	col   color.RGBA
	ref   string
	named bool
}

// size returns the tile's fixed dimensions for its mode.
func (t *swatchTile) size() (int, int) {
	if t.named {
		return swatchPillW(), swatchPillH()
	}
	return swatchSize(), swatchSize()
}

func (t *swatchTile) applyStyle(selected bool) {
	tk := theme.Active().Tokens
	bg := t.col
	stroke := tk.OutlineVariant
	width := 1
	if selected {
		// The ring must read against the tile it outlines: Primary-on-Primary
		// (the default selection) is invisible, as is any stroke near the
		// fill. Stroke OnSurface, falling back to Surface when the tile sits
		// too close to OnSurface for a 3:1 contrast.
		stroke = tk.OnSurface
		if contrastRatio(t.col, tk.OnSurface) < 3 {
			stroke = tk.Surface
		}
		width = 2
	}
	w, h := t.size()
	t.SetDerivedStyle(&render.Style{
		BackgroundColor: &bg,
		BorderColor:     &stroke,
		BorderWidth:     width,
		BorderRadius:    theme.ShapeRadius(t.Shape(), w, h),
	})
}

// NewSwatchPicker builds a picker seeded with the active theme's registered
// palettes (the built-in role palette plus any RegisterPalette additions)
// from Build() (the swatch_picker.glimmer.go declaration).
func NewSwatchPicker(id string) *SwatchPicker {
	s := &SwatchPicker{BaseWidget: core.NewBaseWidget(id)}
	s.SetSelf(s)
	s.Build()
	s.wireKeys()
	s.SetPalettes(theme.Palettes())
	return s
}

// SetPalettes replaces the displayed palettes; section headers appear when more
// than one is shown. Rebuilds the swatch + header child widgets.
func (s *SwatchPicker) SetPalettes(p []theme.Palette) {
	s.palettes = p
	// Headers earn their space when there is more than one palette to name, or
	// when a palette breaks itself into groups (the role palette does).
	s.showHeaders = len(p) > 1
	for _, pal := range p {
		for _, sw := range pal.Swatches {
			if sw.Group != "" {
				s.showHeaders = true
			}
		}
	}
	s.rebuild()
	s.RepaintSelf()
}

// ShowNames reports whether swatches render as labeled pills (the Themes-tab
// token grid) rather than compact tooltip tiles.
func (s *SwatchPicker) ShowNames() bool { return s.showNames }

// SetShowNames chooses the labeled token-grid presentation (each pill captioned
// with its role name) over the compact square-tile presentation (hover tooltip
// only), rebuilding the swatch children. See the type doc for the two modes.
func (s *SwatchPicker) SetShowNames(v bool) {
	if s.showNames == v {
		return
	}
	s.showNames = v
	s.rebuild()
	s.RepaintSelf()
}

// rebuild recreates the tile + header + caption children from the palettes.
func (s *SwatchPicker) rebuild() {
	// Terminal: every child is discarded and rebuilt fresh below.
	s.ClearChildren()
	s.tiles = nil
	s.labels = nil
	s.nameHs = nil
	s.headers = nil
	s.sections = nil
	hi := 0
	for _, pal := range s.palettes {
		curTitle := ""
		started := false
		for si, sw := range pal.Swatches {
			// A swatch's Group heads its own section; ungrouped palettes fall
			// back to one section per palette name.
			title := sw.Group
			if title == "" {
				title = pal.Name
			}
			if !started || title != curTitle {
				sec := swatchSection{title: title, hasHeader: s.showHeaders && title != ""}
				if sec.hasHeader {
					lbl := NewLabel(s.ID()+"-hdr-"+strconv.Itoa(hi), title)
					lbl.Inert = true
					lbl.Typography = theme.UITextStyleCaption
					s.headers = append(s.headers, lbl)
					s.AddChild(lbl)
					hi++
				}
				s.sections = append(s.sections, sec)
				curTitle = title
				started = true
			}
			s.sections[len(s.sections)-1].count++
			t := &swatchTile{
				BaseWidget: core.NewBaseWidget(s.ID() + "-sw-" + strconv.Itoa(len(s.tiles)) + "-" + strconv.Itoa(si)),
				col:        sw.Color,
				ref:        theme.EncodeColorRef(pal.Name, sw.Name),
				named:      s.showNames,
			}
			t.SetSelf(t)
			tw, th := t.size()
			t.SetMinSize(tw, th)
			t.SetMaxSize(tw, th)
			t.applyStyle(false)
			// A click anywhere on the cell (pill or its caption) picks the swatch.
			tile := t
			pick := func(ev *core.MouseEvent) {
				if ev.Button != core.MouseButtonLeft {
					return
				}
				s.pick(tile)
				ev.Handled = true
			}
			t.OnMouseDown = pick
			s.tiles = append(s.tiles, t)
			s.AddChild(t)
			if s.showNames {
				lbl := NewLabel(s.ID()+"-nm-"+strconv.Itoa(len(s.labels)), sw.Name)
				lbl.Typography = theme.UITextStyleCaption
				lbl.Align = TextAlignCenter
				// Wrap (not ellipsis): the styled-text path centres each wrapped
				// line but skips single-line ellipsis, so a long two-word role name
				// ("Inverse Primary") reads in full over two centred lines rather
				// than clipping.
				lbl.Wrap = true
				lbl.OnMouseDown = pick
				// Measure the caption at the pill width so each row can reserve
				// exactly the height its names wrap to (one line vs two) — a row of
				// all-single-line names doesn't leave a blank second line behind.
				nh := lbl.Measure(render.Constraints{MaxW: swatchPillW()}).H
				s.labels = append(s.labels, lbl)
				s.nameHs = append(s.nameHs, nh)
				s.AddChild(lbl)
			} else if sw.Name != "" {
				s.AddChild(AttachToolTip(t, sw.Name))
			}
		}
	}
	s.restyle()
}

// restyle repaints every tile's border, and recolours its caption, to reflect
// the current selection.
func (s *SwatchPicker) restyle() {
	tk := theme.Active().Tokens
	for i, t := range s.tiles {
		sel := t.ref != "" && t.ref == s.selectedRef
		t.applyStyle(sel)
		if i < len(s.labels) {
			c := tk.OnSurfaceVariant
			if sel {
				c = tk.Primary
			}
			s.labels[i].SetTextColor(c)
		}
	}
}

// Palettes returns the currently displayed palettes.
func (s *SwatchPicker) Palettes() []theme.Palette { return s.palettes }

// SubscribeChanged registers fn for swatch picks. Returns a handle that
// unsubscribes fn when called.
func (s *SwatchPicker) SubscribeChanged(fn func(color.RGBA)) func() {
	return s.changed.Subscribe(fn)
}

// SubscribeRefChanged registers fn for swatch picks, delivering the picked
// swatch's token reference ("token:<palette>/<name>") so a caller can bind to
// the token rather than copy its value.
func (s *SwatchPicker) SubscribeRefChanged(fn func(string)) func() {
	return s.refChanged.Subscribe(fn)
}

// SetSelectedRef highlights the swatch matching ref (or clears the highlight
// when ref is ""). Used by the picker's link mode to show the bound token.
func (s *SwatchPicker) SetSelectedRef(ref string) {
	s.selectedRef = ref
	s.restyle()
	s.RepaintSelf()
}

// SelectedRef returns the currently highlighted swatch's token reference.
func (s *SwatchPicker) SelectedRef() string { return s.selectedRef }

// maxSectionCount is the swatch count of the largest labelled section.
func (s *SwatchPicker) maxSectionCount() int {
	maxN := 0
	for _, sec := range s.sections {
		if sec.count > maxN {
			maxN = sec.count
		}
	}
	return maxN
}

// naturalWidth is the width of the widest palette laid out in a single row,
// capped so large palettes wrap by default (swatchCols columns when named,
// swatchMaxCols when compact).
func (s *SwatchPicker) naturalWidth() int {
	if s.showNames {
		n := swatchCols
		if m := s.maxSectionCount(); m > 0 && m < n {
			n = m
		}
		if n == 0 {
			return 2 * swatchPad()
		}
		return 2*swatchPad() + n*swatchPillW() + (n-1)*swatchGap()
	}
	maxN := 0
	for _, p := range s.palettes {
		if len(p.Swatches) > maxN {
			maxN = len(p.Swatches)
		}
	}
	if maxN == 0 {
		return 2 * swatchPad()
	}
	if maxN > swatchMaxCols {
		maxN = swatchMaxCols
	}
	return 2*swatchPad() + maxN*swatchSize() + (maxN-1)*swatchGap()
}

// flow lays the swatches out left-to-right, wrapping at width, returning the
// per-header and per-tile (pill) rects — parallel to s.headers / s.tiles — plus
// the total height consumed. A named swatch's caption sits directly beneath its
// pill rect (Layout derives it); each row reserves the pill plus the tallest
// caption in that row, so an all-single-line row stays compact.
func (s *SwatchPicker) flow(ox, oy, width int) (headerRects, tileRects []render.Rect, totalH int) {
	cellW, pillH := swatchSize(), swatchSize()
	rowGap := swatchGap()
	if s.showNames {
		cellW, pillH = swatchPillW(), swatchPillH()
		rowGap = swatchRowGap()
	}
	nameH := func(ti int) int {
		if s.showNames && ti < len(s.nameHs) {
			return swatchNameGap() + s.nameHs[ti]
		}
		return 0
	}
	left := ox + swatchPad()
	maxRight := ox + width - swatchPad()
	if maxRight < left+cellW {
		maxRight = left + cellW // always room for one column
	}
	y := oy + swatchPad()
	ti := 0
	for si, sec := range s.sections {
		if sec.count == 0 {
			continue
		}
		if si > 0 {
			y += swatchGap()
		}
		if sec.hasHeader {
			headerRects = append(headerRects, render.Rect{X: left, Y: y, W: maxRight - left, H: swatchHeaderH()})
			y += swatchHeaderH() + swatchHeaderGap()
		}
		x := left
		rowNameH := 0 // tallest caption block in the current row
		for n := 0; n < sec.count; n++ {
			if x+cellW > maxRight && x > left {
				x = left
				y += pillH + rowNameH + rowGap // close the row before starting the next
				rowNameH = 0
			}
			tileRects = append(tileRects, render.Rect{X: x, Y: y, W: cellW, H: pillH})
			if h := nameH(ti); h > rowNameH {
				rowNameH = h
			}
			x += cellW + swatchGap()
			ti++
		}
		y += pillH + rowNameH // bottom of the section's final row (incl. its captions)
	}
	totalH = (y - oy) + swatchPad()
	return headerRects, tileRects, totalH
}

func (s *SwatchPicker) Measure(con render.Constraints) render.Size {
	width := con.MaxW
	if width <= 0 || width >= 1<<13 {
		width = s.naturalWidth()
	}
	w := s.naturalWidth()
	if width < w {
		w = width
	}
	// Height at the width the picker will actually be laid out at: a narrower
	// natural width wraps more rows than the offered width would.
	_, _, h := s.flow(0, 0, w)
	return s.ClampToHints(render.Size{W: w, H: h}, con)
}

func (s *SwatchPicker) Layout(r render.Rect) {
	s.SetBounds(r)
	hr, tr, _ := s.flow(r.X, r.Y, r.W)
	for i, lbl := range s.headers {
		if i < len(hr) {
			lbl.Layout(hr[i])
		}
	}
	for i, t := range s.tiles {
		if i < len(tr) {
			t.Layout(tr[i])
		}
	}
	for i, lbl := range s.labels {
		if i < len(tr) {
			pr := tr[i]
			h := swatchNameH()
			if i < len(s.nameHs) {
				h = s.nameHs[i]
			}
			lbl.Layout(render.Rect{X: pr.X, Y: pr.Y + pr.H + swatchNameGap(), W: pr.W, H: h})
		}
	}
}

var _ core.Widget = (*SwatchPicker)(nil)

func swatchSize() int      { return theme.Active().Tokens.Space(swatchSizeMult) }
func swatchPillW() int     { return theme.Active().Tokens.Space(swatchPillWMult) }
func swatchPillH() int     { return theme.Active().Tokens.Space(swatchPillHMult) }
func swatchNameH() int     { return theme.Active().Tokens.Space(swatchNameHMult) }
func swatchNameGap() int   { return theme.Active().Tokens.Space(swatchNameGapMult) }
func swatchGap() int       { return theme.Active().Tokens.Space(swatchGapMult) }
func swatchRowGap() int    { return theme.Active().Tokens.Space(swatchRowGapMult) }
func swatchPad() int       { return theme.Active().Tokens.Space(swatchPadMult) }
func swatchHeaderH() int   { return theme.Active().Tokens.Space(swatchHeaderHMult) }
func swatchHeaderGap() int { return theme.Active().Tokens.Space(swatchHeaderGapMult) }
