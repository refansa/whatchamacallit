// MIT License
//
// Copyright (c) 2026 Muhammad Refansa Ali Muzky
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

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
