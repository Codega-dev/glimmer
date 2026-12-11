package inputs

import (
	"fmt"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// spacingRolesTheme installs a minimal theme with the given SpacingBase and
// the tones the exercised draws resolve, returning to the previous theme on
// cleanup. TooltipArrowSize / TooltipAnchorGap are left zero so the arrow and
// anchor-gap fallbacks apply.
func spacingRolesTheme(t *testing.T, base int) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{
		Tokens: theme.Tokens{
			SpacingBase:      base,
			Surface:          color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
			OnSurface:        color.RGBA{A: 0xff},
			SurfaceDim:       color.RGBA{R: 0xf0, G: 0xf0, B: 0xf0, A: 0xff},
			InverseSurface:   color.RGBA{A: 0xff},
			InverseOnSurface: color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		},
		Icons: material.Set,
	})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// pickerActionGap mirrors datetime.pickerShell.layoutActions
// (datetime/picker_shell.go:211): the OK/Cancel row gap is the standard
// action-button gap. It lives here because an inputs (internal) test cannot
// import datetime without an import cycle; the diff must show the shell
// reading theme.GapUnitDefault, and this pins what that role resolves to.
func pickerActionGap(tok theme.Tokens) int { return tok.Space(theme.GapUnitDefault) }

// TestSurfaceSpacingUsesRoles pins the resolved px of every renamed spacing
// site at SpacingBase 4 (the values predating the role names) and that each
// follows SpacingBase 5 — the rename changed no pixel.
func TestSurfaceSpacingUsesRoles(t *testing.T) {
	for _, tc := range []struct {
		base                          int
		containerPad                  int
		noticePad, noticeGap          int
		noticeDot, noticeLine         int
		richLR, richTB                int
		plainLR, plainTB              int
		fieldLR, fieldTB              int
		filledBottom                  int
		toolbarPad, toolbarGap        int
		stackGap                      int
		toastMargin                   int
		timelineDefault, timelineComp int
		pickerGap                     int
		arrowFallback, anchorFallback int
	}{
		{base: 4,
			containerPad: 16,
			noticePad:    16, noticeGap: 12, noticeDot: 8, noticeLine: 4,
			richLR: 16, richTB: 12,
			plainLR: 8, plainTB: 4,
			fieldLR: 16, fieldTB: 12,
			toolbarPad: 8, toolbarGap: 4,
			stackGap:        4,
			toastMargin:     16,
			timelineDefault: 8, timelineComp: 4,
			pickerGap:     8,
			arrowFallback: 4, anchorFallback: 4,
		},
		{base: 5,
			containerPad: 20,
			noticePad:    20, noticeGap: 15, noticeDot: 10, noticeLine: 5,
			richLR: 20, richTB: 15,
			plainLR: 10, plainTB: 5,
			fieldLR: 20, fieldTB: 15,
			toolbarPad: 10, toolbarGap: 5,
			stackGap:        5,
			toastMargin:     20,
			timelineDefault: 10, timelineComp: 5,
			pickerGap:     10,
			arrowFallback: 5, anchorFallback: 5,
		},
	} {
		t.Run(fmt.Sprintf("base%d", tc.base), func(t *testing.T) {
			spacingRolesTheme(t, tc.base)
			tok := theme.Active().Tokens

			c := NewContainer("spacing-roles.container")
			if pad := c.EffectivePadding(); pad.Left != tc.containerPad || pad.Top != tc.containerPad ||
				pad.Right != tc.containerPad || pad.Bottom != tc.containerPad {
				t.Errorf("container padding = %+v, want %d on every side", pad, tc.containerPad)
			}

			n := NewNotice("spacing-roles.notice", "body")
			if got := n.padding(); got != tc.noticePad {
				t.Errorf("notice padding = %d, want %d", got, tc.noticePad)
			}
			if got := n.gap(); got != tc.noticeGap {
				t.Errorf("notice gap = %d, want %d", got, tc.noticeGap)
			}
			if got := n.dotGap(); got != tc.noticeDot {
				t.Errorf("notice dot gap = %d, want %d", got, tc.noticeDot)
			}
			if got := n.lineGap(); got != tc.noticeLine {
				t.Errorf("notice line gap = %d, want %d", got, tc.noticeLine)
			}

			rich := toolTipChrome(tok, true)
			if rich.Padding.Left != tc.richLR || rich.Padding.Right != tc.richLR ||
				rich.Padding.Top != tc.richTB || rich.Padding.Bottom != tc.richTB {
				t.Errorf("rich tooltip padding = %+v, want %dx%d", rich.Padding, tc.richLR, tc.richTB)
			}
			plain := toolTipChrome(tok, false)
			if plain.Padding.Left != tc.plainLR || plain.Padding.Right != tc.plainLR ||
				plain.Padding.Top != tc.plainTB || plain.Padding.Bottom != tc.plainTB {
				t.Errorf("plain tooltip padding = %+v, want %dx%d", plain.Padding, tc.plainLR, tc.plainTB)
			}
			if got := arrowSize(); got != tc.arrowFallback {
				t.Errorf("tooltip arrow fallback = %d, want %d", got, tc.arrowFallback)
			}
			if got := anchorGap(); got != tc.anchorFallback {
				t.Errorf("tooltip anchor gap fallback = %d, want %d", got, tc.anchorFallback)
			}

			fp := theme.FieldPadding(tok)
			if fp.Left != tc.fieldLR || fp.Right != tc.fieldLR || fp.Top != tc.fieldTB || fp.Bottom != tc.fieldTB {
				t.Errorf("FieldPadding = %+v, want %dx%d", fp, tc.fieldLR, tc.fieldTB)
			}
			// Filled vertical geometry moved from the deleted
			// theme.FilledFieldPadding / UnlabelledFilledFieldPadding into
			// fieldBoxGeom (Plan 690): the theme style keeps horizontal
			// insets only; the frame stamps the vertical padding per Size.
			ff := theme.FilledField(tok, tok.SurfaceDim)
			if ff.Padding.Left != tc.fieldLR || ff.Padding.Right != tc.fieldLR {
				t.Errorf("FilledField horizontal = %d/%d, want %d", ff.Padding.Left, ff.Padding.Right, tc.fieldLR)
			}
			if ff.Padding.Top != 0 || ff.Padding.Bottom != 0 {
				t.Errorf("FilledField vertical = %d/%d, want 0/0 (stamped by fieldBoxGeom)", ff.Padding.Top, ff.Padding.Bottom)
			}
			ug := fieldBoxGeom(theme.TextInputSizeMedium, theme.TextInputFilled, false, 1)
			if ug.padTop != ug.padBot {
				t.Errorf("unlabelled Filled pads = %d/%d, want symmetric", ug.padTop, ug.padBot)
			}
			if ug.boxH != 2*ug.padTop+render.UITextHeight {
				t.Errorf("unlabelled Filled box = %d, want 2*pad+body %d", ug.boxH, 2*ug.padTop+render.UITextHeight)
			}
			capH := fieldCaptionLineHeight()
			body := render.UITextHeight
			want := capH + body + tok.Space(2.5)
			if floor := fieldBoxFloor(theme.TextInputSizeMedium); want < floor {
				want = floor
			}
			lg := fieldBoxGeom(theme.TextInputSizeMedium, theme.TextInputFilled, true, 1)
			if lg.boxH != want {
				t.Errorf("labelled Filled box = %d, want %d", lg.boxH, want)
			}
			if lg.padTop+lg.padBot+capH+body != want {
				t.Errorf("labelled Filled pads %d/%d don't fill box %d", lg.padTop, lg.padBot, want)
			}
			if lg.padTop < tok.Space(1) {
				t.Errorf("labelled Filled top pad = %d, want >= Space(1)", lg.padTop)
			}

			tb := NewToolbar("spacing-roles.toolbar")
			if got := tb.pad(); got != tc.toolbarPad {
				t.Errorf("toolbar pad = %d, want %d", got, tc.toolbarPad)
			}
			if got := tb.gap(); got != tc.toolbarGap {
				t.Errorf("toolbar gap = %d, want %d", got, tc.toolbarGap)
			}

			nl := NewNotificationList("spacing-roles.list")
			nl.GapMult = 0
			nl.applyGap()
			vl, ok := nl.stackHost.LayoutEngine().(*layout.VerticalLayout)
			if !ok {
				t.Fatalf("stack host layout = %T, want *layout.VerticalLayout", nl.stackHost.LayoutEngine())
			}
			if vl.Spacing != tc.stackGap {
				t.Errorf("notification stack gap = %d, want %d", vl.Spacing, tc.stackGap)
			}

			const surfW, surfH = 400, 300
			surf := canvas.NewCPUSurface(surfW, surfH)
			w := NewNotice(nl.ID()+".toast", "hello")
			nl.toasts.active = []*toastSlot{{row: Row{Key: "spacing-roles"}, widget: w}}
			nl.DrawOverlay(surf)
			sb := nl.stackHost.Bounds()
			if got := surfH - (sb.Y + sb.H); got != tc.toastMargin {
				t.Errorf("toast bottom margin = %d, want %d", got, tc.toastMargin)
			}

			tl := NewTimeline("spacing-roles.timeline")
			if got := tok.Space(float64(tl.gap())); got != tc.timelineDefault {
				t.Errorf("timeline default gap = %d, want %d", got, tc.timelineDefault)
			}
			tl.SetVariant(TimelineCompact)
			if got := tok.Space(float64(tl.gap())); got != tc.timelineComp {
				t.Errorf("timeline compact gap = %d, want %d", got, tc.timelineComp)
			}
			tl.SetEvents([]TimelineEvent{{ID: "e1", Actor: "Ada Lovelace", Body: "hi"}})
			row, ok := tl.Children()[0].(*Container)
			if !ok {
				t.Fatalf("timeline row = %T, want *Container", tl.Children()[0])
			}
			hl, ok := row.LayoutEngine().(*layout.HorizontalLayout)
			if !ok {
				t.Fatalf("timeline row layout = %T, want *layout.HorizontalLayout", row.LayoutEngine())
			}
			if hl.Spacing != tok.Space(theme.GapUnitTight) {
				t.Errorf("timeline row dot gap = %d, want Space(GapUnitTight) %d",
					hl.Spacing, tok.Space(theme.GapUnitTight))
			}

			cd := NewCard("spacing-roles.card")
			if cd.GapUnits != theme.GapUnitDefault {
				t.Errorf("card GapUnits = %v, want theme.GapUnitDefault (%v)", cd.GapUnits, theme.GapUnitDefault)
			}
			bodyVL, ok := cd.body.LayoutEngine().(*layout.VerticalLayout)
			if !ok {
				t.Fatalf("card body layout = %T, want *layout.VerticalLayout", cd.body.LayoutEngine())
			}
			if bodyVL.Spacing != tok.Space(theme.GapUnitTight) {
				t.Errorf("card body stack gap = %d, want Space(GapUnitTight) %d",
					bodyVL.Spacing, tok.Space(theme.GapUnitTight))
			}
			cd.SetActions(NewButton("spacing-roles.card.act", "OK"))
			actHL, ok := cd.actions.LayoutEngine().(*layout.HorizontalLayout)
			if !ok {
				t.Fatalf("card actions layout = %T, want *layout.HorizontalLayout", cd.actions.LayoutEngine())
			}
			if actHL.Spacing != tok.Space(theme.GapUnitTight) {
				t.Errorf("card actions gap = %d, want Space(GapUnitTight) %d",
					actHL.Spacing, tok.Space(theme.GapUnitTight))
			}

			if got := pickerActionGap(tok); got != tc.pickerGap {
				t.Errorf("picker action gap = %d, want %d", got, tc.pickerGap)
			}
		})
	}
}
