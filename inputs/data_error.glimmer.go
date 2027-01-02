package inputs

// Build lays out the failed-fetch widget's static child tree: the error
// line, the "Try again" button and the compact error icon. It declares
// structure only — the text and the error tone come from the constants
// and are applied by wire() (data_state.go), and the click re-publish and
// the hover text are attached there too. The line and the retry button
// show together in widgets with room for a line; the icon shows alone in
// widgets without room. The icon starts hidden: owners that use it show
// it by laying it out.
func (dataError *DataError) Build() {
	line := NewLabel(dataError.ID()+"-line", "Could not load data.")
	dataError.AddChild(line)
	retry := NewButton(dataError.ID()+"-retry", "Try again")
	dataError.AddChild(retry)
	icon := NewButton(dataError.ID()+"-icon", "")
	dataError.AddChild(icon)
}
