package inputs

import "github.com/ricochet2200/glimmer/core"

// AlignBandFiller markers: leaf controls fill a row's shared alignment band
// under AlignStretch instead of the whole row height. Containers and
// Separators deliberately do not implement this, so they keep filling the row.
// Button and Chip inherit Label's marker through embedding.

func (*Label) FillsAlignBand() {}

func (*Avatar) FillsAlignBand() {}

func (*Checkbox) FillsAlignBand() {}

// AlignInsets reporters: the room above and below each field's visible box, a
// pure function of its content and the width it is granted.

// AlignInsets reports the floating-label row above the field box and the
// helper/error/counter row below it at width.
func (t *TextInput) AlignInsets(width int) (top, bottom int) {
	return t.naturalLabelRow(), t.helperRowFor(width)
}

func (*TextInput) FillsAlignBand() {}

// AlignInsets forwards the trigger field's insets; the trigger fills the
// ComboBox's rect.
func (c *ComboBox) AlignInsets(width int) (top, bottom int) {
	return c.input.AlignInsets(width)
}

func (*ComboBox) FillsAlignBand() {}

// AlignInsets forwards the hex field's insets; the input fills the ColorField.
func (f *ColorField) AlignInsets(width int) (top, bottom int) {
	return f.input.AlignInsets(width)
}

func (*ColorField) FillsAlignBand() {}

// AlignInsets forwards the field frame's insets at the width the frame gets.
func (c *ChipInput) AlignInsets(width int) (top, bottom int) {
	return c.field.AlignInsets(width)
}

func (*ChipInput) FillsAlignBand() {}

// AlignInsets forwards the frame field's insets at the width the inner field
// is granted; the Spinner style's flanking step buttons narrow that width.
func (n *NumberInput) AlignInsets(width int) (top, bottom int) {
	w := width
	if n.SpinnerStyle == NumberInputSpinner {
		if width > 0 {
			w = max(0, width-2*n.spinnerSide())
		} else {
			w = 0
		}
	}
	return n.input.AlignInsets(w)
}

func (*NumberInput) FillsAlignBand() {}

func (*SpaceField) FillsAlignBand() {}

var (
	_ core.AlignBoxer      = (*TextInput)(nil)
	_ core.AlignBoxer      = (*ComboBox)(nil)
	_ core.AlignBoxer      = (*ColorField)(nil)
	_ core.AlignBoxer      = (*ChipInput)(nil)
	_ core.AlignBoxer      = (*NumberInput)(nil)
	_ core.AlignBoxer      = (*SpaceField)(nil)
	_ core.AlignBandFiller = (*Button)(nil)
	_ core.AlignBandFiller = (*Chip)(nil)
	_ core.AlignBandFiller = (*Label)(nil)
	_ core.AlignBandFiller = (*Avatar)(nil)
	_ core.AlignBandFiller = (*Checkbox)(nil)
)
