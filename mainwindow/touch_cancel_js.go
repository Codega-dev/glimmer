//go:build js

package mainwindow

import (
	"sync"
	"syscall/js"
)

var (
	touchCancelMu        sync.Mutex
	cancelledTouchIDs    = map[int]bool{}
	reportedCancelledIDs = map[int]bool{}
	touchTrackingOnce    sync.Once
	touchCancelListener  js.Func
	touchStartListener   js.Func
)

// installTouchCancelTracking listens for touchcancel and touchstart on the
// document (both bubble from the canvas and Ebiten's preventDefault does not
// stop propagation) so cancelled touches can be reported to the dispatcher.
func installTouchCancelTracking() {
	touchTrackingOnce.Do(func() {
		doc := js.Global().Get("document")
		touchCancelListener = js.FuncOf(func(this js.Value, args []js.Value) interface{} {
			if len(args) == 0 {
				return nil
			}
			changed := args[0].Get("changedTouches")
			n := changed.Length()
			touchCancelMu.Lock()
			for i := 0; i < n; i++ {
				id := changed.Index(i).Get("identifier").Int()
				cancelledTouchIDs[id] = true
			}
			touchCancelMu.Unlock()
			return nil
		})
		touchStartListener = js.FuncOf(func(this js.Value, args []js.Value) interface{} {
			if len(args) == 0 {
				return nil
			}
			changed := args[0].Get("changedTouches")
			n := changed.Length()
			touchCancelMu.Lock()
			for i := 0; i < n; i++ {
				id := changed.Index(i).Get("identifier").Int()
				delete(cancelledTouchIDs, id)
				delete(reportedCancelledIDs, id)
			}
			touchCancelMu.Unlock()
			return nil
		})
		doc.Call("addEventListener", "touchcancel", touchCancelListener)
		doc.Call("addEventListener", "touchstart", touchStartListener)
	})
}

// cancelledTouchesForFrame reports each active touch the browser cancelled
// once, forgets IDs Ebiten no longer lists, and stays empty when nothing was
// cancelled.
func cancelledTouchesForFrame(active map[int]bool) map[int]bool {
	touchCancelMu.Lock()
	defer touchCancelMu.Unlock()
	for id := range cancelledTouchIDs {
		if !active[id] {
			delete(cancelledTouchIDs, id)
		}
	}
	for id := range reportedCancelledIDs {
		if !active[id] {
			delete(reportedCancelledIDs, id)
		}
	}
	out := map[int]bool{}
	for id := range active {
		if cancelledTouchIDs[id] && !reportedCancelledIDs[id] {
			out[id] = true
			reportedCancelledIDs[id] = true
		}
	}
	return out
}
