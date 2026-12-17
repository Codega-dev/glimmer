//go:build !js

package mainwindow

func installTouchCancelTracking() {}

func cancelledTouchesForFrame(active map[int]bool) map[int]bool { return nil }
