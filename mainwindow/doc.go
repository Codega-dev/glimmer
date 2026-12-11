// Package mainwindow provides MainWindow, the root of a glimmer application.
// It wires together the dispatcher from dispatch/ and all four layer
// implementations (popup, overlay, dnd, resize) so the full runtime is
// ready after a single NewMainWindow call.
//
// **invariant:** DrawRootIfChanged and LayoutIfChanged redo their work
// whenever core.FrameGeneration, the target size or the root changed since
// their last run, and skip it otherwise; the generation is snapshotted before
// the work, so invalidations raised during it cost one more pass, never a
// lost frame.
package mainwindow
