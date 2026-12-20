//go:build js

package core

import (
	"strings"

	"syscall/js"
)

func detectHostPlatform() Platform {
	nav := js.Global().Get("navigator")
	if nav.IsUndefined() || nav.IsNull() {
		return PlatformOther
	}
	if uad := nav.Get("userAgentData"); !uad.IsUndefined() && !uad.IsNull() {
		if platform := uad.Get("platform"); platform.Type() == js.TypeString && platform.String() == "macOS" {
			return PlatformMac
		}
	}
	if platform := nav.Get("platform"); platform.Type() == js.TypeString {
		s := platform.String()
		if strings.HasPrefix(s, "Mac") || strings.HasPrefix(s, "iPhone") || strings.HasPrefix(s, "iPad") {
			return PlatformMac
		}
	}
	return PlatformOther
}
