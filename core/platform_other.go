//go:build !js

package core

import "runtime"

func detectHostPlatform() Platform {
	if runtime.GOOS == "darwin" || runtime.GOOS == "ios" {
		return PlatformMac
	}
	return PlatformOther
}
