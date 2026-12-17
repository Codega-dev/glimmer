// showcase exercises every widget Glimmer ships with M7. Layout uses
// GridLayout, TabView, and ScrollArea per the M7 acceptance criteria; the
// dark theme is applied at startup and a button toggles to the light theme.
package main

import (
	"fmt"
	"image/color"
	"log"
	"os"
	"path/filepath"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/editors"
	_ "github.com/ricochet2200/glimmer/editors/docx"
	"github.com/ricochet2200/glimmer/editors/golang"
	_ "github.com/ricochet2200/glimmer/editors/lsp"
	"github.com/ricochet2200/glimmer/files"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/mainwindow"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
	"github.com/ricochet2200/glimmer/uml"
)

// uniquePath returns base if it doesn't exist, otherwise appends "-N" before
// the extension until a free name is found. Lets the explorer's "New File"
// item create another untitled when one already exists.
func uniquePath(base string) string {
	if _, err := os.Stat(base); os.IsNotExist(err) {
		return base
	}
	dir, name := filepath.Split(base)
	ext := filepath.Ext(name)
	stem := name[:len(name)-len(ext)]
	for i := 2; ; i++ {
		candidate := filepath.Join(dir, fmt.Sprintf("%s-%d%s", stem, i, ext))
		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			return candidate
		}
	}
}

// buildRoot sets the dark theme and builds the showcase widget tree.
func buildRoot(sandbox string) core.Widget {
	theme.SetTheme(themes.Dark())

	root := core.NewBaseWidget("root")
	root.SetStyle(&render.Style{
		BackgroundColor: &color.RGBA{R: 0x18, G: 0x18, B: 0x18, A: 0xff},
		Padding:         render.Box{Left: 8, Top: 8, Right: 8, Bottom: 8},
	})
	root.SetLayout(layout.NewVerticalLayout(8))

	// --- top bar: menu + theme toggle ---
	topBar := core.NewBaseWidget("topbar")
	topBar.SetLayout(layout.NewHorizontalLayout(8))

	menubar := inputs.NewMenuBar("mb")
	fileMenu := inputs.NewMenu("file", []menus.MenuItem{
		{Label: "New", OnClick: func() { fmt.Println("File → New") }},
		{Label: "Open", OnClick: func() { fmt.Println("File → Open") }},
		{Label: ""},
		{Label: "Quit", OnClick: func() { fmt.Println("File → Quit") }},
	})
	editMenu := inputs.NewMenu("edit", []menus.MenuItem{
		{Label: "Undo", OnClick: func() { fmt.Println("Edit → Undo") }},
		{Label: "Redo", OnClick: func() { fmt.Println("Edit → Redo") }},
	})
	menubar.Add("File", fileMenu)
	menubar.Add("Edit", editMenu)
	topBar.AddChild(menubar)

	topBar.AddChild(inputs.NewSpacer("topspace"))

	themeToggle := inputs.NewButton("themeBtn", "Switch to Light")
	themeToggle.SetVariant(theme.ButtonFilled)
	isDark := true
	themeToggle.SubscribeClicked(func() {
		isDark = !isDark
		if isDark {
			theme.SetTheme(themes.Dark())
			themeToggle.Text = "Switch to Light"
		} else {
			theme.SetTheme(themes.Light())
			themeToggle.Text = "Switch to Dark"
		}
	})
	topBar.AddChild(themeToggle)
	root.AddChild(topBar)

	// --- tab view holds three demo panels ---
	tabs := inputs.NewTabView("showcase")
	tabs.SetStretch(1, 1)

	// Tab 1: a 2-column grid of common controls.
	tab1Container := inputs.NewContainer("tab1")
	tab1Grid := layout.NewGridLayout(2, 12, 12)
	tab1Container.SetLayout(tab1Grid)

	tab1Grid.Add(inputs.NewLabel("lbl", "Label widget"))
	btnDemo := inputs.NewButton("btn", "Button")
	btnDemo.SetVariant(theme.ButtonFilled)
	tab1Grid.Add(btnDemo)

	input := inputs.NewTextInput("input")
	input.SetPlaceholder("Type here...")
	tab1Grid.Add(inputs.NewLabel("inputLbl", "TextInput"))
	tab1Grid.Add(input)

	cb := inputs.NewCheckbox("cb", []string{"A", "B", "C"})
	tab1Grid.Add(inputs.NewLabel("cbLbl", "Checkbox"))
	tab1Grid.Add(cb)

	rb := inputs.NewRadioButton("rb", []string{"One", "Two", "Three"})
	tab1Grid.Add(inputs.NewLabel("rbLbl", "RadioButton"))
	tab1Grid.Add(rb)

	cmb := inputs.NewComboBox("cmb", []string{"alpha", "beta", "gamma"})
	tab1Grid.Add(inputs.NewLabel("cmbLbl", "ComboBox"))
	tab1Grid.Add(cmb)

	progress := inputs.NewProgressBar("prog")
	progress.Value = 0.6
	tab1Grid.Add(inputs.NewLabel("progLbl", "ProgressBar"))
	tab1Grid.Add(progress)

	bufferProg := inputs.NewProgressBar("progBuf")
	bufferProg.Buffered = true
	bufferProg.Value = 0.3
	bufferProg.ValueBuffer = 0.7
	tab1Grid.Add(inputs.NewLabel("progBufLbl", "ProgressBar (buffer)"))
	tab1Grid.Add(bufferProg)

	circ := inputs.NewCircularProgress("circ")
	circ.Value = 0.65
	tab1Grid.Add(inputs.NewLabel("circLbl", "CircularProgress"))
	tab1Grid.Add(circ)

	slider := inputs.NewSlider("sl")
	slider.Min = 0
	slider.Max = 100
	slider.SetValue(30)
	sliderLabel := inputs.NewLabel("slLbl", "Slider: 30")
	slider.SubscribeChanged(func(v float64) {
		sliderLabel.Text = fmt.Sprintf("Slider: %.0f", v)
	})
	tab1Grid.Add(sliderLabel)
	tab1Grid.Add(slider)

	tabs.AddTab("Controls", tab1Container)

	// TextField tab: each MUI variant × the major props (Label, HelperText,
	// Error, Required, Multiline, Password, Number, MaxLength counter,
	// adornment).
	tfTab := inputs.NewContainer("tfTab")
	tfTab.SetLayout(layout.NewVerticalLayout(12))

	mkRow := func(label string, variant theme.TextInputVariant) core.Widget {
		row := core.NewBaseWidget("tf-row-" + label)
		row.SetLayout(layout.NewHorizontalLayout(16))

		idle := inputs.NewTextInput("tf-" + label + "-idle")
		idle.SetVariant(variant)
		idle.SetLabel(label + " idle")
		idle.SetHelperText("supporting text")
		row.AddChild(idle)

		req := inputs.NewTextInput("tf-" + label + "-req")
		req.SetVariant(variant)
		req.SetLabel("Username")
		req.Required = true
		req.SetHelperText("letters and digits only")
		row.AddChild(req)

		err := inputs.NewTextInput("tf-" + label + "-err")
		err.SetVariant(variant)
		err.SetLabel("Email")
		err.SetError(true)
		err.SetErrorText("invalid address")
		row.AddChild(err)

		dis := inputs.NewTextInput("tf-" + label + "-dis")
		dis.SetVariant(variant)
		dis.SetLabel("Disabled")
		dis.SetHelperText("read-only")
		dis.Enabled = false
		dis.SetText("locked value")
		row.AddChild(dis)
		return row
	}
	tfTab.AddChild(mkRow("Filled", theme.TextInputFilled))
	tfTab.AddChild(mkRow("Outlined", theme.TextInputOutlined))

	// Multiline + special types.
	special := core.NewBaseWidget("tf-special")
	special.SetLayout(layout.NewHorizontalLayout(16))

	multi := inputs.NewTextInput("tf-multi")
	multi.SetVariant(theme.TextInputOutlined)
	multi.SetLabel("Multiline")
	multi.SetHelperText("Enter inserts a newline; Ctrl+Enter submits")
	multi.Multiline = true
	multi.MinRows = 3
	multi.MaxRows = 4
	multi.SetText("first line\nsecond line\nthird line\nfourth line\nfifth line\nsixth line")
	special.AddChild(multi)

	pwd := inputs.NewTextInput("tf-pwd")
	pwd.SetVariant(theme.TextInputOutlined)
	pwd.SetLabel("Password")
	pwd.Type = theme.TextInputTypePassword
	pwd.SetHelperText("masked")
	special.AddChild(pwd)

	counted := inputs.NewTextInput("tf-count")
	counted.SetVariant(theme.TextInputOutlined)
	counted.SetLabel("Bio")
	counted.MaxLength = 60
	counted.ShowCounter = true
	counted.SetHelperText("max 60 chars")
	special.AddChild(counted)

	tfTab.AddChild(special)
	tabs.AddTab("TextField", tfTab)

	// Button tab: M3 variants × sizes, plus loading and fullWidth examples.
	btnTab := inputs.NewContainer("btnTab")
	btnTab.SetLayout(layout.NewVerticalLayout(12))

	mkBtnRow := func(name string, variant theme.ButtonVariant) core.Widget {
		row := core.NewBaseWidget("btn-row-" + name)
		row.SetLayout(layout.NewHorizontalLayout(12))
		small := inputs.NewButton("btn-"+name+"-sm", "Small")
		small.SetVariant(variant)
		small.SetSize(theme.ButtonSizeSmall)
		row.AddChild(small)

		med := inputs.NewButton("btn-"+name+"-md", "Medium")
		med.SetVariant(variant)
		row.AddChild(med)

		large := inputs.NewButton("btn-"+name+"-lg", "Large")
		large.SetVariant(variant)
		large.SetSize(theme.ButtonSizeLarge)
		row.AddChild(large)

		withIcons := inputs.NewButton("btn-"+name+"-icons", "Save")
		withIcons.SetVariant(variant)
		withIcons.SetStartIcon("save")
		withIcons.SetEndIcon("arrow_forward")
		row.AddChild(withIcons)

		loading := inputs.NewButton("btn-"+name+"-load", "Submitting")
		loading.SetVariant(variant)
		loading.SetLoading(true)
		row.AddChild(loading)
		return row
	}
	btnTab.AddChild(mkBtnRow("filled", theme.ButtonFilled))
	btnTab.AddChild(mkBtnRow("outlined", theme.ButtonOutlined))
	btnTab.AddChild(mkBtnRow("text", theme.ButtonText))

	fullW := inputs.NewButton("btn-full", "Full-width primary action")
	fullW.SetVariant(theme.ButtonFilled)
	fullW.SetFullWidth(true)
	btnTab.AddChild(fullW)

	tabs.AddTab("Button", btnTab)

	// TextStyle tab — every UI text style variant rendered side-by-side.
	typoTab := inputs.NewContainer("typoTab")
	typoTab.SetLayout(layout.NewVerticalLayout(8))
	for _, o := range theme.UITextStyleVariants() {
		if o.Variant == theme.UITextStyleInherit {
			continue
		}
		l := inputs.NewLabel("typo-"+o.Name, o.Name+" — The quick brown fox")
		l.Typography = o.Variant
		typoTab.AddChild(l)
	}
	tabs.AddTab("Text Styles", typoTab)

	// Slider tab — single, marks, range, value-label-inputs.
	slTab := inputs.NewContainer("slTab")
	slTab.SetLayout(layout.NewVerticalLayout(16))

	slBasic := inputs.NewSlider("sl-basic")
	slBasic.Min, slBasic.Max = 0, 100
	slBasic.SetValue(30)
	slBasic.ValueLabelDisplay = inputs.SliderValueLabelAuto
	basicLbl := inputs.NewLabel("sl-basic-lbl", "Continuous (auto value-label): 30")
	slBasic.SubscribeChanged(func(v float64) {
		basicLbl.Text = fmt.Sprintf("Continuous (auto value-label): %.0f", v)
	})
	slTab.AddChild(basicLbl)
	slTab.AddChild(slBasic)

	slDiscrete := inputs.NewSlider("sl-discrete")
	slDiscrete.Min, slDiscrete.Max = 0, 10
	slDiscrete.SetValue(5)
	slDiscrete.Step = 1
	slDiscrete.MarksAuto = true
	slDiscrete.ValueLabelDisplay = inputs.SliderValueLabelOn
	slTab.AddChild(inputs.NewLabel("sl-discrete-lbl", "Discrete (Step=1, marks-auto, label always on)"))
	slTab.AddChild(slDiscrete)

	slMarks := inputs.NewSlider("sl-marks")
	slMarks.Min, slMarks.Max = 0, 100
	slMarks.SetValue(60)
	slMarks.Marks = []inputs.SliderMark{
		{Value: 0, Label: "0°C"},
		{Value: 25, Label: "25°C"},
		{Value: 50, Label: "50°C"},
		{Value: 75, Label: "75°C"},
		{Value: 100, Label: "100°C"},
	}
	slTab.AddChild(inputs.NewLabel("sl-marks-lbl", "Custom labelled marks"))
	slTab.AddChild(slMarks)

	slRange := inputs.NewSlider("sl-range")
	slRange.Min, slRange.Max = 0, 100
	slRange.Range = true
	slRange.SetValue(20)
	slRange.SetValue2(75)
	slRange.ValueLabelDisplay = inputs.SliderValueLabelAuto
	slTab.AddChild(inputs.NewLabel("sl-range-lbl", "Range (dual-handle, auto value-label)"))
	slTab.AddChild(slRange)

	tabs.AddTab("Slider", slTab)

	// Progress tab — color variants for both LinearProgress and CircularProgress.
	progTab := inputs.NewContainer("progTab")
	progTab.SetLayout(layout.NewVerticalLayout(8))
	mkLinearVariant := func(name string, v inputs.ProgressVariant) core.Widget {
		row := core.NewBaseWidget("prog-row-" + name)
		row.SetLayout(layout.NewHorizontalLayout(12))
		row.AddChild(inputs.NewLabel("prog-lbl-"+name, name))
		bar := inputs.NewProgressBar("prog-bar-" + name)
		bar.Variant = v
		bar.Value = 0.65
		bar.SetStretch(1, 0)
		row.AddChild(bar)
		return row
	}
	progTab.AddChild(mkLinearVariant("primary", inputs.ProgressDefault))
	progTab.AddChild(mkLinearVariant("success", inputs.ProgressSuccess))
	progTab.AddChild(mkLinearVariant("warning", inputs.ProgressWarning))
	progTab.AddChild(mkLinearVariant("error", inputs.ProgressError))
	progTab.AddChild(mkLinearVariant("info", inputs.ProgressInfo))

	progTab.AddChild(inputs.NewLabel("circ-hdr", "CircularProgress — same variants + Thickness"))
	circRow := core.NewBaseWidget("circ-row")
	circRow.SetLayout(layout.NewHorizontalLayout(16))
	mkCirc := func(name string, v inputs.ProgressVariant, thickness int) core.Widget {
		c := inputs.NewCircularProgress("circ-" + name)
		c.Variant = v
		c.Value = 0.65
		c.Thickness = thickness
		return c
	}
	circRow.AddChild(mkCirc("primary", inputs.ProgressDefault, 4))
	circRow.AddChild(mkCirc("success", inputs.ProgressSuccess, 4))
	circRow.AddChild(mkCirc("warning", inputs.ProgressWarning, 6))
	circRow.AddChild(mkCirc("error", inputs.ProgressError, 8))
	progTab.AddChild(circRow)

	// The indeterminate spinner animates every frame while shown, so it lives
	// on this tab rather than the one the window opens on: the showcase idles
	// (and skips drawing) until someone selects Progress.
	circIndet := inputs.NewCircularProgress("circIndet")
	circIndet.Indeterminate = true
	progTab.AddChild(inputs.NewLabel("circIndetLbl", "CircularProgress (indeterminate)"))
	progTab.AddChild(circIndet)

	tabs.AddTab("Progress", progTab)

	// Accordion tab — exercise the expand/collapse animation. Uses
	// AccordionGroup with default Exclusive=true so opening one section
	// auto-collapses the others (MUI expansion-controlled pattern).
	accTab := inputs.NewContainer("accTab")
	accTab.SetLayout(layout.NewVerticalLayout(4))
	mkAcc := func(id, title, body string, expanded bool) *inputs.Accordion {
		a := inputs.NewAccordion(id, title)
		bodyC := inputs.NewContainer(id + "-body")
		bodyC.SetLayout(layout.NewVerticalLayout(4))
		bodyC.SetStyle(&render.Style{Padding: render.Box{Left: 16, Top: 12, Right: 16, Bottom: 12}})
		for i, line := range []string{body, body, body} {
			bodyC.AddChild(inputs.NewLabel(fmt.Sprintf("%s-l-%d", id, i), line))
		}
		a.SetBody(bodyC)
		a.SetExpanded(expanded)
		return a
	}
	accGroup := inputs.NewAccordionGroup("accGroup")
	accGroup.AddSection(mkAcc("acc1", "General", "General settings live here.", true))
	accGroup.AddSection(mkAcc("acc2", "Advanced", "Advanced settings live here.", false))
	accGroup.AddSection(mkAcc("acc3", "About", "About content lives here.", false))
	accTab.AddChild(accGroup)
	tabs.AddTab("Accordion", accTab)

	// Selectors tab — exercises ComboBox (multi + groupBy), Autocomplete
	// (groupBy), and ButtonGroup (color + size + disabled).
	selTab := inputs.NewContainer("selTab")
	selTab.SetLayout(layout.NewVerticalLayout(12))

	// Multi-select combo with groups.
	mcb := inputs.NewComboBox("mcb",
		[]string{"Apple", "Apricot", "Banana", "Blueberry", "Cherry", "Cranberry"})
	mcb.Multiple = true
	mcb.GroupBy = func(idx int, v string) string {
		return string(v[0])
	}
	mcbLbl := inputs.NewLabel("mcb-lbl", "Multi-select ComboBox with groupBy(first letter)")
	mcb.SubscribeChanged(func(ev inputs.ComboChangeEvent) {
		mcbLbl.Text = fmt.Sprintf("Multi-select ComboBox — %d selected", len(ev.Selected))
	})
	selTab.AddChild(mcbLbl)
	selTab.AddChild(mcb)

	// Autocomplete (ComboBox in its ComboAutocomplete variant) with groupBy.
	ac := inputs.NewComboBox("ac",
		[]string{"Albania", "Algeria", "Andorra", "Brazil", "Bulgaria", "Canada"})
	ac.SetComboVariant(inputs.ComboAutocomplete)
	ac.GroupBy = func(idx int, v string) string { return string(v[0]) }
	selTab.AddChild(inputs.NewLabel("ac-lbl", "Autocomplete (ComboAutocomplete) with groupBy(first letter)"))
	selTab.AddChild(ac)

	// ButtonGroup color + size demo: a selecting group is a Segmented strip
	// (one outlined strip, the chosen option filled); beside it rides one
	// connected Filled action bar with no selection, so the showcase stops
	// teaching the grey-hole look (a Filled group with a selection reads as
	// two Primary slabs around an unfilled hole).
	for _, row := range []struct {
		label string
		color inputs.WidgetColor
	}{
		{"primary (default)", inputs.WidgetColorPrimary},
		{"error", inputs.WidgetColorError},
		{"success", inputs.WidgetColorSuccess},
	} {
		selTab.AddChild(inputs.NewLabel("bg-lbl-"+row.label, "Segmented group color="+row.label))
		bg := inputs.NewSegmentedGroup("bg-"+row.label, "Left", "Center", "Right")
		bg.SetColor(row.color)
		bg.SetSize(theme.ButtonSizeSmall)
		bg.Select(0)
		selTab.AddChild(bg)
		selTab.AddChild(inputs.NewLabel("bg-bar-lbl-"+row.label, "Connected Filled action bar (no selection)"))
		bar := inputs.NewButtonGroup("bg-bar-"+row.label, theme.ButtonFilled)
		bar.AddActionButton("bg-bar-"+row.label+"-l", "Left", nil)
		bar.AddActionButton("bg-bar-"+row.label+"-c", "Center", nil)
		bar.AddActionButton("bg-bar-"+row.label+"-r", "Right", nil)
		bar.SetColor(row.color)
		bar.SetSize(theme.ButtonSizeSmall)
		selTab.AddChild(bar)
	}

	tabs.AddTab("Selectors", selTab)

	// Forms tab — exercises Checkbox/Radio sizes + colors, NumberInput
	// with validation, and Divider variants.
	formsTab := inputs.NewContainer("formsTab")
	formsTab.SetLayout(layout.NewVerticalLayout(12))

	formsTab.AddChild(inputs.NewLabel("frm-cb-lbl", "Checkbox — Medium (default) and Small"))
	cbMed := inputs.NewCheckbox("frm-cb-med", []string{"Apples", "Bananas", "Cherries"})
	cbMed.Color = inputs.WidgetColorSuccess
	formsTab.AddChild(cbMed)
	cbSm := inputs.NewCheckbox("frm-cb-sm", []string{"Dense option 1", "Dense option 2"})
	cbSm.Size = inputs.SelectableSizeSmall
	cbSm.Color = inputs.WidgetColorError
	formsTab.AddChild(cbSm)

	formsTab.AddChild(inputs.NewLabel("frm-r-lbl", "Radio — Medium (default) and Small"))
	rbMed := inputs.NewRadioButton("frm-r-med", []string{"Solo", "Duo", "Trio"})
	rbMed.SelectedIndex = 0
	rbMed.Color = inputs.WidgetColorPrimary
	formsTab.AddChild(rbMed)
	rbSm := inputs.NewRadioButton("frm-r-sm", []string{"Compact A", "Compact B"})
	rbSm.Size = inputs.SelectableSizeSmall
	rbSm.Color = inputs.WidgetColorWarning
	rbSm.SelectedIndex = 1
	formsTab.AddChild(rbSm)

	formsTab.AddChild(inputs.NewLabel("frm-r-card-lbl", "Radio — Card variant (title / description / trailing)"))
	rbCard := inputs.NewRadioButton("frm-r-card", []string{"Small", "Medium", "Large"})
	rbCard.SetVariant(inputs.RadioCard)
	rbCard.Descriptions = []string{
		"8gb/4CPUs · 160 GB SSD disk",
		"16gb/6CPUs · 320 GB SSD disk",
		"32gb/8CPUs · 640 GB SSD disk",
	}
	rbCard.Trailing = []string{"$40/mo", "$80/mo", "$120/mo"}
	rbCard.SelectedIndex = 0
	formsTab.AddChild(rbCard)

	formsTab.AddChild(inputs.NewLabel("frm-num-lbl", "NumberInput — bounded with validation feedback"))
	num := inputs.NewNumberInput("frm-num")
	num.Min, num.Max, num.Step = 0, 100, 5
	num.SetValue(50)
	num.SetHelperText("Pick a value between 0 and 100")
	formsTab.AddChild(num)

	formsTab.AddChild(inputs.NewLabel("frm-div-lbl", "Divider variants + textAlign"))
	formsTab.AddChild(inputs.NewSeparator("frm-div-fw"))
	mid := inputs.NewSeparator("frm-div-mid")
	mid.Variant = inputs.DividerMiddle
	formsTab.AddChild(mid)
	inset := inputs.NewSeparator("frm-div-inset")
	inset.Variant = inputs.DividerInset
	formsTab.AddChild(inset)
	withText := inputs.NewSeparator("frm-div-text")
	withText.Text = "OR"
	withText.TextAlign = inputs.TextAlignCenter
	formsTab.AddChild(withText)
	leftText := inputs.NewSeparator("frm-div-lefttext")
	leftText.Text = "Section 2"
	leftText.TextAlign = inputs.TextAlignLeft
	formsTab.AddChild(leftText)

	tabs.AddTab("Forms", formsTab)

	// Tab 2: a ListView of items inside a ScrollArea, plus a TreeView.
	tab2 := core.NewBaseWidget("tab2")
	tab2.SetLayout(layout.NewHorizontalLayout(12))

	scroll := inputs.NewContainer("scroll")
	scroll.SetVariant(theme.ContainerPlain)
	scroll.OverflowY = inputs.OverflowAuto
	list := inputs.NewList("list")
	listItems := make([]inputs.Row, 0, 60)
	for i := 0; i < 60; i++ {
		name := fmt.Sprintf("Item #%03d", i+1)
		listItems = append(listItems, inputs.Row{Key: inputs.RowKey(name), Label: name})
	}
	list.SetSource(&inputs.SliceSource[inputs.Row]{
		Items: listItems,
		Key:   func(r inputs.Row) inputs.RowKey { return r.Key },
		Row:   func(r inputs.Row) inputs.Row { return r },
	})
	list.SetCellFor(func(n *inputs.TreeNode) core.Widget {
		return inputs.NewLabel("list-row-"+n.Label, n.Label)
	})
	scroll.AddChild(list)
	tab2.AddChild(scroll)

	tree := inputs.NewTree("tree")
	tree.SetColumns([]inputs.TreeColumn{{Width: 0}})
	tree.SuppressHeader = true
	// No HideRoot: the "Project" row itself is visible above its children.
	treeKids := map[inputs.RowKey][]inputs.Row{
		"Project": {
			{Key: "src", Label: "src", HasKids: true},
			{Key: "test", Label: "test", HasKids: true},
			{Key: "README.md", Label: "README.md"},
		},
		"src": {
			{Key: "main.go", Label: "main.go"},
			{Key: "util.go", Label: "util.go"},
		},
		"test": {
			{Key: "main_test.go", Label: "main_test.go"},
		},
	}
	treeSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{
		{Key: "Project", Label: "Project", HasKids: true},
	}, Key: func(r inputs.Row) inputs.RowKey {
		return r.Key
	}, Row: func(r inputs.Row) inputs.Row {
		return r
	}, Kids: func(r inputs.Row) []inputs.Row {
		return treeKids[r.Key]
	}}
	tree.SetSource(treeSrc)
	for _, key := range []inputs.RowKey{"Project", "src"} {
		for _, n := range tree.VisibleNodes() {
			if tree.RowKeyOf(n) == key && !n.Expanded {
				tree.ToggleExpand(n)
				break
			}
		}
	}
	tree.CellFor = func(n *inputs.TreeNode, _ int) core.Widget {
		return inputs.NewLabel("tree-row-"+n.Label, n.Label)
	}
	tab2.AddChild(tree)

	tabs.AddTab("Lists", tab2)

	// Tab: FileExplorer rooted in a sandbox temp dir so the showcase can
	// exercise mutations (rename / new / delete / move) against real
	// filesystem state without touching the user's repo. Glimmer never
	// touches os.* itself — every hook below is caller code.
	filesTab := core.NewBaseWidget("filesTab")
	filesTab.SetLayout(layout.NewVerticalLayout(8))

	for _, name := range []string{"README.md", "main.go", "util.go"} {
		_ = os.WriteFile(filepath.Join(sandbox, name), []byte("// "+name+"\n"), 0o644)
	}
	_ = os.Mkdir(filepath.Join(sandbox, "pkg"), 0o755)
	_ = os.WriteFile(filepath.Join(sandbox, "pkg", "lib.go"), []byte("package pkg\n"), 0o644)

	filesHint := inputs.NewLabel("filesHint",
		"Sandboxed at "+sandbox+" · Right-click for menu · F2 rename · Del delete · Drag onto a folder to move")
	filesTab.AddChild(filesHint)

	// FileExplorer handles its own scrolling (toolbar stays fixed), so no
	// ScrollArea wrapper is needed. Resizable is already true by default.
	explorer := files.NewFileExplorer("explorer")
	explorer.SetMinSize(220, 180)
	explorer.SetPreferredSize(320, 360)
	// Stretch=0 so the SE-handle drag sticks.
	explorer.SetStretch(0, 0)
	explorer.SubscribeOpenFile(func(e files.FileEntry) {
		fmt.Printf("[explorer] open %s\n", e.Path)
	})
	explorer.OnNewFile = func(parentDir, name string) error {
		path := uniquePath(filepath.Join(parentDir, name))
		return os.WriteFile(path, nil, 0o644)
	}
	explorer.OnNewFolder = func(parentDir, name string) error {
		return os.Mkdir(uniquePath(filepath.Join(parentDir, name)), 0o755)
	}
	explorer.OnRename = func(e files.FileEntry, newName string) error {
		return os.Rename(e.Path, filepath.Join(filepath.Dir(e.Path), newName))
	}
	explorer.OnDelete = func(es []files.FileEntry) error {
		for _, e := range es {
			if err := os.RemoveAll(e.Path); err != nil {
				return err
			}
		}
		return nil
	}
	explorer.OnMove = func(srcs []files.FileEntry, destDir string) error {
		for _, s := range srcs {
			if err := os.Rename(s.Path, filepath.Join(destDir, s.Name)); err != nil {
				return err
			}
		}
		return nil
	}
	explorer.SetRoot(sandbox)
	filesTab.AddChild(explorer)
	tabs.AddTab("Files", filesTab)

	// Tab 3: a Splitter with rich text and a color picker demo.
	split := inputs.NewSplitter("split", inputs.SplitterVertical)
	editor := editors.NewEditor("editor", editors.RichTextFlavor{})
	editor.Placeholder = "Rich text on the left..."
	// Fill the splitter pane: the Field variant sizes to its content and stops
	// at its row cap, which is right in a form and wrong for a pane editor.
	editor.SetStretch(1, 1)
	// Wrap the editor in a vertical container with the M10.4 toolbar.
	editorPane := inputs.NewContainer("editorPane")
	editorPane.SetLayout(layout.NewVerticalLayout(0))
	editorPane.AddChild(editors.NewEditorToolbar(editor))
	editorPane.AddChild(editor)
	right := inputs.NewContainer("rightside")
	right.SetLayout(layout.NewVerticalLayout(8))
	right.AddChild(inputs.NewLabel("rl", "Right pane"))

	indeterminate := inputs.NewProgressBar("indet")
	indeterminate.Indeterminate = true
	right.AddChild(indeterminate)

	openDialog := inputs.NewButton("openDlg", "Open Dialog")
	openDialog.SetVariant(theme.ButtonFilled)
	right.AddChild(openDialog)

	openFileBtn := inputs.NewButton("openFileDlg", "Open File…")
	openFileBtn.SetVariant(theme.ButtonFilled)
	right.AddChild(openFileBtn)
	openFileStatus := inputs.NewLabel("openFileStatus", "(no file selected)")
	right.AddChild(openFileStatus)

	// Color surface demo: the full ColorWheelChooser (HSL wheel + alpha +
	// H/S/L + hex) beside the bare ColorWheel selection surface it composes.
	right.AddChild(inputs.NewLabel("ccLbl", "ColorWheelChooser (wheel + fields) and the bare ColorWheel surface:"))
	ccRow := inputs.NewContainer("ccRow")
	ccRow.SetLayout(layout.NewHorizontalLayout(8))

	ccSmall := inputs.NewContainer("ccSmall")
	ccSmall.SetLayout(layout.NewVerticalLayout(0))
	ccSmall.SetMinSize(360, 300)
	ccSmall.SetPreferredSize(360, 300)
	ccSmall.AddChild(inputs.NewColorWheelChooser("cwDemo"))
	ccRow.AddChild(ccSmall)

	ccLarge := inputs.NewContainer("ccLarge")
	ccLarge.SetLayout(layout.NewVerticalLayout(0))
	ccLarge.SetMinSize(280, 280)
	ccLarge.SetPreferredSize(280, 280)
	ccLarge.AddChild(inputs.NewColorWheel("ccWheelDemo"))
	ccRow.AddChild(ccLarge)

	right.AddChild(ccRow)

	split.SetChildren(editorPane, right)
	tabs.AddTab("Layout", split)

	// Tab 4: M10.10 collab demo — two SharedEditors over the same in-process
	// LocalOpLog + SharedAwarenessRegistry. Edits in either pane appear in
	// both, and each pane shows the other user's caret + username pill.
	collabSplit := inputs.NewSplitter("collab", inputs.SplitterVertical)
	collabFlavor := editors.PlainTextFlavor{}
	collabDoc := collabFlavor.Parse("Two editors share this document.\nType in either pane.")
	collabOpLog := editors.NewLocalOpLog(collabDoc)
	collabReg := editors.NewSharedAwarenessRegistry()
	alice := editors.NewSharedEditor(
		"alice", collabFlavor, collabDoc, collabOpLog,
		editors.NewSharedAwarenessLog(collabReg, "alice"), "alice",
	)
	alice.Username = "Alice"
	bob := editors.NewSharedEditor(
		"bob", collabFlavor, collabDoc, collabOpLog,
		editors.NewSharedAwarenessLog(collabReg, "bob"), "bob",
	)
	bob.Username = "Bob"
	collabSplit.SetChildren(alice, bob)
	tabs.AddTab("Collab demo", collabSplit)

	// Tab 5: Graph widget — five wrapped widgets connected by edges of every
	// supported style. Toolbar runs auto-layout and resets the view.
	graphTab := core.NewBaseWidget("graphTab")
	graphTab.SetLayout(layout.NewVerticalLayout(8))

	graphToolbar := core.NewBaseWidget("graphToolbar")
	graphToolbar.SetLayout(layout.NewHorizontalLayout(8))
	gw := graphs.NewGraph("graph")
	gw.ShowGrid = true
	autoBtn := inputs.NewButton("graphAuto", "Auto Layout")
	autoBtn.SetVariant(theme.ButtonFilled)
	autoBtn.SubscribeClicked(func() { gw.AutoLayout() })
	resetBtn := inputs.NewButton("graphReset", "Reset View")
	resetBtn.SetVariant(theme.ButtonText)
	resetBtn.SubscribeClicked(func() {
		gw.SetPan(0, 0)
		gw.SetZoom(1)
	})
	graphHint := inputs.NewLabel("graphHint",
		"Hover a node for connection handles · Middle-drag to pan · Wheel to zoom · Drag empty area to rubber-band")
	graphToolbar.AddChild(autoBtn)
	graphToolbar.AddChild(resetBtn)
	graphToolbar.AddChild(graphHint)
	graphTab.AddChild(graphToolbar)

	// Build five demo nodes wrapping plain widgets.
	_ = gw.AddNode(&graphs.GraphNode{
		NodeID: "start", X: 30, Y: 30, W: 110, H: 50,
		Widget: inputs.NewLabel("graphStartLbl", "  Start"),
	})
	_ = gw.AddNode(&graphs.GraphNode{
		NodeID: "decide", X: 200, Y: 30, W: 130, H: 50,
		Widget: inputs.NewLabel("graphDecideLbl", "  Decide?"),
	})
	graphInput := inputs.NewTextInput("graphInput")
	graphInput.SetPlaceholder("input")
	_ = gw.AddNode(&graphs.GraphNode{
		NodeID: "input", X: 30, Y: 150, W: 140, H: 50,
		Widget: graphInput,
	})
	_ = gw.AddNode(&graphs.GraphNode{
		NodeID: "action", X: 230, Y: 150, W: 130, H: 50,
		Widget: func() core.Widget {
			b := inputs.NewButton("graphAction", "Action")
			b.SetVariant(theme.ButtonFilled)
			return b
		}(),
	})
	endContainer := inputs.NewContainer("graphEnd")
	endContainer.SetLayout(layout.NewVerticalLayout(0))
	endContainer.AddChild(inputs.NewLabel("graphEndLbl", "End"))
	_ = gw.AddNode(&graphs.GraphNode{
		NodeID: "end", X: 130, Y: 280, W: 120, H: 60,
		Widget: endContainer,
	})

	_ = gw.AddEdge(&graphs.GraphEdge{FromID: "start", ToID: "decide", Style: graphs.EdgeStraight, TargetMarker: graphs.MarkerArrow})
	_ = gw.AddEdge(&graphs.GraphEdge{FromID: "decide", ToID: "input", Style: graphs.EdgeOrthogonal, TargetMarker: graphs.MarkerArrow})
	_ = gw.AddEdge(&graphs.GraphEdge{FromID: "decide", ToID: "action", Style: graphs.EdgeBezier, TargetMarker: graphs.MarkerArrow})
	_ = gw.AddEdge(&graphs.GraphEdge{FromID: "input", ToID: "end", Style: graphs.EdgeOrthogonal, TargetMarker: graphs.MarkerArrow})
	_ = gw.AddEdge(&graphs.GraphEdge{FromID: "action", ToID: "end", Style: graphs.EdgeBezier, TargetMarker: graphs.MarkerArrow})

	gw.SetStretch(1, 1)
	graphTab.AddChild(gw)
	tabs.AddTab("Graph", graphTab)

	// UML tab: a Diagram with a `school` tenant containing Class, Teacher,
	// Student, plus a top-level User class connected by inheritance and
	// aggregation. Demonstrates tenant containment, validators on fields,
	// the methods Collapsible, and three of the seven UML edge styles.
	umlTab := inputs.NewContainer("umlTab")
	umlTab.SetLayout(layout.NewVerticalLayout(8))

	umlHint := inputs.NewLabel("umlHint",
		"Tenant `school`: queries for Class/Teacher/Student must include school_id. Drag a class out of the rectangle to release it from the tenant.")
	umlTab.AddChild(umlHint)

	d := uml.NewDiagram("umlDiagram")

	_ = d.AddPackage(uml.Package{NodeID: "school", Name: "school"})
	d.Graph().SetNodePosition("school", 30, 30)

	_ = d.AddClass(uml.ClassNode{
		NodeID:     "Class",
		Name:       "Class",
		TenantID:   "school",
		Stereotype: "<<entity>>",
		Fields: []uml.Field{
			{Visibility: uml.VisPublic, Name: "id", Type: "uuid", Validators: "required,uuid"},
			{Visibility: uml.VisPublic, Name: "name", Type: "string", Validators: "required,min=1,max=80"},
			{Visibility: uml.VisPublic, Name: "subject", Type: "string"},
		},
		Methods: []uml.Method{
			{Visibility: uml.VisPublic, Name: "Roster", ReturnType: "[]Student"},
		},
	})
	d.Graph().SetNodePosition("Class", 60, 90)

	_ = d.AddClass(uml.ClassNode{
		NodeID:   "Teacher",
		Name:     "Teacher",
		TenantID: "school",
		Fields: []uml.Field{
			{Visibility: uml.VisPublic, Name: "id", Type: "uuid", Validators: "required,uuid"},
			{Visibility: uml.VisPublic, Name: "name", Type: "string", Validators: "required,min=2"},
			{Visibility: uml.VisPublic, Name: "email", Type: "string", Validators: "required,email"},
		},
		Methods: []uml.Method{
			{Visibility: uml.VisPublic, Name: "Assign", Params: []uml.Field{{Name: "c", Type: "Class"}}, ReturnType: "error"},
		},
	})
	d.Graph().SetNodePosition("Teacher", 320, 90)

	_ = d.AddClass(uml.ClassNode{
		NodeID:   "Student",
		Name:     "Student",
		TenantID: "school",
		Fields: []uml.Field{
			{Visibility: uml.VisPublic, Name: "id", Type: "uuid", Validators: "required,uuid"},
			{Visibility: uml.VisPublic, Name: "name", Type: "string", Validators: "required,min=2"},
			{Visibility: uml.VisPublic, Name: "email", Type: "string", Validators: "required,email"},
			{Visibility: uml.VisPublic, Name: "age", Type: "int", Validators: "gte=0,lte=120"},
		},
		Methods: []uml.Method{
			{Visibility: uml.VisPublic, Name: "Enrol", Params: []uml.Field{{Name: "c", Type: "Class"}}, ReturnType: "error"},
		},
	})
	d.Graph().SetNodePosition("Student", 180, 280)

	_ = d.AddClass(uml.ClassNode{
		NodeID: "User",
		Name:   "User",
		Fields: []uml.Field{
			{Visibility: uml.VisPublic, Name: "id", Type: "uuid", Validators: "required,uuid"},
			{Visibility: uml.VisPublic, Name: "email", Type: "string", Validators: "required,email"},
		},
	})
	d.Graph().SetNodePosition("User", 700, 280)

	// Edges across the seven shapes.
	_ = d.AddInheritance("Teacher", "User")
	_ = d.AddAggregation("Class", "Student", "0..*")
	_ = d.AddAggregation("Class", "Teacher", "1")
	_ = d.AddDependency("Student", "User", "auth")

	d.ShowGrid = true

	// Diagram container with controls (replaces old sidebar approach).
	diagramContainer := inputs.NewContainer("diagramContainer")
	diagramContainer.SetLayout(layout.NewHorizontalLayout(0))
	d.SetStretch(1, 1)
	diagramContainer.AddChild(d)

	// FAB with a menu of diagram view controls (a click drops the menu).
	viewFab := inputs.NewFAB("umlControls", "settings")
	viewFab.Menu = []menus.MenuItem{
		{Label: "Toggle grid", OnClick: func() {
			d.ShowGrid = !d.ShowGrid
			d.Repaint()
		}},
		{Label: "Zoom in", OnClick: func() {
			d.Graph().SetZoom(d.Graph().Zoom * 1.2)
			d.Repaint()
		}},
		{Label: "Zoom out", OnClick: func() {
			d.Graph().SetZoom(d.Graph().Zoom / 1.2)
			d.Repaint()
		}},
		{Label: "Reset view", OnClick: func() {
			d.Graph().SetPan(0, 0)
			d.Graph().SetZoom(1.0)
			d.Repaint()
		}},
	}
	diagramContainer.AddChild(viewFab)
	umlTab.AddChild(diagramContainer)
	tabs.AddTab("UML", umlTab)

	// Tab 8: Go editor demo. Seeds the buffer with a small Go file
	// containing a printf-mismatch and an unreachable statement so the
	// analyzer-driven diagnostics show up immediately. Toolbar exposes
	// the Format command; Tab/Enter/Ctrl+/ behave as a Go developer
	// expects.
	goTab := inputs.NewContainer("goTab")
	goTab.SetLayout(layout.NewVerticalLayout(0))
	goEd := golang.NewGoEditor("goEd")
	goEd.SetStretch(1, 1)
	goEd.Placeholder = "// Type some Go..."
	goSample := "package demo\n\nimport \"fmt\"\n\nfunc greet(name string) string {\n\treturn fmt.Sprintf(\"%d\", name)\n}\n\nfunc main() {\n\treturn\n\tprintln(greet(\"world\"))\n}\n"
	goEd.Doc = golang.GoFlavor{}.Parse(goSample)
	if l, ok := goEd.OpLog.(*editors.LocalOpLog); ok {
		l.SetDoc(goEd.Doc)
	}
	goTab.AddChild(editors.NewEditorToolbar(goEd))
	goTab.AddChild(goEd)
	tabs.AddTab("Go", goTab)

	root.AddChild(tabs)

	// Modal dialog with MUI MaxWidth=SM and scrollable body that overflows
	// the available screen height, exercising the new scroll-behavior path.
	dialog := dialogs.NewDialog("dlg")
	dialog.Title = "Terms of service"
	dialog.MaxWidthVariant = dialogs.DialogMaxWidthSM
	dialogContent := inputs.NewContainer("dlgBody")
	dialogContent.SetLayout(layout.NewVerticalLayout(8))
	dialogContent.AddChild(inputs.NewLabel("dlgMsg", "Press ESC to close. Scroll the body to read on."))
	for i := 1; i <= 30; i++ {
		dialogContent.AddChild(inputs.NewLabel(
			fmt.Sprintf("dlg-p%d", i),
			fmt.Sprintf("Paragraph %d. Lorem ipsum dolor sit amet, consectetur adipiscing elit.", i),
		))
	}
	dialog.SetContent(dialogContent)
	dlgClose := inputs.NewButton("dlgClose", "Close")
	dlgClose.SetVariant(theme.ButtonText)
	dlgClose.SubscribeClicked(func() { dialog.Close() })
	dialog.AddAction(dlgClose)
	openDialog.SubscribeClicked(func() {
		dialog.Show(900, 700)
	})
	root.AddChild(dialog)

	// OpenFileDialog demo: a "full-fledged" file picker wired to a status
	// label. Shows the canonical knobs — Places, Filters, hidden-files
	// toggle, OnCreateDir for the New Folder button. OnDismiss closes the
	// dialog's fsnotify watchers so re-opening doesn't leak goroutines.
	ofd := files.NewOpenFileDialog("ofd")
	ofd.Title = "Open a file"
	ofd.Filters = []files.FileFilter{
		{Label: "Go files (*.go)", Patterns: []string{"*.go"}},
		{Label: "Markdown (*.md)", Patterns: []string{"*.md"}},
		{Label: "All files (*)", Patterns: nil},
	}
	if home, err := os.UserHomeDir(); err == nil {
		ofd.Places = []files.Place{
			{Label: "Home", Path: home},
			{Label: "Desktop", Path: filepath.Join(home, "Desktop")},
			{Label: "Documents", Path: filepath.Join(home, "Documents")},
		}
		ofd.InitialDir = home
	}
	ofd.OnCreateDir = func(parent, name string) error {
		return os.Mkdir(filepath.Join(parent, name), 0o755)
	}
	ofd.OnAccept = func(entries []files.FileEntry) {
		if len(entries) == 0 {
			openFileStatus.Text = "(no file selected)"
			return
		}
		openFileStatus.Text = "Opened: " + entries[0].Path
	}
	ofd.OnCancel = func() {
		openFileStatus.Text = "(cancelled)"
	}
	openFileBtn.SubscribeClicked(func() {
		ofd.Show(900, 700)
	})
	root.AddChild(ofd)

	// Hook a tooltip onto the theme toggle so the M7 ToolTip widget is
	// visible too.
	tooltip := inputs.AttachToolTip(themeToggle.BaseWidget, "Click to swap palettes")
	root.AddChild(tooltip)
	return root
}

func main() {
	sandbox, err := os.MkdirTemp("", "glimmer-showcase-")
	if err != nil {
		log.Fatal(err)
	}
	mw := mainwindow.NewMainWindow(buildRoot(sandbox))
	mw.MeasureAndLayout(900, 700)
	err = mainwindow.NewGame(mw).Run("glimmer showcase", 900, 700)
	_ = os.RemoveAll(sandbox)
	if err != nil {
		log.Fatal(err)
	}
}
