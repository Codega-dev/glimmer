package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func clickFooterRow(t *testing.T, footer *Tree) {
	t.Helper()
	b := footer.Bounds()
	if b.W <= 0 || b.H <= 0 {
		t.Fatalf("footer row has no laid-out bounds: %+v", b)
	}
	footer.OnMouseDown(&core.MouseEvent{
		Button: core.MouseButtonLeft,
		Pos:    render.Point{X: b.X + 10, Y: b.Y + b.H/2},
	})
}

func TestComboBox_FooterActionClickPublishesOnceAndLeavesValue(t *testing.T) {
	cb := NewComboBox("cb", []string{"Apple", "Banana", "Cherry"})
	cb.SetComboVariant(ComboAutocomplete)
	cb.Layout(render.Rect{X: 0, Y: 0, W: 220, H: 40})
	cb.SetValue("Banana")
	cb.SetFooterAction("Browse all")
	if got := cb.FooterAction(); got != "Browse all" {
		t.Fatalf("FooterAction() = %q, want %q", got, "Browse all")
	}

	// Typing opens the filtered list; "Ban" matches Banana.
	cb.Trigger().SetText("Ban")
	if !cb.Expanded() {
		t.Fatal("filtered editable combo should be open")
	}
	typed := cb.Trigger().Text()
	value := cb.Value()

	changed := 0
	cb.SubscribeChanged(func(ComboChangeEvent) { changed++ })
	activated := 0
	cancel := cb.SubscribeFooterAction(func() { activated++ })
	if cancel == nil {
		t.Fatal("SubscribeFooterAction returned a nil cancel")
	}

	footer := cb.content.footer
	if footer == nil {
		t.Fatal("footer action row was not built into the open list")
	}
	clickFooterRow(t, footer)

	if activated != 1 {
		t.Errorf("footer action published %d times, want 1", activated)
	}
	if cb.Expanded() {
		t.Error("activating the footer action should close the list")
	}
	if got := cb.Value(); got != value {
		t.Errorf("Value after footer action = %q, want unchanged %q", got, value)
	}
	if got := cb.Trigger().Text(); got != typed {
		t.Errorf("trigger text after footer action = %q, want unchanged %q", got, typed)
	}
	if changed != 0 {
		t.Errorf("Changed fired %d times, want 0", changed)
	}
}

func TestComboBox_FooterActionReachedByArrowKeysAndEnter(t *testing.T) {
	cb := NewComboBox("cb", []string{"Apple", "Banana"})
	cb.SetComboVariant(ComboAutocomplete)
	cb.Layout(render.Rect{X: 0, Y: 0, W: 220, H: 40})
	cb.SetFooterAction("Browse all")

	changed := 0
	cb.SubscribeChanged(func(ComboChangeEvent) { changed++ })
	activated := 0
	cb.SubscribeFooterAction(func() { activated++ })

	// Open by clicking the trigger: browse the two options, cursor on the
	// first (Apple, Selected defaults to 0).
	cb.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 5, Y: 5}})
	if !cb.Expanded() {
		t.Fatal("trigger click should open the dropdown")
	}
	value := cb.Value()
	typed := cb.Trigger().Text()

	cb.Trigger().OnKeyDown(&core.KeyEvent{Key: core.KeyArrowDown}) // Apple -> Banana
	cb.Trigger().OnKeyDown(&core.KeyEvent{Key: core.KeyArrowDown}) // Banana -> footer
	if cb.content == nil || !cb.content.footerCursor() {
		t.Fatal("arrow keys should reach the footer action row")
	}

	cb.Trigger().OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if activated != 1 {
		t.Errorf("Enter on footer action published %d times, want 1", activated)
	}
	if cb.Expanded() {
		t.Error("Enter on footer action should close the list")
	}
	if got := cb.Value(); got != value {
		t.Errorf("Value after Enter = %q, want unchanged %q", got, value)
	}
	if got := cb.Trigger().Text(); got != typed {
		t.Errorf("trigger text after Enter = %q, want unchanged %q", got, typed)
	}
	if changed != 0 {
		t.Errorf("Changed fired %d times, want 0", changed)
	}
}

func TestComboBox_SelectFooterActionReachedByArrowKeysAndEnter(t *testing.T) {
	cb := NewComboBox("cb", []string{"Apple", "Banana"})
	cb.Layout(render.Rect{X: 0, Y: 0, W: 220, H: 40})
	cb.SetFooterAction("Browse all")
	cb.Selected = 0

	changed := 0
	cb.SubscribeChanged(func(ComboChangeEvent) { changed++ })
	activated := 0
	cb.SubscribeFooterAction(func() { activated++ })

	cb.Open()
	if !cb.Expanded() {
		t.Fatal("combo should be open")
	}
	value := cb.Value()
	cb.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowDown}) // Apple -> Banana
	cb.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowDown}) // Banana -> footer
	if cb.content == nil || !cb.content.footerCursor() {
		t.Fatal("arrow keys should reach the footer action row in a select combo")
	}
	cb.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if activated != 1 {
		t.Errorf("Enter on footer action published %d times, want 1", activated)
	}
	if cb.Expanded() {
		t.Error("Enter on footer action should close the list")
	}
	if got := cb.Value(); got != value {
		t.Errorf("Value after footer action = %q, want unchanged %q", got, value)
	}
	if changed != 0 {
		t.Errorf("Changed fired %d times, want 0", changed)
	}
}

func TestComboBox_FooterActionShowsWithNoMatchAndDisappearsWhenEmpty(t *testing.T) {
	cb := NewComboBox("cb", []string{"Apple", "Banana"})
	cb.SetComboVariant(ComboAutocomplete)
	cb.Layout(render.Rect{X: 0, Y: 0, W: 220, H: 40})
	cb.SetFooterAction("Browse all")

	cb.Trigger().SetText("zzz")
	if !cb.Expanded() {
		t.Fatal("the footer action should keep the list open when the filter matches nothing")
	}
	if len(cb.filtered) != 0 {
		t.Fatalf("setup: filter should match nothing, got %v", cb.filtered)
	}
	if cb.content == nil || cb.content.footer == nil {
		t.Fatal("footer action row should show when the filter matches no option")
	}
	if got := cb.content.footer.VisibleNodes(); len(got) != 1 || got[0].Label != "Browse all" {
		t.Errorf("footer row nodes = %v, want one node labelled Browse all", got)
	}

	cb.SetFooterAction("")
	if cb.FooterAction() != "" {
		t.Errorf("FooterAction() after clearing = %q, want empty", cb.FooterAction())
	}
	if cb.content != nil && cb.content.footer != nil {
		t.Error("empty footer label should remove the footer action row")
	}

	// Without a footer action an editable combo whose filter matches nothing
	// collapses as before.
	plain := NewComboBox("plain", []string{"Apple", "Banana"})
	plain.SetComboVariant(ComboAutocomplete)
	plain.Layout(render.Rect{X: 0, Y: 0, W: 220, H: 40})
	if got := plain.FooterAction(); got != "" {
		t.Errorf("default FooterAction() = %q, want empty", got)
	}
	plain.Trigger().SetText("zzz")
	if plain.Expanded() {
		t.Error("a combo without a footer action should not stay open on no matches")
	}
}

func TestComboBox_FooterActionStaysInsidePopupWhileListScrolls(t *testing.T) {
	cb := NewComboBox("cb", manyOptions(80))
	cb.Layout(render.Rect{X: 0, Y: 0, W: 220, H: 36})
	cb.SetFooterAction("Browse all")
	cb.SetExpanded(true)
	if !cb.Expanded() {
		t.Fatal("combo should be open")
	}

	// Cap the body so the long option list must scroll.
	shortBody(cb, 36, 150)
	content := cb.content
	if content.footer == nil {
		t.Fatal("footer action row missing")
	}
	before := content.footer.Bounds()
	body := content.Bounds()
	inside := func(r render.Rect) bool {
		return r.Y >= body.Y && r.Y+r.H <= body.Y+body.H &&
			r.X >= body.X && r.X+r.W <= body.X+body.W
	}
	if before.H <= 0 || !inside(before) {
		t.Fatalf("footer bounds %+v are not inside the popup body %+v", before, body)
	}
	if content.maxScroll() <= 0 {
		t.Fatalf("setup: long list should scroll in a 150px body, maxScroll=%d", content.maxScroll())
	}

	content.list.OnWheel(&core.WheelEvent{DY: -10000})
	if content.scrollY <= 0 {
		t.Fatalf("wheel should scroll the option list, scrollY=%d", content.scrollY)
	}
	after := content.footer.Bounds()
	if after != before {
		t.Errorf("footer moved while the options scrolled: before %+v, after %+v", before, after)
	}
	if !inside(after) {
		t.Errorf("footer bounds %+v left the popup body %+v after scrolling", after, body)
	}
}

func TestComboBox_FooterActionSitsBelowCreateNewRow(t *testing.T) {
	cb := NewComboBox("cb", []string{"Apple"})
	cb.SetComboVariant(ComboAutocomplete)
	cb.CreateNew = true
	cb.Layout(render.Rect{X: 0, Y: 0, W: 220, H: 40})
	cb.SetFooterAction("Browse all")

	cb.Trigger().SetText("zzz")
	if !cb.Expanded() {
		t.Fatal("create-new + footer should keep the list open on no matches")
	}
	content := cb.content
	if content.footer == nil {
		t.Fatal("footer action row missing")
	}
	vis := content.list.VisibleNodes()
	if len(vis) != 1 || !isCreateKey(content.list.RowKeyOf(vis[0])) {
		t.Fatalf("setup: list should show only the create-new row, got %d rows", len(vis))
	}
	createBottom := content.list.Bounds().Y + content.list.rowYOf(1)
	if content.footer.Bounds().Y < createBottom {
		t.Errorf("footer top %d is above create-new bottom %d; action row must sit below it",
			content.footer.Bounds().Y, createBottom)
	}
}

func TestFontPicker_FooterActionAPIAndActivation(t *testing.T) {
	fp := NewFontPicker("fp")
	fp.Layout(render.Rect{X: 0, Y: 0, W: 220, H: 40})
	fp.SetFooterAction("Browse all fonts")
	if got := fp.FooterAction(); got != "Browse all fonts" {
		t.Fatalf("FontPicker.FooterAction() = %q, want %q", got, "Browse all fonts")
	}

	changed := 0
	fp.SubscribeChanged(func(string) { changed++ })
	selected := 0
	fp.SubscribeSelect(func(FontSelectEvent) { selected++ })
	activated := 0
	cancel := fp.SubscribeFooterAction(func() { activated++ })
	extra := 0
	fp.SubscribeFooterAction(func() { extra++ })()

	// Open by clicking the trigger: browse the bundled families.
	fp.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 5, Y: 5}})
	if !fp.Expanded() {
		t.Fatal("FontPicker trigger click should open the list")
	}
	value := fp.Value()
	typed := fp.Trigger().Text()
	if fp.content == nil || fp.content.footer == nil {
		t.Fatal("FontPicker footer action row missing")
	}
	clickFooterRow(t, fp.content.footer)

	if activated != 1 || extra != 0 {
		t.Errorf("footer subscribers fired %d and %d times, want 1 and 0", activated, extra)
	}
	if fp.Expanded() {
		t.Error("font picker list should close on footer activation")
	}
	if fp.Value() != value || fp.Trigger().Text() != typed {
		t.Errorf("footer activation changed value/text: value %q->%q, text %q->%q",
			value, fp.Value(), typed, fp.Trigger().Text())
	}
	if changed != 0 || selected != 0 {
		t.Errorf("Changed fired %d times and Select %d times, want 0 and 0", changed, selected)
	}
	cancel()
}
