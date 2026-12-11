package main

import (
	"fmt"
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/mainwindow"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func main() {
	// Activate the dark theme up-front so themed widgets (Button) pick up
	// the right palette during construction.
	theme.SetTheme(themes.Dark())

	// Build a small UI tree
	root := core.NewBaseWidget("root")
	root.SetStyle(&render.Style{BackgroundColor: &color.RGBA{R: 0x20, G: 0x20, B: 0x20, A: 0xff}, Padding: render.Box{Left: 10, Top: 10, Right: 10, Bottom: 10}})
	root.SetLayout(layout.NewVerticalLayout(10))

	// Theme toggle button: swaps Dark/Light at runtime to demonstrate the
	// SetTheme repaint hook.
	themeToggle := inputs.NewButton("themeToggle", "Switch to Light Theme")
	themeToggle.SetVariant(theme.ButtonFilled)
	isDark := true
	themeToggle.SubscribeClicked(func() {
		isDark = !isDark
		if isDark {
			theme.SetTheme(themes.Dark())
			themeToggle.Text = "Switch to Light Theme"
		} else {
			theme.SetTheme(themes.Light())
			themeToggle.Text = "Switch to Dark Theme"
		}
	})
	root.AddChild(themeToggle)

	// Responsive demo: shows a different label depending on window width.
	// Resize the window across the sm/md thresholds to swap children.
	mobileLbl := inputs.NewLabel("respMobile", "responsive: xs (< 600px)")
	mobileLbl.SetStyle(&render.Style{
		TextColor:       &color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		Padding:         render.Box{Left: 8, Top: 8, Right: 8, Bottom: 8},
		BackgroundColor: &color.RGBA{R: 0x80, G: 0x40, B: 0x40, A: 0xff},
	})
	tabletLbl := inputs.NewLabel("respTablet", "responsive: sm (600 – 900px)")
	tabletLbl.SetStyle(&render.Style{
		TextColor:       &color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		Padding:         render.Box{Left: 8, Top: 8, Right: 8, Bottom: 8},
		BackgroundColor: &color.RGBA{R: 0x40, G: 0x80, B: 0x40, A: 0xff},
	})
	desktopLbl := inputs.NewLabel("respDesktop", "responsive: md+ (>= 900px)")
	desktopLbl.SetStyle(&render.Style{
		TextColor:       &color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		Padding:         render.Box{Left: 8, Top: 8, Right: 8, Bottom: 8},
		BackgroundColor: &color.RGBA{R: 0x40, G: 0x40, B: 0x80, A: 0xff},
	})
	responsive := layout.NewResponsive("respDemo").
		Below(core.BreakpointSm, mobileLbl).
		Below(core.BreakpointMd, tabletLbl).
		Default(desktopLbl)
	root.AddChild(responsive)

	// Label 1: gradient background + icon + border
	lbl := inputs.NewLabel("title", "Glimmer — gradient + icon")
	img := ebiten.NewImage(32, 32)
	img.Fill(color.RGBA{R: 0xff, G: 0x80, B: 0x40, A: 0xff})
	lbl.Icon = img
	lbl.SetStyle(&render.Style{
		TextColor:          &color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		Padding:            render.Box{Left: 4, Top: 4, Right: 4, Bottom: 4},
		BackgroundGradient: &render.Gradient{Start: color.RGBA{R: 0x30, G: 0x30, B: 0x80, A: 0xff}, End: color.RGBA{R: 0x20, G: 0x80, B: 0xa0, A: 0xff}, Direction: "horizontal"},
		BorderWidth:        2,
		BorderColor:        &color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
	})
	root.AddChild(lbl)

	// Label 2: solid background, no icon
	lbl2 := inputs.NewLabel("solid", "Solid background")
	lbl2.SetStyle(&render.Style{
		TextColor:       &color.RGBA{R: 0, G: 0, B: 0, A: 0xff},
		Padding:         render.Box{Left: 6, Top: 6, Right: 6, Bottom: 6},
		BackgroundColor: &color.RGBA{R: 0xff, G: 0xff, B: 0x80, A: 0xff},
		BorderWidth:     1,
		BorderColor:     &color.RGBA{R: 0x80, G: 0x80, B: 0x80, A: 0xff},
	})
	root.AddChild(lbl2)

	// Label 3: rounded corners
	lbl3 := inputs.NewLabel("rounded", "Rounded corners")
	lbl3.SetStyle(&render.Style{
		TextColor:       &color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		Padding:         render.Box{Left: 8, Top: 8, Right: 8, Bottom: 8},
		BackgroundColor: &color.RGBA{R: 0x40, G: 0xc0, B: 0x80, A: 0xff},
		BorderWidth:     3,
		BorderColor:     &color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		BorderRadius:    12,
	})
	root.AddChild(lbl3)

	// Label 4: plain text
	lbl4 := inputs.NewLabel("plain", "Plain label with explicit boundary")
	lbl4.SetStyle(&render.Style{
		TextColor:   &color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		Padding:     render.Box{Left: 6, Top: 6, Right: 6, Bottom: 6},
		BorderWidth: 2,
		BorderColor: &color.RGBA{R: 0xff, G: 0x30, B: 0x30, A: 0xff},
	})
	root.AddChild(lbl4)

	// Button widget (extends Label)
	btn := inputs.NewButton("btnDemo", "Click Me")
	btn.SetVariant(theme.ButtonFilled)
	clickCount := 0
	btn.SubscribeClicked(func() {
		clickCount++
		btn.Text = fmt.Sprintf("Clicked x%d", clickCount)
	})
	root.AddChild(btn)

	// TextInput widget
	input := inputs.NewTextInput("inputDemo")
	input.SetPlaceholder("Type here...")
	input.SubscribeChanged(func(v string) {
		lbl4.Text = "Input: " + v
	})
	root.AddChild(input)

	// Checkbox (multi-option)
	checkboxStatus := inputs.NewLabel("checkboxStatus", "Checkbox: none")
	checkboxStatus.SetStyle(&render.Style{
		TextColor:   &color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		Padding:     render.Box{Left: 6, Top: 6, Right: 6, Bottom: 6},
		BorderWidth: 1,
		BorderColor: &color.RGBA{R: 0x66, G: 0x66, B: 0x66, A: 0xff},
	})

	checkbox := inputs.NewCheckbox("checkboxDemo", []string{"Shadows", "Bloom", "AA"})
	checkbox.SubscribeChanged(func(indexes []int) {
		if len(indexes) == 0 {
			checkboxStatus.Text = "Checkbox: none"
			return
		}
		values := make([]string, 0, len(indexes))
		for _, idx := range indexes {
			if idx >= 0 && idx < len(checkbox.Options) {
				values = append(values, checkbox.Options[idx])
			}
		}
		checkboxStatus.Text = "Checkbox: " + fmt.Sprintf("%v", values)
	})
	root.AddChild(checkbox)
	root.AddChild(checkboxStatus)

	// RadioButton (single select)
	radioStatus := inputs.NewLabel("radioStatus", "Radio: none")
	radioStatus.SetStyle(&render.Style{
		TextColor:   &color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		Padding:     render.Box{Left: 6, Top: 6, Right: 6, Bottom: 6},
		BorderWidth: 1,
		BorderColor: &color.RGBA{R: 0x66, G: 0x66, B: 0x66, A: 0xff},
	})

	radio := inputs.NewRadioButton("radioDemo", []string{"Easy", "Medium", "Hard"})
	radio.SubscribeChanged(func(e inputs.RadioChangeEvent) {
		radioStatus.Text = "Radio: " + e.Value
	})
	root.AddChild(radio)
	root.AddChild(radioStatus)

	// ComboBox
	comboStatus := inputs.NewLabel("comboStatus", "Combo: Weapon")
	comboStatus.SetStyle(&render.Style{
		TextColor:   &color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		Padding:     render.Box{Left: 6, Top: 6, Right: 6, Bottom: 6},
		BorderWidth: 1,
		BorderColor: &color.RGBA{R: 0x66, G: 0x66, B: 0x66, A: 0xff},
	})

	combo := inputs.NewComboBox("comboDemo", []string{"Weapon", "Potion", "Armor", "Scroll"})
	combo.SubscribeChanged(func(e inputs.ComboChangeEvent) {
		comboStatus.Text = "Combo: " + e.Value
	})
	root.AddChild(combo)
	root.AddChild(comboStatus)

	// RichTextEditor (pure-Go MVP)
	richStatus := inputs.NewLabel("richStatus", "RichText: 0 chars")
	richStatus.SetStyle(&render.Style{
		TextColor:   &color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		Padding:     render.Box{Left: 6, Top: 6, Right: 6, Bottom: 6},
		BorderWidth: 1,
		BorderColor: &color.RGBA{R: 0x66, G: 0x66, B: 0x66, A: 0xff},
	})

	richEditor := editors.NewEditor("richEditorDemo", editors.RichTextFlavor{})
	richEditor.Placeholder = "Use Ctrl+B/I/U for marks, Shift+Arrows to select, Enter for paragraph..."
	richEditor.SubscribeChanged(func(value string) {
		richStatus.Text = fmt.Sprintf("RichText: %d chars", len([]rune(value)))
	})
	root.AddChild(editors.NewEditorToolbar(richEditor))
	root.AddChild(richEditor)
	root.AddChild(richStatus)

	// 2x3 grid of buttons that stretch to fill leftover space.
	gridContainer := core.NewBaseWidget("gridContainer")
	gridContainer.SetMinSize(0, 140)
	gridContainer.SetStretch(0, 1)
	gridContainer.SetStyle(&render.Style{
		Padding:         render.Box{Left: 4, Top: 4, Right: 4, Bottom: 4},
		BackgroundColor: &color.RGBA{R: 0x18, G: 0x18, B: 0x18, A: 0xff},
		BorderWidth:     1,
		BorderColor:     &color.RGBA{R: 0x55, G: 0x55, B: 0x55, A: 0xff},
	})
	grid := layout.NewGridLayout(3, 6, 6)
	gridContainer.SetLayout(grid)
	for i := 0; i < 6; i++ {
		cell := inputs.NewButton(fmt.Sprintf("gridCell%d", i), fmt.Sprintf("Cell %d", i+1))
		cell.SetVariant(theme.ButtonFilled)
		cell.SetStretch(1, 1)
		grid.Add(cell)
	}
	root.AddChild(gridContainer)

	mw := mainwindow.NewMainWindow(root)
	mw.MeasureAndLayout(900, 980)

	if err := mainwindow.NewGame(mw).Run("glimmer demo", 900, 980); err != nil {
		log.Fatal(err)
	}
}
