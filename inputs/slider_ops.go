package inputs

import "github.com/ricochet2200/glimmer/undo"

// opSetSliderValue restores both Value and Value2 (range slider) to
// captured snapshots. One Op per drag-bracket (mouse-down → mouse-up)
// or per arrow-key press. No coalescing inside a drag — intermediate
// movements during a drag are not pushed; only the start-of-drag
// state is remembered, and on mouse-up we push a single inverse for
// the whole drag.
type opSetSliderValue struct {
	target *Slider
	value  float64
	value2 float64
}

func (o *opSetSliderValue) Apply(_ any) error {
	o.target.value = o.value
	o.target.value2 = o.value2
	o.target.clampAll()
	o.target.Repaint()
	o.target.changed.Publish(o.target.value)
	return nil
}

func (o *opSetSliderValue) Inverse(_ any) undo.Op {
	return &opSetSliderValue{
		target: o.target,
		value:  o.target.value,
		value2: o.target.value2,
	}
}

func (o *opSetSliderValue) Label() string { return "Set slider" }
