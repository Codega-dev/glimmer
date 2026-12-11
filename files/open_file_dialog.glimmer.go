package files

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// Build lays out this widget's initial child tree. Garnish reads and
// rewrites this method in place — anything else in the file (the struct
// definition, helpers, comments, imports you've added) is preserved.
func (openFileDialog *OpenFileDialog) Build() {
	openFileDialog.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(0)))
	_root := inputs.NewContainer(openFileDialog.ID() + ".root")
	catalog.ApplyVariant(_root, "Container", "Plain")
	_root.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	_root.SetStretch(1, 1)
	_title := inputs.NewLabel(openFileDialog.ID()+".title", "Open")
	_root.AddChild(_title)
	_path := inputs.NewTextInput(openFileDialog.ID() + ".path")
	_path.SetLabel("Path")
	_root.AddChild(_path)
	_toolRow := core.NewBaseWidget(openFileDialog.ID() + ".toolRow")
	_toolRow.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	_back := inputs.NewButton(openFileDialog.ID()+".back", "")
	catalog.ApplyVariant(_back, "Button", "Icon")
	_toolRow.AddChild(_back)
	_fwd := inputs.NewButton(openFileDialog.ID()+".fwd", "")
	catalog.ApplyVariant(_fwd, "Button", "Icon")
	_toolRow.AddChild(_fwd)
	_up := inputs.NewButton(openFileDialog.ID()+".up", "")
	catalog.ApplyVariant(_up, "Button", "Icon")
	_toolRow.AddChild(_up)
	_search := inputs.NewTextInput(openFileDialog.ID() + ".search")
	_search.SetLabel("Search")
	_search.SetPlaceholder("Search")
	_toolRow.AddChild(_search)
	_newdir := inputs.NewButton(openFileDialog.ID()+".newdir", "")
	catalog.ApplyVariant(_newdir, "Button", "Icon")
	_toolRow.AddChild(_newdir)
	_root.AddChild(_toolRow)
	_body := inputs.NewSplitter(openFileDialog.ID()+".body", inputs.SplitterVertical)
	_body.Ratio = 0.3
	_body.SetStretch(1, 1)
	_leftPane := inputs.NewContainer(openFileDialog.ID() + ".leftPane")
	catalog.ApplyVariant(_leftPane, "Container", "Plain")
	_leftPane.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	_leftPane.SetStretch(0, 1)
	_places := inputs.NewTree(openFileDialog.ID() + ".places")
	catalog.ApplyVariant(_places, "Tree", "List")
	_places.RowPadV = 2
	_places.CellTruncate = inputs.TruncateEllipsis
	_places.MinimalChrome = true
	_leftPane.AddChild(_places)
	_dirs := NewFileExplorer(openFileDialog.ID() + ".dirs")
	_dirs.SetStretch(0, 1)
	_leftPane.AddChild(_dirs)
	_body.AddChild(_leftPane)
	_rightPane := inputs.NewContainer(openFileDialog.ID() + ".rightPane")
	catalog.ApplyVariant(_rightPane, "Container", "Plain")
	_rightPane.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	_files := inputs.NewTree(openFileDialog.ID() + ".files")
	catalog.ApplyVariant(_files, "Tree", "Table")
	_files.RowPadV = 1
	_files.CellTruncate = inputs.TruncateEllipsis
	_files.OverflowY = inputs.OverflowAuto
	_files.MinimalChrome = true
	_files.SetStretch(1, 1)
	_rightPane.AddChild(_files)
	_body.AddChild(_rightPane)
	_root.AddChild(_body)
	_filterRow := core.NewBaseWidget(openFileDialog.ID() + ".filterRow")
	_filterRow.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	_hidden := inputs.NewCheckbox(openFileDialog.ID()+".hidden", []string{"Show hidden"})
	_filterRow.AddChild(_hidden)
	_filter := inputs.NewComboBox(openFileDialog.ID()+".filter", []string{})
	_filter.SortOptions = false
	_filterRow.AddChild(_filter)
	_root.AddChild(_filterRow)
	_nameRow := core.NewBaseWidget(openFileDialog.ID() + ".nameRow")
	_nameRow.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	_nameLbl := inputs.NewLabel(openFileDialog.ID()+".nameLbl", "File name:")
	_nameRow.AddChild(_nameLbl)
	_name := inputs.NewTextInput(openFileDialog.ID() + ".name")
	_name.SetPlaceholder("File name")
	_nameRow.AddChild(_name)
	_root.AddChild(_nameRow)
	_btnRow := core.NewBaseWidget(openFileDialog.ID() + ".btnRow")
	_btnRow.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	_cancel := inputs.NewButton(openFileDialog.ID()+".cancel", "Cancel")
	catalog.ApplyVariant(_cancel, "Button", "Outlined")
	_btnRow.AddChild(_cancel)
	_btnSpacer := inputs.NewSpacer(openFileDialog.ID() + ".btnSpacer")
	_btnRow.AddChild(_btnSpacer)
	_open := inputs.NewButton(openFileDialog.ID()+".open", "Open")
	catalog.ApplyVariant(_open, "Button", "Filled")
	_open.SetEnabled(false)
	_btnRow.AddChild(_open)
	_root.AddChild(_btnRow)
	openFileDialog.AddChild(_root)

	openFileDialog.bindData()
}
