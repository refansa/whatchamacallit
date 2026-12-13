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

package topology

// Reference documentation:
// https://learn.microsoft.com/en-us/windows/win32/api/sysinfoapi/nf-sysinfoapi-getlogicalprocessorinformationex
// https://learn.microsoft.com/en-us/windows/win32/debug/system-error-codes

import (
	"errors"
	"syscall"
	"unsafe"
)

const (
	kernel32DLL             = "kernel32.dll"
	errorInsufficientBuffer = 122
)

var getLogicalProcessorInformationEx = syscall.NewLazyDLL(kernel32DLL).NewProc("GetLogicalProcessorInformationEx")

func Read() (Topology, error) {
	data, err := logicalProcessorInformation(relationProcessorCore)
	if err != nil {
		return Topology{}, err
	}
	topology, err := parseProcessorRelationships(data)
	if err != nil {
		return Topology{}, err
	}
	if packages, err := logicalProcessorInformation(relationProcessorPackage); err == nil {
		topology.Sockets = countRelationships(packages, relationProcessorPackage)
	}
	return topology, nil
}

func logicalProcessorInformation(relationship uint32) ([]byte, error) {
	var length uint32
	_, _, callErr := getLogicalProcessorInformationEx.Call(
		uintptr(relationship),
		0,
		uintptr(unsafe.Pointer(&length)),
	)
	if callErr != nil && !errors.Is(callErr, syscall.Errno(errorInsufficientBuffer)) {
		return nil, callErr
	}
	if length == 0 {
		return nil, errors.New("logical processor information unavailable")
	}
	buffer := make([]byte, length)
	ok, _, callErr := getLogicalProcessorInformationEx.Call(
		uintptr(relationship),
		uintptr(unsafe.Pointer(&buffer[0])),
		uintptr(unsafe.Pointer(&length)),
	)
	if ok == 0 {
		return nil, callErr
	}
	return buffer[:int(length)], nil
}
