package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

func TestTextInputLeadingIconSetsAndClearsAdornment(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{}})
	t.Cleanup(func() { theme.SetTheme(prev) })

	in := NewTextInput("search")
	if in.StartAdornment != nil {
		t.Fatal("new field should have no start adornment")
	}
	in.SetLeadingIcon("search")
	if in.StartAdornment == nil {
		t.Error("SetLeadingIcon should install a start adornment widget")
	}
	in.SetLeadingIcon("")
	if in.StartAdornment != nil {
		t.Error("SetLeadingIcon(\"\") should clear the start adornment")
	}
}

func TestTextInputTrailingIconUsesEndAdornment(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{}})
	t.Cleanup(func() { theme.SetTheme(prev) })

	in := NewTextInput("f")
	in.SetTrailingIcon("close")
	if in.EndAdornment == nil {
		t.Error("SetTrailingIcon should install an end adornment widget")
	}
}
