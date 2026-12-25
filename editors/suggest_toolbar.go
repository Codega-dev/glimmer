package editors

// SuggestingNote says what suggesting does and what it cannot do, for a host to
// show while it is on.
const SuggestingNote = "Suggesting: changes to words and their formatting wait until somebody accepts them. " +
	"Headings, lists, quotes, tables, code, images and line breaks cannot be suggested and change at once."

// SuggestModeCommand is the toolbar's switch between editing the text and
// suggesting changes to it: a menu button that says which is on. A host whose
// documents can hold suggestions puts it in EditorToolbar.PrefixCommands.
func SuggestModeCommand() Command {
	name := func(on bool) string {
		if on {
			return "Suggesting"
		}
		return "Editing"
	}
	set := func(on bool) Command {
		return Command{Label: name(on), Apply: func(e *Editor) { e.SetSuggesting(on) }}
	}
	return Command{
		Label:        "Edit mode",
		Menu:         []Command{set(false), set(true)},
		DynamicLabel: func(e *Editor) string { return name(e.Suggesting) },
	}
}
