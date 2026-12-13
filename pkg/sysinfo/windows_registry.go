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

// Reference documentation:
// https://learn.microsoft.com/en-us/windows/win32/api/winreg/nf-winreg-regqueryvalueexw

import (
	"syscall"
	"unsafe"
)

// readRegistryDWORD reads a DWORD value from the given registry key path
// under HKEY_LOCAL_MACHINE.
func readRegistryDWORD(keyPath, valueName string) (uint32, error) {
	path, err := syscall.UTF16PtrFromString(keyPath)
	if err != nil {
		return 0, err
	}

	var hKey syscall.Handle
	err = syscall.RegOpenKeyEx(syscall.HKEY_LOCAL_MACHINE, path, 0, syscall.KEY_READ, &hKey)
	if err != nil {
		return 0, err
	}
	defer func() { _ = syscall.RegCloseKey(hKey) }()

	name, err := syscall.UTF16PtrFromString(valueName)
	if err != nil {
		return 0, err
	}

	var valType uint32
	var data uint32
	dataSize := uint32(unsafe.Sizeof(data))
	err = syscall.RegQueryValueEx(hKey, name, nil, &valType, (*byte)(unsafe.Pointer(&data)), &dataSize)
	if err != nil {
		return 0, err
	}

	return data, nil
}
