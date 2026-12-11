package uml

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func TestEditableLabel_DefaultsToFilledSmallVariant(t *testing.T) {
	e := NewEditableLabel("e", "hello")
	if e.Variant != theme.TextInputFilled {
		t.Errorf("Variant default = %d, want TextInputFilled", e.Variant)
	}
	if e.Size != theme.TextInputSizeSmall {
		t.Errorf("Size default = %d, want TextInputSizeSmall", e.Size)
	}
}

func TestEditableLabel_EnterEditAppliesVariantToInput(t *testing.T) {
	e := NewEditableLabel("e", "hello")
	e.Variant = theme.TextInputOutlined
	e.Size = theme.TextInputSizeMedium
	e.label.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft})
	if e.input.Variant() != theme.TextInputOutlined {
		t.Errorf("inner input did not pick up Variant change, got %d", e.input.Variant())
	}
	if e.input.Size() != theme.TextInputSizeMedium {
		t.Errorf("inner input did not pick up Size change, got %d", e.input.Size())
	}
}

func TestEditableLabel_StartsInLabelMode(t *testing.T) {
	e := NewEditableLabel("e", "hello")
	if e.Editing() {
		t.Fatal("new EditableLabel should not be editing")
	}
	if got := e.Text(); got != "hello" {
		t.Fatalf("Text = %q, want %q", got, "hello")
	}
	children := e.Children()
	if len(children) != 1 || children[0].ID() != "e_lbl" {
		t.Fatalf("idle children = %+v, want [e_lbl]", children)
	}
}

func TestEditableLabel_ClickEntersEdit(t *testing.T) {
	e := NewEditableLabel("e", "hello")
	e.label.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft})
	if !e.Editing() {
		t.Fatal("left-click should enter edit mode")
	}
	children := e.Children()
	if len(children) != 1 || children[0].ID() != "e_in" {
		t.Fatalf("editing children = %+v, want [e_in]", children)
	}
	if !e.input.IsFocused() {
		t.Fatal("input should be focused on enter-edit")
	}
}

func TestEditableLabel_EnterCommitsAndFiresOnCommit(t *testing.T) {
	e := NewEditableLabel("e", "hello")
	var committed string
	called := 0
	e.SubscribeCommitted(func(s string) {
		called++
		committed = s
	})
	e.enterEdit()
	e.input.SetText("world")
	// SubscribeSubmitted fires commitEdit.
	e.input.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if called != 1 {
		t.Fatalf("expected OnCommit fired once, got %d", called)
	}
	if committed != "world" || e.Text() != "world" {
		t.Fatalf("committed=%q text=%q, want world/world", committed, e.Text())
	}
	if e.Editing() {
		t.Fatal("Enter should exit edit mode")
	}
}

func TestEditableLabel_EscapeCancels(t *testing.T) {
	e := NewEditableLabel("e", "hello")
	called := 0
	e.SubscribeCommitted(func(string) { called++ })
	e.enterEdit()
	e.input.SetText("changed")
	e.input.OnKeyDown(&core.KeyEvent{Key: core.KeyEscape})
	if e.Editing() {
		t.Fatal("Escape should exit edit mode")
	}
	if e.Text() != "hello" {
		t.Fatalf("Escape should not commit; text=%q", e.Text())
	}
	if called != 0 {
		t.Fatalf("Escape should not fire OnCommit; got %d calls", called)
	}
}

func TestEditableLabel_BlurCommitsViaUpdate(t *testing.T) {
	e := NewEditableLabel("e", "hello")
	called := 0
	e.SubscribeCommitted(func(string) { called++ })
	e.enterEdit()
	e.input.SetText("blurred")
	// Simulate the dispatcher blurring the input.
	e.input.SetFocused(false)
	// EditableLabel.Update observes focus loss and commits.
	e.Update()
	if e.Editing() {
		t.Fatal("blur should exit edit mode")
	}
	if e.Text() != "blurred" || called != 1 {
		t.Fatalf("blur commit failed: text=%q calls=%d", e.Text(), called)
	}
}

func TestEditableLabel_NoCommitWhenUnchanged(t *testing.T) {
	e := NewEditableLabel("e", "hello")
	called := 0
	e.SubscribeCommitted(func(string) { called++ })
	e.enterEdit()
	// Don't change input.Text; commit should be a no-op for subscribers.
	e.input.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if called != 0 {
		t.Fatalf("commit without change should not fire OnCommit; got %d", called)
	}
}
