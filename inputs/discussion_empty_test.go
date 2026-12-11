package inputs

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// discussionEmptyState returns the Discussion's owned EmptyState (nil before
// it was first needed) and whether Children lists it now.
func discussionEmptyState(d *Discussion) (*EmptyState, bool) {
	e, _ := core.FindByID(d, d.ID()+"-empty").(*EmptyState)
	if e == nil {
		return nil, false
	}
	for _, ch := range d.Children() {
		if ch == core.Widget(e) {
			return e, true
		}
	}
	return e, false
}

func setDiscussionEmpty(d *Discussion, title, hint, action string) {
	d.EmptyTitle, d.EmptyHint, d.EmptyAction = title, hint, action
	d.refresh()
}

func TestDiscussionEmptyStateHiddenByDefaultKeepsLabel(t *testing.T) {
	d, _ := newTestDiscussion(t)
	if d.EmptyTitle != "" {
		t.Fatalf("EmptyTitle = %q, want empty (off by default)", d.EmptyTitle)
	}
	if !d.empty.IsVisible() || d.empty.Text != "No comments yet" {
		t.Fatalf("default empty look changed: visible=%v text=%q, want visible %q",
			d.empty.IsVisible(), d.empty.Text, "No comments yet")
	}
	if e, listed := discussionEmptyState(d); e != nil || listed {
		t.Errorf("default Discussion owns/lists an empty state (built=%v listed=%v), want none", e != nil, listed)
	}
	for _, ch := range d.AllChildren() {
		if ch.ID() == d.ID()+"-empty" {
			t.Errorf("AllChildren lists an empty state with nothing configured")
		}
	}
}

func TestDiscussionEmptyStateShowsWhenEmpty(t *testing.T) {
	for _, ov := range []Overflow{OverflowAuto, OverflowVisible} {
		d, _ := newTestDiscussion(t)
		d.OverflowY = ov
		setDiscussionEmpty(d, "No comments yet", "Start the thread below", "Add note")
		if d.empty.IsVisible() {
			t.Errorf("overflow %v: the label stays visible with a configured empty state", ov)
		}
		e, listed := discussionEmptyState(d)
		if e == nil || !listed {
			t.Fatalf("overflow %v: empty state built=%v listed=%v, want built and listed", ov, e != nil, listed)
		}
		if e.Title != "No comments yet" || e.Hint != "Start the thread below" {
			t.Errorf("overflow %v: state carries title %q hint %q", ov, e.Title, e.Hint)
		}
		btn, ok := core.FindByID(e, d.ID()+"-empty-action").(*Button)
		if !ok || !btn.IsVisible() {
			t.Fatalf("overflow %v: action button missing or hidden", ov)
		}
		if btn.Text != "Add note" {
			t.Errorf("overflow %v: action text = %q, want the EmptyAction %q", ov, btn.Text, "Add note")
		}
		layoutDiscussion(d, 500, 700)
		eb, db := e.Bounds(), d.Bounds()
		if eb.IsEmpty() {
			t.Errorf("overflow %v: empty state has empty bounds after layout", ov)
		}
		if eb.X < db.X || eb.Right() > db.Right() || eb.Y < db.Y || eb.Bottom() > db.Bottom() {
			t.Errorf("overflow %v: empty state %+v not inside the widget %+v", ov, eb, db)
		}
		if eb.W <= 0 || eb.H <= 0 {
			t.Errorf("overflow %v: empty state %+v has no size", ov, eb)
		}
	}
}

func TestDiscussionEmptyStateNotWhileLoadingOrWithContentOrError(t *testing.T) {
	installChatTheme(t)
	installPopupLayer(t)

	// Loading: a source still answering its first page is not empty yet.
	d := NewDiscussion("disc")
	d.EmptyTitle, d.EmptyHint, d.EmptyAction = "Nothing here", "hint", "Act"
	d.SetSource(&pendingDiscussionSource{})
	if _, listed := discussionEmptyState(d); listed {
		t.Errorf("empty state shown while the first page is still loading")
	}

	// Content: rows hide both the label and the state.
	withRows, _ := newTestDiscussion(t, cm("a", "", "x"))
	setDiscussionEmpty(withRows, "Nothing here", "hint", "Act")
	if _, listed := discussionEmptyState(withRows); listed {
		t.Errorf("empty state shown with a comment listed")
	}
	if withRows.empty.IsVisible() {
		t.Errorf("label shown with a comment listed")
	}

	// Error: a failed source shows the notice, not the state.
	failed, _ := newTestDiscussion(t)
	setDiscussionEmpty(failed, "Nothing here", "hint", "Act")
	failed.errMsg = "relay unreachable"
	failed.refresh()
	if _, listed := discussionEmptyState(failed); listed {
		t.Errorf("empty state shown with a source error")
	}
	if !failed.notice.IsVisible() {
		t.Errorf("error notice hidden with a source error")
	}
}

func TestDiscussionEmptyStateShowsFromFieldAssignmentAlone(t *testing.T) {
	// The shot factory assigns the exported fields after SetSource and never
	// calls refresh: the next measure/layout pass must swap the slot.
	d, _ := newTestDiscussion(t)
	d.EmptyTitle, d.EmptyHint, d.EmptyAction = "No comments yet", "Start the thread below", "Add note"
	layoutDiscussion(d, 500, 700)
	if d.empty.IsVisible() {
		t.Errorf("label stays visible after assigning EmptyTitle on a live Discussion")
	}
	e, listed := discussionEmptyState(d)
	if e == nil || !listed {
		t.Fatalf("empty state built=%v listed=%v after field assignment, want built and listed", e != nil, listed)
	}
	eb, db := e.Bounds(), d.Bounds()
	if eb.IsEmpty() || eb.X < db.X || eb.Right() > db.Right() || eb.Y < db.Y || eb.Bottom() > db.Bottom() {
		t.Errorf("empty state %+v not inside the widget %+v after field assignment", eb, db)
	}
}

func TestDiscussionEmptyStateHidesWhenContentArrives(t *testing.T) {
	d, src := newTestDiscussion(t)
	setDiscussionEmpty(d, "Nothing here", "hint", "Act")
	layoutDiscussion(d, 500, 700)
	if _, listed := discussionEmptyState(d); !listed {
		t.Fatalf("empty state not shown while empty")
	}
	src.Append(cm("a", "", "x"))
	if _, listed := discussionEmptyState(d); listed {
		t.Errorf("empty state still listed after content arrived")
	}
	if d.empty.IsVisible() {
		t.Errorf("label shown after content arrived")
	}
	// The Discussion still owns it: AllChildren keeps the built state.
	owned := false
	for _, w := range d.AllChildren() {
		if w.ID() == d.ID()+"-empty" {
			owned = true
		}
	}
	if !owned {
		t.Errorf("AllChildren no longer lists the owned empty state")
	}
}

func TestDiscussionEmptyActionPublishesOnce(t *testing.T) {
	d, _ := newTestDiscussion(t)
	setDiscussionEmpty(d, "Nothing here", "hint", "Add note")
	layoutDiscussion(d, 500, 700)
	n := 0
	unsub := d.SubscribeEmptyAction(func() { n++ })
	defer unsub()
	btn, ok := core.FindByID(d, d.ID()+"-empty-action").(*Button)
	if !ok || !btn.IsVisible() {
		t.Fatalf("empty state has no visible action button")
	}
	click(btn)
	if n != 1 {
		t.Fatalf("EmptyAction fired %d times on one click, want 1", n)
	}
}

func TestDiscussionEmptyStateCatalog(t *testing.T) {
	w, ok := catalog.Get("Discussion")
	if !ok {
		t.Fatalf("catalog has no Discussion entry")
	}
	var names []string
	for _, f := range w.Fields {
		names = append(names, f.Name)
	}
	wantTail := []string{"EmptyIcon", "EmptyTitle", "EmptyHint", "EmptyAction"}
	if len(names) < len(wantTail) {
		t.Fatalf("Discussion fields = %v, want the trailing %v", names, wantTail)
	}
	for i, want := range wantTail {
		if got := names[len(names)-len(wantTail)+i]; got != want {
			t.Errorf("Discussion field %d from the end = %q, want %q (fields %v)",
				len(wantTail)-i, got, want, names)
		}
	}
	found := false
	for _, s := range w.Signals {
		found = found || s.Name == "EmptyAction"
	}
	if !found {
		t.Errorf("Discussion signals lack EmptyAction")
	}
	// The accessors round-trip on a live widget.
	d, _ := newTestDiscussion(t)
	byName := map[string]catalog.FieldSpec{}
	for _, f := range w.Fields {
		byName[f.Name] = f
	}
	byName["EmptyTitle"].Set(d, "Nothing here")
	if got := byName["EmptyTitle"].Get(d); got != "Nothing here" {
		t.Errorf("EmptyTitle round-trips as %v", got)
	}
	if _, listed := discussionEmptyState(d); !listed {
		t.Errorf("EmptyTitle set through the catalog field shows no empty state")
	}
	byName["EmptyAction"].Set(d, "Add note")
	if got := byName["EmptyAction"].Get(d); got != "Add note" {
		t.Errorf("EmptyAction round-trips as %v", got)
	}
	if def := byName["EmptyIcon"].Default; def != treeEmptyIconDefault {
		t.Errorf("EmptyIcon default = %v, want the Tree default %v", def, treeEmptyIconDefault)
	}
}

// discussionInkInside reports whether any pixel of img inside r differs from
// bg by more than 8 on some channel.
func discussionInkInside(img *image.RGBA, r render.Rect, bg color.RGBA) bool {
	dist := func(a, b uint8) int {
		if a > b {
			return int(a - b)
		}
		return int(b - a)
	}
	for y := r.Y; y < r.Bottom(); y++ {
		for x := r.X; x < r.Right(); x++ {
			c := img.RGBAAt(x, y)
			if dist(c.R, bg.R) > 8 || dist(c.G, bg.G) > 8 || dist(c.B, bg.B) > 8 {
				return true
			}
		}
	}
	return false
}

// TestDiscussionEmptyStateDrawPaints guards the Draw path: the owned
// EmptyState is laid out and listed by Children, but the promoted
// BaseWidget.Draw paints BaseWidget.Children, so without Discussion.Draw the
// slot would draw blank.
func TestDiscussionEmptyStateDrawPaints(t *testing.T) {
	for _, ov := range []Overflow{OverflowAuto, OverflowVisible} {
		d, _ := newTestDiscussion(t)
		d.OverflowY = ov
		setDiscussionEmpty(d, "No comments yet", "Start the thread below", "Add note")
		layoutDiscussion(d, 500, 700)
		e, listed := discussionEmptyState(d)
		if e == nil || !listed {
			t.Fatalf("overflow %v: empty state built=%v listed=%v, want built and listed", ov, e != nil, listed)
		}
		bg := theme.Active().Tokens.Surface
		surf := canvas.NewCPUSurface(500, 700)
		surf.FillRect(image.Rect(0, 0, 500, 700), bg)
		d.Draw(surf)
		if !discussionInkInside(surf.Image(), e.Bounds(), bg) {
			t.Errorf("overflow %v: empty state bounds %+v show no ink over the background: Draw left the state unpainted", ov, e.Bounds())
		}
	}
}

// TestDiscussionDrawSkipsHiddenEmptyState checks Draw paints the state only
// while Children lists it, and never builds it.
func TestDiscussionDrawSkipsHiddenEmptyState(t *testing.T) {
	d, _ := newTestDiscussion(t)
	setDiscussionEmpty(d, "No comments yet", "Start the thread below", "Add note")
	layoutDiscussion(d, 500, 700)
	e, listed := discussionEmptyState(d)
	if e == nil || !listed {
		t.Fatalf("empty state built=%v listed=%v, want built and listed", e != nil, listed)
	}
	d.EmptyTitle = ""
	d.refresh()
	layoutDiscussion(d, 500, 700)
	bg := theme.Active().Tokens.Surface
	surf := canvas.NewCPUSurface(500, 700)
	surf.FillRect(image.Rect(0, 0, 500, 700), bg)
	d.Draw(surf)
	if e2, listed := discussionEmptyState(d); e2 == nil || listed {
		t.Errorf("hidden state: built=%v listed=%v, want built and not listed", e2 != nil, listed)
	}

	plain, _ := newTestDiscussion(t)
	layoutDiscussion(plain, 500, 700)
	surf = canvas.NewCPUSurface(500, 700)
	surf.FillRect(image.Rect(0, 0, 500, 700), bg)
	plain.Draw(surf)
	if e3, listed := discussionEmptyState(plain); e3 != nil || listed {
		t.Errorf("Draw built or listed an empty state with none configured (built=%v listed=%v)", e3 != nil, listed)
	}
}
