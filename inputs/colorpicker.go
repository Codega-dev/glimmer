package inputs

import (
	"fmt"
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Tab indices into the picker's strip. Custom leads so a picker opened on a
// literal (the common case) lands on the surface that edits one.
const (
	pickerTabCustom = 0
	pickerTabThemes = 1
)

// ColorPickerDialog is glimmer's modal "pick a colour" popup: a shared
// was/now preview over a two-tab body — **Custom**, a [ColorWheelChooser]
// (hue ring + saturation/lightness triangle, alpha track, H/S/L and hex
// fields), and **Themes**, a [SwatchPicker] of the registered theme palettes
// grouped by role. It is the colour-editing modal the [ColorField] opens (and
// that the host's ColorPair / ColorRamp open directly). Build once, reuse across
// opens.
//
// The active tab *is* the mode, so there is no separate "link to token" switch:
// applying from Themes returns the selected swatch's token reference — the
// "token:<palette>/<name>" string [theme.EncodeColorRef] produces — while
// applying from Custom returns the wheel's literal "#RRGGBBAA". Both travel as
// a plain string through the same onApply, which is what lets a caller keep one
// storage slot for either. Callers that edit the
// theme itself (ColorPair / ColorRamp) set AllowLink false, which drops the
// Themes tab and its strip entirely rather than showing a dead control, so only
// literals come back.
//
// **invariant:** Open's onApply fires exactly once per session and only on
// Apply; Cancel / ESC / backdrop dismiss without applying.
// **invariant:** a token ref is returned only when the Themes tab is active and
// its selected swatch resolves; otherwise the literal is returned, so a caller
// never receives a ref it cannot resolve.
type ColorPickerDialog struct {
	*core.BaseWidget

	ShowAlpha bool
	Swatches  []color.RGBA // explicit swatches; nil → registered theme palettes
	AllowLink bool         // offer the Themes (token) tab (default true)

	id      string
	dialog  *dialogs.Dialog
	chooser *ColorWheelChooser

	tabview  *TabView
	themes   *core.BaseWidget
	swatches *SwatchPicker

	preview  *ColorPreview
	readout  *Label
	status   *Label
	contrast *Label

	linked      bool
	selectedRef string
	seeding     bool // guards Open's programmatic tab/selection seeding
	committed   bool
	onApply     func(string) // receives a token ref or a "#RRGGBBAA" literal
}

// NewColorPickerDialog builds the picker's child tree from Build() (the
// color_picker_dialog.glimmer.go declaration) and wires its behaviour; the
// hosting dialog is still constructed lazily on the first Open, once
// ShowAlpha / AllowLink (set by the caller after New) are known. ShowAlpha and
// AllowLink default on.
func NewColorPickerDialog(id string) *ColorPickerDialog {
	d := &ColorPickerDialog{BaseWidget: core.NewBaseWidget(id), id: id, ShowAlpha: true, AllowLink: true}
	d.SetSelf(d)
	d.Build()
	d.wire()
	return d
}

// wire resolves the widgets Build() declared — by their fixed ids — into the
// struct's fields, re-applies the appearance the declarative Label constructors
// don't carry (Inert / caption typography), and attaches the behaviour whose
// targets exist at construction time. Dialog-scoped wiring (the action band and
// the dismissed handler) waits for ensureBuilt, since the dialog is built lazily
// once AllowLink / ShowAlpha are known.
func (d *ColorPickerDialog) wire() {
	d.preview = core.FindByID(d, "colorpicker-preview").(*ColorPreview)

	d.readout = core.FindByID(d, "colorpicker-readout").(*Label)
	d.readout.Inert = true
	d.readout.Typography = theme.UITextStyleCaption

	d.chooser = core.FindByID(d, "colorpicker-chooser").(*ColorWheelChooser)
	d.chooser.SubscribeChanged(func(color.RGBA) {
		if d.seeding {
			return
		}
		// Editing a literal breaks any token binding — the value is now the
		// user's, not the token's.
		if d.tabview.Active() == pickerTabCustom {
			d.selectedRef = ""
			d.swatches.SetSelectedRef("")
		}
		d.refresh()
	})

	d.status = core.FindByID(d, "colorpicker-status").(*Label)
	d.status.Inert = true
	d.status.Typography = theme.UITextStyleCaption
	d.contrast = core.FindByID(d, "colorpicker-contrast").(*Label)
	d.contrast.Inert = true
	d.contrast.Typography = theme.UITextStyleCaption

	d.swatches = core.FindByID(d, "colorpicker-swatches").(*SwatchPicker)
	d.swatches.SubscribeChanged(func(c color.RGBA) {
		c.A = d.chooser.Color().A // picking a swatch keeps the current alpha
		d.seeding = true          // the chooser echo must not clear selectedRef
		d.chooser.SetColor(c)
		d.seeding = false
		d.refresh()
	})
	d.swatches.SubscribeRefChanged(func(ref string) {
		d.selectedRef = ref
		d.refresh()
	})

	d.themes = core.FindByID(d, "colorpicker-themes").(*core.BaseWidget)

	// TabView owns the Custom / Themes strip and self-switches its body — no
	// manual strip-to-body wiring. We only track which tab is active as the
	// picker's mode: Themes applies a token ref, Custom a literal.
	d.tabview = core.FindByID(d, "colorpicker-tabview").(*TabView)
	d.tabview.Select(pickerTabCustom)
	d.tabview.SubscribeTabChanged(func(idx int) {
		if d.seeding {
			return
		}
		d.linked = idx == pickerTabThemes
		d.refresh()
	})
}

// IsOpen reports whether the picker's dialog is currently shown.
func (d *ColorPickerDialog) IsOpen() bool { return d.dialog != nil && d.dialog.IsOpen() }

// Dialog returns the modal the picker is hosted in, so a caller that renders
// outside the dispatcher (the widget-shots harness) can size it with Show and
// paint it with DrawOverlay. Nil until the first Open builds it.
func (d *ColorPickerDialog) Dialog() *dialogs.Dialog { return d.dialog }

// Open shows the picker seeded to a literal current and, on Apply, calls
// onApply with the chosen literal colour. It is the literal-only API used by
// callers that don't support token binding; it ignores any link result. Cancel
// / ESC dismiss without applying.
func (d *ColorPickerDialog) Open(host core.Widget, current color.RGBA, onApply func(color.RGBA)) {
	d.OpenRef(host, encodeHexColor(current), func(v string) {
		if c, ok := decodeHexColor(v); ok {
			onApply(c)
		}
	})
}

// OpenRef shows the picker seeded from current — a token ref
// ("token:<palette>/<name>") or a "#RRGGBB(AA)" literal — and on Apply calls
// onApply with the chosen value in the same ref-or-literal form. host locates
// the top of the widget tree so the modal centres against the whole screen.
func (d *ColorPickerDialog) OpenRef(host core.Widget, current string, onApply func(string)) {
	d.ensureBuilt()
	d.onApply = onApply
	d.committed = false
	d.chooser.ShowAlpha = d.ShowAlpha
	d.swatches.SetPalettes(d.paletteList())

	d.seeding = true
	if theme.IsColorRef(current) && d.AllowLink {
		d.linked = true
		d.selectedRef = current
		d.swatches.SetSelectedRef(current)
		if c, ok := theme.ResolveColorRef(current); ok {
			d.chooser.SetColor(c)
			d.preview.was = c
		}
		d.selectTab(pickerTabThemes)
	} else {
		d.linked = false
		d.selectedRef = ""
		d.swatches.SetSelectedRef("")
		if c, ok := decodeHexColor(current); ok {
			d.chooser.SetColor(c)
			d.preview.was = c
		}
		d.selectTab(pickerTabCustom)
	}
	d.seeding = false
	d.refresh()

	w, h := rootSizeOf(host)
	d.dialog.Show(w, h)
}

// selectTab moves both the strip and the body to idx. Safe to call while
// seeding — the strip's change handler no-ops then.
func (d *ColorPickerDialog) selectTab(idx int) {
	if !d.AllowLink {
		idx = pickerTabCustom
	}
	d.tabview.Select(idx)
}

// ensureBuilt lazily hosts the Build()-declared tree in a dialog: it creates the
// dialog, applies the config-dependent structural edits (hide the Themes tab when
// linking is off), pins the body width, moves the content under the dialog, and
// attaches the dialog-scoped behaviour (the Cancel / Apply action band and the
// dismissed handler). Idempotent — safe to call on every Open.
func (d *ColorPickerDialog) ensureBuilt() {
	if d.dialog != nil {
		return
	}

	d.dialog = dialogs.NewDialog(d.id + "_dlg")
	d.dialog.Title = "Pick a color"
	// Stay scrollable (the Dialog default): a full swatch grid can make the
	// picker taller than the viewport, and a non-scrollable dialog centres that
	// overflow so the pinned action band — Cancel / Apply — slides off the bottom
	// edge, leaving the user no way to commit or dismiss. Scrollable caps the body
	// to the screen and keeps the title and action bands on-screen, scrolling only
	// the body, so Apply is always reachable.

	// With linking off the picker is the Custom surface alone: drop the Themes
	// tab and collapse the strip (StripHeight 0) rather than showing a dead
	// single tab. Build() always declares both tabs — this is the hide-
	// conditional half. d.swatches stays a live pointer (OpenRef still seeds its
	// palettes); only its host tab leaves the tree.
	if !d.AllowLink {
		d.tabview.RemoveTab(pickerTabThemes)
		d.tabview.StripHeight = 0
	}

	// Cancel / Apply are dialog chrome, not picker content, so they are born here
	// and pinned in the dialog's action band — the glimmer file declares neither.
	cancelBtn := NewButton(d.id+"_cancel", "Cancel")
	cancelBtn.SetVariant(theme.ButtonText)
	cancelBtn.SetSize(theme.ButtonSizeSmall)
	cancelBtn.SubscribeClicked(func() { d.dialog.Close() })
	// Apply carries the emphasis — it is the confirming action.
	applyBtn := NewButton(d.id+"_apply", "Apply")
	applyBtn.SetVariant(theme.ButtonFilled)
	applyBtn.SetSize(theme.ButtonSizeSmall)
	applyBtn.SubscribeClicked(func() {
		d.committed = true
		d.dialog.Close()
	})
	d.dialog.AddAction(cancelBtn)
	d.dialog.AddAction(applyBtn)

	// Pin the body column to the tab view's natural width so the swatch grid wraps
	// to that width instead of widening the dialog past the wheel. d is the dialog
	// body now, so the pin lives on d; measured after the AllowLink edit so the
	// no-link case pins to the wheel-only width.
	cw := d.tabview.Measure(render.Constraints{MaxW: 1 << 14, MaxH: 1 << 14}).W
	d.SetMaxSize(cw, 0)
	d.dialog.SetContent(d)

	d.dialog.SubscribeDismissed(func() {
		if !d.committed || d.onApply == nil {
			return
		}
		if ref, ok := d.appliedRef(); ok {
			d.onApply(ref)
			return
		}
		d.onApply(encodeHexColor(d.chooser.Color()))
	})
}

// appliedRef returns the token reference Apply should emit, and whether one is
// in play at all: only from the Themes tab, and only when the selection still
// resolves against the live palettes.
func (d *ColorPickerDialog) appliedRef() (string, bool) {
	if !d.AllowLink || !d.linked || d.selectedRef == "" {
		return "", false
	}
	if _, ok := theme.ResolveColorRef(d.selectedRef); !ok {
		return "", false
	}
	return d.selectedRef, true
}

// refresh repaints the shared preview and the per-tab readouts from the current
// working colour and selection.
func (d *ColorPickerDialog) refresh() {
	if d.preview == nil {
		return
	}
	cur := d.chooser.Color()
	d.preview.now = cur
	d.preview.RepaintSelf()

	if ref, ok := d.appliedRef(); ok {
		if _, name, parsed := theme.ParseColorRef(ref); parsed {
			d.readout.SetText(name)
			d.status.SetText("Linked to " + name)
		}
	} else {
		d.readout.SetText(encodeHexColor(cur))
		d.status.SetText("Pick a token to link")
	}

	surface := theme.Active().Tokens.SurfaceDim
	ratio := contrastRatio(cur, surface)
	d.contrast.SetText(fmt.Sprintf("%s · %.1f:1 on Surface", wcagGrade(ratio), ratio))
}

// paletteList returns the swatch sections: the caller's explicit Swatches as a
// single unnamed palette when set, else every registered theme palette.
func (d *ColorPickerDialog) paletteList() []theme.Palette {
	if d.Swatches != nil {
		sw := make([]theme.Swatch, len(d.Swatches))
		for i, c := range d.Swatches {
			sw[i] = theme.Swatch{Color: c}
		}
		return []theme.Palette{{Swatches: sw}}
	}
	return theme.Palettes()
}

// rootSizeOf walks parents to the top of host's tree and returns its bounds,
// falling back to host's own bounds before the root has been laid out.
func rootSizeOf(host core.Widget) (int, int) {
	b := core.RootOf(host).Bounds()
	if b.W == 0 || b.H == 0 {
		b = host.Bounds()
	}
	return b.W, b.H
}

// --- Contrast ---------------------------------------------------------

// contrastRatio is the WCAG 2.x contrast ratio between two colours, in [1,21].
// Alpha is ignored — the caller decides what the colour sits on.
func contrastRatio(a, b color.RGBA) float64 {
	la, lb := render.RelLuminance(a), render.RelLuminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// wcagGrade names the strongest WCAG 2.x conformance a ratio satisfies.
func wcagGrade(ratio float64) string {
	switch {
	case ratio >= 7:
		return "AAA"
	case ratio >= 4.5:
		return "AA"
	case ratio >= 3:
		return "AA Large"
	default:
		return "Fail"
	}
}

// --- Preview ----------------------------------------------------------

// ColorPreview paints the colour the picker opened on beside the candidate,
// both over a transparency checkerboard, so the user can see what the change
// actually does before applying it.
//
// It is a structural primitive of the picker, not a palette widget: it is
// registered in the catalog with an empty Category so the picker's glimmer
// file can name it and the host can render it statically, but it never
// enters the palette. See colorpicker_catalog.go.
//
// **invariant:** was is fixed for the life of one Open; only now tracks edits.
type ColorPreview struct {
	*core.BaseWidget
	was color.RGBA
	now color.RGBA
}

const (
	colorPreviewH = 34
	// colorPreviewW is the natural width. The preview must not measure to the
	// full row — it stretches into whatever slack is left *after* the readout
	// beside it has claimed its natural width, otherwise the readout is clipped.
	colorPreviewW = 120
)

// NewColorPreview builds the picker's was/now preview swatch. The catalog
// entry carries an empty Category — it is not a palette widget.
func NewColorPreview(id string) *ColorPreview {
	p := &ColorPreview{BaseWidget: core.NewBaseWidget(id)}
	p.SetSelf(p)
	p.SetStretch(1, 0)
	p.SetMinSize(64, colorPreviewH)
	p.SetMaxSize(0, colorPreviewH)
	return p
}

func (p *ColorPreview) Measure(con render.Constraints) render.Size {
	return p.ClampToHints(render.Size{W: colorPreviewW, H: colorPreviewH}, con)
}

func (p *ColorPreview) Layout(r render.Rect) {
	p.SetBounds(r)
}

func (p *ColorPreview) Draw(s canvas.Surface) {
	b := p.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return
	}
	drawCheckerboard(s, b, cwCheckTile())
	half := b.W / 2
	s.FillRect(image.Rect(b.X, b.Y, b.X+half, b.Y+b.H), p.was)
	s.FillRect(image.Rect(b.X+half, b.Y, b.X+b.W, b.Y+b.H), p.now)
	drawOutline(s, b, theme.Active().Tokens.OutlineVariant)
}

var _ core.Widget = (*ColorPreview)(nil)
