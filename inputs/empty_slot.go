package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// emptySlot owns one EmptyState for a data widget that shows an empty body:
// the state itself (built on first use and parented to the owner), and the
// action publisher its button re-publishes through. One slot per owner; the
// owner keeps it in a field and configures it from its own Empty* fields on
// every access, so the shared part never stores content of its own.
//
// The owner still owns its exported surface: its EmptyIcon/EmptyTitle/
// EmptyHint/EmptyAction fields, the "<id>-empty" child id, the EmptyAction
// signal and the shown predicate all stay on the owner. The slot only builds,
// configures, measures and centres the widget.
type emptySlot struct {
	state *EmptyState
	pub   core.Publisher[struct{}]
}

// widget returns the owned EmptyState, built on first use (id
// owner.ID()+"-empty", parented to owner) and configured from icon, title,
// hint and action. The action button carries theme.IconAdd, as the Tree's
// empty state always has. Repeated calls reconfigure the same widget in
// place, so the dispatcher keeps its focus and theme hooks.
func (s *emptySlot) widget(owner core.Widget, icon, title, hint, action string) *EmptyState {
	if s.state == nil {
		e := NewEmptyState(owner.ID() + "-empty")
		e.SetParent(owner)
		e.SubscribeActionClicked(func() { s.pub.Publish(struct{}{}) })
		s.state = e
	}
	e := s.state
	if e.Icon != icon {
		e.SetIcon(icon)
	}
	if e.Title != title {
		e.SetTitle(title)
	}
	if e.Hint != hint {
		e.SetHint(hint)
	}
	if e.ActionText != action || e.ActionIcon != theme.IconAdd {
		e.SetAction(action, theme.IconAdd)
	}
	return e
}

// subscribe registers fn to run each time the slot's action button is
// clicked. Returns a handle that unsubscribes fn when called.
func (s *emptySlot) subscribe(fn func()) func() {
	return s.pub.Subscribe(func(struct{}) { fn() })
}

// size is the owned EmptyState's measure against maxW (0 = unbounded). The
// caller configures the slot through widget first, so the state exists.
func (s *emptySlot) size(maxW int) render.Size {
	return s.state.Measure(render.Constraints{MaxW: maxW})
}

// rect places the owned EmptyState centred in body: at its measure against
// the body width (capped to it), with any free height split equally above
// and below. The caller configures the slot through widget first, so the
// state exists.
func (s *emptySlot) rect(body render.Rect) render.Rect {
	sz := s.size(body.W)
	w := min(sz.W, body.W)
	return render.Rect{
		X: body.X + (body.W-w)/2,
		Y: body.Y + max(0, body.H-sz.H)/2,
		W: w,
		H: sz.H,
	}
}

// emptySlotCatalog returns the four catalog FieldSpecs every empty-state
// owner shares (EmptyIcon, EmptyTitle, EmptyHint, EmptyAction, in that order)
// with the owner's getters and setters, plus the EmptyAction signal entry.
// Names, labels, defaults and order match the Tree's long-standing surface,
// so a host moving between owners meets the same fields.
func emptySlotCatalog(
	defaultIcon string,
	getIcon func(core.Widget) any, setIcon func(core.Widget, any),
	getTitle func(core.Widget) any, setTitle func(core.Widget, any),
	getHint func(core.Widget) any, setHint func(core.Widget, any),
	getAction func(core.Widget) any, setAction func(core.Widget, any),
) ([]catalog.FieldSpec, catalog.SignalEntry) {
	fields := []catalog.FieldSpec{
		{
			Name: "EmptyIcon", Label: "Empty icon",
			Type: catalog.FieldIcon, Default: defaultIcon,
			Doc: "Icon of the empty state shown in place of an empty body (empty hides the icon).",
			Get: getIcon,
			Set: setIcon,
		},
		{
			Name: "EmptyTitle", Label: "Empty title",
			Type: catalog.FieldString, Default: "",
			Doc: "Title of the empty state (\"No issues yet\"). Set, it fills the body while the table lists no rows, has finished loading, no rule filters it and no draft is open; empty shows none.",
			Get: getTitle,
			Set: setTitle,
		},
		{
			Name: "EmptyHint", Label: "Empty hint",
			Type: catalog.FieldString, Default: "",
			Doc: "Muted sentence under the empty state's title (empty hides it).",
			Get: getHint,
			Set: setHint,
		},
		{
			Name: "EmptyAction", Label: "Empty action",
			Type: catalog.FieldString, Default: "",
			Doc: "Label of the empty state's Filled action button, with an add icon (empty hides it). A click publishes the EmptyAction signal.",
			Get: getAction,
			Set: setAction,
		},
	}
	return fields, catalog.SignalEntry{Name: "EmptyAction"}
}
