package core

import "github.com/ricochet2200/glimmer/render"

// Layout defines measurement and arrangement passes for container widgets.
// Padding() returns the layout's own inner padding (independent of the
// container widget's Style.Padding). The layouts themselves deduct it: Measure
// and Arrange start from the area or constraint they are handed and take
// Padding() off before placing anything, so a layout that carries InnerPadding
// (GridLayout, StackLayout, VerticalLayout, …) does so itself. BaseWidget
// deducts only the container's Style.Padding.
//
// Spacing and hidden cells are one rule across the three passes, in every
// layout: the spacing a layout adds is reserved for every slot it has, whether
// or not a child occupies it (GridLayout counts Cols-1 column gutters and
// rows-1 row gaps in Measure, MinSize and Arrange alike), and a child that is
// not visible (SetVisible(false)) contributes no size to Measure or MinSize but
// keeps the slot it held, so the size Measure reports is the size Arrange can
// place every visible child at.
//
// MinSize aggregates the children's own Hints.Min into the floor the layout
// needs to place them without crushing any of them — the same floors
// Arrange's shrink pass clamps its stretch children against. A container
// publishes it as its own Hints.Min so the floor keeps propagating up through
// nested containers; see inputs.Container.Measure. It is the floor a stretch
// container may be squeezed to: Arrange only ever shrinks stretch children
// (down to their Hints.Min), and every non-stretch child keeps its natural
// size on the main axis, so a container whose own children are not stretchy
// overflows inside it below their natural total. Call it only after the
// children have been measured: a child that derives its min in Measure
// (ComboBox, TextInput, Container) has not published it yet before that.
//
// **invariant:** Measure must be pure — it must not modify the children
// list or call Arrange. Arrange must start every non-nil child within the
// area supplied and keep it inside on the cross axis; on the main axis a
// child may run past the area's end only when the non-stretch children's
// natural sizes plus the stretch children's Hints.Min (and the spacing)
// exceed the area. That remainder is the host's to clip (a non-scrolling
// Container) or scroll (Overflow Auto); AssertBoundsContainment is not
// applied to a tree that overflows.
// **invariant:** MinSize is pure and never exceeds Measure's result under
// unbounded constraints — a floor, not a preferred size.
type Layout interface {
	Measure(children []Widget, c render.Constraints) render.Size
	MinSize(children []Widget) render.Size
	Arrange(children []Widget, area render.Rect)
	Padding() render.Box
}

// Align controls how children are positioned along an axis when leftover
// space exists or the child's natural size is smaller than the available
// cross-axis extent.
type Align int

const (
	AlignStart Align = iota
	AlignCenter
	AlignEnd
	AlignStretch
)

// CrossAlignSetter is implemented by layouts that carry a CrossAlign field.
// BaseWidget.SetLayoutCrossAlign uses this interface to avoid importing the
// layout package (which would create a cycle since layout imports core).
//
// **invariant:** SetCrossAlign changes only the CrossAlign property of the
// layout; all other fields (Spacing, InnerPadding, etc.) are left unchanged.
type CrossAlignSetter interface {
	SetCrossAlign(Align)
}

// BaseLayout supplies a default Padding implementation and a place to hang
// fields shared by built-in layouts. New layouts should embed it.
type BaseLayout struct {
	InnerPadding render.Box
}

func (b *BaseLayout) Padding() render.Box { return b.InnerPadding }

// DeductPadding subtracts a Box from a Constraints' Max bounds. A zero Max
// stays zero ("unbounded"); the result clamps to zero rather than going
// negative.
func DeductPadding(c render.Constraints, p render.Box) render.Constraints {
	out := c
	if c.MaxW > 0 {
		out.MaxW = max(0, c.MaxW-p.Left-p.Right)
	}
	if c.MaxH > 0 {
		out.MaxH = max(0, c.MaxH-p.Top-p.Bottom)
	}
	if c.MinW > 0 {
		out.MinW = max(0, c.MinW-p.Left-p.Right)
	}
	if c.MinH > 0 {
		out.MinH = max(0, c.MinH-p.Top-p.Bottom)
	}
	return out
}

// AlignBoxer is implemented by a widget that reports the room above and below
// its visible alignment box at the given width: a labelled field's label row
// on top and its helper or error row underneath. The box itself is what
// remains between the two insets.
//
// **invariant:** AlignInsets is a pure function of the widget's content and
// the given width; it never depends on the widget's current bounds.
type AlignBoxer interface {
	AlignInsets(width int) (top, bottom int)
}

// AlignBandFiller is implemented by a leaf control that fills a row's shared
// alignment band under AlignStretch rather than the whole row height — a
// Button, Chip, Avatar, Label or Checkbox. A container or separator does not
// implement it and keeps filling the whole row.
//
// **invariant:** a widget either implements it or not for its whole lifetime;
// the answer does not depend on state or bounds.
type AlignBandFiller interface {
	FillsAlignBand()
}

// AlignInsetter is implemented by a layout that can report the room its row
// keeps above and below its shared band at the width the row is granted. The
// width includes the layout's own Padding.
//
// **invariant:** AlignInsets is a pure function of the children's content and
// the given width; it never depends on the layout's current bounds.
type AlignInsetter interface {
	AlignInsets(children []Widget, width int) (top, bottom int)
}

// AlignMeasurer is implemented by a layout that can report, in the same pass
// as Measure, the room its row keeps above and below its shared band. The
// reported insets include the layout's own Padding.
//
// **invariant:** MeasureAligned reports the same size Measure would for the
// same children and constraints, and the same insets AlignInsets would.
type AlignMeasurer interface {
	MeasureAligned(children []Widget, c render.Constraints) (size render.Size, top, bottom int)
}

// ApplyAlignCross returns the offset and span to use along a cross axis given
// the child's natural cross size, the available cross space, the child's own
// cross-axis maximum (maxCross; 0 == unbounded), and an alignment mode.
//
// AlignStretch fills the available span but never beyond maxCross: a child
// pinned to a fixed cross size (e.g. a 200px-wide container in an AlignStretch
// column) keeps that size and sits at the cross-start edge rather than being
// inflated to fill the parent. AlignStart/Center/End position the child's
// natural size within the available span; when the natural size already meets
// or exceeds the span the child fills it.
func ApplyAlignCross(natural, avail, maxCross int, a Align) (offset, span int) {
	if a == AlignStretch {
		span = avail
		if maxCross > 0 && span > maxCross {
			span = maxCross
		}
		return 0, span
	}
	if natural >= avail {
		return 0, avail
	}
	switch a {
	case AlignCenter:
		return (avail - natural) / 2, natural
	case AlignEnd:
		return avail - natural, natural
	default: // AlignStart
		return 0, natural
	}
}
