package core

// Access is what the host allows a person to do with a widget: change its
// value, see it read-only, or not get it at all. The host decides it; the
// widget only reads it through EffectiveAccess.
type Access uint8

const (
	// AccessWrite is the zero value: the person may change the widget's value.
	AccessWrite Access = iota
	// AccessRead: the person may see the widget but may not change it.
	AccessRead
	// AccessHidden: the person does not get the widget at all.
	AccessHidden
)

func (a Access) String() string {
	switch a {
	case AccessRead:
		return "read"
	case AccessHidden:
		return "hidden"
	default:
		return "write"
	}
}

// AccessHiddenHook, when non-nil, is called with a widget the moment its own
// access becomes AccessHidden (only on the transition). dispatch installs it
// to drop focus and close popups belonging to the hidden subtree. Nil
// (headless) means no side effects beyond the visibility fold-in.
var AccessHiddenHook func(w Widget)

// SetAccess stores the widget's own access value. When it changes, the
// widget repaints and the frame is invalidated, the way SetVisible does.
// It never touches the flag SetVisible wrote: the widget shows only when
// both allow it. Becoming AccessHidden notifies AccessHiddenHook.
func (b *BaseWidget) SetAccess(a Access) {
	if b.access == a {
		return
	}
	b.access = a
	invalidate(b.id, "access")
	b.Repaint()
	if a == AccessHidden && AccessHiddenHook != nil {
		// parentSelf so hook walks see the outer widget, as children do.
		AccessHiddenHook(b.parentSelf())
	}
}

// Access returns the widget's own access value, ignoring ancestors.
func (b *BaseWidget) Access() Access { return b.access }

// OwnVisible returns the flag SetVisible wrote, ignoring access. A widget
// whose own access is AccessHidden reports IsVisible false while
// OwnVisible still reports what the page set.
func (b *BaseWidget) OwnVisible() bool { return b.visible }

// EffectiveAccess returns the most restrictive access of w and all its
// ancestors: AccessHidden over AccessRead over AccessWrite. A nil widget
// is AccessWrite. It walks only the parent chain, so it is cheap enough
// to call from Draw and input handlers every frame.
func EffectiveAccess(w Widget) Access {
	rest := AccessWrite
	for x := w; x != nil; x = x.Parent() {
		b := x.Base()
		if b == nil {
			continue
		}
		switch b.access {
		case AccessHidden:
			return AccessHidden
		case AccessRead:
			rest = AccessRead
		}
	}
	return rest
}
