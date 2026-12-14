package updates

import (
	"runtime"
	"syscall"
)

func packageSuffix() string {
	arch := runtime.GOARCH
	if translated, _ := syscall.SysctlUint32("sysctl.proc_translated"); translated == 1 {
		arch = "arm64"
	}
	return "macos-" + arch + ".dmg"
}
