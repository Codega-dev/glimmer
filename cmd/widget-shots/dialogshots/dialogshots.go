// Package dialogshots provides Dialog (MUI Dialog) widget shot factories for
// the widget-shots binary. Each shot opens a pre-configured dialog against a
// fixed-size canvas so the backdrop, surface, title, content, and actions are
// all visible in the resulting PNG.
package dialogshots

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// shotInset mirrors cmd/widget-shots renderOneInFrame's canvas inset.
const shotInset = 8

// shotW, shotH is the single canvas every dialog shot uses, so the dialog
// and its scrim always cover the full frame.
const shotW, shotH = 1060, 440

// Shot describes one Dialog variant screenshot.
type Shot struct {
	Name   string
	W, H   int
	Make   func() core.Widget
	Desc   string
	Expect string
}

// All returns every Dialog shot in stable order.
func All() []Shot {
	return []Shot{
		shotBasic(),
		shotScrollable(),
		shotForm(),
		shotFullScreen(),
		shotSizeXS(),
		shotSizeMD(),
		shotNonModal(),
		shotLayoutHost(),
	}
}

// shotLayoutHost demonstrates a Dialog used as its own layout host: the body
// is built with d.SetLayout(VerticalLayout) + d.AddChild(...) rather than a
// single SetContent widget. This mirrors how garnish's designer gives a Dialog
// a layout so its body arranges multiple dropped children directly.
func shotLayoutHost() Shot {
	return Shot{
		Name: "dialog-layout-host", W: 1060, H: 440,
		Desc: `Layout-host dialog: built with d.SetLayout(VerticalLayout) + d.AddChild(...) ` +
			`instead of a single SetContent widget — the same path garnish's designer uses to ` +
			`give a Dialog a layout.`,
		Expect: `Scrim backdrop. "Edit profile" titleLarge. The body holds three evenly-spaced ` +
			`stacked rows — a description label and two outlined TextInputs (Name, Email address) — ` +
			`arranged by the dialog's own VerticalLayout with no wrapping Container. "CANCEL" and ` +
			`"SAVE" text buttons sit right-aligned in the footer.`,
		Make: func() core.Widget {
			d := dialogs.NewDialog("d")
			d.Title = "Edit profile"
			d.SetLayout(layout.NewVerticalLayout(12))
			d.AddChild(inputs.NewLabel("desc", "Update your account details below."))
			name := inputs.NewTextInput("name")
			name.SetLabel("Name")
			d.AddChild(name)
			email := inputs.NewTextInput("email")
			email.SetLabel("Email address")
			d.AddChild(email)
			d.AddAction(textButton("cancel", "Cancel"))
			d.AddAction(textButton("save", "Save"))
			return newDialogScene("scene", d)
		},
	}
}

// dialogScene wraps a Dialog for the widget-shots render harness. The dialog
// opens against the full canvas (sceneW × sceneH) so the backdrop fills the
// whole shot and the surface centres within it. dialogScene does not implement
// system.Overlay — DrawOverlay is called from Draw instead — so the harness
// does not double-draw the scene.
type dialogScene struct {
	*core.BaseWidget
	d              *dialogs.Dialog
	sceneW, sceneH int
}

func newDialogScene(id string, d *dialogs.Dialog) *dialogScene {
	return &dialogScene{
		BaseWidget: core.NewBaseWidget(id),
		d:          d,
		sceneW:     shotW,
		sceneH:     shotH,
	}
}

// Measure returns the inner canvas size so the harness places the scene at the
// standard inset. Layout ignores the inset rect and opens the dialog on the
// full canvas.
func (s *dialogScene) Measure(_ render.Constraints) render.Size {
	return render.Size{W: s.sceneW - 2*shotInset, H: s.sceneH - 2*shotInset}
}

// Layout opens the dialog against the full canvas regardless of the inset rect
// the harness passes.
func (s *dialogScene) Layout(_ render.Rect) {
	s.d.Show(s.sceneW, s.sceneH)
}

// Draw renders the full backdrop-plus-surface scene.
func (s *dialogScene) Draw(screen canvas.Surface) {
	s.d.DrawOverlay(screen)
}

// nonModalScene wraps a Dialog for non-modal shots: it draws background page
// content before the dialog so the lack of a scrim is evident.
type nonModalScene struct {
	*core.BaseWidget
	d              *dialogs.Dialog
	sceneW, sceneH int
}

func newNonModalScene(id string, d *dialogs.Dialog) *nonModalScene {
	return &nonModalScene{
		BaseWidget: core.NewBaseWidget(id),
		d:          d,
		sceneW:     shotW,
		sceneH:     shotH,
	}
}

func (s *nonModalScene) Measure(_ render.Constraints) render.Size {
	return render.Size{W: s.sceneW - 2*shotInset, H: s.sceneH - 2*shotInset}
}

func (s *nonModalScene) Layout(_ render.Rect) {
	s.d.Show(s.sceneW, s.sceneH)
}

func (s *nonModalScene) Draw(screen canvas.Surface) {
	col := theme.Active().Tokens.OnSurface
	// Page content visible above the bottom-anchored banner.
	render.DrawUIText(screen, "Background content — interaction is not blocked.", 16, 24, col)
	render.DrawUIText(screen, "The banner sits at the bottom edge; the page above is fully interactive.", 16, 44, col)
	render.DrawUIText(screen, "Users can still scroll and click anywhere above the bar.", 16, 64, col)
	s.d.DrawOverlay(screen)
}

func textButton(id, label string) *inputs.Button {
	b := inputs.NewButton(id, label)
	b.SetVariant(theme.ButtonText)
	return b
}

// bannerRow lays out a header line (bold) and a body line (muted) on the left
// with action buttons right-aligned and vertically centred across both lines.
// padBot adds breathing room below to match the dialog's top padding, keeping
// all four sides of the banner symmetric.
type bannerRow struct {
	*core.BaseWidget
	header  string
	body    string
	buttons []*inputs.Button
	padBot  int
	btnGap  int
}

func newBannerRow(id, header, body string, buttons ...*inputs.Button) *bannerRow {
	b := &bannerRow{
		BaseWidget: core.NewBaseWidget(id),
		header:     header,
		body:       body,
		buttons:    buttons,
		padBot:     16,
		btnGap:     8,
	}
	b.SetSelf(b)
	for _, btn := range buttons {
		btn.SetParent(b) // Children returns them: their chains must reach the row
	}
	return b
}

const bannerLineGap = 4

func (b *bannerRow) textBlockH() int {
	return render.UITextHeight + bannerLineGap + render.UITextHeightSmall
}

func (b *bannerRow) rowH() int {
	h := b.textBlockH()
	for _, btn := range b.buttons {
		sz := btn.Measure(render.Constraints{MaxW: 9999})
		if sz.H > h {
			h = sz.H
		}
	}
	return h
}

func (b *bannerRow) Measure(con render.Constraints) render.Size {
	return render.Size{W: con.MaxW, H: b.rowH() + b.padBot}
}

func (b *bannerRow) Layout(r render.Rect) {
	b.SetBounds(r)
	rh := b.rowH()
	x := r.X + r.W
	for i := len(b.buttons) - 1; i >= 0; i-- {
		btn := b.buttons[i]
		sz := btn.Measure(render.Constraints{MaxW: r.W})
		x -= sz.W
		btn.Layout(render.Rect{X: x, Y: r.Y + (rh-sz.H)/2, W: sz.W, H: sz.H})
		if i > 0 {
			x -= b.btnGap
		}
	}
}

func (b *bannerRow) Draw(screen canvas.Surface) {
	r := b.Bounds()
	rh := b.rowH()
	th := theme.Active().Tokens
	textOff := (rh - b.textBlockH()) / 2
	headerY := r.Y + textOff + render.UITextBaseline
	bodyY := r.Y + textOff + render.UITextHeight + bannerLineGap + render.UITextBaselineSmall
	render.DrawUITextBold(screen, b.header, r.X, headerY, th.OnSurface)
	render.DrawUIText(screen, b.body, r.X, bodyY, th.OnSurfaceVariant)
	for _, btn := range b.buttons {
		btn.Draw(screen)
	}
}

func (b *bannerRow) Children() []core.Widget {
	ch := make([]core.Widget, len(b.buttons))
	for i, btn := range b.buttons {
		ch[i] = btn
	}
	return ch
}

// bodyText is a multi-line body widget for dialog shots. Label.Measure does
// not account for Wrap=true, so wrapping labels report a single-line height
// and the dialog computes a too-small body. bodyText accepts pre-wrapped
// lines and measures/draws them correctly.
type bodyText struct {
	*core.BaseWidget
	lines []string
	lineH int
}

func newBodyText(id string, lines []string) *bodyText {
	return &bodyText{
		BaseWidget: core.NewBaseWidget(id),
		lines:      lines,
		lineH:      render.UITextHeight + 3,
	}
}

func (b *bodyText) Measure(_ render.Constraints) render.Size {
	maxW := 0
	for _, l := range b.lines {
		if w := render.MeasureUITextWidth(l); w > maxW {
			maxW = w
		}
	}
	return render.Size{W: maxW, H: len(b.lines) * b.lineH}
}

func (b *bodyText) Draw(screen canvas.Surface) {
	r := b.Bounds()
	col := theme.Active().Tokens.OnSurface
	for i, line := range b.lines {
		y := r.Y + i*b.lineH + render.UITextBaseline
		render.DrawUIText(screen, line, r.X, y, col)
	}
}

// vstack stacks children vertically with a fixed gap. No visual background is
// painted — it is a layout-only widget suitable for grouping form fields inside
// a dialog body without adding a Container border.
type vstack struct {
	*core.BaseWidget
	children []core.Widget
	gap      int
}

func newVstack(id string, gap int, children ...core.Widget) *vstack {
	v := &vstack{
		BaseWidget: core.NewBaseWidget(id),
		children:   children,
		gap:        gap,
	}
	v.SetSelf(v)
	for _, c := range children {
		c.Base().SetParent(v) // Children returns them: their chains must reach the stack
	}
	return v
}

func (v *vstack) Measure(con render.Constraints) render.Size {
	totalH, maxW := 0, 0
	for i, c := range v.children {
		if i > 0 {
			totalH += v.gap
		}
		sz := c.Measure(render.Constraints{MaxW: con.MaxW})
		if sz.W > maxW {
			maxW = sz.W
		}
		totalH += sz.H
	}
	return render.Size{W: maxW, H: totalH}
}

func (v *vstack) Layout(r render.Rect) {
	v.SetBounds(r)
	y := r.Y
	for i, c := range v.children {
		if i > 0 {
			y += v.gap
		}
		sz := c.Measure(render.Constraints{MaxW: r.W})
		c.Layout(render.Rect{X: r.X, Y: y, W: r.W, H: sz.H})
		y += sz.H
	}
}

func (v *vstack) Draw(screen canvas.Surface) {
	for _, c := range v.children {
		c.Draw(screen)
	}
}

func (v *vstack) Children() []core.Widget { return v.children }

// ── shot factories ────────────────────────────────────────────────────────

func shotBasic() Shot {
	return Shot{
		Name: "dialog-basic", W: 1060, H: 440,
		Desc: `Basic dialog: title "Use location service?", three-line wrapped body text, ` +
			`Disagree + Agree text buttons. Mirrors the canonical MUI Dialog example.`,
		Expect: `Semi-transparent scrim darkens the canvas. A rounded SurfaceHigh ` +
			`surface sits above it with a drop shadow. "Use location service?" appears in a ` +
			`larger titleLarge font (~22px) pinned 24dp from the top edge. Three lines of body ` +
			`text fill the content area. "DISAGREE" and "AGREE" text buttons sit right-aligned ` +
			`in the footer, 8dp from the bottom edge.`,
		Make: func() core.Widget {
			d := dialogs.NewDialog("d")
			d.Title = "Use location service?"
			body := newBodyText("body", []string{
				"Let Google help apps determine location. This means",
				"sending anonymous location data to Google, even when",
				"no apps are running.",
			})
			d.SetContent(body)
			d.AddAction(textButton("disagree", "Disagree"))
			d.AddAction(textButton("agree", "Agree"))
			return newDialogScene("scene", d)
		},
	}
}

func shotScrollable() Shot {
	return Shot{
		Name: "dialog-scrollable", W: 1060, H: 440,
		Desc: `Scrollable dialog: title "Terms of Service", tall body content (~22 lines) that ` +
			`clearly overflows the capped body height (~12 lines visible), Decline + Accept buttons. ` +
			`Tests the M3 divider rule — 1px OutlineVariant lines appear at the title↔content and ` +
			`content↔actions boundaries when content overflows.`,
		Expect: `Scrim backdrop. "Terms of Service" in titleLarge. A thin horizontal OutlineVariant ` +
			`divider separates the title band from the body. Roughly 12 lines of body text are ` +
			`visible; the content is clearly cut off before the end, indicating scroll. A second ` +
			`divider separates the body from the "DECLINE" / "ACCEPT" footer. The two divider ` +
			`lines are the key visual signal for scrollability.`,
		Make: func() core.Widget {
			d := dialogs.NewDialog("d")
			d.Title = "Terms of Service"
			body := newBodyText("body", []string{
				"By using this service you agree to all terms and conditions.",
				"We reserve the right to change these terms at any time.",
				"Continued use constitutes acceptance of any changes.",
				"",
				"You may not use this service for any unlawful purpose or",
				"in any way that interrupts, damages, or impairs the service.",
				"",
				"We collect data as described in our Privacy Policy, which",
				"is incorporated into these terms by reference.",
				"",
				"These terms are governed by the laws of your jurisdiction.",
				"Disputes will be resolved by binding arbitration.",
				"",
				"Intellectual property rights belong to the service provider.",
				"You may not copy, reproduce, or distribute any content.",
				"",
				"Service availability is not guaranteed. We may suspend or",
				"terminate access at any time without prior notice.",
				"",
				"Limitation of liability: our total liability shall not exceed",
				"the amount you paid in the past twelve months.",
				"",
				"Contact us at legal@example.com with any questions.",
			})
			d.SetContent(body)
			d.AddAction(textButton("decline", "Decline"))
			d.AddAction(textButton("accept", "Accept"))
			return newDialogScene("scene", d)
		},
	}
}

func shotForm() Shot {
	return Shot{
		Name: "dialog-form", W: 1060, H: 440,
		Desc: `Form dialog: title "Subscribe to newsletter", a description label and a ` +
			`TextInput field stacked via vstack (no Container border), Cancel + Subscribe buttons. ` +
			`Mirrors MUI's "form dialog" example.`,
		Expect: `Scrim backdrop. "Subscribe to newsletter" in titleLarge. Below the title band, ` +
			`a brief description sentence, then an outlined TextInput labelled "Email address". ` +
			`No extra box or border around the form body. "CANCEL" and "SUBSCRIBE" text buttons ` +
			`sit right-aligned in the footer.`,
		Make: func() core.Widget {
			d := dialogs.NewDialog("d")
			d.Title = "Subscribe to newsletter"
			desc := inputs.NewLabel("desc", "To subscribe, enter your email address here.")
			email := inputs.NewTextInput("email")
			email.SetLabel("Email address")
			email.SetVariant(theme.TextInputFilled)
			body := newVstack("body", 12, desc, email)
			d.SetContent(body)
			d.AddAction(textButton("cancel", "Cancel"))
			d.AddAction(textButton("subscribe", "Subscribe"))
			return newDialogScene("scene", d)
		},
	}
}

func shotFullScreen() Shot {
	return Shot{
		Name: "dialog-fullscreen", W: 1060, H: 440,
		Desc: `Full-screen dialog: Variant=DialogFullScreen makes the surface cover the entire canvas ` +
			`with no margin and no rounded corners. Mirrors MUI's fullScreen prop.`,
		Expect: `No scrim or margin — the dialog surface fills the entire canvas edge-to-edge ` +
			`with sharp corners. "Full-screen dialog" title in titleLarge at the top. Body text ` +
			`occupies the middle region. "CANCEL" and "OK" text buttons sit right-aligned in the footer.`,
		Make: func() core.Widget {
			d := dialogs.NewDialog("d")
			d.SetVariant(dialogs.DialogFullScreen)
			d.Title = "Full-screen dialog"
			body := newBodyText("body", []string{
				"This dialog covers the entire viewport with no rounded",
				"corners and no surrounding scrim. Use it for mobile-style",
				"flows where the dialog IS the screen.",
			})
			d.SetContent(body)
			d.AddAction(textButton("cancel", "Cancel"))
			d.AddAction(textButton("ok", "Ok"))
			return newDialogScene("scene", d)
		},
	}
}

func shotSizeXS() Shot {
	return Shot{
		Name: "dialog-size-xs", W: 1060, H: 440,
		Desc: `XS-capped dialog: MaxWidthVariant=XS (444px) keeps the surface narrower ` +
			`than the default SM (600px) cap, useful for compact confirmations.`,
		Expect: `Scrim backdrop. Dialog surface is noticeably narrower than the canvas width ` +
			`(444px vs 1060px canvas), with visible scrim margins on each side. Title and body ` +
			`text wrap to the narrower column. Action buttons right-aligned in the footer.`,
		Make: func() core.Widget {
			d := dialogs.NewDialog("d")
			d.MaxWidthVariant = dialogs.DialogMaxWidthXS
			d.Title = "Confirm action"
			body := newBodyText("body", []string{
				"Are you sure you want to proceed? This will",
				"apply the selected changes immediately.",
			})
			d.SetContent(body)
			d.AddAction(textButton("cancel", "Cancel"))
			d.AddAction(textButton("confirm", "Confirm"))
			return newDialogScene("scene", d)
		},
	}
}

func shotSizeMD() Shot {
	return Shot{
		Name: "dialog-size-md", W: 1060, H: 440,
		Desc: `MD-capped dialog: MaxWidthVariant=MD (960px) produces a wide surface suitable ` +
			`for data-rich content like tables or comparison panels.`,
		Expect: `Scrim backdrop. Dialog surface spans ~960px of the 1060px canvas, with narrow ` +
			`scrim margins. Title and body text render in the wider column. Action buttons ` +
			`right-aligned in the footer.`,
		Make: func() core.Widget {
			d := dialogs.NewDialog("d")
			d.MaxWidthVariant = dialogs.DialogMaxWidthMD
			d.Title = "Select data source"
			body := newBodyText("body", []string{
				"Choose a data source to import. The preview panel on the right will update as",
				"you select different sources. Large datasets may take a moment to load.",
			})
			d.SetContent(body)
			d.AddAction(textButton("cancel", "Cancel"))
			d.AddAction(textButton("import", "Import"))
			return newDialogScene("scene", d)
		},
	}
}

func shotNonModal() Shot {
	return Shot{
		Name: "dialog-non-modal", W: 1060, H: 440,
		Desc: `Non-modal cookie banner: AnchorBottom=true + HideBackdrop=true. Message text ` +
			`and action buttons share a single horizontal row at the bottom of the canvas. ` +
			`A 1px OutlineVariant line separates the banner from the page above. No scrim; ` +
			`no rounded corners. Mirrors MUI's cookie-banner non-modal pattern.`,
		Expect: `No scrim. Page text visible in the upper area. A compact full-width ` +
			`SurfaceHigh bar is flush against the bottom edge with sharp corners ` +
			`and no margin. A thin OutlineVariant line sits at the banner's top edge. ` +
			`"We use cookies to improve your experience." sits left-aligned; ` +
			`"DECLINE" and "ACCEPT" text buttons sit right-aligned — all in the same row.`,
		Make: func() core.Widget {
			d := dialogs.NewDialog("d")
			d.SetVariant(dialogs.DialogAnchorBottom)
			d.HideBackdrop = true
			d.Padding = 16
			row := newBannerRow("banner",
				"Do you like cookies?",
				"We use cookies to improve your experience on our website.",
				textButton("decline", "Decline"),
				textButton("accept", "Accept"),
			)
			d.SetContent(row)
			return newNonModalScene("scene", d)
		},
	}
}
