// Package dispatch contains glimmer's input dispatcher — the runtime glue
// that routes Ebiten's per-frame input state into widget event callbacks.
// It owns focus, mouse capture, hit-testing, and coordinate transforms.
// Subsystem packages (popup, overlay, dnd, resize) plug in via the layer
// interfaces defined here and are wired together by mainwindow.
//
// **invariant:** the dispatcher's hit-test descends into a widget's children
// only after confirming the widget's own bounds contain the cursor. This
// blocks scrolled-out-of-view content (whose layout positions extend past
// the scroll area's edge) from absorbing hits intended for widgets above
// the scroll container.
//
// **invariant:** mouse and key events bubble from the hit target up the
// parent chain until a handler sets event.Handled. Hover, focus, and text
// input do not bubble.
//
// **invariant:** when a widget has captured the mouse, the dispatcher routes
// to the deepest descendant of the captured widget at the cursor (not the
// global hit-test result). Children of a captured modal still receive
// events; siblings of the modal do not.
package dispatch
