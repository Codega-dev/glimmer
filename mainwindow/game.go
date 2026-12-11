package mainwindow

import "github.com/hajimehoshi/ebiten/v2"

// Game adapts a MainWindow to ebiten.Game so a host does not hand-roll the
// frame loop. Update drains input and runs per-widget updates, Layout lays
// the tree out only when something changed, and Draw paints only when the
// frame could differ from the last one — an idle window does almost no work.
//
// **invariant:** Run turns off ebiten's per-frame screen clear
// (SetScreenClearedEveryFrame(false)); DrawRootIfChanged clears the screen
// itself for the frames it does paint, so a skipped frame keeps the previous
// image. A host that needs raw frames every tick drives the four MainWindow
// methods itself instead of embedding Game.
type Game struct {
	mw *MainWindow
}

// NewGame returns the ebiten.Game for mw.
func NewGame(mw *MainWindow) *Game { return &Game{mw: mw} }

// Update drains one frame of input and runs the widgets' per-frame Update.
func (g *Game) Update() error {
	g.mw.UpdateRoot()
	return nil
}

// Draw paints the frame when it could differ from the last one drawn.
func (g *Game) Draw(screen *ebiten.Image) { g.mw.DrawRootIfChanged(screen) }

// Layout lays the tree out for the window size when something changed and
// reports the size as the logical screen size.
func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	g.mw.LayoutIfChanged(outsideWidth, outsideHeight)
	return outsideWidth, outsideHeight
}

// Run opens a resizable window of the given title and size and runs the game
// loop until the window closes.
func (g *Game) Run(title string, w, h int) error {
	ebiten.SetScreenClearedEveryFrame(false)
	ebiten.SetWindowSize(w, h)
	ebiten.SetWindowTitle(title)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	return ebiten.RunGame(g)
}
