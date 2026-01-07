//go:build windows

package sysinfo

import (
	"fmt"
	"syscall"
	"unsafe"
)

// OSVERSIONINFOEXW structure for the Windows API
type OSVERSIONINFOEXW struct {
	osVersionInfoSize uint32
	majorVersion      uint32
	minorVersion      uint32
	buildNumber       uint32
	platformId        uint32
	csdVersion        [128]uint16
}

// GetOSVersion retrieves the Windows OS version.
func GetOSVersion() string {
	mod := syscall.NewLazyDLL("ntdll.dll")
	proc := mod.NewProc("RtlGetVersion")

	var info OSVERSIONINFOEXW
	info.osVersionInfoSize = uint32(unsafe.Sizeof(info))

	// Call RtlGetVersion
	proc.Call(uintptr(unsafe.Pointer(&info)))

	windowsVersion := "unknown"
	if info.majorVersion == 10 {
		if info.buildNumber >= 22000 {
			windowsVersion = "Windows 11"
		} else {
			windowsVersion = "Windows 10"
		}
	}

	return fmt.Sprintf("%s %s", windowsVersion, fmt.Sprintf(
		"%d.%d.%d",
		info.majorVersion,
		info.minorVersion,
		info.buildNumber,
	))
}
