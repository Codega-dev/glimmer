package glimmer_test

import (
	"log"

	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/mainwindow"
)

// Example_readmeHelloWindow is the README's Hello window snippet. It has no
// Output comment, so go test compiles it without opening a window.
func Example_readmeHelloWindow() {
	root := inputs.NewContainer("root")
	root.SetLayout(layout.NewVerticalLayout(8))
	root.AddChild(inputs.NewLabel("hello", "Hello, glimmer!"))
	root.AddChild(inputs.NewButton("ok", "OK"))

	mw := mainwindow.NewMainWindow(root)
	if err := mainwindow.NewGame(mw).Run("glimmer", 400, 300); err != nil {
		log.Fatal(err)
	}
}
