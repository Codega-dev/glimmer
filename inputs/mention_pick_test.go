package inputs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/render"
)

// pickRig is a field with a completion popup in a window: what is typed,
// clicked and touched goes through the dispatcher, and every frame is drawn
// with its popups.
type pickRig struct {
	t    *testing.T
	disp *dispatch.Dispatcher
	in   *dispatch.ScriptInput
	root core.Widget
	w, h int
}

func newPickRig(t *testing.T, root core.Widget, w, h int) *pickRig {
	t.Helper()
	d, si := newDropdownTouchEnv(t)
	r := &pickRig{t: t, disp: d, in: si, root: root, w: w, h: h}
	d.AttachPopupLayer(popup.NewLayer())
	r.frame()
	return r
}

// frame handles the input scripted since the last frame, then lays out and draws.
func (r *pickRig) frame() {
	r.disp.DispatchFrame(r.root)
	r.in.NextFrame()
	r.root.Measure(render.Constraints{MaxW: r.w, MaxH: r.h})
	r.root.Layout(render.Rect{W: r.w, H: r.h})
	s := canvas.NewCPUSurface(r.w, r.h)
	r.root.Draw(s)
	r.disp.DrawOverlays(s)
}

func (r *pickRig) typeText(s string) {
	for _, c := range s {
		r.in.Type(string(c))
		r.frame()
	}
}

func (r *pickRig) press(k core.Key, mods ...core.Key) {
	for _, m := range append(mods, k) {
		r.in.SetKey(m, true)
	}
	r.frame()
	for _, m := range append(mods, k) {
		r.in.SetKey(m, false)
	}
	r.frame()
}

// shownList is the list the popup on screen draws.
func (r *pickRig) shownList() *Tree {
	r.t.Helper()
	ws := popup.Widgets()
	if len(ws) != 1 {
		r.t.Fatalf("%d popups on screen, want 1", len(ws))
	}
	return ws[0].(*Popover).Content().(*dropdownList).list
}

// shown is the labels of the rows the popup on screen draws.
func (r *pickRig) shown() string {
	r.t.Helper()
	var out []string
	for _, n := range r.shownList().VisibleNodes() {
		out = append(out, n.Label)
	}
	return strings.Join(out, ", ")
}

// rowPoint is the middle of the i-th row on screen.
func (r *pickRig) rowPoint(i int) (x, y int) {
	l := r.shownList()
	return l.Bounds().X + l.Bounds().W/2, l.bodyTop() + l.rowYOf(i) + l.rowHOf(i)/2
}

func (r *pickRig) click(i int) {
	x, y := r.rowPoint(i)
	r.in.MoveTo(x, y)
	r.frame()
	r.in.SetButton(core.MouseButtonLeft, true)
	r.frame()
	r.in.SetButton(core.MouseButtonLeft, false)
	r.frame()
}

func (r *pickRig) tap(i int) {
	x, y := r.rowPoint(i)
	r.in.Touch(1, x, y)
	r.frame()
	r.in.Lift(1)
	r.frame()
}

// pickWays are the ways to pick the highlighted (first) row.
var pickWays = []struct {
	name string
	pick func(r *pickRig)
}{
	{"enter", func(r *pickRig) { r.press(core.KeyEnter) }},
	{"tab", func(r *pickRig) { r.press(core.KeyTab) }},
	{"click", func(r *pickRig) { r.click(0) }},
	{"touch", func(r *pickRig) { r.tap(0) }},
}

// pickFields are the fields that offer names after an "@".
var pickFields = []struct {
	name  string
	build func(t *testing.T, names ...string) (root core.Widget, in *TextInput)
}{
	{"discussion", func(t *testing.T, names ...string) (core.Widget, *TextInput) {
		d, _ := newTestDiscussion(t)
		d.SetMentionSupplier(func(q string, deliver func([]MentionCandidate)) {
			var out []MentionCandidate
			for _, n := range names {
				if strings.Contains(strings.ToLower(n), strings.ToLower(q)) {
					out = append(out, MentionCandidate{ID: n, Name: n})
				}
			}
			deliver(out)
		})
		return d, d.text
	}},
	{"chat", func(t *testing.T, names ...string) (core.Widget, *TextInput) {
		installChatTheme(t)
		c := NewChat("chat")
		at := c.AddCompleter('@')
		var items []CompletionItem
		for _, n := range names {
			items = append(items, CompletionItem{Name: n})
		}
		at.SetItems(items)
		return c, c.input
	}},
}

// Typing goes on after a picked name, whichever way it was picked, and one undo
// takes the pick back to the letters it replaced.
func TestPickedMentionLeavesTheCaretAfterIt(t *testing.T) {
	for _, field := range pickFields {
		for _, way := range pickWays {
			for _, c := range []struct{ name, before, typed, full string }{
				{"alone", "", "@emm", "Emma Stone"},
				{"after text", "ask ", "@emm", "Emma Stone"},
				{"on a second line", "ask\n", "@emm", "Emma Stone"},
				{"nothing typed after the sign", "", "@", "Emma Stone"},
				{"several bytes", "où est ", "@zo", "Zoë Çelik"},
				{"right to left", "שלום ", "@נו", "נועה לוי"},
				{"a character of several runes", "👩‍👩‍👧 ", "@fam", "Fam 👩‍👩‍👧"},
			} {
				t.Run(field.name+"/"+way.name+"/"+c.name, func(t *testing.T) {
					root, in := field.build(t, c.full, "Bo Diaz")
					r := newPickRig(t, root, 500, 600)
					in.SetText(c.before)
					in.SetSelection(1<<20, 1<<20)
					dispatch.SetFocus(in)
					r.typeText(c.typed)
					way.pick(r)
					picked := c.before + "@" + c.full + " "
					if in.Text() != picked {
						t.Fatalf("picked %q, want %q", in.Text(), picked)
					}
					if a, b := in.SelectionRange(); a != b || b != len([]rune(picked)) {
						t.Errorf("selection [%d, %d) after the pick, want a caret at %d", a, b, len([]rune(picked)))
					}
					r.typeText("hi")
					if in.Text() != picked+"hi" {
						t.Errorf("typing on gives %q, want %q", in.Text(), picked+"hi")
					}
					r.press(core.KeyZ, core.KeyControl)
					r.press(core.KeyZ, core.KeyControl)
					if in.Text() != c.before+c.typed {
						t.Errorf("undoing the letters and the pick gives %q, want %q", in.Text(), c.before+c.typed)
					}
					if a, b := in.SelectionRange(); a != b || b != len([]rune(c.before+c.typed)) {
						t.Errorf("selection [%d, %d) after undo", a, b)
					}
					r.press(core.KeyY, core.KeyControl)
					if in.Text() != picked || in.CaretPosition() != len([]rune(picked)) {
						t.Errorf("redo gives %q with the caret at %d", in.Text(), in.CaretPosition())
					}
				})
			}
		}
	}
}

// An "@" typed over selected text replaces it, and the pick goes there.
func TestPickedMentionReplacesWhatWasSelected(t *testing.T) {
	for _, field := range pickFields {
		t.Run(field.name, func(t *testing.T) {
			root, in := field.build(t, "Emma Stone", "Bo Diaz")
			r := newPickRig(t, root, 500, 600)
			in.SetText("ask somebody")
			in.SetSelection(4, 12)
			dispatch.SetFocus(in)
			r.typeText("@e")
			r.press(core.KeyEnter)
			r.typeText("x")
			if want := "ask @Emma Stone x"; in.Text() != want {
				t.Errorf("text = %q, want %q", in.Text(), want)
			}
		})
	}
}

// The popup on screen shows the rows that fit what is typed, and a click picks
// the row under it.
func TestCompletionPopupShowsWhatItPicks(t *testing.T) {
	for _, field := range pickFields {
		t.Run(field.name, func(t *testing.T) {
			root, in := field.build(t, "Ada Bell", "Bo Diaz", "Emma Stone", "Emmett Ray")
			r := newPickRig(t, root, 500, 600)
			dispatch.SetFocus(in)
			r.typeText("@")
			all := r.shown()
			h := r.shownList().Bounds().H
			r.typeText("emm")
			if got := r.shown(); strings.Contains(got, "Ada") || strings.Contains(got, "Bo") || !strings.Contains(got, "Emma") {
				t.Fatalf("after @emm the popup shows %q", got)
			}
			if got := r.shownList().Bounds().H; got >= h {
				t.Errorf("the popup of two rows is %d high, of four %d", got, h)
			}
			r.press(core.KeyArrowDown)
			l := r.shownList()
			if n := l.VisibleNodes()[1]; !l.IsSelected(n) {
				t.Error("the second row is not the highlighted one on screen")
			}
			for range "emm" {
				r.press(core.KeyBackspace)
			}
			if got := r.shown(); got != all {
				t.Errorf("after deleting the letters the popup shows %q, want %q", got, all)
			}
			r.typeText("emm")
			r.click(1)
			if in.Text() != "@Emmett Ray " {
				t.Errorf("clicking the second row gives %q", in.Text())
			}
		})
	}
}

// A plain menu whose items change while it is open shows the new ones, keeps
// the keyboard, and closes the submenu of a row that may be gone.
func TestOpenMenuTakesNewItems(t *testing.T) {
	installPopupLayer(t)
	picked := ""
	item := func(s string) menus.MenuItem {
		return menus.MenuItem{Label: s, OnClick: func() { picked = s }}
	}
	m := NewMenu("m", []menus.MenuItem{item("Open"), {Label: "Move to", Items: []menus.MenuItem{item("Top")}}})
	m.ShowAnchored(newAnchor(render.Rect{W: 100, H: 30}))
	m.OpenSubmenu(1)
	if len(popup.Widgets()) != 2 {
		t.Fatalf("%d popups open, want the menu and its submenu", len(popup.Widgets()))
	}
	m.SetItems([]menus.MenuItem{item("Rename"), item("A much longer entry than any before it"), item("Delete")})
	ws := popup.Widgets()
	if len(ws) != 1 {
		t.Fatalf("%d popups open after the items changed, want 1", len(ws))
	}
	l := ws[0].(*Popover).Content().(*dropdownList).list
	if n := len(l.VisibleNodes()); n != 3 || l.VisibleNodes()[2].Label != "Delete" {
		t.Fatalf("the open menu shows %d rows", n)
	}
	if got := ws[0].Bounds().W; got != m.measuredWidth() || got <= popupMenuMinWidth() {
		t.Errorf("paper is %d wide, its rows need %d", got, m.measuredWidth())
	}
	if dispatch.Focused() != core.Widget(l) {
		t.Errorf("focus is on %v, want the open list", dispatch.Focused())
	}
	l.Select(l.VisibleNodes()[2])
	l.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if picked != "Delete" || m.IsOpen() {
		t.Errorf("Enter picked %q, open %v", picked, m.IsOpen())
	}
}

// Stepping through more rows than the popup has room for keeps the highlighted
// one on screen.
func TestCompletionHighlightStaysOnScreen(t *testing.T) {
	var names []string
	for i := range 20 {
		names = append(names, "Person "+string(rune('A'+i)))
	}
	root, in := pickFields[1].build(t, names...)
	r := newPickRig(t, root, 500, 260)
	dispatch.SetFocus(in)
	r.typeText("@")
	seen := func(i int) {
		t.Helper()
		l := r.shownList()
		_, y := r.rowPoint(i)
		if body := l.Bounds(); !l.IsSelected(l.VisibleNodes()[i]) || y < body.Y || y > body.Bottom() {
			t.Errorf("row %d: selected %v, its middle at %d, the list from %d to %d", i, l.IsSelected(l.VisibleNodes()[i]), y, body.Y, body.Bottom())
		}
	}
	for range 19 {
		r.press(core.KeyArrowDown)
	}
	seen(19)
	r.typeText("p")
	seen(0)
	for range 19 {
		r.press(core.KeyArrowDown)
	}
	for range 19 {
		r.press(core.KeyArrowUp)
	}
	seen(0)
}

// An answer is shown only while the letters it answers are the ones typed.
func TestDiscussionDropsLateMentions(t *testing.T) {
	d, _ := newTestDiscussion(t)
	answers := map[string]func([]MentionCandidate){}
	d.SetMentionSupplier(func(q string, deliver func([]MentionCandidate)) { answers[q] = deliver })
	r := newPickRig(t, d, 500, 600)
	dispatch.SetFocus(d.text)
	r.typeText("@em")
	answers["em"]([]MentionCandidate{{ID: "1", Name: "Emma Stone"}})
	answers[""]([]MentionCandidate{{ID: "2", Name: "Ada Bell"}})
	answers["e"]([]MentionCandidate{{ID: "2", Name: "Ada Bell"}})
	if got := r.shown(); got != "Emma Stone" {
		t.Errorf("after the answers to earlier letters the popup shows %q", got)
	}
	r.typeText("m ")
	answers["emm"]([]MentionCandidate{{ID: "1", Name: "Emma Stone"}})
	if d.mentions.IsOpen() {
		t.Error("an answer opened the popup after the name was left")
	}
	r.press(core.KeyEnter)
	if d.text.Text() != "@emm \n" {
		t.Errorf("text = %q, want Enter to break the line", d.text.Text())
	}
}

// An answer opens no popup that its reader has done with: after Escape, in a
// composer left for something else, for a supplier that was replaced, in a
// discussion that is gone.
func TestDiscussionOpensNothingForALateAnswer(t *testing.T) {
	emma := []MentionCandidate{{ID: "1", Name: "Emma Stone"}}
	for _, c := range []struct {
		name string
		shut func(r *pickRig, d *Discussion)
	}{
		{"escape", func(r *pickRig, d *Discussion) { r.press(core.KeyEscape) }},
		{"a click elsewhere", func(r *pickRig, d *Discussion) {
			r.in.MoveTo(5, 5)
			r.in.SetButton(core.MouseButtonLeft, true)
			r.frame()
			r.in.SetButton(core.MouseButtonLeft, false)
			r.frame()
		}},
		{"another supplier", func(r *pickRig, d *Discussion) {
			d.SetMentionSupplier(func(string, func([]MentionCandidate)) {})
		}},
		{"unmounted", func(r *pickRig, d *Discussion) { core.FireUnmount(d) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			d, _ := newTestDiscussion(t)
			var answer func([]MentionCandidate)
			d.SetMentionSupplier(func(_ string, deliver func([]MentionCandidate)) { answer = deliver })
			r := newPickRig(t, d, 500, 600)
			dispatch.SetFocus(d.text)
			r.typeText("@")
			answer(emma)
			r.typeText("e")
			if r.shown() != "Emma Stone" {
				t.Fatal("no popup to begin with")
			}
			c.shut(r, d)
			if n := len(popup.Widgets()); n != 0 {
				t.Fatalf("%d popups left open", n)
			}
			answer(emma)
			if n := len(popup.Widgets()); n != 0 {
				t.Error("the late answer opened the popup again")
			}
		})
	}
}

// After Escape the next letter asks again.
func TestDiscussionAsksAgainAfterEscape(t *testing.T) {
	root, in := pickFields[0].build(t, "Emma Stone")
	r := newPickRig(t, root, 500, 600)
	dispatch.SetFocus(in)
	r.typeText("@e")
	r.press(core.KeyEscape)
	r.typeText("m")
	if got := r.shown(); got != "Emma Stone" {
		t.Errorf("the popup shows %q", got)
	}
}

// A field locked while its popup was open keeps its text, as it does for typing.
func TestPickLeavesALockedFieldAlone(t *testing.T) {
	for _, field := range pickFields {
		for name, lock := range map[string]func(in *TextInput){
			"read-only": func(in *TextInput) { in.SetReadOnly(true) },
			"disabled":  func(in *TextInput) { in.SetEnabled(false) },
		} {
			for _, way := range pickWays {
				root, in := field.build(t, "Emma Stone")
				r := newPickRig(t, root, 500, 600)
				dispatch.SetFocus(in)
				r.typeText("@e")
				lock(in)
				r.frame()
				if len(popup.Widgets()) == 1 {
					way.pick(r)
				}
				if in.Text() != "@e" {
					t.Errorf("%s, %s, %s: text = %q", field.name, name, way.name, in.Text())
				}
			}
		}
	}
}

// An "@" starts a name after a space of any script, and not inside a word,
// whatever bytes its letters are made of.
func TestMentionStartsAfterASpace(t *testing.T) {
	for _, c := range []struct {
		before string
		want   bool
	}{{"", true}, {"ask ", true}, {"ask\n", true}, {"質問\u3000", true}, {"ask", false}, {"voilà", false}, {"質問", false}} {
		for _, field := range pickFields {
			root, in := field.build(t, "Emma Stone")
			r := newPickRig(t, root, 500, 600)
			in.SetText(c.before)
			in.SetSelection(1<<20, 1<<20)
			dispatch.SetFocus(in)
			r.typeText("@e")
			if got := len(popup.Widgets()) == 1; got != c.want {
				t.Errorf("%s: %q offers names: %v, want %v", field.name, in.Text(), got, c.want)
			}
		}
	}
}

// A plain menu gives the focus back to what had it, whichever way a row is
// picked, and leaves it alone when the pick moved it.
func TestPickedMenuRowGivesFocusBack(t *testing.T) {
	for _, way := range pickWays {
		if way.name == "tab" {
			continue // moves on from a plain menu
		}
		for _, moves := range []bool{false, true} {
			box := NewContainer("box")
			had, other := NewTextInput("had"), NewTextInput("other")
			box.AddChild(had)
			box.AddChild(other)
			r := newPickRig(t, box, 400, 400)
			dispatch.SetFocus(had)
			want := core.Widget(had)
			if moves {
				want = other
			}
			m := NewMenu("m", []menus.MenuItem{{Label: "Rename", OnClick: func() {
				if moves {
					dispatch.SetFocus(other)
				}
			}}})
			m.ShowAnchored(had)
			r.frame()
			if way.name == "enter" {
				r.press(core.KeyArrowDown)
			}
			way.pick(r)
			if m.IsOpen() || dispatch.Focused() != want {
				t.Errorf("%s, the pick moves the focus %v: open %v, focus on %v, want %s", way.name, moves, m.IsOpen(), dispatch.Focused(), want.ID())
			}
		}
	}
}
