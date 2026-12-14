package updates

import (
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	"yohaku"
)

const uninstallKey = `Software\Microsoft\Windows\CurrentVersion\Uninstall\Yohaku`

// MyGo replaces the payload without rerunning Setup. Refresh its display
// version only when the updated installation itself starts successfully.
func RefreshSetupVersion() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(exe), ".mygo-files")); err != nil || !strings.HasSuffix(packageSuffix(), "-setup.exe") {
		return
	}
	key, _ := syscall.UTF16PtrFromString(uninstallKey)
	var h syscall.Handle
	if err := syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, key, 0, syscall.KEY_SET_VALUE, &h); err != nil {
		log.Print(err)
		return
	}
	defer syscall.RegCloseKey(h)
	name, _ := syscall.UTF16PtrFromString("DisplayVersion")
	value, _ := syscall.UTF16FromString(yohaku.Version)
	set := syscall.NewLazyDLL("advapi32.dll").NewProc("RegSetValueExW")
	if code, _, _ := set.Call(uintptr(h), uintptr(unsafe.Pointer(name)), 0, syscall.REG_SZ, uintptr(unsafe.Pointer(&value[0])), uintptr(len(value)*2)); code != 0 {
		log.Print(syscall.Errno(code))
	}
}

func packageSuffix() string {
	// Setup accepts only the native architecture. Don't migrate an emulated
	// installation or assume a moved installer build is a portable copy.
	proc := syscall.NewLazyDLL("kernel32.dll").NewProc("IsWow64Process2")
	if proc.Find() != nil {
		return ""
	}
	handle, _ := syscall.GetCurrentProcess()
	var machine, native uint16
	ok, _, _ := proc.Call(uintptr(handle), uintptr(unsafe.Pointer(&machine)), uintptr(unsafe.Pointer(&native)))
	const arm64 = 0xaa64 // IMAGE_FILE_MACHINE_ARM64
	if ok == 0 || machine != 0 || (native == arm64) != (runtime.GOARCH == "arm64") {
		return ""
	}
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	dir := filepath.Dir(exe)
	key, _ := syscall.UTF16PtrFromString(uninstallKey)
	var h syscall.Handle
	err = syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, key, 0, syscall.KEY_QUERY_VALUE, &h)
	base := "windows-" + runtime.GOARCH
	if err == nil {
		defer syscall.RegCloseKey(h)
		name, _ := syscall.UTF16PtrFromString("InstallLocation")
		var buf [syscall.MAX_PATH]uint16
		var kind uint32
		size := uint32(unsafe.Sizeof(buf))
		if syscall.RegQueryValueEx(h, name, nil, &kind, (*byte)(unsafe.Pointer(&buf[0])), &size) != nil || kind != syscall.REG_SZ {
			return ""
		}
		if strings.EqualFold(filepath.Clean(syscall.UTF16ToString(buf[:])), dir) {
			return base + "-setup.exe"
		}
	} else if err != syscall.ERROR_FILE_NOT_FOUND {
		return ""
	}
	if _, err := os.Stat(filepath.Join(dir, "Uninstall.exe")); os.IsNotExist(err) {
		return base + ".zip"
	}
	return ""
}
