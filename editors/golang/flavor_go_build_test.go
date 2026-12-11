package golang

import "testing"
import "github.com/ricochet2200/glimmer/editors"

func TestGoFlavor_BuildButtonHiddenWhenNoOnBuild(t *testing.T) {
	cmds := GoFlavor{}.Commands()
	for _, c := range cmds {
		if c.Label == "Build" {
			t.Fatal("Build command should be hidden when OnBuild is nil")
		}
	}
}

func TestGoFlavor_BuildButtonShownWhenOnBuildSet(t *testing.T) {
	called := false
	flavor := GoFlavor{OnBuild: func(*editors.Editor) { called = true }}
	cmds := flavor.Commands()

	var buildCmd *editors.Command
	for i := range cmds {
		if cmds[i].Label == "Build" {
			buildCmd = &cmds[i]
			break
		}
	}
	if buildCmd == nil {
		t.Fatal("Build command should appear when OnBuild is set")
	}
	if buildCmd.Apply == nil {
		t.Fatal("Build command should have a non-nil Apply")
	}
	buildCmd.Apply(nil)
	if !called {
		t.Fatal("clicking Build should invoke the host-supplied OnBuild handler")
	}
}
