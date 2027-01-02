package datetime

import "github.com/ricochet2200/glimmer/core"

// AlignInsets forwards the frame TextInput's alignment insets: the field draws
// through the frame at the same rect, so its label and helper/error rows are
// the frame's.
func (f *segmentedField) AlignInsets(width int) (top, bottom int) {
	return f.frame.AlignInsets(width)
}

func (*segmentedField) FillsAlignBand() {}

var (
	_ core.AlignBoxer      = (*segmentedField)(nil)
	_ core.AlignBandFiller = (*segmentedField)(nil)
)
