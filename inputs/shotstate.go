package inputs

import "github.com/ricochet2200/glimmer/catalog"

// This file implements catalog.ShotStater for the selection/range inputs whose
// interaction chrome the screenshot tool can force for a single static render.
// Each method drives the SAME internal flags the live dispatcher sets and then
// repaints, so the shot shows the widget's real state-layer / focus-ring /
// disabled styling — never a bespoke preview. A state a widget does not model
// returns false so the tool skips that shot (see catalog.ShotStater). Button and
// TextInput implement the interface in their own files.

// SetShotState forces the slider's interaction state. Slider models all four:
// hover and drag raise the handle's state layer, focus shows the value label /
// focus treatment, and disabled dims the track and handle.
func (s *Slider) SetShotState(st catalog.ShotState) bool {
	s.hovered, s.focused, s.dragging, s.Enabled = false, false, false, true
	ok := true
	switch st {
	case catalog.ShotNormal:
	case catalog.ShotHover:
		s.hovered = true
	case catalog.ShotFocus:
		s.focused = true
	case catalog.ShotPressed:
		s.dragging = true
	case catalog.ShotDisabled:
		s.Enabled = false
	default:
		ok = false
	}
	s.Repaint()
	return ok
}

// SetShotState forces the option list's interaction state, and so covers the
// Checkbox and RadioButton facades that embed it. It models hover (the row
// state layer, driven onto the first option) and disabled (dimmed indicators +
// labels); it has no keyboard-focus or pressed chrome distinct from hover.
func (s *SelectableList) SetShotState(st catalog.ShotState) bool {
	s.hot, s.Enabled = -1, true
	ok := true
	switch st {
	case catalog.ShotNormal:
	case catalog.ShotHover:
		s.hot = 0
	case catalog.ShotDisabled:
		s.Enabled = false
	default:
		ok = false // no keyboard-focus or pressed chrome distinct from hover
	}
	s.Repaint()
	return ok
}

// SetShotState forces the badge layer's hover state onto its first mark, which
// is the only interaction chrome it has: the outline tying a badge to the
// widget it refers to. It drives the same `hovered` field the mark's hit-pad
// OnHover sets, so the shot shows the real affordance. Normal clears it; the
// layer models no focus, pressed, or disabled chrome of its own (the widgets
// beneath it keep their own states).
func (l *BadgeLayer) SetShotState(st catalog.ShotState) bool {
	l.hovered = nil
	ok := true
	switch st {
	case catalog.ShotNormal:
	case catalog.ShotHover:
		if len(l.marks) > 0 {
			l.hovered = l.marks[0]
		}
	default:
		ok = false
	}
	l.Repaint()
	return ok
}
