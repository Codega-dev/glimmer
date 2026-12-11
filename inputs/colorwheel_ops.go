package inputs

import (
	"image/color"

	"github.com/ricochet2200/glimmer/undo"
)

// opSetWheelColor restores the [ColorWheel]'s RGBA + HSL mirror. One Op per
// drag-bracket on the wheel / lightness / alpha regions.
//
// HSL is captured alongside RGBA because the wheel preserves hue across
// achromatic colors — restoring only RGBA would lose that state and break the
// wheel's invariant.
type opSetWheelColor struct {
	target  *ColorWheel
	rgba    color.RGBA
	h, s, l float64
}

func (o *opSetWheelColor) Apply(_ any) error {
	o.target.setState(o.rgba, o.h, o.s, o.l)
	return nil
}

func (o *opSetWheelColor) Inverse(_ any) undo.Op {
	return &opSetWheelColor{
		target: o.target,
		rgba:   o.target.rgba,
		h:      o.target.h,
		s:      o.target.s,
		l:      o.target.l,
	}
}

func (o *opSetWheelColor) Label() string { return "Set color" }
