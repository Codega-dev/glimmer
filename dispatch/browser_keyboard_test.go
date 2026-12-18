package dispatch

import (
	"testing"

	"github.com/ricochet2200/glimmer/action"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

type keyDownRecord struct {
	key    core.Key
	mods   core.Modifiers
	repeat bool
}

type browserKeyLog struct {
	runes []rune
	downs []keyDownRecord
	ups   []core.Key
}

func (l *browserKeyLog) downsFor(k core.Key) []keyDownRecord {
	var out []keyDownRecord
	for _, rec := range l.downs {
		if rec.key == k {
			out = append(out, rec)
		}
	}
	return out
}

func (l *browserKeyLog) upsFor(k core.Key) int {
	n := 0
	for _, u := range l.ups {
		if u == k {
			n++
		}
	}
	return n
}

func newBrowserKeyHarness(t *testing.T) (*Dispatcher, core.Widget, *ScriptInput, *browserKeyLog) {
	t.Helper()
	in := NewScriptInput()
	prev := SetInputSource(in)
	t.Cleanup(func() { SetInputSource(prev) })

	root := core.NewBaseWidget("root")
	root.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	focus := core.NewBaseWidget("focus")
	focus.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 30})
	root.AddChild(focus)

	d := NewDispatcher()
	d.SetFocus(focus)

	log := &browserKeyLog{}
	focus.Base().OnTextInput = func(r rune) { log.runes = append(log.runes, r) }
	focus.Base().OnKeyDown = func(ev *core.KeyEvent) {
		log.downs = append(log.downs, keyDownRecord{key: ev.Key, mods: ev.Modifiers, repeat: ev.Repeat})
	}
	focus.Base().OnKeyUp = func(ev *core.KeyEvent) {
		log.ups = append(log.ups, ev.Key)
	}
	return d, root, in, log
}

func runInputFrame(d *Dispatcher, in *ScriptInput, root core.Widget) {
	d.DispatchFrame(root)
	in.NextFrame()
}

func TestChordRunesAreNotTyped(t *testing.T) {
	cases := []struct {
		name string
		mod  core.Key
		want core.Modifiers
	}{
		{"ctrl", core.KeyControl, core.ModCtrl},
		{"meta", core.KeyMeta, core.ModMeta},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d, root, in, log := newBrowserKeyHarness(t)
			in.SetKey(tc.mod, true)
			in.SetKey(core.KeyZ, true)
			in.Type("z")
			runInputFrame(d, in, root)

			if len(log.runes) != 0 {
				t.Fatalf("chord should deliver no runes, got %q", log.runes)
			}
			downs := log.downsFor(core.KeyZ)
			if len(downs) != 1 {
				t.Fatalf("KeyZ should deliver one key-down, got %d", len(downs))
			}
			if downs[0].mods != tc.want {
				t.Fatalf("KeyZ modifiers = %v, want %v", downs[0].mods, tc.want)
			}
			if downs[0].repeat {
				t.Error("first key-down should not be marked Repeat")
			}
		})
	}
}

func TestAltGrAndOptionRunesStillType(t *testing.T) {
	cases := []struct {
		name string
		mods []core.Key
		text string
		want rune
	}{
		{"altgr", []core.Key{core.KeyControl, core.KeyAlt}, "@", '@'},
		{"option", []core.Key{core.KeyAlt}, "ø", 'ø'},
		{"shift", []core.Key{core.KeyShift}, "A", 'A'},
		{"none", nil, "a", 'a'},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d, root, in, log := newBrowserKeyHarness(t)
			for _, k := range tc.mods {
				in.SetKey(k, true)
			}
			in.Type(tc.text)
			runInputFrame(d, in, root)

			if len(log.runes) != 1 || log.runes[0] != tc.want {
				t.Fatalf("runes = %q, want %q", log.runes, string(tc.want))
			}
		})
	}
}

func TestMetaHeldKeyReleasesWithMeta(t *testing.T) {
	d, root, in, log := newBrowserKeyHarness(t)

	in.SetKey(core.KeyMeta, true)
	runInputFrame(d, in, root)

	in.SetKey(core.KeyArrowLeft, true)
	runInputFrame(d, in, root)

	in.SetKey(core.KeyMeta, false)
	runInputFrame(d, in, root)
	if got := log.upsFor(core.KeyArrowLeft); got != 1 {
		t.Fatalf("releasing Meta should deliver one KeyArrowLeft key-up, got %d", got)
	}

	downsBefore := len(log.downsFor(core.KeyArrowLeft))
	for i := 0; i < 40; i++ {
		runInputFrame(d, in, root)
	}
	if got := len(log.downsFor(core.KeyArrowLeft)); got != downsBefore {
		t.Fatalf("released-on-Meta key should not repeat, got %d extra key-downs", got-downsBefore)
	}

	in.SetKey(core.KeyArrowLeft, false)
	runInputFrame(d, in, root)
	if got := log.upsFor(core.KeyArrowLeft); got != 1 {
		t.Fatalf("real release after Meta release should not deliver a second key-up, got %d", got)
	}
}

func TestMetaHeldKeyPressedAgain(t *testing.T) {
	d, root, in, log := newBrowserKeyHarness(t)

	in.SetKey(core.KeyMeta, true)
	runInputFrame(d, in, root)
	in.SetKey(core.KeyArrowLeft, true)
	runInputFrame(d, in, root)
	in.SetKey(core.KeyMeta, false)
	runInputFrame(d, in, root)
	for i := 0; i < 40; i++ {
		runInputFrame(d, in, root)
	}
	in.SetKey(core.KeyArrowLeft, false)
	runInputFrame(d, in, root)

	downsBefore := len(log.downsFor(core.KeyArrowLeft))
	in.SetKey(core.KeyArrowLeft, true)
	runInputFrame(d, in, root)
	fresh := log.downsFor(core.KeyArrowLeft)[downsBefore:]
	if len(fresh) != 1 {
		t.Fatalf("pressing KeyArrowLeft again should deliver one key-down, got %d", len(fresh))
	}
	if fresh[0].repeat {
		t.Error("fresh press should not be marked Repeat")
	}

	repeatsBefore := countRepeats(log.downsFor(core.KeyArrowLeft))
	for i := 0; i < 40; i++ {
		runInputFrame(d, in, root)
	}
	if got := countRepeats(log.downsFor(core.KeyArrowLeft)); got <= repeatsBefore {
		t.Fatalf("holding KeyArrowLeft 40 frames should deliver repeats, got %d before and %d after", repeatsBefore, got)
	}
}

func countRepeats(recs []keyDownRecord) int {
	n := 0
	for _, rec := range recs {
		if rec.repeat {
			n++
		}
	}
	return n
}

func TestKeyWithoutMetaStillRepeats(t *testing.T) {
	d, root, in, log := newBrowserKeyHarness(t)
	in.SetKey(core.KeyArrowLeft, true)
	for i := 0; i < 40; i++ {
		runInputFrame(d, in, root)
	}
	if got := countRepeats(log.downsFor(core.KeyArrowLeft)); got == 0 {
		t.Fatal("KeyArrowLeft held 40 frames without Meta should deliver at least one Repeat key-down")
	}
}

func TestActionsReturnsInstalledRegistry(t *testing.T) {
	prev := Actions()
	t.Cleanup(func() { SetActions(prev) })

	SetActions(nil)
	if got := Actions(); got != nil {
		t.Fatalf("Actions() with no registry = %v, want nil", got)
	}
	reg := action.New()
	SetActions(reg)
	if got := Actions(); got != reg {
		t.Fatalf("Actions() = %v, want installed registry %v", got, reg)
	}
	SetActions(nil)
	if got := Actions(); got != nil {
		t.Fatalf("Actions() after SetActions(nil) = %v, want nil", got)
	}
}
